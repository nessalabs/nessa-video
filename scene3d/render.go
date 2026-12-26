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
	// CutX retains mesh and trail geometry on the world X <= CutX side.
	// The cut is open, exposing existing interior surfaces. Nil draws the whole world.
	CutX *float64
	// EnablePicking records the visible mesh object under each pixel for ObjectAt.
	EnablePicking bool
	// TransparentBackground leaves space around geometry clear for compositing.
	TransparentBackground bool
	pickBounds            image.Rectangle
	pickIDs               []int // zero is background, otherwise one plus the index in World.Objects
	currentID             int
	depth                 []float32 // reciprocal camera depth, zero for untouched pixels
	illumination          []uint8   // direct light available for a cast shadow to remove
	trailCoverage         []uint8   // reused for the visible bounds of one trail
	shadow                shadowMap
	vertices              []corner
	palettes              map[paletteKey]*palette
	palettePool           []*palette
}

// ObjectAt returns the index in World.Objects of the nearest mesh surface at
// image coordinates x,y for the last frame drawn with picking enabled.
func (r *Renderer) ObjectAt(x, y int) (int, bool) {
	if !r.EnablePicking || !image.Pt(x, y).In(r.pickBounds) {
		return 0, false
	}
	id := r.pickIDs[(y-r.pickBounds.Min.Y)*r.pickBounds.Dx()+x-r.pickBounds.Min.X]
	if id == 0 {
		return 0, false
	}
	return id - 1, true
}

type view struct {
	eye, target, right, up, forward, sun Vec
	cx, cy, focal                        float64
}
type cameraVertex struct {
	p           Vec
	light, u, v float64
}
type corner struct {
	worldX float64
	cameraVertex
	screen sample
}

// In screen space, depth and texture coordinates divided by Z are affine.
type sample struct{ x, y, q, light, u, v float64 }

const near = .05

func (v view) cameraPoint(world Vec) Vec {
	p := world.sub(v.eye)
	return Vec{v.right.dot(p), v.up.dot(p), v.forward.dot(p)}
}

func (v view) project(a cameraVertex) sample {
	q := 1 / a.p.Z
	return sample{v.cx + a.p.X*v.focal*q, v.cy - a.p.Y*v.focal*q, q, a.light, a.u * q, a.v * q}
}

func (w *World) view(width, height int, t float64) view {
	c := w.CameraAt(t)
	f := c.Target.sub(c.Eye).unit()
	right := f.cross(Vec{Y: 1}).unit()
	if right.dot(right) < .5 {
		right = Vec{X: 1}
	}
	return view{
		eye:     c.Eye,
		target:  c.Target,
		right:   right,
		up:      right.cross(f),
		forward: f,
		sun:     w.Light.unit(),
		cx:      float64(width) / 2,
		cy:      float64(height) / 2,
		focal:   float64(height) / 2 / math.Tan(c.FOV*radians/2),
	}
}

