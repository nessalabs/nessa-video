package movement

import (
	"math"
	"testing"
)

func TestUpperGaitOpposesArmAndLeg(t *testing.T) {
	for _, name := range []string{"walk", "jog", "run"} {
		t.Run(name, func(t *testing.T) {
			params := Defaults(name)
			left := UpperGait(name, params, 2)
			right := UpperGait(name, params, 3)
			if !(left["hips"].X > 0 && right["hips"].X < 0) {
				t.Fatal("pelvis must shift toward the loaded leg")
			}
			if !(left["leftUpperArm"].Pitch > 0 && left["rightUpperArm"].Pitch < 0 &&
				right["leftUpperArm"].Pitch < 0 && right["rightUpperArm"].Pitch > 0) {
				t.Fatal("the arm opposite the loaded leg must swing forward")
			}
			if !(left["rightLowerArm"].Pitch < left["leftLowerArm"].Pitch) {
				t.Fatal("elbow flexion must increase on the forward arm")
			}
			if !(left["leftIndexProximal"].Roll < 0 && left["rightIndexProximal"].Roll > 0) {
				t.Fatal("the fingers should curl toward the palms")
			}
		})
	}
}

func TestUpperGaitPhaseAndGaze(t *testing.T) {
	params := Defaults("run")
	params["cadence"] = .9
	params["steps"] = 16
	params["end-cadence"] = 4
	thoraxYaw := func(pose map[string]Key) float64 {
		return pose["hips"].Yaw + pose["spine"].Yaw + pose["chest"].Yaw + pose["upperChest"].Yaw
	}
	// Keep the same contact side when comparing both ends of the speed ramp.
	start := UpperGait("run", params, 1)
	end := UpperGait("run", params, 15)
	if start["hips"].Yaw*thoraxYaw(start) <= 0 || end["hips"].Yaw*thoraxYaw(end) >= 0 {
		t.Fatal("thorax rotation should oppose the pelvis more as cadence increases")
	}
	for step := .1; step < params["steps"]; step += .1 {
		pose := UpperGait("run", params, step)
		bodyPitch := pose["spine"].Pitch + pose["chest"].Pitch + pose["upperChest"].Pitch
		gazePitch := bodyPitch + pose["neck"].Pitch + pose["head"].Pitch
		gazeYaw := thoraxYaw(pose) + pose["neck"].Yaw + pose["head"].Yaw
		if bodyPitch <= 0 || math.Abs(gazePitch) > 2.5 || math.Abs(gazeYaw) > 1 {
			t.Fatalf("gaze drifts at step %.3f, torso pitch %.3f, gaze pitch %.3f, gaze yaw %.3f",
				step, bodyPitch, gazePitch, gazeYaw)
		}
	}
}

func TestUpperGaitSettlesAtEndpoints(t *testing.T) {
	for _, name := range []string{"walk", "jog", "run"} {
		params := Defaults(name)
		for _, step := range []float64{0, params["steps"]} {
			if pose := UpperGait(name, params, step); len(pose) > 0 {
				t.Errorf("%s is not at rest at step %.3f", name, step)
			}
		}
		for _, step := range []float64{.0001, params["steps"] - .0001} {
			for joint, key := range UpperGait(name, params, step) {
				if math.Abs(key.X)+math.Abs(key.Pitch)+math.Abs(key.Yaw)+math.Abs(key.Roll) > 1e-4 {
					t.Errorf("%s %s jumps at step %.4f, pose %+v", name, joint, step, key)
				}
			}
		}
	}
}
