package movement

import (
	"fmt"
	"math"
)

// SolvedLeg joints use model-space ankle targets. Other bones inherit the
// complete chain of rotations from their parent, including toes and fingers.
func SolvedLeg(role string) bool {
	switch role {
	case "leftUpperLeg", "leftLowerLeg", "leftFoot", "rightUpperLeg", "rightLowerLeg", "rightFoot":
		return true
	}
	return false
}

type humanLeg struct {
	side             string
	hip, knee, ankle [3]float64
	thigh, shin      float64
}

func humanLegs(rest map[string][3]float64) ([2]humanLeg, error) {
	var legs [2]humanLeg
	for i, side := range []string{"left", "right"} {
		h, k, a := rest[side+"UpperLeg"], rest[side+"LowerLeg"], rest[side+"Foot"]
		if h[1] <= k[1] || k[1] <= a[1] || h[0] != k[0] || h[0] != a[0] || h[2] != k[2] || h[2] != a[2] {
			return legs, fmt.Errorf("%s leg needs hip, knee and ankle vertically aligned in the standing pose", side)
		}
		legs[i] = humanLeg{side, h, k, a, h[1] - k[1], k[1] - a[1]}
	}
	return legs, nil
}

const degRad = math.Pi / 180

// Rotate a bind-space offset in the same X, Y, Z order as a placement.
func rotatedOffset(k Key, v [3]float64) [3]float64 {
	sx, cx := math.Sincos(k.Pitch * degRad)
	sy, cy := math.Sincos(k.Yaw * degRad)
	sz, cz := math.Sincos(k.Roll * degRad)
	x, y, z := v[0], v[1], v[2]
	y, z = y*cx-z*sx, y*sx+z*cx
	x, z = x*cy+z*sy, -x*sy+z*cy
	return [3]float64{x*cz - y*sz, x*sz + y*cz, z}
}

// Solve in each leg's vertical plane, rolled to include lateral weight
// transfer. Lower the common pelvis before solving either knee so both
// ankles can stay on their prescribed paths without stretching the thighs.
func groundLegs(pose map[string]Key, center [3]float64, legs [2]humanLeg, feet [2]Key) error {
	root := pose["hips"]
	var shifts [2][3]float64
	for i, l := range legs {
		off := [3]float64{l.hip[0] - center[0], l.hip[1] - center[1], l.hip[2] - center[2]}
		v := rotatedOffset(root, off)
		for j := range v {
			v[j] -= off[j]
		}
		shifts[i] = v
		dx, dz := feet[i].X-root.X-v[0], feet[i].Z-root.Z-v[2]
		r := l.thigh + l.shin
		reach := r*r - dx*dx - dz*dz
		if reach <= 0 {
			return fmt.Errorf("%s foot out of reach", l.side)
		}
		ceiling := feet[i].Y - v[1] + math.Sqrt(reach) - r
		// Blend near full extension to avoid snapping a locked knee.
		width := min(.025, math.Abs(root.Y-feet[i].Y)*.6)
		diff := math.Abs(root.Y - ceiling)
		root.Y = min(root.Y, ceiling)
		if diff < width {
			root.Y -= (width - diff) * (width - diff) / (4 * width)
		}
	}
	pose["hips"] = root
	for i, l := range legs {
		shift := shifts[i]
		hip := Key{X: root.X + shift[0], Y: root.Y + shift[1], Z: root.Z + shift[2]}
		foot := feet[i]
		dx, dy, dz := foot.X-hip.X, l.thigh+l.shin+hip.Y-foot.Y, foot.Z-hip.Z
		vertical := math.Hypot(dx, dy)
		d := math.Hypot(vertical, dz)
		if dy <= 0 || d <= math.Abs(l.thigh-l.shin) {
			return fmt.Errorf("%s knee cannot fold to ankle target", l.side)
		}
		roll := math.Atan2(dx, dy)
		a := math.Atan2(dz, vertical) + math.Acos(min(1, max(-1, (l.thigh*l.thigh+d*d-l.shin*l.shin)/(2*l.thigh*d))))
		hip.Pitch, hip.Roll = -a/degRad, roll/degRad
		b := math.Atan2(dz-l.thigh*math.Sin(a), vertical-l.thigh*math.Cos(a))
		v := rotatedOffset(hip, [3]float64{0, -l.thigh, 0})
		knee := Key{X: hip.X + v[0], Y: hip.Y + v[1] + l.thigh, Z: hip.Z + v[2], Pitch: -b / degRad, Roll: hip.Roll}
		pose[l.side+"UpperLeg"], pose[l.side+"LowerLeg"], pose[l.side+"Foot"] = hip, knee, foot
	}
	return nil
}

