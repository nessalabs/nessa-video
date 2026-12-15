package scene3d

import (
	"fmt"
	"math"
)

// ModifiedExtrude rotates a polygon through twist degrees while linearly
// scaling it from 1 to taper. The back cap stays fixed at -depth/2.
// Each ring is a similarity transform of the same validated polygon.
func ModifiedExtrude(points []Vec, depth, twist, taper float64, steps int) (*Mesh, error) {
	if !representable(depth) || depth <= 0 || !representable(taper) || taper <= 0 || !representable(twist) {
		return nil, fmt.Errorf("extrusion needs positive depth and taper and finite twist")
	}
	if steps < 1 || steps > 4095 || len(points) > (1<<16)/(steps+1) || math.Abs(twist) > 90*float64(steps) {
		return nil, fmt.Errorf("use 1–4095 steps, at most 90 degrees per step and at most 65536 sampled corners")
	}
	p, _, err := polygon(points)
	if err != nil {
		return nil, err
	}
	rings := make([]profileRing, steps+1)
	for i := range rings {
		t := float64(i) / float64(steps)
		scale := (1 - t) + taper*t
		ring := make([]Vec, len(p))
		for j, v := range p {
			ring[j] = v.mul(scale)
		}
		rings[i] = profileRing{Vec{Z: (t - .5) * depth}, rotation(Vec{Z: twist * t}), ring, depth * t}
	}
	return joinProfiles(rings, false)
}
