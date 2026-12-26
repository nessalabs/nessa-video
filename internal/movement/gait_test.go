package movement

import (
	"math"
	"testing"
)

func testPivots() map[string][3]float64 {
	return map[string][3]float64{
		"left-leg": {.102, .96, 0}, "left-shin": {.102, .525, 0}, "left-foot": {.102, .09, 0},
		// The other side has a small authored knee bend and offset.
		"right-leg": {-.102, .96, .02}, "right-shin": {-.102, .51, .06}, "right-foot": {-.102, .09, .02},
	}
}

func TestGaitTiming(t *testing.T) {
	p := Defaults("run")
	p["steps"], p["stride"] = 12, .998
	for _, rates := range [][2]float64{{3, 0}, {3, 3}, {1.25, 2.4423076923076925}, {10, .1}, {.1, 10}} {
		p["cadence"], p["end-cadence"] = rates[0], rates[1]
		tracks := Compile("run", p)
		end := StepTime(p, 12)
		if rates[0] == 1.25 && math.Abs(end-6.5) > 1e-10 {
			t.Fatal(end)
		}
		if TravelAt(p, -1) != 0 || TravelAt(p, end+1) != 12*p["stride"] {
			t.Fatal("unbounded travel")
		}
		for i, k := range tracks["body"] {
			if !(math.Abs(k.Z-TravelAt(p, k.Time)) < 1e-10) || (i > 0 && k.Time <= tracks["body"][i-1].Time) {
				t.Fatal(rates, k)
			}
		}
	}
}

func TestGaitJointContacts(t *testing.T) {
	piv := testPivots()
	for _, name := range []string{"run", "walk"} {
		p := Defaults(name)
		p["steps"] = 7
		if name == "run" {
			p["stride"] = .998
			p["end-cadence"] = 1.2
		}
		tracks, err := CompileGait(name, p, piv)
		if err != nil {
			t.Fatal(err)
		}
		for role, track := range tracks {
			if track[0] != (Key{}) || track[len(track)-1] != (Key{Time: StepTime(p, 7), Z: 7 * p["stride"]}) {
				t.Fatal("neutral endpoints", role)
			}
		}
		for i, root := range tracks["body"] {
			sn, cs := math.Sincos(root.Pitch * math.Pi / 180)
			travel := root.Z + .96*sn + .01*(cs-1)
			if math.Abs(TravelAt(p, root.Time)-travel) > 1e-10 {
				t.Fatal("root travel", i)
			}
			for phase, side := range []string{"left", "right"} {
				leg, shin, foot := side+"-leg", side+"-shin", side+"-foot"
				// Simulate the rigid transforms on either side of a shared joint.
				for _, pair := range [][2]string{{"body", leg}, {leg, shin}, {shin, foot}} {
					v := piv[pair[1]]
					point := func(role string) (float64, float64) {
						k := tracks[role][i]
						s, c := math.Sincos(k.Pitch * math.Pi / 180)
						return k.Y + v[1]*c - v[2]*s, k.Z + v[1]*s + v[2]*c
					}
					y1, z1 := point(pair[0])
					y2, z2 := point(pair[1])
					if !(math.Hypot(y1-y2, z1-z2) < 1e-8) {
						t.Fatal("separated joint", name, i, pair, y1, z1, y2, z2)
					}
				}
				f := tracks[foot][i]
				u := travel / p["stride"]
				plant := math.Round(u)
				if int(plant)%2 == phase && math.Abs(u-plant) <= .25 {
					if math.Abs(f.Y) > 1e-12 || math.Abs(f.Z-plant*p["stride"]) > 1e-10 {
						t.Fatal("sliding", i, side, f)
					}
				}
				if tracks[side+"-hand"][i] != tracks[side+"-arm"][i] {
					t.Fatal("detached hand")
				}
				fs, fc := math.Sincos(f.Pitch * math.Pi / 180)
				if f.Y+piv[foot][2]*fs-.196*fs < -1e-10 || f.Pitch < 0 || fc <= 0 {
					t.Fatal("foot intersects floor", f)
				}
			}
		}
		if tracks["left-foot"][gaitSamples].Y <= 0 || tracks["right-foot"][gaitSamples].Y > 1e-12 || tracks["left-shin"][gaitSamples].Pitch <= 0 {
			t.Fatal("wrong swing phase")
		}
	}
}

