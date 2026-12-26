package movement

import (
	"math"
	"testing"
)

func TestChaseStride(t *testing.T) {
	p := ChaseDefaults()
	rest := map[string][3]float64{}
	for _, b := range HumanBones() {
		rest[b.Name] = b.Rest
	}
	tr, err := HumanTracks("run", p, rest)
	if err != nil {
		t.Fatal(err)
	}
	for i, h := range tr["hips"] {
		step := float64(i) / gaitSamples
		for side, s := range []string{"left", "right"} {
			f := tr[s+"Foot"][i]
			plant := math.Round(step)
			if int(plant)%2 == side && math.Abs(step-plant) <= .25 {
				if math.Abs(f.Z-plant*p["stride"]) > 1e-9 || f.Y != 0 || f.Pitch != 0 {
					t.Fatal("foot slid during support", step, f)
				}
			}
			if step >= 2 && step <= 5 {
				flex := tr[s+"LowerLeg"][i].Pitch - tr[s+"UpperLeg"][i].Pitch
				if flex < 4 || flex > 135 {
					t.Fatalf("knee flexion %.1f at step %g", flex, step)
				}
				if f.Y+.09-.09*math.Cos(f.Pitch*degRad)-.196*math.Sin(f.Pitch*degRad) < -1e-7 {
					t.Fatal("toe under floor", step)
				}
			}
		}
		if math.Abs(TravelAt(p, h.Time)-h.Z) > 1e-8 {
			t.Fatal("root travel", step)
		}
	}
	mid := 3 * gaitSamples
	if f := tr["leftFoot"][mid]; f.Z >= tr["hips"][mid].Z-.22 || f.Y < .3 {
		t.Fatalf("early heel recovery %v", f)
	}
	split := mid + gaitSamples/2
	if tr["leftFoot"][split].Y <= 0 || tr["rightFoot"][split].Y <= 0 {
		t.Fatal("missing flight")
	}
	if tr["leftUpperArm"][split].Pitch <= 0 || tr["rightUpperArm"][split].Pitch >= 0 {
		t.Fatal("arm drive should oppose the reaching left leg")
	}
}

func TestGlanceDoesNotSteerFeet(t *testing.T) {
	p := ChaseDefaults()
	p["cadence"] = 3
	p["end-cadence"] = 4.3
	step := 4.
	a := UpperGait("run", p, step)
	p["glance"] = StepTime(p, step) - .29
	b := UpperGait("run", p, step)
	if a["hips"] != b["hips"] || b["head"].Yaw > a["head"].Yaw-30 || b["chest"].Yaw >= a["chest"].Yaw {
		t.Fatal("look should lead through the neck and shoulders without steering the hips")
	}
	delete(p, "glance")
	normal := UpperGait("run", p, 7)
	p["glance"] = StepTime(p, step) - .29
	if UpperGait("run", p, 7)["head"] != normal["head"] {
		t.Fatal("glance did not release")
	}
}
