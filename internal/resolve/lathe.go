package resolve

import (
	"image/color"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

func (r *resolver) latheParts(n *script.Node, base color.RGBA) []scene3d.ModelPart {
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
	var paints []scene3d.SurfacePaint
	names := make(map[string]bool)
	for _, ch := range n.Children {
		if ch.Kind == "paint" {
			child := worldProps{ch, r}
			child.keys("y color")
			child.uniqueProps()
			band, ok := child.paintBand("lathe", "y", base)
			if !ok {
				return nil
			}
			paints = append(paints, band)
			continue
		}
		if ch.Kind != "point" {
			r.diags.Errorf(ch.Pos, "use point radius height or paint y=FROM,TO color=#RRGGBB", "unknown lathe row %q", ch.Kind)
			return nil
		}
		vals, ok := (worldProps{ch, r}).rimCoordinates(2, "use point radius height [name=lip]", names)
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
	parts, err := mesh.PaintHeight(base, paints)
	if err != nil {
		r.diags.Errorf(n.Pos, "check the paint ranges and surface complexity", "%v", err)
	}
	return parts
}
