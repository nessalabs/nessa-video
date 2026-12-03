package scene3d

import (
	"fmt"
	"math"
)

// Placement is a static coordinate frame outside an object's local motion.
// A uniform scale and an orthogonal basis preserve surface normal directions.
type Placement struct {
	origin Vec
	axes   basis
	scale  float64
}

// NewPlacement creates a frame that first scales and mirrors local coordinates,
// then rotates and translates. The optional mirror axis is "x", "y" or "z".
func NewPlacement(at, rotate Vec, scale float64, mirror string) (*Placement, error) {
	if !at.valid() || !rotate.valid() || !representable(scale) || scale <= 0 {
		return nil, fmt.Errorf("placement needs finite transforms and positive uniform scale")
	}
	axes := rotation(rotate)
	switch mirror {
	case "":
	case "x":
		axes.x = axes.x.mul(-1)
	case "y":
		axes.y = axes.y.mul(-1)
	case "z":
		axes.z = axes.z.mul(-1)
	default:
		return nil, fmt.Errorf("mirror axis must be x, y or z")
	}
	return &Placement{at, axes, scale}, nil
}

func (a basis) compose(b basis) basis {
	return basis{a.apply(b.x), a.apply(b.y), a.apply(b.z)}
}

// Apply places a copy of an object in this frame. Nested frames compose
// around the local origin. Meshes stay shared and animations keep their timing.
func (p *Placement) Apply(o Object) (Object, error) {
	if p == nil || p.scale <= 0 {
		return Object{}, fmt.Errorf("placement needs a positive scale")
	}
	o.Scale = o.Scale.mul(p.scale)
	if inner := o.placement; inner != nil {
		p = &Placement{
			origin: p.origin.add(p.axes.apply(inner.origin.mul(p.scale))),
			axes:   p.axes.compose(inner.axes),
			scale:  p.scale * inner.scale,
		}
	}
	// Matrix multiplication can leave components below the float32 minimum
	// around a right angle. Rounding such a displacement to zero is harmless.
	inRange := func(v Vec) bool {
		return math.Abs(v.X) <= math.MaxFloat32 && math.Abs(v.Y) <= math.MaxFloat32 && math.Abs(v.Z) <= math.MaxFloat32
	}
	if !inRange(p.origin) || !representable(p.scale) || !o.Scale.valid() ||
		!inRange(p.origin.add(p.axes.apply(o.At.mul(p.scale)))) {
		return Object{}, fmt.Errorf("composed placement exceeds the renderer's coordinate range")
	}
	o.placement = p
	return o, nil
}
