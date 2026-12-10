package scene3d

import (
	"image/color"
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

func TestPoseKeysEaseHopAndHide(t *testing.T) {
	base, _ := NewPlacement(Vec{}, Vec{}, 1, "")
	track, err := base.WithPoses([]PoseKey{
		{Seconds: 0},
		{Seconds: 2, At: Vec{X: 4}, Ease: EaseOut, Hop: 1},
		{Seconds: 3, At: Vec{X: 4}, Hidden: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	o, err := track.Apply(NewObject(Primitive("box")))
	if err != nil {
		t.Fatal(err)
	}
	at, _ := o.pose(1, 0)
	if math.Abs(at.X-3.5) > 1e-12 || math.Abs(at.Y-1) > 1e-12 {
		t.Fatalf("halfway through an eased hop got %v, want x 3.5 and y 1", at)
	}
	at, _ = o.pose(2, 0)
	if at != (Vec{X: 4}) {
		t.Fatalf("hop must land on the key, got %v", at)
	}
	for _, tc := range []struct {
		t    float64
		want bool
	}{{0, false}, {2.9, false}, {3, true}, {9, true}} {
		if got := o.hidden(tc.t); got != tc.want {
			t.Fatalf("hidden at %gs = %v, want %v", tc.t, got, tc.want)
		}
	}
}

func TestHiddenComposesThroughNestedTracks(t *testing.T) {
	base, _ := NewPlacement(Vec{}, Vec{}, 1, "")
	inner, _ := base.WithPoses([]PoseKey{{Seconds: 0, Hidden: true}, {Seconds: 1}})
	outer, _ := base.WithPoses([]PoseKey{{Seconds: 0}, {Seconds: 2, Hidden: true}})
	o, err := inner.Apply(NewObject(Primitive("box")))
	if err != nil {
		t.Fatal(err)
	}
	if o, err = outer.Apply(o); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		t    float64
		want bool
	}{{.5, true}, {1.5, false}, {2, true}} {
		if got := o.hidden(tc.t); got != tc.want {
			t.Fatalf("hidden at %gs = %v, want %v", tc.t, got, tc.want)
		}
	}
}

func TestEaseCurvesKeepTheirEnds(t *testing.T) {
	for e := EaseLinear; e <= EaseInOut; e++ {
		if e.apply(0) != 0 || e.apply(1) != 1 {
			t.Fatalf("ease %d moves its end points", e)
		}
	}
	if !(EaseIn.apply(.5) < .5 && EaseOut.apply(.5) > .5 && EaseInOut.apply(.5) == .5) {
		t.Fatal("ease curves have the wrong shape")
	}
}

func TestPoseKeyScaleInterpolationAndRendering(t *testing.T) {
	base, _ := NewPlacement(Vec{}, Vec{}, 1, "")
	// Scale == 0 means unchanged (1.0), smoothly interpolating to Scale == 3.
	track, err := base.WithPoses([]PoseKey{
		{Seconds: 1},
		{Seconds: 3, Scale: 3, Ease: EaseOut},
		{Seconds: 5, Scale: 1, Ease: EaseLinear},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := track.scaleAt(0); got != 1 {
		t.Fatalf("before first key scale = %g, want 1", got)
	}
	// Halfway between t=1 (scale=1) and t=3 (scale=3) with EaseOut (mix=0.875): 1 + 2*0.875 = 2.75.
	if got := track.scaleAt(2); math.Abs(got-2.75) > 1e-12 {
		t.Fatalf("at t=2 scale = %g, want 2.75", got)
	}
	if got := track.scaleAt(4); math.Abs(got-2) > 1e-12 {
		t.Fatalf("at t=4 scale = %g, want 2", got)
	}
	if got := track.scaleAt(9); got != 1 {
		t.Fatalf("after last key scale = %g, want 1", got)
	}

	// Nested placements compose dynamic scale multiplicatively and scale child offsets.
	inner, err := base.WithPoses([]PoseKey{{Seconds: 0, Scale: 2}})
	if err != nil {
		t.Fatal(err)
	}
	outer, err := base.WithPoses([]PoseKey{{Seconds: 0, Scale: 1.5}})
	if err != nil {
		t.Fatal(err)
	}
	o := NewObject(Primitive("box"))
	o.At = Vec{X: 1}
	o.Scale = Vec{2, 2, 2}
	obj, err := inner.Apply(o)
	if err != nil {
		t.Fatal(err)
	}
	obj, err = outer.Apply(obj)
	if err != nil {
		t.Fatal(err)
	}
	if got := obj.scaleAt(0); got != (Vec{6, 6, 6}) {
		t.Fatalf("composed scaleAt = %v, want {6 6 6}", got)
	}
	if at, _ := obj.pose(0, 0); math.Abs(at.X-3) > 1e-12 {
		t.Fatalf("composed scaled offset at = %v, want x=3", at)
	}

	// Rendering and LayoutProjector reflect animated scale.
	w := NewWorld()
	w.Camera = Camera{Eye: Vec{Z: 6}, FOV: 40}
	grow, err := base.WithPoses([]PoseKey{
		{Seconds: 0, Scale: 0.5},
		{Seconds: 2, Scale: 2.0},
	})
	if err != nil {
		t.Fatal(err)
	}
	scaledObj, err := grow.Apply(NewObject(Primitive("box")))
	if err != nil {
		t.Fatal(err)
	}
	w.Objects = []Object{scaledObj}
	var proj LayoutProjector
	b0, err := proj.Project(w, 160, 120, 0)
	if err != nil {
		t.Fatal(err)
	}
	b2, err := proj.Project(w, 160, 120, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !(b2[0].W > b0[0].W*3 && b2[0].H > b0[0].H*3) {
		t.Fatalf("expected 4x scale growth to enlarge projected box: t=0 %+v, t=2 %+v", b0[0], b2[0])
	}

	// Reject negative or non-representable scales.
	for _, bad := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, err := base.WithPoses([]PoseKey{{Seconds: 0, Scale: bad}}); err == nil {
			t.Errorf("accepted invalid scale %g", bad)
		}
	}
}

func TestPoseKeyColorInterpolationAndRendering(t *testing.T) {
	baseCol := color.RGBA{20, 40, 220, 255}
	red := color.RGBA{220, 40, 20, 255}
	green := color.RGBA{20, 220, 40, 255}

	base, _ := NewPlacement(Vec{}, Vec{}, 1, "")
	redCopy := red
	track, err := base.WithPoses([]PoseKey{
		{Seconds: 0},
		{Seconds: 2, Color: &redCopy, Ease: EaseLinear},
		{Seconds: 4, Color: &green, Ease: EaseLinear},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Mutating caller's color pointer after WithPoses must not affect track.
	redCopy.R = 0

	if got := track.colorAt(0, baseCol); got != baseCol {
		t.Fatalf("at t=0 color = %v, want base %v", got, baseCol)
	}
	if got := track.colorAt(1, baseCol); got != (color.RGBA{120, 40, 120, 255}) {
		t.Fatalf("at t=1 color = %v, want {120 40 120 255}", got)
	}
	if got := track.colorAt(2, baseCol); got != red {
		t.Fatalf("at t=2 color = %v, want red %v", got, red)
	}
	if got := track.colorAt(3, baseCol); got != (color.RGBA{120, 130, 30, 255}) {
		t.Fatalf("at t=3 color = %v, want {120 130 30 255}", got)
	}
	if got := track.colorAt(10, baseCol); got != green {
		t.Fatalf("at t=10 color = %v, want held green %v", got, green)
	}

	// Render with Clay style and verify center pixel transitions from blue to red to green.
	w := NewWorld()
	w.Style = Clay
	w.Camera = Camera{Eye: Vec{Z: 4}, FOV: 40}
	o := NewObject(Primitive("box"))
	o.Color = baseCol
	o.Scale = Vec{1.5, 1.5, 1.5}
	o, err = track.Apply(o)
	if err != nil {
		t.Fatal(err)
	}
	w.Objects = []Object{o}
	var r Renderer
	p0 := picture(&r, w, 0).RGBAAt(80, 60)
	p2 := picture(&r, w, 2).RGBAAt(80, 60)
	p4 := picture(&r, w, 4).RGBAAt(80, 60)
	if !(p0.B > p0.R && p2.R > p2.B && p4.G > p4.R && p4.G > p4.B) {
		t.Fatalf("rendered color did not animate as expected: t=0 %v, t=2 %v, t=4 %v", p0, p2, p4)
	}
}
