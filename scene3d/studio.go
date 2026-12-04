package scene3d

import (
	"image/color"
	"math"
	"sync"
)

// A virtual studio surrounding the scene. Each texel holds the response of
// brushed metal and varnish looking into this direction. Softbox boundaries
// are spread more widely for the rougher coat. Octahedral mapping lets both
// finishes use a small, shared lookup without per-pixel angular functions.
const studioResolution = 96

type studioLight struct {
	room, strip, coat float32
}

type studioMap [studioResolution + 1][studioResolution + 1]studioLight

func environmentMap(radiance func(Vec) studioLight) *studioMap {
	m := new(studioMap)
	for y := range m {
		for x := range m[y] {
			u, v := 2*float64(x)/studioResolution-1, 2*float64(y)/studioResolution-1
			d := Vec{u, v, 1 - math.Abs(u) - math.Abs(v)}
			if d.Z < 0 {
				d.X, d.Y = math.Copysign(1-math.Abs(v), u), math.Copysign(1-math.Abs(u), v)
			}
			m[y][x] = radiance(d.unit())
		}
	}
	return m
}

var studioEnvironment = sync.OnceValue(func() *studioMap {
	return environmentMap(func(d Vec) studioLight {
		// Elongated key on +Z and a tall fill on the opposite wall.
		core := studioCard(d.X, d.Y, d.Z, 1.55, .105, .115)
		shoulder := studioCard(d.X, d.Y, d.Z, 1.75, .35, .46)
		key := .18*core + .82*shoulder
		fill := studioCard(d.Z, d.Y-.2, -d.X, .33, .82, .21)
		soft := studioCard(d.X, d.Y, d.Z, 1.55, .15, .52)
		room := studioRoom(d)
		return studioLight{float32(room), float32(key + .46*fill), float32(soft + .28*fill)}
	})
})

// studioRoom returns the ambient radiance along a unit direction in studio space.
func studioRoom(d Vec) float64 { return .44 + .38*d.Y + .15*d.Z }

// Approximate the rough reflection of a rectangular studio light. The
// transition uses smoothstep across its edge in the light's projection.
func studioCard(x, y, facing, width, height, spread float64) float64 {
	if facing <= 0 {
		return 0
	}
	edge := max(math.Abs(x)/facing-width, math.Abs(y)/facing-height)
	t := min(1, max(0, .5-edge/(2*spread)))
	return t * t * (3 - 2*t)
}

// Studio axes stay attached to the authored key light while the camera moves.
type studioView struct {
	right, up, key Vec
	ray0, dx, dy   Vec
	env            *studioMap
}

func (s *studioView) local(p Vec) Vec { return Vec{p.dot(s.right), p.dot(s.up), p.dot(s.key)} }

func newStudioView(v view) studioView {
	right := Vec{Y: 1}.cross(v.sun)
	if right.dot(right) < 1e-8 {
		right = Vec{Z: 1}.cross(v.sun)
	}
	right = right.unit()
	return (studioView{right: right, up: v.sun.cross(right), key: v.sun, env: studioEnvironment()}).atView(v)
}

func (s studioView) atView(v view) studioView {
	s.dx = s.local(v.right.mul(-1 / v.focal))
	s.dy = s.local(v.up.mul(1 / v.focal))
	s.ray0 = s.local(v.forward.mul(-1)).add(s.dx.mul(.5 - v.cx)).add(s.dy.mul(.5 - v.cy))
	return s
}

func (s *studioView) ray(x, y int) Vec {
	return s.ray0.add(s.dx.mul(float64(x))).add(s.dy.mul(float64(y)))
}

func (m *studioMap) sample(n, eye Vec) studioLight {
	// Both vectors may be unnormalized. The scale cancels when projecting
	// the reflected direction onto the octahedron, including the normal's
	// interpolated reciprocal-depth factor.
	r := n.mul(2 * n.dot(eye)).sub(eye.mul(n.dot(n)))
	l := math.Abs(r.X) + math.Abs(r.Y) + math.Abs(r.Z)
	if l == 0 {
		return studioLight{room: .44}
	}
	x, y := r.X/l, r.Y/l
	if r.Z < 0 {
		x, y = math.Copysign(1-math.Abs(y), x), math.Copysign(1-math.Abs(x), y)
	}
	u, v := (x+1)*(studioResolution*.5), (y+1)*(studioResolution*.5)
	i, j := min(int(u), studioResolution-1), min(int(v), studioResolution-1)
	fx, fy := float32(u-float64(i)), float32(v-float64(j))
	a, b, c, d := m[j][i], m[j][i+1], m[j+1][i], m[j+1][i+1]
	bilerp := func(a, b, c, d float32) float32 {
		// Round products explicitly so native FMA and WASM agree at byte boundaries.
		top, bottom := a+float32(fx*(b-a)), c+float32(fx*(d-c))
		return top + float32(fy*(bottom-top))
	}
	return studioLight{bilerp(a.room, b.room, c.room, d.room), bilerp(a.strip, b.strip, c.strip, d.strip), bilerp(a.coat, b.coat, c.coat, d.coat)}
}

func studioMetal(c color.RGBA, light studioLight) color.RGBA {
	// The metal tints the room reflection; the luminous cards approach
	// their warm source color and give curved metal a distinct bright band.
	gain := .53 + float32(.52*light.room) - float32(.21*light.strip)
	shine := .66 * light.strip
	channel := func(value uint8, luminous float32) uint8 {
		return uint8(min(255, float32(float32(value)*gain)+float32(luminous*shine)))
	}
	return color.RGBA{channel(c.R, 255), channel(c.G, 244), channel(c.B, 220), c.A}
}

func studioWood(c color.RGBA, light studioLight) color.RGBA {
	// Varnish adds an untinted, broad reflection over the grain.
	shine := float32(.055*light.room) + float32(.24*light.coat)
	channel := func(v uint8) uint8 { return uint8(float32(v) + float32((248-float32(v))*shine)) }
	return color.RGBA{channel(c.R), channel(c.G), channel(c.B), c.A}
}
