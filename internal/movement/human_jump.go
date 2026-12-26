package movement

import "math"

// HumanJump samples a two-foot jump at normalized time u. The first result
// gives local bone rotations and hip travel. The second gives the offset and
// pitch for both ankle targets. Timing uses the authored duration as the
// whole action, including the countermovement and landing. The countermovement
// and arm swing phases follow descriptions in Harman et al. and Lees et al.
// https://pubmed.ncbi.nlm.nih.gov/2287261/
// https://doi.org/10.1016/j.jbiomech.2004.02.021
func HumanJump(u, height, distance, duration float64) (map[string]Key, Key) {
	if u >= 1 {
		end := Key{Z: distance}
		return map[string]Key{"hips": end}, end
	}
	u = max(0, u)
	fade := min(1, math.Sqrt(height/.25+math.Abs(distance)/.4))
	if fade == 0 {
		return map[string]Key{"hips": {}}, Key{}
	}
	// Use the ballistic flight time when it fits. Keep time for push-off
	// and landing on short clips and for flight on small stylized jumps.
	flight := max(.28, min(.70, math.Sqrt(8*height/9.81)/duration))
	takeoff := .57 * (1 - flight)
	touchdown := takeoff + flight

	// Roll onto the planted forefoot during push-off. The toe joint stays
	// flat while the ankle arcs around the standardized toe pivot.
	toeOff := min(23, height*68)
	toeY, toeZ := jumpToeOffset(toeOff)
	launchY := toeY - min(.012*fade, height*.18)
	landY := -.05 * fade
	rise, fall := math.Sqrt(height-launchY), math.Sqrt(height-landY)
	gravity := rise + fall
	launchSpeed := 2 * gravity * rise / flight
	landSpeed := 2 * gravity * fall / flight
	forwardSpeed := distance / flight
	back := max(-.055, min(.055, distance*.08))
	carry := max(-.09, min(.09, distance*.14))

	var hips, ankles Key
	var crouch, landing, tuck, armSwing, forwardLean, toePitch float64
	switch {
	case u < takeoff:
		const pushStart = .59
		pushSpan := (1 - pushStart) * takeoff
		phase := u / takeoff
		depth := fade * .225
		if phase < pushStart {
			crouch = smoothStep(phase / pushStart)
			hips.Y, hips.Z = -depth*crouch, -back*crouch
		} else {
			push := (phase - pushStart) / (1 - pushStart)
			crouch = 1 - smoothStep(push)
			hips.Y = -depth + (launchY+depth)*jumpArrive(push, launchSpeed*pushSpan/(launchY+depth))
			if back != 0 {
				hips.Z = -back * (1 - jumpArrive(push, forwardSpeed*pushSpan/back))
			}
			ankles.Pitch = toeOff * smoothStep((push-.65)/.35)
			ankles.Y, ankles.Z = jumpToeOffset(ankles.Pitch)
			toePitch = -ankles.Pitch
		}
		armSwing = 35*smoothStep(phase/.47)*(1-smoothStep((phase-.52)/.38)) - 117*smoothStep((phase-.52)/.52)
	case u < touchdown:
		phase := (u - takeoff) / flight
		arc := 4 * phase * (1 - phase)
		y := gravity*phase - rise
		hips.Y, hips.Z = height-y*y, distance*phase
		tuck = arc * arc
		heelRecovery := min(.25, height*.65) * tuck
		release := 1 - smoothStep(phase/.28)
		ankles.Y = hips.Y + (toeY-launchY)*release - landY*smoothStep((phase-.50)/.50) + heelRecovery
		// The torso retains its horizontal momentum while the feet seek their
		// takeoff and landing contacts at the ends of the arc.
		ankles.Z = hips.Z + toeZ*release + max(-1, min(1, distance))*(smoothStep(phase)-phase)
		toePitch = -toeOff * release
		shoePitch := 28 * arc * math.Sin(2*math.Pi*phase)
		rockerY, _ := jumpToeOffset(-toePitch)
		ankles.Y = max(rockerY, ankles.Y)
		floorLimit := math.Asin(min(1, max(0, ankles.Y-rockerY)/.23)) * 180 / math.Pi
		ankles.Pitch = -toePitch + max(-floorLimit, min(floorLimit, shoePitch))
		armSwing = -117*smoothStep(.48/.52) - 7*smoothStep(phase/.25) + 79*smoothStep((phase-.22)/.66)
		forwardLean = max(-11, min(11, distance*10)) * arc
	default:
		const absorbEnd = .42
		phase := (u - touchdown) / (1 - touchdown)
		span := (1 - touchdown) * absorbEnd
		if phase < absorbEnd {
			impact := phase / absorbEnd
			depth := .19 * fade
			landing = jumpImpact(impact, landSpeed*span/depth)
			hips.Y = landY - depth*landing
			hips.Z = distance
			if carry != 0 {
				hips.Z += carry * jumpImpact(impact, forwardSpeed*span/carry)
			}
		} else {
			landing = 1 - smoothStep((phase-absorbEnd)/(1-absorbEnd))
			hips.Y, hips.Z = (landY-.19*fade)*landing, distance+carry*landing
		}
		ankles.Z = distance
		// Let the shoulders and elbows absorb impact after the knees yield.
		armSwing = (-117*smoothStep(.48/.52)-7+79)*(1-smoothStep(phase)) - 15*smoothStep(phase/.34)*(1-smoothStep((phase-.34)/.66))
	}
	// The upper body follows the countermovement. The head offsets part
	// of the chest rotation to keep the gaze steady through the jump.
	landingFlex := smoothStep(landing)
	spine := fade * (22*crouch + 16*landingFlex + 6*tuck + forwardLean)
	chest := fade * (9*crouch + 7*landingFlex + 6*tuck - .08*armSwing)
	poses := map[string]Key{
		"hips":       hips,
		"spine":      {Pitch: spine},
		"chest":      {Pitch: chest},
		"upperChest": {Pitch: fade * (5*crouch + .04*armSwing)},
		"neck":       {Pitch: -.58 * (spine + chest)},
		"head":       {Pitch: -.25*(spine+chest) + fade*(10*tuck+6*landing)},
	}
	for _, side := range []struct {
		name string
		sign float64
	}{{"left", 1}, {"right", -1}} {
		poses[side.name+"Toes"] = Key{Pitch: toePitch}
		poses[side.name+"Shoulder"] = Key{Pitch: fade * (.10*armSwing + 5*landingFlex), Roll: side.sign * fade * .07 * armSwing}
		poses[side.name+"UpperArm"] = Key{Pitch: fade * armSwing, Roll: side.sign * fade * (-9*tuck - 7*landing)}
		poses[side.name+"LowerArm"] = Key{Pitch: fade * (-27*crouch - 32*tuck - 45*landingFlex)}
		poses[side.name+"Hand"] = Key{Pitch: fade * (-6*crouch + 13*tuck + 8*landingFlex)}
	}
	return poses, ankles
}

// jumpImpact starts with the prescribed slope and flattens at full
// compression. Its positive derivative keeps it monotonic even when
// the authored height and duration imply a fast impact.
func jumpImpact(phase, slope float64) float64 {
	left := 1 - phase
	if slope > 2 {
		return 1 - left*left/(1+(slope-2)*phase)
	}
	return 1 - left*left*(1+(2-slope)*phase)
}

func jumpArrive(phase, slope float64) float64 {
	return 1 - jumpImpact(1-phase, slope)
}

func jumpToeOffset(pitch float64) (float64, float64) {
	s, c := math.Sincos(pitch * math.Pi / 180)
	return .115*s - .058*(1-c), .115*(1-c) + .058*s
}
