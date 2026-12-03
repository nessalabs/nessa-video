package scene3d

import (
	"bytes"
	"image"
	"math"
	"testing"
)

func cutTestObject(t *testing.T, positions []Vec, faces []face) Object {
	t.Helper()
	vertices := make([]Vertex, len(positions))
	// Vary illumination linearly on the triangle, so the pre-cut mesh has
	// the same Gouraud lighting and UVs as interpolating the original edges.
	sun := (Vec{1, 1, .6}).unit()
	tangent := sun.cross(Vec{Y: 1}).unit()
	for i, p := range positions {
		dot := .38 + .17*p.X + .11*p.Y
		normal := sun.mul(dot).add(tangent.mul(math.Sqrt(1 - dot*dot)))
		vertices[i] = Vertex{Position: p, Normal: normal, U: .43*p.X + .27*p.Y + .11, V: .32*p.Y - .17*p.Z}
	}
	m, err := NewMesh(vertices, faces)
	if err != nil {
		t.Fatal(err)
	}
	o := NewObject(m)
	o.Texture = Checker
	return o
}

func TestCutXMatchesManuallyClippedTexturedTriangles(t *testing.T) {
	// The camera is oblique to the cut. Two vertices survive and require a quad.
	a, b, c := Vec{-1, -.8, 0}, Vec{1, -.8, 1}, Vec{-1, 1, -.6}
	tri := cutTestObject(t, []Vec{a, b, c}, []face{{0, 1, 2}})
	quad := cutTestObject(t, []Vec{a, a.add(b).mul(.5), b.add(c).mul(.5), c}, []face{{0, 1, 2}, {0, 2, 3}})
	w := NewWorld()
	w.Camera = Camera{Eye: Vec{1.4, 1.5, 4}, Target: Vec{X: -.4}, FOV: 48}
	w.Style = Clay
	w.ShadowSpan = 7
	ground := NewObject(Primitive("plane"))
	ground.At = Vec{-2, -1.1, 0}
	ground.Scale = Vec{4, 1, 4}
	w.Objects = []Object{ground, quad}
	expected := new(Renderer)
	// The discarded object would cast a shadow into the retained side.
	discarded := NewObject(Primitive("sphere"))
	discarded.At = Vec{.8, .5, 0}
	w.Light = Vec{1, 1, .6}
	want := picture(expected, w, 0)
	w.Objects = []Object{ground, tri, discarded}
	x := 0.0
	actual := &Renderer{CutX: &x}
	got := picture(actual, w, 0)
	if !bytes.Equal(want.Pix, got.Pix) {
		t.Fatal("cut geometry or checker UVs differ from the pre-cut model")
	}
	if len(expected.shadow.depth) == 0 || len(actual.shadow.depth) != len(expected.shadow.depth) {
		t.Fatal("missing shadow map")
	}
	for i, wantZ := range expected.shadow.depth {
		if math.Abs(float64(actual.shadow.depth[i])-float64(wantZ)) > 1e-5 {
			t.Fatalf("shadow texel %d received discarded geometry: got %g, want %g", i, actual.shadow.depth[i], wantZ)
		}
	}
}

func TestCutXAndNearPlaneRetainInteriorWithAllCornersOutside(t *testing.T) {
	// A is behind the camera. B and C are in front, but beyond the X cut.
	a, b, c := Vec{-.5, 0, .125}, Vec{.25, -.35, -1}, Vec{.25, .35, -1}
	w := NewWorld()
	w.Style = Clay
	w.Camera = Camera{Eye: Vec{}, Target: Vec{Z: -1}, FOV: 64}
	w.Light = Vec{1, 1, .6}
	w.Objects = []Object{cutTestObject(t, []Vec{a, b, c}, []face{{0, 1, 2}})}
	x := 0.0
	got := picture(&Renderer{CutX: &x}, w, 0)
	// Match polygon order, starting where C -> A intersects the cut.
	edge := func(p Vec) Vec { return p.add(a.sub(p).mul(1.0 / 3)) }
	w.Objects = []Object{cutTestObject(t, []Vec{edge(c), a, edge(b)}, []face{{0, 1, 2}})}
	want := picture(new(Renderer), w, 0)
	if got.RGBAAt(60, 60) == w.Background || !bytes.Equal(want.Pix, got.Pix) {
		t.Fatal("lost the visible area where the near and X half-spaces overlap")
	}
}

func TestObjectAtUsesCutDepthAndDestinationBounds(t *testing.T) {
	w := NewWorld()
	w.Camera = Camera{Eye: Vec{X: 4}, FOV: 40}
	front, rear := NewObject(Primitive("box")), NewObject(Primitive("sphere"))
	front.At.X = 1.2
	rear.At.X = -.7
	front.Inspect, rear.Inspect = "front", "interior"
	w.Objects = []Object{front, rear}
	img := image.NewRGBA(image.Rect(9, 13, 109, 89))
	r := &Renderer{EnablePicking: true}
	draw := func() {
		t.Helper()
		if err := r.Draw(img, w, 0); err != nil {
			t.Fatal(err)
		}
	}
	center := func(want int) {
		t.Helper()
		got, ok := r.ObjectAt(59, 51)
		if !ok || got != want {
			t.Fatalf("center picked %d (%v), want %d", got, ok, want)
		}
	}
	draw()
	center(0)
	whole := bytes.Clone(img.Pix)
	x := 2.0
	r.CutX = &x
	draw()
	if !bytes.Equal(whole, img.Pix) {
		t.Fatal("fully retained image differs from ordinary draw")
	}
	center(0)
	x = 0
	draw()
	center(1)
	for _, pt := range []image.Point{{9, 13}, {8, 51}, {109, 51}} {
		if _, ok := r.ObjectAt(pt.X, pt.Y); ok {
			t.Errorf("picked empty or out-of-bounds pixel %v", pt)
		}
	}
	x = -2
	draw()
	if _, ok := r.ObjectAt(59, 51); ok {
		t.Fatal("fully cut pixel still picks an object")
	}
	r.CutX = nil
	draw()
	center(0)
	if !bytes.Equal(whole, img.Pix) {
		t.Fatal("clearing the cut did not restore the original frame")
	}
	r.EnablePicking = false
	draw()
	if _, ok := r.ObjectAt(59, 51); ok || len(r.pickIDs) > 0 {
		t.Fatal("disabled picking retained an active selection buffer")
	}
}
