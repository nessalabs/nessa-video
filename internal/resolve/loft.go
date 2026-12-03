package resolve

import (
	"math"
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

func (p worldProps) sides() int {
	if v, ok := p.Prop("sides"); ok {
		sides, err := strconv.Atoi(v)
		if err != nil || sides < 3 || sides > 1024 {
			p.bad("sides", "use a whole number between 3 and 1024")
			return 0
		}
		return sides
	}
	return 32
}

// Geometry coordinates ultimately flow to the float32 depth and shadow buffers.
func geometryNumber(v string) (float64, bool) {
	x, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	f := float64(float32(x))
	return x, err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) && (x == 0 || f != 0)
}

func (p worldProps) coordinates(count int, hint string) ([]float64, bool) {
	if len(p.Args) != count || len(p.Props) != 0 || len(p.Children) != 0 || p.With {
		p.r.diags.Errorf(p.Pos, hint, "invalid %s", p.Kind)
		return nil, false
	}
	v := make([]float64, count)
	for i, arg := range p.Args {
		var ok bool
		v[i], ok = geometryNumber(arg.Text)
		if !ok {
			p.r.diags.Errorf(arg.Pos, hint, "invalid %s coordinate %q", p.Kind, arg.Text)
			return nil, false
		}
	}
	return v, true
}

func (p worldProps) interval(key string) (float64, float64, bool) {
	raw, exists := p.Prop(key)
	if !exists {
		p.r.diags.Errorf(p.Pos, "use two comma-separated numbers in increasing order", "missing %s range", key)
		return 0, 0, false
	}
	start, end, _ := strings.Cut(raw, ",")
	from, a := geometryNumber(start)
	to, b := geometryNumber(end)
	if !a || !b || from >= to {
		p.bad(key, "use two finite comma-separated numbers in increasing order")
		return 0, 0, false
	}
	return from, to, true
}

func (r *resolver) loftParts(n *script.Node) []scene3d.ModelPart {
	p := worldProps{n, r}
	sides := p.sides()
	if sides == 0 {
		return nil
	}
	base := p.color("color", scene3d.NewObject(nil).Color)
	var sections []scene3d.LoftSection
	var paints []scene3d.LoftPaint
	for _, ch := range n.Children {
		child := worldProps{ch, r}
		switch ch.Kind {
		case "section":
			v, ok := child.coordinates(3, "use section Z RADIUS_X RADIUS_Y")
			if !ok {
				return nil
			}
			if v[1] <= 0 || v[2] <= 0 {
				r.diags.Errorf(ch.Pos, "use positive X and Y radii in metres", "invalid section radii")
				return nil
			}
			if len(sections) > 0 && v[0] <= sections[len(sections)-1].Z {
				r.diags.Errorf(ch.Pos, "place sections in increasing Z order", "section Z must increase")
				return nil
			}
			sections = append(sections, scene3d.LoftSection{Z: v[0], RadiusX: v[1], RadiusY: v[2]})
		case "paint":
			child.keys("z angle color")
			if len(ch.Children) != 0 {
				r.diags.Errorf(ch.Children[0].Pos, "place each paint directly under loft", "unexpected child of paint")
				return nil
			}
			_, hasZ := ch.Prop("z")
			_, hasAngle := ch.Prop("angle")
			if hasZ == hasAngle {
				r.diags.Errorf(ch.Pos, "use angle=FROM,TO or z=FROM,TO", "loft paint needs one range")
				return nil
			}
			if _, ok := ch.Prop("color"); !ok {
				r.diags.Errorf(ch.Pos, "give the band a color such as #FF8844", "loft paint needs color")
				return nil
			}
			axis := "z"
			if hasAngle {
				axis = "angle"
			}
			from, to, ok := child.interval(axis)
			if !ok {
				return nil
			}
			if hasAngle && (from < 0 || to > 360) {
				child.bad("angle", "use degrees in the range 0 to 360")
				return nil
			}
			paints = append(paints, scene3d.LoftPaint{Axis: axis, From: from, To: to, Color: child.color("color", base)})
		default:
			r.diags.Errorf(ch.Pos, "use section or paint inside loft", "unknown loft child %q", ch.Kind)
			return nil
		}
	}
	parts, err := scene3d.NewLoft(sections, sides, base, paints)
	if err != nil {
		r.diags.Errorf(n.Pos, "check the loft's cross-sections, sampling and paint ranges", "invalid loft: %v", err)
	}
	return parts
}
