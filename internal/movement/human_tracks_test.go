package movement

import (
	"math"
	"testing"
)

func TestHumanContactChain(t *testing.T) {
	rest := map[string][3]float64{}
	for _, b := range HumanBones() {
		rest[b.Name] = b.Rest
	}
	for _, name := range []string{"walk", "jog", "run", "drink", "punch", "wave", "breathe", "jump", "open-door", "open-cabinet", "sit", "eat", "point", "listen", "peek", "high-five", "archery", "shoot"} {
		t.Run(name, func(t *testing.T) {
			p := Defaults(name)
			p["duration"] = 1.6
			p["height"] = .37
			p["distance"] = .82
			tr, err := HumanTracks(name, p, rest)
			if err != nil {
				t.Fatal(err)
			}
			if len(tr) != 55 {
				t.Fatal("missing joint tracks")
			}
			for i, root := range tr["hips"] {
				for j, side := range []string{"left", "right"} {
					for _, pair := range [][2]string{{"hips", side + "UpperLeg"}, {side + "UpperLeg", side + "LowerLeg"}, {side + "LowerLeg", side + "Foot"}} {
						a, b := pair[0], pair[1]
						ka, kb := tr[a][i], tr[b][i]
						delta := [3]float64{}
						for k := range delta {
							delta[k] = rest[b][k] - rest[a][k]
						}
						v := rotatedOffset(ka, delta)
						for k, x := range [3]float64{ka.X - kb.X, ka.Y - kb.Y, ka.Z - kb.Z} {
							if !(math.Abs(v[k]-delta[k]+x) < 1e-8) {
								t.Fatalf("broken link %v at %d", pair, i)
							}
						}
					}
					foot := tr[side+"Foot"][i]
					if p["steps"] > 0 {
						step := float64(i) / gaitSamples
						plant := math.Round(step)
						if math.Abs(root.Z-TravelAt(p, root.Time)) > 1e-8 {
							t.Fatal("travel drift")
						}
						if int(plant)%2 == j && math.Abs(step-plant) <= .25 && (math.Abs(foot.Z-plant*p["stride"]) > 1e-8 || math.Abs(foot.Y) > 1e-8) {
							t.Fatalf("slide %v", foot)
						}
					} else if j == 0 && (name == "shoot" || name == "archery") {
						want := rangedStep(name, float64(i)/float64(len(tr["hips"])-1))
						want.Time = foot.Time
						if foot != want {
							t.Fatal("step drift")
						}
					} else if name != "jump" && (foot.X != 0 || foot.Y != 0 || foot.Z != 0) {
						t.Fatal("unplanted stance")
					}
					for _, z := range []float64{-.071, .196} {
						point := [3]float64{0, -.09, z}
						if z > 0 {
							pivot := [3]float64{}
							for j := range pivot {
								pivot[j] = rest[side+"Toes"][j] - rest[side+"Foot"][j]
								point[j] -= pivot[j]
							}
							point = rotatedOffset(tr[side+"Toes"][i], point)
							for j := range point {
								point[j] += pivot[j]
							}
						}
						offset := rotatedOffset(foot, point)
						if y := .09 + offset[1] + foot.Y; y < -1e-8 {
							t.Fatalf("sole below floor at %d: %g", i, y)
						}
					}
				}
			}
		})
	}
}
