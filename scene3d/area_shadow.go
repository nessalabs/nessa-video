package scene3d

import (
	"math"
	"slices"
)

// Each disk sample is a directional emitter. In the central light basis a
// change in ray direction is a shear proportional to height. This makes the
// shadow of a distant caster spread while points in contact remain coincident.
// Multiple low-resolution maps sample the light disk. Bilinear sampling
// within each map smooths the transition between visible directions.
const areaSize = 160
const areaSamples = 24

type shadowDirection struct {
	x, y  float64
	depth []float32
}

type areaShadow struct {
	dirs     [areaSamples]shadowDirection
	vertices []shadowVertex
}

func (a *areaShadow) begin(softness, scale float64) {
	for k := range a.dirs {
		d := &a.dirs[k]
		angle := float64(k) * (math.Pi * (3 - math.Sqrt(5)))
		r := math.Sqrt((float64(k)+.5)/areaSamples) * softness * scale
		// The innermost stratum samples the central light. It covers the full
		// authored shadow span even when an oblique projection falls outside it.
		if k == 0 {
			r = 0
		}
		sn, cs := math.Sincos(angle)
		d.x, d.y = cs*r, sn*r
		d.depth = slices.Grow(d.depth[:0], areaSize*areaSize)[:areaSize*areaSize]
		for i := range d.depth {
			d.depth[i] = -math.MaxFloat32
		}
	}
}

func (d *shadowDirection) point(p Vec) Vec {
	const ratio = float64(areaSize) / shadowSize
	return Vec{(p.X + d.x*p.Z) * ratio, (p.Y + d.y*p.Z) * ratio, p.Z}
}

func (a *areaShadow) cast(v0, v1, v2 Vec) {
	for i := range a.dirs {
		d := &a.dirs[i]
		drawShadowTriangle(d.depth, areaSize, d.point(v0), d.point(v1), d.point(v2))
	}
}

type shadowVertex struct {
	p                        Vec
	left, right, top, bottom int16
}

// Cache each vertex's sample interval. Most fine bevel triangles touch no
// shadow texel; integer bounds reject these without recomputing floors for
// all three vertices of each incident face.
func shadowInterval(p float64) (int16, int16) {
	n := min(float64(areaSize), max(-1, p-.5))
	return int16(max(0, math.Ceil(n))), int16(min(float64(areaSize-1), math.Floor(n)))
}

// Shared vertices need one shear per disk direction, independent of how
// many mesh faces reference them. Walk one map at a time for locality.
func (a *areaShadow) castMesh(vertices []Vec, faces []face) {
	a.vertices = slices.Grow(a.vertices[:0], len(vertices))[:len(vertices)]
	for i := range a.dirs {
		d := &a.dirs[i]
		for j, p := range vertices {
			v := d.point(p)
			lo, hi := shadowInterval(v.X)
			top, bottom := shadowInterval(v.Y)
			a.vertices[j] = shadowVertex{v, lo, hi, top, bottom}
		}
		for _, f := range faces {
			p, q, r := &a.vertices[f[0]], &a.vertices[f[1]], &a.vertices[f[2]]
			x0, x1 := min(p.left, q.left, r.left), max(p.right, q.right, r.right)
			if x0 > x1 {
				continue
			}
			y0, y1 := min(p.top, q.top, r.top), max(p.bottom, q.bottom, r.bottom)
			if y0 <= y1 {
				rasterShadowTriangle(d.depth, areaSize, p.p, q.p, r.p, int(x0), int(x1), int(y0), int(y1))
			}
		}
	}
}

func (a *areaShadow) coverage(p Vec, bias float32) float64 {
	var total float64
	covered := areaSamples
	z := float32(p.Z) + bias
	for k := range a.dirs {
		d := &a.dirs[k]
		q := d.point(p)
		x, y := q.X-.5, q.Y-.5
		if x < 0 || y < 0 || x >= areaSize-1 || y >= areaSize-1 {
			if k != 0 {
				covered--
				continue
			}
			// The outer half texel of the central map uses its edge sample.
			x = max(0, min(x, math.Nextafter(areaSize-1, 0)))
			y = max(0, min(y, math.Nextafter(areaSize-1, 0)))
		}
		ix, iy := int(x), int(y)
		i := iy*areaSize + ix
		d00, d10, d01, d11 := d.depth[i] > z, d.depth[i+1] > z, d.depth[i+areaSize] > z, d.depth[i+areaSize+1] > z
		if d00 && d10 && d01 && d11 {
			total++
			continue
		}
		if !d00 && !d10 && !d01 && !d11 {
			continue
		}
		fx, fy := x-float64(ix), y-float64(iy)
		if d00 {
			total += (1 - fx) * (1 - fy)
		}
		if d10 {
			total += fx * (1 - fy)
		}
		if d01 {
			total += (1 - fx) * fy
		}
		if d11 {
			total += fx * fy
		}
	}
	return total / float64(covered)
}
