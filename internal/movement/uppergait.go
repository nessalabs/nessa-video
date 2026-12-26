package movement

import "math"

type upperBodyGait struct {
	lean, pelvisYaw, pelvicRoll, sway float64
	chestYaw, chestRoll               float64
	armSwing, elbowBend, elbowSwing   float64
	grip                              float64
}

func upperGaitProfile(name string) (upperBodyGait, bool) {
	switch name {
	case "walk":
		return upperBodyGait{
			lean: 2, pelvisYaw: 5, pelvicRoll: 3, sway: .022,
			chestYaw: 4.5, chestRoll: 1.8, armSwing: 19,
			elbowBend: 15, elbowSwing: 9, grip: 12,
		}, true
	case "jog":
		return upperBodyGait{
			lean: 8, pelvisYaw: 4, pelvicRoll: 2.6, sway: .017,
			chestYaw: 6, chestRoll: 2, armSwing: 27,
			elbowBend: 69, elbowSwing: 17, grip: 22,
		}, true
	case "run":
		return upperBodyGait{
			lean: 10, pelvisYaw: 4.5, pelvicRoll: 2.3, sway: .012,
			chestYaw: 6.4, chestRoll: 2.2, armSwing: 31,
			elbowBend: 86, elbowSwing: 10, grip: 27,
		}, true
	default:
		return upperBodyGait{}, false
	}
}

func gaitSettle(steps float64) float64 {
	u := max(0, min(1, steps))
	return u * u * (3 - 2*u)
}

// UpperGait samples local VRM joint rotations for the given fractional step.
// At an even whole step the left foot is in contact. Hips.X shifts weight
// toward the supporting side. Leg and root travel are solved separately.
func UpperGait(name string, p map[string]float64, step float64) map[string]Key {
	gait, ok := upperGaitProfile(name)
	if !ok || step <= 0 || step >= p["steps"] {
		return nil
	}

	chase := name == "run" && p["_chase"] != 0
	if chase {
		gait.lean = 16 + 6*(1-gaitSettle(step/3))
		gait.armSwing = 36
		gait.chestYaw = 8
		gait.elbowBend = 87
		gait.grip = 36
	}
	phase := math.Pi * step
	// Arm drive peaks near the opposite knee drive, before that foot
	// lands. At mid-stance the arms are already passing the torso.
	swingPhase := phase
	if name == "run" {
		swingPhase += 1.41
	}
	swayPhase := math.Cos(phase - .46)
	// At brisk walking speeds the pelvis moves more in phase with the
	// thighs. The chest stays coordinated with the opposite arm swing.
	cadence := p["cadence"]
	if end := p["end-cadence"]; end > 0 {
		fraction := step / p["steps"]
		cadence = math.Sqrt((1-fraction)*cadence*cadence + fraction*end*end)
	}
	speed := cadence * p["stride"]
	activity := .8 + .3*gaitSettle(speed/2.5)
	trunkGain := gaitSettle(step/.65) * gaitSettle((p["steps"]-step)/.7) * activity
	armGain := gaitSettle(step/.8) * gaitSettle((p["steps"]-step)/.85) * activity

	pace := gaitSettle((speed - .55) / .9)
	pelvicWave := math.Cos(phase - math.Pi*(1-pace))
	if name == "run" {
		// Keep the twist aligned with arm drive as the direction reverses.
		pelvicWave = math.Cos(swingPhase) * (2*pace - 1)
	}
	pelvisYaw := -gait.pelvisYaw * pelvicWave * trunkGain
	pelvisRoll := gait.pelvicRoll * swayPhase * trunkGain
	thoraxYaw := gait.chestYaw * math.Cos(swingPhase-.24) * trunkGain
	thoraxRoll := -.5 * gait.chestRoll * swayPhase * trunkGain
	twist := thoraxYaw - pelvisYaw
	bend := thoraxRoll - pelvisRoll

	// Pelvis, lumbar spine and rib cage contribute at different heights.
	// Small delayed neck motion keeps the head aimed down the route.
	lean := (gait.lean + .8*math.Cos(2*phase-.5)) * trunkGain
	pose := map[string]Key{
		"hips":       {X: gait.sway * swayPhase * trunkGain, Yaw: pelvisYaw, Roll: pelvisRoll},
		"spine":      {Pitch: .62 * lean, Yaw: .36 * twist, Roll: .46 * bend},
		"chest":      {Pitch: .27 * lean, Yaw: .39 * twist, Roll: .34 * bend},
		"upperChest": {Pitch: .11 * lean, Yaw: .25 * twist, Roll: .20 * bend},
		"neck":       {Pitch: -.55 * lean, Yaw: -.48 * thoraxYaw, Roll: -.5 * thoraxRoll},
		"head":       {Pitch: -.35*lean + .7*math.Sin(2*phase-.85)*trunkGain, Yaw: -.47 * thoraxYaw, Roll: -.4 * thoraxRoll},
	}

	if chase {
		// Pitch from the hips as well as the spine when pushing forward.
		h := pose["hips"]
		h.Pitch = 3.5 * trunkGain
		pose["hips"] = h
	}
	if glance, ok := p["glance"]; ok && chase {
		t := StepTime(p, step) - glance
		// Look first, follow with the shoulders, then face forward again.
		for _, part := range []struct {
			bone     string
			lag, yaw float64
		}{
			{"head", 0, -39}, {"neck", .035, -27}, {"upperChest", .08, -16}, {"chest", .11, -12},
		} {
			k := pose[part.bone]
			k.Yaw += part.yaw * gestureWeight(t-part.lag, 0, .21, .34, .64) * trunkGain
			pose[part.bone] = k
		}
	}
	for i, side := range []string{"left", "right"} {
		// Left arm is behind at left contact. The upper arm changes
		// direction before the elbow and before the relaxed wrist.
		sign := 1 - 2*float64(i)
		swing := sign * math.Cos(swingPhase-.12)
		elbow := sign * math.Cos(swingPhase-.48)
		wrist := sign * math.Cos(swingPhase-.76)
		pose[side+"Shoulder"] = Key{
			Yaw:  sign * (1.8 + 1.5*swing) * armGain,
			Roll: sign * (1 + 1.5*elbow) * armGain,
		}
		pose[side+"UpperArm"] = Key{
			Pitch: (gait.armSwing*swing - .45*gait.lean) * armGain,
			Roll:  sign * (6 + 2*elbow) * armGain,
		}
		pose[side+"LowerArm"] = Key{
			Pitch: (-gait.elbowBend + gait.elbowSwing*elbow) * armGain,
			Yaw:   sign * (-8 + 3*wrist) * armGain,
		}
		pose[side+"Hand"] = Key{
			Pitch: (2 + 4*wrist) * armGain,
			Roll:  -sign * (2 + 3*elbow) * armGain,
		}

		// With thumbs forward, palmward flexion is negative Z on the left
		// hand and positive Z on the right hand.
		curl := -sign * gait.grip * (1 - .09*wrist) * armGain
		for j, finger := range []string{"Index", "Middle", "Ring", "Little"} {
			flex := curl * (1 + .09*float64(j))
			pose[side+finger+"Proximal"] = Key{Roll: flex}
			pose[side+finger+"Intermediate"] = Key{Roll: 1.22 * flex}
			pose[side+finger+"Distal"] = Key{Roll: .56 * flex}
		}
		pose[side+"ThumbMetacarpal"] = Key{Yaw: -.42 * curl, Roll: .28 * curl}
		pose[side+"ThumbProximal"] = Key{Roll: .38 * curl}
		pose[side+"ThumbDistal"] = Key{Roll: .29 * curl}
	}
	return pose
}
