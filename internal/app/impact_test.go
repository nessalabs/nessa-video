package app

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func TestImpactRepeatedNamesAndRemovedTimeline(t *testing.T) {
	first := ImpactShot{Name: "detail", Duration: 1, First: 0, Frames: 10, World: "a"}
	second := ImpactShot{Name: "detail", Start: 1, Duration: 1, First: 10, Frames: 10, World: "b"}
	removed := ImpactShot{Name: "opening", Start: 2, Duration: 1, First: 20, Frames: 10}
	current := ImpactShot{Name: "end", Start: 2, Duration: .001, First: -1}
	old := ImpactSnapshot{FPS: 10, Shots: []ImpactShot{first, second, removed}}
	second.World = "c"
	new := ImpactSnapshot{FPS: 10, Shots: []ImpactShot{first, second, current}}
	d := new.Since(old)
	if d.Unchanged != 1 || len(d.Changes) != 3 {
		t.Fatal(d)
	}
	change, add, del := d.Changes[0], d.Changes[1], d.Changes[2]
	if change.Occurrence != 2 || change.Frame == nil || *change.Frame != 10 || change.Status != "modified" ||
		add.Shot != "end" || add.Frame != nil || add.Seconds != nil || add.Status != "added" ||
		del.Shot != "opening" || del.Status != "removed" || del.Timeline != "baseline" || *del.Seconds != 2 {
		t.Fatal(d)
	}
}

func TestImpactBaselineRequiresActualFrameGrid(t *testing.T) {
	digest := strings.Repeat("a", 64)
	// .1 + .2 ends just after frame 3. Two later shots contain no encoded frames.
	var shots []ImpactShot
	start := 0.0
	for _, sample := range []struct {
		dur          float64
		first, count int
	}{
		{.1, 0, 1}, {.2, 1, 3}, {.01, -1, 0}, {.19, 4, 1}, {.001, -1, 0},
	} {
		shots = append(shots, ImpactShot{Name: "shot", Start: start, Duration: sample.dur, First: sample.first, Frames: sample.count, Display: digest})
		start += sample.dur
	}
	snapshot := ImpactSnapshot{Version: impactVersion, FPS: 10, Shots: shots}
	if err := snapshot.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func([]ImpactShot){
		"overlap":  func(s []ImpactShot) { s[1].Start -= .02 },
		"gap":      func(s []ImpactShot) { s[2].Start += .01 },
		"reorder":  func(s []ImpactShot) { s[0], s[1] = s[1], s[0] },
		"first":    func(s []ImpactShot) { s[0].First = 900 },
		"count":    func(s []ImpactShot) { s[1].Frames-- },
		"empty":    func(s []ImpactShot) { s[4].First = 5; s[4].Frames = 1 },
		"overflow": func(s []ImpactShot) { s[4].Duration = math.MaxFloat64 },
	} {
		t.Run(name, func(t *testing.T) {
			copy := snapshot
			copy.Shots = slices.Clone(shots)
			change(copy.Shots)
			if err := copy.Validate(); err == nil {
				t.Fatal("accepted inconsistent baseline")
			}
		})
	}
}
