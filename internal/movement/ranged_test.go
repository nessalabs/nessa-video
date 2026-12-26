package movement

import (
	"math"
	"reflect"
	"testing"
)

func TestRangedPoseRest(t *testing.T) {
	for _, name := range []string{"shoot", "archery"} {
		t.Run(name, func(t *testing.T) {
			first, last := rangedPose(name, 0), rangedPose(name, 1)
			if len(first) == 0 || !reflect.DeepEqual(first, last) {
				t.Fatal("gesture must return to its starting pose")
			}
			for i := 0; i <= 100; i++ {
				for name, key := range rangedPose(name, float64(i)/100) {
					if _, ok := HumanBone(name); !ok {
						t.Fatalf("unknown joint %s", name)
					}
					if (name != "hips" && (key.X != 0 || key.Y != 0 || key.Z != 0)) || (name == "hips" && key.Y > 0) {
						t.Fatalf("gesture broke grounded stance at %s: %+v", name, key)
					}
				}
			}
		})
	}
	if rangedPose("unknown", .5) != nil || rangedPose("shoot", math.NaN()) != nil {
		t.Fatal("invalid samples must have no pose")
	}
}

func TestStageBlasterPresentationAndAccent(t *testing.T) {
	// The bright cap in ranged.reel sits along the prop's local -Y axis.
	points := func(u float64) (body, cap [3]float64) {
		pose := rangedPose("shoot", u)
		return gestureWorldPoint(pose, "rightHand", [3]float64{.018, -.117, 0}),
			gestureWorldPoint(pose, "rightHand", [3]float64{.018, -.24, 0})
	}
	_, down := points(0)
	body, cap := points(.52)
	accentBody, accentCap := points(.59)
	_, recovery := points(.72)
	if cap[2]-body[2] < .115 || math.Abs(cap[1]-body[1]) > .02 || cap[1]-down[1] < .5 {
		t.Fatalf("cap should read horizontally forward in the hold: body %v, cap %v, rest %v", body, cap, down)
	}
	if accentCap[1]-accentBody[1] < .04 || recovery[1] > accentCap[1]-.03 {
		t.Fatalf("the short prop accent should rise and settle: top %v, body %v, recovery %v", accentCap, accentBody, recovery)
	}
}

func TestStageBowPresentationAndRelease(t *testing.T) {
	points := func(u float64) (bow, top, bottom, free [3]float64) {
		pose := rangedPose("archery", u)
		return gestureWorldPoint(pose, "leftHand", [3]float64{-.018, -.056, 0}),
			gestureWorldPoint(pose, "leftHand", [3]float64{-.018, .077, .399}),
			gestureWorldPoint(pose, "leftHand", [3]float64{-.018, .077, -.399}),
			gestureWorldPoint(pose, "rightHand", [3]float64{})
	}
	rest, _, _, _ := points(0)
	bow, top, bottom, free := points(.65)
	after, _, _, open := points(.72)
	if top[1]-bottom[1] < .73 || bow[1]-rest[1] < .35 || bow[2]-rest[2] < .27 {
		t.Fatalf("bow should present upright and forward: bow %v, tips %v to %v, rest %v", bow, bottom, top, rest)
	}
	if math.Hypot(open[0]-free[0], open[2]-free[2]) < .15 || math.Hypot(after[0]-bow[0], after[2]-bow[2]) > .12 {
		t.Fatalf("the release should carry the free hand while the bow stays presented: bow %v to %v, free hand %v to %v", bow, after, free, open)
	}
	if rangedPose("archery", .72)["rightMiddleProximal"].Roll > rangedPose("archery", .65)["rightMiddleProximal"].Roll-25 {
		t.Fatal("the free hand should open on the release")
	}
}
