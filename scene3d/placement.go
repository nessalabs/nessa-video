package scene3d

import (
	"fmt"
	"image/color"
	"math"
	"sort"
)

// Placement composes an instance frame and optional pose track outside an object's local motion.
// A uniform scale and an orthogonal basis preserve surface normal directions.
type Placement struct {
	origin  Vec
	axes    basis
	scale   float64
	keys    []PoseKey
	channel string
	inner   *Placement
}

// PoseKey is a rigid transform in the instance's local axes at a scene time.
// Ease and Hop shape the move that arrives at this key from the one before.
// Scale (when > 0) applies a uniform scale multiplier (0 means 1.0).
// Color (when non-nil) overrides or transitions from the object's base color.
// Hidden holds from this key until the next one.
type PoseKey struct {
	Seconds    float64
	At, Rotate Vec
	Scale      float64
	Color      *color.RGBA
	Ease       Ease
	Hop        float64
	Hidden     bool
	LocalRoll  bool // Apply roll around the local +Z axis before pitch and yaw (YXZ).
}

type Ease uint8

const (
	EaseLinear Ease = iota
	EaseIn
	EaseOut
	EaseInOut
)

func (e Ease) apply(x float64) float64 {
	switch e {
	case EaseIn:
		return x * x * x
	case EaseOut:
		return 1 - (1-x)*(1-x)*(1-x)
	case EaseInOut:
		return x * x * (3 - 2*x)
	}
	return x
}

func keyScale(k PoseKey) float64 {
	if k.Scale > 0 {
		return k.Scale
	}
	return 1
}

func keyColor(k PoseKey, base color.RGBA) color.RGBA {
	if k.Color != nil {
		return *k.Color
	}
	return base
}

func lerpColor(a, b color.RGBA, t float64) color.RGBA {
	lerp := func(x, y uint8) uint8 {
		v := math.Round(float64(x) + (float64(y)-float64(x))*t)
		return uint8(min(255, max(0, v)))
	}
	return color.RGBA{lerp(a.R, b.R), lerp(a.G, b.G), lerp(a.B, b.B), lerp(a.A, b.A)}
}

// WithPoses adds a local track to this instance. Translation, unwrapped Euler
// angles, uniform scale and color follow each key's ease, and a hop lifts local
// Y on a parabola that peaks halfway through the move. The first and last poses
// are held.
func (p *Placement) WithPoses(keys []PoseKey) (*Placement, error) {
	if p == nil || len(keys) == 0 {
		return nil, fmt.Errorf("pose track needs a placement and at least one key")
	}
	cloned := make([]PoseKey, len(keys))
	for i, k := range keys {
		if !(k.Seconds >= 0) || !representable(k.Seconds) || !k.At.valid() || !k.Rotate.valid() ||
			k.Scale < 0 || !representable(k.Scale) || k.Ease > EaseInOut || !representable(k.Hop) ||
			(i > 0 && k.Seconds <= keys[i-1].Seconds) {
			return nil, fmt.Errorf("pose keys need finite transforms, nonnegative scale and increasing nonnegative times")
		}
		cloned[i] = k
		if k.Color != nil {
			c := *k.Color
			cloned[i].Color = &c
		}
	}
	copy := *p
	copy.keys = cloned
	return &copy, nil
}

func (p *Placement) pose(t float64, at Vec, orient basis) (Vec, basis) {
	if p.inner != nil {
		at, orient = p.inner.pose(t, at, orient)
	}
	if keys := p.keys; len(keys) != 0 {
		i := sort.Search(len(keys), func(i int) bool { return keys[i].Seconds >= t })
		key := keys[min(i, len(keys)-1)]
		s := keyScale(key)
		if i > 0 && i < len(keys) {
			prev := keys[i-1]
			linear := (t - prev.Seconds) / (key.Seconds - prev.Seconds)
			mix := key.Ease.apply(linear)
			key.At = prev.At.add(key.At.sub(prev.At).mul(mix))
			key.At.Y += 4 * key.Hop * linear * (1 - linear)
			key.Rotate = prev.Rotate.add(key.Rotate.sub(prev.Rotate).mul(mix))
			ps := keyScale(prev)
			s = ps + (s-ps)*mix
		}
		var r basis
		if key.LocalRoll {
			r = rotation(Vec{X: key.Rotate.X, Y: key.Rotate.Y}).compose(rotation(Vec{Z: key.Rotate.Z}))
		} else {
			r = rotation(key.Rotate)
		}
		at, orient = key.At.add(r.apply(at.mul(s))), r.compose(orient)
	}
	return p.origin.add(p.axes.apply(at.mul(p.scale))), p.axes.compose(orient)
}

