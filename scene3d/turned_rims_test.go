package scene3d

import (
	"image/color"
	"math"
	"testing"
)

// Check the actual face edges, independently of the selector's parametric math.
func distanceToRingEdges(p Vec, parts []ModelPart, ringPlane func(Vec) bool) float64 {
	best := math.Inf(1)
	for _, part := range parts {
		for _, f := range part.Mesh.faces {
			for i, j := range f {
				a := part.Mesh.vertices[j].Position
				b := part.Mesh.vertices[f[(i+1)%3]].Position
				d := b.sub(a)
				if !ringPlane(a) || !ringPlane(b) || d.dot(d) == 0 {
					continue
				}
				u := min(1, max(0, p.sub(a).dot(d)/d.dot(d)))
				v := p.sub(a.add(d.mul(u)))
				best = min(best, math.Sqrt(v.dot(v)))
			}
		}
	}
	return best
}

func TestRimLiesOnPaintedFacets(t *testing.T) {
	for _, sides := range []int{8, 24, 64} {
		const angle = 142.0
		lathe, err := Lathe([]ProfilePoint{{.7, -.2}, {.83, .06}, {.74, .06}, {0, .06}}, sides, 0, 360)
		if err != nil {
			t.Fatal(err)
		}
		latheParts, err := lathe.PaintHeight(color.RGBA{}, []SurfacePaint{{Axis: "y", From: -.1, To: 0, Color: color.RGBA{R: 220}}})
		if err != nil {
			t.Fatal(err)
		}
		loftParts, err := NewLoft([]LoftSection{{-.4, .71, .8}, {.2, 1.4, .5}, {.6, .85, .6}}, sides, color.RGBA{}, []LoftPaint{{Axis: "angle", From: 133, To: 143, Color: color.RGBA{G: 190}}})
		if err != nil {
			t.Fatal(err)
		}
		for _, lathed := range []bool{true, false} {
			parts, selector := loftParts, "row:2"
			plane := func(p Vec) bool { return p.Z == .2 }
			if lathed {
				parts, selector = latheParts, "top"
				plane = func(p Vec) bool { return p.Y == .06 }
			}
			for _, part := range parts {
				o := Object{Mesh: part.Mesh, Scale: Vec{1, 1, 1}}
				p, err := o.RimPoint(selector, angle)
				if err != nil {
					t.Fatal(err)
				}
				d := distanceToRingEdges(p, parts, plane)
				if d > 1e-12 {
					t.Fatalf("%d sides lathe=%v, gap %g m", sides, lathed, d)
				}
				got := math.Atan2(p.Y/.5, p.X/1.4) / radians
				if lathed {
					got = math.Atan2(p.X, p.Z) / radians
					if math.Hypot(p.X, p.Z) < .75 {
						t.Fatalf("top selected inner cap ring: %v", p)
					}
				}
				if math.Abs(got-angle) > 1e-10 {
					t.Fatalf("selected wrong angle: %g", got)
				}
			}
		}
	}
}
