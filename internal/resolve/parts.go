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

// The child ranges follow draw order. A cached part shares both its meshes
// and its nested component descriptions across transformed placements.
type partGeometry struct {
	objects   []scene3d.Object
	callouts  []scene3d.Callout
	instances map[string]namedInstance
	pins      map[string]scene3d.Vec // landmarks declared directly in this component variant
	children  []scene3d.LayoutNode
}

// Definitions retain their lexical scope. A nested use in an imported part
// sees the names in its own module, even if the caller defines the same names.
type worldParts struct {
	r       *resolver
	visible map[string]*script.Node
	local   map[*script.Node]bool
	cache   map[partVariant]partGeometry
	active  map[*script.Node]bool
}

// Compile entry declarations and named imports once for all scenes. Private
// module helpers are reached through their declaring module's own bindings.
func (r *resolver) checkModuleParts() {
	r.partObjects = make(map[partVariant]partGeometry)
	parts := &worldParts{r: r, active: map[*script.Node]bool{}}
	for _, name := range slices.Sorted(maps.Keys(r.entry.parts)) {
		parts.definition(r.entry.parts[name], nil)
	}
}

func (r *resolver) worldParts(world *script.Node) *worldParts {
	p := &worldParts{
		r: r, visible: map[string]*script.Node{}, local: map[*script.Node]bool{},
		cache: map[partVariant]partGeometry{}, active: map[*script.Node]bool{},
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

func (p *worldParts) definition(n, call *script.Node) partGeometry {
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
	geometry := p.children(n, scope, vars)
	delete(p.active, n)
	cache[key] = geometry
	return geometry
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

func (p *worldParts) inScope(ch *script.Node, scope map[string]*script.Node, refs localReferences) partGeometry {
	switch ch.Kind {
	case "path", "landmark", "callout":
		return partGeometry{} // declarations were resolved before consuming siblings
	case "tube", "sweep":
		return partGeometry{objects: refs.surfaces[ch]}
	case "use":
		return p.use(ch, scope, refs)
	case "radial":
		return p.radial(ch, scope)
	case "repeat":
		return p.linearRepeat(ch, scope)
	case "part", "camera", "area-light":
		p.r.diags.Errorf(ch.Pos, "put this declaration directly under world", "%s cannot be nested in a part or repeated group", ch.Kind)
		return partGeometry{}
	default:
		if objects, resolved := refs.surfaces[ch]; resolved {
			return partGeometry{objects: objects}
		}
		return partGeometry{objects: p.r.worldObject(ch)}
	}
}

func (g partGeometry) node(ch *script.Node) scene3d.LayoutNode {
	name, kind := ch.Kind, ch.Kind
	var alias string
	if ch.Kind == "use" {
		name, kind = ch.Args[0].Text, "part"
		// The resolver has already distinguished an instance name from a
		// legacy component prop named "as".
		if value, ok := ch.Prop("as"); ok {
			if _, exported := g.instances[value]; exported {
				alias = value
			}
		}
	}
	label := name
	if inspect, ok := ch.Prop("inspect"); ok && inspect != "" {
		label = inspect
	}
	return scene3d.LayoutNode{Name: name, Kind: kind, Label: label, Alias: alias, ObjectCount: len(g.objects), Children: g.children}
}

func (p *worldParts) children(n *script.Node, scope map[string]*script.Node, vars map[string]string) partGeometry {
	children := n.Children
	if vars != nil {
		// Even a parameterless part must diagnose unbound {placeholders}.
		children = make([]*script.Node, len(n.Children))
		for i, child := range n.Children {
			children[i] = p.bindPartBody(child, vars)
		}
	}
	body := p.siblings(children, scope)
	refs := body.refs
	g := partGeometry{pins: refs.landmarks}
	for _, child := range children {
		childGeometry := body.geometry(child)
		refs.collectInstances(p.r, child, &g.instances, childGeometry.instances)
		g.callouts = append(g.callouts, childGeometry.callouts...)
		if len(childGeometry.objects) != 0 {
			g.objects = append(g.objects, childGeometry.objects...)
			g.children = append(g.children, childGeometry.node(child))
		}
	}
	g.callouts = append(g.callouts, p.r.callouts(children, refs, g.instances)...)
	return g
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

func (p worldProps) withPoses(placement *scene3d.Placement) *scene3d.Placement {
	if len(p.Children) == 0 {
		return placement
	}
	if len(p.Children) == 1 && p.Children[0].Kind == "oscillate" {
		return (worldProps{p.Children[0], p.r}).oscillate(placement)
	}
	keys := make([]scene3d.PoseKey, 0, len(p.Children))
	for _, child := range p.Children {
		if child.Kind != "pose" {
			p.r.diags.Errorf(child.Pos, "indent pose keys, for example pose 1s at=0,1,0", "unexpected child of use: %s", child.Kind)
			return nil
		}
		key := worldProps{child, p.r}
		key.propertyKeys("at rotate")
		key.uniqueProps()
		key.noChildren()
		if len(child.Args) != 1 || len(child.Props) == 0 || child.With {
			p.r.diags.Errorf(child.Pos, "use pose 1s at=0,1,0 or pose 1s rotate=0,0,90", "pose needs a scene time and transform")
			return nil
		}
		t, ok := p.r.duration(child.Args[0].Text, child.Args[0].Pos, false)
		if !ok {
			return nil
		}
		if len(keys) > 0 && t.Seconds() <= keys[len(keys)-1].Seconds {
			p.r.diags.Errorf(child.Pos, "give each pose a later scene time", "pose times must increase")
			return nil
		}
		keys = append(keys, scene3d.PoseKey{Seconds: t.Seconds(), At: key.vec("at", scene3d.Vec{}), Rotate: key.vec("rotate", scene3d.Vec{})})
	}
	result, err := placement.WithPoses(keys)
	if err != nil {
		p.r.diags.Errorf(p.Pos, "check the pose times and transforms", "%s", err)
	}
	return result
}

func (p *worldParts) use(ch *script.Node, scope map[string]*script.Node, refs localReferences) partGeometry {
	props := worldProps{ch, p.r}
	name := props.partName()
	props.uniqueProps()
	at := props.vec("at", scene3d.Vec{})
	rotate := props.vec("rotate", scene3d.Vec{})
	scale := props.vec("scale", scene3d.Vec{X: 1, Y: 1, Z: 1})
	if scale.X != scale.Y || scale.X != scale.Z {
		props.bad("scale", "use one uniform instance scale such as scale=2. For separate dimensions, declare dim=1,1,1 on the part, set scale={dim} on its shape and pass dim=2,1,1 on use")
		return partGeometry{}
	}
	mirror, hasMirror := props.Prop("mirror")
	if hasMirror && mirror == "" {
		props.bad("mirror", "use x, y or z")
		return partGeometry{}
	}
	placement, err := scene3d.NewPlacement(at, rotate, scale.X, mirror)
	if err != nil {
		props.bad("mirror", err.Error())
		return partGeometry{}
	}
	if name == "" {
		return partGeometry{}
	}
	def := scope[name]
	if def == nil {
		p.r.diags.Errorf(ch.Args[0].Pos, "define or import this part before rendering", "unknown part %q", name)
		return partGeometry{}
	}
	if p.active[def] {
		p.r.diags.Errorf(ch.Pos, "remove a use that refers back to an enclosing part", "cyclic use of part %q", name)
		return partGeometry{}
	}
	children := p.definition(def, ch)
	placement = props.instanceMotion(placement, refs, def, children.pins)
	if placement == nil {
		return partGeometry{}
	}
	g := partGeometry{children: children.children}
	if alias, set := ch.Prop("as"); set {
		if _, shadows := def.Prop("as"); !shadows {
			if !identifierRE.MatchString(alias) {
				props.bad("as", "choose an unquoted instance identifier, such as carrier")
				return partGeometry{}
			}
			g.instances = map[string]namedInstance{alias: {placement, children.pins, children.instances}}
		}
	}
	width := len(children.objects) + len(children.callouts)
	if width == 0 {
		return g
	}
	if !p.reserve(ch, 1, width) {
		return partGeometry{}
	}
	if !p.appendPlaced(&g, children, placement, ch) {
		return partGeometry{}
	}
	return g
}

func (p *worldParts) appendPlaced(dst *partGeometry, src partGeometry, placement *scene3d.Placement, n *script.Node) bool {
	dst.objects = slices.Grow(dst.objects, len(src.objects))
	dst.callouts = slices.Grow(dst.callouts, len(src.callouts))
	for _, child := range src.objects {
		placed, err := placement.Apply(child)
		if err != nil {
			p.r.diags.Errorf(n.Pos, "reduce the size or displacement of nested instances", "cannot place %s: %v", n.Kind, err)
			return false
		}
		dst.objects = append(dst.objects, placed)
	}
	for _, callout := range src.callouts {
		placed, err := placement.Apply(callout.Anchor)
		if err != nil {
			p.r.diags.Errorf(n.Pos, "reduce the size or displacement of nested instances", "cannot place callout: %v", err)
			return false
		}
		callout.Anchor = placed
		dst.callouts = append(dst.callouts, callout)
	}
	return true
}

func (p *worldParts) radial(ch *script.Node, scope map[string]*script.Node) partGeometry {
	props := worldProps{ch, p.r}
	props.keys("count axis start at")
	raw, hasCount := props.Prop("count")
	count, err := strconv.Atoi(raw)
	if !hasCount || err != nil || count < 1 {
		p.r.diags.Errorf(ch.Pos, "use a positive whole number such as count=8", "radial needs a valid count")
		return partGeometry{}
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
			return partGeometry{}
		}
	}
	at := props.vec("at", scene3d.Vec{})
	start := math.Mod(props.number("start", 0, -math.MaxFloat32, math.MaxFloat32), 360)
	return p.copies(ch, scope, count, func(i int) (scene3d.Vec, scene3d.Vec) {
		angle := start + 360*float64(i)/float64(count)
		return at, scene3d.Vec{X: axis.X * angle, Y: axis.Y * angle, Z: axis.Z * angle}
	})
}

func (p *worldParts) linearRepeat(ch *script.Node, scope map[string]*script.Node) partGeometry {
	props := worldProps{ch, p.r}
	props.propertyKeys("at step")
	props.uniqueProps()
	if ch.With || len(ch.Args) != 1 || ch.Args[0].Quoted {
		p.r.diags.Errorf(ch.Pos, "use repeat 6 step=.25,0,0", "repeat needs a whole-number count")
		return partGeometry{}
	}
	count, err := strconv.Atoi(ch.Args[0].Text)
	if err != nil || count < 0 {
		p.r.diags.Errorf(ch.Args[0].Pos, "supply zero or more copies", "invalid repeat count %q", ch.Args[0].Text)
		return partGeometry{}
	}
	if _, ok := ch.Prop("step"); !ok {
		p.r.diags.Errorf(ch.Pos, "give the distance between copies, e.g. step=.25,0,0", "3D repeat needs step")
		return partGeometry{}
	}
	at := props.vecPrecision("at", scene3d.Vec{}, 64)
	step := props.vecPrecision("step", scene3d.Vec{}, 64)
	return p.copies(ch, scope, count, func(i int) (scene3d.Vec, scene3d.Vec) {
		// Round the completed coordinate just as an explicitly authored at= would.
		offset := func(start, delta float64) float64 { return float64(float32(start + float64(i)*delta)) }
		return scene3d.Vec{X: offset(at.X, step.X), Y: offset(at.Y, step.Y), Z: offset(at.Z, step.Z)}, scene3d.Vec{}
	})
}

func (p *worldParts) copies(ch *script.Node, scope map[string]*script.Node, count int, transform func(int) (scene3d.Vec, scene3d.Vec)) partGeometry {
	if len(ch.Children) == 0 {
		p.r.diags.Errorf(ch.Pos, "indent the objects to be placed in each copy", "empty %s", ch.Kind)
		return partGeometry{}
	}
	children := p.children(ch, scope, nil)
	if !p.reserve(ch, count, len(children.objects)+len(children.callouts)) {
		return partGeometry{}
	}
	geometry := partGeometry{
		objects:  make([]scene3d.Object, 0, count*len(children.objects)),
		callouts: make([]scene3d.Callout, 0, count*len(children.callouts)),
		children: make([]scene3d.LayoutNode, 0, count*len(children.children)),
	}
	for i := 0; i < count; i++ {
		at, rotate := transform(i)
		frame, err := scene3d.NewPlacement(at, rotate, 1, "")
		if err != nil {
			p.r.diags.Errorf(ch.Pos, "check the copy transform", "cannot place %s: %v", ch.Kind, err)
			return partGeometry{}
		}
		if !p.appendPlaced(&geometry, children, frame, ch) {
			return partGeometry{}
		}
		geometry.children = append(geometry.children, children.children...)
	}
	return geometry
}
