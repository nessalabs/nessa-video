package scene3d

import (
	"fmt"
	"math"
)

// AxisAlignment defines corresponding directions in the child and receiver
// frames. It constrains one axis. Initial roll comes from the authored rotation.
type AxisAlignment struct{ Child, Receiver Vec }

// SnapTo keeps a local point on a named receiver. The receiver carries the point
// and orientation. Its scale moves the socket but does not resize the new part.
func (p *Placement) SnapTo(receiver Object, pin Vec, align *AxisAlignment) (*Placement, error) {
	if p == nil || p.scale <= 0 || !receiver.At.valid() || receiver.swing != nil || receiver.Bounce != 0 || receiver.Spin != (Vec{}) || receiver.Rotate != (Vec{}) {
		return nil, fmt.Errorf("snap needs a named receiver frame and a valid placement")
	}
	target := receiver.At
	if receiver.placement != nil {
		target = Vec{} // evaluated in the receiver's moving frame
	}
	out, err := p.Snap(target, pin)
	if err != nil {
		return nil, err
	}
	if receiver.placement != nil {
		out.receiver = &receiver
	}
	if align != nil {
		if len(p.keys) != 0 {
			return nil, fmt.Errorf("rotation keys would change the aligned direction")
		}
		from, to := p.axes.apply(align.Child), align.Receiver
		if !from.valid() || !to.valid() || from == (Vec{}) || to == (Vec{}) {
			return nil, fmt.Errorf("alignment needs two distinct points in each frame")
		}
		out.axes = shortestRotation(from.unit(), to.unit()).compose(p.axes)
	}
	return out, nil
}

// Rodrigues rotation with a deterministic turn axis for antiparallel vectors.
func shortestRotation(from, to Vec) basis {
	axis := from.cross(to)
	sin, cos := math.Sqrt(axis.dot(axis)), max(-1, min(1, from.dot(to)))
	if sin > 1e-12 {
		axis = axis.mul(1 / sin)
	} else if cos > 0 {
		return rotation(Vec{})
	} else {
		other := Vec{X: 1}
		if math.Abs(from.X) > .8 {
			other = Vec{Y: 1}
		}
		axis, sin, cos = from.cross(other).unit(), 0, -1
	}
	rotate := func(v Vec) Vec {
		return v.mul(cos).add(axis.cross(v).mul(sin)).add(axis.mul(axis.dot(v) * (1 - cos)))
	}
	return basis{rotate(Vec{X: 1}), rotate(Vec{Y: 1}), rotate(Vec{Z: 1})}
}
