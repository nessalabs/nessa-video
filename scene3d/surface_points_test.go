package scene3d

import (
	"math"
	"testing"
)

func surfaceFixture(t *testing.T) Object {
	t.Helper()
	vertices := []Vertex{
		{Position: Vec{0, 0, 0}}, {Position: Vec{2, 0, 0}}, {Position: Vec{0, 2, 0}}, {Position: Vec{2, 2, 0}},
		{Position: Vec{40, 40, 40}}, // External files may include vertices absent from the triangle set.
	}
	mesh, err := NewMesh(vertices, [][3]int{{0, 1, 2}, {1, 3, 2}})
	if err != nil {
		t.Fatal(err)
	}
	o := NewObject(mesh)
	o.At, o.Scale, o.Rotate = Vec{1, 2, 3}, Vec{2, 3, .5}, Vec{0, 0, 90}
	return o
}

func TestSurfacePointsUseIndexedGeometryAndLocalAxes(t *testing.T) {
	o := surfaceFixture(t)
	check := func(want Vec) func(Vec, error) {
		t.Helper()
		return func(actual Vec, err error) {
			t.Helper()
			if d := actual.sub(want); err != nil || d.dot(d) > 1e-18 {
				t.Fatalf("expected %+v, got %+v (%v)", want, actual, err)
			}
		}
	}
	// Scale then rotate about Z then translate: x'=1-3y, y'=2+2x.
	check(Vec{-2, 6, 3})(BoundsPoint([]Object{o}, Vec{1, .5, 1}))
	check(Vec{-5, 2, 3})(o.VertexPoint(3))
	check(Vec{-3.5, 3, 3})(o.EdgePoint(3, 2, .25))
	check(Vec{-3.5, 5, 3})(o.TrianglePoint(2, Vec{.25, .5, .25}))
	check(Vec{1, 6, 3})(o.EdgePoint(1, 2, 1))
}

func TestSurfacePointValidation(t *testing.T) {
	o := surfaceFixture(t)
	check := func(label string) func(Vec, error) {
		return func(_ Vec, err error) {
			t.Helper()
			if err == nil {
				t.Fatalf("accepted %s", label)
			}
		}
	}
	check("non-edge diagonal")(o.EdgePoint(1, 4, .5))
	check("same vertex")(o.EdgePoint(1, 1, 0))
	check("out-of-range vertex")(o.VertexPoint(99))
	check("unused vertex")(o.VertexPoint(5))
	check("unbounded fraction")(o.EdgePoint(1, 2, 1.1))
	check("zero triangle")(o.TrianglePoint(0, Vec{1, 0, 0}))
	check("invalid weights")(o.TrianglePoint(1, Vec{.5, .25, .5}))
	check("negative weight")(o.TrianglePoint(1, Vec{.5, -.25, .75}))
	check("nonfinite bounds")(BoundsPoint([]Object{o}, Vec{1, math.NaN(), 0}))
	check("no surfaces")(BoundsPoint(nil, Vec{}))
	animated := o
	animated.Spin = Vec{1, 0, 0}
	check("moving anchor")(animated.VertexPoint(1))
	check("mixed transforms")(BoundsPoint([]Object{o, animated}, Vec{}))
}
