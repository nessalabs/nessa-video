package movement

import "math"

// stairsPose uses alternating contacts at the centres of successive treads.
// Each flight has one additional closing step. The riser before tread n is at
// (n-1)*tread+(tread+.125)/2 in model metres. The origin is the entry landing.
// Rise and lowering phases follow the ascent and descent in Riener et al.
// https://doi.org/10.1016/S0966-6362(01)00162-X
func stairsPose(name string, u float64, p map[string]float64) (map[string]Key, [2]Key) {
	steps, rise, tread := int(p["steps"]), p["rise"], p["tread"]
	up := name == "stairs-up"
	direction := -1.
	if up {
		direction = 1
	}
	if u <= 0 {
		return map[string]Key{}, [2]Key{}
	}
	if u >= 1 {
		end := Key{Y: direction * float64(steps) * rise, Z: float64(steps) * tread}
		return map[string]Key{"hips": end}, [2]Key{end, end}
	}
	stepTime := u * float64(steps+1)
	step := int(stepTime)
	phase := stepTime - float64(step)
	active := step % 2
	from := max(0, step-1)
	target := min(steps, step+1)
	feet := [2]Key{}
	feet[1-active] = Key{Y: direction * float64(step) * rise, Z: float64(step) * tread}
	feet[active] = stairSwing(up, phase, rise, tread, from, target)

	// The pelvis advances while the swing foot is clear. Its ascent follows
	// extension over the supporting leg. In descent, it drops into a flexed
	// limb before floor contact, then settles at the new level.
	fade := smoothStep(min(stepTime, float64(steps+1)-stepTime) * 1.7)
	progress := stepTime - .25
	if step == 0 {
		progress = phase * phase * (1.25 - .5*phase)
	} else if step == steps {
		progress = float64(steps) - .25*math.Pow(1-phase, 4)
	}
	y := float64(from)
	if up {
		y += float64(step-from) * smoothStep((phase-.10)/.74)
	} else {
		// Lower before the lead shoe touches the next tread. The initial
		// lowering moves the body over the front of the supporting shoe.
		y = float64(step) + float64(target-step)*smoothStep((phase-.35)/.51)
	}
	compress := .025
	if !up {
		compress = .039
	}
	bob := compress * (.67 + .33*math.Cos(2*math.Pi*(phase-.10))) * fade
	side := math.Cos(math.Pi * (stepTime - .2))
	hips := Key{
		X: -.032 * side * fade, Y: direction*y*rise - bob, Z: progress * tread,
		Yaw: -3.6 * side * fade, Roll: -2 * side * fade,
	}
	lean := 10.
	downLook := 3.
	if !up {
		lean, downLook = 3.5, 10
	}
	motion := math.Cos(math.Pi*(stepTime-.41)) * fade
	pose := map[string]Key{
		"hips":       hips,
		"spine":      {Pitch: .57 * lean * fade, Yaw: 2.1 * side * fade, Roll: -1.6 * hips.Roll},
		"chest":      {Pitch: .29 * lean * fade, Yaw: 2.4 * motion, Roll: .4 * hips.Roll},
		"upperChest": {Pitch: .14 * lean * fade, Yaw: 1.1 * motion},
		"neck":       {Pitch: -.52 * lean * fade, Yaw: .9*side*fade - 1.6*motion},
		"head":       {Pitch: (downLook - .43*lean) * fade, Yaw: .6*side*fade - 1.6*motion},
	}
	for i, name := range []string{"left", "right"} {
		sign := 1 - 2*float64(i)
		pose[name+"Shoulder"] = Key{Yaw: 2 * sign * motion, Roll: sign * fade}
		pose[name+"UpperArm"] = Key{Pitch: (-2*fade + 11*sign*motion), Roll: 5 * sign * fade}
		pose[name+"LowerArm"] = Key{Pitch: -13*fade + 5*sign*motion}
		pose[name+"Hand"] = Key{Pitch: -3 * sign * math.Cos(math.Pi*(stepTime-.57)) * fade}
	}
	return pose, feet
}

func stairSwing(up bool, phase, rise, tread float64, from, target int) Key {
	const heel, toe, ankle = -.071, .196, .09
	const takeoff, land = .06, .81
	u := max(0, min(1, (phase-takeoff)/(land-takeoff)))
	floor := float64(from) * rise
	span := float64(target - from)
	destination := float64(from) * tread
	if up {
		clearance := .052 * smoothStep(u/.18) * (1 - smoothStep((u-.54)/.46))
		foot := Key{
			Y:     floor + span*rise*smoothStep(u/.32) + clearance,
			Z:     destination + span*tread*smoothStep((u-.22)/.74),
			Pitch: -12 * smoothStep(u/.31) * (1 - smoothStep((u-.66)/.34)),
		}
		// Add the heel's rotation offset to preserve its planned clearance.
		s, c := math.Sincos(foot.Pitch * degRad)
		foot.Y += max(0, ankle*(c-1)+heel*s)
		foot.Z += ankle*s + toe*(1-c)
		return foot
	}

	// The leading heel passes the lip before lowering. For a two-tread
	// stride the first drop moves through the intermediate level.
	drop := span * smoothStep((u-.65)/.35)
	if span > 1 {
		drop = smoothStep((u-.43)/.34) + smoothStep((u-.65)/.35)
	}
	lift := .035 * smoothStep(u/.22) * (1 - smoothStep((u-.56)/.44))
	foot := Key{
		Y:     -floor - rise*drop + lift,
		Z:     destination + span*tread*smoothStep((u-.04)/.62),
		Pitch: 17 * smoothStep(u/.33) * (1 - smoothStep((u-.77)/.23)),
	}
	s, c := math.Sincos(foot.Pitch * degRad)
	foot.Y += max(0, ankle*(c-1)+toe*s)
	foot.Z += ankle*s + heel*(1-c)
	return foot
}
