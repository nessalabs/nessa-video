package scene3d

import (
	"image/color"
	"math"
	"testing"
)

func TestCountersCountFullFiniteAngleSwingsFromRelease(t *testing.T) {
	w := NewWorld()
	w.Gravity = 1
	col := color.RGBA{R: 255, A: 255}
	for _, cfg := range []struct {
		label  string
		length float64
	}{{"Short", 1}, {"Long", 4}} {
		pair := Pendulum(Vec{}, cfg.length, 90, .1, col, Solid)
		pair[0].Release, pair[1].Release = 1.25, 1.25
		pair[1].Counter = cfg.label
		w.Objects = append(w.Objects, pair...)
	}
	// K(sin(pi/4)) = 1.8540746773. A 90-degree release therefore
	// takes appreciably longer than its small-angle period of 2*pi.
	const shortPeriod = 4 * 1.8540746773
	for _, tc := range []struct {
		at          float64
		short, long int
	}{
		{0, 0, 0}, {1.25 + shortPeriod/2, 0, 0},
		{1.25 + 2*shortPeriod + .00001, 2, 1},
		{1.25 + shortPeriod - .00001, 0, 0}, {1.25 + shortPeriod + .00001, 1, 0},
		{1.25 + 2*shortPeriod + .00001, 2, 1},
	} {
		got := w.SwingCounters(tc.at)
		if len(got) != 2 || got[0] != (SwingCount{"Short", col, tc.short}) || got[1] != (SwingCount{"Long", col, tc.long}) {
			t.Fatalf("at %g seconds, counters = %+v", tc.at, got)
		}
	}
}

func TestCountersFollowCadenceAndStationaryMotion(t *testing.T) {
	w := NewWorld()
	w.Gravity = 9.81
	pair := Pendulum(Vec{}, 1, 90, .1, color.RGBA{}, Solid)
	pair[1].Counter = "Test"
	w.Objects = pair
	period := 4 * 1.8540746773 / math.Sqrt(w.Gravity)
	at := period + .001
	if n := w.SwingCounters(at)[0].Completed; n != 1 {
		t.Fatalf("smooth motion: %d", n)
	}
	w.Cadence = StopMotion
	if n := w.SwingCounters(at)[0].Completed; n != 0 {
		t.Fatalf("count ticked before the held pose returned: %d", n)
	}
	if n := w.SwingCounters(at + .08334)[0].Completed; n != 1 {
		t.Fatalf("count missed the next pose: %d", n)
	}
	w.Gravity = 0
	if n := w.SwingCounters(200)[0].Completed; n != 0 {
		t.Fatalf("stationary bob accumulated %d swings", n)
	}
	w.Gravity = 9.81
	w.Objects = Pendulum(Vec{}, 1, 0, .1, color.RGBA{}, Solid)
	w.Objects[1].Counter = "Vertical"
	if n := w.SwingCounters(200)[0].Completed; n != 0 {
		t.Fatalf("zero-amplitude bob accumulated %d swings", n)
	}
}
