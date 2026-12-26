package movement

import "math"

type openVector [3]float64

func (a openVector) add(b openVector) openVector {
	return openVector{a[0] + b[0], a[1] + b[1], a[2] + b[2]}
}

func (a openVector) sub(b openVector) openVector {
	return openVector{a[0] - b[0], a[1] - b[1], a[2] - b[2]}
}

func (a openVector) scale(s float64) openVector {
	return openVector{a[0] * s, a[1] * s, a[2] * s}
}

func (a openVector) dot(b openVector) float64 {
	return a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
}

func (a openVector) unit() openVector {
	return a.scale(1 / math.Sqrt(a.dot(a)))
}

func (a openVector) cross(b openVector) openVector {
	return openVector{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

type openFrame [3]openVector

func openRotation(key Key) openFrame {
	return openFrame{
		rotatedOffset(key, [3]float64{1, 0, 0}),
		rotatedOffset(key, [3]float64{0, 1, 0}),
		rotatedOffset(key, [3]float64{0, 0, 1}),
	}
}

func (f openFrame) local(v openVector) openVector {
	return openVector{f[0].dot(v), f[1].dot(v), f[2].dot(v)}
}

func (f openFrame) relative(parent openFrame) Key {
	x, y, z := parent.local(f[0]), parent.local(f[1]), parent.local(f[2])
	return Key{
		Pitch: math.Atan2(y[2], z[2]) / degRad,
		Yaw:   math.Asin(max(-1, min(1, -x[2]))) / degRad,
		Roll:  math.Atan2(x[1], x[0]) / degRad,
	}
}

func openLimb(direction openVector) openFrame {
	y := direction.unit().scale(-1)
	x := (openVector{1, 0, 0}).sub(y.scale(y[0])).unit()
	return openFrame{x, y, x.cross(y)}
}

// openWorld evaluates a point on the rest skeleton through the local pose.
func openWorld(pose map[string]Key, name string, v openVector) openVector {
	for name != "" {
		bone, _ := HumanBone(name)
		offset := openVector(bone.Rest)
		if parent, ok := HumanBone(bone.Parent); ok {
			offset = offset.sub(parent.Rest)
		}
		key := pose[name]
		v = openVector(rotatedOffset(key, v)).add(offset).add(openVector{key.X, key.Y, key.Z})
		name = bone.Parent
	}
	return v
}

func openGrip(action string, u float64) (openVector, float64) {
	hinge, handle := openVector{.28, 1.15, .57}, openVector{-.57, 0, -.05}
	if action == "open-cabinet" {
		hinge, handle = openVector{.20, 1.04, .49}, openVector{-.42, 0, -.045}
	}
	angle := -53 * smoothStep((u-.36)/(.74-.36))
	return hinge.add(rotatedOffset(Key{Yaw: angle}, handle)), angle
}

var openHandContact = openVector{.018, -.070, 0}

// openPose anticipates the grasp, solves shoulder and elbow against the pull,
// then releases and returns to a relaxed stance. Handle motion is independent
// of frame rate and follows the same eased hinged arc as the prop.
func openPose(action string, u float64) map[string]Key {
	u = max(0, min(1, u))
	if u == 0 || u == 1 {
		return map[string]Key{}
	}
	low := 0.
	if action == "open-cabinet" {
		low = 1
	}
	approach := smoothStep((u - .075) / (.31 - .075))
	release := smoothStep((u - .79) / (1 - .79))
	reach := approach * (1 - release)
	look := gestureWeight(u, .01, .16, .73, .97)
	shift := gestureWeight(u, .18, .68, .84, 1)
	pull := smoothStep((u - .36) / (.74 - .36))
	bodyLead := gestureWeight(u, .06, .27, .39, .68)
	pose := map[string]Key{
		"hips": {
			X: -.020 * bodyLead,
			Y: -.026*bodyLead - (.056+.027*low)*shift,
			Z: .018*bodyLead - (.155-.045*low)*shift,
		},
		"spine":        {Pitch: (9+10*low)*bodyLead - 5*shift, Yaw: -8*bodyLead + 8*pull*(1-release)},
		"chest":        {Pitch: (5+6*low)*bodyLead - 4*shift, Yaw: -6 * shift},
		"upperChest":   {Yaw: 5*bodyLead - 6*shift},
		"neck":         {Pitch: (2+4*low)*look - 4*bodyLead, Yaw: -7 * look * (1 - pull)},
		"head":         {Pitch: (5+7*low)*look - 5*shift, Yaw: -9*look + 8*look*pull},
		"leftUpperArm": {Pitch: 6*bodyLead - 12*shift, Roll: 5 * shift},
		"leftLowerArm": {Pitch: -14 * shift},
	}
	if reach == 0 {
		return pose
	}
	// Rotate the palm with the handle. Positive X is the inward
	// normal of the right palm in the bind pose.
	grip, swing := openGrip(action, u)
	wristKey := Key{Pitch: -(88 + 4*low) * reach, Yaw: swing * reach}
	wristTarget := grip.sub(rotatedOffset(wristKey, openHandContact))
	wristRest := openWorld(pose, "rightHand", openVector{})
	wristTarget = wristRest.add(wristTarget.sub(wristRest).scale(reach))
	shoulder := openWorld(pose, "rightUpperArm", openVector{})
	axis := wristTarget.sub(shoulder)
	upper := bonesByName["rightUpperArm"].Rest[1] - bonesByName["rightLowerArm"].Rest[1]
	lower := bonesByName["rightLowerArm"].Rest[1] - bonesByName["rightHand"].Rest[1]
	d := min(math.Sqrt(axis.dot(axis)), upper+lower-.0001)
	direction := axis.unit()
	// The projected pole bends the elbow down and away from the door.
	pole := openVector{-.73, -.54, .15}
	pole = pole.sub(direction.scale(direction.dot(pole))).unit()

	along := (upper*upper - lower*lower + d*d) / (2 * d)
	away := math.Sqrt(max(0, upper*upper-along*along))
	elbow := direction.scale(along).add(pole.scale(away))
	upperFrame := openLimb(elbow)
	lowerFrame := openLimb(direction.scale(d).sub(elbow))
	shoulderFrame := openFrame{
		openWorld(pose, "rightUpperArm", openVector{1, 0, 0}).sub(shoulder),
		openWorld(pose, "rightUpperArm", openVector{0, 1, 0}).sub(shoulder),
		openWorld(pose, "rightUpperArm", openVector{0, 0, 1}).sub(shoulder),
	}
	pose["rightUpperArm"] = upperFrame.relative(shoulderFrame)
	pose["rightLowerArm"] = lowerFrame.relative(upperFrame)
	pose["rightHand"] = openRotation(wristKey).relative(lowerFrame)
	setGrip(pose, "right", .78*gestureWeight(u, .225, .32, .775, .84))
	return pose
}
