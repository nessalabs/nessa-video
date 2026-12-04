package scene3d

type surfaceTriangle [3]Vec

// Closest points of two finite segments. The unconstrained solution uses the
// squared cross product to avoid cancellation for nearly parallel directions.
func closestSegments(a, b, c, d Vec) (Vec, Vec) {
	u, v, w := b.sub(a), d.sub(c), a.sub(c)
	uu, vv := u.dot(u), v.dot(v)
	clamp := func(x float64) float64 { return min(1, max(0, x)) }
	if uu == 0 && vv == 0 {
		return a, c
	}
	if uu == 0 {
		return a, c.add(v.mul(clamp(w.dot(v) / vv)))
	}
	if vv == 0 {
		return a.add(u.mul(clamp(-w.dot(u) / uu))), c
	}
	n := u.cross(v)
	s := 0.0
	if largest := dimension(n, dominantAxis(n)); largest != 0 {
		axis := n.mul(1 / largest)
		s = clamp(v.cross(w).dot(axis) / n.dot(axis))
	}
	t := (w.dot(v) + s*u.dot(v)) / vv
	switch {
	case t < 0:
		t, s = 0, clamp(-w.dot(u)/uu)
	case t > 1:
		t, s = 1, clamp(d.sub(a).dot(u)/uu)
	}
	return a.add(u.mul(s)), c.add(v.mul(t))
}

type surfaceWitness struct {
	dist2 float64
	a, b  Vec
}

func (w *surfaceWitness) consider(a, b Vec) {
	d := b.sub(a)
	if d2 := d.dot(d); d2 < w.dist2 {
		*w = surfaceWitness{d2, a, b}
	}
}

// pointInFace assumes the point is on the triangle plane. Winding can be
// either direction because the edge tests all use the face's own normal.
func (f surfaceTriangle) pointInFace(p, n Vec) bool {
	for i, a := range f {
		if f[(i+1)%3].sub(a).cross(p.sub(a)).dot(n) < 0 {
			return false
		}
	}
	return true
}

// The closest pair on two triangles is an edge pair, a vertex and a face,
// or a point where an edge pierces the other face.
func (w *surfaceWitness) triangles(a, b surfaceTriangle) {
	for pass := range 2 {
		f, other := a, b
		if pass == 1 {
			f, other = b, a
		}
		n := f[1].sub(f[0]).cross(f[2].sub(f[0]))
		largest := dimension(n, dominantAxis(n))
		if largest == 0 {
			continue // Collapsed faces are covered by the segment tests below.
		}
		// Keep the normal's largest magnitude at one before squaring it.
		// Multiplying by a positive factor preserves the winding tests.
		n = n.mul(1 / max(largest, -largest))
		n2 := n.dot(n)
		var signed [3]float64
		for i, p := range other {
			signed[i] = p.sub(f[0]).dot(n)
		}
		// A face plane separates many candidate triangles on nested shells
		// even when their axis-aligned bounding boxes nearly touch.
		planeGap := max(min(signed[0], signed[1], signed[2]), -max(signed[0], signed[1], signed[2]))
		if planeGap > 0 && planeGap*planeGap > n2*w.dist2 {
			return
		}
		for i, p := range other {
			d := signed[i]
			end := other[(i+1)%3]
			e := signed[(i+1)%3]
			if (d < 0 && e > 0) || (d > 0 && e < 0) {
				hit := p.add(end.sub(p).mul(d / (d - e)))
				if f.pointInFace(hit, n) {
					*w = surfaceWitness{0, hit, hit}
					return
				}
			}
			projection := p.sub(n.mul(d / n2))
			if f.pointInFace(projection, n) {
				if pass == 0 {
					w.consider(projection, p)
				} else {
					w.consider(p, projection)
				}
				if w.dist2 == 0 {
					return
				}
			}
		}
	}
	for i, p := range a {
		for j, q := range b {
			x, y := closestSegments(p, a[(i+1)%3], q, b[(j+1)%3])
			w.consider(x, y)
			if w.dist2 == 0 {
				return
			}
		}
	}
}

// A lower bound suffices to rule out all triangle pairs in two boxes.
func boxDistance2(a, b box3) float64 {
	gap := func(lo1, hi1, lo2, hi2 float64) float64 {
		return max(0, lo1-hi2, lo2-hi1)
	}
	x := gap(a.min.X, a.max.X, b.min.X, b.max.X)
	y := gap(a.min.Y, a.max.Y, b.min.Y, b.max.Y)
	z := gap(a.min.Z, a.max.Z, b.min.Z, b.max.Z)
	return x*x + y*y + z*z
}
