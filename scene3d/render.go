package scene3d

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
)

// Renderer owns scratch for one worker. Reuse it across frames. Different
// renderers can draw the same world concurrently and in any time order.
type Renderer struct {
	depth         []float32 // reciprocal camera depth, zero for untouched pixels
	illumination  []uint8   // direct light available for a cast shadow to remove
	trailCoverage []uint8   // reused for the visible bounds of one trail
	shadow        shadowMap
	vertices      []corner
}

type view struct {
	eye, right, up, forward, sun Vec
	cx, cy, focal                float64
}
type cameraVertex struct {
	p           Vec
	light, u, v float64
}
type corner struct {
	cameraVertex
	screen sample
}

// In screen space, depth and texture coordinates divided by Z are affine.
type sample struct{ x, y, q, light, u, v float64 }

const near = .05

func (v view) project(a cameraVertex) sample {
	q := 1 / a.p.Z
	return sample{v.cx + a.p.X*v.focal*q, v.cy - a.p.Y*v.focal*q, q, a.light, a.u * q, a.v * q}
}

func (w *World) view(width, height int, t float64) view {
	c := w.Camera
	eye := c.Target.add(rotation(Vec{Y: c.Orbit * t}).apply(c.Eye.sub(c.Target)))
	f := c.Target.sub(eye).unit()
	right := f.cross(Vec{Y: 1}).unit()
	if right.dot(right) < .5 {
		right = Vec{X: 1}
	}
	return view{eye, right, right.cross(f), f, w.Light.unit(), float64(width) / 2, float64(height) / 2, float64(height) / 2 / math.Tan(c.FOV*radians/2)}
}

// Draw fills dst with the world sampled at scene-local seconds, including its
// opaque background. Use NewWorld and NewObject for defaults.
func (r *Renderer) Draw(dst *image.RGBA, w *World, seconds float64) error {
	if err := w.validate(); err != nil {
		return err
	}
	if dst == nil || !representable(seconds) || seconds < 0 {
		return fmt.Errorf("draw needs an RGBA image and a finite, nonnegative time")
	}
	seconds = w.PoseTime(seconds)
	b := dst.Bounds()
	width, height := b.Dx(), b.Dy()
	if width == 0 || height == 0 {
		return nil
	}
	bg := w.Background
	bg.A = 255
	draw.Draw(dst, b, image.NewUniform(bg), image.Point{}, draw.Src)
	r.depth = slices.Grow(r.depth[:0], width*height)[:width*height]
	clear(r.depth)
	v := w.view(width, height, seconds)
	if w.ShadowSpan > 0 {
		r.illumination = slices.Grow(r.illumination[:0], width*height)[:width*height]
		r.shadow.begin(w.Camera.Target, v.sun, w.ShadowSpan)
	} else {
		r.illumination = r.illumination[:0]
	}
	for i := range w.Objects {
		o := &w.Objects[i]
		if o.Mesh == nil {
			continue
		}
		at, rot := o.pose(seconds, w.Gravity)
		m := basis{rot.x.mul(o.Scale.X), rot.y.mul(o.Scale.Y), rot.z.mul(o.Scale.Z)}
		// Inverse transpose preserves normals under non-uniform scale.
		normal := basis{rot.x.mul(1 / o.Scale.X), rot.y.mul(1 / o.Scale.Y), rot.z.mul(1 / o.Scale.Z)}
		mesh := o.Mesh
		r.vertices = slices.Grow(r.vertices[:0], len(mesh.vertices))[:len(mesh.vertices)]
		if w.ShadowSpan > 0 {
			r.shadow.vertices = slices.Grow(r.shadow.vertices[:0], len(mesh.vertices))[:len(mesh.vertices)]
		}
		for j, a := range mesh.vertices {
			worldPos := m.apply(a.Position).add(at)
			if w.ShadowSpan > 0 {
				r.shadow.vertices[j] = r.shadow.project(worldPos)
			}
			p := worldPos.sub(v.eye)
			src := cameraVertex{Vec{v.right.dot(p), v.up.dot(p), v.forward.dot(p)}, (normal.apply(a.Normal).unit().dot(v.sun) + 1) * .5, a.U, a.V}
			pt := corner{cameraVertex: src}
			if src.p.Z >= near {
				pt.screen = v.project(src)
			}
			r.vertices[j] = pt
		}
		paint := material(w.Style, o.Texture, o.Color)
		paint.imageMap.img, paint.imageMap.s, paint.imageMap.t, paint.imageMap.tint = o.BaseColorTexture, o.WrapS, o.WrapT, o.Color
		paint.imageMap.minNearest, paint.imageMap.magNearest = o.MinNearest, o.MagNearest
		for _, f := range mesh.faces {
			if w.ShadowSpan > 0 {
				r.shadow.cast(f)
			}
			a, b, c := r.vertices[f[0]], r.vertices[f[1]], r.vertices[f[2]]
			switch {
			case a.p.Z >= near && b.p.Z >= near && c.p.Z >= near:
				r.triangle(dst, &paint, a.screen, b.screen, c.screen)
			case a.p.Z >= near || b.p.Z >= near || c.p.Z >= near:
				r.clipped(dst, &paint, v, a.cameraVertex, b.cameraVertex, c.cameraVertex)
			}
		}
	}
	if w.ShadowSpan > 0 {
		r.shadow.shade(dst, v, r.depth, r.illumination)
	}
	if w.Style == Cartoon {
		r.ink(dst)
	}
	for i := range w.Objects {
		o := &w.Objects[i]
		if o.Trail > 0 && seconds > o.Release {
			r.drawTrail(dst, w, v, o, seconds)
		}
	}
	return nil
}

