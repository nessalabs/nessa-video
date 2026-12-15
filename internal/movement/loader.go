package movement

import "math"

func init() {
	Controls["loader"] = []Control{{"lift", 64, 50, 70, 1}, {"curl", 24, 12, 33, 1}, {"dump", 63, 50, 75, 1}, {"duration", 8, 6, 14, .5}}
}

func loaderTracks(p map[string]float64) Tracks {
	hinge := joint{0, 1.537, .56}
	wrist := joint{0, .569, 2.059}
	lower, upper := joint{0, .792, .773}, joint{0, 1.748, 1.277}
	rest := math.Atan2(upper.y-lower.y, upper.z-lower.z)
	out := Tracks{}
	for i := 0; i <= 240; i++ {
		u := float64(i) / 240
		t := u * p["duration"]
		ease := func(a, b float64) float64 {
			f := max(0, min(1, (u-a)/(b-a)))
			return f * f * (3 - 2*f)
		}
		// Bite into the pile with a lowered cutting edge. Raise the wrist
		// before rolling back the bucket so its heel clears the floor.
		travel := 1.42*ease(0, .24) - .28*ease(.34, .51) - 1.14*ease(.77, .95)
		lift := -2.9*ease(0, .1) + 14.9*ease(.2, .31) + (p["lift"]-12)*ease(.31, .53) - p["lift"]*ease(.825, 1)
		pitch := -p["curl"]*ease(.215, .335) + (p["curl"]+p["dump"])*ease(.545, .665) - p["dump"]*ease(.755, .845)
		body := Key{Time: t, Z: travel}
		arm := mount(t, -lift*degree, 0, hinge, hinge.pose(body))
		bucket := mount(t, pitch*degree, 0, wrist, wrist.pose(arm))
		a, b := lower.pose(body), upper.pose(arm)
		angle := rest - math.Atan2(b.y-a.y, b.z-a.z)
		out["body"] = append(out["body"], body)
		out["loader-arm"] = append(out["loader-arm"], arm)
		out["loader-bucket"] = append(out["loader-bucket"], bucket)
		out["loader-ram"] = append(out["loader-ram"], mount(t, angle, 0, lower, a))
		out["loader-piston"] = append(out["loader-piston"], mount(t, angle, 0, upper, b))
		for role, z := range map[string]float64{"loader-rear": -1.616, "loader-front": .98} {
			axle := joint{0, .753, z}
			out[role] = append(out[role], mount(t, travel/.753, 0, axle, axle.pose(body)))
		}
	}
	return out
}
