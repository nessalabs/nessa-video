package movement

import "math"

// The duet is staged with actors facing each other, at Z = ±.235 m.
// Crossed-height contact follows the hug styles in doi:10.1016/j.actpsy.2021.103441.
// The dance uses a two-hand hold and alternating lateral weight transfers.
func romancePose(name string, u float64) (map[string]Key, [2]Key) {
	if math.IsNaN(u) {
		return nil, [2]Key{}
	}
	u = min(1, max(0, u))
	switch name {
	case "embrace":
		return embracePose(u)
	case "slow-dance":
		return slowDancePose(u)
	default:
		return nil, [2]Key{}
	}
}

const romancePairGap = .47

func embracePose(u float64) (map[string]Key, [2]Key) {
	lean := gestureWeight(u, .15, .44, .72, .98)
	look := gestureWeight(u, .06, .33, .71, .94)
	squeeze := gestureWeight(u, .43, .56, .61, .73)
	pose := map[string]Key{
		"hips":       {X: .028 * lean, Y: -.006 - .019*lean, Z: .050*lean + .005*squeeze, Pitch: 4 * lean},
		"spine":      {Pitch: 6*lean + squeeze, Roll: -3 * lean},
		"chest":      {Pitch: 3 * lean, Roll: -4 * lean},
		"upperChest": {Yaw: -5 * lean},
		"neck":       {Pitch: -10 * look, Yaw: -6 * look, Roll: -10 * look},
		"head":       {Pitch: 7*look + 3*squeeze, Yaw: 16 * look, Roll: -4 * look},
	}
	for i, side := range []string{"left", "right"} {
		sign := 1 - 2*float64(i)
		start, meet, release := .14, .45, .71
		joint := "upperChest"
		surface := openVector{-.12, .035, -.105}
		pole := openVector{.89, -.17, -.31}
		if side == "right" {
			start, meet, release = .18, .48, .74
			joint = "chest"
			surface = openVector{.13, -.015, -.097}
			pole = openVector{-.79, -.54, -.31}
		}
		approach := smoothStep((u - start) / (meet - start))
		retreat := smoothStep((u - release) / (.98 - release))
		hold := approach * (1 - retreat)
		palm := oppositeRomancePoint(openWorld(pose, joint, surface))
		palm = palm.add(openVector{.095 * sign * (openArc(approach) + openArc(retreat)), .026 * openArc(approach), 0})
		romanceArm(pose, side, sign, hold, palm, openVector{-.32 * sign, 0, -1}, openVector{-.82 * sign, -.3, .25}, pole)
		setGrip(pose, side, .16-.08*hold+.08*squeeze)
	}
	stepIn := smoothStep((u - .09) / .25)
	stepOut := smoothStep((u - .75) / .25)
	left := Key{X: .055 * (stepIn - stepOut), Y: .034*openArc(stepIn) + .029*openArc(stepOut), Z: .066 * (stepIn - stepOut), Yaw: 10 * (stepIn - stepOut)}
	return pose, [2]Key{left, {}}
}

func oppositeRomancePoint(p openVector) openVector {
	return openVector{-p[0], p[1], romancePairGap - p[2]}
}

func slowDancePose(u float64) (map[string]Key, [2]Key) {
	hold := gestureWeight(u, .035, .24, .79, .99)
	sway := samplePerformance(danceWeight, u)
	pose := map[string]Key{
		"hips":       sway,
		"spine":      {Pitch: 3 * hold, Roll: -sway.Roll * .55},
		"chest":      {Pitch: -2 * hold, Yaw: -sway.Yaw * .55, Roll: -sway.Roll * .72},
		"upperChest": {Yaw: -sway.Yaw * .25},
		"neck":       {Pitch: -2 * hold, Yaw: -sway.Yaw * .3, Roll: sway.Roll * .9},
		"head":       {Pitch: 3 * hold, Yaw: 4 * hold, Roll: sway.Roll * .35},
	}
	for i, side := range []string{"left", "right"} {
		sign := 1 - 2*float64(i)
		palm := openVector{sign * (.312 + .017*math.Abs(sway.X)/.09), 1.27 - .30*sway.Y, romancePairGap / 2}
		romanceArm(pose, side, sign, hold, palm, openVector{0, 0, 1}, openVector{-.85 * sign, .52, 0}, openVector{.88 * sign, -.75, -.18})
		setGrip(pose, side, .16+.13*hold)
	}
	return pose, [2]Key{
		samplePerformance(danceLeftSteps, u),
		samplePerformance(danceRightSteps, u),
	}
}

// The torso follows each side step and stays over the planted foot during
// recovery. The shoulders and head counter the pelvis as the couple sways.
var danceWeight = []performanceCue{
	hips(0, 0, -.009, 0, 0, 0, 0),
	hips(.18, -.027, -.029, .012, 0, -2, 2),
	hips(.38, .091, -.034, .022, 0, 7, -6),
	hips(.49, .052, -.024, .014, 0, 3, -3),
	hips(.67, -.083, -.046, .022, 0, -7, 6),
	hips(.82, -.057, -.023, .015, 0, -4, 4),
	hips(1, 0, -.009, 0, 0, 0, 0),
}

