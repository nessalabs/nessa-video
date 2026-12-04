package scene3d

import (
	"image/color"
	"math"
	"sync"
)

// Placement, size, power and tint follow the Cycles studio. Diffuse light
// samples each panel center; metal also uses the rectangular emitting face.
type panelLight struct {
	at, facing, right, up Vec
	halfWidth, halfHeight float64
	power, size2          float64
	radiance              Vec
}

type studioRig struct {
	view                *studioView
	curves              *[513][256]uint8
	lights              [4]panelLight
	eye                 Vec
	invRadius, strength float64
}

func (s *studioView) rig(v view, c Camera, strength float64) studioRig {
	offset := c.Eye.sub(c.Target)
	radius := max(.001, math.Sqrt(offset.dot(offset))*math.Tan(c.FOV*radians/2))
	r := studioRig{view: s, curves: studioExposureTable(), eye: s.local(v.eye.sub(c.Target)).mul(1 / radius), invRadius: 1 / radius, strength: strength}
	up := Vec{Y: 1}
	side := v.sun.cross(up)
	if side.dot(side) < .0001 {
		side = Vec{X: 1}
	}
	side = side.unit()
	back := up.cross(side).unit()
	lamp := func(at Vec, power, width, height float64, tint Vec) panelLight {
		d := s.local(at)
		// Each rectangle points toward the subject with local Y upright.
		horizontal := up.cross(at)
		if horizontal.dot(horizontal) < 1e-12 {
			horizontal = Vec{X: 1}
		}
		horizontal = horizontal.unit()
		area := width * height
		return panelLight{at: d, facing: d.unit(), right: s.local(horizontal),
			up: s.local(at.unit().cross(horizontal)), halfWidth: width / 2, halfHeight: height / 2,
			power: power, size2: area / math.Pi, radiance: tint.mul(power / area)}
	}
	r.lights = [4]panelLight{
		lamp(v.sun.mul(3.8), 208, 2, 1.6, Vec{1, .86, .69}),
		lamp(up.mul(2.2).sub(back.mul(2.2)), 170, .9, 1.8, Vec{.66, .83, 1}),
		lamp(up.mul(2.4).sub(back.mul(.8)), 92, 2.2, .27, Vec{1, .89, .73}),
		lamp(back.add(up.mul(.95)).sub(side.mul(2.3)), 63, .85, 1.3, Vec{.85, .91, 1}),
	}
	return r
}

// The two cosine factors account for the orientation of the receiving
// surface and the panel. Working with unnormalized displacement lets us
// combine them with inverse-square distance in one division.
func (r *studioRig) exposure(n, ray Vec, q float64) float64 {
	if q <= 0 {
		return 128
	}
	n = n.unit()
	p := r.eye.sub(ray.mul(r.invRadius / q))
	irradiance := 0.
	for i := range r.lights {
		l := &r.lights[i]
		v := l.at.sub(p)
		dist := v.dot(v) + l.size2
		irradiance += l.power * max(0, n.dot(v)) * max(0, l.facing.dot(v)) / (dist * dist)
	}
	// Ambient room light remains when none of the panels face the surface.
	gain := min(4, .255+.088*irradiance)
	return 128 * (1 + r.strength*(gain-1))
}

var studioExposureTable = sync.OnceValue(func() *[513][256]uint8 {
	table := new([513][256]uint8)
	for i := range table {
		for b := range table[i] {
			// Gain is i/128. Compress highlights with a b/255 shoulder,
			// capped at .65 below unit gain so white also darkens. Evaluate
			// the ratio in integers so native and WASM round ties identically.
			shoulder, scale := b, 255
			if i < 128 && 20*b > 13*255 {
				shoulder, scale = 13, 20
			}
			denom := 128*scale + (i-128)*shoulder
			table[i][b] = uint8((b*i*scale + denom/2) / denom)
		}
	}
	return table
})

// Incident irradiance is smooth on a single triangle. Evaluate it at most
// twelve pixels apart and interpolate only within that triangle. At a thin
// feature or a triangle boundary, use the covered pixel's exact sample.
type exposureSpan struct {
	end         int
	gain, slope float64
}

func (s *exposureSpan) reset(r *studioRig, x, y, last int, u, v, du, dv, q float64, a, b, c *sample, dnB, dnC Vec) {
	n := a.studioNormal.add(dnB.mul(u)).add(dnC.mul(v))
	near := r.exposure(n, r.view.ray(x, y), q)
	step := min(12, last-x)
	t := float64(step)
	nu, nv := u+t*du, v+t*dv
	if step == 0 || nu < 0 || nv < 0 || nu+nv > 1 {
		s.end, s.gain, s.slope = x+1, near, 0
		return
	}
	endN := a.studioNormal.add(dnB.mul(nu)).add(dnC.mul(nv))
	endQ := a.q + nu*(b.q-a.q) + nv*(c.q-a.q)
	far := r.exposure(endN, r.view.ray(x+step, y), endQ)
	s.end, s.gain, s.slope = x+step, far, (far-near)/t
}

func (s *exposureSpan) color(r *studioRig, c color.RGBA, x int) color.RGBA {
	exposure := s.gain - s.slope*float64(s.end-x)
	curve := &r.curves[min(512, max(0, int(exposure+.5)))]
	return color.RGBA{curve[c.R], curve[c.G], curve[c.B], c.A}
}
