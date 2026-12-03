package scene3d

import (
	"fmt"
	"math"
	"slices"
	"sort"
)

// Placement composes an instance frame and optional pose track outside an object's local motion.
// A uniform scale and an orthogonal basis preserve surface normal directions.
type Placement struct {
	origin      Vec
	axes        basis
	scale       float64
	keys        []PoseKey
	follow      *pathFollow
	oscillation *Oscillation
	clock       *pathFollow // enclosing walk for a distance-paced oscillation
	receiver    *Object
	pin         *Vec
	inner       *Placement
}

type pathFollow struct {
	path            *Path
	duration, delay float64
	contacts        *transferContacts
	walk            *walkTrack
}

// WithFollow moves the instance origin along a path in its parent's coordinates.
// The object's own scale and rotation affect its geometry, not the path.
func (p *Placement) WithFollow(path *Path, duration, delay float64) (*Placement, error) {
	if path == nil || len(path.stations) < 2 {
		return nil, fmt.Errorf("follow needs a valid path")
	}
	return p.timedFollow(path, duration, delay)
}

// A transfer may fill the route after sampling its two live endpoints.
func (p *Placement) timedFollow(path *Path, duration, delay float64) (*Placement, error) {
	if p == nil || p.scale <= 0 || len(p.keys) > 0 || p.follow != nil || p.pin != nil || p.oscillation != nil || !(duration > 0) || delay < 0 || !representable(duration) || !representable(delay) {
		return nil, fmt.Errorf("follow needs an unused placement, a path, a positive duration and a nonnegative delay")
	}
	copy := *p
	copy.follow = &pathFollow{path: path, duration: duration, delay: delay}
	return &copy, nil
}

// Snap aligns a point in the unplaced child with a point in the parent.
// An authored translation is an additional offset in the parent's coordinates.
func (p *Placement) Snap(target, pin Vec) (*Placement, error) {
	if p == nil || p.inner != nil || p.pin != nil || p.follow != nil || p.oscillation != nil || !target.valid() || !pin.valid() {
		return nil, fmt.Errorf("snap needs finite points and an instance without a path")
	}
	result := *p
	for _, key := range p.keys {
		if key.At != (Vec{}) {
			return nil, fmt.Errorf("snap supports rotation-only pose keys; a translation would detach the pin")
		}
	}
	result.pin = &pin
	result.origin = p.origin.add(target)
	if !result.origin.valid() {
		return nil, fmt.Errorf("snapped placement exceeds the renderer's coordinate range")
	}
	return &result, nil
}

// PoseKey is a rigid transform in the instance's local axes at a scene time.
type PoseKey struct {
	Seconds    float64
	At, Rotate Vec
}

// WithPoses adds a local track to this instance. Translation and unwrapped
// Euler angles interpolate linearly. The first and last poses are held.
func (p *Placement) WithPoses(keys []PoseKey) (*Placement, error) {
	if p == nil || p.follow != nil || p.oscillation != nil || len(keys) == 0 {
		return nil, fmt.Errorf("pose track needs a placement and at least one key")
	}
	for i, k := range keys {
		if p.pin != nil && k.At != (Vec{}) {
			return nil, fmt.Errorf("snap supports rotation-only pose keys; a translation would detach the pin")
		}
		if !(k.Seconds >= 0) || !representable(k.Seconds) || !k.At.valid() || !k.Rotate.valid() || i > 0 && k.Seconds <= keys[i-1].Seconds {
			return nil, fmt.Errorf("pose keys need finite transforms and increasing nonnegative times")
		}
	}
	copy := *p
	copy.keys = slices.Clone(keys)
	return &copy, nil
}

func (p *Placement) pose(t float64, at Vec, orient basis) (Vec, basis) {
	if p.inner != nil {
		at, orient = p.inner.pose(t, at, orient)
	}
	if p.pin != nil {
		at = at.sub(*p.pin)
	}
	if keys := p.keys; len(keys) != 0 {
		i := sort.Search(len(keys), func(i int) bool { return keys[i].Seconds >= t })
		key := keys[min(i, len(keys)-1)]
		if i > 0 && i < len(keys) {
			prev := keys[i-1]
			mix := (t - prev.Seconds) / (key.Seconds - prev.Seconds)
			key.At = prev.At.add(key.At.sub(prev.At).mul(mix))
			key.Rotate = prev.Rotate.add(key.Rotate.sub(prev.Rotate).mul(mix))
		}
		r := rotation(key.Rotate)
		at, orient = key.At.add(r.apply(at)), r.compose(orient)
	}
	if p.oscillation != nil {
		at, orient = p.oscillation.apply(t, at, orient, p.clock)
	}
	at, orient = p.axes.apply(at.mul(p.scale)), p.axes.compose(orient)
	if f := p.follow; f != nil && f.walk != nil {
		position, facing := f.walkFrame(t)
		return p.origin.add(position).add(facing.apply(at)), facing.compose(orient)
	}
	at = p.origin.add(at)
	if receiver := p.receiver; receiver != nil {
		position, frame := receiver.pose(t, 0)
		return position.add(frame.apply(at)), frame.compose(orient)
	}
	if f := p.follow; f != nil {
		at = at.add(f.position(t))
	}
	return at, orient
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
	return &Placement{origin: at, axes: axes, scale: scale}, nil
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
	if p.follow != nil && p.follow.walk != nil && o.placement != nil {
		inner, err := o.placement.bindWalk(p.follow, make(map[*Placement]*Placement))
		if err != nil {
			return Object{}, err
		}
		o.placement = inner
	}
	o.Scale = o.Scale.mul(p.scale)
	if inner := o.placement; inner != nil && (len(p.keys) != 0 || p.oscillation != nil || p.follow != nil || inner.follow != nil || inner.receiver != nil || p.pin != nil) {
		// Preserve each path in its declaring frame, and outer tracks around the child.
		copy := *p
		copy.inner = inner
		p = &copy
	} else if inner != nil {
		p = &Placement{
			origin:      p.origin.add(p.axes.apply(inner.origin.mul(p.scale))),
			axes:        p.axes.compose(inner.axes),
			scale:       p.scale * inner.scale,
			keys:        inner.keys,
			oscillation: inner.oscillation,
			clock:       inner.clock,
			pin:         inner.pin,
			inner:       inner.inner,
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