// Draw fills dst with the world sampled at scene-local seconds, including its
// background unless TransparentBackground is enabled.
func (r *Renderer) Draw(dst *image.RGBA, w *World, seconds float64) error {
	if err := w.CheckLegacyMaterials("CPU renderer"); err != nil {
		return err
	}
	if dst == nil || !representable(seconds) || seconds < 0 {
		return fmt.Errorf("draw needs an RGBA image and a finite, nonnegative time")
	}
	if r.CutX != nil && !representable(*r.CutX) {
		return fmt.Errorf("CutX must be finite and representable")
	}
	seconds = w.PoseTime(seconds)
	cutX := r.CutX
	if cutX == nil {
		cutX = w.cutXAt(seconds)
	}
	b := dst.Bounds()
	width, height := b.Dx(), b.Dy()
	if r.EnablePicking {
		r.pickBounds = b
		r.pickIDs = slices.Grow(r.pickIDs[:0], width*height)[:width*height]
		clear(r.pickIDs)
	} else {
		r.pickBounds = image.Rectangle{}
		r.pickIDs = nil
	}
	if width == 0 || height == 0 {
		return nil
	}
	bg := w.Background
	bg.A = 255
	if r.TransparentBackground {
		bg = color.RGBA{}
	}
	draw.Draw(dst, b, image.NewUniform(bg), image.Point{}, draw.Src)
	r.depth = slices.Grow(r.depth[:0], width*height)[:width*height]
	clear(r.depth)
	v := w.view(width, height, seconds)
	// The frustum side-plane normals have lengths lx and ly. Test the
	// entire mesh before touching vertex data on camera-only frames.
	tx, ty := v.cx/v.focal, v.cy/v.focal
	lx, ly := math.Sqrt(1+tx*tx), math.Sqrt(1+ty*ty)
	cast := false
	if w.ShadowSpan > 0 {
		r.illumination = slices.Grow(r.illumination[:0], width*height)[:width*height]
		cast = r.shadow.prepare(w, seconds, v.sun, r.CutX)
	} else {
		r.illumination = r.illumination[:0]
		// Release references to the previous scene's meshes.
		clear(r.shadow.casters)
		r.shadow.casters = r.shadow.casters[:0]
		r.shadow.depth = r.shadow.depth[:0]
	}
	for i := range w.Objects {
		r.currentID = i + 1
		o := &w.Objects[i]
		var at Vec
		var rot basis
		if w.ShadowSpan > 0 {
			p := &r.shadow.casters[i]
			if p.mesh == nil {
				continue
			}
			at, rot = p.at, p.rot
		} else {
			if o.Mesh == nil || o.hidden(seconds) {
				continue
			}
			at, rot = o.pose(seconds, w.Gravity)
		}
		scale := o.scaleAt(seconds)
		// Offscreen objects can still cast visible shadows.
		if !cast && o.Mesh.radius > 0 {
			pos := v.cameraPoint(at)
			radius := o.Mesh.radius*max(scale.X, scale.Y, scale.Z) + 1e-8
			if pos.Z+radius < near || math.Abs(pos.X) > pos.Z*tx+radius*lx || math.Abs(pos.Y) > pos.Z*ty+radius*ly {
				continue
			}
		}
		m := basis{rot.x.mul(scale.X), rot.y.mul(scale.Y), rot.z.mul(scale.Z)}
		// Inverse transpose preserves normals under non-uniform scale.
		normal := basis{rot.x.mul(1 / scale.X), rot.y.mul(1 / scale.Y), rot.z.mul(1 / scale.Z)}
		mesh := o.Mesh
		r.vertices = slices.Grow(r.vertices[:0], len(mesh.vertices))[:len(mesh.vertices)]
		if cast {
			r.shadow.vertices = slices.Grow(r.shadow.vertices[:0], len(mesh.vertices))[:len(mesh.vertices)]
		}
		for j, a := range mesh.vertices {
			worldPos := m.apply(a.Position).add(at)
			if cast {
				r.shadow.vertices[j] = r.shadow.project(worldPos)
			}
			src := cameraVertex{v.cameraPoint(worldPos), (normal.apply(a.Normal).unit().dot(v.sun) + 1) * .5, a.U, a.V}
			pt := corner{cameraVertex: src, worldX: worldPos.X}
			if src.p.Z >= near {
				pt.screen = v.project(src)
			}
			r.vertices[j] = pt
		}
		col := o.colorAt(seconds)
		paint := r.palette(w.Style, col)
		paint.texture = o.Texture
		paint.imageMap.img, paint.imageMap.s, paint.imageMap.t, paint.imageMap.tint = o.BaseColorTexture, o.WrapS, o.WrapT, col
		paint.imageMap.minNearest, paint.imageMap.magNearest = o.MinNearest, o.MagNearest
		for _, f := range mesh.faces {
			a, b, c := &r.vertices[f[0]], &r.vertices[f[1]], &r.vertices[f[2]]
			if cutX != nil {
				x := *cutX
				if a.worldX > x || b.worldX > x || c.worldX > x {
					if a.worldX <= x || b.worldX <= x || c.worldX <= x {
						r.cutTriangle(dst, paint, v, f, x, cast)
					}
					continue
				}
			}
			if cast {
				r.shadow.cast(f)
			}
			r.drawFace(dst, paint, v, a, b, c)
		}
		paint.imageMap.img = nil
	}
	if w.ShadowSpan > 0 {
		r.shadow.shade(dst, v, r.depth, r.illumination)
	}
	if w.Style == Cartoon {
		r.ink(dst)
	}
	for i := range w.Objects {
		o := &w.Objects[i]
		if o.Trail > 0 && seconds > o.Release && !o.hidden(seconds) {
			r.drawTrail(dst, w, v, o, seconds, cutX)
		}
	}
	return nil
}

func (r *Renderer) drawFace(dst *image.RGBA, paint *palette, v view, a, b, c *corner) {
	switch {
	case a.p.Z >= near && b.p.Z >= near && c.p.Z >= near:
		r.triangle(dst, paint, a.screen, b.screen, c.screen)
	case a.p.Z >= near || b.p.Z >= near || c.p.Z >= near:
		r.clipped(dst, paint, v, a.cameraVertex, b.cameraVertex, c.cameraVertex)
	}
}

