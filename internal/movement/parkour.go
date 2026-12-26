package movement

import "math"

const (
	precisionDistance = 1.15
	precisionHeight   = .30
	parkourDuration   = 1.6
	vaultDistance     = 2.00
	vaultPlant        = .49
	vaultRelease      = .585
)

var vaultGrip = openVector{-.62, .64, .99}

// parkourPose samples the vault and precision jump in model metres. The
// vault's support surface spans Z=.84–1.08. The precision jump lands level
// with takeoff and uses the forefoot-first landing studied by Puddle and
// Maulder. The vault follows American Parkour's same-side takeoff and plant.
// https://pubmed.ncbi.nlm.nih.gov/24149735/
// https://americanparkour.com/tutorials/speed-vault/
func parkourPose(name string, u float64) (map[string]Key, [2]Key) {
	if name == "precision-jump" {
		pose, foot := HumanJump(u, precisionHeight, precisionDistance, parkourDuration)
		if u > .59 && u < 1 {
			flight := math.Sqrt(8*precisionHeight/9.81) / parkourDuration
			land := .57*(1-flight) + flight
			roll := 17 * gestureWeight(u, land-.11, land, land+.035, land+.15)
			y, z := jumpToeOffset(roll)
			foot.Y += y
			foot.Z += z
			foot.Pitch += roll
			for _, side := range []string{"left", "right"} {
				key := pose[side+"Toes"]
				key.Pitch -= roll
				pose[side+"Toes"] = key
			}
		}
		return pose, [2]Key{foot, foot}
	}
	if u <= 0 {
		return map[string]Key{}, [2]Key{}
	}
	if u >= 1 {
		end := Key{Z: vaultDistance}
		return map[string]Key{"hips": end}, [2]Key{end, end}
	}

	// Accelerate through the approach, rotate around the right hand,
	// then absorb the landing on the leading leg and take a closing step.
	bank := gestureWeight(u, .29, .50, .57, .76)
	load := gestureWeight(u, .19, .315, .34, .41)
	recover := gestureWeight(u, .67, .76, .81, 1)
	run := gestureWeight(u, 0, .17, .70, 1)
	drive := math.Sin(2*math.Pi*(u-.04)/.60) * run
	hips := Key{
		X:    -.10*bank - .043*load + .025*recover,
		Y:    -.13*load + .205*gestureWeight(u, .34, .51, .56, .73) - .12*recover,
		Z:    vaultTravel(u),
		Roll: 31 * bank,
	}
	pose := map[string]Key{
		"hips":          hips,
		"spine":         {Pitch: 13*run + 9*recover, Roll: 39 * bank},
		"chest":         {Pitch: 7*run + 4*recover, Roll: 19 * bank},
		"upperChest":    {Pitch: 4 * run},
		"neck":          {Pitch: -15*run + 8*recover, Roll: -24 * bank},
		"head":          {Pitch: -5*run + 7*bank, Roll: -20 * bank},
		"leftUpperArm":  {Pitch: 28*drive - 32*bank - 29*recover, Roll: 12*run + 32*bank},
		"leftLowerArm":  {Pitch: -37*run - 23*bank - 11*recover},
		"rightUpperArm": {Pitch: -28 * drive, Roll: -9 * run},
		"rightLowerArm": {Pitch: -27 * run},
	}
	feet := [2]Key{
		{
			X: .23 * gestureWeight(u, .30, .52, .61, .72),
			Y: .075*gestureWeight(u, .04, .13, .13, .24) +
				.84*gestureWeight(u, .29, .455, .61, .72),
			Z: .27*smoothStep((u-.04)/.20) + .26*smoothStep((u-.36)/.095) +
				.96*smoothStep((u-.43)/.27) + .51*smoothStep((u-.80)/.20),
		},
		{
			X: .54 * gestureWeight(u, .36, .51, .64, .84),
			Y: .09*gestureWeight(u, .10, .21, .21, .315) +
				.80*gestureWeight(u, .36, .475, .66, .84),
			Z: .49*smoothStep((u-.10)/.215) + 1.51*smoothStep((u-.47)/.37),
		},
	}
	feet[0].Y += .08 * gestureWeight(u, .80, .90, .90, 1)
	toe := 19 * gestureWeight(u, .315, .365, .365, .43)
	toeY, toeZ := jumpToeOffset(toe)
	feet[1].Pitch = toe
	feet[1].Y += toeY
	feet[1].Z += toeZ
	pose["rightToes"] = Key{Pitch: -toe}
	vaultHand(pose, u)
	return pose, feet
}

func vaultTravel(u float64) float64 {
	// Integrate a linear speed ramp on entry and exit, with constant
	// forward velocity while airborne.
	const start, stop = .40, .87
	speed := vaultDistance / (stop + (1-stop)/2 - start/2)
	switch {
	case u < start:
		return speed * u * u / (2 * start)
	case u > stop:
		return vaultDistance - speed*(1-u)*(1-u)/(2*(1-stop))
	default:
		return speed * (u - start/2)
	}
}

func vaultHand(pose map[string]Key, u float64) {
	approach := smoothStep((u - .34) / (vaultPlant - .34))
	release := smoothStep((u - vaultRelease) / (.80 - vaultRelease))
	reach := approach * (1 - release)
	if reach == 0 {
		return
	}
	shoulder := openWorld(pose, "rightUpperArm", openVector{})
	upper := bonesByName["rightUpperArm"].Rest[1] - bonesByName["rightLowerArm"].Rest[1]
	lower := bonesByName["rightLowerArm"].Rest[1] - bonesByName["rightHand"].Rest[1]
	hand := openWorld(pose, "rightHand", openVector{})
	// A horizontal palm has its fingers pointing forward and its inward
	// normal pointing down. Approach and release both lift above the rail.
	palm := Key{Pitch: -90, Roll: -90}
	target := vaultGrip.sub(rotatedOffset(palm, openHandContact))
	target = hand.add(target.sub(hand).scale(reach))
	target[1] += .11*openArc(approach) + .19*openArc(release)
	axis := target.sub(shoulder)
	direction := axis.unit()
	distance := min(math.Sqrt(axis.dot(axis)), upper+lower-.0001)
	pole := openVector{-.66, .23, -.71}
	pole = pole.sub(direction.scale(direction.dot(pole))).unit()
	along := (upper*upper - lower*lower + distance*distance) / (2 * distance)
	away := math.Sqrt(max(0, upper*upper-along*along))
	elbow := direction.scale(along).add(pole.scale(away))
	upperFrame := openLimb(elbow)
	lowerFrame := openLimb(direction.scale(distance).sub(elbow))
	parentBase := openWorld(pose, "rightShoulder", openVector{})
	parent := openFrame{
		openWorld(pose, "rightShoulder", openVector{1, 0, 0}).sub(parentBase),
		openWorld(pose, "rightShoulder", openVector{0, 1, 0}).sub(parentBase),
		openWorld(pose, "rightShoulder", openVector{0, 0, 1}).sub(parentBase),
	}
	pose["rightUpperArm"] = upperFrame.relative(parent)
	pose["rightLowerArm"] = lowerFrame.relative(upperFrame)
	// Blend wrist orientation in the forearm frame so the hand regains
	// its natural pose through release.
	wrist := openRotation(palm).relative(lowerFrame)
	pose["rightHand"] = Key{Pitch: wrist.Pitch * reach, Yaw: wrist.Yaw * reach, Roll: wrist.Roll * reach}
}
