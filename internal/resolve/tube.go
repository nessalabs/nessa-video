package resolve

import (
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

func (p worldProps) sidesDefault(def int) int {
	if v, ok := p.Prop("sides"); ok {
		sides, err := strconv.Atoi(v)
		if err != nil || sides < 3 || sides > 1024 {
			p.bad("sides", "use a whole number between 3 and 1024")
			return 0
		}
		return sides
	}
	return def
}

func (p worldProps) positiveNumber(key string, def float64) (float64, bool) {
	s, ok := p.Prop(key)
	if !ok {
		return def, true
	}
	v, ok := geometryNumber(s)
	if !ok || v <= 0 {
		p.bad(key, "use a positive finite number")
		return 0, false
	}
	return v, true
}

func (p worldProps) point3D() (scene3d.Vec, bool) {
	const hint = "use point x y z or point x,y,z"
	if len(p.Props) != 0 || len(p.Children) != 0 || p.With {
		p.r.diags.Errorf(p.Pos, hint, "invalid %s", p.Kind)
		return scene3d.Vec{}, false
	}
	if len(p.Args) == 3 {
		v, ok := p.coordinates(3, hint)
		if !ok {
			return scene3d.Vec{}, false
		}
		return scene3d.Vec{X: v[0], Y: v[1], Z: v[2]}, true
	}
	if len(p.Args) == 1 {
		parts := strings.Split(p.Args[0].Text, ",")
		if len(parts) == 3 {
			var v [3]float64
			for i, part := range parts {
				var ok bool
				v[i], ok = geometryNumber(part)
				if !ok {
					p.r.diags.Errorf(p.Args[0].Pos, hint, "invalid %s coordinate %q", p.Kind, p.Args[0].Text)
					return scene3d.Vec{}, false
				}
			}
			return scene3d.Vec{X: v[0], Y: v[1], Z: v[2]}, true
		}
	}
	p.r.diags.Errorf(p.Pos, hint, "invalid %s", p.Kind)
	return scene3d.Vec{}, false
}

func (r *resolver) tubeParts(n *script.Node) []scene3d.ModelPart {
	p := worldProps{n, r}
	sides := p.sidesDefault(16)
	if sides == 0 {
		return nil
	}
	radius, ok := p.positiveNumber("radius", 0.08)
	if !ok {
		return nil
	}
	points := make([]scene3d.Vec, 0, len(n.Children))
	for _, ch := range n.Children {
		if ch.Kind != "point" {
			r.diags.Errorf(ch.Pos, "use point x y z or point x,y,z", "unknown tube row %q", ch.Kind)
			return nil
		}
		pt, ok := (worldProps{ch, r}).point3D()
		if !ok {
			return nil
		}
		points = append(points, pt)
	}
	mesh, err := scene3d.Tube(points, radius, sides)
	if err != nil {
		r.diags.Errorf(n.Pos, "give at least two distinct 3D points with positive radius and 3–1024 sides", "%v", err)
		return nil
	}
	return []scene3d.ModelPart{{Mesh: mesh, Color: scene3d.NewObject(mesh).Color}}
}

func (r *resolver) arrow3DParts(n *script.Node) []scene3d.ModelPart {
	p := worldProps{n, r}
	sides := p.sidesDefault(16)
	if sides == 0 {
		return nil
	}
	radius, ok := p.positiveNumber("radius", 0.04)
	if !ok {
		return nil
	}
	if _, hasTo := n.Prop("to"); !hasTo {
		r.diags.Errorf(n.Pos, "give an endpoint such as to=1,0,0", "arrow3d needs to=")
		return nil
	}
	before := len(r.diags)
	from := p.vec("from", scene3d.Vec{})
	to := p.vec("to", scene3d.Vec{})
	if len(r.diags) > before {
		return nil
	}
	if from == to {
		r.diags.Errorf(n.Pos, "set from= and to= to different points", "arrow3d endpoints must be distinct")
		return nil
	}
	mesh, err := scene3d.Arrow3D(from, to, radius, sides)
	if err != nil {
		r.diags.Errorf(n.Pos, "check the arrow endpoints, radius and sides", "%v", err)
		return nil
	}
	return []scene3d.ModelPart{{Mesh: mesh, Color: scene3d.NewObject(mesh).Color}}
}
