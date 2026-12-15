package resolve

import (
	"bytes"
	"encoding/json"
	"math"
	"testing"
)

// Sample the rendered transforms rather than testing only the profile math.
func TestNativeAxleMotion(t *testing.T) {
	sample := func(clip, asset, label string, seconds float64) [][3]float64 {
		t.Helper()
		r := Script("video \"Axles\"\nscene shot 8s\n  world\n    motion " + clip + "\n      asset " + asset + "\n")
		if r.Diags.HasErrors() {
			t.Fatal(r.Diags)
		}
		w := r.Video.Scenes[0].World
		var buf bytes.Buffer
		if err := w.ExportInstances(&buf, seconds); err != nil {
			t.Fatal(err)
		}
		var shapes []struct {
			Labels []string
			T      [][15]float64
		}
		if err := json.Unmarshal(buf.Bytes(), &shapes); err != nil {
			t.Fatal(err)
		}
		var positions [][3]float64
		for _, s := range shapes {
			for i, l := range s.Labels {
				if l == label {
					v := s.T[i]
					positions = append(positions, [3]float64{v[9], v[10], v[11]})
				}
			}
		}
		if len(positions) == 0 {
			t.Fatal("missing joint", label)
		}
		return positions
	}
	// The hinge bolt stays at a fixed height while the loader raises the bucket.
	hinges := sample("loader", "wheel-loader", "loader-arm", 3.42)
	count := 0
	for _, v := range hinges {
		if math.Abs(v[1]-1.537) < .0005 {
			count++
		}
	}
	if count != 2 {
		t.Fatalf("loader hinge displaced: %v", hinges)
	}
	// A quarter turn carries the roller's top stripe forward to axle height.
	const radius = .7705
	d := math.Pi * radius / 2
	stripe := sample("drive speed=1 turn=0", "road-roller", "wheel-drum", d)
	for _, v := range stripe {
		if math.Abs(v[1]-radius) < .003 && math.Abs(v[2]-d-1.283-.764) < .003 {
			return
		}
	}
	t.Fatalf("roller stripe did not follow drum: %v", stripe)
}
