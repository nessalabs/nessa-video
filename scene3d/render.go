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
	labels                calloutPainter
	detail                coverageBuffer
	poses                 []casterPose
	staticShadows         casterCache
	outdoors              daylightEnvironment
	areaSamples           []areaRGB
	daylightSamples       []daylightResponse // visible material response before source intensities and sun visibility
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
	eye, right, up, forward, sun Vec
	cx, cy, focal                float64
}
type cameraVertex struct {
	p, studioNormal         Vec
	light, sun, u, v, gloss float64
}
type corner struct {
	worldX float64
	cameraVertex
	screen sample
}

// In screen space, depth and texture coordinates divided by Z are affine.
type sample struct {
	x, y, q, light, sun, u, v, gloss float64
	studioNormal                     Vec
}

const near = .05

func (v view) cameraPoint(world Vec) Vec {
	p := world.sub(v.eye)
	return Vec{v.right.dot(p), v.up.dot(p), v.forward.dot(p)}
}

func (v view) project(a cameraVertex) sample {
	q := 1 / a.p.Z
	return sample{
		x: v.cx + a.p.X*v.focal*q, y: v.cy - a.p.Y*v.focal*q, q: q,
		light: a.light, sun: a.sun, u: a.u * q, v: a.v * q, gloss: a.gloss * q,
		studioNormal: a.studioNormal.mul(q),
	}
}

// cameraAt uses the pose clock for both the tracked instance and the orbit.
func (w *World) cameraAt(t float64) Camera {
	c := w.Camera
	if anchor := w.CameraAnchor; anchor != nil {
		at, _ := anchor.pose(t, w.Gravity)
		c.Eye, c.Target = c.Eye.add(at), c.Target.add(at)
	}
	return c
}

func (w *World) view(width, height int, t float64) view {
	c := w.cameraAt(t)
	eye := c.Target.add(rotation(Vec{Y: c.Orbit * t}).apply(c.Eye.sub(c.Target)))
	f := c.Target.sub(eye).unit()
	right := f.cross(Vec{Y: 1}).unit()
	if right.dot(right) < .5 {
		right = Vec{X: 1}
	}
	return view{eye, right, right.cross(f), f, w.Light.unit(), float64(width) / 2, float64(height) / 2, float64(height) / 2 / math.Tan(c.FOV*radians/2)}
}

func (r *Renderer) checkDraw(dst *image.RGBA, w *World, seconds float64) error {
	if err := w.validate(); err != nil {
		return err
	}
	if dst == nil || !representable(seconds) || seconds < 0 {
		return fmt.Errorf("draw needs an RGBA image and a finite, nonnegative time")
	}
	if r.CutX != nil && !representable(*r.CutX) {
		return fmt.Errorf("CutX must be finite and representable")
	}
	return nil
}

