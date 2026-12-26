package movement

import (
	"maps"
	"math"
	"testing"
)

func TestRomancePartnerContacts(t *testing.T) {
	for i, side := range []string{"left", "right"} {
		sign := 1 - 2*float64(i)
		for _, u := range []float64{.49, .56, .64, .70} {
			pose, _ := romancePose("embrace", u)
			target := oppositeRomancePoint(openWorld(pose, "upperChest", openVector{-.12, .035, -.105}))
			if side == "right" {
				target = oppositeRomancePoint(openWorld(pose, "chest", openVector{.13, -.015, -.097}))
			}
			palm := openWorld(pose, side+"Hand", openVector{-sign * .014, -.050, 0})
			delta := palm.sub(target)
			if delta.dot(delta) > .005*.005 {
				t.Errorf("embrace %s palm %v, want partner contact %v at %.2f", side, palm, target, u)
			}
		}
	}
	for _, u := range []float64{.25, .38, .51, .67, .78} {
		pose, _ := romancePose("slow-dance", u)
		left := openWorld(pose, "leftHand", openVector{-.014, -.050, 0})
		right := oppositeRomancePoint(openWorld(pose, "rightHand", openVector{.014, -.050, 0}))
		delta := left.sub(right)
		if delta.dot(delta) > .005*.005 {
			t.Errorf("dance palms %v and %v miss at %.2f", left, right, u)
		}
	}
}

func TestRomanceMotionContinuity(t *testing.T) {
	for _, name := range []string{"embrace", "slow-dance"} {
		t.Run(name, func(t *testing.T) {
			rest := make(map[string][3]float64, len(bones))
			for _, bone := range bones {
				rest[bone.Name] = bone.Rest
			}
			legs, err := humanLegs(rest)
			if err != nil {
				t.Fatal(err)
			}
			start, startFeet := romancePose(name, 0)
			end, endFeet := romancePose(name, 1)
			if !maps.Equal(start, end) || startFeet != endFeet {
				t.Fatal("motion must return both actors to their starting stance")
			}
			var previous map[string]Key
			for i := 0; i <= 480; i++ {
				u := float64(i) / 480
				pose, feet := romancePose(name, u)
				if feet[0].Y < 0 || feet[1].Y < 0 || (feet[0].Y > 1e-9 && feet[1].Y > 1e-9) {
					t.Fatalf("at least one foot must plant at %.3f, targets %v", u, feet)
				}
				y := pose["hips"].Y
				if err := groundLegs(pose, rest["hips"], legs, feet); err != nil {
					t.Fatal(err)
				}
				if math.Abs(pose["hips"].Y-y) > .003 {
					t.Errorf("leg reach pulls hips away from contact by %g m at %.3f", y-pose["hips"].Y, u)
				}
				if previous != nil {
					for _, joint := range []string{"leftHand", "rightHand", "leftLowerArm", "rightLowerArm"} {
						point := openWorld(pose, joint, openVector{})
						delta := point.sub(openWorld(previous, joint, openVector{}))
						if delta.dot(delta) > .017*.017 {
							t.Errorf("%s jumps %.3f m at %.3f", joint, math.Sqrt(delta.dot(delta)), u)
						}
					}
				}
				previous = pose
			}
		})
	}
}
