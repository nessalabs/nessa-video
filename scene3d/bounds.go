package scene3d

// InitialBounds returns the axis-aligned bounds of the transformed triangles
// at time zero. Hidden geometry still contributes to construction references.
func InitialBounds(objects []Object) (lo, hi Vec, ok bool) {
	for _, o := range objects {
		at, b := o.pose(0, 0)
		for _, face := range o.Mesh.faces {
			for _, index := range face {
				v := o.Mesh.vertices[index].Position
				q := at.add(b.apply(Vec{v.X * o.Scale.X, v.Y * o.Scale.Y, v.Z * o.Scale.Z}))
				if !ok {
					lo, hi, ok = q, q, true
					continue
				}
				lo = Vec{min(lo.X, q.X), min(lo.Y, q.Y), min(lo.Z, q.Z)}
				hi = Vec{max(hi.X, q.X), max(hi.Y, q.Y), max(hi.Z, q.Z)}
			}
		}
	}
	return
}
