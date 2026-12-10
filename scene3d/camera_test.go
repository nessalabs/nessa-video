package scene3d

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"
)

func TestCameraAtConstantOrbitAndKeysInterpolation(t *testing.T) {
	closeVec := func(got, want Vec) {
		t.Helper()
		d := got.sub(want)
		if math.Sqrt(d.dot(d)) > 1e-12 {
			t.Fatalf("got %v, want %v", got, want)
		}
	}

	// Empty Keys preserves existing constant Orbit behavior.
	static := Camera{Eye: Vec{0, 1, 5}, Target: Vec{0, 1, 0}, FOV: 40, Orbit: 90}
	at0 := static.At(0)
	closeVec(at0.Eye, static.Eye)
	closeVec(at0.Target, static.Target)
	if at0.FOV != 40 {
		t.Fatalf("got FOV %g, want 40", at0.FOV)
	}
	at1 := static.At(1)
	closeVec(at1.Eye, Vec{5, 1, 0})
	closeVec(at1.Target, Vec{0, 1, 0})

	// Animated Keys: hold at boundaries and interpolate with arriving key's Ease.
	anim := Camera{
		Keys: []CameraKey{
			{Seconds: 1, Eye: Vec{0, 0, 10}, Target: Vec{0, 0, 0}, FOV: 40},
			{Seconds: 3, Eye: Vec{4, 2, 6}, Target: Vec{2, 0, 0}, FOV: 60, Ease: EaseOut},
			{Seconds: 5, Eye: Vec{8, 2, 6}, Target: Vec{2, 4, 0}, FOV: 30, Ease: EaseLinear},
		},
	}
	// Hold before first key.
	before := anim.At(0)
	closeVec(before.Eye, Vec{0, 0, 10})
	closeVec(before.Target, Vec{0, 0, 0})
	if before.FOV != 40 {
		t.Fatalf("before first key FOV = %g, want 40", before.FOV)
	}
	// Halfway between t=1 and t=3 with EaseOut: mix = 1 - 0.5^3 = 0.875.
	mid1 := anim.At(2)
	mix := 0.875
	closeVec(mid1.Eye, Vec{4 * mix, 2 * mix, 10 - 4*mix})
	closeVec(mid1.Target, Vec{2 * mix, 0, 0})
	if math.Abs(mid1.FOV-(40+20*mix)) > 1e-12 {
		t.Fatalf("mid1 FOV = %g, want %g", mid1.FOV, 40+20*mix)
	}
	// Halfway between t=3 and t=5 with EaseLinear: mix = 0.5.
	mid2 := anim.At(4)
	closeVec(mid2.Eye, Vec{6, 2, 6})
	closeVec(mid2.Target, Vec{2, 2, 0})
	if math.Abs(mid2.FOV-45) > 1e-12 {
		t.Fatalf("mid2 FOV = %g, want 45", mid2.FOV)
	}
	// Hold after last key.
	after := anim.At(10)
	closeVec(after.Eye, Vec{8, 2, 6})
	closeVec(after.Target, Vec{2, 4, 0})
	if after.FOV != 30 {
		t.Fatalf("after last key FOV = %g, want 30", after.FOV)
	}

	// Nonzero Orbit applies around the interpolated Target.
	orbitAnim := Camera{
		Orbit: 90,
		Keys: []CameraKey{
			{Seconds: 0, Eye: Vec{0, 0, 4}, Target: Vec{0, 0, 0}, FOV: 40},
			{Seconds: 2, Eye: Vec{2, 0, 4}, Target: Vec{2, 0, 0}, FOV: 40},
		},
	}
	// At t=1, interpolated target is (1,0,0), eye before orbit is (1,0,4), offset is (0,0,4).
	// Rotating +90 deg around Y maps (0,0,4) -> (4,0,0), so eye is (5,0,0).
	orb := orbitAnim.At(1)
	closeVec(orb.Target, Vec{1, 0, 0})
	closeVec(orb.Eye, Vec{5, 0, 0})

	// OrbitView offsets animated keys without mutating the original slice.
	shifted := anim.OrbitView(90, 0, 1)
	closeVec(anim.Keys[0].Eye, Vec{0, 0, 10})
	closeVec(shifted.At(1).Eye, Vec{10, 0, 0})
}

