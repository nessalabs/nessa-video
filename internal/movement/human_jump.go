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
	u = max(0, min(1, u))
	fade := min(1, math.Sqrt(height/.25+math.Abs(distance)/.4))
	// Use the ballistic flight time when it fits. Keep time for push-off
	// and landing on short clips and for flight on small stylized jumps.
	flight := max(.28, min(.70, math.Sqrt(8*height/9.81)/duration))
	takeoff := .57 * (1 - flight)
	touchdown := takeoff + flight

	var hips, ankles Key
	var crouch, landing, tuck, armSwing, forwardLean float64
	if u < takeoff {
		phase := u / takeoff
		if phase < .70 {
			crouch = jumpEase(phase / .70)
		} else {
			push := (phase - .70) / .30
			crouch = 1 - push*push
		}
		armSwing = 39*jumpEase(phase/.55)*(1-jumpEase((phase-.60)/.28)) - 104*jumpEase((phase-.65)/.35)
		hips.Y = -fade * .215 * crouch
		hips.Z = fade * max(-.06, min(.06, distance*.055)) * crouch
	} else if u < touchdown {
		phase := (u - takeoff) / flight
		arc := 4 * phase * (1 - phase)
		// Start bending the knees before contact so the landing is soft.
		hips.Y = height*arc - fade*.05*jumpEase((phase-.60)/.40)
		hips.Z = distance * phase
		// The heels draw up after takeoff. Extend the legs again before
		// landing and keep the leading shoe edge above the floor.
		tuck = arc * arc
		ankles.Y = height*arc + min(.27, height*.65)*tuck
		ankles.Z = hips.Z + min(.09, height*.16)*tuck
		shoePitch := 34 * arc * math.Sin(2*math.Pi*phase)
		floorLimit := math.Asin(min(1, ankles.Y/.23)) * 180 / math.Pi
		ankles.Pitch = max(-floorLimit, min(floorLimit, shoePitch))
		armSwing = -104 + 77*jumpEase((phase-.12)/.88)
		forwardLean = max(-10, min(10, distance*8)) * arc
	} else {
		phase := (u - touchdown) / (1 - touchdown)
		if phase < .43 {
			v := 1 - phase/.43
			landing = 1 - v*v*v
		} else {
			landing = 1 - jumpEase((phase-.43)/.57)
		}
		hips.Y = -fade * (.245*landing + .05*(1-jumpEase(phase/.43)))
		hips.Z = distance + fade*max(-.07, min(.07, distance*.07))*landing
		ankles.Z = distance
		armSwing = -27*(1-jumpEase(phase)) - 19*landing
	}
	// The upper body follows the countermovement. The head offsets part
	// of the chest rotation to keep the gaze steady through the jump.
	spine := fade * (18*crouch + 16*landing + 6*tuck + forwardLean)
	chest := fade * (9*crouch + 7*landing + 6*tuck - .08*armSwing)
	poses := map[string]Key{
		"hips":       hips,
		"spine":      {Pitch: spine},
		"chest":      {Pitch: chest},
		"upperChest": {Pitch: fade * (5*crouch + .04*armSwing)},
		"neck":       {Pitch: -.62 * (spine + chest)},
		"head":       {Pitch: -.33 * (spine + chest)},
	}
	for _, side := range []struct {
		name string
		sign float64
	}{{"left", 1}, {"right", -1}} {
		poses[side.name+"Shoulder"] = Key{Pitch: fade * (.10*armSwing + 5*landing), Roll: side.sign * fade * .07 * armSwing}
		poses[side.name+"UpperArm"] = Key{Pitch: fade * armSwing, Roll: side.sign * fade * (-9*tuck - 7*landing)}
		poses[side.name+"LowerArm"] = Key{Pitch: fade * (-27*crouch - 32*tuck - 45*landing)}
		poses[side.name+"Hand"] = Key{Pitch: fade * (-6*crouch + 13*tuck + 8*landing)}
	}
	return poses, ankles
}

func jumpEase(x float64) float64 {
	x = max(0, min(1, x))
	return x * x * (3 - 2*x)
}
