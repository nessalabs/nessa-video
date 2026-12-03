package resolve

import (
	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

func (r *resolver) latheParts(n *script.Node) []scene3d.ModelPart {
	p := worldProps{n, r}
	sides := p.sides()
	if sides == 0 {
		return nil
	}
	start, end := 0.0, 360.0
	if _, has := n.Prop("angle"); has {
		var ok bool
		start, end, ok = p.interval("angle")
		if !ok {
			return nil
		}
	}
	profile := make([]scene3d.ProfilePoint, 0, len(n.Children))
	for _, ch := range n.Children {
		if ch.Kind != "point" {
			r.diags.Errorf(ch.Pos, "use point radius height", "unknown lathe row %q", ch.Kind)
			return nil
		}
		vals, ok := (worldProps{ch, r}).coordinates(2, "use point radius height")
		if !ok {
			return nil
		}
		profile = append(profile, scene3d.ProfilePoint{Radius: vals[0], Height: vals[1]})
	}
	mesh, err := scene3d.Lathe(profile, sides, start, end)
	if err != nil {
		r.diags.Errorf(n.Pos, "check the lathe profile and sampling", "%v", err)
		return nil
	}
	return []scene3d.ModelPart{{Mesh: mesh, Color: scene3d.NewObject(mesh).Color}}
}
