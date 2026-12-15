package movement

import "testing"

func TestFlightAttitudeLeavesPathUnchanged(t *testing.T) {
	p := Defaults("fly")
	base := Compile("fly", p)["body"]
	for _, sign := range []float64{-1, 1} {
		p["yaw"], p["pitch"], p["bank"] = 360*sign, 90*sign, 65*sign
		for i, k := range Compile("fly", p)["body"] {
			a := base[i]
			if a.X != k.X || a.Y != k.Y || a.Z != k.Z || a.Time != k.Time || k.Pitch != -90*sign || k.Yaw != a.Yaw+360*sign*(float64(i)/48) {
				t.Fatalf("key %d: %#v", i, k)
			}
		}
	}
}
