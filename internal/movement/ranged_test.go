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

func TestRangedStance(t *testing.T) {
	for _, action := range []string{"shoot", "archery"} {
		plant := rangedStep(action, .4)
		if plant.X < .09 || plant.Z < .09 || plant.Y != 0 || rangedStep(action, .13).Y < .04 || rangedStep(action, .87).Y < .04 ||
			rangedStep(action, 0) != (Key{}) || rangedStep(action, 1) != (Key{}) {
			t.Fatalf("%s must step out and recover", action)
		}
		for i := 45; i <= 72; i++ {
			u := float64(i) / 100
			if rangedStep(action, u) != plant {
				t.Fatalf("%s front foot slid at %g", action, u)
			}
			pose := rangedPose(action, u)
			right := gestureWorldPoint(pose, "rightHand", [3]float64{})
			if action == "shoot" {
				left := gestureWorldPoint(pose, "leftHand", [3]float64{})
				if math.Hypot(left[0]-right[0], math.Hypot(left[1]-right[1], left[2]-right[2])) > .08 {
					t.Fatalf("hands separated through recoil at %g", u)
				}
			} else if i >= 50 && i <= 65 {
				head := gestureWorldPoint(pose, "head", [3]float64{})
				if math.Abs(head[1]-right[1]) > .07 || math.Hypot(head[0]-right[0], head[2]-right[2]) > .21 {
					t.Fatalf("drawing hand %v lost contact with cheek area %v at %g", right, head, u)
				}
			}
		}
	}
}
