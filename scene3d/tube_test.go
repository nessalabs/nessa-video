package scene3d

import (
	"image/color"
	"math"
	"testing"
)

func meshBounds(m *Mesh) (lo, hi Vec) {
	lo = m.vertices[0].Position
	hi = lo
	for _, v := range m.vertices[1:] {
		lo = Vec{min(lo.X, v.Position.X), min(lo.Y, v.Position.Y), min(lo.Z, v.Position.Z)}
		hi = Vec{max(hi.X, v.Position.X), max(hi.Y, v.Position.Y), max(hi.Z, v.Position.Z)}
	}
	return lo, hi
}

func assertValidMeshGeometry(t *testing.T, m *Mesh) {
	t.Helper()
	if m == nil || len(m.vertices) == 0 || len(m.faces) == 0 {
		t.Fatal("mesh is empty")
	}
	for i, v := range m.vertices {
		if !v.Position.valid() || !v.Normal.valid() {
			t.Fatalf("vertex %d has invalid position or normal: %+v", i, v)
		}
		nLen := math.Sqrt(v.Normal.dot(v.Normal))
		if math.Abs(nLen-1) > 1e-6 {
			t.Fatalf("vertex %d normal is not unit length: len=%g, n=%v", i, nLen, v.Normal)
		}
		if math.IsNaN(v.U) || math.IsNaN(v.V) || v.U < -1e-9 || v.U > 1+1e-9 || v.V < -1e-9 || v.V > 1+1e-9 {
			t.Fatalf("vertex %d has out-of-range UV (%g, %g)", i, v.U, v.V)
		}
	}
	for i, f := range m.faces {
		a, b, c := m.vertices[f[0]], m.vertices[f[1]], m.vertices[f[2]]
		fn := b.Position.sub(a.Position).cross(c.Position.sub(a.Position))
		if math.Sqrt(fn.dot(fn)) <= 1e-12 {
			t.Fatalf("face %d is degenerate", i)
		}
		avgN := a.Normal.add(b.Normal).add(c.Normal)
		if fn.dot(avgN) <= 0 {
			t.Fatalf("face %d winding opposes vertex normals: faceNormal=%v avgNormal=%v", i, fn, avgN)
		}
	}
}

func TestTubeStraightAndCurvedGeometry(t *testing.T) {
	// 1. Straight vertical tube (exercises orthoBasis +Y fallback).
	straight, err := Tube([]Vec{{0, -1, 0}, {0, 2, 0}}, 0.25, 16)
	if err != nil {
		t.Fatal(err)
	}
	assertValidMeshGeometry(t, straight)
	lo, hi := meshBounds(straight)
	if math.Abs(lo.Y-(-1)) > 1e-9 || math.Abs(hi.Y-2) > 1e-9 {
		t.Fatalf("straight tube Y bounds = [%g, %g], want [-1, 2]", lo.Y, hi.Y)
	}
	if math.Abs(lo.X-(-0.25)) > 1e-9 || math.Abs(hi.X-0.25) > 1e-9 || math.Abs(lo.Z-(-0.25)) > 1e-9 || math.Abs(hi.Z-0.25) > 1e-9 {
		t.Fatalf("straight tube XZ bounds = [%g..%g, %g..%g], want [-0.25..0.25]", lo.X, hi.X, lo.Z, hi.Z)
	}

	// 2. Smooth 3D curved Catmull-Rom tube (helix-like bend).
	pts := []Vec{
		{-2, 0, 0},
		{-0.5, 1.2, 0.8},
		{0.8, -0.4, 1.0},
		{2, 0.5, -0.5},
	}
	curved, err := Tube(pts, 0.15, 12)
	if err != nil {
		t.Fatal(err)
	}
	assertValidMeshGeometry(t, curved)
	// Smooth subdivision should produce significantly more vertices than 4 raw control points.
	if len(curved.vertices) <= 4*(12+1) {
		t.Fatalf("expected Catmull-Rom subdivision, got only %d vertices", len(curved.vertices))
	}

	// 3. Invalid inputs.
	badCases := []struct {
		name   string
		pts    []Vec
		radius float64
		sides  int
	}{
		{"too few points", []Vec{{0, 0, 0}}, 0.2, 8},
		{"duplicate adjacent", []Vec{{0, 0, 0}, {0, 0, 0}}, 0.2, 8},
		{"zero radius", []Vec{{0, 0, 0}, {1, 0, 0}}, 0, 8},
		{"negative radius", []Vec{{0, 0, 0}, {1, 0, 0}}, -0.1, 8},
		{"nan radius", []Vec{{0, 0, 0}, {1, 0, 0}}, math.NaN(), 8},
		{"too few sides", []Vec{{0, 0, 0}, {1, 0, 0}}, 0.2, 2},
		{"too many sides", []Vec{{0, 0, 0}, {1, 0, 0}}, 0.2, 2000},
		{"nan point", []Vec{{math.NaN(), 0, 0}, {1, 0, 0}}, 0.2, 8},
	}
	for _, tc := range badCases {
		if _, err := Tube(tc.pts, tc.radius, tc.sides); err == nil {
			t.Errorf("Tube(%s): expected error, got nil", tc.name)
		}
	}
}

