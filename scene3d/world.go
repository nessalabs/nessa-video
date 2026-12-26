// Package scene3d renders time-addressable, opaque triangle scenes into Go images.
// Coordinates are right handed, +Y is up, lengths are metres and angles are degrees.
package scene3d

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
)

type Vec struct{ X, Y, Z float64 }

func (a Vec) add(b Vec) Vec     { return Vec{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec) sub(b Vec) Vec     { return Vec{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec) mul(k float64) Vec { return Vec{a.X * k, a.Y * k, a.Z * k} }
func (a Vec) dot(b Vec) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec) cross(b Vec) Vec   { return Vec{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X} }
func (a Vec) unit() Vec {
	if n := math.Sqrt(a.dot(a)); n > 0 {
		return a.mul(1 / n)
	}
	return Vec{}
}

const radians = math.Pi / 180

// A basis stores the columns of a linear transform.
type basis struct{ x, y, z Vec }

func (m basis) apply(p Vec) Vec { return m.x.mul(p.X).add(m.y.mul(p.Y)).add(m.z.mul(p.Z)) }
func rotation(deg Vec) basis {
	sx, cx := math.Sincos(deg.X * radians)
	sy, cy := math.Sincos(deg.Y * radians)
	sz, cz := math.Sincos(deg.Z * radians)
	return basis{Vec{cz * cy, sz * cy, -sy}, Vec{cz*sy*sx - sz*cx, sz*sy*sx + cz*cx, cy * sx}, Vec{cz*sy*cx + sz*sx, sz*sy*cx - cz*sx, cy * cx}}
}

type Style uint8

const (
	Cartoon Style = iota
	Clay
)

// Cadence samples motion on a continuous clock or on twelves (12 poses per second).
type Cadence uint8

const (
	Smooth Cadence = iota
	StopMotion
)

type Texture uint8

const (
	Solid Texture = iota
	Stripes
	Checker
)

// CutKey sets the world-space X cutaway plane at a scene time.
// Ease shapes the sweep that arrives at this key from the one before.
type CutKey struct {
	Seconds float64
	X       float64
	Ease    Ease
}

const MaxPointLights = 4

type PointLight struct {
	At           Vec
	Color        color.RGBA
	Power, Range float64 // Range is in metres.
}

type Lighting struct {
	SunColor, AmbientColor           color.RGBA
	SunPower, AmbientPower, Exposure float64
	Points                           []PointLight
}

func DefaultLighting() *Lighting {
	white := color.RGBA{255, 255, 255, 255}
	return &Lighting{SunColor: white, AmbientColor: white, SunPower: 1, AmbientPower: 1, Exposure: 1}
}

type World struct {
	Game       *GameConfig
	Lighting   *Lighting // nil retains the original studio lighting
	Follow     *CameraFollow
	CameraKeys []CameraKey
	Camera     Camera
	Light      Vec // direction from the surface towards the sun
	Background color.RGBA
	Style      Style
	Cadence    Cadence
	FreezeAt   *float64 // optional scene-local time at which the entire 3D pose is held
	CutX       *float64 // optional world-space X cutaway plane; retains geometry with X <= CutX
	CutTrack   []CutKey // optional animated X cutaway track (takes precedence over CutX when non-empty)
	ShadowSpan float64  // width of the sun shadow map in metres, centred on Camera.Target; zero disables it
	Gravity    float64
	Wind       float64 // Wind speed in metres per second, used when compiling placement tracks.
	Objects    []Object
	Layout     []LayoutNode // authored hierarchy in draw order, when available
}

func (w *World) cutXAt(t float64) *float64 {
	if keys := w.CutTrack; len(keys) > 0 {
		i := sort.Search(len(keys), func(i int) bool { return keys[i].Seconds >= t })
		k := keys[min(i, len(keys)-1)]
		x := k.X
		if i > 0 && i < len(keys) {
			prev := keys[i-1]
			linear := (t - prev.Seconds) / (k.Seconds - prev.Seconds)
			x = prev.X + (k.X-prev.X)*k.Ease.apply(linear)
		}
		return &x
	}
	if w.CutX != nil {
		x := *w.CutX
		return &x
	}
	return nil
}

// Float32 depth and shadow buffers define the coordinate range of the renderer.
func representable(x float64) bool {
	f := float32(x)
	return !math.IsNaN(x) && !math.IsInf(float64(f), 0) && (f != 0 || x == 0)
}
func (v Vec) valid() bool { return representable(v.X) && representable(v.Y) && representable(v.Z) }

func validPower(x float64) bool      { return representable(x) && x >= 0 && x <= 1e6 }
func validFactor(x float64) bool     { return x == -1 || representable(x) && x >= 0 && x <= 1 }
func validMultiplier(x float64) bool { return x >= .001 && x <= 1e6 }

func (w *World) validate() error {
	return w.validateFor("")
}

func (w *World) CheckLegacyMaterials(backend string) error {
	if backend == "" {
		return fmt.Errorf("missing legacy backend name")
	}
	return w.validateFor(backend)
}

func (w *World) validateFor(legacyBackend string) error {
	if w == nil {
		return fmt.Errorf("missing 3D world")
	}
	if err := w.Camera.validate(); err != nil {
		return err
	}
	prev := CameraKey{Eye: w.Camera.Eye, Target: w.Camera.Target}
	for _, k := range w.CameraKeys {
		if !ValidCameraSegment(prev, k) {
			return fmt.Errorf("invalid camera path")
		}
		prev = k
	}
	if !w.Light.valid() || w.Light == (Vec{}) {
		return fmt.Errorf("the light needs a finite, nonzero direction")
	}
	if l := w.Lighting; l != nil {
		if !validPower(l.SunPower) || !validPower(l.AmbientPower) || !validMultiplier(l.Exposure) || len(l.Points) > MaxPointLights {
			return fmt.Errorf("invalid lighting power, exposure or point light count")
		}
		for i, p := range l.Points {
			if !p.At.valid() || !validPower(p.Power) || !validMultiplier(p.Range) {
				return fmt.Errorf("point light %d has invalid coordinates, power or range", i)
			}
		}
	}
	if !representable(w.Wind) || w.Wind < 0 || w.Wind > 16 {
		return fmt.Errorf("wind must be between 0 and 16 m/s")
	}
	if !representable(w.Gravity) || w.Gravity < 0 || !representable(w.ShadowSpan) || w.ShadowSpan < 0 {
		return fmt.Errorf("gravity and shadow span must be finite and nonnegative")
	}
	if w.FreezeAt != nil && (!representable(*w.FreezeAt) || *w.FreezeAt < 0) {
		return fmt.Errorf("freeze time must be finite and nonnegative")
	}
	if w.CutX != nil && !representable(*w.CutX) {
		return fmt.Errorf("CutX must be finite and representable")
	}
	for i, k := range w.CutTrack {
		if !(k.Seconds >= 0) || !representable(k.Seconds) || (i > 0 && k.Seconds <= w.CutTrack[i-1].Seconds) || !representable(k.X) || k.Ease > EaseInOut {
			return fmt.Errorf("cut key %d needs finite X, valid ease and increasing nonnegative times", i)
		}
	}
	if w.Style > Clay || w.Cadence > StopMotion {
		return fmt.Errorf("unknown 3D style or motion cadence")
	}
	for i := range w.Objects {
		o := &w.Objects[i]
		if o.Mesh == nil || !o.At.valid() || !o.Scale.valid() || o.Scale.X <= 0 || o.Scale.Y <= 0 || o.Scale.Z <= 0 || !o.Rotate.valid() || !o.Spin.valid() {
			return fmt.Errorf("object %d needs a mesh, finite transforms and positive scale", i)
		}
		if !representable(o.Release) || o.Release < 0 || !representable(o.Bounce) || o.Bounce < 0 || o.Texture > Checker || o.Surface > SurfacePlaster {
			return fmt.Errorf("object %d has an invalid release, bounce, texture or surface", i)
		}
		if !representable(o.Trail) || o.Trail < 0 {
			return fmt.Errorf("object %d needs a finite, nonnegative trail duration", i)
		}
		if m := o.Material; m != nil && (!validFactor(m.Metallic) || !validFactor(m.Roughness) || !validPower(m.Emission) || !validMultiplier(m.Repeat[0]) || !validMultiplier(m.Repeat[1])) {
			return fmt.Errorf("object %d has invalid material parameters", i)
		}
		if m := o.Material; m != nil {
			if m.OpenPBR {
				if m.Metallic < 0 || m.Roughness < 0 || m.Emission != 0 {
					return fmt.Errorf("object %d requires resolved OpenPBR metalness, roughness and zero emission", i)
				}
				if legacyBackend != "" {
					return fmt.Errorf("%s does not support OpenPBR on object %d; use Metal with static clay geometry or remove the explicit profile", legacyBackend, i)
				}
			}
			if !representable(m.NormalScale) || !(m.OcclusionStrength >= 0 && m.OcclusionStrength <= 1) {
				return fmt.Errorf("object %d has invalid material map parameters", i)
			}
			for _, tex := range [...]MaterialMap{m.MetallicRoughnessMap, m.NormalMap, m.OcclusionMap} {
				if tex.Image != nil && (tex.Image.Bounds().Empty() || tex.WrapS > WrapMirror || tex.WrapT > WrapMirror) {
					return fmt.Errorf("object %d has an invalid material map", i)
				}
			}
		}
		if o.BaseColorTexture != nil && (o.Texture != Solid || o.BaseColorTexture.Bounds().Empty() || o.WrapS > WrapMirror || o.WrapT > WrapMirror) {
			return fmt.Errorf("object %d has an invalid image material", i)
		}
		if o.Counter != "" && o.swing == nil {
			return fmt.Errorf("object %d needs a pendulum motion for a swing counter", i)
		}
		if p := o.swing; p != nil && (!p.pivot.valid() || !(p.length > 0) || !representable(p.time[len(p.time)-1])) {
			return fmt.Errorf("object %d has invalid pendulum parameters", i)
		}
	}
	return nil
}

func NewWorld() *World {
	return &World{Camera: Camera{Eye: Vec{0, 1.1, 7}, FOV: 38}, Light: Vec{-0.55, 0.85, 0.7}, Background: color.RGBA{239, 234, 211, 255}, Gravity: 9.81, Wind: 5}
}

// Surface selects an optional procedural Metal finish. CPU uses the base colour.
type Surface uint8

const (
	SurfacePlain Surface = iota
	SurfaceBrick
	SurfaceTimber
	SurfaceStone
	SurfaceTile
	SurfaceGold
	SurfacePlaster
)

// Material overrides the surface defaults. Use -1 for inherited metallic or roughness.
type Material struct {
	OpenPBR bool
	// glTF data maps use linear samples and share the mesh UV coordinates.
	MetallicRoughnessMap, NormalMap, OcclusionMap MaterialMap
	NormalScale, OcclusionStrength                float64
	Metallic, Roughness, Emission                 float64
	Repeat                                        [2]float64
}

type MaterialMap struct {
	Image        *image.NRGBA
	WrapS, WrapT TextureWrap
}

func DefaultMaterial() *Material {
	return &Material{Metallic: -1, Roughness: -1, Repeat: [2]float64{1, 1}}
}

type Object struct {
	Joint                   *Joint `json:"-"` // Motion binding in the current frame, independent of inspection labels.
	Terrain                 *TerrainInfo
	SourceLine              int // Line of the primitive in its defining script, if available.
	Material                *Material
	Surface                 Surface
	LayoutGroup             *LayoutGroup // optional authored assembly for layout inspection
	BaseColorTexture        *image.NRGBA // optional top-left-origin base colour image, shared by all frames
	WrapS, WrapT            TextureWrap
	MinNearest, MagNearest  bool // use nearest texels under minification or magnification
	Mesh                    *Mesh
	At, Scale, Rotate, Spin Vec // Spin is degrees per second, in local Euler angles.
	Color                   color.RGBA
	Texture                 Texture
	Release                 float64 // hold the initial pose until this many scene-local seconds
	Bounce                  float64 // release height above At; an ideal elastic vertical bounce
	Trail                   float64 // seconds of recent centre positions to draw, zero disables the trail
	Counter                 string  // optional label for the pendulum's completed round trips
	Inspect                 string  // optional authored label returned when this surface is picked
	Description             string  // optional explanation that accompanies the label
	placement               *Placement
	swing                   *pendulum
}

func NewObject(m *Mesh) Object {
	return Object{Mesh: m, Scale: Vec{1, 1, 1}, Color: color.RGBA{244, 133, 67, 255}}
}

// Pendulum builds a rod and bob from one pivot-to-centre length. Both follow
// the same finite-amplitude, frictionless motion in the XY plane. Length and
// radius are positive metres and the release angle is between -180 and 180 degrees.
func Pendulum(pivot Vec, length, angle, radius float64, col color.RGBA, texture Texture) []Object {
	motion := newPendulum(pivot, length, angle)
	rod := NewObject(Primitive("cylinder"))
	rod.At, rod.Scale, rod.Color, rod.swing = Vec{0, -length / 2, 0}, Vec{0.035, length, 0.035}, color.RGBA{65, 68, 80, 255}, motion
	bob := NewObject(Primitive("sphere"))
	bob.At, bob.Scale, bob.Color, bob.Texture, bob.swing = Vec{0, -length, 0}, Vec{2 * radius, 2 * radius, 2 * radius}, col, texture, motion
	return []Object{rod, bob}
}

func (o *Object) hidden(t float64) bool {
	return o.placement != nil && o.placement.hidden(t)
}

func (o *Object) scaleAt(t float64) Vec {
	if o.placement == nil {
		return o.Scale
	}
	return o.Scale.mul(o.placement.scaleAt(t))
}

func (o *Object) colorAt(t float64) color.RGBA {
	if o.placement == nil {
		return o.Color
	}
	return o.placement.colorAt(t, o.Color)
}

func (o Object) pose(t, gravity float64) (Vec, basis) {
	sceneTime := t
	t = max(0, t-o.Release)
	at, angles := o.At, o.Rotate.add(o.Spin.mul(t))
	if o.swing != nil {
		p := o.swing
		swing := p.degrees(t, gravity)
		angles.Z += swing
		at = p.pivot.add(rotation(Vec{Z: swing}).apply(at))
	}
	if o.Bounce > 0 && gravity == 0 {
		at.Y += o.Bounce
	} else if o.Bounce > 0 {
		fall := math.Sqrt(2 * o.Bounce / gravity)
		tau := math.Mod(t, 2*fall)
		tau = math.Min(tau, 2*fall-tau)
		at.Y += o.Bounce - 0.5*gravity*tau*tau
	}
	orientation := rotation(angles)
	if p := o.placement; p != nil {
		at, orientation = p.pose(sceneTime, at, orientation)
	}
	return at, orientation
}
