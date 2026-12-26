package movement

import "math"

const (
	backflipTakeoff = .36
	backflipLand    = .735
	backflipFlight  = .619
)

type flipShape struct {
	hipY, hipZ, hipPitch float64
	arm, elbow, fold     float64
	toe                  float64
}

func (a flipShape) toward(b flipShape, u float64) flipShape {
	return flipShape{
		hipY:     a.hipY + (b.hipY-a.hipY)*u,
		hipZ:     a.hipZ + (b.hipZ-a.hipZ)*u,
		hipPitch: a.hipPitch + (b.hipPitch-a.hipPitch)*u,
		arm:      a.arm + (b.arm-a.arm)*u,
		elbow:    a.elbow + (b.elbow-a.elbow)*u,
		fold:     a.fold + (b.fold-a.fold)*u,
		toe:      a.toe + (b.toe-a.toe)*u,
	}
}

// backflipPose samples a standing back tuck with no net travel. The extended
// takeoff and approximately .62 s flight are based on measured standing tucks.
// https://pmc.ncbi.nlm.nih.gov/articles/PMC4096086/
// Ground contact and the absorption of the landing are separate phases.
// https://doi.org/10.3390/jfmk8010010
func backflipPose(u float64, rest map[string][3]float64) (map[string]Key, error) {
	legs, err := humanLegs(rest)
	if err != nil {
		return nil, err
	}
	scale := (legs[0].thigh + legs[0].shin + legs[1].thigh + legs[1].shin) / 1.74
	standing := flipShape{}
	loaded := flipShape{hipY: -.235, hipZ: -.15, hipPitch: 13, arm: 52, elbow: -12, fold: 18}
	launch := flipShape{hipY: .019, hipZ: -.025, hipPitch: -9, arm: -153, elbow: -7, toe: 23}
	touch := flipShape{hipY: -.092, hipZ: -.104, hipPitch: 22, arm: -76, elbow: -18, fold: 18, toe: 14}
	absorbed := flipShape{hipY: -.285, hipZ: -.173, hipPitch: 29, arm: -49, elbow: -36, fold: 25}
	// The COM rises under the takeoff impulse and falls under gravity. Use
	// the same vertical velocities at push-off and impact in the stance curves.
	const arc = .5 * 9.81 * backflipFlight * backflipFlight
	const flight = backflipLand - backflipTakeoff
	var shape flipShape
	var tuck, spin, rise float64
	switch {
	case u < .205:
		shape = standing.toward(loaded, smoothStep(u/.205))
	case u < backflipTakeoff:
		const push = backflipTakeoff - .205
		phase := (u - .205) / push
		shape = loaded.toward(launch, smoothStep(phase))
		slope := (arc + touch.hipY - launch.hipY) * push / (flight * (launch.hipY - loaded.hipY))
		shape.hipY = loaded.hipY + (launch.hipY-loaded.hipY)*jumpArrive(phase, slope)
		shape.toe = launch.toe * smoothStep((phase-.68)/.32)
	case u < backflipLand:
		phase := (u - backflipTakeoff) / flight
		shape = launch.toward(touch, smoothStep(phase))
		shape.hipY = launch.hipY + (touch.hipY-launch.hipY)*phase
		tuck = smoothStep((phase-.08)/.30) * (1 - smoothStep((phase-.57)/.37))
		shape.arm += (-8 - shape.arm) * tuck
		shape.elbow += (-108 - shape.elbow) * tuck
		shape.fold += 23 * tuck
		shape.toe += (23 - shape.toe) * tuck
		spin = -360 * smoothStep(phase)
		rise = arc * phase * (1 - phase) * scale
	case u < .847:
		const absorb = .847 - backflipLand
		phase := (u - backflipLand) / absorb
		shape = touch.toward(absorbed, smoothStep(phase))
		slope := (arc + launch.hipY - touch.hipY) * absorb / (flight * (touch.hipY - absorbed.hipY))
		shape.hipY = touch.hipY + (absorbed.hipY-touch.hipY)*jumpImpact(phase, slope)
		shape.toe = touch.toe * (1 - smoothStep(phase/.52))
		spin = -360
	default:
		shape = absorbed.toward(standing, smoothStep((u-.847)/(1-.847)))
		spin = -360
	}

	pose := map[string]Key{
		"hips":       {Y: shape.hipY * scale, Z: shape.hipZ * scale, Pitch: shape.hipPitch},
		"spine":      {Pitch: shape.fold * .56},
		"chest":      {Pitch: shape.fold*.3 - math.Max(0, -shape.arm-90)*.06},
		"upperChest": {Pitch: shape.fold * .14},
		"neck":       {Pitch: tuck*10 - shape.fold*.31},
		"head":       {Pitch: tuck*13 - shape.fold*.21},
	}

	var feet [2]Key
	for i, leg := range legs {
		side := leg.side
		sign := float64(1 - 2*i)
		pose[side+"Shoulder"] = Key{Pitch: shape.arm * .055, Roll: -sign * shape.arm * .035}
		pose[side+"UpperArm"] = Key{Pitch: shape.arm, Roll: sign * (.03*math.Abs(shape.arm) - 13*tuck)}
		pose[side+"LowerArm"] = Key{Pitch: shape.elbow}
		pose[side+"Hand"] = Key{Pitch: 12 * tuck}
		pose[side+"Toes"] = Key{Pitch: -shape.toe * (1 - tuck)}
		// Rotate the ankle about the actual toe joint while both forefeet
		// support the body, then lift both ankles into the local tuck.
		toe := rest[side+"Toes"]
		offset := [3]float64{0, toe[1] - leg.ankle[1], toe[2] - leg.ankle[2]}
		rock := rotatedOffset(Key{Pitch: shape.toe}, offset)
		feet[i] = Key{
			Y:     (offset[1]-rock[1])*(1-tuck) + tuck*.925*(leg.thigh+leg.shin),
			Z:     (offset[2]-rock[2])*(1-tuck) + tuck*.21*scale,
			Pitch: shape.toe,
		}
	}
	if err := groundLegs(pose, rest["hips"], legs, feet); err != nil {
		return nil, err
	}

	// The center of mass estimate moves toward the knees as the body folds.
	// Rotate the solved model-space chain together, then lift it along the
	// flight arc. The torso and toes inherit the spin through their parents.
	hips := pose["hips"]
	pivot := rest["hips"]
	pivot[1] += hips.Y + scale*(.095+.085*tuck)
	pivot[2] += hips.Z + scale*.12*tuck
	rotation := Key{Pitch: math.Mod(spin, 360)}
	for role, key := range pose {
		if role != "hips" && !SolvedLeg(role) {
			continue
		}
		restJoint := rest[role]
		offset := [3]float64{restJoint[0] + key.X - pivot[0], restJoint[1] + key.Y - pivot[1], restJoint[2] + key.Z - pivot[2]}
		turned := rotatedOffset(rotation, offset)
		key.X += turned[0] - offset[0]
		key.Y += turned[1] - offset[1] + rise
		key.Z += turned[2] - offset[2]
		key.Pitch += spin
		pose[role] = key
	}
	return pose, nil
}
