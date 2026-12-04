package scene3d

import (
	"image/color"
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

func TestPaintHeightPreservesOriginalTriangleAndOverlappingTints(t *testing.T) {
	// UV and smooth normals vary independently, even on the original diagonal.
	v := []Vertex{
		{Vec{0, 0, 0}, Vec{1, 0, 0}, 0, 0},
		{Vec{1, 0, 0}, Vec{0, 1, 0}, 1, 0},
		{Vec{0, 1, 0}, Vec{0, 0, 1}, 0, 1},
	}
	m, err := NewMesh(v, [][3]int{{0, 1, 2}})
	if err != nil {
		t.Fatal(err)
	}
	base, blue, ivory := color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255}, color.RGBA{G: 255, A: 255}
	bands := []SurfacePaint{{"y", .15, .85, blue}, {"y", .32, .44, ivory}, {"y", 2, 3, ivory}}
	parts, err := m.PaintHeight(base, bands)
	if err != nil || len(parts) != 3 {
		t.Fatalf("parts=%d error=%v", len(parts), err)
	}
	area := 0.
	for _, p := range parts {
		if p.Mesh.Unpainted() != m {
			t.Fatal("lost authored landmark topology")
		}
		for _, v := range p.Mesh.vertices {
			want := Vec{1 - v.U - v.V, v.U, v.V}
			posDelta, normalDelta := v.Position.sub(Vec{v.U, v.V, 0}), v.Normal.sub(want)
			if posDelta.dot(posDelta) > 1e-24 || normalDelta.dot(normalDelta) > 1e-24 {
				t.Fatalf("vertex lost original interpolants: %+v", v)
			}
		}
		for _, f := range p.Mesh.faces {
			a, b, c := p.Mesh.vertices[f[0]].Position, p.Mesh.vertices[f[1]].Position, p.Mesh.vertices[f[2]].Position
			y := (a.Y + b.Y + c.Y) / 3
			want := base
			for _, band := range bands {
				if band.From <= y && y < band.To {
					want = band.Color
				}
			}
			if p.Color != want {
				t.Fatalf("wrong tint at y=%g: %v", y, p.Color)
			}
			area += b.sub(a).cross(c.sub(a)).Z / 2
		}
	}
	if math.Abs(area-.5) > 1e-12 {
		t.Fatalf("lost area or winding: %g", area)
	}
	// A film using paint entirely outside the surface keeps its indexed mesh.
	parts, err = m.PaintHeight(base, bands[2:])
	if err != nil || len(parts) != 1 || parts[0].Mesh != m {
		t.Fatal("outside paint retessellated the mesh")
	}
}