func TestCameraValidation(t *testing.T) {
	validWorld := func(c Camera) *World {
		w := NewWorld()
		w.Camera = c
		return w
	}
	// Keyed camera with zero base fields is valid.
	okCam := Camera{
		Keys: []CameraKey{
			{Seconds: 0, Eye: Vec{0, 0, 5}, Target: Vec{0, 0, 0}, FOV: 45},
			{Seconds: 2, Eye: Vec{2, 1, 4}, Target: Vec{0, 0, 0}, FOV: 35, Ease: EaseInOut},
		},
	}
	if err := validWorld(okCam).validate(); err != nil {
		t.Fatalf("valid keyed camera rejected: %v", err)
	}

	invalid := []struct {
		name string
		cam  Camera
	}{
		{"negative time", Camera{Keys: []CameraKey{{Seconds: -1, Eye: Vec{Z: 5}, FOV: 40}}}},
		{"duplicate time", Camera{Keys: []CameraKey{
			{Seconds: 1, Eye: Vec{Z: 5}, FOV: 40},
			{Seconds: 1, Eye: Vec{Z: 4}, FOV: 40},
		}}},
		{"decreasing time", Camera{Keys: []CameraKey{
			{Seconds: 2, Eye: Vec{Z: 5}, FOV: 40},
			{Seconds: 1, Eye: Vec{Z: 4}, FOV: 40},
		}}},
		{"nan time", Camera{Keys: []CameraKey{{Seconds: math.NaN(), Eye: Vec{Z: 5}, FOV: 40}}}},
		{"coincident eye target", Camera{Keys: []CameraKey{{Seconds: 0, Eye: Vec{1, 2, 3}, Target: Vec{1, 2, 3}, FOV: 40}}}},
		{"nan eye", Camera{Keys: []CameraKey{{Seconds: 0, Eye: Vec{math.NaN(), 0, 5}, FOV: 40}}}},
		{"fov zero", Camera{Keys: []CameraKey{{Seconds: 0, Eye: Vec{Z: 5}, FOV: 0}}}},
		{"fov 180", Camera{Keys: []CameraKey{{Seconds: 0, Eye: Vec{Z: 5}, FOV: 180}}}},
		{"bad ease", Camera{Keys: []CameraKey{{Seconds: 0, Eye: Vec{Z: 5}, FOV: 40, Ease: 99}}}},
		{"inf orbit", Camera{Orbit: math.Inf(1), Keys: []CameraKey{{Seconds: 0, Eye: Vec{Z: 5}, FOV: 40}}}},
	}
	for _, tc := range invalid {
		if err := validWorld(tc.cam).validate(); err == nil {
			t.Errorf("%s: expected validation error, got nil", tc.name)
		}
	}
}

