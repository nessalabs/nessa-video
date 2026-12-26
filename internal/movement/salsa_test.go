package movement

import (
	"math"
	"testing"
)

func TestSalsaPartnerCounts(t *testing.T) {
	for _, name := range []string{"salsa", "salsa-follow"} {
		t.Run(name, func(t *testing.T) {
			for half := range 4 {
				active := half % 2
				if name == "salsa-follow" {
					active = 1 - active
				}
				direction := 1 - 2*float64(active)
				breakCount := 0.
				if half == 0 {
					breakCount = .36
				}
				for _, count := range []struct {
					beat, breakLength float64
				}{{breakCount, .23}, {1, .23}, {2, 0}, {3, 0}} {
					_, feet := salsaPose(name, (4*float64(half)+count.beat)/16)
					if math.Abs(feet[active].Z-direction*count.breakLength) > 1e-10 ||
						feet[active].Y > 1e-10 || feet[1-active] != (Key{}) {
						t.Errorf("half %d count %.2f: unexpected contacts %+v", half, count.beat+1, feet)
					}
				}
				for _, count := range []struct {
					beat, side float64
				}{{.56, direction}, {1.34, -direction}, {2.55, direction}} {
					pose, _ := salsaPose(name, (4*float64(half)+count.beat)/16)
					root := pose["hips"]
					if count.side*root.X < .05 || root.Y >= 0 || root.Roll*pose["spine"].Roll >= 0 {
						t.Errorf("half %d count %.2f: missing weight transfer and counter-roll %+v", half, count.beat+1, root)
					}
				}
			}
		})
	}
}

func TestSalsaContactAndPartnerMirroring(t *testing.T) {
	rest := map[string][3]float64{}
	for _, b := range HumanBones() {
		rest[b.Name] = b.Rest
	}
	legs, err := humanLegs(rest)
	if err != nil {
		t.Fatal(err)
	}
	var previous [2]Key
	for i := range 961 {
		u := float64(i) / 960
		lead, a := salsaPose("salsa", u)
		follow, b := salsaPose("salsa-follow", u)
		if i == 0 || i == 960 {
			if a != ([2]Key{}) || lead["hips"] != (Key{}) || follow["hips"] != (Key{}) {
				t.Fatalf("partner does not stand on the starting marks at %.2f", u)
			}
		}
		if a[0].Y > 0 && a[1].Y > 0 {
			t.Fatalf("both shoes lift at %.4f", u)
		}
		if lead["hips"].X != -follow["hips"].X || lead["hips"].Z != -follow["hips"].Z {
			t.Fatalf("partners lose their spacing at %.4f", u)
		}
		for j, foot := range a {
			other := b[1-j]
			if foot.Y != other.Y || foot.Z != -other.Z || foot.Pitch != other.Pitch {
				t.Fatalf("partner contacts disagree at %.4f", u)
			}
			if i > 0 && foot.Y == 0 && previous[j].Y == 0 && foot != previous[j] {
				t.Fatalf("planted shoe slides at %.4f", u)
			}
			for _, edge := range []float64{-.071, .196} {
				sole := rotatedOffset(foot, [3]float64{0, -.09, edge})
				if .09+foot.Y+sole[1] < -1e-9 {
					t.Fatalf("shoe intersects floor at %.4f", u)
				}
			}
		}
		if err := groundLegs(lead, rest["hips"], legs, a); err != nil {
			t.Fatalf("lead at %.4f: %v", u, err)
		}
		if err := groundLegs(follow, rest["hips"], legs, b); err != nil {
			t.Fatalf("follow at %.4f: %v", u, err)
		}
		previous = a
	}
}
