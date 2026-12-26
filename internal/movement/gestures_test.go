package movement

import (
	"math"
	"reflect"
	"testing"
)

func gestureWorldPoint(pose map[string]Key, name string, local [3]float64) [3]float64 {
	for name != "" {
		joint, _ := HumanBone(name)
		parent, _ := HumanBone(joint.Parent)
		key := pose[name]
		local = rotatedOffset(key, local)
		for axis, value := range [3]float64{key.X, key.Y, key.Z} {
			local[axis] += joint.Rest[axis] - parent.Rest[axis] + value
		}
		name = joint.Parent
	}
	return local
}

func TestGestureEndpoints(t *testing.T) {
	for _, gesture := range []string{"point", "listen", "peek", "high-five"} {
		t.Run(gesture, func(t *testing.T) {
			rest := gesturePose(gesture, 0)
			if len(rest) < 6 || !reflect.DeepEqual(rest, gesturePose(gesture, 1)) {
				t.Fatal("gesture does not return to the starting posture")
			}
			for i := 0; i <= 100; i++ {
				pose := gesturePose(gesture, float64(i)/100)
				for bone := range pose {
					if _, ok := HumanBone(bone); !ok {
						t.Fatalf("unknown humanoid joint %s", bone)
					}
				}
				if pose["hips"].Y > 0 {
					t.Fatal("grounded gesture lifted the hips above standing height")
				}
			}
		})
	}
}

func TestHighFivePalmsMeet(t *testing.T) {
	contact := [3]float64{.014, -.047, 0}
	pos := func(u float64) [3]float64 {
		return gestureWorldPoint(gesturePose("high-five", u), "rightHand", contact)
	}
	palm := pos(.56)
	// The counterpart turns 180 degrees and starts at the opposite mark.
	gap := 2 * math.Hypot(palm[0]+.20, palm[2]-.43)
	if gap > .005 || math.Abs(palm[1]-1.68) > .004 {
		t.Fatalf("palms %.1f mm apart at contact, sample %v", gap*1000, palm)
	}
	outer := gestureWorldPoint(gesturePose("high-five", .56), "rightHand", [3]float64{.024, -.047, 0})
	if outer[2]-palm[2] < .0098 {
		t.Fatal("palm must face the counterpart")
	}
	if pos(.47)[2] >= palm[2]-.035 || pos(.64)[2] >= palm[2]-.035 {
		t.Fatal("palms should approach and then separate after contact")
	}
}

func TestPointAimAndPeekAnticipation(t *testing.T) {
	pose := gesturePose("point", .55)
	base := gestureWorldPoint(pose, "rightIndexDistal", [3]float64{})
	tip := gestureWorldPoint(pose, "rightIndexDistal", [3]float64{0, -.02, 0})
	if tip[2]-base[2] < .019 || tip[2] < .65 || pose["rightMiddleProximal"].Roll < 40 {
		t.Fatal("index should point forward while other fingers curl")
	}
	look := gesturePose("peek", .19)
	head := gestureWorldPoint(look, "head", [3]float64{})
	pelvis := gestureWorldPoint(look, "hips", [3]float64{})
	if head[0]-pelvis[0] < .014 || look["leftEye"].Yaw < 5 {
		t.Fatal("peek should begin with eyes and head before weight transfer")
	}
}

func TestListenLeansAndHolds(t *testing.T) {
	for _, u := range []float64{.4, .55, .68} {
		pose := Performance("listen", u)
		head := gestureWorldPoint(pose, "head", [3]float64{})
		if head[0] > -.07 || pose["neck"].Roll+pose["head"].Roll < 10 {
			t.Fatalf("expected sustained tilt toward actor's right at %g, head %v", u, head)
		}
	}
}
