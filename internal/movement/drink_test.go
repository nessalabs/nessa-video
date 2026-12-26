package movement

import (
	"math"
	"testing"
)

func TestDrinkKeepsRimAtLipsThroughSip(t *testing.T) {
	rest := map[string][3]float64{}
	for _, joint := range HumanBones() {
		rest[joint.Name] = joint.Rest
	}
	tracks, err := HumanTracks("drink", map[string]float64{"duration": 3.4}, rest)
	if err != nil {
		t.Fatal(err)
	}
	worldPoint := func(i int, name string, local [3]float64) [3]float64 {
		for name != "" {
			joint, _ := HumanBone(name)
			offset := joint.Rest
			for axis, parent := range rest[joint.Parent] {
				offset[axis] -= parent
			}
			key := tracks[name][i]
			local = rotatedOffset(key, local)
			for axis, value := range [3]float64{key.X, key.Y, key.Z} {
				local[axis] += offset[axis] + value
			}
			name = joint.Parent
		}
		return local
	}

	// Match Lucien's mouth and the upper rear rim of the mug in the study.
	// The mug starts upside down in bind space and inherits the wrist.
	var worst float64
	count := len(tracks["hips"]) - 1
	for i := range tracks["hips"] {
		u := float64(i) / float64(count)
		if u < .43 || u > .69 {
			continue
		}
		rim := worldPoint(i, "rightHand", [3]float64{0, -.104, -.005})
		lip := worldPoint(i, "jaw", [3]float64{0, -.0158, .0944})
		gap := math.Hypot(math.Hypot(rim[0]-lip[0], rim[1]-lip[1]), rim[2]-lip[2])
		worst = max(worst, gap)
		if gap > .012 {
			t.Errorf("rim %0.1f mm from lips at phase %0.3f", gap*1000, u)
		}
	}
	t.Logf("largest rim-to-lip distance %.1f mm during the sip", worst*1000)

	start := worldPoint(0, "rightHand", [3]float64{})
	glance := int(.08 * float64(count))
	wrist := worldPoint(glance, "rightHand", [3]float64{})
	if tracks["head"][glance].Pitch < 3 || math.Abs(wrist[1]-start[1]) > .01 {
		t.Fatal("glance should visibly lead the mug lift")
	}
}
