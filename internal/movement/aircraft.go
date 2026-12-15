package movement

import "math"

// Rotor returns an unwrapped local rotation about a fixed model-space
// pivot. Callers validate the axis and signed revolutions per minute.
func Rotor(pivot [3]float64, axis string, rpm, duration float64) []Key {
	a := Key{X: pivot[0], Y: pivot[1], Z: pivot[2]}
	b := a
	b.Time = duration
	angle := rpm * 6 * duration
	switch axis {
	case "x":
		b.Pitch = angle
	case "y":
		b.Yaw = angle
	case "z":
		b.Roll = angle
	}
	return []Key{a, b}
}

func flightJoints(out Tracks, p map[string]float64) {
	// Limit displayed rates to keep blade motion legible at 24 fps.
	d := p["duration"]
	gain, ok := p["rotor"]
	if !ok {
		gain = 1
	}
	out["local-propeller"] = Rotor([3]float64{0, 1.05, 2.31}, "z", -150*gain, d)
	out["local-main-rotor"] = Rotor([3]float64{0, 2.934, .416}, "y", 90*gain, d)
	out["local-tail-rotor"] = Rotor([3]float64{.106, 1.846, -5.196}, "x", 180*gain, d)
	// After liftoff, let the landing gear coast under bearing drag. Use
	// integrated distance so scrubbing and frame rate do not change spin.
	for role, hub := range map[string]joint{"main-wheels": {0, .196, 1.011}, "tail-wheel": {0, .153, -2.616}} {
		keys := make([]Key, len(out["body"]))
		for i, k := range out["body"] {
			distance := p["speed"] * k.Time
			if p["rise"] > 0 {
				const drag = 1.4
				distance = p["speed"] * (-math.Expm1(-drag * k.Time)) / drag
			}
			keys[i] = Key{Time: k.Time, Y: hub.y, Z: hub.z, Pitch: distance / hub.y / degree}
		}
		out["local-"+role] = keys
	}
}
