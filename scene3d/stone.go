package scene3d

import "image/color"

// A diffuse mineral surface has coarse mottling and fine mineral flecks. Both
// frequencies are in metres and fade out below the projected pixel footprint.
func (p *palette) stoneColor(c color.RGBA, x, y int, z, dqdx, dqdy float64) color.RGBA {
	a, b, d := p.along.at(x, y, z), p.across.at(x, y, z), p.grainZ.at(x, y, z)
	width := max(p.along.footprint(a, z, dqdx, dqdy), p.across.footprint(b, z, dqdx, dqdy), p.grainZ.footprint(d, z, dqdx, dqdy))
	var variation float64
	if width < 1 {
		variation = min(1, 2*(1-width)) * .075 * p.grain.noise(a, b, d) / 128
		if fine := width * 9; fine < 1 {
			variation += min(1, 2*(1-fine)) * .055 * p.grain.noise(9*a+5, 9*b+3, 9*d-7) / 128
		}
	}
	channel := func(v uint8) uint8 { return uint8(min(255, float64(v)*(1+variation)+.5)) }
	return color.RGBA{channel(c.R), channel(c.G), channel(c.B), c.A}
}
