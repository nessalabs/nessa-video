package scene3d

import (
	"fmt"
	"math"
)

// Oscillation moves a local joint about its rest pose. Phase is a fraction of a
// turn. Stop == 0 runs indefinitely. At either boundary, the joint eases to rest.
type Oscillation struct {
	At, Rotate                 Vec
	Period, Phase, Start, Stop float64
	TravelClock                bool // pace the joint by an enclosing locomotion's distance
}

func (p *Placement) WithOscillation(o Oscillation) (*Placement, error) {
	if p == nil || p.scale <= 0 || p.inner != nil || len(p.keys) != 0 || p.pin != nil || p.follow != nil || p.oscillation != nil {
		return nil, fmt.Errorf("oscillation needs a placement without another motion track")
	}
	if !o.At.valid() || !o.Rotate.valid() || !representable(o.Period) || o.Period <= 0 ||
		!representable(o.Start) || o.Start < 0 || !representable(o.Stop) || o.Stop < 0 ||
		o.Stop != 0 && o.Stop <= o.Start || !representable(o.Phase) {
		return nil, fmt.Errorf("oscillation needs finite amplitudes and phase, a positive period, and a stop later than its start")
	}
	copy := *p
	copy.oscillation = &o
	return &copy, nil
}

func (o Oscillation) apply(t float64, at Vec, orient basis, travel *pathFollow) (Vec, basis) {
	start, stop, origin, period := o.Start, o.Stop, o.Start, o.Period
	if o.TravelClock && travel != nil {
		origin, period = travel.delay, travel.walk.period
		start = max(start, origin)
		end := origin + travel.duration
		if stop == 0 || end < stop {
			stop = end
		}
	}
	if t <= start || stop > 0 && t >= stop {
		return at, orient
	}
	// Blend over a quarter-cycle so a shifted phase also enters without a jump.
	gain := math.Min(1, (t-start)/(period*.25))
	if stop > 0 {
		gain = math.Min(gain, (stop-t)/(period*.25))
	}
	gain *= gain * (3 - 2*gain)
	wave := gain * math.Sin(2*math.Pi*(math.Mod(t-origin, period)/period+math.Mod(o.Phase, 1)))
	r := rotation(o.Rotate.mul(wave))
	return o.At.mul(wave).add(r.apply(at)), r.compose(orient)
}
