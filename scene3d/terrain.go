package scene3d

import (
	"fmt"
	"math"
)

type TerrainInfo struct {
	Route, Vista               []Vec
	Length, Width, Grade       float64
	Requested, Trees, Lanterns int
	RouteBlocker, VistaBlocker string
}

// A hierarchy over consecutive samples prunes long stretches of road at once.
type trailBounds struct {
	lo, hi      Vec
	left, right *trailBounds
	n           int
}

func trailBoundsFor(v []Vec, n int) *trailBounds {
	if len(v) < 2 {
		return nil
	}
	h := &trailBounds{lo: v[0], hi: v[0], n: n}
	for _, p := range v[1:] {
		h.lo = Vec{min(h.lo.X, p.X), min(h.lo.Y, p.Y), min(h.lo.Z, p.Z)}
		h.hi = Vec{max(h.hi.X, p.X), max(h.hi.Y, p.Y), max(h.hi.Z, p.Z)}
	}
	if len(v) > 2 {
		m := len(v) / 2
		h.left = trailBoundsFor(v[:m+1], n)
		h.right = trailBoundsFor(v[m:], n+m)
	}
	return h
}
func (h *trailBounds) hit(v []Vec, a, b, c Vec, low, high float64) int {
	pad := 0.0
	if high > 0 {
		pad = .3
	}
	if h == nil || min(a.X, b.X, c.X) > h.hi.X+pad || max(a.X, b.X, c.X) < h.lo.X-pad || min(a.Z, b.Z, c.Z) > h.hi.Z+pad || max(a.Z, b.Z, c.Z) < h.lo.Z-pad || min(a.Y, b.Y, c.Y) > h.hi.Y+high || max(a.Y, b.Y, c.Y) < h.lo.Y+low {
		return -1
	}
	if h.left != nil {
		if i := h.left.hit(v, a, b, c, low, high); i >= 0 {
			return i
		}
		return h.right.hit(v, a, b, c, low, high)
	}
	d := v[h.n+1].sub(v[h.n])
	if high > 0 {
		center := v[h.n].add(Vec{Y: (low + high) / 2})
		if sweepBox(a.sub(center), b.sub(center), c.sub(center), d, Vec{pad, (high - low) / 2, pad}) {
			return h.n
		}
		return -1
	}
	e, f := b.sub(a), c.sub(a)
	p := d.cross(f)
	det := p.dot(e)
	if math.Abs(det) < 1e-12 {
		return -1
	}
	s := v[h.n].sub(a)
	u := s.dot(p) / det
	q := s.cross(e)
	w := d.dot(q) / det
	t := q.dot(f) / det
	if u >= 0 && w >= 0 && u+w <= 1 && t >= 0 && t < 1-1e-8 {
		return h.n
	}
	return -1
}

// Intersect the overlap time intervals on all triangle/box separating axes.
func sweepBox(a, b, c, travel, half Vec) bool {
	enter, leave := 0., 1.
	test := func(axis Vec) bool {
		x, y, z := a.dot(axis), b.dot(axis), c.dot(axis)
		radius := math.Abs(axis.X)*half.X + math.Abs(axis.Y)*half.Y + math.Abs(axis.Z)*half.Z
		lo, hi := min(x, y, z)-radius, max(x, y, z)+radius
		speed := travel.dot(axis)
		if speed == 0 {
			return lo <= 0 && hi >= 0
		}
		t, u := lo/speed, hi/speed
		enter = max(enter, min(t, u))
		leave = min(leave, max(t, u))
		return enter <= leave
	}
	if !test(b.sub(a).cross(c.sub(a))) {
		return false
	}
	for _, axis := range [...]Vec{{X: 1}, {Y: 1}, {Z: 1}} {
		if !test(axis) || !test(axis.cross(b.sub(a))) || !test(axis.cross(c.sub(b))) || !test(axis.cross(a.sub(c))) {
			return false
		}
	}
	return true
}

func terrainTransform(o *Object, t, g float64) func(Vec) Vec {
	at, b := o.pose(t, g)
	return func(v Vec) Vec { return at.add(b.apply(Vec{v.X * o.Scale.X, v.Y * o.Scale.Y, v.Z * o.Scale.Z})) }
}

// ReviewTerrain sweeps an upright 60 cm wide body with step clearance
// along the route and checks the sightline at the selected snapshot.
func (w *World) ReviewTerrain(seconds float64) []TerrainInfo {
	t := w.PoseTime(seconds)
	var out []TerrainInfo
	for i := range w.Objects {
		o := &w.Objects[i]
		if o.Terrain == nil || o.hidden(t) {
			continue
		}
		info := *o.Terrain
		transform := terrainTransform(o, t, w.Gravity)
		points := func(v []Vec) []Vec {
			r := make([]Vec, len(v))
			for j, p := range v {
				r[j] = transform(p)
			}
			return r
		}
		info.Route, info.Vista = points(info.Route), points(info.Vista)
		s := transform(Vec{X: 1}).sub(transform(Vec{}))
		scale := math.Sqrt(s.dot(s))
		info.Length *= scale
		info.Width *= scale
		road, view := trailBoundsFor(info.Route, 0), trailBoundsFor(info.Vista, 0)
		var verts []Vec
		for j := range w.Objects {
			if road == nil && view == nil {
				break
			}
			obj := &w.Objects[j]
			if obj.hidden(t) {
				continue
			}
			world := terrainTransform(obj, t, w.Gravity)
			verts = verts[:0]
			for _, v := range obj.Mesh.vertices {
				verts = append(verts, world(v.Position))
			}
			for _, face := range obj.Mesh.faces {
				a, b, c := verts[face[0]], verts[face[1]], verts[face[2]]
				if road != nil {
					if n := road.hit(info.Route, a, b, c, .18, 1.85); n >= 0 {
						info.RouteBlocker = fmt.Sprintf("road near sample %d intersects object %d %s (line %d)", n, j, obj.Inspect, obj.SourceLine)
						road = nil
					}
				}
				if view != nil && view.hit(info.Vista, a, b, c, 0, 0) >= 0 {
					info.VistaBlocker = fmt.Sprintf("vista intersects object %d %s (line %d)", j, obj.Inspect, obj.SourceLine)
					view = nil
				}
			}
		}
		out = append(out, info)
	}
	return out
}
