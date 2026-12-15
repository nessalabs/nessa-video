package movement

import "testing"

func TestAirborneWheelCoast(t *testing.T) {
	p := Defaults("fly")
	air := Compile("fly", p)
	p["rise"] = 0
	ground := Compile("fly", p)
	for _, role := range []string{"local-main-wheels", "local-tail-wheel"} {
		k := air[role]
		last := len(k) - 1
		if len(k) < 3 || k[last].Pitch <= k[last-1].Pitch || k[last].Pitch-k[last-1].Pitch >= .2*k[1].Pitch || ground[role][last].Pitch <= k[last].Pitch {
			t.Errorf("%s does not coast", role)
		}
	}
	for _, role := range []string{"local-propeller", "local-main-rotor", "local-tail-rotor"} {
		if air[role][1] != ground[role][1] {
			t.Errorf("powered joint %s lost speed", role)
		}
	}
}
