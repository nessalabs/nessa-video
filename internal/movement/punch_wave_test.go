package movement

import "testing"

func TestWaveSequencing(t *testing.T) {
	rest := Performance("wave", 0)
	glance := Performance("wave", .07)
	if glance["leftEye"].Yaw < 4 || glance["leftUpperArm"] != rest["leftUpperArm"] {
		t.Fatal("the glance should precede the arm lift")
	}
	first, second := Performance("wave", .32), Performance("wave", .43)
	if second["leftLowerArm"].Pitch-first["leftLowerArm"].Pitch < 12 ||
		second["leftHand"].Pitch-first["leftHand"].Pitch > -25 {
		t.Fatal("the elbow and wrist should both contribute to the wave")
	}
	late := Performance("wave", .9)
	if late["leftLowerArm"].Pitch >= rest["leftLowerArm"].Pitch-12 ||
		late["leftShoulder"].Roll >= first["leftShoulder"].Roll/2 {
		t.Fatal("the shoulder should settle before the forearm")
	}
}

func TestPunchTransferAndRecovery(t *testing.T) {
	prep := Performance("punch", .22)
	drive := Performance("punch", .43)
	extension := Performance("punch", .60)
	if drive["hips"].Z-prep["hips"].Z < .03 || drive["rightLowerArm"].Pitch > -85 {
		t.Fatal("forward body transfer should begin during the arm's windup")
	}
	if extension["rightLowerArm"].Pitch < -15 || extension["hips"].Z <= drive["hips"].Z {
		t.Fatal("the arm should extend through the body transfer")
	}
	recovery := Performance("punch", .79)
	end := Performance("punch", 1)
	if recovery["rightLowerArm"].Pitch >= end["rightLowerArm"].Pitch-15 || recovery["hips"].Y >= end["hips"].Y-.015 {
		t.Fatal("the elbow should retract before the pelvis has settled")
	}
}
