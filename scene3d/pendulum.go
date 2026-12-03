package scene3d

import (
	"math"
	"sort"
)

// The substitution sin(theta/2) = k sin(phi) gives a regular integrand
// even at the turning point. Tabulate one quarter-cycle once, then reflect
// it to sample any video frame independently of frame rate or render order.
type pendulum struct {
	length, k float64
	pivot     Vec
	time      [513]float64 // dimensionless time from the bottom to each sampled angle
}

func newPendulum(pivot Vec, length, degrees float64) *pendulum {
	p := &pendulum{length: length, k: math.Sin(degrees * radians / 2), pivot: pivot}
	dphi := (math.Pi / 2) / float64(len(p.time)-1)
	prev := 1.0
	for i := 1; i < len(p.time); i++ {
		s := p.k * math.Sin(float64(i)*dphi)
		next := 1 / math.Sqrt(1-s*s)
		p.time[i] = p.time[i-1] + .5*dphi*(prev+next)
		prev = next
	}
	return p
}

// cycles returns progress in full trips from the release point and back.
// The period comes from the same finite-angle integral that defines the pose.
func (p *pendulum) cycles(seconds, gravity float64) float64 {
	if p.k == 0 || gravity == 0 {
		return 0
	}
	quarter := p.time[len(p.time)-1]
	return seconds * math.Sqrt(gravity/p.length) / (4 * quarter)
}

func (p *pendulum) degrees(seconds, gravity float64) float64 {
	last := len(p.time) - 1
	quarter := p.time[last]
	_, phase := math.Modf(p.cycles(seconds, gravity))
	t := phase * (4 * quarter)
	sign := 1.0
	if t >= 2*quarter {
		t -= 2 * quarter
		sign = -1
	}
	t = quarter - t
	if t < 0 {
		t = -t
		sign = -sign
	}
	i := sort.Search(last, func(i int) bool { return p.time[i+1] >= t })
	i = min(i, last-1)
	frac := (t - p.time[i]) / (p.time[i+1] - p.time[i])
	phi := (float64(i) + frac) * (math.Pi / 2) / float64(last)
	return sign * 2 * math.Asin(p.k*math.Sin(phi)) / radians
}
