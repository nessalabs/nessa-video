package movement

import (
	"math"
	"testing"
)

func TestSequencePassage(t *testing.T) {
	rest := map[string][3]float64{}
	for _, b := range HumanBones() {
		rest[b.Name] = b.Rest
	}
	walk, run := Defaults("walk"), ChaseDefaults()
	walk["steps"], walk["stride"], walk["cadence"] = 4, .47, 2.5
	run["steps"], run["stride"], run["cadence"], run["end-cadence"] = 10, .95, 2, 4
	actions := []Action{
		{"stairs-up", map[string]float64{"duration": 2.6, "rise": .17, "tread": .30, "steps": 4}},
		{"listen", map[string]float64{"duration": 1.6}},
		{"peek", map[string]float64{"duration": 1.8}},
		{"walk", walk},
		{"push-door", map[string]float64{"duration": 1.6}},
		{"run", run},
	}
	tracks, err := Sequence(actions, rest, .32, 1<<18)
	if err != nil {
		t.Fatal(err)
	}
	clock := tracks["hips"]
	for name, track := range tracks {
		if len(track) != len(clock) {
			t.Fatal(name)
		}
		for i, k := range track {
			if k.Time != clock[i].Time || i > 0 && k.Time <= track[i-1].Time {
				t.Fatalf("bad clock %s %d", name, i)
			}
		}
	}
	offset := 0
	var time, y, z float64
	for _, a := range actions {
		local, err := HumanTracks(a.Name, a.Params, rest)
		if err != nil {
			t.Fatal(err)
		}
		for _, foot := range []string{"leftFoot", "rightFoot"} {
			for i, k := range local[foot] {
				actual := tracks[foot][offset+i]
				if math.Abs(actual.Time-time-k.Time)+math.Abs(actual.Y-y-k.Y)+math.Abs(actual.Z-z-k.Z)+math.Abs(actual.Pitch-k.Pitch) > 1e-8 {
					t.Fatalf("lost %s path during %s at %d", foot, a.Name, i)
				}
			}
		}
		if a.Name == "push-door" {
			for i := 31; i <= 60; i++ {
				pose := map[string]Key{}
				for role, keys := range tracks {
					pose[role] = keys[offset+i]
				}
				grip, _ := openGrip(a.Name, float64(i)/120)
				delta := openWorld(pose, "rightHand", openHandContact).sub(grip.add(openVector{0, y, z}))
				if delta.dot(delta) > 1e-6 {
					t.Fatal("door contact lost", i)
				}
			}
		}
		offset += len(local["hips"]) - 1
		end := tracks["leftFoot"][offset]
		time, y, z = end.Time, end.Y, end.Z
		if a.Name == "push-door" && tracks["rightLowerArm"][offset].Pitch >= -10 {
			t.Fatal("arms returned to bind pose before run")
		}
	}
	if math.Abs(time-9.2-10./3)+math.Abs(y-.68)+math.Abs(z-12.58) > 1e-7 {
		t.Fatal(time, y, z)
	}
	if _, err := Sequence(actions, rest, .32, 100); err == nil {
		t.Fatal("ignored key budget")
	}
}

func TestFlipSequenceUnwrappedAfterLanding(t *testing.T) {
	rest := map[string][3]float64{}
	for _, b := range RigBones(true) {
		rest[b.Name] = b.Rest
	}
	actions := []Action{{"walk", Defaults("walk")}, {"backflip", map[string]float64{"duration": 1.65}}, {"taekwondo", map[string]float64{"duration": 2.4}}, {"joy", map[string]float64{"duration": 2.5}}}
	tracks, err := Sequence(actions, rest, .32, 1<<18)
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"hips", "leftFoot", "leftLowerLeg", "leftUpperLeg", "rightFoot", "rightLowerLeg", "rightUpperLeg"} {
		track := tracks[role]
		for i := 1; i < len(track); i++ {
			if d := track[i].Pitch - track[i-1].Pitch; math.Abs(d) > 90 {
				t.Fatalf("%s snapped %g at %.2f", role, d, track[i].Time)
			}
		}
		last := track[len(track)-1]
		if math.Abs(last.Pitch+360) > 35 || math.Abs(last.Z-2.52) > .12 {
			t.Fatalf("%s lost turn or travel %+v", role, last)
		}
	}
	if len(tracks) != 74 || len(tracks["upperLip"]) != len(tracks["hips"]) {
		t.Fatal("face clock mismatch")
	}
}
