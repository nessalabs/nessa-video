package scene3d

import (
	"math"
	"testing"
)

func TestTriangleClearanceFeatures(t *testing.T) {
	base := surfaceTriangle{{0, 0, 0}, {4, 0, 0}, {0, 4, 0}}
	for _, tc := range []struct {
		name string
		a, b surfaceTriangle
		dist float64
	}{
		{"vertex over face", base, surfaceTriangle{{1, 1, 2}, {1.2, 1.4, 3}, {1, 1.5, 3}}, 2},
		{"edge through face", base, surfaceTriangle{{1, 1, -1}, {1, 1, 1}, {1, 1.5, 1}}, 0},
		{"coplanar crossing edges", base, surfaceTriangle{{-1, 2, 0}, {2, -1, 0}, {-1, -1, 0}}, 0},
		{"coplanar overlap", base, surfaceTriangle{{1, 1, 0}, {2, 1, 0}, {1, 2, 0}}, 0},
		{"slanted edge interiors", surfaceTriangle{{-2, 0, 0}, {2, 0, 0}, {0, -1, -1}}, surfaceTriangle{{0, -2, 1}, {0, 2, 1}, {1, 0, 2}}, 1},
		{"parallel edges with overlapping reach", surfaceTriangle{{0, 0, 0}, {10, 0, 0}, {0, -1, 0}}, surfaceTriangle{{4, 2, 0}, {5, 2, 0}, {4, 3, 0}}, 2},
		{"collapsed faces", surfaceTriangle{{}, {}, {}}, surfaceTriangle{{0, 2, 0}, {3, 2, 0}, {3, 2, 0}}, 2},
		{"disjoint with overlapping boxes", base, surfaceTriangle{{3, 3, 0}, {4, 3, 0}, {3, 4, 0}}, math.Sqrt(2)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, faces := range [][2]surfaceTriangle{{tc.a, tc.b}, {tc.b, tc.a}} {
				w := surfaceWitness{dist2: math.Inf(1)}
				w.triangles(faces[0], faces[1])
				if d := math.Sqrt(w.dist2); math.Abs(d-tc.dist) > 1e-12 {
					t.Fatalf("distance %g; want %g; witnesses %v %v", d, tc.dist, w.a, w.b)
				}
			}
		})
	}
}

func TestClearanceOnNestedShellsUsesBoundaryDistance(t *testing.T) {
	w := NewWorld()
	outer := NewObject(Primitive("box"))
	outer.Scale = Vec{3, 3, 3}
	inner := NewObject(Primitive("box"))
	w.Objects = []Object{outer, inner}
	w.Layout = []LayoutNode{{Name: "outer", ObjectCount: 1}, {Name: "inner", ObjectCount: 1}}
	q, err := w.NewClearanceQuery("outer", "inner")
	if err != nil {
		t.Fatal(err)
	}
	gap, err := q.At(0)
	if err != nil || gap.Gap != 1 {
		t.Errorf("nested clearance = %+v, %v", gap, err)
	}
}

func TestTriangleClearanceAcrossScales(t *testing.T) {
	// A vertex of B projects strictly inside A. No pair of edges gives
	// the correct answer, even when the face normal squared underflows.
	for _, scale := range []float64{1e-83, 1e-20, 1, 1e20, 1e76} {
		a := surfaceTriangle{{0, 0, 0}, {4, 0, 0}, {0, 4, 0}}
		b := surfaceTriangle{{1, 1, 1}, {1.2, 1.4, 2}, {1, 1.5, 2}}
		for i := range 3 {
			a[i] = a[i].mul(scale)
			b[i] = b[i].mul(scale)
		}
		w := surfaceWitness{dist2: math.Inf(1)}
		w.triangles(a, b)
		if ratio := math.Sqrt(w.dist2) / scale; math.IsNaN(ratio) || math.Abs(ratio-1) > 1e-12 {
			t.Fatalf("at %g × scale got %g × gap", scale, ratio)
		}
	}
}
