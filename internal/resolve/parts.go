package resolve

import (
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

var identifierRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

func (p worldProps) partName() string {
	if p.With || len(p.Args) != 1 || p.Args[0].Quoted || !identifierRE.MatchString(p.Args[0].Text) {
		p.r.diags.Errorf(p.Pos, "use a single unquoted name such as porthole", "%s needs a part name", p.Kind)
		return ""
	}
	return p.Args[0].Text
}

const placementProps = "at rotate scale mirror"

func (p worldProps) declaredPartName() string {
	name := p.partName()
	if len(p.Children) == 0 && name != "" {
		p.r.diags.Errorf(p.Pos, "indent the objects belonging to this part", "empty part %q", name)
	}
	p.uniqueProps()
	for _, prop := range p.Props {
		switch {
		case !identifierRE.MatchString(prop.Key):
			p.r.diags.Errorf(prop.Pos, "use a name such as hullColor or boltCount", "invalid part prop %q", prop.Key)
		case strings.Contains(" "+placementProps+" ", " "+prop.Key+" "):
			p.r.diags.Errorf(prop.Pos, "choose a name distinct from instance placement properties", "part prop %q is reserved", prop.Key)
		case varRe.MatchString(prop.Value):
			p.r.diags.Errorf(prop.Pos, "give the prop a literal default and forward values on use", "part prop %q needs a literal default", prop.Key)
		}
	}
	return name
}

func (p worldProps) uniqueProps() {
	seen := make(map[string]bool, len(p.Props))
	for _, prop := range p.Props {
		if seen[prop.Key] {
			p.r.diags.Errorf(prop.Pos, "give each property once", "duplicate %s property %q", p.Kind, prop.Key)
		}
		seen[prop.Key] = true
	}
}

// A declaration can compile to different colors, object counts or meshes.
// Instance transforms are applied afterwards and do not identify a variant.
type partVariant struct {
	decl   *script.Node
	values string
}

// Definitions retain their lexical scope. A nested use in an imported part
// sees the names in its own module, even if the caller defines the same names.
type worldParts struct {
	r       *resolver
	visible map[string]*script.Node
	local   map[*script.Node]bool
	cache   map[partVariant][]scene3d.Object
	active  map[*script.Node]bool
}

// Compile entry declarations and named imports once for all scenes. Private
// module helpers are reached through their declaring module's own bindings.
func (r *resolver) checkModuleParts() {
	r.partObjects = make(map[partVariant][]scene3d.Object)
	parts := &worldParts{r: r, active: map[*script.Node]bool{}}
	for _, name := range slices.Sorted(maps.Keys(r.entry.parts)) {
		parts.definition(r.entry.parts[name], nil)
	}
}

func (r *resolver) worldParts(world *script.Node) *worldParts {
	p := &worldParts{
		r: r, visible: map[string]*script.Node{}, local: map[*script.Node]bool{},
		cache: map[partVariant][]scene3d.Object{}, active: map[*script.Node]bool{},
	}
	maps.Copy(p.visible, r.partScope(world))
	for _, n := range world.Children {
		if n.Kind != "part" {
			continue
		}
		props := worldProps{n, r}
		name := props.declaredPartName()
		if name == "" {
			continue
		}
		if p.local[p.visible[name]] {
			r.diags.Errorf(n.Pos, "choose a distinct name for each part in a world", "duplicate part %q", name)
			continue
		}
		p.visible[name] = n
		p.local[n] = true
	}
	// Resolve unused local definitions too, so check diagnoses errors at the
	// definition rather than waiting for an agent to place its first instance.
	for _, n := range world.Children {
		if p.local[n] {
			p.definition(n, nil)
		}
	}
	return p
}

func (p *worldParts) definition(n, call *script.Node) []scene3d.Object {
	// Quote values in declaration order so embedded separators, override order,
	// and explicitly passing a default cannot produce conflicting cache keys.
	var signature strings.Builder
	vars := make(map[string]string, len(n.Props))
	for _, prop := range n.Props {
		value := prop.Value
		if call != nil {
			if override, ok := call.Prop(prop.Key); ok {
				value = override
			}
		}
		vars[prop.Key] = value
		signature.WriteString(strconv.Quote(value))
	}
	key := partVariant{n, signature.String()}
	scope, cache := p.visible, p.cache
	if !p.local[n] {
		scope, cache = p.r.partScope(n), p.r.partObjects
	}
	if objects, ok := cache[key]; ok {
		return objects
	}
	p.active[n] = true
	var objects []scene3d.Object
	for _, child := range n.Children {
		bound := p.bindPartBody(child, vars)
		objects = append(objects, p.inScope(bound, scope)...)
	}
	delete(p.active, n)
	cache[key] = objects
	return objects
}

// Substitute DSL values once in the declaring part's lexical environment.
// Raw geometry, including arbitrary glTF JSON strings, stays byte-for-byte literal.
func (p *worldParts) bindPartBody(n *script.Node, vars map[string]string) *script.Node {
	if n.Kind == "fence" {
		return n
	}
	copy := subst(n, vars, &p.r.diags, false)
	copy.Children = make([]*script.Node, len(n.Children))
	for i, ch := range n.Children {
		copy.Children[i] = p.bindPartBody(ch, vars)
	}
	return copy
}

func (p *worldParts) objects(ch *script.Node) []scene3d.Object {
	return p.inScope(ch, p.visible)
}

func (p *worldParts) inScope(ch *script.Node, scope map[string]*script.Node) []scene3d.Object {
	switch ch.Kind {
	case "use":
		return p.use(ch, scope)
	case "radial":
		return p.radial(ch, scope)
	case "part", "camera":
		p.r.diags.Errorf(ch.Pos, "put this declaration directly under world", "%s cannot be nested in a part or radial", ch.Kind)
		return nil
	default:
		return p.r.worldObject(ch)
	}
}

func (p *worldParts) children(n *script.Node, scope map[string]*script.Node) []scene3d.Object {
	var objects []scene3d.Object
	for _, child := range n.Children {
		objects = append(objects, p.inScope(child, scope)...)
	}
	return objects
}

// Count generated placements for the whole resolution, including intermediate
// nested definitions. A tiny script can otherwise request billions of copies
// before the renderer sees a single frame. Explicit primitive lists are free
// of this expansion guard; 2^18 generated placements already use tens of MiB.
const instanceExpansionBudget = 1 << 18

func (p *worldParts) reserve(n *script.Node, count, width int) bool {
	if width == 0 {
		return false
	}
	if count > (instanceExpansionBudget-p.r.generatedInstances)/width {
		p.r.diags.Errorf(n.Pos, "reduce the repeat count or nested instances", "3D instance expansion exceeds %d generated placements", instanceExpansionBudget)
		return false
	}
	p.r.generatedInstances += count * width
	return true
}

func (p *worldParts) use(ch *script.Node, scope map[string]*script.Node) []scene3d.Object {
	props := worldProps{ch, p.r}
	name := props.partName()
	props.uniqueProps()
	props.noChildren()
	at := props.vec("at", scene3d.Vec{})
	rotate := props.vec("rotate", scene3d.Vec{})
	scale := props.vec("scale", scene3d.Vec{X: 1, Y: 1, Z: 1})
	if scale.X != scale.Y || scale.X != scale.Z {
		props.bad("scale", "use one positive uniform scale for a part instance")
		return nil
	}
	mirror, hasMirror := props.Prop("mirror")
	if hasMirror && mirror == "" {
		props.bad("mirror", "use x, y or z")
		return nil
	}
	placement, err := scene3d.NewPlacement(at, rotate, scale.X, mirror)
	if err != nil {
		props.bad("mirror", err.Error())
		return nil
	}
	if name == "" {
		return nil
	}
	def := scope[name]
	if def == nil {
		p.r.diags.Errorf(ch.Args[0].Pos, "define or import this part before rendering", "unknown part %q", name)
		return nil
	}
	allowed := placementProps
	for _, param := range def.Props {
		allowed += " " + param.Key
	}
	props.propertyKeys(allowed)
	if p.active[def] {
		p.r.diags.Errorf(ch.Pos, "remove a use that refers back to an enclosing part", "cyclic use of part %q", name)
		return nil
	}
	children := p.definition(def, ch)
	if !p.reserve(ch, 1, len(children)) {
		return nil
	}
	return p.appendPlaced(nil, children, placement, ch)
}

func (p *worldParts) appendPlaced(dst, children []scene3d.Object, placement *scene3d.Placement, n *script.Node) []scene3d.Object {
	dst = slices.Grow(dst, len(children))
	for _, child := range children {
		placed, err := placement.Apply(child)
		if err != nil {
			p.r.diags.Errorf(n.Pos, "reduce the size or displacement of nested instances", "cannot place %s: %v", n.Kind, err)
			return nil
		}
		dst = append(dst, placed)
	}
	return dst
}

func (p *worldParts) radial(ch *script.Node, scope map[string]*script.Node) []scene3d.Object {
	props := worldProps{ch, p.r}
	props.keys("count axis start at")
	raw, hasCount := props.Prop("count")
	count, err := strconv.Atoi(raw)
	if !hasCount || err != nil || count < 1 {
		p.r.diags.Errorf(ch.Pos, "use a positive whole number such as count=8", "radial needs a valid count")
		return nil
	}
	axis := scene3d.Vec{Y: 1}
	if name, ok := props.Prop("axis"); ok {
		switch name {
		case "x":
			axis = scene3d.Vec{X: 1}
		case "y":
		case "z":
			axis = scene3d.Vec{Z: 1}
		default:
			props.bad("axis", "use x, y or z")
			return nil
		}
	}
	if len(ch.Children) == 0 {
		p.r.diags.Errorf(ch.Pos, "indent the objects to arrange around the axis", "empty radial")
		return nil
	}
	at := props.vec("at", scene3d.Vec{})
	start := math.Mod(props.number("start", 0, -math.MaxFloat32, math.MaxFloat32), 360)
	children := p.children(ch, scope)
	if !p.reserve(ch, count, len(children)) {
		return nil
	}
	objects := make([]scene3d.Object, 0, count*len(children))
	for i := 0; i < count; i++ {
		angle := start + 360*float64(i)/float64(count)
		rotate := scene3d.Vec{X: axis.X * angle, Y: axis.Y * angle, Z: axis.Z * angle}
		frame, err := scene3d.NewPlacement(at, rotate, 1, "")
		if err != nil {
			p.r.diags.Errorf(ch.Pos, "check the radial transform", "cannot place radial: %v", err)
			return nil
		}
		objects = p.appendPlaced(objects, children, frame, ch)
		if objects == nil {
			return nil
		}
	}
	return objects
}
