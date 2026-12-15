package scene3d

import (
	"cmp"
	"math"
	"slices"
)

// SurfaceConflict identifies coincident, same-facing box faces. Internal contacts
// between opposite normals are intentional. Occlusion is not inferred.
type SurfaceConflict struct {
	A, B           int
	LabelA, LabelB string
	Axis           string
	Plane, Area    float64
}
type boxFace struct {
	plane, u, v, endU, endV float64
	index                   int
}

// SurfaceConflicts scans differently coloured axis-aligned boxes at one pose.
// A positive limit stops the scan early. Results show upward faces first,
// with larger overlaps first within each direction.
func (w *World) SurfaceConflicts(seconds float64, limit int) []SurfaceConflict {
	t := w.PoseTime(seconds)
	var groups [6][]boxFace
	box := Primitive("box")
	for i := range w.Objects {
		o := &w.Objects[i]
		if o.Mesh != box || o.hidden(t) {
			continue
		}
		p, r := o.pose(t, w.Gravity)
		var ext [3]float64
		aligned := true
		for _, a := range []Vec{r.x.mul(o.Scale.X), r.y.mul(o.Scale.Y), r.z.mul(o.Scale.Z)} {
			n := 0
			for j, d := range []float64{a.X, a.Y, a.Z} {
				if math.Abs(d) > 1e-8 {
					n++
					ext[j] = math.Abs(d) / 2
				}
			}
			if n != 1 {
				aligned = false
				break
			}
		}
		if !aligned {
			continue
		}
		c := [3]float64{p.X, p.Y, p.Z}
		for axis := range 3 {
			u, v := (axis+1)%3, (axis+2)%3
			for side := range 2 {
				k := axis*2 + side
				groups[k] = append(groups[k], boxFace{c[axis] + float64(2*side-1)*ext[axis], c[u] - ext[u], c[v] - ext[v], c[u] + ext[u], c[v] + ext[v], i})
			}
		}
	}
	hits := []SurfaceConflict{}

	var bounds []faceBounds
	for _, k := range []int{3, 2, 0, 1, 4, 5} {
		start := len(hits)
		axis := [...]string{"-X", "+X", "-Y", "+Y", "-Z", "+Z"}[k]
		g := groups[k]
		slices.SortFunc(g, func(a, b boxFace) int { return cmp.Compare(a.plane, b.plane) })
		// Only split at gaps larger than the tolerance. A chain of almost
		// coincident planes may contain both matching and nonmatching pairs.
		for len(g) > 0 {
			n := 1
			for n < len(g) && g[n].plane-g[n-1].plane <= faceEps {
				n++
			}
			run := g[:n]
			g = g[n:]
			if n < 2 {
				continue
			}
			if n > faceLeaf {
				// Heap indexing needs fewer than four slots per full leaf.
				size := 4 * (n/faceLeaf + 1)
				if len(bounds) < size {
					bounds = make([]faceBounds, size)
				}
				buildFaceTree(run, bounds, 1)
			}
			for _, a := range run {
				hits = w.findFacePairs(run, bounds, 1, a, axis, hits, limit)
				if limit > 0 && len(hits) >= limit {
					break
				}
			}
			if limit > 0 && len(hits) >= limit {
				break
			}
		}
		slices.SortStableFunc(hits[start:], func(a, b SurfaceConflict) int { return cmp.Compare(b.Area, a.Area) })
		if limit > 0 && len(hits) >= limit {
			break
		}
	}
	return hits
}

const faceEps = .0001
const faceLeaf = 16

type faceBounds struct{ u, v, endU, endV float64 }

// Bisect the longest dimension, keeping each face in exactly one leaf.
// Branch bounds include the full span of faces crossing the split.
func buildFaceTree(g []boxFace, tree []faceBounds, node int) {
	if len(g) <= faceLeaf {
		return
	}
	a := g[0]
	r := faceBounds{a.u, a.v, a.endU, a.endV}
	for _, b := range g[1:] {
		r.u = min(r.u, b.u)
		r.v = min(r.v, b.v)
		r.endU = max(r.endU, b.endU)
		r.endV = max(r.endV, b.endV)
	}
	tree[node] = r
	if r.endU-r.u >= r.endV-r.v {
		slices.SortFunc(g, func(a, b boxFace) int { return cmp.Compare(a.u+a.endU, b.u+b.endU) })
	} else {
		slices.SortFunc(g, func(a, b boxFace) int { return cmp.Compare(a.v+a.endV, b.v+b.endV) })
	}
	m := len(g) / 2
	buildFaceTree(g[:m], tree, node*2)
	buildFaceTree(g[m:], tree, node*2+1)
}

func (w *World) findFacePairs(g []boxFace, tree []faceBounds, node int, a boxFace, axis string, hits []SurfaceConflict, limit int) []SurfaceConflict {
	if len(g) > faceLeaf {
		r := tree[node]
		if r.endU-a.u <= faceEps || a.endU-r.u <= faceEps || r.endV-a.v <= faceEps || a.endV-r.v <= faceEps {
			return hits
		}
		m := len(g) / 2
		hits = w.findFacePairs(g[:m], tree, node*2, a, axis, hits, limit)
		if limit > 0 && len(hits) >= limit {
			return hits
		}
		return w.findFacePairs(g[m:], tree, node*2+1, a, axis, hits, limit)
	}
	for _, b := range g {
		if b.plane < a.plane || (b.plane == a.plane && b.index <= a.index) || b.plane-a.plane > faceEps {
			continue
		}
		du := min(a.endU, b.endU) - max(a.u, b.u)
		if du <= faceEps {
			continue
		}
		dv := min(a.endV, b.endV) - max(a.v, b.v)
		if dv <= faceEps {
			continue
		}
		x, y := &w.Objects[a.index], &w.Objects[b.index]
		if x.Color == y.Color {
			continue
		}
		hits = append(hits, SurfaceConflict{a.index, b.index, x.Inspect, y.Inspect, axis, a.plane, du * dv})
		if limit > 0 && len(hits) >= limit {
			return hits
		}
	}
	return hits
}