func TestArrow3DGeometryAndClamping(t *testing.T) {
	// Long arrow along +X: length=4, radius=0.1 -> headRadius=0.22, headLen=min(0.35, 1.6)=0.35.
	longArrow, err := Arrow3D(Vec{0, 0, 0}, Vec{4, 0, 0}, 0.1, 16)
	if err != nil {
		t.Fatal(err)
	}
	assertValidMeshGeometry(t, longArrow)
	lo, hi := meshBounds(longArrow)
	if math.Abs(lo.X-0) > 1e-9 || math.Abs(hi.X-4) > 1e-9 {
		t.Fatalf("arrow X bounds = [%g, %g], want [0, 4]", lo.X, hi.X)
	}
	if math.Abs(hi.Y-0.22) > 1e-9 || math.Abs(lo.Y-(-0.22)) > 1e-9 {
		t.Fatalf("arrow Y bounds = [%g, %g], want [-0.22, 0.22]", lo.Y, hi.Y)
	}

	// Short arrow along +Y: length=1, radius=0.2 -> headLen clamped to 0.4*1 = 0.4 (neck at y=0.6).
	shortArrow, err := Arrow3D(Vec{0, 0, 0}, Vec{0, 1, 0}, 0.2, 16)
	if err != nil {
		t.Fatal(err)
	}
	assertValidMeshGeometry(t, shortArrow)
	foundNeckAt06 := false
	for _, v := range shortArrow.vertices {
		r := math.Hypot(v.Position.X, v.Position.Z)
		if math.Abs(r-0.44) < 1e-6 && math.Abs(v.Position.Y-0.6) < 1e-6 {
			foundNeckAt06 = true
			break
		}
	}
	if !foundNeckAt06 {
		t.Fatal("expected clamped cone base at y=0.6 with radius 0.44")
	}

	// Diagonal arrow.
	diag, err := Arrow3D(Vec{-1, -1, -1}, Vec{1, 2, 0.5}, 0.08, 12)
	if err != nil {
		t.Fatal(err)
	}
	assertValidMeshGeometry(t, diag)

	// Invalid inputs.
	for _, tc := range []struct {
		name     string
		from, to Vec
		radius   float64
		sides    int
	}{
		{"zero length", Vec{1, 2, 3}, Vec{1, 2, 3}, 0.1, 8},
		{"nan endpoint", Vec{math.NaN(), 0, 0}, Vec{1, 0, 0}, 0.1, 8},
		{"nonpositive radius", Vec{0, 0, 0}, Vec{1, 0, 0}, 0, 8},
		{"too few sides", Vec{0, 0, 0}, Vec{1, 0, 0}, 0.1, 2},
	} {
		if _, err := Arrow3D(tc.from, tc.to, tc.radius, tc.sides); err == nil {
			t.Errorf("Arrow3D(%s): expected error, got nil", tc.name)
		}
	}
}

func TestTubeAndArrow3DRender(t *testing.T) {
	tubeMesh, err := Tube([]Vec{{-1.5, -0.5, 0}, {0, 0.8, 0.4}, {1.5, -0.3, 0}}, 0.18, 16)
	if err != nil {
		t.Fatal(err)
	}
	arrowMesh, err := Arrow3D(Vec{-1.2, -0.8, 0.3}, Vec{1.2, 0.4, 0.3}, 0.1, 16)
	if err != nil {
		t.Fatal(err)
	}

	for _, style := range []Style{Cartoon, Clay} {
		w := NewWorld()
		w.Style = style
		w.ShadowSpan = 6
		w.Camera = Camera{Eye: Vec{0, 0.4, 5}, Target: Vec{0, 0, 0}, FOV: 42}

		tubeObj := NewObject(tubeMesh)
		tubeObj.Color = color.RGBA{46, 160, 196, 255}
		tubeObj.Texture = Stripes

		arrowObj := NewObject(arrowMesh)
		arrowObj.Color = color.RGBA{235, 95, 62, 255}
		arrowObj.Texture = Checker

		w.Objects = []Object{tubeObj, arrowObj}
		img := picture(new(Renderer), w, 0)
		nonBg := 0
		for y := range 120 {
			for x := range 160 {
				if img.RGBAAt(x, y) != w.Background {
					nonBg++
				}
			}
		}
		if nonBg < 200 {
			t.Fatalf("style %d: expected visible tube and arrow pixels, got %d", style, nonBg)
		}
	}
}
