package movement

import (
	"fmt"
	"math"
)

// StepTime returns elapsed seconds at a fractional step. Invert constant
// acceleration using the mean of the initial and instantaneous cadence.
func StepTime(p map[string]float64, step float64) float64 {
	start, end := p["cadence"], p["end-cadence"]
	if end == 0 || end == start {
		return step / start
	}
	f := step / p["steps"]
	rate := math.Sqrt((1-f)*start*start + f*end*end)
	return 2 * step / (start + rate)
}

// TravelAt gives forward displacement in metres, holding before and after the gait.
func TravelAt(p map[string]float64, seconds float64) float64 {
	d := StepTime(p, p["steps"])
	if seconds <= 0 {
		return 0
	}
	if seconds >= d {
		return p["steps"] * p["stride"]
	}
	u := seconds / d
	return seconds * ((1-u)*p["cadence"] + u*p["steps"]/d) * p["stride"]
}

const gaitSamples = 32

type jointYZ struct{ y, z float64 }

type gaitLeg struct {
	side             string
	hip, knee, ankle jointYZ
	thigh, shin      float64
}

func readLeg(side string, pivots map[string][3]float64) (gaitLeg, error) {
	l := gaitLeg{side: side}
	for _, joint := range []struct {
		suffix string
		point  *jointYZ
	}{{"-leg", &l.hip}, {"-shin", &l.knee}, {"-foot", &l.ankle}} {
		role := side + joint.suffix
		v, ok := pivots[role]
		if !ok {
			return l, fmt.Errorf("articulated gait needs joint=%s", role)
		}
		if math.IsNaN(v[1]) || math.IsInf(v[1], 0) || math.IsNaN(v[2]) || math.IsInf(v[2], 0) {
			return l, fmt.Errorf("non-finite %s pivot", role)
		}
		*joint.point = jointYZ{v[1], v[2]}
	}
	if !(l.hip.y > l.knee.y && l.knee.y > l.ankle.y) {
		return l, fmt.Errorf("%s leg needs descending hip, knee and ankle pivots", side)
	}
	l.thigh = math.Hypot(l.hip.y-l.knee.y, l.knee.z-l.hip.z)
	l.shin = math.Hypot(l.knee.y-l.ankle.y, l.ankle.z-l.knee.z)
	if (l.knee.z-l.hip.z)/(l.hip.y-l.knee.y)+1e-6 < (l.ankle.z-l.knee.z)/(l.knee.y-l.ankle.y) {
		return l, fmt.Errorf("%s knee must be straight or bent towards +Z", side)
	}
	return l, nil
}

// Alternate world-space foot plants. The first and last steps are half
// cycles for the foot that would otherwise start or end in mid-air.
func footOffset(u, phase, steps, stride, lift, stance, drive float64) (jointYZ, float64) {
	a := 2*math.Floor((u-phase)/2) + phase
	b := a + 2
	left, right := a+stance, b-stance
	if a < 0 {
		a, left = 0, 0
	}
	if b > steps {
		b, right = steps, steps
	}
	v := max(0., min(1., (u-left)/(right-left)))
	z := (a + (b-a)*v*v*(3-2*v)) * stride
	// The heel rises earlier than it falls.
	h := math.Sin(math.Pi * v)
	y := lift * h * h * (1 + .55*math.Cos(math.Pi*v))
	// Recover the heel behind the hip before reaching forward. Keep the
	// toe down early in swing, easing back to a level sole before contact.
	z -= drive * .25 * stride * (b - a) / 2 * h * h * math.Sin(2*math.Pi*v)
	pitch := drive * min(1., y/.25) * 62 * (1 - v*v)
	return jointYZ{y, z}, pitch
}

// Rotate an authored segment in the YZ plane, translating its pivot to target.
func segmentKey(t float64, from, to, target jointYZ, angle float64) Key {
	pitch := math.Atan2(to.z-from.z, from.y-to.y) - angle
	s, c := math.Sincos(pitch)
	return Key{Time: t, Pitch: pitch * 180 / math.Pi, Y: target.y - from.y*c + from.z*s, Z: target.z - from.z*c - from.y*s}
}

func (l gaitLeg) solve(root Key, foot jointYZ) (Key, Key, error) {
	hip := jointYZ{l.hip.y + root.Y, l.hip.z + root.Z}
	dy, dz := hip.y-(l.ankle.y+foot.y), l.ankle.z+foot.z-hip.z
	d := math.Hypot(dy, dz)
	if dy <= 0 || d <= math.Abs(l.thigh-l.shin) {
		return Key{}, Key{}, fmt.Errorf("%s foot is too high, reduce bob or lift", l.side)
	}
	// Choose the +Z knee of the two triangle solutions.
	c := (l.thigh*l.thigh + d*d - l.shin*l.shin) / (2 * l.thigh * d)
	angle := math.Atan2(dz, dy) + math.Acos(min(1., max(-1., c)))
	knee := jointYZ{hip.y - l.thigh*math.Cos(angle), hip.z + l.thigh*math.Sin(angle)}
	shinAngle := math.Atan2(l.ankle.z+foot.z-knee.z, knee.y-l.ankle.y-foot.y)
	return segmentKey(root.Time, l.hip, l.knee, hip, angle), segmentKey(root.Time, l.knee, l.ankle, knee, shinAngle), nil
}

