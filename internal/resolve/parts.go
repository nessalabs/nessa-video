package resolve

import (
	"image/color"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/internal/assetlib"
	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

var identifierRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

func (p worldProps) partName() string {
	if p.With || len(p.Args) != 1 || p.Args[0].Quoted || !identifierRE.MatchString(p.Args[0].Text) {
		if p.Kind == "clip" {
			p.r.diags.Errorf(p.Pos, "use a single unquoted name such as bounce", "clip needs a name")
		} else {
			p.r.diags.Errorf(p.Pos, "use a single unquoted name such as porthole", "%s needs a part name", p.Kind)
		}
		return ""
	}
	return p.Args[0].Text
}

const placementProps = "at rotate scale mirror visible joint pivot"

func (p worldProps) declaredPartName() string {
	name := p.partName()
	if len(p.Children) == 0 && name != "" {
		p.r.diags.Errorf(p.Pos, "indent the body below the declaration", "empty %s %q", p.Kind, name)
	}
	seen := map[string]bool{}
	for _, prop := range p.Props {
		key, typ, typed := strings.Cut(prop.Key, ":")
		if seen[key] {
			p.r.diags.Errorf(prop.Pos, "declare each parameter once", "duplicate %s property %q", p.Kind, key)
		}
		seen[key] = true
		if typed && !strings.Contains(" number int color vec3 bool string ", " "+typ+" ") {
			p.r.diags.Errorf(prop.Pos, "use number, int, color, vec3, bool or string", "unknown %s parameter type %q", p.Kind, typ)
		}
		switch {
		case !identifierRE.MatchString(key):
			p.r.diags.Errorf(prop.Pos, "use a name such as hullColor or boltCount", "invalid %s prop %q", p.Kind, prop.Key)
		case strings.Contains(" "+placementProps+" ", " "+key+" "):
			p.r.diags.Errorf(prop.Pos, "choose a name distinct from instance placement properties", "part prop %q is reserved", prop.Key)
		case varRe.MatchString(prop.Value):
			p.r.diags.Errorf(prop.Pos, "give the prop a literal default and forward values on use", "%s prop %q needs a literal default", p.Kind, prop.Key)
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
	objects  []scene3d.Object
	children []scene3d.LayoutNode
}

// Definitions retain their lexical scope. A nested use in an imported part
// sees the names in its own module, even if the caller defines the same names.
type worldParts struct {
	wind, gravity  float64
	anchors        map[string]anchorBounds
	materials      map[string]*script.Node
	worldMaterials map[string]*script.Node
	r              *resolver
	visible        map[string]*script.Node
	local          map[*script.Node]bool
	cache          map[partVariant]partGeometry
	active         map[*script.Node]bool
	slots          *slotBindings
}

// Compile entry declarations and named imports once for all scenes. Private
// module helpers are reached through their declaring module's own bindings.
func (r *resolver) checkModuleParts() {
	r.partObjects = make(map[partVariant]partGeometry)
	defaults := scene3d.NewWorld()
	parts := &worldParts{r: r, wind: defaults.Wind, gravity: defaults.Gravity, active: map[*script.Node]bool{}}
	for _, name := range slices.Sorted(maps.Keys(r.entry.parts)) {
		parts.definition(r.entry.parts[name], nil, nil)
	}
}

func (r *resolver) worldParts(world *script.Node, w *scene3d.World) *worldParts {
	p := &worldParts{
		wind: w.Wind, gravity: w.Gravity, r: r, visible: map[string]*script.Node{}, local: map[*script.Node]bool{},
		cache: map[partVariant]partGeometry{}, active: map[*script.Node]bool{},
	}
	maps.Copy(p.visible, r.partScope(world))
	p.anchors = map[string]anchorBounds{}
	p.materials = map[string]*script.Node{}
	p.worldMaterials = p.materials
	for _, ch := range world.Children {
		if ch.Kind == "material" {
			p.declareMaterial(numericNode(ch))
		}
	}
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
			p.definition(n, nil, nil)
		}
	}
	return p
}

func (r *resolver) componentParams(n, call *script.Node, signature *strings.Builder) map[string]string {
	vars := make(map[string]string, len(n.Props))
	for _, prop := range n.Props {
		key, typ, _ := strings.Cut(prop.Key, ":")
		value, pos := prop.Value, prop.Pos
		if call != nil {
			if override, ok := call.Prop(key); ok {
				value, pos = override, (worldProps{call, r}).propPos(key)
			}
		}
		if typ == "number" || typ == "int" || typ == "vec3" {
			value = arithmetic(value)
		}
		if !validParameter(typ, value) {
			r.diags.Errorf(pos, "supply a value of the declared type", "invalid %s parameter %s=%q", typ, key, value)
			return nil
		}
		vars[key] = value
		if signature != nil {
			signature.WriteString(strconv.Quote(value))
		}
	}
	return vars
}

func (p *worldParts) definition(n, call *script.Node, caller map[string]*script.Node) partGeometry {
	// Quote values in declaration order so embedded separators, override order,
	// and explicitly passing a default cannot produce conflicting cache keys.
	var signature strings.Builder
	// A nested motion may inherit wind and gravity even when the enclosing part has no parameters.
	signature.WriteString(strconv.FormatFloat(p.wind, 'g', -1, 64))
	signature.WriteByte('/')
	signature.WriteString(strconv.FormatFloat(p.gravity, 'g', -1, 64))
	vars := p.r.componentParams(n, call, &signature)
	if vars == nil {
		return partGeometry{}
	}
	key := partVariant{n, signature.String()}
	scope, cache := p.visible, p.cache
	if !p.local[n] {
		scope, cache = p.r.partScope(n), p.r.partObjects
	}
	slots := p.bindSlots(n, call, caller)
	// Slot overrides have their own lexical scope and contents. The ordinary
	// part cache is keyed only by declared parameters. Never reuse it across fills.
	custom := slots != nil && slots.custom
	var save func(partGeometry)
	if !custom {
		if objects, ok := cache[key]; ok {
			return objects
		}
		old, reuse, store := p.sessionPart(key)
		save = store
		if reuse {
			cache[key] = old
			return old
		}
	}
	p.active[n] = true
	local := *p
	local.slots = slots
	local.materials = nil
	if p.local[n] {
		local.materials = p.worldMaterials
	}
	geometry := local.children(n, scope, vars)
	delete(p.active, n)
	if save != nil {
		save(geometry)
	}
	if !custom {
		cache[key] = geometry
	}
	return geometry
}

// Substitute DSL values once in the declaring part's lexical environment.
// Raw geometry, including arbitrary glTF JSON strings, stays byte-for-byte literal.
func (p *worldParts) bindPartBody(n *script.Node, vars map[string]string) *script.Node {
	if n.Kind == "fence" {
		return n
	}
	copy := subst(n, vars, &p.r.diags, false)
	if n.Kind == "repeat" {
		vars = maps.Clone(vars)
		vars["i"], vars["index"] = "{i}", "{index}"
	}
	copy.Children = make([]*script.Node, len(n.Children))
	for i, ch := range n.Children {
		copy.Children[i] = p.bindPartBody(ch, vars)
	}
	return copy
}

func (p *worldParts) inScope(ch *script.Node, scope map[string]*script.Node) partGeometry {
	ch = numericNode(ch)
	if ch.Kind == "material" {
		p.declareMaterial(ch)
		return partGeometry{}
	}
	if ch.Kind == "anchor" {
		p.declareAnchor(ch)
		return partGeometry{}
	}
	return p.position(ch, scope)
}

func (p *worldParts) geometry(ch *script.Node, scope map[string]*script.Node) partGeometry {
	if g, ok := p.assembly(ch, scope); ok {
		return g
	}
	if g, ok := p.carving(ch, scope); ok {
		return g
	}
	if g, ok := p.architecture(ch, scope); ok {
		return g
	}
	if g, ok := p.modelGeometry(ch, scope); ok {
		return g
	}
	switch ch.Kind {
	case "asset":
		name := (worldProps{ch, p.r}).partName()
		if name == "" {
			return partGeometry{}
		}
		path, err := assetlib.Path(name)
		if err != nil {
			p.r.diags.Errorf(ch.Pos, "run reel assets for available names", "%v", err)
			return partGeometry{}
		}
		mod := p.r.readModule(ch, path, nil)
		if mod == nil {
			return partGeometry{}
		}
		return p.use(ch, mod.parts, scope)
	case "motion":
		return p.motion(ch, scope)
	case "terrain":
		return p.terrain(ch, scope)
	case "repeat":
		return p.repeat(ch, scope)
	case "use":
		return p.use(ch, scope, scope)
	case "stack":
		return p.stack(ch)
	case "stairs":
		return p.stairs(ch)
	case "grid":
		return p.grid(ch, scope)
	case "radial":
		return p.radial(ch, scope)
	case "clip":
		p.r.diags.Errorf(ch.Pos, "indent the clip under use or asset", "clip needs a local target")
		return partGeometry{}
	case "part", "camera", "cut":
		p.r.diags.Errorf(ch.Pos, "put this declaration directly under world", "%s cannot be nested in a part or radial", ch.Kind)
		return partGeometry{}
	default:
		return partGeometry{objects: p.r.worldObject(ch)}
	}
}

func (g partGeometry) node(ch *script.Node) scene3d.LayoutNode {
	name, kind := ch.Kind, ch.Kind
	if ch.Kind == "use" || ch.Kind == "asset" {
		name, kind = ch.Args[0].Text, "part"
	}
	label := name
	if inspect, ok := ch.Prop("inspect"); ok && inspect != "" {
		label = inspect
	}
	return scene3d.LayoutNode{SourceLine: ch.Pos.Line, Name: name, Kind: kind, Label: label, ObjectCount: len(g.objects), Children: g.children}
}

func (p *worldParts) children(n *script.Node, scope map[string]*script.Node, vars map[string]string) partGeometry {
	local := *p
	local.anchors = make(map[string]anchorBounds)
	local.materials = make(map[string]*script.Node)
	maps.Copy(local.materials, p.materials)
	if n.Kind != "part" {
		maps.Copy(local.anchors, p.anchors)
	}
	var g partGeometry
	for _, child := range n.Children {
		if vars != nil {
			child = p.bindPartBody(child, vars)
		}
		var childGeometry partGeometry
		if child.Kind == "socket" && n.Kind == "part" {
			childGeometry = local.socket(numericNode(child), scope)
		} else {
			childGeometry = local.inScope(child, scope)
		}
		if len(childGeometry.objects) != 0 {
			g.objects = append(g.objects, childGeometry.objects...)
			g.children = append(g.children, childGeometry.node(child))
		}
	}
	return g
}

// Count generated placements for the whole resolution, including intermediate
// nested definitions. A tiny script can otherwise request billions of copies
// before the renderer sees a single frame. Explicit primitive lists are free
// of this expansion guard; 2^18 generated placements already use tens of MiB.
const instanceExpansionBudget = 1 << 18

func (p *worldParts) reserve(n *script.Node, count, width int) bool {
	return p.r.reserveExpansion(n, count, width)
}

func (r *resolver) reserveExpansion(n *script.Node, count, width int) bool {
	if width == 0 {
		return false
	}
	if count > (instanceExpansionBudget-r.generatedInstances)/width {
		r.diags.Errorf(n.Pos, "reduce the repeat count or nested instances", "3D instance expansion exceeds %d generated placements", instanceExpansionBudget)
		return false
	}
	r.generatedInstances += count * width
	return true
}

func (p worldProps) poseKeys() []scene3d.PoseKey {
	keys := make([]scene3d.PoseKey, 0, len(p.Children))
	for _, child := range p.Children {
		if child.Kind == "slot" {
			continue
		}
		if child.Kind != "pose" || len(child.Args) != 1 {
			p.r.diags.Errorf(child.Pos, "indent pose 1s at=0,1,0 or clip bounce for=1s", "unexpected child of use: %s", child.Kind)
			return nil
		}
		t, ok := p.r.duration(child.Args[0].Text, child.Args[0].Pos, false)
		if !ok {
			return nil
		}
		keys = (worldProps{child, p.r}).appendPose(keys, t.Seconds())
		if keys == nil {
			return nil
		}
	}
	return keys
}

func (p worldProps) appendPose(keys []scene3d.PoseKey, seconds float64) []scene3d.PoseKey {
	p.propertyKeys("at rotate scale color ease hop hidden")
	p.uniqueProps()
	p.noChildren()
	if len(p.Props) == 0 || p.With {
		p.r.diags.Errorf(p.Pos, "use pose 1s at=0,1,0, rotate=0,0,90, scale=1.5, color=#FF8844 or hidden=true", "pose needs a scene time and transform")
		return nil
	}

	if len(keys) > 0 && seconds <= keys[len(keys)-1].Seconds {
		p.r.diags.Errorf(p.Pos, "give each pose a later scene time", "pose times must increase")
		return nil
	}
	var baseAt, baseRotate scene3d.Vec
	var baseScale float64
	var baseColor *color.RGBA
	if len(keys) > 0 {
		prev := keys[len(keys)-1]
		baseAt, baseRotate, baseScale = prev.At, prev.Rotate, prev.Scale
		if prev.Color != nil {
			c := *prev.Color
			baseColor = &c
		}
	}
	scale := baseScale
	if rawScale, ok := p.Prop("scale"); ok {
		v, ok := geometryNumber(rawScale)
		if !ok || v <= 0 {
			p.bad("scale", "use a positive finite number such as scale=1.5")
		} else {
			scale = v
		}
	}
	col := baseColor
	if _, ok := p.Prop("color"); ok {
		c := p.color("color", color.RGBA{})
		col = &c
	}
	return append(keys, scene3d.PoseKey{
		Seconds: seconds,
		At:      p.vec("at", baseAt),
		Rotate:  p.vec("rotate", baseRotate),
		Scale:   scale,
		Color:   col,
		Ease:    p.ease(),
		Hop:     p.number("hop", 0, -100, 100),
		Hidden:  p.flag("hidden"),
	})
}

func (p worldProps) withPoses(placement *scene3d.Placement) *scene3d.Placement {
	keys := p.placementKeys()
	if len(keys) == 0 {
		return placement
	}
	result, err := placement.WithPoses(keys)
	if err != nil {
		p.r.diags.Errorf(p.Pos, "check the pose times and transforms", "%s", err)
	}
	return result
}

func (p worldProps) visiblePoses() ([]scene3d.PoseKey, bool) {
	raw, ok := p.Prop("visible")
	if !ok {
		return nil, true
	}
	startStr, endStr, found := strings.Cut(raw, "..")
	if !found || (startStr == "" && endStr == "") {
		p.bad("visible", "use visible=0s..0.5s, visible=1s..4s or visible=2s..")
		return nil, false
	}
	pos := p.propPos("visible")
	var startSec float64
	if startStr != "" {
		d, ok := p.r.duration(startStr, pos, false)
		if !ok {
			return nil, false
		}
		startSec = d.Seconds()
	}
	var endSec float64
	hasEnd := endStr != ""
	if hasEnd {
		d, ok := p.r.duration(endStr, pos, false)
		if !ok {
			return nil, false
		}
		endSec = d.Seconds()
		if endSec <= startSec {
			p.bad("visible", "end time must be after start time, for example visible=0.5s..2s")
			return nil, false
		}
	}
	keys := make([]scene3d.PoseKey, 0, 3)
	if startSec > 0 {
		keys = append(keys, scene3d.PoseKey{Seconds: 0, Hidden: true})
	}
	keys = append(keys, scene3d.PoseKey{Seconds: startSec, Hidden: false})
	if hasEnd {
		keys = append(keys, scene3d.PoseKey{Seconds: endSec, Hidden: true})
	}
	return keys, true
}

var poseEases = map[string]scene3d.Ease{"linear": scene3d.EaseLinear, "in": scene3d.EaseIn, "out": scene3d.EaseOut, "in-out": scene3d.EaseInOut}

func (p worldProps) ease() scene3d.Ease {
	s, ok := p.Prop("ease")
	if !ok {
		return scene3d.EaseLinear
	}
	if e, ok := poseEases[s]; ok {
		return e
	}
	p.bad("ease", "use linear, in, out or in-out")
	return scene3d.EaseLinear
}

func (p worldProps) flag(key string) bool {
	s, ok := p.Prop(key)
	if ok && s != "true" && s != "false" {
		p.bad(key, "use true or false")
	}
	return s == "true"
}

func (p *worldParts) use(ch *script.Node, scope, caller map[string]*script.Node) partGeometry {
	props := worldProps{ch, p.r}
	name := props.partName()
	props.uniqueProps()
	at := props.vec("at", scene3d.Vec{})
	rotate := props.vec("rotate", scene3d.Vec{})
	scale := props.vec("scale", scene3d.Vec{X: 1, Y: 1, Z: 1})
	if scale.X != scale.Y || scale.X != scale.Z {
		props.bad("scale", "use one positive uniform scale for a part instance")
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
	visKeys, visOK := props.visiblePoses()
	if !visOK {
		return partGeometry{}
	}
	var visPlacement *scene3d.Placement
	if len(ch.Children) > 0 {
		placement = props.withPoses(placement)
		if placement == nil {
			return partGeometry{}
		}
		if len(visKeys) > 0 {
			id, err := scene3d.NewPlacement(scene3d.Vec{}, scene3d.Vec{}, 1, "")
			if err == nil {
				visPlacement, err = id.WithPoses(visKeys)
			}
			if err != nil {
				p.r.diags.Errorf(ch.Pos, "check the visible time range", "%s", err)
				return partGeometry{}
			}
		}
	} else if len(visKeys) > 0 {
		placement, err = placement.WithPoses(visKeys)
		if err != nil {
			p.r.diags.Errorf(ch.Pos, "check the visible time range", "%s", err)
			return partGeometry{}
		}
	}
	if name == "" {
		return partGeometry{}
	}
	def := scope[name]
	if def == nil {
		p.r.diags.Errorf(ch.Args[0].Pos, "define or import this part before rendering", "unknown part %q", name)
		return partGeometry{}
	}
	allowed := placementProps
	for _, param := range def.Props {
		key, _, _ := strings.Cut(param.Key, ":")
		allowed += " " + key
	}
	props.propertyKeys(allowed)
	if p.active[def] {
		p.r.diags.Errorf(ch.Pos, "remove a use that refers back to an enclosing part", "cyclic use of part %q", name)
		return partGeometry{}
	}
	children := p.definition(def, ch, caller)
	if !p.reserve(ch, 1, len(children.objects)) {
		return partGeometry{}
	}
	placed := p.appendPlaced(nil, children.objects, placement, ch)
	if !props.bindJoint(placed, placement) {
		return partGeometry{}
	}
	if visPlacement != nil && placed != nil {
		placed = p.appendPlaced(nil, placed, visPlacement, ch)
	}
	return partGeometry{objects: placed, children: children.children}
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
	if len(ch.Children) == 0 {
		p.r.diags.Errorf(ch.Pos, "indent the objects to arrange around the axis", "empty radial")
		return partGeometry{}
	}
	at := props.vec("at", scene3d.Vec{})
	start := math.Mod(props.number("start", 0, -math.MaxFloat32, math.MaxFloat32), 360)
	children := p.children(ch, scope, nil)
	if !p.reserve(ch, count, len(children.objects)) {
		return partGeometry{}
	}
	geometry := partGeometry{
		objects:  make([]scene3d.Object, 0, count*len(children.objects)),
		children: make([]scene3d.LayoutNode, 0, count*len(children.children)),
	}
	for i := 0; i < count; i++ {
		angle := start + 360*float64(i)/float64(count)
		rotate := scene3d.Vec{X: axis.X * angle, Y: axis.Y * angle, Z: axis.Z * angle}
		frame, err := scene3d.NewPlacement(at, rotate, 1, "")
		if err != nil {
			p.r.diags.Errorf(ch.Pos, "check the radial transform", "cannot place radial: %v", err)
			return partGeometry{}
		}
		geometry.objects = p.appendPlaced(geometry.objects, children.objects, frame, ch)
		if geometry.objects == nil {
			return partGeometry{}
		}
		geometry.children = append(geometry.children, children.children...)
	}
	return geometry
}
