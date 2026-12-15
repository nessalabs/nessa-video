package scene3d

import (
	"math"
	"sort"
)

// ContactAudit samples opaque geometry at one instant. Connected bounds
// provide a conservative test for support, not a rigid-body simulation.
type ContactAudit struct {
	Floating      []int
	Intersections [][2]int
	Limited       bool
}

func (w *World) Contacts(seconds float64) ContactAudit {
	var result ContactAudit
	type bound struct {
		lo, hi Vec
		object int
		box    bool
	}
	boxes := make([]bound, 0, len(w.Objects))
	t := w.PoseTime(seconds)
	var projector LayoutProjector
	projector.local = map[*Mesh]box3{}
	for i := range w.Objects {
		o := &w.Objects[i]
		if o.hidden(t) || o.Mesh == nil || len(o.Mesh.faces) == 0 {
			continue
		}
		at, b := o.pose(t, w.Gravity)
		local := projector.localBox(o.Mesh)
		center, half := local.min.add(local.max).mul(.5), local.max.sub(local.min).mul(.5)
		s := o.Scale
		mid := at.add(b.apply(Vec{center.X * s.X, center.Y * s.Y, center.Z * s.Z}))
		extent := func(q, r, u float64) float64 {
			return math.Abs(q)*s.X*half.X + math.Abs(r)*s.Y*half.Y + math.Abs(u)*s.Z*half.Z
		}
		e := Vec{extent(b.x.X, b.y.X, b.z.X), extent(b.x.Y, b.y.Y, b.z.Y), extent(b.x.Z, b.y.Z, b.z.Z)}
		aligned := o.Mesh == Primitive("box")
		for _, a := range []Vec{b.x, b.y, b.z} {
			aligned = aligned && max(math.Abs(a.X), math.Abs(a.Y), math.Abs(a.Z)) > 1-1e-12
		}
		boxes = append(boxes, bound{mid.sub(e), mid.add(e), i, aligned})
	}
	sort.SliceStable(boxes, func(i, j int) bool { return boxes[i].lo.X < boxes[j].lo.X })
	// Join touching bounds to a virtual ground node at y=0.
	roots := make([]int, len(boxes)+1)
	for i := range roots {
		roots[i] = i
	}
	root := func(i int) int {
		for roots[i] != i {
			roots[i] = roots[roots[i]]
			i = roots[i]
		}
		return i
	}
	join := func(i, j int) { a, b := root(i), root(j); roots[max(a, b)] = min(a, b) }
	const eps = .001
	pairs := 0
	for i, a := range boxes {
		if a.lo.Y <= eps {
			join(i+1, 0)
		}
		for j := i + 1; j < len(boxes) && boxes[j].lo.X <= a.hi.X+eps; j++ {
			pairs++
			if pairs > 8_000_000 {
				result.Limited = true
				return result
			}
			b := boxes[j]
			dy := min(a.hi.Y, b.hi.Y) - max(a.lo.Y, b.lo.Y)
			dz := min(a.hi.Z, b.hi.Z) - max(a.lo.Z, b.lo.Z)
			if dy < -eps || dz < -eps {
				continue
			}
			join(i+1, j+1)
			if !a.box || !b.box || len(result.Intersections) >= 6 {
				continue
			}
			dx := min(a.hi.X, b.hi.X) - b.lo.X
			volume := func(c bound) float64 { v := c.hi.sub(c.lo); return v.X * v.Y * v.Z }
			if min(dx, dy, dz) > .002 && dx*dy*dz > .6*min(volume(a), volume(b)) {
				result.Intersections = append(result.Intersections, [2]int{a.object, b.object})
			}
		}
	}
	for i, b := range boxes {
		if root(i+1) == i+1 && len(result.Floating) < 6 {
			result.Floating = append(result.Floating, b.object)
		}
	}
	return result
}
