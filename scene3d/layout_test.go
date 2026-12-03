package scene3d

import (
	"math"
	"testing"
)

func TestLayoutProjectionConservativeAtNearPlaneAndSkipsUnreferencedVertices(t *testing.T) {
	w := NewWorld()
	w.Camera = Camera{Eye: Vec{}, Target: Vec{Z: -1}, FOV: 90}
	m, err := NewMesh([]Vertex{{Position: Vec{-.5, -.5, -1}}, {Position: Vec{.5, -.5, -1}}, {Position: Vec{0, .5, -1}}, {Position: Vec{9e6, 9e6, 9e6}}}, []face{{0, 1, 2}})
	if err != nil {
		t.Fatal(err)
	}
	triangle := NewObject(m)
	crossing, behind := NewObject(Primitive("box")), NewObject(Primitive("box"))
	crossing.Scale = Vec{.2, .2, .2}
	behind.At.Z = 2
	w.Objects = []Object{triangle, crossing, behind, NewObject(&Mesh{})}
	projector := new(LayoutProjector)
	rows, err := projector.Project(w, 200, 200, 0)
	if err != nil {
		t.Fatal(err)
	}
	r := rows[0]
	if r.Visibility != "in-frame" || math.Abs(r.X-50) > 1e-8 || math.Abs(r.Y-50) > 1e-8 || math.Abs(r.W-100) > 1e-8 || math.Abs(r.H-100) > 1e-8 {
		t.Fatalf("unused authoring vertex changed projected limits: %+v", r)
	}
	r = rows[1]
	if r.Visibility != "partial" || r.X != 0 || r.Y != 0 || r.W != 200 || r.H != 200 {
		t.Fatalf("near plane cross section was not clipped to viewport: %+v", r)
	}
	if rows[2].Visibility != "offscreen" || rows[3].Visibility != "offscreen" {
		t.Fatal("reported an empty or rear mesh in frame", rows)
	}
	if len(projector.local) != 2 {
		t.Fatal("shared boxes should cache their local geometry only once")
	}
}

func TestProjectedGroupFollowsMirroredAssemblyAndCamera(t *testing.T) {
	w := NewWorld()
	w.Camera = Camera{Eye: Vec{Z: 8}, FOV: 38, Orbit: 45}
	mesh := NewObject(Primitive("box"))
	mesh.At.X = 1
	mesh.Scale = Vec{.5, .7, .8}
	frame, err := NewPlacement(Vec{}, Vec{}, 2, "x")
	if err != nil {
		t.Fatal(err)
	}
	copy, err := frame.Apply(mesh)
	if err != nil {
		t.Fatal(err)
	}
	group := &LayoutGroup{ID: "both", Label: "assembly", Kind: "part"}
	mesh.LayoutGroup, copy.LayoutGroup = group, group
	w.Objects = []Object{mesh, copy}
	p := new(LayoutProjector)
	a, err := p.Project(w, 320, 180, 0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := p.Project(w, 320, 180, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != 1 || a[0].X >= 130 || a[0].X+a[0].W <= 170 || a[0].ID != "both" || b[0].W >= a[0].W {
		t.Fatalf("unexpected group or static camera bounds: start %+v later %+v", a, b)
	}
	w.Style = Clay
	o := w.Objects[0]
	o.Bounce = 2
	w.Objects = []Object{o}
	start, _ := p.Project(w, 320, 180, 0)
	dropped, _ := p.Project(w, 320, 180, math.Sqrt(4/w.Gravity))
	if start[0].Y >= dropped[0].Y {
		t.Fatal("free-fall pose did not follow sample time")
	}
}

func TestExactComponentProjectsOnlyItsDrawRange(t *testing.T) {
	w := NewWorld()
	target := NewObject(Primitive("sphere"))
	other := NewObject(Primitive("box"))
	w.Objects = []Object{other, target}
	w.Layout = []LayoutNode{
		{Name: "box", Kind: "box", Label: "large", ObjectCount: 1},
		{Name: "sphere", Kind: "sphere", Label: "target", ObjectCount: 1},
	}
	p := new(LayoutProjector)
	rows, err := p.ProjectComponent(w, 320, 180, 0, "3d/sphere-1")
	if err != nil || len(rows) != 1 || rows[0].Visibility != "in-frame" {
		t.Fatalf("unexpected projection: %+v, %v", rows, err)
	}
	if len(p.local) != 1 {
		t.Fatal("projection read geometry outside the selected range")
	}
	if _, found := p.local[target.Mesh]; !found {
		t.Fatal("projection missed the selected mesh")
	}
	w.Layout[1].ObjectCount = 2
	if _, err := p.ProjectComponent(w, 320, 180, 0, "target"); err == nil {
		t.Fatal("accepted an invalid public layout range")
	}
}