// HumanTracks compiles one synchronized sample clock across the skeleton.
// Gaits share the step clock. Running has its own toe-off and recovery path.
// Cost is O(bones * samples), bounded by the profile's step limit.
func HumanTracks(name string, p map[string]float64, rest map[string][3]float64) (Tracks, error) {
	legs, err := humanLegs(rest)
	if err != nil {
		return nil, err
	}
	return sampleAction(name, p, rest, legs, true)
}

func sampleAction(name string, p map[string]float64, rest map[string][3]float64, legs [2]humanLeg, solve bool) (Tracks, error) {
	stance := 0.
	var err error
	count := 120
	if name == "salsa" || name == "salsa-follow" {
		count = 192
	}
	stairs := name == "stairs-up" || name == "stairs-down"
	if stairs {
		if !(p["steps"] >= 1 && p["steps"] <= 24 && math.Trunc(p["steps"]) == p["steps"]) {
			return nil, fmt.Errorf("stairs require 1 to 24 whole steps")
		}
		count = 32 * (int(p["steps"]) + 1)
	}
	if isGait(name) {
		var limit float64
		stance, limit, err = gaitLimits(name, p)
		if err != nil {
			return nil, err
		}
		if name == "run" {
			limit = 1.58
		}
		for _, l := range legs {
			if p["stride"] > limit*(l.thigh+l.shin) {
				return nil, fmt.Errorf("%s stride exceeds %.3g m reach for %s leg", name, limit*(l.thigh+l.shin), l.side)
			}
		}
		count = int(p["steps"]) * gaitSamples
	}
	_, face := rest["upperLip"]
	joints := bones
	if face {
		joints = extendedBones
	}
	out := Tracks{}
	for _, b := range joints {
		out[b.Name] = make([]Key, count+1)
	}
	for i := 0; i <= count; i++ {
		u := float64(i) / float64(count)
		t := u * p["duration"]
		var pose map[string]Key
		var feet [2]Key
		switch {
		case name == "shoot" || name == "archery":
			pose, feet[0] = rangedPose(name, u), rangedStep(name, u)
		case name == "vault" || name == "precision-jump":
			pose, feet = parkourPose(name, u)
		case name == "salsa" || name == "salsa-follow":
			pose, feet = salsaPose(name, u)
		case name == "embrace" || name == "slow-dance":
			pose, feet = romancePose(name, u)
		case name == "backflip":
			pose, err = backflipPose(u, rest)
		case name == "karate" || name == "taekwondo":
			pose, err = martialPose(name, u, rest)
		case stairs:
			pose, feet = stairsPose(name, u, p)
		case stance > 0:
			step := float64(i) / gaitSamples
			t = StepTime(p, step)
			pose = UpperGait(name, p, step)
			if pose == nil {
				pose = map[string]Key{}
			}
			hips := pose["hips"]
			hips.Z = step * p["stride"]
			fade := min(1., min(step, p["steps"]-step)*2)
			wave := math.Sin(math.Pi * step)
			if name == "run" {
				// The pelvis rides lower than standing height even in flight. Both
				// shoes clear the ground through ankle recovery, independently of bob.
				hips.Y = -p["bob"] * (.23 + .77*(1-wave*wave)) * fade * fade
				for k := range legs {
					feet[k] = runningFoot(step, float64(k), p["steps"], p["stride"], p["lift"])
				}
			} else {
				hips.Y = walkJogHips(name, step, wave, p)
				for k := range legs {
					feet[k] = walkJogFoot(name, step, float64(k), p)
				}
			}
			pose["hips"] = hips
		case name == "jump":
			pose, feet[0] = HumanJump(u, p["height"], p["distance"], p["duration"])
			feet[1] = feet[0]
		default:
			pose = Performance(name, u)
			if pose == nil {
				return nil, fmt.Errorf("unsupported humanoid motion %s", name)
			}
		}
		if err != nil {
			return nil, err
		}
		if !hasIndependentLegs(name) {
			if solve {
				if err := groundLegs(pose, rest["hips"], legs, feet); err != nil {
					return nil, err
				}
			} else {
				pose["leftFoot"], pose["rightFoot"] = feet[0], feet[1]
			}
		}
		if face {
			for role, key := range FacePose(name, u, MouthShape{}) {
				if role != "jaw" {
					pose[role] = key
				}
			}
		}
		for _, b := range joints {
			k := pose[b.Name]
			k.Time = t
			out[b.Name][i] = k
		}
	}
	return out, nil
}

// These performances compute the leg transforms directly while inverted
// or kicking above the hip. A standing ankle solve would fold them back.
func hasIndependentLegs(name string) bool {
	return name == "backflip" || name == "taekwondo" || name == "karate"
}
