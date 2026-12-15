package resolve

import (
	"bytes"
	"encoding/json"
	"math"
	"testing"
)

func TestFlightAxles(t *testing.T) {
	// Compare exported mesh origins with the airframe's translation removed.
	// Both the blade tips and asymmetric wheel markings must orbit their hubs.
	for _, test := range []struct {
		model string
		axes  map[string][3]float64
	}{
		{"prop-plane", map[string][3]float64{"propeller": {0, 1.05, 2.31}, "main-wheels": {0, .196, 1.011}, "tail-wheel": {0, .153, -2.616}}},
		{"helicopter", map[string][3]float64{"main-rotor": {0, 2.934, .416}, "tail-rotor": {.106, 1.846, -5.196}}},
	} {
		r := Script("video \"Flight\"\nscene shot 3s\n  world\n    motion fly start=.5 speed=4 turn=0 rise=0 bank=0\n      asset " + test.model + " blades=5\n")
		if r.Diags.HasErrors() {
			t.Fatal(r.Diags)
		}
		w := r.Video.Scenes[0].World
		sample := func(seconds float64) map[int][3]float64 {
			var data bytes.Buffer
			if err := w.ExportInstances(&data, seconds); err != nil {
				t.Fatal(err)
			}
			var shapes []struct {
				IDs []int
				T   [][15]float64
			}
			if err := json.Unmarshal(data.Bytes(), &shapes); err != nil {
				t.Fatal(err)
			}
			out := map[int][3]float64{}
			for _, shape := range shapes {
				for i, id := range shape.IDs {
					v := shape.T[i]
					out[id] = [3]float64{v[9], v[10], v[11] - 4*max(0., seconds-.5)}
				}
			}
			return out
		}
		a, b := sample(0), sample(.573)
		moved := map[string]bool{}
		for id, o := range w.Objects {
			pivot, ok := test.axes[o.Inspect]
			if !ok {
				continue
			}
			distance := func(v [3]float64) float64 {
				return math.Hypot(v[0]-pivot[0], math.Hypot(v[1]-pivot[1], v[2]-pivot[2]))
			}
			if math.Abs(distance(a[id])-distance(b[id])) > 1e-8 {
				t.Fatalf("%s hub drift", o.Inspect)
			}
			for i := range pivot {
				if math.Abs(a[id][i]-b[id][i]) > .01 {
					moved[o.Inspect] = true
				}
			}
		}
		for role := range test.axes {
			if !moved[role] {
				t.Errorf("no rotation for %s", role)
			}
		}
	}
}
