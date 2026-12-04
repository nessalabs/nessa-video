package scene3d

import (
	"image/color"
	"math"
	"sync"
)

// A shared lattice makes smooth object-space noise inexpensive to sample.
// The detuned octaves below give the coarse figure and fine fibres different
// spacings, avoiding a single repeating band across the board.
const woodLatticeSize = 64

// Duplicate the first plane on each outer face so interpolation can read
// all eight neighbors without wrapping each index in the pixel loop.
const woodPitch = woodLatticeSize + 1

type woodLattice [woodPitch][woodPitch][woodPitch]int8

var studioGrain = sync.OnceValue(func() *woodLattice {
	g := new(woodLattice)
	state := uint32(0x38e89df1)
	for z := 0; z < woodLatticeSize; z++ {
		for y := 0; y < woodLatticeSize; y++ {
			for x := 0; x < woodLatticeSize; x++ {
				state ^= state << 13
				state ^= state >> 17
				state ^= state << 5
				g[z][y][x] = int8(state >> 24)
			}
			g[z][y][woodLatticeSize] = g[z][y][0]
		}
		g[z][woodLatticeSize] = g[z][0]
	}
	g[woodLatticeSize] = g[0]
	return g
})

func (g *woodLattice) noise(x, y, z float64) float64 {
	split := func(v float64) (int, float64) {
		b := math.Floor(v)
		f := v - b
		return int(b) & (woodLatticeSize - 1), f * f * (3 - 2*f)
	}
	i, fx := split(x)
	j, fy := split(y)
	k, fz := split(z)
	pair := func(row *[woodPitch]int8) float64 {
		a, b := float64(row[i]), float64(row[i+1])
		return a + fx*(b-a)
	}
	a, b := pair(&g[k][j]), pair(&g[k][j+1])
	c, d := pair(&g[k+1][j]), pair(&g[k+1][j+1])
	top, bottom := a+fy*(b-a), c+fy*(d-c)
	return top + fz*(bottom-top)
}

// Coordinate derivatives follow from the ray/plane intersection p=origin+ray/q.
// Fade out octaves whose lattice cells cover less than a screen pixel.
func (a grainAxis) footprint(p, z, dqdx, dqdy float64) float64 {
	t := p - a.base
	return z * max(math.Abs(a.dx-t*dqdx), math.Abs(a.dy-t*dqdy))
}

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
