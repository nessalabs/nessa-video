package scene3d

import (
	"image/color"
	"math"
)

// The brush runs along local X. The noise moves with the workpiece and
// perturbs microsurface slope across the direction of the scratches.
type brushedSurface struct {
	noise                *noiseLattice
	direction            Vec
	along, across, depth grainAxis
}

type brushLobe struct {
	wide     Vec // principal axis of the rough reflection about the mirror ray
	variance float64
}

func (s *brushedSurface) sample(n, eye Vec, x, y int, z float64, dq [2]float64) (Vec, brushLobe) {
	a, b, c := s.along.at(x, y, z), s.across.at(x, y, z), s.depth.at(x, y, z)
	width := max(s.along.footprint(a, z, dq[0], dq[1]), s.across.footprint(b, z, dq[0], dq[1]), s.depth.footprint(c, z, dq[0], dq[1]))
	var texture float64
	if width < 1.5 {
		texture = min(1, 1.5-width) * s.noise.noise(a, b, c) / 128
	}
	n = n.unit()
	across := n.cross(s.direction)
	n = n.add(across.mul(.034 * texture)).unit()
	// Differential of reflect(-eye,n) with respect to normal slope.
	axis := across.mul(n.dot(eye)).add(n.mul(across.dot(eye))).unit()
	rough := .14 + .038*texture
	return n, brushLobe{wide: axis, variance: rough * rough}
}

// Integrate a soft specular lobe across the area of the light. The
// projected variances include oblique incidence and extra spread across
// the grain. The separable integral smooths highlights inside a large card.
func (b *brushLobe) rectangle(l *panelLight, ray Vec, cosine, distance, x, y float64) float64 {
	spread := b.variance * distance * distance
	area := func(axis Vec, u, half float64) float64 {
		skew := ray.dot(axis) / cosine
		wide := b.wide.dot(axis) - skew*b.wide.dot(l.facing)
		variance := spread * (1 + skew*skew + 1.8*wide*wide)
		left, right := u-half, u+half
		return .5 * (right/math.Sqrt(right*right+variance) - left/math.Sqrt(left*left+variance))
	}
	return area(l.right, x, l.halfWidth) * area(l.up, y, l.halfHeight)
}

// The room illuminates the colored body, while bright reflections roll off
// toward the panel color as their radiance approaches display white.
func (r *studioRig) brushedTone(c color.RGBA, n, eye, ray, spec Vec) color.RGBA {
	room := .86 + .10*studioRoom(ray)
	channel := func(v uint8, radiance float64) uint8 {
		tint := float64(v) / 255
		body := tint * (.22 + .78*tint) * room
		signal := radiance * math.Sqrt(radiance)
		white := signal / (signal + 6 + 23*(1-tint))
		return uint8(255*(body+(1-body)*white) + .5)
	}
	lit := color.RGBA{channel(c.R, spec.X), channel(c.G, spec.Y), channel(c.B, spec.Z), c.A}
	return r.blendMetal(c, lit, n, eye)
}