// Clip against the near plane before perspective division. A crossing
// triangle becomes a triangle or a quad, including when the camera is inside.
func (r *Renderer) clipped(dst *image.RGBA, paint *palette, v view, a, b, c cameraVertex) {
	var poly [4]sample
	n := 0
	prev := c
	for _, p := range [3]cameraVertex{a, b, c} {
		if (p.p.Z >= near) != (prev.p.Z >= near) {
			t := (near - prev.p.Z) / (p.p.Z - prev.p.Z)
			edge := cameraVertex{prev.p.add(p.p.sub(prev.p).mul(t)), prev.light + t*(p.light-prev.light), prev.u + t*(p.u-prev.u), prev.v + t*(p.v-prev.v)}
			poly[n] = v.project(edge)
			n++
		}
		if p.p.Z >= near {
			poly[n] = v.project(p)
			n++
		}
		prev = p
	}
	for i := 2; i < n; i++ {
		r.triangle(dst, paint, poly[0], poly[i-1], poly[i])
	}
}

type palette struct {
	imageMap imageMap
	texture  Texture
	colors   [2][128]color.RGBA
}

func material(style Style, texture Texture, base color.RGBA) palette {
	p := palette{texture: texture}
	for variant := range p.colors {
		for i := range p.colors[variant] {
			t := float64(i) / 127
			if style == Cartoon {
				switch {
				case t < .33:
					t = .13
				case t < .57:
					t = .38
				case t < .82:
					t = .72
				default:
					t = 1
				}
			}
			if variant == 0 {
				p.imageMap.setLight(i, t)
			}
			// Keep shadows chromatic and reserve dark ink for silhouettes.
			shade := func(ch uint8, shadow, highlight float64) uint8 {
				b := float64(ch)
				if variant == 1 {
					b = .48*b + .52*244
				}
				return uint8(min(255, (.60*b+.40*shadow)*(1-t)+(.93*b+.07*highlight)*t))
			}
			p.colors[variant][i] = color.RGBA{shade(base.R, 41, 255), shade(base.G, 39, 244), shade(base.B, 78, 211), 255}
		}
	}
	return p
}

