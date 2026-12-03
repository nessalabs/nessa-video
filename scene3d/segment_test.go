package scene3d

import (
	"math"
	"strings"
	"testing"
)

func TestSegmentIntersectionInThreeDimensions(t *testing.T) {
	for _, scale := range []float64{1e-33, 1, 1e30} {
		for _, shift := range []Vec{{}, {X: 5, Y: -3, Z: 2}} {
			p := func(x, y, z float64) Vec { return (Vec{x, y, z}).add(shift).mul(scale) }
			a, b := Segment{p(-2, 1, 3), p(2, 3, -1)}, Segment{p(-1, 1, -1), p(1, 3, 3)}
			for _, edges := range [][2]Segment{{a, b}, {b, a}, {{a.End, a.Start}, b}, {{b.End, b.Start}, a}} {
				got, err := edges[0].Intersection(edges[1])
				if err != nil || !nearPathPoint(got, p(0, 2, 1), 2e-14*scale) {
					t.Fatalf("scale %g, edges %v: got %v, %v", scale, edges, got, err)
				}
			}
		}
	}
	// The sine of this angle is tiny, but these segments have one distinct crossing.
	s := Segment{Vec{}, Vec{X: 1}}
	p, err := s.Intersection(Segment{Vec{Y: -1e-26}, Vec{X: 1, Y: 1e-26}})
	if err != nil || p != (Vec{X: .5}) {
		t.Fatalf("shallow crossing: %v, %v", p, err)
	}
}

func TestSegmentIntersectionNeedsUniqueFiniteContact(t *testing.T) {
	a := Segment{Vec{}, Vec{X: 2}}
	for _, tc := range []struct {
		other Segment
		want  string
	}{{Segment{Vec{X: 1}, Vec{X: 1}}, "distinct endpoints"},
		{Segment{Vec{X: 3, Y: -1}, Vec{X: 3, Y: 1}}, "beyond"},
		{Segment{Vec{Y: .1}, Vec{X: 2, Y: .1}}, "parallel"},
		{Segment{Vec{X: 1}, Vec{X: 3}}, "overlap"},
		{Segment{Vec{X: 4}, Vec{X: 3}}, "disjoint"},
		{Segment{Vec{X: 1, Y: -1, Z: 1e-20}, Vec{X: 1, Y: 1, Z: 1e-20}}, "skew"},
		{Segment{Vec{X: math.NaN()}, Vec{X: 1}}, "finite"},
	} {
		if _, err := a.Intersection(tc.other); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("other %v: %v, want %q", tc.other, err, tc.want)
		}
	}
	for _, b := range []Segment{{Vec{X: 2}, Vec{X: 4}}, {Vec{X: 4}, Vec{X: 2}}, {Vec{X: 2, Z: 1}, Vec{X: 2}}} {
		if got, err := a.Intersection(b); err != nil || got != a.End {
			t.Errorf("endpoint contact %v: %v, %v", b, got, err)
		}
	}
}