var danceLeftSteps = []performanceCue{
	hips(0, 0, 0, 0, 0, 0, 0),
	hips(.19, 0, 0, 0, 0, 0, 0),
	hips(.245, .063, .032, .022, 0, 7, 0),
	hips(.32, .119, 0, .037, 0, 8, 0),
	hips(.67, .119, 0, .037, 0, 8, 0),
	hips(.74, .056, .031, .02, 0, 5, 0),
	hips(.83, 0, 0, 0, 0, 0, 0),
}

var danceRightSteps = []performanceCue{
	hips(0, 0, 0, 0, 0, 0, 0),
	hips(.39, 0, 0, 0, 0, 0, 0),
	hips(.45, .023, .027, .007, 0, -3, 0),
	hips(.51, .038, 0, .012, 0, -4, 0),
	hips(.55, .038, 0, .012, 0, -4, 0),
	hips(.59, -.020, .032, -.014, 0, -7, 0),
	hips(.64, -.101, 0, -.022, 0, -8, 0),
	hips(.84, -.101, 0, -.022, 0, -8, 0),
	hips(.91, -.048, .025, -.01, 0, -4, 0),
	hips(1, 0, 0, 0, 0, 0, 0),
}

func romanceArm(pose map[string]Key, side string, sign, reach float64, contact, normal, fingers, pole openVector) {
	upperArm, lowerArm, hand := side+"UpperArm", side+"LowerArm", side+"Hand"
	pose[upperArm] = Key{Pitch: -3, Roll: sign * 8}
	pose[lowerArm] = Key{Pitch: -11}
	if reach == 0 {
		return
	}

	shoulder := openWorld(pose, upperArm, openVector{})
	wrist := openWorld(pose, hand, openVector{})
	fingers = fingers.sub(normal.scale(fingers.dot(normal) / normal.dot(normal))).unit()
	handX, handY := normal.unit().scale(-sign), fingers.scale(-1)
	handFrame := openFrame{handX, handY, handX.cross(handY)}
	// Contact is the center of the palm, slightly inward of the wrist axis.
	wrist = wrist.scale(1 - reach).add(contact.sub(handX.scale(-sign * .014)).sub(fingers.scale(.050)).scale(reach))
	axis := wrist.sub(shoulder)
	direction := axis.unit()
	upper := bonesByName[upperArm].Rest[1] - bonesByName[lowerArm].Rest[1]
	lower := bonesByName[lowerArm].Rest[1] - bonesByName[hand].Rest[1]
	distance := min(math.Sqrt(axis.dot(axis)), upper+lower-.0001)
	pole = pole.sub(direction.scale(direction.dot(pole))).unit()
	along := (upper*upper - lower*lower + distance*distance) / (2 * distance)
	elbow := direction.scale(along).add(pole.scale(math.Sqrt(max(0, upper*upper-along*along))))
	forearm := direction.scale(distance).sub(elbow)

	// Both arm frames use the hinge axis, with elbow flexion about local X.
	hinge := forearm.cross(elbow).unit()
	upperY, lowerY := elbow.unit().scale(-1), forearm.unit().scale(-1)
	upperFrame := openFrame{hinge, upperY, hinge.cross(upperY)}
	lowerFrame := openFrame{hinge, lowerY, hinge.cross(lowerY)}
	delete(pose, upperArm)
	parentFrame := openFrame{
		openWorld(pose, upperArm, openVector{1, 0, 0}).sub(shoulder),
		openWorld(pose, upperArm, openVector{0, 1, 0}).sub(shoulder),
		openWorld(pose, upperArm, openVector{0, 0, 1}).sub(shoulder),
	}
	upperKey := upperFrame.relative(parentFrame)
	wristKey := handFrame.relative(lowerFrame)
	// At the ends of the gesture, ease the elbow pole into the arm's
	// resting bend before the wrist starts taking weight.
	bend := smoothStep(reach / .28)
	pose[upperArm] = Key{Pitch: -3 + (upperKey.Pitch+3)*bend, Yaw: upperKey.Yaw * bend, Roll: sign*8 + (upperKey.Roll-sign*8)*bend}
	lowerKey := lowerFrame.relative(upperFrame)
	pose[lowerArm] = Key{Pitch: -11 + (lowerKey.Pitch+11)*bend, Yaw: lowerKey.Yaw * bend, Roll: lowerKey.Roll * bend}
	settle := smoothStep(reach)
	pose[hand] = Key{Pitch: wristKey.Pitch * settle, Yaw: wristKey.Yaw * settle, Roll: wristKey.Roll * settle}
}
