package scene3d

import (
	"image"
	"image/color"
	"math"
	"slices"
	"sort"
)

// A rotated grid resolves lines along either screen axis. Each position
// has its own depth. Unrelated opaque objects can cover any subset.
var coverageOffsets = [...]struct{ x, y float64 }{
	{-.375, -.125}, {.125, -.375}, {.375, .125}, {-.125, .375},
}

type coveragePixel struct {
	illumination              [len(coverageOffsets)]uint8
	daylight                  [len(coverageOffsets)]daylightResponse
	x                         int
	depth                     [len(coverageOffsets)]float32
	color                     [len(coverageOffsets)]color.RGBA
	weights                   [len(coverageOffsets)]float32
	centerDepth, centerWeight float32
}
type meshExtent struct {
	mesh *Mesh
	box  box3
}
type coverageBuffer struct {
	extents       []meshExtent
	bounds        image.Rectangle
	width, height int
	weights       []float64
	weight        float32
	projector     LayoutProjector
	vertices      []corner
	marks         []byte
	areaSamples   [][len(coverageOffsets)]areaRGB
	cells         []coveragePixel
	rows          []int
}

// Find the screen footprints of narrow solids before rasterizing. Every
// triangle may occlude them, so both the regular meshes and thin features
// feed the same depth-tested sample positions in the color pass.
func (s *coverageBuffer) prepare(w *World, v view, width, height int, poses []casterPose, bg color.RGBA) {
	s.cells = s.cells[:0]
	s.weights = s.weights[:0]
	s.bounds = image.Rectangle{}
	if w.Style != Studio && w.Style != Daylight {
		return
	}
	if s.projector.local == nil {
		s.projector.local = make(map[*Mesh]box3)
	} else {
		clear(s.projector.local)
	}
	// Mesh geometry is immutable. Cache each active instance's extents;
	// replacing or removing that mesh releases its entry.
	if len(w.Objects) < len(s.extents) {
		clear(s.extents[len(w.Objects):])
	}
	s.extents = slices.Grow(s.extents[:0], len(w.Objects))[:len(w.Objects)]
	s.width, s.height = width, height
	s.weights = slices.Grow(s.weights, len(w.Objects))[:len(w.Objects)]
	clear(s.weights)
	for i := range w.Objects {
		o := &w.Objects[i]
		if o.Mesh == nil || len(o.Mesh.faces) == 0 {
			continue
		}
		entry := &s.extents[i]
		if entry.mesh != o.Mesh {
			entry.mesh, entry.box = o.Mesh, s.projector.localBox(o.Mesh)
		}
		box := entry.box
		extent := box.max.sub(box.min)
		dims := [3]float64{extent.X * o.Scale.X, extent.Y * o.Scale.Y, extent.Z * o.Scale.Z}
		longest := max(dims[0], dims[1], dims[2])
		thin := longest
		for _, d := range dims {
			if d > 0 {
				thin = min(thin, d)
			}
		}
		if longest <= 0 || thin > longest/12 {
			continue
		}
		at, transform := poses[i].at, poses[i].transform()
		center := v.cameraPoint(transform.apply(box.min.add(box.max).mul(.5)).add(at))
		// The nearest visible portion may lie on a long strip whose
		// center is behind the near plane. Use its farthest depth.
		far := center.Z + .5*(extent.X*math.Abs(transform.x.dot(v.forward))+extent.Y*math.Abs(transform.y.dot(v.forward))+extent.Z*math.Abs(transform.z.dot(v.forward)))
		if far <= near {
			continue
		}
		pixels := thin * v.focal / far
		// Crossfade to a single sample as the narrow dimension grows
		// between one and two resolved pixels.
		weight := min(1, 2-pixels)
		if weight <= 0 {
			continue
		}
		s.weights[i] = weight
		s.vertices = slices.Grow(s.vertices[:0], len(o.Mesh.vertices))[:len(o.Mesh.vertices)]
		for j, vert := range o.Mesh.vertices {
			pos := v.cameraPoint(transform.apply(vert.Position).add(at))
			pt := corner{cameraVertex: cameraVertex{p: pos}}
			if pos.Z >= near {
				pt.screen = v.project(pt.cameraVertex)
			}
			s.vertices[j] = pt
		}
		for _, f := range o.Mesh.faces {
			a, b, c := &s.vertices[f[0]], &s.vertices[f[1]], &s.vertices[f[2]]
			if a.screen.q > 0 && b.screen.q > 0 && c.screen.q > 0 {
				s.mark(a.screen, b.screen, c.screen)
			} else if a.screen.q > 0 || b.screen.q > 0 || c.screen.q > 0 {
				poly, n := nearPolygon(v, a.cameraVertex, b.cameraVertex, c.cameraVertex)
				for j := 2; j < n; j++ {
					s.mark(poly[0], poly[j-1], poly[j])
				}
			}
		}
	}
	if s.bounds.Empty() {
		return
	}
	s.rows = slices.Grow(s.rows[:0], height+1)[:height+1]
	for y := s.bounds.Min.Y; y < s.bounds.Max.Y; y++ {
		s.rows[y] = len(s.cells)
		for x := s.bounds.Min.X; x < s.bounds.Max.X; x++ {
			idx := y*width + x
			if s.marks[idx] != 0 {
				s.cells = append(s.cells, coveragePixel{x: x, color: [4]color.RGBA{bg, bg, bg, bg}})
				s.marks[idx] = 0
			}
		}
	}
	s.rows[s.bounds.Max.Y] = len(s.cells)
}

