package scene3d

import (
	"math"
	"testing"
)

func TestNestedPlacementTransformsLocalMotion(t *testing.T) {
	o := NewObject(Primitive("box"))
	o.At, o.Scale = Vec{1, 0, 0}, Vec{1, 2, 3}
	o.Bounce, o.Release, o.Spin = 1, .5, Vec{90, 0, 0}
	p1, err := NewPlacement(Vec{1, 0, 0}, Vec{0, 0, 90}, 2, "x")
	if err != nil {
		t.Fatal(err)
	}
	inner, err := p1.Apply(o)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := NewPlacement(Vec{0, 4, 0}, Vec{0, 90, 0}, .5, "")
	if err != nil {
		t.Fatal(err)
	}
	outer, err := p2.Apply(inner)
	if err != nil {
		t.Fatal(err)
	}
	closeVec := func(actual, want Vec) {
		t.Helper()
		d := actual.sub(want)
		if math.Sqrt(d.dot(d)) > 1e-12 {
			t.Fatalf("got %v, want %v", actual, want)
		}
	}
	at, _ := outer.pose(0, 2)
	closeVec(at, Vec{0, 3, .5})
	at, rot := outer.pose(1.5, 2)
	closeVec(at, Vec{0, 3, -.5})
	closeVec(rot.apply(Vec{0, 1, 0}), Vec{1, 0, 0})
	closeVec(rot.apply(Vec{1, 0, 0}), Vec{0, -1, 0})
	if inner.Scale != (Vec{2, 4, 6}) || outer.Scale != o.Scale || outer.Mesh != o.Mesh || o.placement != nil {
		t.Fatal("placing a part did not preserve the original object and its shared geometry")
	}
}

func TestPlacementAcceptsRoundoffNearARightAngle(t *testing.T) {
	o := NewObject(Primitive("box"))
	o.At = Vec{1e-32, 0, 0}
	p, err := NewPlacement(Vec{}, Vec{0, 0, 90}, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Apply(o); err != nil {
		t.Fatal(err)
	}
}
