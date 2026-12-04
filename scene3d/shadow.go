package scene3d

import (
	"image"
	"math"
	"slices"
)

// A fixed, world-space orthographic map keeps shadow texels anchored as
// objects move. Span is explicit so a large backdrop cannot dilute detail.
const shadowSize = 512

type shadowMap struct {
	center            Vec
	axes              basis
	scale             float64
	depth             []float32
	vertices          []Vec
	area              areaShadow
	softness, areaMix float64
}

func (s *shadowMap) begin(center, sun Vec, span float64) {
	side := sun.cross(Vec{Y: 1}).unit()
	if side.dot(side) < .5 {
		side = Vec{X: 1}
	}
	s.axes = basis{side, sun.cross(side), sun}
	s.center = center
	s.scale = shadowSize / span
	// A disk narrower than one shadow texel across the mapped span resolves
	// to the point light. Crossfade over the next texel of angular extent.
	s.areaMix = min(1, max(0, s.softness*areaSize-1))
	if s.areaMix > 0 {
		s.area.begin(s.softness, s.scale)
	}
	if s.areaMix == 1 {
		return
	}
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

func (s *shadowMap) castMesh(faces []face) {
	if s.areaMix > 0 {
		s.area.castMesh(s.vertices, faces)
	}
	if s.areaMix < 1 {
		for _, f := range faces {
			drawShadowTriangle(s.depth, shadowSize, s.vertices[f[0]], s.vertices[f[1]], s.vertices[f[2]])
		}
	}
}

func (s *shadowMap) castTriangle(a, b, c Vec) {
	if s.areaMix > 0 {
		s.area.cast(a, b, c)
		if s.areaMix == 1 {
			return
		}
	}
	drawShadowTriangle(s.depth, shadowSize, a, b, c)
}

func drawShadowTriangle(depth []float32, size int, a, b, c Vec) {
	x0, x1 := pixelBounds(a.X, b.X, c.X, size)
	if x0 > x1 {
		return
	}
	y0, y1 := pixelBounds(a.Y, b.Y, c.Y, size)
	if y0 > y1 {
		return
	}
	rasterShadowTriangle(depth, size, a, b, c, x0, x1, y0, y1)
}

func rasterShadowTriangle(depth []float32, size int, a, b, c Vec, x0, x1, y0, y1 int) {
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
				i := y*size + x
				depth[i] = max(depth[i], float32(a.Z+u*b.Z+v*c.Z))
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

// pointCoverage interpolates four neighboring comparisons in the point-light map.
func (s *shadowMap) pointCoverage(x, y float64, z float32) float64 {
	sx, sy := int(x), int(y)
	i := sy*shadowSize + sx
	fx, fy := x-float64(sx), y-float64(sy)
	amount := 0.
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
	return amount
}

func (s *shadowMap) shade(dst *image.RGBA, v view, depth []float32, illumination []uint8) {
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	eye := s.project(v.eye)
	dx, dy := s.linear(v.right).mul(1/v.focal), s.linear(v.up).mul(-1/v.focal)
	row := s.linear(v.forward).add(dx.mul(.5 - v.cx)).add(dy.mul(.5 - v.cy))
	pointBias, diskBias := float32(1.7/s.scale), float32(1.2/s.scale)
	for y := range h {
		ray := row
		for x := range w {
			i := y*w + x
			if q := depth[i]; q > 0 && illumination[i] > 0 {
				p := eye.add(ray.mul(1 / float64(q)))
				k := y*dst.Stride + 4*x
				s.shadePixel(dst.Pix[k:k+4], p, illumination[i], pointBias, diskBias)
			}
			ray = ray.add(dx)
		}
		row = row.add(dy)
	}
}

func (s *shadowMap) shadePixel(pix []uint8, p Vec, light uint8, pointBias, diskBias float32) {
	sx, sy := p.X-.5, p.Y-.5
	if sx >= 0 && sy >= 0 && sx < shadowSize-1 && sy < shadowSize-1 {
		var point, disk float64
		if s.areaMix < 1 {
			point = .26 * s.pointCoverage(sx, sy, float32(p.Z)+pointBias) * float64(light) / 255
		}
		if s.areaMix > 0 {
			disk = .55 * s.area.coverage(p, diskBias) * float64(light) / 255
		}
		if point > 0 || disk > 0 {

			for ch, ink := range [3]float64{57, 52, 89} {
				base := float64(pix[ch])
				// Keep the existing point-light ink at zero softness.
				// An area light removes only its direct contribution.
				hard := base + (ink-base)*point
				soft := base * (1 - disk)
				pix[ch] = uint8(hard*(1-s.areaMix) + soft*s.areaMix)
			}
		}
	}
}
