package scene3d

import (
	"image"
	"image/color"
	"sync"
)

// Keep albedo and the four surface responses until the shadow map is complete.
// Sky and sun each have an albedo-tinted and a clear (varnish/highlight) term.
// The extra four bytes per pixel are allocated on demand by the renderer.
type daylightResponse struct {
	sky, sun, skySpec, sunSpec uint8
}

type daylightPass struct {
	sky, sun            [3]float64 // linear emitter RGB, including intensity / 255
	shadow              *shadowMap
	eye, origin, dx, dy Vec
	pointBias, diskBias float32
	transfer            *colorTransfer
}

type colorTransfer struct {
	decode [256]float64
	encode [4097]uint8
}

var daylightTransfer = sync.OnceValue(func() *colorTransfer {
	t := new(colorTransfer)
	for i := range t.decode {
		t.decode[i] = srgbToLinear(float64(i) / 255)
	}
	for i := range t.encode {
		t.encode[i] = linearToByte(float64(i) / float64(len(t.encode)-1))
	}
	return t
})

func newDaylightPass(w *World) *daylightPass {
	d := w.DaylightLighting
	if w.Style != Daylight || d == nil {
		return nil
	}
	t := daylightTransfer()
	emitter := func(c color.RGBA, intensity float64, preset [3]float64) [3]float64 {
		if c.A != 0 {
			preset = [3]float64{t.decode[c.R], t.decode[c.G], t.decode[c.B]}
		}
		for i := range preset {
			preset[i] *= intensity / 255
		}
		return preset
	}
	return &daylightPass{
		sky:      emitter(d.SkyColor, d.SkyIntensity, [3]float64{.86, .92, 1}),
		sun:      emitter(d.SunColor, d.SunIntensity, [3]float64{1, .92, .8}),
		transfer: t,
	}
}

func (p *palette) unlitColors(base color.RGBA) {
	accent := func(v uint8) uint8 { return uint8(.48*float64(v) + .52*244) }
	alternate := color.RGBA{accent(base.R), accent(base.G), accent(base.B), base.A}
	for i := range p.imageMap.light {
		p.colors[0][i], p.colors[1][i] = base, alternate
		p.imageMap.light[i].gain = 256
	}
}

func (f *fragmentShader) daylightResponse(x, y int, u, v, q, light float64) daylightResponse {
	a, b, c := f.a, f.b, f.c
	sun := max(0, a.sun+u*(b.sun-a.sun)+v*(c.sun-a.sun))
	// Undo the vertex light's direct component to recover hemispherical exposure.
	// The base fill includes light scattered from the ground below the surface.
	sky := .47 + .62*(light-.46*sun)
	direct := .52 * sun
	var skySpec, sunSpec float64
	p := f.paint
	if s := p.studio; s != nil {
		n := a.studioNormal.add(f.dnB.mul(u)).add(f.dnC.mul(v))
		eye := s.ray(x, y)
		if p.brush != nil {
			n, _ = p.brush.sample(n, eye, x, y, 1/q, f.dq)
		}
		env := s.env.sample(n, eye)
		if isMetalFinish(p.finish) {
			// A conductor tints its environment reflection. Keep a narrow,
			// mostly neutral solar core on bright polished and brushed metal.
			sky = .14 + .75*float64(env.room)
			direct = .14*sun + .60*float64(env.strip)*sun
			sunSpec = .50 * float64(env.strip) * sun
		} else {
			skySpec = .019 * float64(env.room)
			sunSpec = .20 * float64(env.coat) * sun
		}
	}
	weight := func(f float64) uint8 { return uint8(255*min(1, max(0, f)) + .5) }
	return daylightResponse{weight(sky), weight(direct), weight(skySpec), weight(sunSpec)}
}

func (d *daylightPass) setShadow(s *shadowMap, v view) {
	d.shadow = s
	d.eye = s.project(v.eye)
	d.dx, d.dy = s.linear(v.right).mul(1/v.focal), s.linear(v.up).mul(-1/v.focal)
	d.origin = s.linear(v.forward).add(d.dx.mul(.5 - v.cx)).add(d.dy.mul(.5 - v.cy))
	d.pointBias, d.diskBias = float32(1.7/s.scale), float32(1.2/s.scale)
}

func (d *daylightPass) visibility(q float32, x, y float64) float64 {
	s := d.shadow
	p := d.eye.add(d.origin.add(d.dx.mul(x)).add(d.dy.mul(y)).mul(1 / float64(q)))
	sx, sy := p.X-.5, p.Y-.5
	if sx < 0 || sy < 0 || sx >= shadowSize-1 || sy >= shadowSize-1 {
		return 1
	}
	blocked := 0.
	if s.areaMix < 1 {
		blocked = (1 - s.areaMix) * s.pointCoverage(sx, sy, float32(p.Z)+d.pointBias)
	}
	if s.areaMix > 0 {
		blocked += s.areaMix * s.area.coverage(p, d.diskBias)
	}
	return 1 - min(1, max(0, blocked))
}

func (d *daylightPass) color(base color.RGBA, r daylightResponse, q float32, x, y float64) color.RGBA {
	visibility := 1.
	if d.shadow != nil && (r.sun != 0 || r.sunSpec != 0) {
		visibility = d.visibility(q, x, y)
	}
	channel := func(v uint8, i int) uint8 {
		albedo := d.transfer.decode[v]
		sky := d.sky[i] * (float64(r.sky)*albedo + float64(r.skySpec))
		sun := d.sun[i] * (float64(r.sun)*albedo + float64(r.sunSpec))
		// Intensities are linear; clip to the SDR target only after mixing
		// visible radiance, so a bright shadow caster cannot wash out the sky.
		linear := min(1., sky+visibility*sun)
		return d.transfer.encode[int(linear*4096+.5)]
	}
	return color.RGBA{channel(base.R, 0), channel(base.G, 1), channel(base.B, 2), base.A}
}

func (d *daylightPass) resolve(dst *image.RGBA, depth []float32, samples []daylightResponse) {
	width, height := dst.Bounds().Dx(), dst.Bounds().Dy()
	for y := range height {
		for x := range width {
			i := y*width + x
			if depth[i] == 0 {
				continue
			}
			k := y*dst.Stride + 4*x
			p := dst.Pix[k : k+4]
			lit := d.color(color.RGBA{p[0], p[1], p[2], p[3]}, samples[i], depth[i], float64(x), float64(y))
			p[0], p[1], p[2] = lit.R, lit.G, lit.B
		}
	}
}