func gaitLimits(name string, p map[string]float64) (float64, float64, error) {
	stance, limit := .5, .85
	if name == "run" {
		stance, limit = .25, 1.25
	} else if name == "jog" {
		stance, limit = .375, 1
	} else if name != "walk" {
		return 0, 0, fmt.Errorf("articulated gait requires walk, jog or run")
	}
	n := int(p["steps"])
	if n < 2 || n > 64 || float64(n) != p["steps"] || p["cadence"] <= 0 {
		return 0, 0, fmt.Errorf("invalid gait steps or cadence")
	}
	return stance, limit, nil
}

// CompileGait samples a two-link walk, jog or run in model space for validated controls.
// Leg, shin and foot tracks include pivot compensation. Arms use the same
// shoulder-relative convention as Compile. Space and time are O(steps).
func CompileGait(name string, p map[string]float64, pivots map[string][3]float64) (Tracks, error) {
	stance, limit, err := gaitLimits(name, p)
	if err != nil {
		return nil, err
	}
	n := int(p["steps"])
	legs := [2]gaitLeg{}
	for i, side := range []string{"left", "right"} {
		leg, err := readLeg(side, pivots)
		if err != nil {
			return nil, err
		}
		if p["stride"] > limit*(leg.thigh+leg.shin) {
			return nil, fmt.Errorf("%s stride exceeds %.3g m reach for %s leg", name, limit*(leg.thigh+leg.shin), side)
		}
		legs[i] = leg
	}
	out := Tracks{}
	for _, role := range []string{"body", "left-arm", "right-arm", "left-leg", "right-leg", "left-shin", "right-shin", "left-foot", "right-foot"} {
		out[role] = make([]Key, n*gaitSamples+1)
	}
	center := jointYZ{(legs[0].hip.y + legs[1].hip.y) / 2, (legs[0].hip.z + legs[1].hip.z) / 2}
	drive := (.5 - stance) * 4
	for i := 0; i <= n*gaitSamples; i++ {
		u := float64(i) / gaitSamples
		root := Key{Time: StepTime(p, u), Z: u * p["stride"]}
		fade := min(1., min(u, p["steps"]-u)*2)
		wave := math.Sin(math.Pi * u)
		root.Y = -p["bob"] * (1 - wave*wave) * fade * fade
		// Lean around the hip midpoint so travel remains independent of posture.
		lean := drive * (11 + 2*math.Cos(2*math.Pi*u)) * fade * fade * (3 - 2*fade)
		sy, cy := math.Sincos(lean * math.Pi / 180)
		var shifts, feet [2]jointYZ
		var pitch [2]float64
		// Lower the whole pelvis when either planted ankle would be unreachable.
		for k, l := range legs {
			f, angle := footOffset(u, float64(k), p["steps"], p["stride"], p["lift"], stance, drive)
			feet[k], pitch[k] = f, angle
			dy, dz0 := l.hip.y-center.y, l.hip.z-center.z
			shifts[k] = jointYZ{dy*(cy-1) - dz0*sy, dz0*(cy-1) + dy*sy}
			dz := l.ankle.z + f.z - l.hip.z - root.Z - shifts[k].z
			r := l.thigh + l.shin
			if math.Abs(dz) >= r {
				return nil, fmt.Errorf("%s leg cannot reach, reduce stride", l.side)
			}
			// Smooth the last few percent of extension. Locking a straight
			// knee abruptly gives an angular jump between nearby poses.
			height := l.ankle.y + f.y + math.Sqrt(r*r-dz*dz) - l.hip.y - shifts[k].y
			width := .04 * r * fade * fade
			diff := math.Abs(height - root.Y)
			root.Y = min(root.Y, height)
			if diff < width {
				root.Y -= (width - diff) * (width - diff) / (4 * width)
			}
		}
		if i == 0 || i == n*gaitSamples {
			root.Y = 0
			wave = 0
		}
		torso := root
		torso.Pitch = lean
		torso.Y += center.y*(1-cy) + center.z*sy
		torso.Z += center.z*(1-cy) - center.y*sy
		out["body"][i] = torso
		for k, l := range legs {
			base := root
			base.Y += shifts[k].y
			base.Z += shifts[k].z
			a, b, err := l.solve(base, feet[k])
			if err != nil {
				return nil, err
			}
			sn, cs := math.Sincos(pitch[k] * math.Pi / 180)
			foot := Key{Time: root.Time, Pitch: pitch[k], Y: feet[k].y + l.ankle.y*(1-cs) + l.ankle.z*sn, Z: feet[k].z + l.ankle.z*(1-cs) - l.ankle.y*sn}
			if i == 0 || i == n*gaitSamples {
				a, b, foot = root, root, root
			}
			out[l.side+"-leg"][i] = a
			out[l.side+"-shin"][i] = b
			out[l.side+"-foot"][i] = foot
			arm := root
			// Shoulder travel follows the chest even as the arms counter-swing.
			shoulder := pivots[l.side+"-arm"]
			arm.Y = torso.Y + shoulder[1]*(cy-1) - shoulder[2]*sy
			arm.Z = torso.Z + shoulder[2]*(cy-1) + shoulder[1]*sy
			arm.Pitch = lean + wave*float64(2*k-1)*(.78-.14*drive)*min(54., p["stride"]*54+p["lift"]*75)
			out[l.side+"-arm"][i] = arm
		}
	}
	out["left-hand"], out["right-hand"] = out["left-arm"], out["right-arm"]
	return out, nil
}
