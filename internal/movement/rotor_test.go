package movement

import "testing"

func TestRotorGain(t *testing.T) {
	p := Defaults("fly")
	base := Compile("fly", p)
	for _, gain := range []float64{0, .5, 3} {
		p["rotor"] = gain
		out := Compile("fly", p)
		for _, id := range []string{"local-main-rotor", "local-tail-rotor", "local-propeller"} {
			v := base[id][1]
			v.Pitch *= gain
			v.Yaw *= gain
			v.Roll *= gain
			if out[id][1] != v {
				t.Errorf("%s gain %g", id, gain)
			}
		}
		if out["local-main-wheels"][1] != base["local-main-wheels"][1] || out["body"][1] != base["body"][1] {
			t.Fatal("rotor gain changed path or gear")
		}
	}
}
