package scene3d

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func TestExtrudeConcaveOutlineAndMultipleOpeningsAreClosed(t *testing.T) {
	outer := []Point2{{0, 0}, {5, 0}, {5, 3}, {3, 3}, {3, 2}, {0, 2}}
	holes := [][]Point2{
		{{.3, .4}, {1.3, .4}, {1.3, 1.4}, {.3, 1.4}},
		{{3.5, .5}, {4.5, .5}, {4, 1.5}},
	}
	slices.Reverse(outer)
	m, err := Extrude(outer, holes, .4)
	if err != nil {
		t.Fatal(err)
	}
	var volume float64
	type edge struct{ a, b Vec }
	edges := map[edge]int{}
	for _, f := range m.faces {
		a, b, c := m.vertices[f[0]], m.vertices[f[1]], m.vertices[f[2]]
		normal := b.Position.sub(a.Position).cross(c.Position.sub(a.Position))
		if normal.dot(a.Normal) <= 0 || normal.dot(b.Normal) <= 0 || normal.dot(c.Normal) <= 0 {
			t.Fatal("zero-area or inverted face", f)
		}
		volume += a.Position.dot(normal) / 6
		for i, index := range f {
			edges[edge{m.vertices[index].Position, m.vertices[f[(i+1)%3]].Position}]++
		}
	}
	for e, n := range edges {
		if n != 1 || edges[edge{e.b, e.a}] != 1 {
			t.Fatalf("open or repeated edge %+v", e)
		}
	}
	if want := (12. - 1. - .5) * .4; math.Abs(volume-want) > 1e-10 {
		t.Errorf("volume %g, want %g", volume, want)
	}
}

func TestExtrudeDiagnosesInvalidProfiles(t *testing.T) {
	box := []Point2{{0, 0}, {4, 0}, {4, 4}, {0, 4}}
	for _, tc := range []struct {
		name  string
		outer []Point2
		holes [][]Point2
		depth float64
		want  string
	}{
		{"self-cross", []Point2{{0, 0}, {2, 2}, {0, 2}, {2, 0}}, nil, 1, "crosses"},
		{"return over edge", []Point2{{0, 0}, {2, 0}, {1, 0}, {0, 2}}, nil, 1, "crosses"},
		{"touching", box, [][]Point2{{{0, 1}, {1, 1}, {1, 2}}}, .2, "touches"},
		{"outside", box, [][]Point2{{{5, 1}, {6, 1}, {6, 2}}}, .2, "inside"},
		{"holes overlap", box, [][]Point2{{{1, 1}, {3, 1}, {2, 3}}, {{2, .5}, {3, 2}, {2, 2}}}, .2, "touches"},
		{"nested holes", box, [][]Point2{{{.5, .5}, {3.5, .5}, {2, 3.5}}, {{1.8, 1.3}, {2.2, 1.3}, {2, 1.6}}}, .2, "nested"},
		{"bad depth", box, nil, 0, "depth"},
		{"invalid point", []Point2{{0, 0}, {1, 0}, {0, math.NaN()}}, nil, 1, "finite"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := Extrude(tc.outer, tc.holes, tc.depth)
			if m != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestExtrudeAllowsExplicitClosureAndSmallParts(t *testing.T) {
	for _, size := range []float64{1e-6, 1, 1e3} {
		outer := []Point2{{0, 0}, {size, 0}, {size, size}, {0, size}, {0, 0}}
		holes := [][]Point2{{{.2 * size, .2 * size}, {.6 * size, .2 * size}, {.6 * size, .6 * size}, {.2 * size, .6 * size}}}
		m, err := Extrude(outer, holes, .1*size)
		if err != nil {
			t.Fatal(size, err)
		}
		var area float64
		for _, f := range m.faces {
			a, b, c := m.vertices[f[0]], m.vertices[f[1]], m.vertices[f[2]]
			if a.Normal.Z == 1 {
				area += b.Position.sub(a.Position).cross(c.Position.sub(a.Position)).Z / 2
			}
		}
		if math.Abs(area/(size*size)-.84) > 1e-12 {
			t.Errorf("size %g: cap area %g", size, area)
		}
	}
}

func TestExtrudeReportsContactInAuthoredRingOrder(t *testing.T) {
	// Deliberately clockwise with an explicit closing point. Winding reversal
	// for the caps must not change the edge numbers in the author's diagnostic.
	outline := []Point2{{0, 0}, {0, 4}, {4, 4}, {4, 0}, {0, 0}}
	hole := []Point2{{3, 1}, {5, 1}, {3.5, 2}}
	_, err := Extrude(outline, [][]Point2{hole}, .1)
	if err == nil || !strings.Contains(err.Error(), "hole 1 edge 1 meets outline edge 3 at local XY (4, 1)") {
		t.Fatalf("missing authored edges and intersection point: %v", err)
	}
	a, b, c, d := Point2{1, 0}, Point2{3, 0}, Point2{0, 0}, Point2{2, 0}
	if hit, ok := crossing2(a, b, c, d); !ok || hit != (Point2{1, 0}) {
		t.Errorf("collinear witness %v %v", hit, ok)
	}
}
