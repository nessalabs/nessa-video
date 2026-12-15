package movement

import (
	"math"
	"testing"
)

func TestSwingGravity(t *testing.T) {
	p := Defaults("swing")
	earth := Compile("swing", p)["body"]
	for _, g := range []float64{.01, 1.62, 9.81, 100, 1e9} {
		p["gravity"] = g
		path := Compile("swing", p)["body"]
		if len(path) != len(earth) {
			t.Fatal("missing keys")
		}
		for i, k := range path {
			if !(math.Abs(k.Time-earth[i].Time*math.Sqrt(9.81/g)) < 1e-9 && math.Hypot(k.X-earth[i].X, k.Y-earth[i].Y) < 1e-9) {
				t.Fatalf("gravity %g altered trajectory at key %d: %+v", g, i, k)
			}
		}
		if math.Abs(path[len(path)-1].Y) > 1e-9 {
			t.Fatalf("landing missed ground at gravity %g", g)
		}
	}
	p["gravity"] = 0
	zero := Compile("swing", p)
	if zero["body"][0] != earth[0] || zero["left-hand"][0].Pitch != -165 {
		t.Fatal("wrong zero-gravity starting pose")
	}
	for role, keys := range zero {
		if len(keys) < 2 || keys[1].Time <= 0 {
			t.Fatalf("%s has no duration", role)
		}
		for _, k := range keys {
			k.Time = 0
			if k != keys[0] {
				t.Fatalf("%s moved in zero gravity", role)
			}
		}
	}
}
