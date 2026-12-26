package movement

import (
	"math"
	"testing"
)

func TestStairsContactAndClearance(t *testing.T) {
	for _, name := range []string{"stairs-up", "stairs-down"} {
		t.Run(name, func(t *testing.T) {
			rest := map[string][3]float64{}
			for _, b := range HumanBones() {
				rest[b.Name] = b.Rest
			}
			legs, err := humanLegs(rest)
			if err != nil {
				t.Fatal(err)
			}
			for _, steps := range []int{1, 4, 8} {
				for _, size := range [][2]float64{{.17, .30}, {.22, .28}, {.10, .42}} {
					p := map[string]float64{"steps": float64(steps), "rise": size[0], "tread": size[1]}
					stairContactRange(t, name, p, rest["hips"], legs)
				}
			}
		})
	}
}

func stairContactRange(t *testing.T, name string, p map[string]float64, hips [3]float64, legs [2]humanLeg) {
	t.Helper()
	rise, tread := p["rise"], p["tread"]
	steps := int(p["steps"])
	if name == "stairs-down" {
		rise = -rise
	}
	edge := (tread + .125) / 2
	for i := range 421 {
		u := float64(i) / 420
		pose, feet := stairsPose(name, u, p)
		want := feet
		if err := groundLegs(pose, hips, legs, feet); err != nil {
			t.Fatalf("solve at %.3f: %v", u, err)
		}
		step := min(steps, int(u*float64(steps+1)))
		support := feet[1-step%2]
		if support.Y != float64(step)*rise || support.Z != float64(step)*tread || support.Pitch != 0 {
			t.Fatalf("support foot slides at %g: %+v", u, support)
		}
		for j, side := range []string{"left", "right"} {
			if pose[side+"Foot"] != want[j] {
				t.Fatalf("kinematics changed %s foot target", side)
			}
			for k := range 31 {
				z := -.071 + .267*float64(k)/30
				off := rotatedOffset(feet[j], [3]float64{0, -.09, z})
				y, worldZ := .09+feet[j].Y+off[1], feet[j].Z+off[2]
				treadIndex := min(steps, max(0, 1+int(math.Floor((worldZ-edge)/tread))))
				if y < float64(treadIndex)*rise-1e-8 {
					t.Fatalf("step %d %s shoe intersects tread %d at %.4f, sole %.4f, pitch %.1f", step, side, treadIndex, u, y, feet[j].Pitch)
				}
			}
		}
	}
	end := Key{Y: float64(steps) * rise, Z: float64(steps) * tread}
	pose, feet := stairsPose(name, 1, p)
	if feet != ([2]Key{end, end}) || pose["hips"] != end {
		t.Fatal("subject does not finish square on the landing")
	}
}
