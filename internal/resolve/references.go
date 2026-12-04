package resolve

import (
	"math"
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

// References live in the coordinate system of one world, part variant or radial
// body. Resolve their fixed dependencies (path -> tube -> rim) before looking
// up consumers, so rearranging declarations never changes a binding.
type localReferences struct {
	instance  func(string) (namedInstance, bool)
	names     map[string]*script.Node
	paths     map[*script.Node]*scene3d.Path
	tubes     map[*script.Node]resolvedTube
	surfaces  map[*script.Node][]scene3d.Object
	landmarks map[string]scene3d.Vec
}

type resolvedTube struct {
	path            *scene3d.Path
	object          scene3d.Object
	sides           int
	radius, opening float64
}

func (r *resolver) localReferences(children []*script.Node) localReferences {
	var refs localReferences
	var pathMeshes, landmarks []*script.Node
	for _, n := range children {
		p := worldProps{n, r}
		var name string
		switch n.Kind {
		case "path", "landmark":
			if len(n.Args) != 1 || n.With || n.Args[0].Quoted || !identifierRE.MatchString(n.Args[0].Text) {
				r.diags.Errorf(n.Pos, "give one unquoted identifier, such as outlet", "%s needs a reference name", n.Kind)
				continue
			}
			name = n.Args[0].Text
		default:
			id, named := n.Prop("name")
			if n.Kind != "tube" && n.Kind != "sweep" {
				if !named || !surfaceKind(n.Kind) {
					continue
				}
				p.uniqueProps()
			}
			if named {
				if !identifierRE.MatchString(id) {
					p.bad("name", "give an identifier such as lumen")
				} else {
					name = id
				}
			}
		}
		if refs.names == nil {
			refs.names = make(map[string]*script.Node)
			refs.paths = make(map[*script.Node]*scene3d.Path)
			refs.tubes = make(map[*script.Node]resolvedTube)
			refs.surfaces = make(map[*script.Node][]scene3d.Object)
			refs.landmarks = make(map[string]scene3d.Vec)
		}
		if name != "" {
			if first := refs.names[name]; first != nil {
				r.diags.Errorf(n.Pos, "give each reference a unique name within this body", "duplicate reference %q (first declared at %s)", name, first.Pos)
				continue
			}
			refs.names[name] = n
		}
		switch n.Kind {
		case "path":
			p.propertyKeys("")
			if path := p.pathFromPoints(); path != nil {
				refs.paths[n] = path
			}
		case "tube", "sweep":
			pathMeshes = append(pathMeshes, n)
		case "landmark":
			landmarks = append(landmarks, n)
		default:
			refs.surfaces[n] = r.worldObject(n)
		}
	}
	for _, n := range pathMeshes {
		p := worldProps{n, r}
		if n.Kind == "sweep" {
			refs.surfaces[n] = p.resolveSweep(refs)
			continue
		}
		if tube, ok := p.resolveTube(refs); ok {
			refs.tubes[n] = tube
			refs.surfaces[n] = []scene3d.Object{tube.object}
		}
	}
	refs.resolveLandmarks(r, landmarks)
	return refs
}

func (p worldProps) pathFromPoints() *scene3d.Path {
	points := make([]scene3d.Vec, 0, len(p.Children))
	for _, row := range p.Children {
		if row.Kind != "point" {
			p.r.diags.Errorf(row.Pos, "indent point X Y Z under "+p.Kind, "unknown path row %q", row.Kind)
			return nil
		}
		xyz, ok := (worldProps{row, p.r}).coordinates(3, "use point X Y Z in metres")
		if !ok {
			return nil
		}
		points = append(points, scene3d.Vec{X: xyz[0], Y: xyz[1], Z: xyz[2]})
	}
	path, err := scene3d.NewPath(points)
	if err != nil {
		p.r.diags.Errorf(p.Pos, "supply distinct, finite path points", "invalid path: %v", err)
		return nil
	}
	return path
}

func (refs localReferences) lookup(p worldProps, key, kind string) *script.Node {
	name, ok := p.Prop(key)
	if !ok {
		p.r.diags.Errorf(p.Pos, "reference a "+kind+" declared in the same body", "%s needs %s=", p.Kind, key)
		return nil
	}
	node := refs.names[name]
	if node == nil || node.Kind != kind {
		p.bad(key, "reference a "+kind+" declared in the same body")
		return nil
	}
	return node
}

func (p worldProps) resolveTube(refs localReferences) (resolvedTube, bool) {
	p.keys("name path radius sides opening material color texture inspect description")
	p.uniqueProps()
	var path *scene3d.Path
	_, named := p.Prop("path")
	switch {
	case named && len(p.Children) > 0:
		p.r.diags.Errorf(p.Children[0].Pos, "choose the shared path= or the indented point rows", "tube has two path sources")
		return resolvedTube{}, false
	case named:
		path = refs.paths[refs.lookup(p, "path", "path")]
	case len(p.Children) > 0:
		path = p.pathFromPoints()
	default:
		p.r.diags.Errorf(p.Pos, "indent point X Y Z rows or use path=NAME", "tube needs a path")
	}
	if path == nil {
		return resolvedTube{}, false
	}
	sides := p.sides()
	radius := p.number("radius", .1, 0, math.MaxFloat32)
	opening := p.number("opening", 0, 0, 360)
	mesh, err := path.Tube(radius, sides, opening)
	if err != nil {
		p.r.diags.Errorf(p.Pos, "check the tube radius, opening and side count", "invalid tube: %v", err)
		return resolvedTube{}, false
	}
	return resolvedTube{path, p.pathObject(mesh), sides, radius, opening}, true
}

func (p worldProps) pathObject(mesh *scene3d.Mesh) scene3d.Object {
	object := scene3d.NewObject(mesh)
	surface, _ := p.surface(object.Color)
	surface.bind(&object)
	object.Color = surface.tint
	object.Texture = p.texture()
	object.Inspect, _ = p.Prop("inspect")
	object.Description, _ = p.Prop("description")
	return object
}

func (p worldProps) knotFraction(path *scene3d.Path, raw string) (float64, bool) {
	index, err := strconv.Atoi(raw)
	fraction, ok := path.KnotFraction(index)
	if err != nil || !ok {
		p.bad("knot", "choose a one-based index of a point declared on this path")
		return 0, false
	}
	return fraction, true
}

func (p worldProps) resolveLandmark(refs localReferences) (scene3d.Vec, bool) {
	p.uniqueProps()
	p.noChildren()
	if _, ok := p.Prop("at"); ok {
		p.propertyKeys("at")
		return p.vec("at", scene3d.Vec{}), true
	}
	if _, ok := p.Prop("along"); ok {
		p.propertyKeys("along fraction knot")
		path := refs.paths[refs.lookup(p, "along", "path")]
		if path == nil {
			return scene3d.Vec{}, false
		}
		if raw, ok := p.Prop("knot"); ok {
			if _, both := p.Prop("fraction"); both {
				p.bad("knot", "choose either an authored knot or a distance fraction")
				return scene3d.Vec{}, false
			}
			fraction, ok := p.knotFraction(path, raw)
			if !ok {
				return scene3d.Vec{}, false
			}
			return path.Point(fraction), true
		}
		if _, ok := p.Prop("fraction"); !ok {
			p.r.diags.Errorf(p.Pos, "use fraction=0 for the start or knot=2 for the second authored point", "path landmark needs a distance fraction or knot")
			return scene3d.Vec{}, false
		}
		return path.Point(p.number("fraction", 0, 0, 1)), true
	}
	name, _ := p.Prop("on")
	shape := refs.names[name]
	if objects, found := refs.surfaces[shape]; found && (shape.Kind != "tube" || p.hasSurfaceSelector()) {
		// Painted draw parts share the original authored mesh for every landmark.
		if len(objects) > 0 && objects[0].Mesh.Unpainted() != objects[0].Mesh {
			obj := objects[0]
			obj.Mesh = obj.Mesh.Unpainted()
			return p.surfaceLandmark(shape, []scene3d.Object{obj})
		}
		return p.surfaceLandmark(shape, objects)
	}
	tube, ok := refs.tubes[shape]
	if !ok {
		if _, found := p.Prop("on"); found {
			p.bad("on", "reference a named surface or tube in the same body")
		} else {
			p.r.diags.Errorf(p.Pos, "choose at=, along= or on=", "landmark needs a position or reference")
		}
		return scene3d.Vec{}, false
	}
	p.propertyKeys("on end knot angle")
	fraction := 1.0
	if raw, ok := p.Prop("knot"); ok {
		if _, both := p.Prop("end"); both {
			p.bad("knot", "choose either an authored knot or an end")
			return scene3d.Vec{}, false
		}
		fraction, ok = p.knotFraction(tube.path, raw)
		if !ok {
			return scene3d.Vec{}, false
		}
	} else if end, ok := p.Prop("end"); ok {
		switch end {
		case "start":
			fraction = 0
		case "end":
		default:
			p.bad("end", "use start or end to choose a rim")
			return scene3d.Vec{}, false
		}
	}
	angle := p.number("angle", tube.opening/2, -math.MaxFloat32, math.MaxFloat32)
	point, err := tube.path.TubeRim(fraction, tube.radius, angle, tube.sides, tube.opening)
	if err != nil {
		p.r.diags.Errorf(p.Pos, "choose an angle on the retained rim surface", "invalid landmark: %v", err)
		return scene3d.Vec{}, false
	}
	return point, true
}

// Resolve labels after named instances, including forward references. Local
// annotations paint above annotations inside their child components.
func (r *resolver) callouts(children []*script.Node, refs localReferences, instances map[string]namedInstance) []scene3d.Callout {
	var labels []scene3d.Callout
	for _, n := range children {
		if n.Kind == "callout" {
			if c, ok := r.callout(n, refs, instances); ok {
				labels = append(labels, c)
			}
		}
	}
	return labels
}

func (r *resolver) callout(n *script.Node, refs localReferences, instances map[string]namedInstance) (scene3d.Callout, bool) {
	p := worldProps{n, r}
	p.propertyKeys("target offset")
	p.uniqueProps()
	p.noChildren()
	if n.With || len(n.Args) != 1 || !n.Args[0].Quoted || strings.TrimSpace(n.Args[0].Text) == "" {
		r.diags.Errorf(n.Pos, `use callout "Label text" target=rim`, "callout needs one quoted label")
		return scene3d.Callout{}, false
	}
	target, ok := n.Prop("target")
	if !ok {
		r.diags.Errorf(n.Pos, "use target=rim or target=instance.tip", "callout needs target=")
		return scene3d.Callout{}, false
	}
	anchor, err := refs.anchor(target, instances)
	if err != nil {
		p.bad("target", err.Error())
		return scene3d.Callout{}, false
	}
	x, y := 64., -36.
	if raw, ok := p.Prop("offset"); ok {
		left, right, _ := strings.Cut(raw, ",")
		x, ok = geometryNumber(left)
		var yOK bool
		y, yOK = geometryNumber(right)
		if !ok || !yOK {
			p.bad("offset", "give a screen offset X,Y")
			return scene3d.Callout{}, false
		}
	}
	return scene3d.Callout{Text: n.Args[0].Text, Anchor: *anchor, OffsetX: x, OffsetY: y}, true
}

func (p worldProps) withFollow(placement *scene3d.Placement, refs localReferences) *scene3d.Placement {
	if len(p.Children) > 0 {
		p.r.diags.Errorf(p.Children[0].Pos, "choose a named path or explicit pose keys", "a path follower cannot also have pose keys")
		return nil
	}
	path := refs.paths[refs.lookup(p, "follow", "path")]
	if path == nil {
		return nil
	}
	duration, delay, ok := p.travelTiming("follow")
	if !ok {
		return nil
	}
	result, err := placement.WithFollow(path, duration, delay)
	if err != nil {
		p.r.diags.Errorf(p.Pos, "use a positive duration and nonnegative delay", "invalid path follower: %v", err)
		return nil
	}
	return result
}

// Paths and transfers interpret their travel interval on the same scene clock.
func (p worldProps) travelTiming(driver string) (duration, delay float64, ok bool) {
	raw, found := p.Prop("duration")
	if !found {
		p.r.diags.Errorf(p.Pos, "give the travel time, such as duration=4s", "%s needs duration", driver)
		return 0, 0, false
	}
	t, ok := p.r.duration(raw, p.Pos, false)
	if !ok {
		return 0, 0, false
	}
	duration = t.Seconds()
	if raw, found := p.Prop("delay"); found {
		t, ok = p.r.duration(raw, p.Pos, false)
		delay = t.Seconds()
	}
	return duration, delay, ok
}

// A property already exported by the part keeps its original meaning. A legacy
// component with a "follow" or "pin" input can still be used without edits.
func (p worldProps) instanceMotion(placement *scene3d.Placement, refs localReferences, def *script.Node, pins map[string]scene3d.Vec) *scene3d.Placement {
	modifier := func(key string) bool {
		_, set := p.Prop(key)
		_, prop := def.Prop(key)
		return set && !prop
	}
	follows, snaps := modifier("follow"), modifier("snap")
	allowed := placementProps + " as"
	for _, param := range def.Props {
		allowed += " " + param.Key
	}
	if follows {
		allowed += " follow duration delay"
	}
	if snaps {
		allowed += " snap pin aim toward"
	}
	p.propertyKeys(allowed)
	if len(p.Children) > 0 && p.Children[0].Kind == "do" {
		if len(p.Children) != 1 {
			p.r.diags.Errorf(p.Pos, "put one action or one pose track under this use", "mixed placement motions")
			return nil
		}
		body := p.r.expandAction(p.Children[0])
		if len(body) == 0 {
			return nil
		}
		use := *p.Node
		use.Children = body
		p.Node = &use
	}
	if len(p.Children) > 0 && (p.Children[0].Kind == "transfer" || p.Children[0].Kind == "locomote") {
		driver := worldProps{p.Children[0], p.r}
		if len(p.Children) != 1 || snaps || follows {
			p.r.diags.Errorf(p.Pos, "put the motion on its own under use", "%s cannot share a placement with another motion", driver.Kind)
			return nil
		}
		if driver.Kind == "locomote" {
			return driver.locomote(placement, refs)
		}
		return driver.withTransfer(placement, refs, pins)
	}
	if snaps {
		if follows {
			p.r.diags.Errorf(p.Pos, "use one placement driver per instance", "snap cannot be combined with follow")
			return nil
		}
		placement = p.withPoses(placement)
		if placement == nil {
			return nil
		}
		return p.withSnap(placement, refs, pins, modifier("pin"), modifier("aim"), modifier("toward"))
	}
	if follows {
		for _, key := range []string{"duration", "delay"} {
			_, supplied := p.Prop(key)
			if _, declared := def.Prop(key); supplied && declared {
				p.bad(key, "wrap the part in a new part to give the path and component independent timing")
				return nil
			}
		}
		return p.withFollow(placement, refs)
	}
	return p.withPoses(placement)
}
