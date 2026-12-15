package movement

import (
	"math"
	"testing"
)

func nearJoint(t *testing.T, a, b joint, limit float64) {
	t.Helper()
	d := math.Hypot(a.y-b.y, math.Hypot(a.x-b.x, a.z-b.z))
	if !(d < limit) {
		t.Fatalf("socket offset %g more than %g, %v versus %v", d, limit, a, b)
	}
}

func TestVehicleProfileBounds(t *testing.T) {
	for _, name := range []string{"crane", "rail"} {
		controls := Controls[name]
		if len(controls) != 3 {
			t.Fatalf("%s controls absent", name)
		}
		for mask := 0; mask < 9; mask++ {
			p := Defaults(name)
			if mask < 8 {
				for j, c := range controls {
					p[c.Name] = c.Min
					if mask&(1<<j) != 0 {
						p[c.Name] = c.Max
					}
				}
			}
			tracks := Compile(name, p)
			for role, path := range tracks {
				if len(path) < 2 || path[0].Time != 0 || math.Abs(path[len(path)-1].Time-p["duration"]) > 1e-8 {
					t.Fatal(role)
				}
				for i, k := range path {
					v := k.Time + k.X + k.Y + k.Z + k.Pitch + k.Yaw + k.Roll
					if math.IsNaN(v) || math.IsInf(v, 0) || i > 0 && k.Time <= path[i-1].Time {
						t.Fatalf("%s invalid key %d", role, i)
					}
				}
			}
		}
	}
}

func TestCraneRig(t *testing.T) {
	for _, yaw := range []float64{-180, 0, 85, 180} {
		tracks := Compile("crane", map[string]float64{"lift": 28, "yaw": yaw, "duration": 4})
		for i, k := range tracks["crane-boom"] {
			turret := tracks["crane-turret"][i]
			bearing := joint{0, 1.628, -1.783}
			nearJoint(t, bearing.pose(turret), bearing, 1e-8)
			hinge := joint{-.317, 2.449, -2.721}
			nearJoint(t, hinge.pose(k), hinge.pose(turret), 1e-8)
			hub := joint{-.317, 5.761, 4.273}
			cable := tracks["crane-cable"][i]
			nearJoint(t, hub.pose(k), hub.pose(cable), 1e-8)
			anchor := joint{-.317, 5.758, 4.478}.pose(cable)
			hook := joint{-.317, 4.008, 4.478}.pose(tracks["crane-hook"][i])
			anchor.y -= 1.75
			nearJoint(t, hook, anchor, 1e-8)
			a, b := joint{-.317, 2.25, -.59}, joint{-.317, 3.918, .708}
			ram, piston := tracks["crane-ram"][i], tracks["crane-piston"][i]
			nearJoint(t, a.pose(ram), a.pose(turret), 1e-8)
			nearJoint(t, b.pose(piston), b.pose(k), 1e-8)
			upper, lower := b.pose(piston), a.pose(ram)
			length := math.Hypot(upper.y-lower.y, math.Hypot(upper.x-lower.x, upper.z-lower.z))
			if length > 3.98 || length < 2.01 {
				t.Fatalf("telescoping overlap lost %f", length)
			}
			along := joint{upper.x - lower.x, upper.y - lower.y, upper.z - lower.z}
			restLength := math.Hypot(b.y-a.y, b.z-a.z)
			predicted := joint{0, (b.y - a.y) * length / restLength, (b.z - a.z) * length / restLength}
			nearJoint(t, along, predicted.rotate(ram.Pitch*degree, ram.Yaw*degree), 1e-8)
		}
	}
}

func TestRailRollingAndSteering(t *testing.T) {
	for _, turn := range []float64{-18, 0, 18} {
		tracks := Compile("rail", map[string]float64{"turn": turn, "duration": 6, "speed": 10})
		for i, body := range tracks["body"] {
			if math.Abs(body.Yaw-body.Time*turn) > 1e-7 {
				t.Fatal("heading")
			}
			for j, role := range []string{"train-front-bogie", "train-rear-bogie"} {
				bogie := tracks[role][i]
				pivot := joint{0, 0, 3 - 6*float64(j)}
				pt := pivot.pose(bogie)
				nearJoint(t, pt, pivot.pose(body), 1e-8)
				if turn != 0 {
					r := 10 / (turn * degree)
					nearJoint(t, pt, joint{r * (1 - math.Cos(bogie.Yaw*degree)), .3, r * math.Sin(bogie.Yaw*degree)}, 1e-8)
				} else {
					nearJoint(t, pt, joint{0, .3, body.Time*10 + pivot.z}, 1e-8)
				}
				for q := range 2 {
					label := [4]string{"train-axle-1", "train-axle-2", "train-axle-3", "train-axle-4"}[j*2+q]
					key := tracks[label][i]
					wheel := joint{0, .45, pivot.z + .75 - 1.5*float64(q)}
					nearJoint(t, wheel.pose(key), wheel.pose(bogie), 1e-8)
					if math.Abs(wheel.pose(key).y-.75) > 1e-8 || math.Abs(key.Pitch*degree*.45-body.Time*10) > 1e-8 {
						t.Fatal("wheel height or spin")
					}
					if i > 0 {
						a := tracks[label][i-1]
						mid := Key{X: (a.X + key.X) / 2, Y: (a.Y + key.Y) / 2, Z: (a.Z + key.Z) / 2, Pitch: (a.Pitch + key.Pitch) / 2, Yaw: (a.Yaw + key.Yaw) / 2}
						if math.Abs(wheel.pose(mid).y-.75) > .006 {
							t.Fatal("interpolation drift")
						}
					}
				}
			}
		}
	}
}
