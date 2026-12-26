package movement

import (
	"math"
	"testing"
)

func TestVaultPlantsRightPalmAndClearsRail(t *testing.T) {
	rest := make(map[string][3]float64)
	for _, bone := range HumanBones() {
		rest[bone.Name] = bone.Rest
	}
	legs, err := humanLegs(rest)
	if err != nil {
		t.Fatal(err)
	}
	var palmGap, railPenetration, groundPenetration float64
	var palmAt, railAt, groundAt float64
	var previous map[string]Key
	for i := range 401 {
		u := float64(i) / 400
		pose, feet := parkourPose("vault", u)
		if err := groundLegs(pose, rest["hips"], legs, feet); err != nil {
			t.Fatalf("pose %.3f: %v", u, err)
		}
		if u >= vaultPlant && u <= vaultRelease {
			palm := openWorld(pose, "rightHand", openHandContact)
			palmNormal := openWorld(pose, "rightHand", openHandContact.add(openVector{1, 0, 0})).sub(palm)
			if palmNormal[1] > -.999 {
				t.Errorf("contact palm tilts away from the rail at %.3f", u)
			}
			gap := palm.sub(vaultGrip)
			if d := math.Sqrt(gap.dot(gap)); d > palmGap {
				palmGap, palmAt = d, u
			}
		}
		if previous != nil {
			for _, role := range []string{"rightUpperArm", "rightLowerArm", "rightHand"} {
				a, b := pose[role], previous[role]
				if math.Abs(a.Pitch-b.Pitch) > 40 || math.Abs(a.Yaw-b.Yaw) > 40 || math.Abs(a.Roll-b.Roll) > 40 {
					t.Errorf("%s turns too far in a frame at %.3f: %v to %v", role, u, b, a)
				}
			}
		}
		previous = pose
		for i, foot := range feet {
			ankle := legs[i].ankle
			knee := pose[legs[i].side+"LowerLeg"]
			kneePos := openVector(legs[i].knee).add(openVector{knee.X, knee.Y, knee.Z})
			anklePos := openVector(ankle).add(openVector{foot.X, foot.Y, foot.Z})
			for sample := range 11 {
				point := kneePos.add(anklePos.sub(kneePos).scale(float64(sample) / 10))
				if point[2] >= .84 && point[2] <= 1.08 && .68-point[1] > railPenetration {
					railPenetration, railAt = .68-point[1], u
				}
			}
			for _, z := range []float64{-.071, 0, .115, .196} {
				local := openVector(rotatedOffset(foot, [3]float64{0, -.09, min(z, .115)}))
				local[2] += max(0, z-.115)
				pos := local.add(ankle).add(openVector{foot.X, foot.Y, foot.Z})
				if pos[2] >= .84 && pos[2] <= 1.08 && .64-pos[1] > railPenetration {
					railPenetration, railAt = .64-pos[1], u
				}
				if -pos[1] > groundPenetration {
					groundPenetration, groundAt = -pos[1], u
				}
			}
		}
	}
	if palmGap > .002 {
		t.Errorf("right palm is %.3f m off the rail at %.3f", palmGap, palmAt)
	}
	if railPenetration > .002 {
		t.Errorf("leg or shoe penetrates rail by %.3f m at %.3f", railPenetration, railAt)
	}
	if groundPenetration > .004 {
		t.Errorf("shoe penetrates ground by %.3f m at %.3f", groundPenetration, groundAt)
	}
}

func TestPrecisionJumpLandsTogetherAndSettles(t *testing.T) {
	var compression, apex, landingPitch float64
	for i := range 201 {
		u := float64(i) / 200
		pose, feet := parkourPose("precision-jump", u)
		if feet[0] != feet[1] {
			t.Fatalf("precision jump split the feet at %.3f", u)
		}
		if u > .73 && u < .75 {
			landingPitch = max(landingPitch, feet[0].Pitch)
		}
		if u > .73 {
			// During heel lowering, the toe remains at the same floor
			// contact. Compare its grounded sole location.
			y, z := jumpToeOffset(feet[0].Pitch)
			if diff := math.Abs(feet[0].Y - y); diff > .002 {
				t.Errorf("forefoot lifts %.3f m at %.3f", diff, u)
			}
			if diff := math.Abs(feet[0].Z - z - precisionDistance); diff > .002 {
				t.Errorf("forefoot slides %.3f m at %.3f", diff, u)
			}
			compression = min(compression, pose["hips"].Y)
		}
		apex = max(apex, pose["hips"].Y)
	}
	pose, feet := parkourPose("precision-jump", 1)
	end := Key{Z: precisionDistance}
	if apex < .28 || compression > -.17 || landingPitch < 10 || pose["hips"] != end || feet != [2]Key{end, end} {
		t.Fatalf("unexpected apex %.3f, landing compression %.3f, landing pitch %.1f, final pose %v, feet %v", apex, compression, landingPitch, pose["hips"], feet)
	}
}