func (p *Placement) scaleAt(t float64) float64 {
	if p == nil {
		return 1
	}
	s := 1.0
	if p.inner != nil {
		s = p.inner.scaleAt(t)
	}
	if keys := p.keys; len(keys) != 0 {
		i := sort.Search(len(keys), func(i int) bool { return keys[i].Seconds >= t })
		key := keys[min(i, len(keys)-1)]
		ks := keyScale(key)
		if i > 0 && i < len(keys) {
			prev := keys[i-1]
			linear := (t - prev.Seconds) / (key.Seconds - prev.Seconds)
			mix := key.Ease.apply(linear)
			ps := keyScale(prev)
			ks = ps + (ks-ps)*mix
		}
		s *= ks
	}
	return s
}

func (p *Placement) colorAt(t float64, base color.RGBA) color.RGBA {
	if p == nil {
		return base
	}
	if p.inner != nil {
		base = p.inner.colorAt(t, base)
	}
	if keys := p.keys; len(keys) != 0 {
		i := sort.Search(len(keys), func(i int) bool { return keys[i].Seconds >= t })
		key := keys[min(i, len(keys)-1)]
		col := keyColor(key, base)
		if i > 0 && i < len(keys) {
			prev := keys[i-1]
			linear := (t - prev.Seconds) / (key.Seconds - prev.Seconds)
			mix := key.Ease.apply(linear)
			col = lerpColor(keyColor(prev, base), col, mix)
		}
		return col
	}
	return base
}

func (p *Placement) hidden(t float64) bool {
	if p.inner != nil && p.inner.hidden(t) {
		return true
	}
	keys := p.keys
	if len(keys) == 0 {
		return false
	}
	i := sort.Search(len(keys), func(i int) bool { return keys[i].Seconds > t })
	return keys[max(i-1, 0)].Hidden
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

// Joint binds the geometry of a part to a limb. A nil pivot requests a
// single pivot inferred from the whole limb when the enclosing motion compiles.
type Joint struct {
	Role  string
	Pivot *Vec
}

// PlaceJoint moves a local joint to the parent's bind pose. Cached parts
// can share the input, so each transformed pivot has its own value.
func (p *Placement) PlaceJoint(j *Joint) (*Joint, error) {
	if j == nil || j.Pivot == nil {
		return j, nil
	}
	v, _ := p.pose(0, *j.Pivot, basis{})
	if !v.valid() {
		return nil, fmt.Errorf("joint %s has an out-of-range pivot", j.Role)
	}
	return &Joint{Role: j.Role, Pivot: &v}, nil
}

// Apply places a copy of an object in this frame. Nested frames compose
// around the local origin. Meshes stay shared and animations keep their timing.
func (p *Placement) Apply(o Object) (Object, error) {
	if p == nil || p.scale <= 0 {
		return Object{}, fmt.Errorf("placement needs a positive scale")
	}
	joint, err := p.PlaceJoint(o.Joint)
	if err != nil {
		return Object{}, err
	}
	o.Joint = joint
	o.Scale = o.Scale.mul(p.scale)
	if inner := o.placement; inner != nil && len(p.keys) != 0 {
		// The outer track rotates and translates the already placed child.
		copy := *p
		copy.inner = inner
		p = &copy
	} else if inner != nil {
		p = &Placement{
			origin:  p.origin.add(p.axes.apply(inner.origin.mul(p.scale))),
			axes:    p.axes.compose(inner.axes),
			scale:   p.scale * inner.scale,
			keys:    inner.keys,
			channel: inner.channel,
			inner:   inner.inner,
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
