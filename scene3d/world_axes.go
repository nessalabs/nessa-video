package scene3d

import "math"

// WorldCamera returns the same camera position as Draw, including orbit.
func (w *World) WorldCamera(seconds float64) Camera {
	return w.CameraAt(w.PoseTime(seconds))
}

// WorldFootprint samples a placed object's world bounds and checks the camera
// against the analytic primitive in local space. Custom meshes contribute to
// the plan only, since their bounding boxes need not enclose solid material.
// Pass the result of PoseTime as t. Reuse a projector initialized by Project.
func (p *LayoutProjector) WorldFootprint(o *Object, t, gravity float64, eye Vec) (lo, hi Vec, visible, inside bool) {
	if o.hidden(t) || len(o.Mesh.faces) == 0 {
		return
	}
	if p.local == nil {
		p.local = make(map[*Mesh]box3)
	}
	at, b := o.pose(t, gravity)
	s := o.Scale
	box := p.localBox(o.Mesh)
	center := box.min.add(box.max).mul(.5)
	half := box.max.sub(box.min).mul(.5)
	mid := at.add(b.apply(Vec{center.X * s.X, center.Y * s.Y, center.Z * s.Z}))
	extent := func(x, y, z float64) float64 {
		return math.Abs(x)*s.X*half.X + math.Abs(y)*s.Y*half.Y + math.Abs(z)*s.Z*half.Z
	}
	dx, dz := extent(b.x.X, b.y.X, b.z.X), extent(b.x.Z, b.y.Z, b.z.Z)
	lo, hi = Vec{X: mid.X - dx, Z: mid.Z - dz}, Vec{X: mid.X + dx, Z: mid.Z + dz}
	if eye.X > lo.X && eye.X < hi.X && eye.Z > lo.Z && eye.Z < hi.Z {
		d := eye.sub(at)
		x, y, z := d.dot(b.x)/s.X, d.dot(b.y)/s.Y, d.dot(b.z)/s.Z
		r2 := x*x + z*z
		switch o.Mesh {
		case Primitive("box"):
			inside = max(math.Abs(x), math.Abs(y), math.Abs(z)) < .5
		case Primitive("sphere"):
			inside = r2+y*y < .25
		case Primitive("cylinder"):
			inside = math.Abs(y) < .5 && r2 < .25
		case Primitive("cone"):
			inside = math.Abs(y) < .5 && r2 < .25*(.5-y)*(.5-y)
		case Primitive("ring"):
			inside = math.Hypot(math.Sqrt(r2)-.39, y) < .11
		}
	}
	return lo, hi, true, inside
}
