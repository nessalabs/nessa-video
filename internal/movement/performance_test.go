package movement

import (
	"math"
	"reflect"
	"testing"
)

func TestPerformanceTrajectories(t *testing.T) {
	for _, action := range []string{"breathe", "wave", "punch", "drink"} {
		t.Run(action, func(t *testing.T) {
			start, end := Performance(action, 0), Performance(action, 1)
			if len(start) == 0 || !reflect.DeepEqual(start, end) {
				t.Fatal("action must have a repeatable resting pose")
			}
			if !reflect.DeepEqual(Performance(action, -1), start) || !reflect.DeepEqual(Performance(action, 2), end) {
				t.Fatal("out-of-range sample must hold its endpoint")
			}
			for i := 0; i <= 100; i++ {
				for joint, key := range Performance(action, float64(i)/100) {
					if _, ok := HumanBone(joint); !ok {
						t.Fatalf("undeclared humanoid joint %q", joint)
					}
					if joint != "hips" && (key.X != 0 || key.Y != 0 || key.Z != 0) {
						t.Fatalf("%s translates independently of its parent", joint)
					}
					if joint == "hips" && key.Y > 0 {
						t.Fatalf("pelvis rises above grounded bind height: %g", key.Y)
					}
					for _, angle := range []float64{key.Pitch, key.Yaw, key.Roll} {
						if math.IsNaN(angle) || math.Abs(angle) > 180 {
							t.Fatalf("invalid rotation %g on %s", angle, joint)
						}
					}
				}
			}
		})
	}
	if Performance("unknown", .5) != nil || Performance("wave", math.NaN()) != nil {
		t.Fatal("invalid action or phase accepted")
	}
}

func TestPerformanceCuesCarryVelocityAtIntermediatePoses(t *testing.T) {
	track := []performanceCue{turn(0, 0, 0, 0), turn(.3, 30, 0, 0), turn(.8, 90, 0, 0), turn(1, 81, 0, 0)}
	const delta = 1e-5
	left := (samplePerformance(track, .3).Pitch - samplePerformance(track, .3-delta).Pitch) / delta
	right := (samplePerformance(track, .3+delta).Pitch - samplePerformance(track, .3).Pitch) / delta
	if left < 50 || math.Abs(left-right) > .01 {
		t.Fatalf("intermediate pose must carry continuous velocity: %g to %g", left, right)
	}
	for i := 81; i <= 100; i++ {
		if pitch := samplePerformance(track, float64(i)/100).Pitch; pitch < 81 || pitch > 90 {
			t.Fatalf("interpolation overshot reversal: %g", pitch)
		}
	}
}

func TestPunchBodyLeadsArm(t *testing.T) {
	prep := Performance("punch", .22)
	extension := Performance("punch", .57)
	if prep["hips"].X >= -.02 || extension["hips"].X <= .02 || prep["hips"].Yaw >= extension["hips"].Yaw {
		t.Fatal("hips must shift and rotate through the motion")
	}
	if prep["rightLowerArm"].Pitch >= -60 || extension["rightLowerArm"].Pitch <= -15 {
		t.Fatal("the arm should visibly extend after the windup")
	}
	if prep["rightIndexProximal"].Roll <= 0 || prep["leftIndexProximal"].Roll >= 0 {
		t.Fatal("fingers must close inward on both sides")
	}
}

func TestDrinkMugRimTracksMouth(t *testing.T) {
	// The mannequin and mug use these attachment coordinates in the clip.
	// Trace both points through the authored hierarchy to catch contact
	// regressions in between the named sip cues.
	point := func(pose map[string]Key, joint string, local [3]float64) [3]float64 {
		bone, _ := HumanBone(joint)
		pos := bone.Rest
		for i := range pos {
			pos[i] += local[i]
		}
		for {
			k := pose[bone.Name]
			offset := [3]float64{pos[0] - bone.Rest[0], pos[1] - bone.Rest[1], pos[2] - bone.Rest[2]}
			offset = rotatedOffset(k, offset)
			pos = [3]float64{bone.Rest[0] + offset[0] + k.X, bone.Rest[1] + offset[1] + k.Y, bone.Rest[2] + offset[2] + k.Z}
			if bone.Parent == "" {
				return pos
			}
			bone, _ = HumanBone(bone.Parent)
		}
	}
	worst := 0.
	for i := 46; i <= 66; i++ {
		u := float64(i) / 100
		pose := Performance("drink", u)
		mouth := point(pose, "head", [3]float64{0, .0542, .0944})
		rim := point(pose, "rightHand", [3]float64{0, -.104, -.003})
		d := math.Hypot(math.Hypot(mouth[0]-rim[0], mouth[1]-rim[1]), mouth[2]-rim[2])
		worst = max(d, worst)
		if d > .015 {
			t.Fatalf("mug rim drifted %.1f mm from lips at %.2f", d*1000, u)
		}
	}
	t.Logf("maximum rim drift from lip target during sip: %.1f mm", worst*1000)
}
