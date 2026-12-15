package scene3d

import (
	"math"
	"testing"
)

func TestModifiedExtrudeCaps(t *testing.T) {
	points := []Vec{{X: 1}, {Y: 1}, {X: -1}, {Y: -1}}
	m, err := ModifiedExtrude(points, 4, -90, .5, 6)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []Vec{{1, 0, -2}, {0, -.5, 2}} {
		v := m.vertices[i*len(points)]
		d := v.Position.sub(want)
		if d.dot(d) > 1e-16 || v.Normal.Z != float64(2*i-1) {
			t.Fatalf("cap %d: %+v", i, v)
		}
	}
	for _, v := range m.vertices {
		if math.Abs(v.Normal.dot(v.Normal)-1) > 1e-8 || v.U < 0 || v.U > 1 || v.V < 0 || v.V > 1 {
			t.Fatal(v)
		}
	}
	for _, steps := range []int{-1, 0, 4096} {
		if _, err := ModifiedExtrude(points, 1, 45, 1, steps); err == nil {
			t.Error(steps)
		}
	}
}