func (from cameraVertex) lerp(to cameraVertex, t float64) cameraVertex {
	return cameraVertex{from.p.add(to.p.sub(from.p).mul(t)), from.light + t*(to.light-from.light), from.u + t*(to.u-from.u), from.v + t*(to.v-from.v)}
}

// Slice a crossing triangle before projection. Both the shadow map and the
// color pass receive the same polygon, including intersections behind the eye.
func (r *Renderer) cutTriangle(dst *image.RGBA, paint *palette, v view, f face, x float64, shadows bool) {
	var poly [4]corner
	var shadowPoly [4]Vec
	n := 0
	prev := f[2]
	for _, idx := range f {
		a, b := &r.vertices[prev], &r.vertices[idx]
		if (a.worldX < x && b.worldX > x) || (a.worldX > x && b.worldX < x) {
			t := (x - a.worldX) / (b.worldX - a.worldX)
			p := a.cameraVertex.lerp(b.cameraVertex, t)
			poly[n] = corner{cameraVertex: p, worldX: x}
			if p.p.Z >= near {
				poly[n].screen = v.project(p)
			}
			if shadows {
				start, end := r.shadow.vertices[prev], r.shadow.vertices[idx]
				shadowPoly[n] = start.add(end.sub(start).mul(t))
			}
			n++
		}
		if b.worldX <= x {
			poly[n] = *b
			if shadows {
				shadowPoly[n] = r.shadow.vertices[idx]
			}
			n++
		}
		prev = idx
	}
	for i := 2; i < n; i++ {
		if shadows {
			r.shadow.castTriangle(shadowPoly[0], shadowPoly[i-1], shadowPoly[i])
		}
		r.drawFace(dst, paint, v, &poly[0], &poly[i-1], &poly[i])
	}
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
			edge := prev.lerp(p, t)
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

type paletteKey struct {
	style Style
	color color.RGBA
}

// Share the light tables across repeated materials. Texture bindings are
// installed by Draw for each object and released before the next lookup.
func (r *Renderer) palette(style Style, base color.RGBA) *palette {
	key := paletteKey{style, base}
	if p := r.palettes[key]; p != nil {
		return p
	}
	if r.palettes == nil {
		r.palettes = make(map[paletteKey]*palette)
	}
	// Bound retained memory even for scenes with animated colours.
	if len(r.palettes) >= 256 {
		clear(r.palettes)
	}
	i := len(r.palettes)
	if len(r.palettePool) == i {
		r.palettePool = append(r.palettePool, new(palette))
	}
	p := r.palettePool[i]
	r.palettes[key] = p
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
		start, end := x0, x1
		if x1-x0 >= 64 {
			lo, hi := rowSpan(rowU, rowV, ux, vx, x1-x0)
			start, end = x0+lo, x0+hi
			// Preserve the exact rounding of the original edge walk.
			if start <= end {
				for x := x0; x < start; x++ {
					u += ux
					v += vx
				}
			}
		}
		for x := start; x <= end; x++ {
			if u >= -1e-10 && v >= -1e-10 && u+v <= 1+1e-10 {
				q := a.q + u*(b.q-a.q) + v*(c.q-a.q)
				zi := y*width + x
				if float32(q) > r.depth[zi] {
					r.depth[zi] = float32(q)
					if r.EnablePicking {
						r.pickIDs[zi] = r.currentID
					}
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

// rowSpan trims long scanlines against the three barycentric half-planes.
// Each edge is affine. Pad by a conservative bound on n floating-point
// additions (including cancellation in 1-u-v) plus the coverage tolerance.
// The inner loop still makes the final coverage decision at each pixel.
func rowSpan(u, v, du, dv float64, n int) (int, int) {
	width := float64(n)
	pad := 1e-10 + 1e-15*width*(1+math.Abs(u)+math.Abs(v)+width*(math.Abs(du)+math.Abs(dv)))
	lo, hi := 0, n
	clip := func(start, step float64) {
		end := start + width*step
		if start < -pad {
			if end < -pad {
				hi = -1
				return
			}
			lo = max(lo, int((-pad-start)/step)-1)
		} else if end < -pad {
			hi = min(hi, int((-pad-start)/step)+1)
		}
	}
	clip(u, du)
	clip(v, dv)
	clip(1-u-v, -du-dv)
	return lo, hi
}
