package movement

import "math"

func init() {
	Controls["crane"] = []Control{{"yaw", 85, -180, 180, 1}, {"lift", 22, 0, 28, 1}, {"duration", 4, 1, 10, .1}}
	Controls["rail"] = []Control{{"speed", 5, .5, 10, .5}, {"turn", 12, -18, 18, 1}, {"duration", 4, 1, 6, .1}}
}

func vehicleTracks(name string, p map[string]float64) (Tracks, bool) {
	switch name {
	case "loader":
		return loaderTracks(p), true
	case "crane":
		return craneTracks(p), true
	case "rail":
		return railTracks(p), true
	default:
		return nil, false
	}
}

const degree = math.Pi / 180

type joint struct{ x, y, z float64 }

// Match the placement renderer's X then Y rotations. Tracks operate in model
// space, so translation must include compensation for the authored pivot.
func (a joint) rotate(pitch, yaw float64) joint {
	sp, cp := math.Sincos(pitch)
	sy, cy := math.Sincos(yaw)
	z := sp*a.y + cp*a.z
	return joint{cy*a.x + sy*z, cp*a.y - sp*a.z, cy*z - sy*a.x}
}

func (a joint) pose(k Key) joint {
	b := a.rotate(k.Pitch*degree, k.Yaw*degree)
	return joint{b.x + k.X, b.y + k.Y, b.z + k.Z}
}

func mount(t, pitch, yaw float64, rest, target joint) Key {
	b := rest.rotate(pitch, yaw)
	return Key{Time: t, Pitch: pitch / degree, Yaw: yaw / degree, X: target.x - b.x, Y: target.y - b.y, Z: target.z - b.z}
}

func craneTracks(p map[string]float64) Tracks {
	// These socket coordinates describe the crane role convention at unit scale.
	bearing := joint{0, 1.628, -1.783}
	hinge := joint{-.317, 2.449, -2.721}
	pulley := joint{-.317, 5.761, 4.273}
	lower := joint{-.317, 2.25, -.59}
	upper := joint{-.317, 3.918, .708}
	// The cylinder and rod stay collinear while sliding past one another.
	rest := math.Atan2(upper.y-lower.y, upper.z-lower.z)
	out := Tracks{}
	for i := 0; i <= 144; i++ {
		u := float64(i) / 144
		t := u * p["duration"]
		blend := u * u * (3 - 2*u)
		yaw, pitch := p["yaw"]*degree*blend, -p["lift"]*degree*blend
		turret := mount(t, 0, yaw, bearing, bearing)
		boom := mount(t, pitch, yaw, hinge, hinge.pose(turret))
		// Hold the cable on the forward tangent of the round sheave. The hook
		// shares this transform, including when the part has a custom drop.
		hanging := mount(t, 0, yaw, pulley, pulley.pose(boom))
		lifted := upper.pose(mount(t, pitch, 0, hinge, hinge))
		angle := rest - math.Atan2(lifted.y-lower.y, lifted.z-lower.z)
		out["body"] = append(out["body"], Key{Time: t})
		out["crane-turret"] = append(out["crane-turret"], turret)
		out["crane-boom"] = append(out["crane-boom"], boom)
		out["crane-ram"] = append(out["crane-ram"], mount(t, angle, yaw, lower, lower.pose(turret)))
		out["crane-piston"] = append(out["crane-piston"], mount(t, angle, yaw, upper, upper.pose(boom)))
		out["crane-cable"] = append(out["crane-cable"], hanging)
	}
	out["crane-hook"] = out["crane-cable"]
	return out
}

// railCenter returns a constant-curvature path sampled by arc length. The
// half-angle form avoids cancellation on nearly straight track.
func railCenter(s, curve float64) joint {
	if curve == 0 {
		return joint{0, .3, s}
	}
	half := math.Sin(s * curve * .5)
	return joint{2 * half * half / curve, .3, math.Sin(s*curve) / curve}
}

func railTracks(p map[string]float64) Tracks {
	const bogieZ = 3.
	const wheelRadius = .45
	duration := p["duration"]
	distance := duration * p["speed"]
	curve := p["turn"] * degree / 10
	// The body spans a chord with its two pivots exactly on the guide line.
	delta := math.Asin(bogieZ * curve)
	inset := bogieZ * math.Tan(delta*.5)
	out := Tracks{}
	// Emit guide samples once for the viewer, extending past both couplers.
	spans := int(math.Ceil((distance + 16) / .6))
	for i := 0; i <= spans; i++ {
		u := float64(i) / float64(spans)
		s := u*(distance+16) - 8
		out["rail-path"] = append(out["rail-path"], mount(u*duration, 0, s*curve, joint{}, railCenter(s, curve)))
	}
	// Keep interpolated axle-center error below 6 mm even at the largest
	// pivot offset. Rotations are unwrapped and retain the full wheel travel.
	steps := int(math.Ceil(distance / .048))
	for i := 0; i <= steps; i++ {
		u := float64(i) / float64(steps)
		s, t := distance*u, duration*u
		yaw := s * curve
		center := railCenter(s, curve)
		center.x += inset * math.Cos(yaw)
		center.z -= inset * math.Sin(yaw)
		body := mount(t, 0, yaw, joint{}, center)
		out["body"] = append(out["body"], body)
		for j, role := range []string{"train-front-bogie", "train-rear-bogie"} {
			sign := 1 - 2*float64(j)
			pivot := joint{0, 0, sign * bogieZ}
			heading := yaw + sign*delta
			bogie := mount(t, 0, heading, pivot, pivot.pose(body))
			out[role] = append(out[role], bogie)
			for a := range 2 {
				label := [4]string{"train-axle-1", "train-axle-2", "train-axle-3", "train-axle-4"}[2*j+a]
				axle := joint{0, wheelRadius, pivot.z + .75 - float64(a)*1.5}
				out[label] = append(out[label], mount(t, s/wheelRadius, heading, axle, axle.pose(bogie)))
			}
		}
	}
	return out
}