// Pixel intervals are half-open. Clamp before converting a projected
// floating-point coordinate, which may be far outside the viewport.
func overlappingPixels(a, b, c float64, lo, hi int) (int, int) {
	return int(min(float64(hi), max(float64(lo), math.Floor(min(a, b, c))))), int(min(float64(hi), max(float64(lo), math.Ceil(max(a, b, c)))))
}

func (s *coverageBuffer) mark(a, b, c sample) {
	x0, x1 := overlappingPixels(a.x, b.x, c.x, 0, s.width)
	y0, y1 := overlappingPixels(a.y, b.y, c.y, 0, s.height)
	if x0 >= x1 || y0 >= y1 {
		return
	}
	bx, by, cx, cy := b.x-a.x, b.y-a.y, c.x-a.x, c.y-a.y
	det := bx*cy - by*cx
	if math.Abs(det) < 1e-10 {
		return
	}
	longest := max(bx*bx+by*by, cx*cx+cy*cy, (bx-cx)*(bx-cx)+(by-cy)*(by-cy))
	// A thin sheet facing the camera may still have wide, well-sampled faces.
	if det*det > 4*longest {
		return
	}
	ux, uy, vx, vy := cy/det, -cx/det, -by/det, bx/det
	eu, ev, ew := .5*(math.Abs(ux)+math.Abs(uy)), .5*(math.Abs(vx)+math.Abs(vy)), .5*(math.Abs(ux+vx)+math.Abs(uy+vy))
	if s.bounds.Empty() {
		s.marks = slices.Grow(s.marks[:0], s.width*s.height)[:s.width*s.height]

	}
	s.bounds = s.bounds.Union(image.Rect(x0, y0, x1, y1))
	for y := y0; y < y1; y++ {
		dx, dy := float64(x0)+.5-a.x, float64(y)+.5-a.y
		u, v := dx*ux+dy*uy, dx*vx+dy*vy
		for x := x0; x < x1; x++ {
			if u >= -eu && v >= -ev && u+v <= 1+ew {
				s.marks[y*s.width+x] = 1
			}
			u += ux
			v += vx
		}
	}
}