// Draw fills dst with the world sampled at scene-local seconds, including its
// background unless TransparentBackground is enabled.
func (r *Renderer) Draw(dst *image.RGBA, w *World, seconds float64) error {
	if err := r.checkDraw(dst, w, seconds); err != nil {
		return err
	}
	seconds = w.PoseTime(seconds)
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
	if r.TransparentBackground || w.Backdrop != nil {
		bg = color.RGBA{}
	}
	draw.Draw(dst, b, image.NewUniform(bg), image.Point{}, draw.Src)
	r.depth = slices.Grow(r.depth[:0], width*height)[:width*height]
	clear(r.depth)
	v := w.view(width, height, seconds)
	r.poses = slices.Grow(r.poses[:0], len(w.Objects))[:len(w.Objects)]
	for i := range w.Objects {
		o := &w.Objects[i]
		at, axes := o.pose(seconds, w.Gravity)
		r.poses[i] = casterPose{o.Mesh, at, o.Scale, axes}
	}
	r.detail.prepare(w, v, width, height, r.poses, bg)
	sources := newDaylightPass(w)
	if sources != nil {
		r.daylightSamples = slices.Grow(r.daylightSamples[:0], width*height)[:width*height]
	} else {
		r.daylightSamples = r.daylightSamples[:0]
	}
	var fixed []bool
	if w.ShadowSpan > 0 {
		r.illumination = slices.Grow(r.illumination[:0], width*height)[:width*height]
		r.shadow.softness = w.ShadowSoftness
		r.shadow.begin(w.cameraAt(seconds).Target, v.sun, w.ShadowSpan)
		if r.CutX == nil {
			fixed = r.staticShadows.prepare(&r.shadow, r.poses, w.Objects)
		}
	} else {
		r.illumination = r.illumination[:0]
	}
	var rig *studioRig
	var studio studioView
	if w.Style == Daylight {
		studio = r.outdoors.view(v)
	} else if w.Style == Studio {
		studio = newStudioView(v)
		if w.StudioFalloff > 0 {
			finite := studio.rig(v, w.cameraAt(w.PoseTime(0)), w.StudioFalloff)
			rig = &finite
		}
	}
	var emitters []areaEmitter
	var area areaSurface
	r.areaSamples = r.areaSamples[:0]
	r.detail.areaSamples = r.detail.areaSamples[:0]
	if len(w.AreaLights) > 0 {
		if !(w.Style == Daylight || w.Style == Studio) {
			studio = newStudioView(v)
		}
		var err error
		emitters, err = w.areaEmitters(seconds, &studio, &r.detail.projector)
		if err != nil {
			return err
		}
		area = areaSurface{view: &studio, eye: studio.local(v.eye), transfer: daylightTransfer()}
		r.areaSamples = slices.Grow(r.areaSamples, width*height)[:width*height]
		clear(r.areaSamples)
		r.detail.areaSamples = slices.Grow(r.detail.areaSamples, len(r.detail.cells))[:len(r.detail.cells)]
		clear(r.detail.areaSamples)
	}
	for i := range w.Objects {
		area.lights = area.lights[:0]
		for j := range emitters {
			if w.AreaLights[j].Power > 0 && w.AreaLights[j].includes(i) {
				area.lights = append(area.lights, emitters[j])
			}
		}
		r.currentID = i + 1
		if len(r.detail.cells) > 0 {
			r.detail.weight = float32(r.detail.weights[i])
		}
		o := &w.Objects[i]
		if o.Mesh == nil {
			continue
		}
		pose := r.poses[i]
		at, rot, m := pose.at, pose.axes, pose.transform()
		casts := w.ShadowSpan > 0 && (fixed == nil || !fixed[i])
		// Inverse transpose preserves normals under non-uniform scale.
		normal := basis{rot.x.mul(1 / o.Scale.X), rot.y.mul(1 / o.Scale.Y), rot.z.mul(1 / o.Scale.Z)}
		mesh := o.Mesh
		r.vertices = slices.Grow(r.vertices[:0], len(mesh.vertices))[:len(mesh.vertices)]
		if casts {
			r.shadow.vertices = slices.Grow(r.shadow.vertices[:0], len(mesh.vertices))[:len(mesh.vertices)]
		}
		detailed := w.Style == Studio || w.Style == Daylight
		studioSurface := detailed && (isMetalFinish(o.Finish) || o.Finish == "wood")
		for j, a := range mesh.vertices {
			worldPos := m.apply(a.Position).add(at)
			if casts {
				r.shadow.vertices[j] = r.shadow.project(worldPos)
			}
			n := normal.apply(a.Normal).unit()
			incidence := n.dot(v.sun)
			src := cameraVertex{p: v.cameraPoint(worldPos), light: (incidence + 1) * .5, u: a.U, v: a.V}
			if w.Style == Daylight {
				src.sun = max(0, incidence)
				// Integrate an upper sky hemisphere and a lower ground hemisphere.
				src.light = .54*(.5+.5*n.Y) + .46*src.sun
			}
			if studioSurface || rig != nil || len(area.lights) > 0 {
				src.studioNormal = studio.local(n)
			}
			if !studioSurface && rig == nil && isMetalFinish(o.Finish) {
				half := v.eye.sub(worldPos).unit().add(v.sun).unit()
				// A broad Blinn highlight survives vertex sampling on low-poly screws.
				s := max(0, n.dot(half))
				s *= s
				s *= s
				src.gloss = s * s * s
			}
			pt := corner{cameraVertex: src, worldX: worldPos.X}
			if src.p.Z >= near {
				pt.screen = v.project(src)
			}
			r.vertices[j] = pt
		}
		paint := material(w.Style, o.Texture, o.Color, sources != nil)
		if len(area.lights) > 0 {
			paint.area = &area
		}
		paint.finish = o.Finish
		paint.plain = o.Finish == "" && o.Texture == Solid && o.BaseColorTexture == nil
		if isMetalFinish(o.Finish) {
			paint.metalRig = rig
		} else {
			paint.rig = rig
		}
		if studioSurface {
			paint.studio = &studio
		}
		if studioSurface && o.Finish == "brushed-metal" {
			paint.brush = &brushedSurface{
				noise: surfaceNoise(), direction: studio.local(rot.x),
				along:  v.grainAxis(at, rot.x.mul(15)),
				across: v.grainAxis(at, rot.y.mul(141)), depth: v.grainAxis(at, rot.z.mul(141)),
			}
		}
		if detailed && paint.finish == "stone" {
			paint.grain = surfaceNoise()
			paint.along = v.grainAxis(at, rot.x.mul(2.4))
			paint.across = v.grainAxis(at, rot.y.mul(2.4))
			paint.grainZ = v.grainAxis(at, rot.z.mul(2.4))
		}
		if paint.finish == "wood" {
			// Grain runs along local X; its cross-grain varies on both the top
			// and side faces. Rotation and camera motion carry it with the mesh.
			if studioSurface {
				paint.grain = surfaceNoise()
				// Lattice cells are long along the grain and short across it,
				// matching the elongation of the Cycles wood noise in Reel metres.
				paint.along = v.grainAxis(at, rot.x.mul(3.3))
				paint.across = v.grainAxis(at, rot.y.mul(40.8))
				paint.grainZ = v.grainAxis(at, rot.z.mul(40.8))
			} else {
				paint.along = v.grainAxis(at, rot.x)
				paint.across = v.grainAxis(at, rot.y.mul(.9).add(rot.z.mul(.44)))
			}
		}
		paint.imageMap.img, paint.imageMap.s, paint.imageMap.t, paint.imageMap.tint = o.BaseColorTexture, o.WrapS, o.WrapT, o.Color
		paint.imageMap.minNearest, paint.imageMap.magNearest = o.MinNearest, o.MagNearest
		batchShadow := casts && r.CutX == nil
		if batchShadow {
			r.shadow.castMesh(mesh.faces)
		}
		for _, f := range mesh.faces {
			a, b, c := &r.vertices[f[0]], &r.vertices[f[1]], &r.vertices[f[2]]
			if r.CutX != nil {
				x := *r.CutX
				if a.worldX > x || b.worldX > x || c.worldX > x {
					if a.worldX <= x || b.worldX <= x || c.worldX <= x {
						r.cutTriangle(dst, &paint, v, f, x, w.ShadowSpan > 0)
					}
					continue
				}
			}
			if casts && !batchShadow {
				r.shadow.cast(f)
			}
			r.drawFace(dst, &paint, v, a, b, c)
		}
	}
	var shadows *shadowMap
	if w.ShadowSpan > 0 {
		shadows = &r.shadow
		if sources == nil {
			shadows.shade(dst, v, r.depth, r.illumination)
		} else {
			sources.setShadow(shadows, v)
		}
	}
	if sources != nil {
		sources.resolve(dst, r.depth, r.daylightSamples)
	}
	if len(r.areaSamples) > 0 {
		resolveArea(dst, r.areaSamples)
	}
	r.detail.resolve(dst, v, shadows, sources)
	if w.Backdrop != nil && !r.TransparentBackground {
		w.compositePanorama(dst, v)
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
	return r.drawCallouts(dst, w, v, seconds)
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
	return cameraVertex{
		p:            from.p.add(to.p.sub(from.p).mul(t)),
		studioNormal: from.studioNormal.add(to.studioNormal.sub(from.studioNormal).mul(t)),
		light:        from.light + t*(to.light-from.light),
		sun:          from.sun + t*(to.sun-from.sun),
		u:            from.u + t*(to.u-from.u), v: from.v + t*(to.v-from.v),
		gloss: from.gloss + t*(to.gloss-from.gloss),
	}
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
	poly, n := nearPolygon(v, a, b, c)
	for i := 2; i < n; i++ {
		r.triangle(dst, paint, poly[0], poly[i-1], poly[i])
	}
}

func nearPolygon(v view, a, b, c cameraVertex) ([4]sample, int) {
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
	return poly, n
}

type palette struct {
	plain, daylight, customDaylight bool
	imageMap                        imageMap
	texture                         Texture
	colors                          [2][128]color.RGBA
	finish                          string
	along, across, grainZ           grainAxis
	grain                           *noiseLattice
	brush                           *brushedSurface
	studio                          *studioView
	area                            *areaSurface
	rig, metalRig                   *studioRig
}

func material(style Style, texture Texture, base color.RGBA, customDaylight bool) palette {
	p := palette{texture: texture, daylight: style == Daylight, customDaylight: customDaylight}
	if customDaylight {
		p.unlitColors(base)
		return p
	}
	if p.daylight {
		p.daylightColors(base)
		return p
	}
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
	if (x0 > x1 || y0 > y1) && len(r.detail.cells) == 0 {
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
	if mixedFilter || paint.grain != nil || paint.brush != nil {
		// Gradients of u/z, v/z and 1/z are constant across this triangle.
		grad := func(aa, bb, cc float64) [2]float64 {
			return [2]float64{(bb-aa)*ux + (cc-aa)*vx, (bb-aa)*uy + (cc-aa)*vy}
		}
		dq = grad(a.q, b.q, c.q)
		if mixedFilter {
			du, dv = grad(a.u, b.u, c.u), grad(a.v, b.v, c.v)
		}
	}
	dnB, dnC := b.studioNormal.sub(a.studioNormal), c.studioNormal.sub(a.studioNormal)
	shader := fragmentShader{paint, &a, &b, &c, du, dv, dq, dnB, dnC, ux, vx, mixedFilter}

	// Flat faces can reuse their diffuse tint at every pixel. The
	// studio exposure still varies with position over the surface.
	flat := paint.plain && a.light == b.light && b.light == c.light
	flatColor := paint.colors[0][int(min(127, max(0, a.light*127)))]
	// Each barycentric edge bounds an interval on the scanline. Trim
	// wide rows before visiting pixels outside the triangle. Narrow
	// triangles are cheaper to step directly.
	wide := x1-x0 >= 32
	inverseEdges := [3]float64{}
	if wide {
		inverseEdges = [3]float64{1 / ux, 1 / vx, 1 / (-ux - vx)}
	}
	for y := y0; y <= y1; y++ {
		left, right := x0, x1
		if wide {
			lo, hi := 0., float64(x1-x0)
			for j, basis := range [3]float64{rowU, rowV, 1 - rowU - rowV} {
				inv := inverseEdges[j]
				if math.IsInf(inv, 0) {
					if basis < -1e-10 {
						hi = -1
						break
					}
				} else if inv > 0 {
					lo = max(lo, (-1e-10-basis)*inv)
				} else {
					hi = min(hi, (-1e-10-basis)*inv)
				}
			}
			if hi < lo {
				rowU += uy
				rowV += vy
				continue
			}
			left += int(math.Ceil(lo))
			right = x0 + int(math.Floor(hi))
		}
		advance := float64(left - x0)
		u, v := rowU+advance*ux, rowV+advance*vx
		span := exposureSpan{end: -1}
		for x := left; x <= right; x++ {
			if u >= -1e-10 && v >= -1e-10 && u+v <= 1+1e-10 {
				q := a.q + u*(b.q-a.q) + v*(c.q-a.q)
				zi := y*width + x
				if float32(q) > r.depth[zi] {
					r.depth[zi] = float32(q)
					if r.EnablePicking {
						r.pickIDs[zi] = r.currentID
					}
					light := a.light + u*(b.light-a.light) + v*(c.light-a.light)
					if paint.customDaylight {
						r.daylightSamples[zi] = shader.daylightResponse(x, y, u, v, q, light)
					} else if len(r.illumination) > 0 {
						r.illumination[zi] = shader.shadowLight(light, u, v)
					}
					col := flatColor
					if !flat {
						col = shader.shade(x, y, x1, u, v, q, light, &span)
					} else if rig := paint.rig; rig != nil {
						if x >= span.end {
							span.reset(rig, x, y, x1, u, v, ux, vx, q, &a, &b, &c, dnB, dnC)
						}
						col = span.color(rig, col, x)
					}
					if len(r.areaSamples) > 0 {
						r.areaSamples[zi] = shader.areaResponse(x, y, u, v, q, col)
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
	if len(r.detail.cells) > 0 {
		r.detail.triangle(dst, r.depth, &shader, uy, vy)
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
