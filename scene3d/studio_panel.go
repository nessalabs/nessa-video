package scene3d

import (
	"image/color"
	"math"
)

// Intersect the reflected ray with each finite luminous rectangle. A rough
// metal spreads the rectangle's radiance into directions near its edges.
func (r *studioRig) metal(c color.RGBA, n, eye Vec, q float64) color.RGBA {
	pos := r.eye.sub(eye.mul(r.invRadius / q))
	ray := n.mul(2 * n.dot(eye)).sub(eye.mul(n.dot(n))).unit()
	var spec Vec
	for i := range r.lights {
		l := &r.lights[i]
		cosine := ray.dot(l.facing)
		if cosine <= 0 {
			continue
		}
		d := l.at.sub(pos)
		distance := d.dot(l.facing) / cosine
		if distance <= 0 {
			continue
		}
		hit := ray.mul(distance).sub(d)
		dx := max(0, math.Abs(hit.dot(l.right))-l.halfWidth)
		dy := max(0, math.Abs(hit.dot(l.up))-l.halfHeight)
		// Project the panel's nearest point onto the reflection lobe. Its
		// angular footprint accounts for the distance and projected area.
		// A roughly ten-degree reflection lobe models a brushed finish.
		blur2 := .030 * distance * distance
		delta2 := dx*dx + dy*dy
		lobe := blur2 / (blur2 + delta2)
		projectedSize2 := l.size2 * cosine
		weight := lobe * lobe * projectedSize2 / (projectedSize2 + blur2)
		spec = spec.add(l.radiance.mul(weight))
	}
	base := .38 + .23*studioRoom(ray)
	tone := func(v uint8, radiance float64) uint8 {
		gain := base + .11*radiance
		t := float64(v)
		shoulder := t / 255
		if gain < 1 {
			shoulder = min(.65, shoulder)
		}
		return uint8(t*gain/(1+(gain-1)*shoulder) + .5)
	}
	lit := color.RGBA{tone(c.R, spec.X), tone(c.G, spec.Y), tone(c.B, spec.Z), c.A}
	if r.strength == 1 {
		return lit
	}
	original := studioMetal(c, r.view.env.sample(n, eye))
	mix := func(a, b uint8) uint8 { return uint8(float64(a) + r.strength*(float64(b)-float64(a)) + .5) }
	return color.RGBA{mix(original.R, lit.R), mix(original.G, lit.G), mix(original.B, lit.B), c.A}
}
