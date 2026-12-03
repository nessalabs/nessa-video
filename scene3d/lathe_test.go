package scene3d

import (
	"math"
	"testing"
)

func TestLathePartialTurnFollowsAngleAndProfile(t *testing.T) {
	m, err := Lathe([]ProfilePoint{{1, 0}, {2, 1}}, 8, 0, 90)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.vertices) != 18 || len(m.faces) != 16 {
		t.Fatalf("unexpected topology %d / %d", len(m.vertices), len(m.faces))
	}
	start, end := m.vertices[0], m.vertices[17]
	if start.Position != (Vec{Z: 1}) || end.Position.sub(Vec{2, 1, 0}).dot(end.Position.sub(Vec{2, 1, 0})) > 1e-16 {
		t.Fatalf("profile endpoints: %v, %v", start, end)
	}
	if math.Abs(start.Normal.Z-1/math.Sqrt2) > 1e-10 || start.Normal.Y >= 0 {
		t.Fatalf("wrong surface normal %v", start.Normal)
	}
	f := m.faces[0]
	a, b, c := m.vertices[f[0]], m.vertices[f[1]], m.vertices[f[2]]
	if b.Position.sub(a.Position).cross(c.Position.sub(a.Position)).dot(a.Normal) <= 0 {
		t.Fatal("inside-out face")
	}
}
