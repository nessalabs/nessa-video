package scene3d

// StaticBounds returns a conservative world-space bounding sphere for an
// object with a stationary origin. Rotation about that origin is harmless.
func (o Object) StaticBounds() (Vec, float64, bool) {
	if o.Mesh == nil || o.Bounce != 0 || o.swing != nil || (o.placement != nil && (len(o.placement.keys) > 0 || o.placement.inner != nil)) {
		return Vec{}, 0, false
	}
	at, _ := o.pose(0, 0)
	return at, o.Mesh.radius * max(o.Scale.X, o.Scale.Y, o.Scale.Z), true
}
