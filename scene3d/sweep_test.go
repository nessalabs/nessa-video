package scene3d

import (
	"math"
	"strings"
	"testing"
)

func TestStraightSweepAndExtrusionEncloseSameHollowProfile(t *testing.T) {
	outer := []Point2{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}
	holes := [][]Point2{{{-.5, -.5}, {.5, -.5}, {.5, .5}, {-.5, .5}}}
	p, err := NewPath([]Vec{{Z: -1}, {Z: 1}})
	if err != nil {
		t.Fatal(err)
	}
	swept, err := p.Sweep(outer, holes, Vec{})
	if err != nil {
		t.Fatal(err)
	}
	plate, err := Extrude(outer, holes, 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []*Mesh{swept, plate} {
		volume := 0.
		edges := map[[2]Vec]int{}
		for _, f := range m.faces {
			a, b, c := m.vertices[f[0]], m.vertices[f[1]], m.vertices[f[2]]
			n := b.Position.sub(a.Position).cross(c.Position.sub(a.Position))
			if n.dot(a.Normal) <= 0 {
				t.Fatal("inverted or degenerate swept triangle")
			}
			volume += a.Position.dot(n) / 6
			for i := range 3 {
				edges[[2]Vec{m.vertices[f[i]].Position, m.vertices[f[(i+1)%3]].Position}]++
			}
		}
		for e, count := range edges {
			if count != 1 || edges[[2]Vec{e[1], e[0]}] != 1 {
				t.Fatalf("open or duplicated edge %v", e)
			}
		}
		if math.Abs(volume-6) > 1e-10 {
			t.Fatalf("hollow volume %g", volume)
		}
	}
}

func TestSweepKeepsChosenUpAndProfileThroughBend(t *testing.T) {
	path, err := NewPath([]Vec{{}, {Z: 1}, {X: .3, Z: 2}, {X: 1, Z: 2.8}})
	if err != nil {
		t.Fatal(err)
	}
	outline := []Point2{{-.2, 0}, {.2, 0}, {.2, .5}, {-.2, .5}}
	m, err := path.Sweep(outline, nil, Vec{Y: 1})
	if err != nil {
		t.Fatal(err)
	}
	first := m.vertices[4:8]
	for i, p := range outline {
		if first[i].Position != (Vec{X: p.X, Y: p.Y}) {
			t.Fatalf("start vertex %d: %+v", i, first[i].Position)
		}
	}
	for i := 0; i < 4; i++ {
		got := m.vertices[i].Position.sub(path.Point(1))
		if math.Abs(got.Y-outline[i].Y) > 1e-10 || math.Abs(got.dot(got)-outline[i].X*outline[i].X-outline[i].Y*outline[i].Y) > 1e-10 {
			t.Fatalf("end profile twisted or scaled at vertex %d: %+v", i, got)
		}
	}
	if _, err = path.Sweep(outline, nil, Vec{Z: 1}); err == nil || !strings.Contains(err.Error(), "parallel") {
		t.Fatalf("invalid up: %v", err)
	}
}
