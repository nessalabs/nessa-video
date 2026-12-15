package scene3d

import (
	"math"
	"testing"
)

func TestProfileGeometry(t *testing.T) {
	check := func(m *Mesh, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range m.vertices {
			if math.Abs(v.Normal.dot(v.Normal)-1) > 1e-9 || v.U < 0 || v.U > 1 || v.V < 0 || v.V > 1 {
				t.Fatalf("bad vertex %+v", v)
			}
		}
		for _, f := range m.faces {
			a, b, c := m.vertices[f[0]], m.vertices[f[1]], m.vertices[f[2]]
			normal := b.Position.sub(a.Position).cross(c.Position.sub(a.Position))
			if normal.dot(a.Normal.add(b.Normal).add(c.Normal)) <= 0 {
				t.Fatalf("winding disagrees with normals: %v", f)
			}
		}
	}
	check(BeveledBox(Vec{1, 2, 3}, .1, 4))
	check(Extrude([]Vec{{}, {Y: 2}, {1, 2, 0}, {1, 1, 0}, {2, 1, 0}, {X: 2}}, .5, .05))
	check(Sweep([]Vec{{}, {Y: 2}, {1, 3, 0}, {1, 3, 2}}, nil, .1, 16))
}

func TestAlongPath(t *testing.T) {
	frames, err := AlongPath([]Vec{{}, {Z: 1}, {3, 0, 1}}, 3, true)
	if err != nil || frames[1].origin != (Vec{1, 0, 1}) || frames[1].axes.z != (Vec{X: 1}) {
		t.Fatalf("path spacing: %v %v", frames, err)
	}
}

func TestProfileErrors(t *testing.T) {
	for _, p := range [][]Vec{{}, {{}, {X: 1}, {Y: 1}, {1, 1, 0}}, {{}, {X: 1}, {X: 2}}} {
		if _, err := Extrude(p, 1, 0); err == nil {
			t.Errorf("accepted %v", p)
		}
	}
	if _, err := Sweep([]Vec{{}, {Y: 1}, {}}, nil, .2, 8); err == nil {
		t.Fatal("accepted reversal")
	}
	if _, err := BeveledBox(Vec{1, 2, 3}, .5, 4); err == nil {
		t.Fatal("accepted collapsed bevel")
	}
}
