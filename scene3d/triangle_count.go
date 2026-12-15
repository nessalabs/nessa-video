package scene3d

// TriangleCount counts one instance before visibility and clipping.
func (o *Object) TriangleCount() int {
	if o.Mesh == nil {
		return 0
	}
	return len(o.Mesh.faces)
}
