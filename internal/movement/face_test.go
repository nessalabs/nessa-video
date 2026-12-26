package movement

import (
	"math"
	"testing"
)

func TestFaceRigAndBlink(t *testing.T) {
	standard := make(map[string]bool)
	for _, bone := range HumanBones() {
		standard[bone.Name] = true
	}
	rest := make(map[string][3]float64)
	for _, bone := range FaceBones() {
		_, duplicate := rest[bone.Name]
		registered, ok := HumanBone(bone.Name)
		if duplicate || standard[bone.Name] || !ok || registered != bone || bone.Parent != "head" {
			t.Fatalf("invalid extra joint %+v", bone)
		}
		rest[bone.Name] = bone.Rest
	}
	if len(rest) != 19 {
		t.Fatalf("got %d extra joints", len(rest))
	}
	for _, emotion := range []string{"", "joy", "anger", "sadness", "fear", "surprise", "affection"} {
		closed := false
		for frame := 0; frame <= 100; frame++ {
			u := float64(frame) / 100
			p := FacePose(emotion, u, MouthShape{})
			for name := range rest {
				k, ok := p[name]
				if !ok || (frame == 0 || frame == 100) && k != (Key{}) {
					t.Fatalf("%q at %g, %s present=%v pose=%+v", emotion, u, name, ok, k)
				}
			}
			if len(p) != len(rest)+1 || p["jaw"] != Performance(emotion, u)["jaw"] {
				t.Fatalf("%q at %g, missing joints or jaw changed", emotion, u)
			}
			for _, side := range []string{"left", "right"} {
				top, bottom := side+"UpperLid", side+"LowerLid"
				gap := rest[top][1] + p[top].Y - rest[bottom][1] - p[bottom].Y
				if gap < -1e-10 || gap > .021 {
					t.Fatalf("%s %s lid gap at %g = %g", emotion, side, u, gap)
				}
				closed = closed || math.Abs(gap) < 1e-10
			}
		}
		if !closed {
			t.Errorf("%q never blinks", emotion)
		}
	}
}

func TestFaceContrasts(t *testing.T) {
	joy := FacePose("joy", .40, MouthShape{})
	soft := FacePose("affection", .55, MouthShape{})
	if joy["leftCheek"].Y <= soft["leftCheek"].Y || soft["leftMouthCorner"].Y <= 0 || soft["leftUpperLid"].Y >= 0 {
		t.Error("expected a stronger cheek lift for laughter and lowered lids with a slight smile for affection")
	}
	sad := FacePose("sadness", .55, MouthShape{})
	angry := FacePose("anger", .45, MouthShape{})
	if sad["leftBrowInner"].Y <= 0 || sad["leftMouthCorner"].Y >= 0 || angry["leftBrowInner"].Y >= 0 || angry["leftLowerLid"].Y <= 0 {
		t.Error("expected knitted brows to lift with sadness and drop with anger")
	}
	fear := FacePose("fear", .25, MouthShape{})
	shock := FacePose("surprise", .25, MouthShape{})
	if fear["leftBrowInner"].X >= 0 || fear["leftMouthCorner"].X <= 0 || shock["leftMouthCorner"].X >= 0 || shock["leftUpperLid"].Y <= 0 {
		t.Error("expected fear to stretch the mouth and surprise to round it")
	}
}

func TestFaceArticulation(t *testing.T) {
	shape := func(s MouthShape) map[string]Key { return FacePose("joy", .4, s) }
	seal := shape(MouthShape{Close: 1})
	if seal["jaw"].Pitch != 0 || seal["lowerLip"].Y <= seal["upperLip"].Y || seal["leftMouthCorner"].Y <= 0 {
		t.Error("lip closure should override jaw opening and preserve the smile")
	}
	round := shape(MouthShape{Round: 1, Open: .3})
	wide := shape(MouthShape{Wide: 1, Open: .3})
	if round["upperLip"].Z <= wide["upperLip"].Z || round["leftMouthCorner"].X >= 0 || wide["leftMouthCorner"].X <= 0 {
		t.Error("rounded lips should project and narrow")
	}
	if round["leftLowerLip"].Roll == 0 || round["leftLowerLip"].Roll != -round["rightLowerLip"].Roll {
		t.Error("the sides of the lip should tilt in opposite directions")
	}
	bite := shape(MouthShape{Bite: 1})
	tongue := shape(MouthShape{Tongue: 1, Open: .3})
	if bite["lowerLip"].Z >= 0 || bite["lowerLip"].Y <= 0 || tongue["tongue"].Z <= 0 || tongue["tongue"].Y <= 0 {
		t.Error("expected a tucked lower lip for a bite and a raised tongue tip for tongue contact")
	}
}

func TestSpeechRestOverridesLaugh(t *testing.T) {
	tracks := Talk([]SpeechWord{{"ah", .3, .8}, {"ah", 2.4, 2.9}}, "joy", 3)
	if tracks["jaw"][90].Pitch != 0 || tracks["leftMouthCorner"][90].Y <= 0 || tracks["jaw"][36].Pitch < 5 {
		t.Fatal("speech should pause with a closed jaw and an active smile")
	}
}

func TestSpeechInertia(t *testing.T) {
	shapes := make([]MouthShape, 9)
	shapes[4].Open = 1
	if jawEnvelope(shapes, 4) >= .3 || jawEnvelope(shapes, 3) <= 0 || jawEnvelope(shapes, 3) != jawEnvelope(shapes, 5) {
		t.Fatal("a single sample should spread evenly around the vowel")
	}
	nods := phraseNods([]SpeechWord{{"I", .2, .27}, {"am", .27, .38}}, []float64{.06, .26, .28, .39, .54})
	if nods[0] > .001 || nods[1] < .99 || nods[2] < .99 || nods[3] <= 0 || nods[4] != 0 {
		t.Fatalf("short words interrupted a phrase nod: %v", nods)
	}
}
