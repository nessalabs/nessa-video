package movement

import (
	"math"
	"testing"
)

func TestOpenKeepsGripOnHingedHandle(t *testing.T) {
	for _, action := range []string{"open-door", "open-cabinet"} {
		t.Run(action, func(t *testing.T) {
			rest := map[string][3]float64{}
			for _, bone := range HumanBones() {
				rest[bone.Name] = bone.Rest
			}
			tracks, err := HumanTracks(action, map[string]float64{"duration": 2.5}, rest)
			if err != nil {
				t.Fatal(err)
			}
			count := len(tracks["hips"]) - 1
			for i := 0; i <= count; i++ {
				u := float64(i) / float64(count)
				if u < .31 || u > .79 {
					continue
				}
				pose := make(map[string]Key, len(tracks))
				for name, track := range tracks {
					pose[name] = track[i]
				}
				grip := openWorld(pose, "rightHand", openHandContact)
				target, _ := openGrip(action, u)
				delta := grip.sub(target)
				if gap := math.Sqrt(delta.dot(delta)); gap > .001 {
					t.Errorf("hand slipped %.1f mm at %.3f", gap*1000, u)
				}
			}
		})
	}
}

func TestOpenAnticipatesAndReleases(t *testing.T) {
	for _, action := range []string{"open-door", "open-cabinet"} {
		start := openPose(action, 0)
		end := openPose(action, 1)
		early := openPose(action, .075)
		held := openPose(action, .56)
		released := openPose(action, .91)
		if len(start) != 0 || len(end) != 0 || early["head"].Pitch <= 0 || early["rightUpperArm"] != (Key{}) {
			t.Errorf("%s did not lead with the gaze and return to rest", action)
		}
		if held["rightIndexProximal"].Roll < 35 || released["rightIndexProximal"].Roll != 0 {
			t.Errorf("%s never gripped or never released the handle", action)
		}
	}
}

func TestOpenWristTrackHasNoFullTurns(t *testing.T) {
	for _, action := range []string{"open-door", "open-cabinet", "push-door"} {
		var prev map[string]Key
		for i := 0; i <= 120; i++ {
			pose := openPose(action, float64(i)/120)
			if prev != nil {
				for _, role := range []string{"rightUpperArm", "rightLowerArm", "rightHand"} {
					a, b := pose[role], prev[role]
					if math.Abs(a.Pitch-b.Pitch) > 40 || math.Abs(a.Yaw-b.Yaw) > 40 || math.Abs(a.Roll-b.Roll) > 40 {
						t.Errorf("%s %s turns too far in a frame at %d: %v to %v", action, role, i, b, a)
					}
				}
			}
			prev = pose
		}
	}
}

func TestPushDoorReleasesBeforeTheDoorStops(t *testing.T) {
	const action = "push-door"
	rest := map[string][3]float64{}
	for _, bone := range HumanBones() {
		rest[bone.Name] = bone.Rest
	}
	tracks, err := HumanTracks(action, map[string]float64{"duration": 1.4}, rest)
	if err != nil {
		t.Fatal(err)
	}
	count := len(tracks["hips"]) - 1
	for i := 0; i <= count; i++ {
		u := float64(i) / float64(count)
		if u < .255 || u > .50 {
			continue
		}
		pose := make(map[string]Key, len(tracks))
		for name, track := range tracks {
			pose[name] = track[i]
		}
		palm := openWorld(pose, "rightHand", openHandContact)
		handle, _ := openGrip(action, u)
		delta := palm.sub(handle)
		if gap := math.Sqrt(delta.dot(delta)); gap > .001 {
			t.Errorf("palm %.1f mm from handle at %.3f", gap*1000, u)
		}
	}
	_, releaseAngle := openGrip(action, .50)
	_, endAngle := openGrip(action, .88)
	if releaseAngle < 20 || releaseAngle > 35 || endAngle != 90 {
		t.Fatalf("unexpected door angles at release %.1f and stop %.1f", releaseAngle, endAngle)
	}
	pose := openPose(action, .74)
	palm := openWorld(pose, "rightHand", openHandContact)
	handle, _ := openGrip(action, .74)
	delta := palm.sub(handle)
	if math.Sqrt(delta.dot(delta)) < .20 || pose["rightIndexProximal"].Roll != 0 {
		t.Fatal("hand follows the door after release")
	}
}
