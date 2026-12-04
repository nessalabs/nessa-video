// Package scene3d renders time-addressable, opaque triangle scenes into Go images.
// Coordinates are right handed, +Y is up, lengths are metres and angles are degrees.
package scene3d

import (
	"fmt"
	"image"
	"image/color"
	"math"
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
	Studio   // smooth shading with studio reflections on named metal and wood finishes
	Daylight // broad skylight plus a world-fixed sun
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

// Camera looks from Eye toward Target. FOV is the vertical field of view.
// Orbit turns the eye around the target's vertical axis in degrees per second.
type Camera struct {
	Eye, Target Vec
	FOV, Orbit  float64
}

// OrbitView offsets the eye around Target in degrees and scales its distance
// by 1/zoom. It leaves the authored camera's orbit speed and lens unchanged.
// Pass finite angles and a positive finite zoom (1 for the original distance).
func (c Camera) OrbitView(yaw, pitch, zoom float64) Camera {
	if yaw == 0 && pitch == 0 && zoom == 1 {
		return c
	}
	x, y, z := c.Eye.X-c.Target.X, c.Eye.Y-c.Target.Y, c.Eye.Z-c.Target.Z
	horizontal := math.Hypot(x, z)
	radius := math.Hypot(horizontal, y) / zoom
	azimuth := math.Atan2(x, z) + math.Mod(yaw, 360)*radians
	elevation := math.Atan2(y, horizontal)
	if pitch != 0 {
		elevation = min(89.9*radians, max(-89.9*radians, elevation+pitch*radians))
	}
	horizontal = radius * math.Cos(elevation)
	c.Eye = Vec{X: c.Target.X + horizontal*math.Sin(azimuth), Y: c.Target.Y + radius*math.Sin(elevation), Z: c.Target.Z + horizontal*math.Cos(azimuth)}
	return c
}

// DaylightLighting configures the two emitters in an outdoor world. A color
// with zero alpha uses the preset hue. Opaque colors specify an sRGB emitter.
// Each intensity is relative to preset power: 1 preserves it and 0 turns it off.
type DaylightLighting struct {
	SunColor, SkyColor         color.RGBA
	SunIntensity, SkyIntensity float64
}

// MaxDaylightIntensity is the largest supported multiple of preset source power.
const MaxDaylightIntensity = 16

type World struct {
	// LookupAnchor resolves explicitly named instances and landmarks for text inspection.
	LookupAnchor func(string) (*Object, error)
	Camera       Camera
	CameraAnchor *Object      // optional target frame; Eye and Target are offsets in world axes
	Light        Vec          // direction from the surface towards the sun
	Backdrop     *image.NRGBA // optional equirectangular display image, +Y up, centered on -Z
	Background   color.RGBA
	Style        Style
	Cadence      Cadence
	FreezeAt     *float64 // optional scene-local time at which the entire 3D pose is held
	Gravity      float64
	Callouts     []Callout
	Objects      []Object
	Layout       []LayoutNode // authored hierarchy in draw order, when available

	ShadowSpan     float64 // width of the sun shadow map in metres, centred on Camera.Target; zero disables it
	ShadowSoftness float64 // tangent of the native light's angular half-width; zero uses the original shadow filter
	StudioFalloff  float64 // blend from uniform illumination to local studio lighting, from zero to one

	AreaLights       []AreaLight
	DaylightLighting *DaylightLighting // nil uses the complete daylight preset
}

// Float32 depth and shadow buffers define the coordinate range of the renderer.
func representable(x float64) bool {
	f := float32(x)
	return !math.IsNaN(x) && !math.IsInf(float64(f), 0) && (f != 0 || x == 0)
}
func (v Vec) valid() bool { return representable(v.X) && representable(v.Y) && representable(v.Z) }

func (w *World) validate() error {
	if w == nil {
		return fmt.Errorf("missing 3D world")
	}
	if w.Backdrop != nil && w.Backdrop.Rect.Empty() {
		return fmt.Errorf("backdrop needs a nonempty panorama")
	}
	c := w.Camera
	if !c.Eye.valid() || !c.Target.valid() || c.Eye == c.Target || !(c.FOV > 0 && c.FOV < 180) || !representable(c.Orbit) {
		return fmt.Errorf("camera needs distinct finite eye and target coordinates, a finite orbit and a field of view between 0 and 180 degrees")
	}
	if !w.Light.valid() || w.Light == (Vec{}) {
		return fmt.Errorf("the light needs a finite, nonzero direction")
	}
	if !representable(w.Gravity) || w.Gravity < 0 || !representable(w.ShadowSpan) || w.ShadowSpan < 0 {
		return fmt.Errorf("gravity and shadow span must be finite and nonnegative")
	}
	if !representable(w.ShadowSoftness) || w.ShadowSoftness < 0 {
		return fmt.Errorf("shadow softness must be finite and nonnegative")
	}
	if !(w.StudioFalloff >= 0 && w.StudioFalloff <= 1) {
		return fmt.Errorf("studio falloff must be between 0 and 1")
	}
	if d := w.DaylightLighting; d != nil {
		if w.Style != Daylight {
			return fmt.Errorf("daylight lighting controls require the daylight style")
		}
		if !(d.SunIntensity >= 0 && d.SunIntensity <= MaxDaylightIntensity && d.SkyIntensity >= 0 && d.SkyIntensity <= MaxDaylightIntensity) {
			return fmt.Errorf("sun and sky intensities must be finite and between 0 and %d", MaxDaylightIntensity)
		}
		if (d.SunColor.A != 0 && d.SunColor.A != 255) || (d.SkyColor.A != 0 && d.SkyColor.A != 255) {
			return fmt.Errorf("daylight emitter colors must be opaque or unset")
		}
	}
	for i := range w.AreaLights {
		if err := w.AreaLights[i].validate(len(w.Objects)); err != nil {
			return err
		}
	}
	if w.FreezeAt != nil && (!representable(*w.FreezeAt) || *w.FreezeAt < 0) {
		return fmt.Errorf("freeze time must be finite and nonnegative")
	}
	if w.Style > Daylight || w.Cadence > StopMotion {
		return fmt.Errorf("unknown 3D style or motion cadence")
	}
	for i := range w.Objects {
		o := &w.Objects[i]
		if o.Mesh == nil || !o.At.valid() || !o.Scale.valid() || o.Scale.X <= 0 || o.Scale.Y <= 0 || o.Scale.Z <= 0 || !o.Rotate.valid() || !o.Spin.valid() {
			return fmt.Errorf("object %d needs a mesh, finite transforms and positive scale", i)
		}
		if !representable(o.Release) || o.Release < 0 || !representable(o.Bounce) || o.Bounce < 0 || o.Texture > Checker {
			return fmt.Errorf("object %d has an invalid release, bounce or texture", i)
		}
		if o.Finish != "" && !SupportsFinish(o.Finish) {
			return fmt.Errorf("object %d has unknown surface finish %q", i, o.Finish)
		}
		if !representable(o.Trail) || o.Trail < 0 {
			return fmt.Errorf("object %d needs a finite, nonnegative trail duration", i)
		}
		if o.BaseColorTexture != nil && (o.BaseColorTexture.Bounds().Empty() || o.WrapS > WrapMirror || o.WrapT > WrapMirror) {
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
	return &World{Camera: Camera{Eye: Vec{0, 1.1, 7}, FOV: 38}, Light: Vec{-0.55, 0.85, 0.7}, Background: color.RGBA{239, 234, 211, 255}, Gravity: 9.81}
}

type Object struct {
	LayoutGroup             *LayoutGroup // optional authored assembly for layout inspection
	BaseColorTexture        *image.NRGBA // optional top-left-origin base colour image, shared by all frames
	WrapS, WrapT            TextureWrap
	MinNearest, MagNearest  bool // use nearest texels under minification or magnification
	Mesh                    *Mesh
	At, Scale, Rotate, Spin Vec // Spin is degrees per second, in local Euler angles.
	Color                   color.RGBA
	MaterialName            string // declared name before import aliases; identifies the material together with MaterialFile
	MaterialFile            string // declaring module, empty for the entry script; never an absolute host path
	Finish                  string // optional surface finish (see SupportsFinish)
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
