package scene3d

import (
	"image"
	"math"
	"slices"
)

// A fixed, world-space orthographic map keeps shadow texels anchored as
// objects move. Span is explicit so a large backdrop cannot dilute detail.
const shadowSize = 512

type shadowCaster struct {
	mesh      *Mesh
	at, scale Vec
	rot       basis
}

type shadowMap struct {
	casters  []shadowCaster
	sun      Vec
	span     float64
	cut      bool
	cutX     float64
	center   Vec
	axes     basis
	scale    float64
	depth    []float32
	vertices []Vec
}

// A camera move alone leaves the world-space shadow map intact. Compare
// actual poses each frame so editing an object in place or seeking backwards
// invalidates the map just like switching scenes. Mesh geometry is immutable.
func (s *shadowMap) prepare(w *World, seconds float64, sun Vec, cut *float64) bool {
	dirty := len(s.depth) == 0 || s.center != w.Camera.Target || s.sun != sun || s.span != w.ShadowSpan || s.cut != (cut != nil) || cut != nil && *cut != s.cutX
	if len(s.casters) != len(w.Objects) {
		dirty = true
		clear(s.casters)
		s.casters = slices.Grow(s.casters[:0], len(w.Objects))[:len(w.Objects)]
	}
	for i := range w.Objects {
		o := &w.Objects[i]
		var p shadowCaster
		if o.Mesh != nil && !o.hidden(seconds) {
			p.mesh, p.scale = o.Mesh, o.scaleAt(seconds)
			p.at, p.rot = o.pose(seconds, w.Gravity)
		}
		if dirty || s.casters[i] != p {
			s.casters[i] = p
			dirty = true
		}
	}
	if dirty {
		s.sun, s.span, s.cut = sun, w.ShadowSpan, cut != nil
		if cut != nil {
			s.cutX = *cut
		}
		s.begin(w.Camera.Target, sun, w.ShadowSpan)
	}
	return dirty
}

func (s *shadowMap) begin(center, sun Vec, span float64) {
	side := sun.cross(Vec{Y: 1}).unit()
	if side.dot(side) < .5 {
		side = Vec{X: 1}
	}
	s.axes = basis{side, sun.cross(side), sun}
	s.center = center
	s.scale = shadowSize / span
	s.depth = slices.Grow(s.depth[:0], shadowSize*shadowSize)[:shadowSize*shadowSize]
	for i := range s.depth {
		s.depth[i] = -math.MaxFloat32
	}
}
func (s *shadowMap) linear(p Vec) Vec {
	return Vec{p.dot(s.axes.x) * s.scale, p.dot(s.axes.y) * s.scale, p.dot(s.axes.z)}
}
func (s *shadowMap) project(p Vec) Vec {
	return s.linear(p.sub(s.center)).add(Vec{shadowSize / 2, shadowSize / 2, 0})
}
func (s *shadowMap) cast(f face) {
	s.castTriangle(s.vertices[f[0]], s.vertices[f[1]], s.vertices[f[2]])
}

func (s *shadowMap) castTriangle(a, b, c Vec) {
	x0, x1 := pixelBounds(a.X, b.X, c.X, shadowSize)
	y0, y1 := pixelBounds(a.Y, b.Y, c.Y, shadowSize)
	if x0 > x1 || y0 > y1 {
		return
	}
	b, c = b.sub(a), c.sub(a)
	det := b.X*c.Y - b.Y*c.X
	if math.Abs(det) < 1e-9 {
		return
	}
	du, dv := c.Y/det, -b.Y/det
	// Offset the caster by the depth change across the comparison footprint.
	// A constant bias alone stripes surfaces viewed edge-on by the light.
	dzdx, dzdy := du*b.Z+dv*c.Z, (b.X*c.Z-c.X*b.Z)/det
	a.Z -= 1.5 * (math.Abs(dzdx) + math.Abs(dzdy))
	for y := y0; y <= y1; y++ {
		dy, dx := float64(y)+.5-a.Y, float64(x0)+.5-a.X
		u, v := du*dx-c.X/det*dy, dv*dx+b.X/det*dy
		for x := x0; x <= x1; x++ {
			if u >= 0 && v >= 0 && u+v <= 1 {
				i := y*shadowSize + x
				s.depth[i] = max(s.depth[i], float32(a.Z+u*b.Z+v*c.Z))
			}
			u += du
			v += dv
		}
	}
}
func pixelBounds(a, b, c float64, limit int) (int, int) {
	return int(min(float64(limit), max(0, math.Ceil(min(a, b, c)-.5)))),
		int(max(-1, min(float64(limit-1), math.Floor(max(a, b, c)-.5))))
}

func (s *shadowMap) shade(dst *image.RGBA, v view, depth []float32, illumination []uint8) {
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	eye := s.project(v.eye)
	dx, dy := s.linear(v.right).mul(1/v.focal), s.linear(v.up).mul(-1/v.focal)
	row := s.linear(v.forward).add(dx.mul(.5 - v.cx)).add(dy.mul(.5 - v.cy))
	bias := float32(1.7 / s.scale)
	for y := range h {
		ray := row
		for x := range w {
			if q := depth[y*w+x]; q > 0 && illumination[y*w+x] > 0 {
				p := eye.add(ray.mul(1 / float64(q)))
				sx, sy := int(math.Floor(p.X-.5)), int(math.Floor(p.Y-.5))
				if sx >= 0 && sy >= 0 && sx < shadowSize-1 && sy < shadowSize-1 {
					i := sy*shadowSize + sx
					z := float32(p.Z) + bias
					// Four neighbouring depth comparisons soften the edge of the cast shadow.
					fx, fy := p.X-.5-float64(sx), p.Y-.5-float64(sy)
					amount := 0.0
					if s.depth[i] > z {
						amount += (1 - fx) * (1 - fy)
					}
					if s.depth[i+1] > z {
						amount += fx * (1 - fy)
					}
					if s.depth[i+shadowSize] > z {
						amount += (1 - fx) * fy
					}
					if s.depth[i+shadowSize+1] > z {
						amount += fx * fy
					}
					if amount > 0 {
						k := y*dst.Stride + x*4
						f := .26 * amount * float64(illumination[y*w+x]) / 255
						for ch, ink := range [3]float64{57, 52, 89} {
							dst.Pix[k+ch] = uint8(float64(dst.Pix[k+ch])*(1-f) + ink*f)
						}
					}
				}
			}
			ray = ray.add(dx)
		}
		row = row.add(dy)
	}
}
