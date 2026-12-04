package resolve

import (
	"image/color"
	"math"
	"strings"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

func outlinePair(text string) (scene3d.Point2, bool) {
	xs, ys, comma := strings.Cut(text, ",")
	x, okX := geometryNumber(xs)
	y, okY := geometryNumber(ys)
	return scene3d.Point2{X: x, Y: y}, comma && okX && okY
}

func (p worldProps) profileRing() ([]scene3d.Point2, bool) {
	if p.With || len(p.Children) != 0 || len(p.Args) == 0 {
		p.r.diags.Errorf(p.Pos, "give XY pairs on one row, or circle radius=.2", "invalid %s contour", p.Kind)
		return nil, false
	}
	p.uniqueProps()
	var ring []scene3d.Point2
	if p.Args[0].Text == "circle" {
		p.propertyKeys("radius sides at scale")
		raw, _ := p.Prop("radius")
		radius, ok := geometryNumber(raw)
		if len(p.Args) != 1 || !ok || radius <= 0 {
			p.r.diags.Errorf(p.Pos, "use circle at=X,Y radius=R with a positive radius", "invalid %s circle", p.Kind)
			return nil, false
		}
		sides := p.sides()
		if sides == 0 {
			return nil, false
		}
		for i := 0; i < sides; i++ {
			s, c := math.Sincos(2 * math.Pi * float64(i) / float64(sides))
			ring = append(ring, scene3d.Point2{X: radius * c, Y: radius * s})
		}
	} else {
		p.propertyKeys("at scale")
		for _, arg := range p.Args {
			point, ok := outlinePair(arg.Text)
			if !ok {
				p.r.diags.Errorf(arg.Pos, "write each point as X,Y in local metres", "invalid %s point %q", p.Kind, arg.Text)
				return nil, false
			}
			ring = append(ring, point)
		}
	}
	at, scale := scene3d.Point2{}, scene3d.Point2{X: 1, Y: 1}
	if raw, has := p.Prop("at"); has {
		var ok bool
		at, ok = outlinePair(raw)
		if !ok {
			p.bad("at", "use X,Y in local metres")
			return nil, false
		}
	}
	if raw, has := p.Prop("scale"); has {
		var ok bool
		scale, ok = outlinePair(raw)
		if !ok || scale.X <= 0 || scale.Y <= 0 {
			p.bad("scale", "use two positive factors X,Y")
			return nil, false
		}
	}
	for i, pt := range ring {
		ring[i] = scene3d.Point2{X: pt.X*scale.X + at.X, Y: pt.Y*scale.Y + at.Y}
	}
	return ring, true
}

func (r *resolver) extrudeParts(n *script.Node, base color.RGBA) []scene3d.ModelPart {
	raw, _ := n.Prop("depth")
	depth, ok := geometryNumber(raw)
	if !ok || depth <= 0 {
		r.diags.Errorf(n.Pos, "use depth=.1 for a plate ten centimetres thick", "extrude needs a positive depth")
		return nil
	}
	outer, holes, ok := (worldProps{n, r}).outlineRows()
	if !ok {
		return nil
	}
	m, err := scene3d.Extrude(outer, holes, depth)
	if err != nil {
		r.diags.Errorf(n.Pos, "check the contour coordinates, hole positions and depth", "invalid extrusion: %v", err)
		return nil
	}
	return []scene3d.ModelPart{{Mesh: m, Color: base}}
}

func (p worldProps) outlineRows() ([]scene3d.Point2, [][]scene3d.Point2, bool) {
	var outer []scene3d.Point2
	var holes [][]scene3d.Point2
	for _, ch := range p.Children {
		switch ch.Kind {
		case "outline", "hole":
			ring, ok := (worldProps{ch, p.r}).profileRing()
			if !ok {
				return nil, nil, false
			}
			if ch.Kind == "hole" {
				holes = append(holes, ring)
				continue
			}
			if outer != nil {
				p.r.diags.Errorf(ch.Pos, "use hole for an opening", "%s needs exactly one outline", p.Kind)
				return nil, nil, false
			}
			outer = ring
		default:
			p.r.diags.Errorf(ch.Pos, "use an outline row and optional hole rows", "unknown %s row %q", p.Kind, ch.Kind)
			return nil, nil, false
		}
	}
	if outer == nil {
		p.r.diags.Errorf(p.Pos, "add an outline row with XY pairs or circle radius=R", "%s needs an outline", p.Kind)
		return nil, nil, false
	}
	return outer, holes, true
}
