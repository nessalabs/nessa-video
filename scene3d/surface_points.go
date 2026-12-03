package scene3d

import (
	"fmt"
	"math"
	"slices"
)

// A fixed surface point is evaluated in the coordinate system enclosing the
// declaration. A surrounding animated part then moves its mesh and pin together.
func (o Object) surfacePoint(local Vec) (Vec, error) {
	if o.placement != nil || o.swing != nil || o.Spin != (Vec{}) || o.Bounce != 0 {
		return Vec{}, fmt.Errorf("a fixed landmark needs a static surface; animate the enclosing part to move both together")
	}
	if !o.At.valid() || !o.Rotate.valid() || !o.Scale.valid() || o.Scale.X <= 0 || o.Scale.Y <= 0 || o.Scale.Z <= 0 {
		return Vec{}, fmt.Errorf("surface needs a finite transform and positive scale")
	}
	r := rotation(o.Rotate)
	m := basis{r.x.mul(o.Scale.X), r.y.mul(o.Scale.Y), r.z.mul(o.Scale.Z)}
	point := m.apply(local).add(o.At)
	if !point.valid() {
		return Vec{}, fmt.Errorf("surface point exceeds the renderer's coordinate range")
	}
	return point, nil
}

func unitInterval(x float64) bool { return x >= 0 && x <= 1 }

// BoundsPoint interpolates the shape's local, axis-aligned mesh extents before
// applying its common transform. Surfaces can be material partitions of one
// imported mesh or loft. Vertices outside the rendered triangle set are ignored.
func BoundsPoint(surfaces []Object, uvw Vec) (Vec, error) {
	if !unitInterval(uvw.X) || !unitInterval(uvw.Y) || !unitInterval(uvw.Z) {
		return Vec{}, fmt.Errorf("bounds coordinates must each lie between 0 and 1")
	}
	if len(surfaces) == 0 {
		return Vec{}, fmt.Errorf("bounds need at least one surface")
	}
	first := surfaces[0]
	var low, high Vec
	for i, o := range surfaces {
		m := o.Mesh
		if m == nil || len(m.faces) == 0 {
			return Vec{}, fmt.Errorf("surface %d has no triangles", i+1)
		}
		if o.At != first.At || o.Rotate != first.Rotate || o.Scale != first.Scale || o.placement != first.placement || o.Spin != first.Spin || o.Bounce != first.Bounce || o.swing != first.swing {
			return Vec{}, fmt.Errorf("bounds surfaces must belong to the same shape frame")
		}
		if i == 0 {
			low = m.vertices[m.faces[0][0]].Position
			high = low
		}
		for _, f := range m.faces {
			for _, j := range f {
				v := m.vertices[j].Position
				low = Vec{min(low.X, v.X), min(low.Y, v.Y), min(low.Z, v.Z)}
				high = Vec{max(high.X, v.X), max(high.Y, v.Y), max(high.Z, v.Z)}
			}
		}
	}
	return first.surfacePoint(Vec{low.X + (high.X-low.X)*uvw.X, low.Y + (high.Y-low.Y)*uvw.Y, low.Z + (high.Z-low.Z)*uvw.Z})
}

// VertexPoint selects a one-based vertex in this surface's indexed mesh.
func (o Object) VertexPoint(index int) (Vec, error) {
	if o.Mesh == nil || index < 1 || index > len(o.Mesh.vertices) {
		return Vec{}, fmt.Errorf("vertex %d is outside this surface", index)
	}
	for _, f := range o.Mesh.faces {
		if slices.Contains(f[:], index-1) {
			return o.surfacePoint(o.Mesh.vertices[index-1].Position)
		}
	}
	return Vec{}, fmt.Errorf("vertex %d belongs to no rendered triangle", index)
}

// EdgePoint interpolates from vertex a toward vertex b, using one-based
// indices. Both vertices must be endpoints of an edge of the same triangle.
func (o Object) EdgePoint(a, b int, fraction float64) (Vec, error) {
	if o.Mesh == nil || a < 1 || b < 1 || a > len(o.Mesh.vertices) || b > len(o.Mesh.vertices) || a == b || !unitInterval(fraction) {
		return Vec{}, fmt.Errorf("edge needs two distinct indices on this surface and a fraction between 0 and 1")
	}
	for _, f := range o.Mesh.faces {
		if slices.Contains(f[:], a-1) && slices.Contains(f[:], b-1) {
			u, v := o.Mesh.vertices[a-1].Position, o.Mesh.vertices[b-1].Position
			if u == v {
				return Vec{}, fmt.Errorf("edge %d,%d has zero length", a, b)
			}
			return o.surfacePoint(u.add(v.sub(u).mul(fraction)))
		}
	}
	return Vec{}, fmt.Errorf("vertices %d and %d do not share a triangle edge", a, b)
}

// TrianglePoint weights the triangle's three corners in emitted index order.
// An exact sum of one is accepted to within one part per million, then normalized.
func (o Object) TrianglePoint(index int, weights Vec) (Vec, error) {
	if o.Mesh == nil || index < 1 || index > len(o.Mesh.faces) {
		return Vec{}, fmt.Errorf("triangle %d is outside this surface", index)
	}
	sum := weights.X + weights.Y + weights.Z
	if !unitInterval(weights.X) || !unitInterval(weights.Y) || !unitInterval(weights.Z) || math.Abs(sum-1) > 1e-6 {
		return Vec{}, fmt.Errorf("triangle weights must lie between 0 and 1 and sum to 1")
	}
	f := o.Mesh.faces[index-1]
	u, v, w := o.Mesh.vertices[f[0]].Position, o.Mesh.vertices[f[1]].Position, o.Mesh.vertices[f[2]].Position
	if v.sub(u).cross(w.sub(u)) == (Vec{}) {
		return Vec{}, fmt.Errorf("triangle %d has zero area", index)
	}
	return o.surfacePoint(u.mul(weights.X / sum).add(v.mul(weights.Y / sum)).add(w.mul(weights.Z / sum)))
}
