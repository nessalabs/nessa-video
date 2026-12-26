package movement

import (
	"math"
	"testing"
)

func TestBreathPosture(t *testing.T) {
	start := Performance("breathe", 0)
	peak := Performance("breathe", .41)
	if peak["hips"].Z >= start["hips"].Z || peak["spine"].Pitch <= start["spine"].Pitch {
		t.Fatal("missing postural compensation")
	}
	if peak["leftShoulder"].Roll <= 0 || peak["rightShoulder"].Roll >= 0 {
		t.Fatal("clavicles should lift together")
	}
	if Performance("breathe", .06)["spine"].Pitch <= start["spine"].Pitch || Performance("breathe", .06)["leftShoulder"] != start["leftShoulder"] {
		t.Fatal("shoulders moved before lower torso")
	}
	for i := 0; i <= 120; i++ {
		pose := Performance("breathe", float64(i)/120)
		pitch := 0.
		for _, joint := range []string{"hips", "spine", "chest", "upperChest", "neck", "head"} {
			pitch += pose[joint].Pitch
		}
		if math.Abs(pitch) > 1 || math.Abs(pose["hips"].X) > .007 {
			t.Fatalf("excess head or hip travel at sample %d", i)
		}
	}
}
