package scene3d

import (
	"math"
	"testing"
)

func TestTransferFollowsLiveContactsAndAuthoredBend(t *testing.T) {
	identity, _ := NewPlacement(Vec{}, Vec{}, 1, "")
	anchor := func(first, last float64) Object {
		t.Helper()
		frame, err := identity.WithPoses([]PoseKey{{At: Vec{X: first}}, {Seconds: 5, At: Vec{X: last}}})
		if err != nil {
			t.Fatal(err)
		}
		a := NewObject(nil)
		a.At.Y = .5
		a, err = frame.Apply(a)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	source, destination := anchor(-3, 2), anchor(.5, 3)
	bend := Vec{Y: 1.7, Z: .6}
	points := []Vec{{X: -4}, bend, {X: 4}}
	guide, err := NewPath(points)
	if err != nil {
		t.Fatal(err)
	}
	points[1] = Vec{Y: -100} // The action must see the curve's immutable control points.
	base, _ := NewPlacement(Vec{}, Vec{Z: 90}, 1.4, "x")
	pin := Vec{X: .3, Y: .1}
	carry, err := base.WithTransfer(guide, source, destination, pin, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if guide.Point(0) != (Vec{X: -4}) || guide.Point(1) != (Vec{X: 4}) {
		t.Fatal("placing the item mutated the shared guide")
	}
	marker := NewObject(nil)
	marker.At = pin
	marker, err = carry.Apply(marker)
	if err != nil {
		t.Fatal(err)
	}
	sibling := NewObject(nil)
	sibling.At = pin.add(Vec{X: .2})
	// A parent transfer wraps a child instance frame instead of replacing it.
	sibling, _ = identity.Apply(sibling)
	sibling, err = carry.Apply(sibling)
	if err != nil {
		t.Fatal(err)
	}
	outer, _ := NewPlacement(Vec{Y: 4}, Vec{Z: 90}, 2, "")
	outer, err = outer.WithPoses([]PoseKey{{}, {Seconds: 5, At: Vec{X: 2.5}}})
	if err != nil {
		t.Fatal(err)
	}
	marker, err = outer.Apply(marker)
	if err != nil {
		t.Fatal(err)
	}
	world := NewWorld()
	world.CameraAnchor = &marker
	samples := []struct {
		t      float64
		target Vec
	}{
		{4, Vec{2.5, .5, 0}},   // Moves with the receiver after release.
		{1, Vec{-2, .5, 0}},    // Pickup from the moving source.
		{2, bend},              // Mirror-symmetric rebound curve passes through the middle knot.
		{.5, Vec{-2.5, .5, 0}}, // Moves with the source before pickup.
		{3, Vec{2, .5, 0}},     // Lands on the moving receiver's pin.
		{2, bend},              // Stateless seek back into travel.
	}
	for _, sample := range samples {
		v := sample.target
		x := Vec{-2 * v.Y, 4 + 2*(v.X+.5*sample.t), 2 * v.Z}
		placed, _ := marker.pose(sample.t, 20)
		other, axes := sibling.pose(sample.t, .5)
		eye := world.cameraAt(sample.t).Eye
		if !nearPathPoint(placed, x, 1e-9) || !nearPathPoint(eye, world.Camera.Eye.add(x), 1e-9) {
			t.Fatalf("t=%g: pin or camera missed %v: %v, %v", sample.t, x, placed, eye)
		}
		if !nearPathPoint(other, v.add(Vec{Y: -.28}), 1e-9) || !nearPathPoint(axes.x, Vec{Y: -1}, 1e-9) {
			t.Fatalf("t=%g: body changed orientation or scale at contact: %v, %v", sample.t, other, axes.x)
		}
	}
	for _, boundary := range []float64{1, 3} {
		left, _ := marker.pose(boundary-1e-8, 9.81)
		right, _ := marker.pose(boundary+1e-8, 9.81)
		if !nearPathPoint(left, right, 2e-7) {
			t.Fatalf("jump at t=%g: %v -> %v", boundary, left, right)
		}
	}
}

func TestTransferRejectsInvalidTimingAndContacts(t *testing.T) {
	guide, _ := NewPath([]Vec{{}, {X: 1}})
	origin := NewObject(nil)
	dest := NewObject(nil)
	dest.At.X = 3
	bouncing := dest
	bouncing.Bounce = 1
	unbounded := dest
	unbounded.At.X = math.Inf(1)
	base, _ := NewPlacement(Vec{}, Vec{}, 1, "")
	offset, _ := NewPlacement(Vec{X: 1}, Vec{}, 1, "")
	keys, _ := base.WithPoses([]PoseKey{{}})
	follow, _ := base.WithFollow(guide, 1, 0)
	snapped, _ := base.Snap(Vec{}, Vec{})
	action, err := base.WithTransfer(guide, origin, dest, Vec{}, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name            string
		p               *Placement
		path            *Path
		stop            Object
		pin             Vec
		duration, delay float64
	}{
		{"uninitialized", &Placement{}, guide, dest, Vec{}, 1, 0},
		{"offset", offset, guide, dest, Vec{}, 1, 0},
		{"existing track", keys, guide, dest, Vec{}, 1, 0},
		{"existing path", follow, guide, dest, Vec{}, 1, 0},
		{"existing transfer", action, guide, dest, Vec{}, 1, 0},
		{"snapped", snapped, guide, dest, Vec{}, 1, 0},
		{"missing guide", base, nil, dest, Vec{}, 1, 0},
		{"empty guide", base, &Path{}, dest, Vec{}, 1, 0},
		{"physics endpoint", base, guide, bouncing, Vec{}, 1, 0},
		{"invalid endpoint", base, guide, unbounded, Vec{}, 1, 0},
		{"invalid pin", base, guide, dest, Vec{Z: math.NaN()}, 1, 0},
		{"negative delay", base, guide, dest, Vec{}, 1, -1},
		{"zero duration", base, guide, dest, Vec{}, 0, 0},
		{"overflowed landing", base, guide, dest, Vec{}, math.MaxFloat32, math.MaxFloat32},
		{"indistinct landing", base, guide, dest, Vec{}, 1, 1e30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.p.WithTransfer(tc.path, origin, tc.stop, tc.pin, tc.duration, tc.delay); err == nil {
				t.Fatal("expected diagnostic")
			}
		})
	}
}

func TestZeroBendTransferCanHoldWhileContactsKeepMoving(t *testing.T) {
	base, _ := NewPlacement(Vec{}, Vec{}, 1, "")
	sourceFrame, _ := base.WithPoses([]PoseKey{
		{Seconds: 0, At: Vec{X: -1}}, {Seconds: 1, At: Vec{X: 1}}, {Seconds: 4, At: Vec{X: 4}},
	})
	receiverFrame, _ := base.WithPoses([]PoseKey{
		{Seconds: 0, At: Vec{X: 4}}, {Seconds: 3, At: Vec{X: 1}}, {Seconds: 4, At: Vec{X: 2}},
	})
	origin := NewObject(nil)
	source, _ := sourceFrame.Apply(origin)
	receiver, _ := receiverFrame.Apply(origin)
	guide, _ := NewPath([]Vec{{X: -1}, {X: 7}})
	for _, kind := range []string{"inline", "named"} {
		t.Run(kind, func(t *testing.T) {
			var action *Placement
			var err error
			if kind == "inline" {
				action, err = base.WithTransferVia(nil, source, receiver, Vec{}, 2, 1)
			} else {
				action, err = base.WithTransfer(guide, source, receiver, Vec{}, 2, 1)
			}
			if err != nil {
				t.Fatal(err)
			}
			probe, _ := action.Apply(origin)
			for _, sample := range []struct{ at, x float64 }{{.25, -.5}, {1, 1}, {3.5, 1.5}, {2.5, 1}, {3, 1}, {4, 2}, {1.1, 1}} {
				point, _ := probe.pose(sample.at, 9.81)
				if !nearPathPoint(point, Vec{X: sample.x}, 1e-12) {
					t.Fatalf("time %g: %v, expected %g", sample.at, point, sample.x)
				}
			}
		})
	}
}
