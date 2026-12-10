package scene3d

import (
	"image"
	"math"
	"slices"
)

// A trail samples the object's own world-space path. All samples are projected
// through the current camera so that camera motion cannot leave a false trail.
func (r *Renderer) drawTrail(dst *image.RGBA, w *World, v view, o *Object, now float64, cutX *float64) {
	start := max(o.Release, now-o.Trail)
	span := now - start
	if span <= 0 {
		return
	}
	// Sample ordinary motion at 60 Hz. A longer history uses the same bounded
	// amount of work, with samples spaced over the entire requested interval.
	const maxSegments = 96
	count := int(min(maxSegments, math.Ceil(span*60)))
	var segments [maxSegments]trailSegment
	used := 0
	viewport := image.Rect(0, 0, dst.Bounds().Dx(), dst.Bounds().Dy())
	width := max(1.5, float64(viewport.Dy())/210)
	var bounds image.Rectangle
	var previous Vec
	var previousFresh float64
	for i := 0; i <= count; i++ {
		t := start + span*float64(i)/float64(count)
		at, _ := o.pose(w.PoseTime(t), w.Gravity)
		freshness := 1 - (now-t)/o.Trail
		if i > 0 {
			seg := v.worldTrailSegment(previous, at, previousFresh, freshness, width, viewport, cutX)
			if !seg.bounds.Empty() {
				segments[used] = seg
				used++
				bounds = bounds.Union(seg.bounds)
			}
		}
		previous, previousFresh = at, freshness
	}
	if used == 0 {
		return
	}

	// Combining coverage once prevents beads at segment joints and keeps a
	// swing that retraces its path from becoming artificially dark.
	size := bounds.Dx() * bounds.Dy()
	r.trailCoverage = slices.Grow(r.trailCoverage[:0], size)[:size]
	clear(r.trailCoverage)
	for _, seg := range segments[:used] {
		r.coverTrail(seg, bounds, viewport.Dx(), width)
	}
	tint := o.colorAt(now)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		mask := r.trailCoverage[(y-bounds.Min.Y)*bounds.Dx():]
		row := dst.Pix[y*dst.Stride+bounds.Min.X*4:]
		for x, a := range mask[:bounds.Dx()] {
			if a == 0 {
				continue
			}
			for ch, col := range [4]uint8{tint.R, tint.G, tint.B, 255} {
				k := x*4 + ch
				row[k] = uint8((uint32(col)*uint32(a) + uint32(row[k])*uint32(255-a) + 127) / 255)
			}
		}
	}
}

type trailSegment struct {
	a, b     sample
	from, to float64 // freshness at the endpoints, 0 oldest to 1 newest
	bounds   image.Rectangle
}

func (v view) worldTrailSegment(a, b Vec, from, to, width float64, viewport image.Rectangle, cutX *float64) trailSegment {
	if cutX != nil {
		if a.X > *cutX && b.X > *cutX {
			return trailSegment{}
		}
		if a.X > *cutX || b.X > *cutX {
			t := (*cutX - a.X) / (b.X - a.X)
			end := a.add(b.sub(a).mul(t))
			fresh := from + t*(to-from)
			if a.X > *cutX {
				a, from = end, fresh
			} else {
				b, to = end, fresh
			}
		}
	}
	return v.trailSegment(v.cameraPoint(a), v.cameraPoint(b), from, to, width, viewport)
}

func (v view) trailSegment(a, b Vec, from, to, width float64, viewport image.Rectangle) trailSegment {
	if a == b || (a.Z < near && b.Z < near) {
		return trailSegment{}
	}
	if a.Z < near || b.Z < near {
		f := (near - a.Z) / (b.Z - a.Z)
		cut := a.add(b.sub(a).mul(f))
		cut.Z = near
		fresh := from + (to-from)*f
		if a.Z < near {
			a, from = cut, fresh
		} else {
			b, to = cut, fresh
		}
	}
	s, t := v.project(cameraVertex{p: a}), v.project(cameraVertex{p: b})
	if s.x == t.x && s.y == t.y {
		return trailSegment{}
	}
	pad := width + .5
	lo := func(a, b float64, n int) int { return int(max(0, min(float64(n), math.Floor(min(a, b)-pad)))) }
	hi := func(a, b float64, n int) int { return int(max(0, min(float64(n), math.Ceil(max(a, b)+pad)))) }
	box := image.Rect(lo(s.x, t.x, viewport.Dx()), lo(s.y, t.y, viewport.Dy()), hi(s.x, t.x, viewport.Dx()), hi(s.y, t.y, viewport.Dy()))
	return trailSegment{s, t, from, to, box}
}

func (r *Renderer) coverTrail(seg trailSegment, bounds image.Rectangle, stride int, width float64) {
	dx, dy := seg.b.x-seg.a.x, seg.b.y-seg.a.y
	len2 := dx*dx + dy*dy
	for y := seg.bounds.Min.Y; y < seg.bounds.Max.Y; y++ {
		for x := seg.bounds.Min.X; x < seg.bounds.Max.X; x++ {
			px, py := float64(x)+.5-seg.a.x, float64(y)+.5-seg.a.y
			f := max(0, min(1, (px*dx+py*dy)/len2))
			q := seg.a.q + f*(seg.b.q-seg.a.q)
			if float32(q) <= r.depth[y*stride+x] {
				continue
			}
			fresh := seg.from + f*(seg.to-seg.from)
			radius := width * (.28 + .72*fresh)
			ex, ey := px-f*dx, py-f*dy
			coverage := max(0, min(1, radius+.5-math.Sqrt(ex*ex+ey*ey)))
			alpha := uint8(255 * coverage * (.20 + .72*fresh))
			k := (y-bounds.Min.Y)*bounds.Dx() + x - bounds.Min.X
			r.trailCoverage[k] = max(r.trailCoverage[k], alpha)
		}
	}
}
