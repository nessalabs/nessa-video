package movement

import (
	"math"
	"strconv"
)

// Sample the same periodic field at absolute scene time across independent rigs.
// The first harmonic follows the wind speed so repeating cloth loops stay closed.
func windAt(p map[string]float64, seconds float64) float64 {
	speed := p["wind"]
	phase := 2 * math.Pi * (seconds + p["_start"]) * (.65 + .135*speed)
	return speed * (1 + p["gust"]*.55*math.Sin(phase))
}

var flutterControls = []Control{
	{"wind", 5, 0, 16, .5},
	{"gust", .35, 0, 1, .05},
	{"direction", 0, -180, 180, 5},
	{"cycles", 4, 1, 8, 1},
}

// Each ribbon consists of sixteen vertical strips, ten centimetres wide.
// Integrate the travelling wave along the fabric, keeping the hoist fixed
// and the edge of each strip attached to the next even as it turns.
func flutterTracks(p map[string]float64) Tracks {
	const count = 16
	const width = .1
	const tau = 2 * math.Pi
	wind, cycles := p["wind"], int(p["cycles"])
	period := 1 / (.65 + .135*wind)
	steps := cycles * 32
	out := Tracks{"body": {{}, {Time: float64(cycles) * period}}}
	var roles [count]string
	for j := range roles {
		roles[j] = "cloth-" + strconv.Itoa(j+1)
		out[roles[j]] = make([]Key, 0, steps+1)
	}
	for i := 0; i <= steps; i++ {
		t := float64(i) / 32
		phase := tau * t
		speed := windAt(p, t*period)
		lift := speed / (speed + 2)
		x, z := 0., 0.
		for j, role := range roles {
			u := (float64(j) + .5) / count
			wave := phase - 7.8*u
			angle := p["direction"]*math.Pi/180 + lift*((.22+.54*u)*math.Sin(wave)+.14*math.Sin(wave*2+.5))
			sn, cs := math.Sincos(angle)
			rest := float64(j) * width
			k := Key{Time: t * period, Yaw: angle * 180 / math.Pi, X: x - rest*cs, Z: z + rest*sn,
				Y: u * u * (-.35*(1-lift) + .04*lift*math.Sin(wave))}
			out[role] = append(out[role], k)
			x += width * cs
			z -= width * sn
		}
	}
	return out
}
