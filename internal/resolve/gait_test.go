package resolve

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestHumanGaits(t *testing.T) {
	for _, tc := range []struct{ motion, asset string }{{"walk", "human"}, {"jog", "human-courier"}, {"run", "human-guard"}} {
		t.Run(tc.motion, func(t *testing.T) {
			w := jointWorld(t, `video "Travel"
scene test 4s
  world
    motion `+tc.motion+` start=1 steps=6 stride=.5 cadence=2 end-cadence=4 at=-1,0,0 rotate=0,90,0
      asset `+tc.asset)
			for _, sample := range []struct{ time, x float64 }{{0, -1}, {1, -1}, {2, .25}, {3, 2}, {4, 2}} {
				var buf bytes.Buffer
				if err := w.ExportInstances(&buf, sample.time); err != nil {
					t.Fatal(err)
				}
				var groups []struct {
					Labels []string
					T      [][15]float64
				}
				if err := json.Unmarshal(buf.Bytes(), &groups); err != nil {
					t.Fatal(err)
				}
				found := false
				for _, g := range groups {
					for i, label := range g.Labels {
						if label == "head" {
							found = true
							// The head follows the forward tilt around the hips at mid-run.
							angle := 0.
							if sample.time == 2 {
								angle = map[string]float64{"run": 9, "jog": 4.5}[tc.motion] * math.Pi / 180
							}
							want := sample.x + .709*math.Sin(angle) + .01*math.Cos(angle)
							if x := g.T[i][9]; math.Abs(x-want) > .0001 {
								t.Errorf("at %g head x=%g", sample.time, x)
							}
						}
					}
				}
				if !found {
					t.Fatal("missing head")
				}
			}
		})
	}
}

func TestGaitRigValidation(t *testing.T) {
	for child, want := range map[string]string{
		"asset human":                      "stride exceeds",
		"asset human-shin joint=left-shin": "explicit pivot",
	} {
		res := Script(`video "Rig"
scene test 2s
  world
    motion run stride=2
      ` + child)
		if !res.Diags.HasErrors() || !strings.Contains(fmt.Sprint(res.Diags), want) {
			t.Errorf("%s: %v", child, res.Diags)
		}
	}
}