func (s *coverageBuffer) triangle(dst *image.RGBA, depth []float32, f *fragmentShader, uy, vy float64) {
	a, b, c := f.a, f.b, f.c
	x0, x1 := overlappingPixels(a.x, b.x, c.x, s.bounds.Min.X, s.bounds.Max.X)
	y0, y1 := overlappingPixels(a.y, b.y, c.y, s.bounds.Min.Y, s.bounds.Max.Y)
	if x0 >= x1 || y0 >= y1 {
		return
	}
	var du, dv [len(coverageOffsets)]float64
	for i, o := range coverageOffsets {
		du[i], dv[i] = o.x*f.ux+o.y*uy, o.x*f.vx+o.y*vy
	}
	for y := y0; y < y1; y++ {
		row := s.cells[s.rows[y]:s.rows[y+1]]
		start := sort.Search(len(row), func(i int) bool { return row[i].x >= x0 })
		dy := float64(y) + .5 - a.y
		for i := start; i < len(row) && row[i].x < x1; i++ {
			cell := &row[i]
			dx := float64(cell.x) + .5 - a.x
			u, v := dx*f.ux+dy*uy, dx*f.vx+dy*vy
			wonCenter := false
			if u >= 0 && v >= 0 && u+v <= 1 {
				q := float32(a.q + u*(b.q-a.q) + v*(c.q-a.q))
				if q > cell.centerDepth {
					cell.centerDepth, cell.centerWeight = q, s.weight
					wonCenter = true
				}
			}
			var active uint8
			var su, sv, count float64
			for k := range coverageOffsets {
				uk, vk := u+du[k], v+dv[k]
				if uk < 0 || vk < 0 || uk+vk > 1 {
					continue
				}
				// Coverage, including its shading centroid, depends on the
				// triangle alone, independent of object submission order.
				su += uk
				sv += vk
				count++
				q := float32(a.q + uk*(b.q-a.q) + vk*(c.q-a.q))
				if q <= cell.depth[k] {
					continue
				}
				active |= 1 << k
				cell.depth[k] = q
				cell.weights[k] = s.weight
			}
			if active == 0 {
				continue
			}
			// Shade at the centroid of the covered samples. Neighboring faces
			// of a bevel retain their own normals and highlights.
			u, v = su/count, sv/count
			q := a.q + u*(b.q-a.q) + v*(c.q-a.q)
			light := a.light + u*(b.light-a.light) + v*(c.light-a.light)
			var col color.RGBA
			// For a fully covered pixel the grid centroid is the center ray.
			// Its shaded color is already available if it won the regular depth test.
			if wonCenter && count == float64(len(coverageOffsets)) && depth[y*s.width+cell.x] == float32(q) {
				k := y*dst.Stride + 4*cell.x
				pixel := dst.Pix[k : k+4]
				col = color.RGBA{pixel[0], pixel[1], pixel[2], pixel[3]}
			} else {
				span := exposureSpan{end: -1}
				col = f.shade(cell.x, y, cell.x, u, v, q, light, &span)
			}
			var fill areaRGB
			if len(s.areaSamples) > 0 {
				fill = f.areaResponse(cell.x, y, u, v, q, col)
			}
			var response daylightResponse
			if f.paint.customDaylight {
				response = f.daylightResponse(cell.x, y, u, v, q, light)
			}
			for k := range coverageOffsets {
				if active&(1<<k) != 0 {
					if len(s.areaSamples) > 0 {
						s.areaSamples[s.rows[y]+i][k] = fill
					}
					cell.color[k] = col
					if f.paint.customDaylight {
						cell.daylight[k] = response
					} else {
						cell.illumination[k] = f.shadowLight(light, u, v)
					}
				}
			}
		}
	}
}

func (s *coverageBuffer) resolve(dst *image.RGBA, v view, shadow *shadowMap, sources *daylightPass) {
	if len(s.cells) == 0 {
		return
	}
	var eye, dx, dy, origin Vec
	var pointBias, diskBias float32
	if shadow != nil {
		eye = shadow.project(v.eye)
		dx, dy = shadow.linear(v.right).mul(1/v.focal), shadow.linear(v.up).mul(-1/v.focal)
		origin = shadow.linear(v.forward).add(dx.mul(.5 - v.cx)).add(dy.mul(.5 - v.cy))
		pointBias, diskBias = float32(1.7/shadow.scale), float32(1.2/shadow.scale)
	}
	for y := s.bounds.Min.Y; y < s.bounds.Max.Y; y++ {
		for idx, c := range s.cells[s.rows[y]:s.rows[y+1]] {
			weight := max(c.centerWeight, c.weights[0], c.weights[1], c.weights[2], c.weights[3])
			if weight == 0 {
				continue
			}
			k := y*dst.Stride + 4*c.x
			out := dst.Pix[k : k+4]
			var sum [4]int
			for j, col := range c.color {
				if sources != nil && c.depth[j] > 0 {
					o := coverageOffsets[j]
					col = sources.color(col, c.daylight[j], c.depth[j], float64(c.x)+o.x, float64(y)+o.y)
				} else if shadow != nil && c.illumination[j] > 0 && c.depth[j] > 0 {
					o := coverageOffsets[j]
					ray := origin.add(dx.mul(float64(c.x) + o.x)).add(dy.mul(float64(y) + o.y))
					pos := eye.add(ray.mul(1 / float64(c.depth[j])))
					px := [4]byte{col.R, col.G, col.B, col.A}
					shadow.shadePixel(px[:], pos, c.illumination[j], pointBias, diskBias)
					col = color.RGBA{px[0], px[1], px[2], px[3]}
				}
				if len(s.areaSamples) > 0 {
					col = s.areaSamples[s.rows[y]+idx][j].add(col, daylightTransfer())
				}
				sum[0] += int(col.R)
				sum[1] += int(col.G)
				sum[2] += int(col.B)
				sum[3] += int(col.A)
			}
			for ch, v := range sum {
				base := float64(out[ch])
				out[ch] = uint8(base + float64(weight)*(float64(v)/float64(len(coverageOffsets))-base) + .5)
			}
		}
	}
}
