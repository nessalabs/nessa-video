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
	if action == "push-door" {
		angle = 90 * smoothStep((u-.29)/(.88-.29))
	}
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
	push := action == "push-door"
	startReach, graspAt, releaseAt := .075, .31, .79
	if push {
		startReach, graspAt, releaseAt = .05, .255, .50
	}
	approach := smoothStep((u - startReach) / (graspAt - startReach))
	release := smoothStep((u - releaseAt) / (1 - releaseAt))
	reach := approach * (1 - release)
	look := gestureWeight(u, .01, .16, .73, .97)
	shift := gestureWeight(u, .29, .70, .77, .99)
	pull := smoothStep((u - .36) / (.74 - .36))
	bodyLead := gestureWeight(u, .05, .24, .38, .66)
	pose := map[string]Key{
		"hips": {
			X: -.019*bodyLead + .012*shift,
			Y: -.016*bodyLead - (.025+.012*low)*shift,
			Z: .017*bodyLead - (.103-.024*low)*shift,
		},
		"spine":         {Pitch: (4+11*low)*bodyLead - 2*shift, Yaw: 4*bodyLead + 3*pull*(1-release)},
		"chest":         {Pitch: (3+8*low)*bodyLead - 2*shift, Yaw: 6*bodyLead - 5*shift},
		"upperChest":    {Yaw: 5*bodyLead - 3*shift},
		"rightShoulder": {Yaw: 12*bodyLead + 6*reach - 9*shift, Roll: -5*bodyLead + 3*shift},
		"neck":          {Pitch: (2+3*low)*look - 4*bodyLead, Yaw: -8 * look * (1 - pull)},
		"head":          {Pitch: (5+5*low)*look - 3*shift, Yaw: -10*look + 10*look*pull},
		"leftUpperArm":  {Pitch: 4*bodyLead - 8*shift, Roll: 4 * shift},
		"leftLowerArm":  {Pitch: -9 * shift},
	}
	if push {
		press := gestureWeight(u, .16, .49, .68, 1)
		pose["hips"] = Key{X: -.016 * press, Y: -.044 * press, Z: .119 * press}
		pose["spine"] = Key{Pitch: 10 * press, Yaw: 4 * press}
		pose["chest"] = Key{Pitch: 7 * press, Yaw: 3 * press}
		pose["upperChest"] = Key{Yaw: 5 * press}
		pose["rightShoulder"] = Key{Yaw: 14*press + 6*reach, Roll: -4 * reach}
		pose["neck"] = Key{Pitch: -7 * press, Yaw: -6 * look}
		pose["head"] = Key{Pitch: 3*look - 6*press, Yaw: -7 * look}
		pose["leftUpperArm"] = Key{Pitch: 10 * press, Roll: 4 * press}
		pose["leftLowerArm"] = Key{Pitch: -12 * press}
	}
	if reach == 0 {
		return pose
	}
	// Rotate the palm with the handle. Positive X is the inward
	// normal of the right palm in the bind pose.
	grip, swing := openGrip(action, min(u, releaseAt))
	wristKey := Key{Pitch: -(88 + 4*low) * reach, Yaw: swing * reach}
	wristTarget := grip.sub(rotatedOffset(wristKey, openHandContact))
	wristRest := openWorld(pose, "rightHand", openVector{})
	wristTarget = wristRest.add(wristTarget.sub(wristRest).scale(reach))
	approachArc := openArc(approach)
	releaseArc := openArc(release)
	wristTarget = wristTarget.add(openVector{-.043*approachArc - .055*releaseArc, .064*approachArc + .034*releaseArc, .025 * approachArc})
	if push {
		follow := gestureWeight(u, releaseAt, .61, .65, .82)
		wristTarget = wristTarget.add(openVector{.012 * follow, .014 * follow, .055 * follow})
	}
	shoulder := openWorld(pose, "rightUpperArm", openVector{})
	axis := wristTarget.sub(shoulder)
	upper := bonesByName["rightUpperArm"].Rest[1] - bonesByName["rightLowerArm"].Rest[1]
	lower := bonesByName["rightLowerArm"].Rest[1] - bonesByName["rightHand"].Rest[1]
	d := min(math.Sqrt(axis.dot(axis)), upper+lower-.0001)
	direction := axis.unit()
	// The projected pole bends the elbow down and away from the door.
	pole := openVector{-.63 - .14*shift, -.72, .14}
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
	if push {
		setGrip(pose, "right", .56*gestureWeight(u, .17, .255, .49, .57))
	} else {
		setGrip(pose, "right", .78*gestureWeight(u, .225, .32, .775, .84))
	}
	return pose
}

func openArc(u float64) float64 {
	h := 4 * u * (1 - u)
	return h * h
}
