package scene3d

import (
	"math"
	"sync"
)

// Studio materials share one deterministic lattice for object-space noise.
const noiseLatticeSize = 64

// Duplicate the first plane on each outer face so interpolation can read
// all eight neighbors without wrapping each index in the pixel loop.
const noisePitch = noiseLatticeSize + 1

type noiseLattice [noisePitch][noisePitch][noisePitch]int8

var surfaceNoise = sync.OnceValue(func() *noiseLattice {
	g := new(noiseLattice)
	state := uint32(0x38e89df1)
	for z := 0; z < noiseLatticeSize; z++ {
		for y := 0; y < noiseLatticeSize; y++ {
			for x := 0; x < noiseLatticeSize; x++ {
				state ^= state << 13
				state ^= state >> 17
				state ^= state << 5
				g[z][y][x] = int8(state >> 24)
			}
			g[z][y][noiseLatticeSize] = g[z][y][0]
		}
		g[z][noiseLatticeSize] = g[z][0]
	}
	g[noiseLatticeSize] = g[0]
	return g
})

func (g *noiseLattice) noise(x, y, z float64) float64 {
	split := func(v float64) (int, float64) {
		b := math.Floor(v)
		f := v - b
		return int(b) & (noiseLatticeSize - 1), f * f * (3 - 2*f)
	}
	i, fx := split(x)
	j, fy := split(y)
	k, fz := split(z)
	pair := func(row *[noisePitch]int8) float64 {
		a, b := float64(row[i]), float64(row[i+1])
		return a + fx*(b-a)
	}
	a, b := pair(&g[k][j]), pair(&g[k][j+1])
	c, d := pair(&g[k+1][j]), pair(&g[k+1][j+1])
	top, bottom := a+fy*(b-a), c+fy*(d-c)
	return top + fz*(bottom-top)
}
