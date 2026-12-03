package resolve

import (
	"math"
	"strings"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

// References live in the coordinate system of one world, part variant or radial
// body. Resolve their fixed dependencies (path -> tube -> rim) before looking
// up consumers, so rearranging declarations never changes a binding.
type localReferences struct {
	names     map[string]*script.Node
	paths     map[*script.Node]*scene3d.Path
	tubes     map[*script.Node]resolvedTube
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
	var tubes, landmarks []*script.Node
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
		case "tube":
			if id, ok := n.Prop("name"); ok {
				if !identifierRE.MatchString(id) {
					p.bad("name", "give an identifier such as lumen")
				} else {
					name = id
				}
			}
		default:
			continue
		}
		if refs.names == nil {
			refs.names = make(map[string]*script.Node)
			refs.paths = make(map[*script.Node]*scene3d.Path)
			refs.tubes = make(map[*script.Node]resolvedTube)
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
			if path := p.resolvePath(); path != nil {
				refs.paths[n] = path
			}
		case "tube":
			tubes = append(tubes, n)
		case "landmark":
			landmarks = append(landmarks, n)
		}
	}
	for _, n := range tubes {
		if tube, ok := (worldProps{n, r}).resolveTube(refs); ok {
			refs.tubes[n] = tube
		}
	}
	for _, n := range landmarks {
		if point, ok := (worldProps{n, r}).resolveLandmark(refs); ok {
			refs.landmarks[n.Args[0].Text] = point
		}
	}
	return refs
}

func (p worldProps) resolvePath() *scene3d.Path {
	p.propertyKeys("")
	points := make([]scene3d.Vec, 0, len(p.Children))
	for _, row := range p.Children {
		if row.Kind != "point" {
			p.r.diags.Errorf(row.Pos, "indent point X Y Z under path", "unknown path row %q", row.Kind)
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
	p.keys("name path radius sides opening color texture inspect description")
	p.uniqueProps()
	p.noChildren()
	path := refs.paths[refs.lookup(p, "path", "path")]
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
	object := scene3d.NewObject(mesh)
	object.Color = p.color("color", object.Color)
	object.Texture = p.texture()
	object.Inspect, _ = p.Prop("inspect")
	object.Description, _ = p.Prop("description")
	return resolvedTube{path, object, sides, radius, opening}, true
}

func (p worldProps) resolveLandmark(refs localReferences) (scene3d.Vec, bool) {
	p.uniqueProps()
	p.noChildren()
	if _, ok := p.Prop("at"); ok {
		p.propertyKeys("at")
		return p.vec("at", scene3d.Vec{}), true
	}
	if _, ok := p.Prop("along"); ok {
		p.propertyKeys("along fraction")
		path := refs.paths[refs.lookup(p, "along", "path")]
		if path == nil {
			return scene3d.Vec{}, false
		}
		if _, ok := p.Prop("fraction"); !ok {
			p.r.diags.Errorf(p.Pos, "use fraction=0 for the start or fraction=1 for the end", "path landmark needs a distance fraction")
			return scene3d.Vec{}, false
		}
		return path.Point(p.number("fraction", 0, 0, 1)), true
	}
	p.propertyKeys("on end angle")
	tube, ok := refs.tubes[refs.lookup(p, "on", "tube")]
	if !ok {
		return scene3d.Vec{}, false
	}
	fraction := 1.0
	if end, ok := p.Prop("end"); ok {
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
	raw, ok := p.Prop("duration")
	if !ok {
		p.r.diags.Errorf(p.Pos, "give the travel time, such as duration=4s", "follow needs duration")
		return nil
	}
	duration, ok := p.r.duration(raw, p.Pos, false)
	if !ok {
		return nil
	}
	delay := 0.
	if raw, ok := p.Prop("delay"); ok {
		t, ok := p.r.duration(raw, p.Pos, false)
		if !ok {
			return nil
		}
		delay = t.Seconds()
	}
	result, err := placement.WithFollow(path, duration.Seconds(), delay)
	if err != nil {
		p.r.diags.Errorf(p.Pos, "use a positive duration and nonnegative delay", "invalid path follower: %v", err)
		return nil
	}
	return result
}

func (refs localReferences) namedLandmark(p worldProps, key string) (scene3d.Vec, bool) {
	decl := refs.lookup(p, key, "landmark")
	if decl == nil {
		return scene3d.Vec{}, false
	}
	point, ok := refs.landmarks[decl.Args[0].Text]
	return point, ok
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
		allowed += " snap pin"
	}
	p.propertyKeys(allowed)
	if snaps {
		if follows {
			p.r.diags.Errorf(p.Pos, "use one placement driver per instance", "snap cannot be combined with follow")
			return nil
		}
		placement = p.withPoses(placement)
		if placement == nil {
			return nil
		}
		target, ok := refs.namedLandmark(p, "snap")
		if !ok {
			return nil
		}
		pin := scene3d.Vec{}
		if modifier("pin") {
			name, _ := p.Prop("pin")
			pin, ok = pins[name]
			if !ok {
				p.bad("pin", "choose a landmark declared directly in part "+def.Args[0].Text)
				return nil
			}
		}
		result, err := placement.Snap(target, pin)
		if err != nil {
			p.r.diags.Errorf(p.Pos, "check the snapped transform", "cannot snap part: %v", err)
			return nil
		}
		return result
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
