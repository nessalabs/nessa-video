package resolve

import (
	"bytes"
	"encoding/json"
	"math"
	"testing"
)

func TestHoverOrientation(t *testing.T) {
	// A unit nose and wing reveal whether bank is around the aircraft's +Z.
	r := Script("video \"Hover\"\nscene turn 4s\n  world\n    motion fly speed=0 rise=0 turn=0 yaw=360 pitch=30 bank=60 duration=4\n      box at=0,0,1\n      box at=1,0,0\n")
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	w := r.Video.Scenes[0].World
	for _, sec := range []float64{0, 1, 2, 3, 4} {
		var data bytes.Buffer
		if err := w.ExportInstances(&data, sec); err != nil {
			t.Fatal(err)
		}
		var shapes []struct {
			IDs []int
			T   [][15]float64
		}
		if err := json.Unmarshal(data.Bytes(), &shapes); err != nil {
			t.Fatal(err)
		}
		sin, cos := math.Sincos(sec * math.Pi / 2)
		want := [3]float64{sin * math.Sqrt(.75), .5, cos * math.Sqrt(.75)}
		count := 0
		for _, shape := range shapes {
			for i, id := range shape.IDs {
				count++
				if id == 0 {
					for axis, v := range want {
						if math.Abs(shape.T[i][9+axis]-v) > 1e-8 {
							t.Fatalf("nose drift at %gs: %v, want %v", sec, shape.T[i][9:12], want)
						}
					}
				} else if sec == 2 && math.Abs(shape.T[i][10]+.75) > 1e-8 {
					t.Fatal("wing did not roll around nose axis")
				}
			}
		}
		if count != 2 {
			t.Fatalf("missing geometry: %d", count)
		}
	}
}