func TestCameraTrackRendersAndProjectsAcrossTime(t *testing.T) {
	w := NewWorld()
	w.ShadowSpan = 6
	w.Camera = Camera{
		Keys: []CameraKey{
			{Seconds: 0, Eye: Vec{0, 0, 8}, Target: Vec{0, 0, 0}, FOV: 50},
			{Seconds: 2, Eye: Vec{0, 0, 3}, Target: Vec{0, 0, 0}, FOV: 30, Ease: EaseInOut},
		},
	}
	box := NewObject(Primitive("box"))
	w.Objects = []Object{box}

	var r Renderer
	farImg := picture(&r, w, 0)
	nearImg := picture(&r, w, 2)
	if bytes.Equal(farImg.Pix, nearImg.Pix) {
		t.Fatal("animated camera zoom did not change rendered image")
	}

	// Render at t=1 must match a static world using Camera.At(1).
	midImg := picture(&r, w, 1)
	staticWorld := *w
	staticWorld.Camera = w.Camera.At(1)
	staticImg := picture(&r, &staticWorld, 1)
	if !bytes.Equal(midImg.Pix, staticImg.Pix) {
		t.Fatal("animated camera frame differed from equivalent static camera")
	}

	// LayoutProjector uses World.view and therefore tracks the animated camera.
	var proj LayoutProjector
	g0, err := proj.Project(w, 160, 120, 0)
	if err != nil {
		t.Fatal(err)
	}
	g2, err := proj.Project(w, 160, 120, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !(g2[0].W > g0[0].W*2 && g2[0].H > g0[0].H*2) {
		t.Fatalf("expected closer/narrower camera to enlarge projected bounds: t=0 %+v, t=2 %+v", g0[0], g2[0])
	}
}

func TestWorldCutXAndCutTrack(t *testing.T) {
	w := NewWorld()
	w.Camera = Camera{Eye: Vec{X: 4}, FOV: 40}
	front, rear := NewObject(Primitive("box")), NewObject(Primitive("sphere"))
	front.At.X = 1.2
	rear.At.X = -0.7
	front.Color = color.RGBA{220, 40, 40, 255}
	rear.Color = color.RGBA{40, 80, 220, 255}
	w.Objects = []Object{front, rear}

	// Static World.CutX matches Renderer.CutX.
	cutZero := 0.0
	want := picture(&Renderer{CutX: &cutZero}, w, 0)
	w.CutX = &cutZero
	got := picture(new(Renderer), w, 0)
	if !bytes.Equal(want.Pix, got.Pix) {
		t.Fatal("World.CutX render differed from Renderer.CutX")
	}

	// Renderer.CutX overrides World.CutX and World.CutTrack.
	cutFar := 3.0
	w.CutTrack = []CutKey{
		{Seconds: 0, X: 2.0},
		{Seconds: 2, X: -2.0, Ease: EaseLinear},
	}
	whole := picture(&Renderer{CutX: &cutFar}, w, 2)
	unclipped := picture(new(Renderer), func() *World {
		cp := *w
		cp.CutX = nil
		cp.CutTrack = nil
		return &cp
	}(), 2)
	if !bytes.Equal(whole.Pix, unclipped.Pix) {
		t.Fatal("Renderer.CutX did not override World.CutTrack")
	}

	// Sweep World.CutTrack across time and inspect picked object at center.
	r := &Renderer{EnablePicking: true}
	img := image.NewRGBA(image.Rect(0, 0, 120, 90))
	pickAt := func(sec float64) (int, bool) {
		t.Helper()
		if err := r.Draw(img, w, sec); err != nil {
			t.Fatal(err)
		}
		return r.ObjectAt(60, 45)
	}
	if id, ok := pickAt(0); !ok || id != 0 {
		t.Fatalf("at t=0 (X=2) picked (%d, %v), want front object 0", id, ok)
	}
	if id, ok := pickAt(1); !ok || id != 1 {
		t.Fatalf("at t=1 (X=0) picked (%d, %v), want rear object 1", id, ok)
	}
	if id, ok := pickAt(2); ok {
		t.Fatalf("at t=2 (X=-2) picked %d, want background", id)
	}
	// Hold past last key.
	if id, ok := pickAt(5); ok {
		t.Fatalf("at t=5 (held X=-2) picked %d, want background", id)
	}

	// Verify CutTrack interpolation with easing.
	w.CutTrack = []CutKey{
		{Seconds: 1, X: 0},
		{Seconds: 3, X: 4, Ease: EaseIn},
	}
	if x := w.cutXAt(0); x == nil || *x != 0 {
		t.Fatalf("cutXAt before first key = %v, want 0", x)
	}
	if x := w.cutXAt(2); x == nil || math.Abs(*x-0.5) > 1e-12 {
		t.Fatalf("cutXAt halfway EaseIn = %v, want 0.5", x)
	}
	if x := w.cutXAt(5); x == nil || *x != 4 {
		t.Fatalf("cutXAt after last key = %v, want 4", x)
	}

	// Validation errors for World.CutX and World.CutTrack.
	nan := math.NaN()
	badCutX := NewWorld()
	badCutX.CutX = &nan
	if err := badCutX.validate(); err == nil {
		t.Error("expected error for NaN World.CutX")
	}
	for _, tc := range []struct {
		name  string
		track []CutKey
	}{
		{"negative time", []CutKey{{Seconds: -1, X: 0}}},
		{"non-increasing time", []CutKey{{Seconds: 1, X: 0}, {Seconds: 1, X: 1}}},
		{"nan X", []CutKey{{Seconds: 0, X: math.NaN()}}},
		{"bad ease", []CutKey{{Seconds: 0, X: 0, Ease: 99}}},
	} {
		bw := NewWorld()
		bw.CutTrack = tc.track
		if err := bw.validate(); err == nil {
			t.Errorf("CutTrack %s: expected validation error", tc.name)
		}
	}
}
