package scene3d

import (
	"math"
	"testing"
)

func TestGaitUsesDistanceWhileOtherTracksKeepSceneTime(t *testing.T) {
	const delay, stride = .65, 1.6
	for _, tc := range []struct{ length, duration float64 }{{7.55, 4}, {10.3, 3}, {7.55, 8}} {
		identity, _ := NewPlacement(Vec{}, Vec{}, 1, "")
		guide, _ := NewPath([]Vec{{}, {X: tc.length}})
		walk, err := identity.WithLocomotion(guide, tc.duration, delay, stride)
		if err != nil {
			t.Fatal(err)
		}
		joint := func(gait bool) Object {
			cycle, err := identity.WithOscillation(Oscillation{At: Vec{Y: .7}, Phase: .125, Period: .9, TravelClock: gait})
			if err != nil {
				t.Fatal(err)
			}
			marker, _ := cycle.Apply(NewObject(nil))
			holder, _ := NewPlacement(Vec{Z: .3}, Vec{}, 1, "")
			marker, _ = holder.Apply(marker)
			marker, err = walk.Apply(marker)
			if err != nil {
				t.Fatal(err)
			}
			return marker
		}
		foot, light := joint(true), joint(false)
		for _, distance := range []float64{3.8, .75, 1.6, 3.8, 2.25} {
			tm := delay + distance/tc.length*tc.duration
			at, _ := foot.pose(tm, 9.81)
			wantY := .7 * math.Sin(2*math.Pi*(distance/stride+.125))
			spin, _ := light.pose(tm, 9.81)
			wantTimeY := .7 * math.Sin(2*math.Pi*(tm/.9+.125))
			if !nearPathPoint(at, Vec{distance, wantY, .3}, 1e-10) || !nearPathPoint(spin, Vec{distance, wantTimeY, .3}, 1e-10) {
				t.Fatalf("%.3fm at t=%.3f, length %g: foot %v, clock %v", distance, tm, tc.length, at, spin)
			}
		}
		for _, tm := range []float64{delay, delay - .1, delay + tc.duration + 1, delay + tc.duration} {
			got, _ := foot.pose(tm, 0)
			x := 0.
			if tm > delay {
				x = tc.length
			}
			if !nearPathPoint(got, Vec{X: x, Z: .3}, 1e-10) {
				t.Fatalf("foot should rest at t=%g: %v", tm, got)
			}
		}
		for _, tm := range []float64{delay + .000001, delay + tc.duration - .000001} {
			got, _ := foot.pose(tm, 0)
			if math.Abs(got.Y) > 1e-9 {
				t.Fatalf("abrupt contact at t=%g: %g", tm, got.Y)
			}
		}
	}
}

func TestLocomotionTurnsAndPreservesModelTransform(t *testing.T) {
	base, _ := NewPlacement(Vec{Y: .12}, Vec{}, 2, "z")
	guide, _ := NewPath([]Vec{{}, {X: 2}, {X: 2, Y: .25, Z: 2}})
	driver, err := base.WithLocomotion(guide, 4, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	nose := NewObject(nil)
	nose.At = Vec{X: .2, Z: .15}
	nose, _ = driver.Apply(nose)
	for _, tc := range []struct {
		t           float64
		at, forward Vec
	}{
		{5, Vec{2.3, .37, 2.4}, Vec{Z: 1}},
		{0, Vec{.4, .12, -.3}, Vec{X: 1}},
		{1, Vec{.4, .12, -.3}, Vec{X: 1}},
		{9, Vec{2.3, .37, 2.4}, Vec{Z: 1}},
	} {
		at, facing := nose.pose(tc.t, 0)
		if !nearPathPoint(at, tc.at, 1e-9) || !nearPathPoint(facing.x, tc.forward, 1e-9) {
			t.Fatalf("t=%g got %v facing %v", tc.t, at, facing.x)
		}
	}
	mid, heading := nose.pose(3, 0)
	if !mid.valid() || heading.x.X <= .1 || heading.x.Z <= .1 || math.Abs(heading.x.Y) > 1e-10 {
		t.Fatalf("turning on a rising path should stay upright: point %v heading %v", mid, heading.x)
	}
	vertical, _ := NewPath([]Vec{{}, {Y: 2}, {Y: 4}})
	up, err := base.WithLocomotion(vertical, 3, 0, .6)
	if err != nil {
		t.Fatal(err)
	}
	for _, tm := range []float64{0., 1.25, 3} {
		_, facing := up.pose(tm, Vec{}, rotation(Vec{}))
		if !nearPathPoint(facing.x, Vec{X: 1}, 1e-10) {
			t.Fatalf("vertical route changed ground heading at %g: %v", tm, facing)
		}
	}
}
