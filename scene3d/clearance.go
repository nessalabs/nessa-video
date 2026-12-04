package scene3d

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// SurfaceClearance measures the minimum unsigned distance between the triangle
// surfaces of two placements. PointA and PointB are world coordinates in metres.
type SurfaceClearance struct {
	Gap    float64    `json:"gap_m"`
	PointA [3]float64 `json:"point_a_m"`
	PointB [3]float64 `json:"point_b_m"`
}

// ClearanceQuery reuses its triangle hierarchies and world-space vertices
// across output frames. Create one per world and pair of component selectors.
type ClearanceQuery struct {
	world *World
	a, b  []surfaceInstance
	last  SurfaceClearance
}

func (w *World) NewClearanceQuery(a, b string) (*ClearanceQuery, error) {
	if err := w.validate(); err != nil {
		return nil, err
	}
	selectOne := func(selector string) (ComponentRange, error) {
		parts, err := w.SelectComponents(selector)
		if err != nil {
			return ComponentRange{}, err
		}
		if len(parts) != 1 {
			return ComponentRange{}, fmt.Errorf("%q matches %d components; use --focus to find a unique 3d/... instance path", selector, len(parts))
		}
		return parts[0], nil
	}
	x, err := selectOne(a)
	if err != nil {
		return nil, err
	}
	y, err := selectOne(b)
	if err != nil {
		return nil, err
	}
	if x.First < y.First+y.Count && y.First < x.First+x.Count {
		return nil, fmt.Errorf("%s and %s share draw objects; select two disjoint components", x.ID, y.ID)
	}
	load := func(r ComponentRange) ([]surfaceInstance, error) {
		var out []surfaceInstance
		for i := r.First; i < r.First+r.Count; i++ {
			o := &w.Objects[i]
			if len(o.Mesh.faces) != 0 {
				out = append(out, surfaceInstance{o: o})
			}
		}
		if len(out) == 0 {
			return nil, fmt.Errorf("%s has no mesh faces", r.ID)
		}
		return out, nil
	}
	q := &ClearanceQuery{world: w}
	if q.a, err = load(x); err != nil {
		return nil, err
	}
	if q.b, err = load(y); err != nil {
		return nil, err
	}
	return q, nil
}

func (q *ClearanceQuery) At(seconds float64) (SurfaceClearance, error) {
	if !representable(seconds) || seconds < 0 {
		return SurfaceClearance{}, fmt.Errorf("clearance needs a finite nonnegative time")
	}
	t := q.world.PoseTime(seconds)
	changed := false
	for _, group := range [][]surfaceInstance{q.a, q.b} {
		for i := range group {
			if group[i].update(t, q.world.Gravity) {
				changed = true
			}
		}
	}
	if !changed {
		return q.last, nil
	}
	best := surfaceWitness{dist2: math.Inf(1)}
	for i := range q.a {
		for j := range q.b {
			closestNodes(&best, q.a[i].root, q.b[j].root)
			if best.dist2 == 0 {
				break
			}
		}
		if best.dist2 == 0 {
			break
		}
	}
	q.last = SurfaceClearance{math.Sqrt(best.dist2), filmXYZ(best.a), filmXYZ(best.b)}
	return q.last, nil
}

type surfaceInstance struct {
	o      *Object
	at     Vec
	axes   basis
	points []Vec
	root   *surfaceNode
}

func (s *surfaceInstance) update(t, gravity float64) bool {
	at, rot := s.o.pose(t, gravity)
	axes := basis{rot.x.mul(s.o.Scale.X), rot.y.mul(s.o.Scale.Y), rot.z.mul(s.o.Scale.Z)}
	if s.root != nil && at == s.at && axes == s.axes {
		return false
	}
	s.at, s.axes = at, axes
	if s.points == nil {
		s.points = make([]Vec, len(s.o.Mesh.vertices))
	}
	for i, v := range s.o.Mesh.vertices {
		s.points[i] = axes.apply(v.Position).add(at)
	}
	if s.root == nil {
		s.root = buildSurfaceTree(s, slices.Clone(s.o.Mesh.faces))
	} else {
		s.root.refit()
	}
	return true
}

type surfaceNode struct {
	instance    *surfaceInstance
	faces       []face
	bounds      box3
	left, right *surfaceNode
}

func (s *surfaceNode) triangle(f face) surfaceTriangle {
	p := s.instance.points
	return surfaceTriangle{p[f[0]], p[f[1]], p[f[2]]}
}

func mergeSurfaceBoxes(a, b box3) box3 {
	return box3{Vec{min(a.min.X, b.min.X), min(a.min.Y, b.min.Y), min(a.min.Z, b.min.Z)}, Vec{max(a.max.X, b.max.X), max(a.max.Y, b.max.Y), max(a.max.Z, b.max.Z)}}
}

func (n *surfaceNode) refit() box3 {
	if n.left != nil {
		n.bounds = mergeSurfaceBoxes(n.left.refit(), n.right.refit())
	} else {
		first := n.instance.points[n.faces[0][0]]
		box := box3{first, first}
		for _, f := range n.faces {
			for _, p := range n.triangle(f) {
				box = mergeSurfaceBoxes(box, box3{p, p})
			}
		}
		n.bounds = box
	}
	return n.bounds
}

func buildSurfaceTree(obj *surfaceInstance, faces []face) *surfaceNode {
	n := &surfaceNode{instance: obj, faces: faces}
	n.refit()
	if len(faces) > 6 {
		axis := dominantAxis(n.bounds.max.sub(n.bounds.min))
		center := func(f face) float64 {
			v := n.triangle(f)
			return dimension(v[0], axis) + dimension(v[1], axis) + dimension(v[2], axis)
		}
		slices.SortFunc(faces, func(a, b face) int { return cmp.Compare(center(a), center(b)) })
		mid := len(faces) / 2
		n.left = buildSurfaceTree(obj, faces[:mid])
		n.right = buildSurfaceTree(obj, faces[mid:])
	}
	return n
}

func closestNodes(best *surfaceWitness, a, b *surfaceNode) {
	if boxDistance2(a.bounds, b.bounds) >= best.dist2 {
		return
	}
	if a.left == nil && b.left == nil {
		for _, fa := range a.faces {
			for _, fb := range b.faces {
				best.triangles(a.triangle(fa), b.triangle(fb))
				if best.dist2 == 0 {
					return
				}
			}
		}
		return
	}
	// Descend the larger remaining subtree. Visit the nearer child first
	// so its witness can eliminate more distant candidates.
	if a.left != nil && (b.left == nil || len(a.faces) >= len(b.faces)) {
		near, far := a.left, a.right
		if boxDistance2(near.bounds, b.bounds) > boxDistance2(far.bounds, b.bounds) {
			near, far = far, near
		}
		closestNodes(best, near, b)
		closestNodes(best, far, b)
	} else {
		near, far := b.left, b.right
		if boxDistance2(a.bounds, near.bounds) > boxDistance2(a.bounds, far.bounds) {
			near, far = far, near
		}
		closestNodes(best, a, near)
		closestNodes(best, a, far)
	}
}
