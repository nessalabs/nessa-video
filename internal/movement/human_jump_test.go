package movement

import (
	"math"
	"testing"
)

func TestHumanJumpEndpoints(t *testing.T) {
	for _, distance := range []float64{-3, 0, 2} {
		for _, u := range []float64{0, 1} {
			poses, ankles := HumanJump(u, 1, distance, .8)
			want := Key{Z: u * distance}
			if poses["hips"] != want || ankles != want {
				t.Errorf("u=%g, distance=%g: hip pose %v, ankles %v, want %v", u, distance, poses["hips"], ankles, want)
			}
			for role, pose := range poses {
				if _, ok := HumanBone(role); !ok || (role != "hips" && pose != (Key{})) {
					t.Errorf("unexpected endpoint at %s: %v", role, pose)
				}
			}
		}
	}
}

func TestHumanJumpSequence(t *testing.T) {
	for _, duration := range []float64{.1, .8, 6} {
		for _, height := range []float64{.02, .36, 1, 8} {
			const distance = 2
			peak, last := 0.0, 0.0
			loaded, pushed, tucked, landed := false, false, false, false
			for i := 0; i <= 512; i++ {
				poses, ankle := HumanJump(float64(i)/512, height, distance, duration)
				hip := poses["hips"]
				arm := poses["leftUpperArm"]
				if ankle.Z < last || ankle.Z > distance+1e-9 {
					t.Fatalf("ankle drift at %d: %.3f after %.3f", i, ankle.Z, last)
				}
				last = ankle.Z
				reach := math.Hypot(.87+hip.Y-ankle.Y, hip.Z-ankle.Z)
				if reach > .87+1e-9 || ankle.Y < 0 || math.Abs(math.Sin(ankle.Pitch*math.Pi/180))*.23 > ankle.Y+1e-9 {
					t.Fatalf("unreachable ankle or shoe below ground at %d: hip %v, ankle %v", i, hip, ankle)
				}
				if ankle.Z == 0 && hip.Y < -.05 && arm.Pitch > 10 {
					loaded = true
				}
				if loaded && arm.Pitch < -50 {
					pushed = true
				}
				if pushed && hip.Y > 0 && ankle.Y > hip.Y {
					tucked = true
				}
				if tucked && ankle.Z == distance && hip.Y < -.05 {
					landed = true
				}
				peak = max(peak, hip.Y)
			}
			if !landed || math.Abs(peak-height) > height*.0001 {
				t.Fatalf("height=%g duration=%g: peak %g, phases load=%t push=%t tuck=%t land=%t", height, duration, peak, loaded, pushed, tucked, landed)
			}
		}
	}
}
