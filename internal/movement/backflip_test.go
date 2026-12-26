package movement

import (
	"math"
	"testing"
)

func TestBackflipPose(t *testing.T) {
	rest := map[string][3]float64{}
	for _, b := range HumanBones() {
		rest[b.Name] = b.Rest
	}
	for i := 0; i <= 1000; i++ {
		u := float64(i) / 1000
		pose, err := backflipPose(u, rest)
		if err != nil {
			t.Fatalf("pose at %.3f: %v", u, err)
		}
		for _, side := range []string{"left", "right"} {
			chain := []string{"hips", side + "UpperLeg", side + "LowerLeg", side + "Foot"}
			for j, name := range chain[1:] {
				parent := chain[j]
				a, b := pose[parent], pose[name]
				delta := [3]float64{}
				for k := range delta {
					delta[k] = rest[name][k] - rest[parent][k]
				}
				p := rotatedOffset(a, delta)
				for k, shift := range [3]float64{b.X - a.X, b.Y - a.Y, b.Z - a.Z} {
					if math.Abs(delta[k]+shift-p[k]) > 1e-8 {
						t.Fatalf("%s detached from %s at %.3f", name, parent, u)
					}
				}
			}
			foot := pose[side+"Foot"]
			pivot := rest[side+"Toes"]
			for j := range pivot {
				pivot[j] -= rest[side+"Foot"][j]
			}
			heel := rotatedOffset(foot, [3]float64{0, -.09, -.071})
			toe := rotatedOffset(pose[side+"Toes"], [3]float64{0, -.09 - pivot[1], .196 - pivot[2]})
			for j := range toe {
				toe[j] += pivot[j]
			}
			toe = rotatedOffset(foot, toe)
			floorY := rest[side+"Foot"][1] + foot.Y
			if floorY+math.Min(heel[1], toe[1]) < -1e-8 {
				t.Fatalf("%s sole below floor at %.3f: heel %.4f, toe %.4f", side, u, floorY+heel[1], floorY+toe[1])
			}
			if (u <= backflipTakeoff || u >= backflipLand) && (math.Abs(floorY+toe[1]) > 1e-8 || math.Abs(foot.Z+toe[2]-.196) > 1e-8) {
				t.Fatalf("%s forefoot moved during contact at %.3f", side, u)
			}
		}
		if i == 0 || i == 1000 {
			for name, key := range pose {
				var expectedPitch float64
				if i == 1000 && (name == "hips" || SolvedLeg(name)) {
					expectedPitch = -360
				}
				if math.Abs(key.Pitch-expectedPitch)+math.Abs(key.X)+math.Abs(key.Y)+math.Abs(key.Z)+math.Abs(key.Roll)+math.Abs(key.Yaw) > 1e-8 {
					t.Fatalf("%s failed to return to standing at %.3f: %+v", name, u, key)
				}
			}
		}
	}

	mid, err := backflipPose((backflipTakeoff+backflipLand)/2, rest)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(mid["hips"].Pitch+180) > 8 || math.Abs(mid["leftUpperLeg"].Pitch-mid["leftLowerLeg"].Pitch) < 110 || mid["leftFoot"].Y < .8 {
		t.Fatalf("midflight pose should be inverted and tucked: %+v", mid)
	}
}

func TestBackflipPelvisContactVelocity(t *testing.T) {
	rest := map[string][3]float64{}
	for _, b := range HumanBones() {
		rest[b.Name] = b.Rest
	}
	const dt = 1e-6
	for _, contact := range []float64{backflipTakeoff, backflipLand} {
		var samples [3]Key
		for i := range samples {
			pose, err := backflipPose(contact+float64(i-1)*dt, rest)
			if err != nil {
				t.Fatal(err)
			}
			samples[i] = pose["hips"]
		}
		a, b, c := samples[0], samples[1], samples[2]
		velocityChange := math.Hypot(c.Y-2*b.Y+a.Y, c.Z-2*b.Z+a.Z) / dt
		if velocityChange > .002 {
			t.Fatalf("hip velocity jumped at %.3f: %g", contact, velocityChange)
		}
	}
}
