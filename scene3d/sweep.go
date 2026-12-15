package scene3d

import (
	"fmt"
	"math"
)

func pathLengths(path []Vec) ([]float64, error) {
	if len(path) < 2 || len(path) > 4096 {
		return nil, fmt.Errorf("path needs 2–4096 points")
	}
	lengths := make([]float64, len(path))
	for i, p := range path {
		if !p.valid() {
			return nil, fmt.Errorf("invalid path coordinate")
		}
		if i > 0 {
			d := p.sub(path[i-1])
			lengths[i] = lengths[i-1] + math.Sqrt(d.dot(d))
			if lengths[i] <= lengths[i-1] {
				return nil, fmt.Errorf("adjacent path points must be distinct")
			}
		}
	}
	return lengths, nil
}

func pathFrame(z Vec) basis {
	up := Vec{Y: 1}
	if math.Abs(z.Y) > .99999 {
		up = Vec{Z: -1}
	}
	x := up.cross(z).unit()
	return basis{x, z.cross(x), z}
}

// Sweep carries a profile along a polyline using parallel transport. Supply
// either a polygon or a radius and side count for a smooth round tube.
func Sweep(path, profile []Vec, radius float64, sides int) (*Mesh, error) {
	distances, err := pathLengths(path)
	if err != nil {
		return nil, err
	}
	round := profile == nil
	if round {
		if !representable(radius) || radius <= 0 || sides < 3 || sides > 256 {
			return nil, fmt.Errorf("tube needs positive radius and 3–256 sides")
		}
		profile = make([]Vec, sides)
		for i := range profile {
			s, c := math.Sincos(2 * math.Pi * float64(i) / float64(sides))
			profile[i] = Vec{X: radius * c, Y: radius * s}
		}
	} else {
		profile, _, err = polygon(profile)
		if err != nil {
			return nil, err
		}
	}
	if len(path)*len(profile) > 1<<16 {
		return nil, fmt.Errorf("too many sampled sweep corners")
	}
	rings := make([]profileRing, len(path))
	frame := pathFrame(path[1].sub(path[0]).unit())
	for i, p := range path {
		tangent := p.sub(path[max(0, i-1)]).unit().add(path[min(i+1, len(path)-1)].sub(p).unit()).unit()
		if tangent == (Vec{}) || frame.z.dot(tangent) < -.999999 {
			return nil, fmt.Errorf("path cannot reverse direction at a corner")
		}
		// Minimal rotation from the previous tangent, avoiding a flip at vertical.
		x := frame.x.sub(frame.z.add(tangent).mul(frame.x.dot(tangent) / (1 + frame.z.dot(tangent)))).unit()
		frame = basis{x, tangent.cross(x), tangent}
		rings[i] = profileRing{p, frame, profile, distances[i]}
	}
	return joinProfiles(rings, round)
}

// AlongPath spaces placements by travelled distance, including both ends.
// A single placement sits at the midpoint. Align points local +Z forward.
func AlongPath(path []Vec, count int, align bool) ([]*Placement, error) {
	distances, err := pathLengths(path)
	if err != nil {
		return nil, err
	}
	if count < 1 || count > 1<<18 {
		return nil, fmt.Errorf("invalid path placement count")
	}
	frames := make([]*Placement, count)
	j := 1
	for i := range frames {
		t := .5
		if count > 1 {
			t = float64(i) / float64(count-1)
		}
		d := distances[len(path)-1] * t
		for j < len(path)-1 && distances[j] <= d {
			j++
		}
		segment := path[j].sub(path[j-1])
		origin := path[j-1].add(segment.mul((d - distances[j-1]) / (distances[j] - distances[j-1])))
		axes := rotation(Vec{})
		if align {
			axes = pathFrame(segment.unit())
		}
		frames[i] = &Placement{origin: origin, axes: axes, scale: 1}
	}
	return frames, nil
}
