package movement

import (
	"math"
	"reflect"
	"testing"
)

func TestEmotionGroundedAndContinuous(t *testing.T) {
	rest := make(map[string][3]float64, len(bones))
	for _, bone := range HumanBones() {
		rest[bone.Name] = bone.Rest
	}
	legs, err := humanLegs(rest)
	if err != nil {
		t.Fatal(err)
	}
	neutral := emotionPose("joy", 0)
	for _, emotion := range []string{"joy", "sadness", "fear", "anger", "surprise", "affection"} {
		t.Run(emotion, func(t *testing.T) {
			if !reflect.DeepEqual(neutral, emotionPose(emotion, 0)) || !reflect.DeepEqual(neutral, emotionPose(emotion, 1)) {
				t.Fatal("expression must enter and leave the common resting posture")
			}
			previous := neutral
			for i := 0; i <= 600; i++ {
				pose := emotionPose(emotion, float64(i)/600)
				if len(pose) != len(neutral) {
					t.Fatalf("expression changed the channels at sample %d", i)
				}
				for name, current := range pose {
					if _, known := HumanBone(name); !known || SolvedLeg(name) {
						t.Fatalf("expression animated unexpected bone %q", name)
					}
					before := previous[name]
					change := math.Max(math.Abs(current.Pitch-before.Pitch), math.Max(math.Abs(current.Yaw-before.Yaw), math.Abs(current.Roll-before.Roll)))
					if math.IsNaN(change) || change > 2 {
						t.Fatalf("%s rotated %.2f° in one sample at %d", name, change, i)
					}
				}
				previous = pose
				if err := groundLegs(pose, rest["hips"], legs, [2]Key{}); err != nil {
					t.Fatalf("stance sample %d failed: %v", i, err)
				}
				if pose["leftFoot"] != (Key{}) || pose["rightFoot"] != (Key{}) {
					t.Fatalf("stance moved at sample %d", i)
				}
			}
		})
	}
	if emotionPose("unknown", .5) != nil || emotionPose("joy", math.NaN()) != nil {
		t.Fatal("invalid emotion sample must return nil")
	}
}

func TestEmotionSilhouettes(t *testing.T) {
	sample := func(name string, at float64) (map[string]Key, [3]float64, [3]float64, [3]float64) {
		p := emotionPose(name, at)
		return p,
			gestureWorldPoint(p, "head", [3]float64{}),
			gestureWorldPoint(p, "leftHand", [3]float64{0, -.05, 0}),
			gestureWorldPoint(p, "rightHand", [3]float64{0, -.05, 0})
	}
	joy, joyHead, joyLeft, joyRight := sample("joy", .42)
	sad, sadHead, sadLeft, sadRight := sample("sadness", .6)
	fear, fearHead, fearLeft, fearRight := sample("fear", .4)
	anger, angerHead, _, _ := sample("anger", .47)
	surprise, surpriseHead, surpriseLeft, surpriseRight := sample("surprise", .32)
	affection, _, affectionLeft, affectionRight := sample("affection", .56)

	if joyLeft[0]-joyRight[0] < 1 || joyHead[1]-sadHead[1] < .09 || joy["jaw"].Pitch < 10 {
		t.Fatalf("joy should lift the head and open the chest and arms; head %v, hands %v %v", joyHead, joyLeft, joyRight)
	}
	if sadLeft[1] > .86 || sadRight[1] > .86 || sad["head"].Pitch < 12 || emotionPose("sadness", .14)["leftEye"].Pitch < 10 {
		t.Fatalf("sadness should drop gaze and leave the hands hanging; head %v, hands %v %v", sadHead, sadLeft, sadRight)
	}
	if fear["hips"].Z > -.08 || fearLeft[2]-fearHead[2] < .15 || fearRight[2]-fearHead[2] < .15 ||
		fearLeft[0]-fearRight[0] >= surpriseLeft[0]-surpriseRight[0]-.15 || fearHead[1] >= surpriseHead[1]-.04 {
		t.Fatalf("fear should contract behind raised hands; head %v, hands %v %v; surprise head %v hands %v %v", fearHead, fearLeft, fearRight, surpriseHead, surpriseLeft, surpriseRight)
	}
	if angerHead[2] < .20 || anger["rightMiddleIntermediate"].Roll < 75 || anger["leftMiddleIntermediate"].Roll > -75 {
		t.Fatalf("anger should drive forward with clenched fists; head %v", angerHead)
	}
	if surprise["jaw"].Pitch < 18 || surprise["leftLittleProximal"].Pitch < 9 || surprise["rightLittleProximal"].Pitch < 8 ||
		emotionPose("surprise", .60)["jaw"].Pitch > 3 {
		t.Fatalf("surprise should briefly drop the jaw and spread the hands; head %v, hands %v %v", surpriseHead, surpriseLeft, surpriseRight)
	}
	if affection["head"].Roll > -10 || affectionRight[1]-affectionLeft[1] < .30 || math.Abs(affectionRight[0]) > .12 {
		t.Fatalf("affection should tilt the head and bring one hand over the chest; hands %v %v", affectionLeft, affectionRight)
	}
}

func TestSurpriseKeepsBalance(t *testing.T) {
	rest := gestureWorldPoint(emotionPose("surprise", 0), "head", [3]float64{})
	var retreat, tilt float64
	for i := 0; i <= 150; i++ {
		p := emotionPose("surprise", float64(i)/150)
		head := gestureWorldPoint(p, "head", [3]float64{})
		forward := gestureWorldPoint(p, "head", [3]float64{0, 0, 1})
		retreat = max(retreat, rest[2]-head[2])
		tilt = max(tilt, math.Asin(forward[1]-head[1])*180/math.Pi)
	}
	t.Logf("peak head retreat %.1f cm, upward tilt %.1f degrees", 100*retreat, tilt)
	if retreat > .075 || tilt > 12 {
		t.Fatal("surprise tips the actor backwards")
	}
}
