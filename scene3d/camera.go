package scene3d

import (
	"fmt"
	"math"
	"slices"
	"sort"
)

// CameraKey sets the camera pose and vertical field of view at a scene time.
// Ease shapes the move that arrives at this key from the one before.
type CameraKey struct {
	Seconds     float64
	Eye, Target Vec
	FOV         float64
	Ease        Ease
}

// Camera looks from Eye toward Target. FOV is the vertical field of view.
// Orbit turns the eye around the target's vertical axis in degrees per second.
// When Keys is non-empty, Eye, Target and FOV follow the animated camera track.
type Camera struct {
	Eye, Target Vec
	FOV, Orbit  float64
	Keys        []CameraKey
}

func orbitEye(eye, target Vec, yaw, pitch, zoom float64) Vec {
	x, y, z := eye.X-target.X, eye.Y-target.Y, eye.Z-target.Z
	horizontal := math.Hypot(x, z)
	radius := math.Hypot(horizontal, y) / zoom
	azimuth := math.Atan2(x, z) + math.Mod(yaw, 360)*radians
	elevation := math.Atan2(y, horizontal)
	if pitch != 0 {
		elevation = min(89.9*radians, max(-89.9*radians, elevation+pitch*radians))
	}
	horizontal = radius * math.Cos(elevation)
	return Vec{X: target.X + horizontal*math.Sin(azimuth), Y: target.Y + radius*math.Sin(elevation), Z: target.Z + horizontal*math.Cos(azimuth)}
}

// OrbitView offsets the eye around Target in degrees and scales its distance
// by 1/zoom. It leaves the authored camera's orbit speed and lens unchanged.
// Pass finite angles and a positive finite zoom (1 for the original distance).
func (c Camera) OrbitView(yaw, pitch, zoom float64) Camera {
	if yaw == 0 && pitch == 0 && zoom == 1 {
		return c
	}
	if len(c.Keys) > 0 {
		keys := slices.Clone(c.Keys)
		for i := range keys {
			keys[i].Eye = orbitEye(keys[i].Eye, keys[i].Target, yaw, pitch, zoom)
		}
		c.Keys = keys
	}
	if c.Eye != c.Target {
		c.Eye = orbitEye(c.Eye, c.Target, yaw, pitch, zoom)
	}
	return c
}

// At samples the camera at scene-local time t in seconds.
// When Keys is empty, it applies constant Orbit around Target.
// When Keys is non-empty, it holds the first and last keys outside their time
// range, interpolates Eye, Target and FOV using the arriving key's Ease, and
// applies Orbit*t around the interpolated Target when Orbit != 0.
func (c Camera) At(t float64) Camera {
	out := Camera{Eye: c.Eye, Target: c.Target, FOV: c.FOV}
	if keys := c.Keys; len(keys) > 0 {
		i := sort.Search(len(keys), func(i int) bool { return keys[i].Seconds >= t })
		k := keys[min(i, len(keys)-1)]
		out.Eye, out.Target, out.FOV = k.Eye, k.Target, k.FOV
		if i > 0 && i < len(keys) {
			prev := keys[i-1]
			linear := (t - prev.Seconds) / (k.Seconds - prev.Seconds)
			mix := k.Ease.apply(linear)
			out.Eye = prev.Eye.add(k.Eye.sub(prev.Eye).mul(mix))
			out.Target = prev.Target.add(k.Target.sub(prev.Target).mul(mix))
			out.FOV = prev.FOV + (k.FOV-prev.FOV)*mix
		}
	}
	if c.Orbit != 0 && t != 0 {
		out.Eye = out.Target.add(rotation(Vec{Y: c.Orbit * t}).apply(out.Eye.sub(out.Target)))
	}
	return out
}

func (c Camera) validate() error {
	if !representable(c.Orbit) {
		return fmt.Errorf("camera needs distinct finite eye and target coordinates, a finite orbit and a field of view between 0 and 180 degrees")
	}
	if len(c.Keys) == 0 {
		if !c.Eye.valid() || !c.Target.valid() || c.Eye == c.Target || !representable(c.FOV) || !(c.FOV > 0 && c.FOV < 180) {
			return fmt.Errorf("camera needs distinct finite eye and target coordinates, a finite orbit and a field of view between 0 and 180 degrees")
		}
		return nil
	}
	for i, k := range c.Keys {
		if !(k.Seconds >= 0) || !representable(k.Seconds) || (i > 0 && k.Seconds <= c.Keys[i-1].Seconds) {
			return fmt.Errorf("camera key %d needs increasing nonnegative finite times", i)
		}
		if !k.Eye.valid() || !k.Target.valid() || k.Eye == k.Target || !representable(k.FOV) || !(k.FOV > 0 && k.FOV < 180) {
			return fmt.Errorf("camera key %d needs distinct finite eye and target coordinates and a field of view between 0 and 180 degrees", i)
		}
		if k.Ease > EaseInOut {
			return fmt.Errorf("camera key %d has an unknown ease", i)
		}
	}
	return nil
}
