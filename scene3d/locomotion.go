package scene3d

import (
	"fmt"
	"math"
)

type walkTrack struct {
	headings []float64 // continuous yaw in radians from +X toward +Z at each path station
	period   float64   // seconds per complete stride at this route's speed
}

// WithLocomotion follows a route at constant speed. The instance's local +X
// faces along its horizontal tangent. Stride is the parent-space distance
// travelled per cycle of any descendant oscillator that opts into TravelClock.
func (p *Placement) WithLocomotion(path *Path, duration, delay, stride float64) (*Placement, error) {
	if !(stride > 0) || !representable(stride) {
		return nil, fmt.Errorf("stride must be a positive finite distance")
	}
	result, err := p.WithFollow(path, duration, delay)
	if err != nil {
		return nil, err
	}
	if end := duration + delay; !representable(end) || end <= delay {
		return nil, fmt.Errorf("arrival time must be representable and later than departure")
	}
	stations := path.stations
	period := duration * stride / stations[len(stations)-1].distance
	headings := make([]float64, len(stations))
	first := true
	previous := 0.
	for i, s := range stations {
		tangent := s.front.cross(s.side)
		if math.Hypot(tangent.X, tangent.Z) > 1e-9 {
			h := math.Atan2(tangent.Z, tangent.X)
			if first {
				// Leading vertical spans borrow their first horizontal heading.
				for j := 0; j < i; j++ {
					headings[j] = h
				}
				previous = h
				first = false
			} else {
				previous += math.Remainder(h-previous, 2*math.Pi)
			}
		}
		// A vertical span keeps the preceding heading. A fully vertical path faces +X.
		headings[i] = previous
	}
	result.follow.walk = &walkTrack{headings, period}
	return result, nil
}

func (f *pathFollow) walkFrame(t float64) (Vec, basis) {
	i, u := f.path.span((t - f.delay) / f.duration)
	a, b := f.path.stations[i], f.path.stations[i+1]
	angle := f.walk.headings[i] + u*(f.walk.headings[i+1]-f.walk.headings[i])
	s, c := math.Sincos(angle)
	return pathLerp(a.center, b.center, u), basis{x: Vec{X: c, Z: s}, y: Vec{Y: 1}, z: Vec{X: -s, Z: c}}
}

// Bind a clock while placing the part, following the same graph used by
// geometry, reference measurements and camera targets. Snaps and transfers may
// reach a joint through a sibling. Preserve the unbound part for other walkers.
func (p *Placement) bindWalk(clock *pathFollow, seen map[*Placement]*Placement) (*Placement, error) {
	if p == nil || p.follow != nil && p.follow.walk != nil {
		return p, nil // a nested walker owns its descendants' gait
	}
	if bound, ok := seen[p]; ok {
		return bound, nil
	}
	bound := *p
	var err error
	if bound.inner, err = p.inner.bindWalk(clock, seen); err != nil {
		return nil, err
	}
	if o := p.oscillation; o != nil && o.TravelClock {
		bound.clock = clock
	}
	if r := p.receiver; r != nil {
		frame, err := r.placement.bindWalk(clock, seen)
		if err != nil {
			return nil, err
		}
		if frame != r.placement {
			receiver := *r
			receiver.placement = frame
			bound.receiver = &receiver
		}
	}
	if f := p.follow; f != nil && f.contacts != nil {
		contacts := *f.contacts
		if contacts.from.frame, err = contacts.from.frame.bindWalk(clock, seen); err != nil {
			return nil, err
		}
		if contacts.to.frame, err = contacts.to.frame.bindWalk(clock, seen); err != nil {
			return nil, err
		}
		if contacts != *f.contacts {
			track := *f
			track.contacts = &contacts
			var interior []Vec
			if f.path != nil {
				interior = f.path.points[1 : len(f.path.points)-1]
			}
			if err := track.fitTransfer(interior); err != nil {
				return nil, err
			}
			bound.follow = &track
		}
	}
	result := p
	if bound.inner != p.inner || bound.clock != p.clock || bound.receiver != p.receiver || bound.follow != p.follow {
		result = &bound
	}
	seen[p] = result
	return result, nil
}
