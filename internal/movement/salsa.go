package movement

import "math"

const (
	salsaBeats = 16
	salsaBreak = .23
)

// On1 salsa alternates a left forward break and right back break for the
// lead, with opposite feet for the follow. Each half has a break, replace,
// and close on consecutive counts, then time to settle into the supporting
// hip. https://www.ballroomdancers.com/Dances/info.asp?sid=1
func salsaPose(name string, u float64) (map[string]Key, [2]Key) {
	beat := salsaBeats * min(1, max(0, u))
	half := min(salsaBeats/4-1, int(beat)/4)
	phase := beat - 4*float64(half)
	active := half % 2
	if name == "salsa-follow" {
		active = 1 - active
	}
	direction := 1 - 2*float64(active)
	var feet [2]Key
	if half == 0 && phase < .36 {
		// A clip starts with both shoes home, so the first break lands
		// within count one. Later breaks have a pickup before the beat.
		feet[active] = salsaShoe(phase/.36, 0, direction*salsaBreak, .042)
	} else if phase < 2 {
		feet[active] = salsaShoe((phase-1.32)/.68, direction*salsaBreak, 0, .040)
	}
	if phase < 1 {
		feet[1-active] = salsaShoe((phase-.56)/.44, 0, 0, .026)
	} else if half < salsaBeats/4-1 && phase >= 3.54 {
		feet[1-active] = salsaShoe((phase-3.54)/.46, 0, -direction*salsaBreak, .042)
	}

	// Load the hip after each landing, and keep it moving on counts four
	// and eight while the feet finish closing. The chest counter-rotates
	// to keep the frame and gaze oriented toward the partner.
	weightPhase := phase
	if half == 0 {
		weightPhase -= .36 * (1 - smoothStep(phase/.80))
	}
	root := samplePerformance(salsaWeight, weightPhase)
	fade := smoothStep(min(beat/.54, (salsaBeats-beat)/.80))
	root.X, root.Y, root.Z = direction*root.X*fade, root.Y*fade, direction*root.Z*fade
	root.Pitch, root.Yaw, root.Roll = direction*root.Pitch*fade, root.Yaw*fade, direction*root.Roll*fade
	twistPhase := weightPhase - .12
	if half > 0 && twistPhase < 0 {
		twistPhase += 4
	}
	twist := samplePerformance(salsaWeight, twistPhase).Yaw * fade
	pose := map[string]Key{
		"hips":       root,
		"spine":      {Pitch: -.38 * root.Pitch, Yaw: -.40 * root.Yaw, Roll: -.66 * root.Roll},
		"chest":      {Pitch: -.28 * root.Pitch, Yaw: -.48 * twist, Roll: -.40 * root.Roll},
		"upperChest": {Yaw: -.20 * twist, Roll: -.12 * root.Roll},
		"neck":       {Pitch: -.22 * root.Pitch, Yaw: -.32 * root.Yaw},
		"head":       {Yaw: .68*twist - .28*root.Yaw, Roll: .18 * root.Roll},
	}

	frame := smoothStep(min(beat/.62, (salsaBeats-beat)/.86))
	for i, side := range []string{"left", "right"} {
		sign := 1 - 2*float64(i)
		reach := sign * twist
		pose[side+"Shoulder"] = Key{Pitch: -.18 * reach, Roll: .18 * sign * root.Roll}
		pose[side+"UpperArm"] = Key{Pitch: -20*frame + .45*reach, Yaw: 4 * sign * frame, Roll: sign*12*frame - .18*root.Roll}
		pose[side+"LowerArm"] = Key{Pitch: -67*frame - .32*reach, Roll: -7 * sign * frame}
		pose[side+"Hand"] = Key{Pitch: 7*frame + .30*reach, Yaw: -7 * sign * frame}
		setGrip(pose, side, .24*frame)
	}
	return pose, feet
}

var salsaWeight = []performanceCue{
	hips(0, -.048, -.042, .043, 2, -5, -3),
	hips(.26, .074, -.053, .138, 4, -13, 5),
	hips(.58, .070, -.029, .104, 3, -10, 7),
	hips(1.17, -.066, -.048, .015, -1, 4, -5),
	hips(1.49, -.067, -.036, -.011, -1, 5, -5.5),
	hips(2.21, .072, -.046, -.006, -1.5, -5, 4),
	hips(2.67, .083, -.022, -.015, -2, -7, 7),
	hips(3.36, .068, -.028, -.032, -2.5, -6, 5.5),
	hips(4, .048, -.042, -.043, -2, -5, 3),
}

func salsaShoe(u, from, to, clearance float64) Key {
	u = min(1, max(0, u))
	arch := 4 * u * (1 - u)
	y := clearance * arch * arch
	pitch := 9 * arch * arch * (1 - 1.28*u)
	// Keep the heel and toe above the floor as the shoe rolls in swing.
	limit := math.Asin(min(1, y/.21)) / degRad
	return Key{
		Y: y, Z: from + (to-from)*smoothStep(u),
		Pitch: max(-limit, min(limit, pitch)),
	}
}
