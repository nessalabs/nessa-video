package scene3d

import (
	"image/color"
	"math"
)

// Project a camera ray onto one of the wood's axes. All triangles on the
// object sample the same three-dimensional grain, including meshes without UVs.
// Pixel coordinates below refer to sample centres.
type grainAxis struct{ base, dx, dy, offset float64 }

func (v view) grainAxis(origin, axis Vec) grainAxis {
	dx := axis.dot(v.right) / v.focal
	dy := -axis.dot(v.up) / v.focal
	return grainAxis{
		base: axis.dot(v.eye.sub(origin)), dx: dx, dy: dy,
		offset: axis.dot(v.forward) + (.5-v.cx)*dx + (.5-v.cy)*dy,
	}
}

func (a grainAxis) at(x, y int, z float64) float64 {
	return a.base + z*(a.offset+float64(x)*a.dx+float64(y)*a.dy)
}

func woodColor(c color.RGBA, along, across float64) color.RGBA {
	// Narrow dark fibres in a lighter field, with gentle bends along the board.
	phase := across*60 + .95*math.Sin(along*2.2+across*3.4) + .35*math.Sin(along*4.9-across)
	band := .5 + .5*math.Sin(phase)
	gain := 1.07 - .30*band*band*band
	channel := func(value uint8) uint8 { return uint8(min(255, float64(value)*gain)) }
	return color.RGBA{channel(c.R), channel(c.G), channel(c.B), c.A}
}

func metalColor(c color.RGBA, gloss float64) color.RGBA {
	// Darken the base and blend toward a warm light at the reflection angle.
	// Leaving part of the tint in the reflection keeps coloured metal legible.
	highlight := .78 * min(1, max(0, gloss))
	channel := func(value uint8, light float64) uint8 {
		return uint8(float64(value)*.74*(1-highlight) + light*highlight)
	}
	return color.RGBA{channel(c.R, 255), channel(c.G, 249), channel(c.B, 234), c.A}
}
