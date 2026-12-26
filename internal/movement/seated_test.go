package movement

import (
	"math"
	"testing"
)

func TestSitAndEatShareAContactPose(t *testing.T) {
	seated, beforeEating := seatedPose("sit", 1), seatedPose("eat", 0)
	rest := map[string][3]float64{}
	for _, bone := range HumanBones() {
		rest[bone.Name] = bone.Rest
		if seated[bone.Name] != beforeEating[bone.Name] {
			t.Errorf("joint %s moves at the transition", bone.Name)
		}
	}
	for _, action := range []string{"sit", "eat"} {
		tracks, err := HumanTracks(action, map[string]float64{"duration": 3}, rest)
		if err != nil {
			t.Fatal(err)
		}
		for _, side := range []string{"leftFoot", "rightFoot"} {
			for _, key := range tracks[side] {
				if (Key{Time: key.Time}) != key {
					t.Fatalf("%s moves planted %s at %g", action, side, key.Time)
				}
			}
		}
	}
	if pose := seatedPose("sit", .4); pose["spine"].Pitch < 8 || pose["hips"].Y > -.1 {
		t.Fatal("descent should lean over the feet before settling")
	}
	if seated["hips"].Z != -.430 || math.Abs(.96+seated["hips"].Y-.53) > 1e-9 {
		t.Fatal("seated hips should land over the seat")
	}
}

func TestEatingSpoonReachesPlateAndLips(t *testing.T) {
	point := func(pose map[string]Key, joint string, local [3]float64) [3]float64 {
		for joint != "" {
			bone, _ := HumanBone(joint)
			parent, _ := HumanBone(bone.Parent)
			key := pose[joint]
			local = rotatedOffset(key, local)
			for axis, offset := range [3]float64{key.X, key.Y, key.Z} {
				local[axis] += bone.Rest[axis] - parent.Rest[axis] + offset
			}
			joint = bone.Parent
		}
		return local
	}
	distance := func(a, b [3]float64) float64 {
		return math.Hypot(math.Hypot(a[0]-b[0], a[1]-b[1]), a[2]-b[2])
	}
	spoonOffset := [3]float64{0, -.055, .16}
	plate := point(seatedPose("eat", .30), "rightHand", spoonOffset)
	if gap := distance(plate, [3]float64{-.13, .803, .409}); gap > .009 {
		t.Fatalf("spoon misses the plate by %.1f mm", gap*1000)
	}

	var worst float64
	for i := 56; i <= 64; i++ {
		pose := seatedPose("eat", float64(i)/100)
		spoon := point(pose, "rightHand", spoonOffset)
		lip := point(pose, "jaw", [3]float64{0, -.0158, .0944})
		worst = max(worst, distance(spoon, lip))
	}
	if worst > .025 {
		t.Fatalf("spoon drifts %.1f mm from the lips", worst*1000)
	}
	t.Logf("largest spoon-to-lip distance %.1f mm", worst*1000)
}
