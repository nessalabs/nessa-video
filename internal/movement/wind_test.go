package movement

import (
	"math"
	"strconv"
	"testing"
)

func TestFlutterSeams(t *testing.T) {
	for _, wind := range []float64{0, 5, 16} {
		for _, direction := range []float64{-180, 0, 90, 180} {
			p := Defaults("flutter")
			p["wind"], p["direction"], p["gust"], p["cycles"] = wind, direction, 1, 8
			tracks := Compile("flutter", p)
			for i := 0; i <= 256; i++ {
				x, z := 0., 0.
				for j := 0; j < 16; j++ {
					keys := tracks["cloth-"+strconv.Itoa(j+1)]
					k := keys[i]
					if i == 256 && (math.Abs(k.X-keys[0].X)+math.Abs(k.Y-keys[0].Y)+math.Abs(k.Z-keys[0].Z)+math.Abs(k.Yaw-keys[0].Yaw) > 1e-8 || k.Time != tracks["body"][1].Time) {
						t.Fatal("loop discontinuity", j)
					}
					s, c := math.Sincos(k.Yaw * math.Pi / 180)
					rest := float64(j) * .1
					if !(math.Hypot(x-k.X-rest*c, z-k.Z+rest*s) < 1e-8) {
						t.Fatalf("strip %d detached at %g", j, k.Time)
					}
					x += .1 * c
					z -= .1 * s
				}
			}
		}
	}
}