func (r *Renderer) triangle(dst *image.RGBA, paint *palette, a, b, c sample) {
	width, height := dst.Bounds().Dx(), dst.Bounds().Dy()
	x0, x1 := pixelBounds(a.x, b.x, c.x, width)
	y0, y1 := pixelBounds(a.y, b.y, c.y, height)
	if x0 > x1 || y0 > y1 {
		return
	}
	bx, by, cx, cy := b.x-a.x, b.y-a.y, c.x-a.x, c.y-a.y
	det := bx*cy - by*cx
	if math.Abs(det) < 1e-9 {
		return
	}
	// Barycentric coordinates at pixel centres, incremented across each row.
	ux, uy, vx, vy := cy/det, -cx/det, -by/det, bx/det
	dx, dy := float64(x0)+.5-a.x, float64(y0)+.5-a.y
	rowU, rowV := dx*ux+dy*uy, dx*vx+dy*vy
	var du, dv, dq [2]float64
	mixedFilter := paint.imageMap.img != nil && paint.imageMap.minNearest != paint.imageMap.magNearest
	if mixedFilter {
		// Gradients of u/z, v/z and 1/z are constant across this triangle.
		grad := func(aa, bb, cc float64) [2]float64 {
			return [2]float64{(bb-aa)*ux + (cc-aa)*vx, (bb-aa)*uy + (cc-aa)*vy}
		}
		du, dv, dq = grad(a.u, b.u, c.u), grad(a.v, b.v, c.v), grad(a.q, b.q, c.q)
	}
	for y := y0; y <= y1; y++ {
		u, v := rowU, rowV
		for x := x0; x <= x1; x++ {
			if u >= -1e-10 && v >= -1e-10 && u+v <= 1+1e-10 {
				q := a.q + u*(b.q-a.q) + v*(c.q-a.q)
				zi := y*width + x
				if float32(q) > r.depth[zi] {
					r.depth[zi] = float32(q)
					light := a.light + u*(b.light-a.light) + v*(c.light-a.light)
					if len(r.illumination) > 0 {
						r.illumination[zi] = uint8(min(255, max(0, (light-.5)*6*255)))
					}
					variant := 0
					if paint.texture != Solid {
						tv := (a.v + u*(b.v-a.v) + v*(c.v-a.v)) / q
						cell := int(math.Floor(tv * 6))
						if paint.texture == Checker {
							tu := (a.u + u*(b.u-a.u) + v*(c.u-a.u)) / q
							cell += int(math.Floor(tu * 8))
						}
						variant = cell & 1
					}
					level := int(min(127, max(0, light*127)))
					col := paint.colors[variant][level]
					if paint.imageMap.img != nil {
						tu := (a.u + u*(b.u-a.u) + v*(c.u-a.u)) / q
						tv := (a.v + u*(b.v-a.v) + v*(c.v-a.v)) / q
						tex := &paint.imageMap
						nearest := tex.magNearest
						if mixedFilter && tex.minifying(tu, tv, q, du, dv, dq) {
							nearest = tex.minNearest
						}
						col = tex.sample(tu, tv, level, nearest)
					}
					k := y*dst.Stride + x*4
					copy(dst.Pix[k:k+4], []byte{col.R, col.G, col.B, 255})
				}
			}
			u += ux
			v += vx
		}
		rowU += uy
		rowV += vy
	}
}

func (r *Renderer) ink(dst *image.RGBA) {
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	step := max(1, h/540)
	for y := step; y < h-step; y++ {
		for x := step; x < w-step; x++ {
			i := y*w + x
			z := r.depth[i]
			if z == 0 {
				continue
			}
			if min(r.depth[i-step], r.depth[i+step], r.depth[i-w*step], r.depth[i+w*step]) < z*.955 {
				k := y*dst.Stride + x*4
				dst.Pix[k], dst.Pix[k+1], dst.Pix[k+2] = 51, 48, 69
			}
		}
	}
}
