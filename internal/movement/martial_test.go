package movement

import (
	"math"
	"testing"
)

func TestMartialLegContacts(t *testing.T) {
	for _, name := range []string{"karate", "taekwondo"} {
		t.Run(name, func(t *testing.T) {
			rest := make(map[string][3]float64)
			for _, bone := range HumanBones() {
				rest[bone.Name] = bone.Rest
			}
			for i := range 401 {
				u := float64(i) / 400
				pose, err := martialPose(name, u, rest)
				if err != nil {
					t.Fatalf("phase %.3f: %v", u, err)
				}
				for _, side := range []string{"left", "right"} {
					foot := pose[side+"Foot"]
					if i == 0 || i == 400 {
						if foot != (Key{}) {
							t.Fatalf("%s foot ended away from its mark at %.3f: %v", side, u, foot)
						}
					}
					if (name == "taekwondo" && side == "left" || name == "karate" && side == "right") &&
						(foot.X != 0 || foot.Y != 0 || foot.Z != 0) {
						t.Fatalf("%s support foot moved at %.3f: %v", side, u, foot)
					}
					for _, z := range []float64{-.071, .196} {
						for _, x := range []float64{-.052, .052} {
							y := rest[side+"Foot"][1] + foot.Y + rotatedOffset(foot, [3]float64{x, -.09, z})[1]
							if y < -1e-7 {
								t.Fatalf("%s sole below floor by %.4f m at %.3f", side, -y, u)
							}
						}
					}
					chain := []string{"hips", side + "UpperLeg", side + "LowerLeg", side + "Foot"}
					for j := 1; j < len(chain); j++ {
						parent, child := chain[j-1], chain[j]
						bind := openVector(rest[child]).sub(openVector(rest[parent]))
						a, b := pose[parent], pose[child]
						want := openVector(rotatedOffset(a, bind))
						got := bind.add(openVector{b.X - a.X, b.Y - a.Y, b.Z - a.Z})
						if gap := got.sub(want); gap.dot(gap) > 1e-14 {
							t.Fatalf("%s chain gap %v at %.3f", child, gap, u)
						}
					}
				}
			}
		})
	}
}

func TestKarateBlockAndPunchAccents(t *testing.T) {
	rest := make(map[string][3]float64)
	for _, bone := range HumanBones() {
		rest[bone.Name] = bone.Rest
	}
	poseAt := func(u float64) map[string]Key {
		pose, err := martialPose("karate", u, rest)
		if err != nil {
			t.Fatal(err)
		}
		return pose
	}
	block, right, left := poseAt(.30), poseAt(.49), poseAt(.66)
	wrist := func(pose map[string]Key, side string) openVector {
		return openWorld(pose, side+"Hand", openVector{})
	}
	if wrist(block, "left")[1] < 1.54 {
		t.Fatalf("block did not rise into a high guard: %v", wrist(block, "left"))
	}
	if wrist(right, "right")[2]-wrist(right, "left")[2] < .4 || wrist(left, "left")[2]-wrist(left, "right")[2] < .4 {
		t.Fatal("alternating extensions did not clear each chambered hand")
	}
	if block["leftFoot"] != right["leftFoot"] || right["leftFoot"] != left["leftFoot"] {
		t.Fatal("lead foot did not stay planted through the accents")
	}
}

func TestTaekwondoChamberExtensionAndRecoil(t *testing.T) {
	rest := make(map[string][3]float64)
	for _, bone := range HumanBones() {
		rest[bone.Name] = bone.Rest
	}
	poseAt := func(u float64) map[string]Key {
		pose, err := martialPose("taekwondo", u, rest)
		if err != nil {
			t.Fatal(err)
		}
		return pose
	}
	chamber, peak, recoil := poseAt(.40), poseAt(.53), poseAt(.64)
	bend := func(pose map[string]Key) float64 {
		return math.Abs(pose["rightLowerLeg"].Pitch - pose["rightUpperLeg"].Pitch)
	}
	if bend(chamber) < 90 || bend(peak) > 20 || bend(recoil) < 90 {
		t.Fatal("the kicking leg must fold before and after extension")
	}
	if peak["rightFoot"].Y < 1.25 || peak["rightFoot"].Y-chamber["rightFoot"].Y < .65 {
		t.Fatalf("kick did not rise from the chamber into a high extension: %v", peak["rightFoot"])
	}
	if math.Abs(peak["leftFoot"].Yaw) < 40 || peak["hips"].X < .08 {
		t.Fatal("pelvis and supporting pivot did not shift into the raised pose")
	}
}
