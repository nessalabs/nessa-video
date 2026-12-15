package scene3d

// CameraFollow tracks one rigid reference within the named group. Camera
// positions are offsets from its initial bounds centre, translated by the
// reference displacement. Articulated hands and feet cannot shift framing.
type CameraFollow struct {
	Object int
	Center Vec
}

func (w *World) CameraAt(t float64) Camera {
	c := w.Camera
	prev := 0.
	for _, k := range w.CameraKeys {
		if t < k.Seconds {
			u := (t - prev) / (k.Seconds - prev)
			c.Eye = c.Eye.add(k.Eye.sub(c.Eye).mul(u))
			c.Target = c.Target.add(k.Target.sub(c.Target).mul(u))
			break
		}
		prev, c.Eye, c.Target = k.Seconds, k.Eye, k.Target
	}
	c = c.At(t)
	if f := w.Follow; f != nil && f.Object >= 0 && f.Object < len(w.Objects) {
		o := &w.Objects[f.Object]
		start, _ := o.pose(0, w.Gravity)
		now, _ := o.pose(t, w.Gravity)
		offset := f.Center.add(now.sub(start))
		c.Eye = c.Eye.add(offset)
		c.Target = c.Target.add(offset)
	}
	return c
}

// ValidCameraSegment rejects paths where the eye passes through its target.
func ValidCameraSegment(a, b CameraKey) bool {
	if !representable(b.Seconds) || b.Seconds <= a.Seconds || !b.Eye.valid() || !b.Target.valid() {
		return false
	}
	x := a.Target.sub(a.Eye)
	d := b.Target.sub(b.Eye).sub(x)
	if dd := d.dot(d); dd > 0 {
		x = x.add(d.mul(max(0., min(1., -x.dot(d)/dd))))
	}
	return x.dot(x) > 1e-16
}
