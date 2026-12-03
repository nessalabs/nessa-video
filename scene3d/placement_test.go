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

func TestNestedPoseTracksAnimateInInstanceSpace(t *testing.T) {
	identity, _ := NewPlacement(Vec{}, Vec{}, 1, "")
	outerBase, _ := NewPlacement(Vec{X: 3}, Vec{}, 2, "")
	keys := []PoseKey{{Seconds: 1}, {Seconds: 3, At: Vec{Y: 2}, Rotate: Vec{Z: 180}}}
	outer, err := outerBase.WithPoses(keys)
	if err != nil {
		t.Fatal(err)
	}
	keys[1].Seconds = 1 // The placement owns its immutable trajectory.
	inner, err := identity.WithPoses([]PoseKey{{Seconds: 0}, {Seconds: 2, At: Vec{Y: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	o := NewObject(Primitive("box"))
	o.At.X = 1
	o.Release = 4 // A child's own motion clock must not delay either instance.
	obj, err := inner.Apply(o)
	if err != nil {
		t.Fatal(err)
	}
	obj, err = outer.Apply(obj)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		t          float64
		at, localX Vec
	}{
		{0, Vec{5, 0, 0}, Vec{X: 1}},
		{2, Vec{1, 4, 0}, Vec{Y: 1}},
		{4, Vec{1, 2, 0}, Vec{X: -1}},
	} {
		at, orient := obj.pose(tc.t, 9.81)
		dx, da := orient.x.sub(tc.localX), at.sub(tc.at)
		if da.dot(da) > 1e-20 || dx.dot(dx) > 1e-20 {
			t.Fatalf("at %g: got %v and orientation X %v", tc.t, at, orient.x)
		}
	}
}

func TestFollowRejectsUninitializedPath(t *testing.T) {
	placement, err := NewPlacement(Vec{}, Vec{}, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = placement.WithFollow(&Path{}, 1, 0); err == nil {
		t.Fatal("empty path accepted for drawing")
	}
}
