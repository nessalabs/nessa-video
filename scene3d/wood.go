package scene3d

import "image/color"

func (p *palette) studioGrainColor(c color.RGBA, x, y int, z, dqdx, dqdy float64) color.RGBA {
	a, b, d := p.along.at(x, y, z), p.across.at(x, y, z), p.grainZ.at(x, y, z)
	width := max(p.along.footprint(a, z, dqdx, dqdy), p.across.footprint(b, z, dqdx, dqdy), p.grainZ.footprint(d, z, dqdx, dqdy))
	filter := func(f float64) float64 { return max(0, min(1, 1.5-f*width)) }
	if width >= 1.5 {
		return c
	}
	figure := p.grain.noise(a, b, d)
	n := .74 * filter(1) * figure
	// Bend the finer fibres around the coarser figure.
	bend := .004 * figure
	if w := filter(2.09); w > 0 {
		n += .37 * w * p.grain.noise(a*2.09+8.1, b*2.09-13.6+bend, d*2.09+2.8)
	}
	if w := filter(4.31); w > 0 {
		n += .19 * w * p.grain.noise(a*4.31-3.8, b*4.31+4.6+2*bend, d*4.31-11.4)
	}
	// A small tint variation keeps the dark fibers visible through the coat.
	gain := 1 + n*.00228
	channel := func(v uint8) uint8 { return uint8(min(255, float64(v)*gain+.5)) }
	return color.RGBA{channel(c.R), channel(c.G), channel(c.B), c.A}
}
