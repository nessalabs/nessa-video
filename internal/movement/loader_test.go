package movement

import (
	"math"
	"testing"
)

func TestLoaderJoints(t *testing.T) {
	for _, lift := range []float64{50, 64, 70} {
		p := Defaults("loader")
		p["lift"] = lift
		p["curl"] = 33
		p["dump"] = 75
		tracks := Compile("loader", p)
		if len(tracks["loader-bucket"]) != 241 {
			t.Fatal("missing loader track")
		}
		for i, bucket := range tracks["loader-bucket"] {
			body, arm := tracks["body"][i], tracks["loader-arm"][i]
			hinge, wrist := joint{0, 1.537, .56}, joint{0, .569, 2.059}
			nearJoint(t, hinge.pose(body), hinge.pose(arm), 1e-7)
			nearJoint(t, wrist.pose(arm), wrist.pose(bucket), 1e-7)
			for _, pt := range []joint{{0, .1125, 3.072}, {0, .139, 1.793}} {
				if pt.pose(bucket).y < 0 {
					t.Fatalf("below floor at %d: %v", i, pt.pose(bucket))
				}
			}
			a, b := joint{0, .792, .773}, joint{0, 1.748, 1.277}
			nearJoint(t, a.pose(body), a.pose(tracks["loader-ram"][i]), 1e-7)
			nearJoint(t, b.pose(arm), b.pose(tracks["loader-piston"][i]), 1e-7)
			x, y := a.pose(body), b.pose(arm)
			if d := math.Hypot(x.y-y.y, x.z-y.z); d > 1.72 || d < .87 {
				t.Fatalf("hydraulic joint span %g", d)
			}
			for label, z := range map[string]float64{"loader-front": .98, "loader-rear": -1.616} {
				hub := joint{0, .753, z}
				nearJoint(t, hub.pose(body), hub.pose(tracks[label][i]), 1e-7)
			}
		}
	}
}