func TestGaitBounds(t *testing.T) {
	p := Defaults("run")
	p["steps"] = 64
	tr, err := CompileGait("run", p, testPivots())
	if err != nil || len(tr["body"]) > 64*gaitSamples+1 {
		t.Fatal(err)
	}
	for _, adjust := range []func(map[string][3]float64, map[string]float64){
		func(piv map[string][3]float64, _ map[string]float64) { delete(piv, "left-shin") },
		func(piv map[string][3]float64, _ map[string]float64) { piv["right-shin"] = piv["right-foot"] },
		func(piv map[string][3]float64, _ map[string]float64) { piv["left-shin"] = [3]float64{0, .5, -.12} },
		func(_ map[string][3]float64, p map[string]float64) { p["stride"] = 3 },
		func(_ map[string][3]float64, p map[string]float64) { p["bob"] = .6; p["lift"] = .6 },
	} {
		piv := testPivots()
		p := Defaults("run")
		adjust(piv, p)
		if _, err := CompileGait("run", p, piv); err == nil {
			t.Fatal("invalid gait accepted", piv, p)
		}
	}
}

// Reel linearly interpolates pose translation and pitch between samples.
// Check the local error between every pair of keys as well as at the keys.
func TestGaitInterpolation(t *testing.T) {
	p := Defaults("run")
	p["stride"], p["end-cadence"] = .998, 2.44230769
	pivots := testPivots()
	tracks, err := CompileGait("run", p, pivots)
	if err != nil {
		t.Fatal(err)
	}
	worst := 0.
	for i := 1; i < len(tracks["body"]); i++ {
		for _, side := range []string{"left", "right"} {
			for _, roles := range [][2]string{{"body", side + "-leg"}, {side + "-leg", side + "-shin"}, {side + "-shin", side + "-foot"}} {
				v := pivots[roles[1]]
				point := func(role string) (float64, float64) {
					a, b := tracks[role][i-1], tracks[role][i]
					s, c := math.Sincos((a.Pitch + b.Pitch) * math.Pi / 360)
					return (a.Y+b.Y)/2 + v[1]*c - v[2]*s, (a.Z+b.Z)/2 + v[1]*s + v[2]*c
				}
				y1, z1 := point(roles[0])
				y2, z2 := point(roles[1])
				worst = max(worst, math.Hypot(y1-y2, z1-z2))
			}
		}
	}
	t.Logf("largest interpolated gap %.2f mm", 1000*worst)
	if !(worst < .003) {
		t.Fatalf("joint gap %.5f m", worst)
	}
}

func TestRunningPosture(t *testing.T) {
	piv := testPivots()
	piv["left-arm"] = [3]float64{.22, 1.45, .03}
	tr, err := CompileGait("run", Defaults("run"), piv)
	if err != nil {
		t.Fatal(err)
	}
	var maxPitch float64
	for i, body := range tr["body"] {
		arm := tr["left-arm"][i]
		shoulder := piv["left-arm"]
		s, c := math.Sincos(body.Pitch * math.Pi / 180)
		// The resolver rotates the arm about its shoulder after applying this offset.
		if gap := math.Hypot(body.Y+shoulder[1]*(c-1)-shoulder[2]*s-arm.Y, body.Z+shoulder[1]*s+shoulder[2]*(c-1)-arm.Z); gap > 1e-9 {
			t.Fatalf("shoulder gap %g at key %d", gap, i)
		}
		maxPitch = max(maxPitch, tr["left-foot"][i].Pitch)
	}
	mid := gaitSamples + gaitSamples/2
	if maxPitch < 20 || tr["body"][mid].Pitch < 5 || tr["left-arm"][mid].Pitch <= tr["right-arm"][mid].Pitch {
		t.Fatal("missing heel recovery, forward lean or opposing arm swing")
	}
}
