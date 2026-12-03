package scene3d

import (
	"fmt"
	"math"
)

// Segment is a finite edge in one coordinate system.
type Segment struct{ Start, End Vec }

// Point returns a position on the edge, with zero at Start and one at End.
func (s Segment) Point(fraction float64) (Vec, error) {
	if !s.Start.valid() || !s.End.valid() || !(fraction >= 0 && fraction <= 1) {
		return Vec{}, fmt.Errorf("use finite endpoints and a fraction from zero to one")
	}
	p := pathLerp(s.Start, s.End, fraction)
	if !p.valid() {
		return Vec{}, fmt.Errorf("interpolated point exceeds the renderer's coordinate range")
	}
	return p, nil
}

// Intersection finds the unique point common to both closed edges. Computing
// in a plane gives candidate parameters. All three axes must then agree.
func (s Segment) Intersection(other Segment) (Vec, error) {
	if !s.Start.valid() || !s.End.valid() || !other.Start.valid() || !other.End.valid() {
		return Vec{}, fmt.Errorf("edge endpoints must be finite")
	}
	u, v := s.End.sub(s.Start), other.End.sub(other.Start)
	if u == (Vec{}) || v == (Vec{}) {
		return Vec{}, fmt.Errorf("each edge needs two distinct endpoints")
	}
	w := other.Start.sub(s.Start)
	n := segmentCross(u, v)
	if n == (Vec{}) {
		// Project collinear intervals onto their best-conditioned axis.
		axis := dominantAxis(u)
		axisU := dimension(u, axis)
		start := dimension(w, axis) / axisU
		if !sameSegmentPoint(u.mul(start), w, Vec{}) {
			return Vec{}, fmt.Errorf("parallel edges have no intersection")
		}
		end := dimension(other.End.sub(s.Start), axis) / axisU
		low, high := max(0, min(start, end)), min(1, max(start, end))
		switch {
		case low > high:
			return Vec{}, fmt.Errorf("collinear edges are disjoint")
		case low < high:
			return Vec{}, fmt.Errorf("collinear edges overlap across more than one point")
		}
		return s.Point(low)
	}
	axis := dominantAxis(n)
	det := dimension(n, axis)
	t := dimension(segmentCross(w, v), axis) / det
	h := dimension(segmentCross(w, u), axis) / det
	// Permit roundoff at either finite endpoint.
	const slack = 16 * 0x1p-52
	if t < -slack || t > 1+slack || h < -slack || h > 1+slack {
		return Vec{}, fmt.Errorf("intersection falls beyond an edge endpoint")
	}
	t, h = max(0, min(t, 1)), max(0, min(h, 1))
	if !sameSegmentPoint(u.mul(t), w, v.mul(h)) {
		return Vec{}, fmt.Errorf("edges are skew in 3D")
	}
	return s.Point(t)
}

// A compensated difference keeps the dominant projection meaningful even
// when two long, nearly parallel edges cross at a very shallow angle.
func segmentCross(a, b Vec) Vec {
	det := func(a, b, c, d float64) float64 {
		rounded := c * d
		return math.FMA(a, b, -rounded) + math.FMA(-c, d, rounded)
	}
	return Vec{det(a.Y, b.Z, a.Z, b.Y), det(a.Z, b.X, a.X, b.Z), det(a.X, b.Y, a.Y, b.X)}
}

func dominantAxis(p Vec) int {
	if math.Abs(p.X) >= max(math.Abs(p.Y), math.Abs(p.Z)) {
		return 0
	}
	if math.Abs(p.Y) >= math.Abs(p.Z) {
		return 1
	}
	return 2
}

func dimension(p Vec, axis int) float64 {
	switch axis {
	case 0:
		return p.X
	case 1:
		return p.Y
	default:
		return p.Z
	}
}

// Compare p with origin + offset in translated coordinates. Scale tolerance
// by the terms actually added on each axis. A long edge in XY cannot hide a
// gap in Z, and an enormous far endpoint cannot hide a gap near the start.
func sameSegmentPoint(p, origin, offset Vec) bool {
	const roundoff = 64 * 0x1p-52
	for axis := 0; axis < 3; axis++ {
		got := dimension(p, axis)
		a, b := dimension(origin, axis), dimension(offset, axis)
		if math.Abs(got-(a+b)) > roundoff*(math.Abs(got)+math.Abs(a)+math.Abs(b)) {
			return false
		}
	}
	return true
}
