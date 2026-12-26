package movement

// A quiet breath starts in the lower torso. The rib cage follows, the
// clavicles rise last, and the arms hang with a slight bend throughout.
// The short inhale and longer release share the same relaxed endpoints.
func breathingPose(u float64) map[string]Key {
	abdomen := gestureWeight(u, 0, .36, .37, .91)
	ribs := gestureWeight(u, .035, .4, .42, .94)
	shoulders := gestureWeight(u, .09, .435, .45, .97)
	release := gestureWeight(u, .43, .71, .73, 1)
	// A small pelvic shift offsets the rise of the chest. Keep the gaze
	// steady as the spine extends and settles.
	sway := .006*abdomen - .003*release
	pose := map[string]Key{
		"hips":       {X: sway, Y: -.013 + .002*abdomen, Z: -.004 * abdomen, Pitch: -.55 * abdomen, Roll: .4 * abdomen},
		"spine":      {Pitch: 1.2 + 1.45*abdomen, Roll: -.48 * abdomen},
		"chest":      {Pitch: -.35 - .68*ribs, Yaw: .45 * ribs},
		"upperChest": {Pitch: -.4 - .63*ribs, Roll: -.3 * release},
		"neck":       {Pitch: -.45 + .48*shoulders, Yaw: -.42 * ribs},
		"head":       {Pitch: .36 * release, Roll: .21 * release},
	}
	for i, side := range []string{"left", "right"} {
		sign := 1 - 2*float64(i)
		rise := (1.35 + .15*sign) * shoulders
		pose[side+"Shoulder"] = Key{Roll: sign * rise, Yaw: sign * .8 * shoulders}
		pose[side+"UpperArm"] = Key{Pitch: 2 + sign - .4*ribs, Roll: sign * (5.5 - rise*.83)}
		pose[side+"LowerArm"] = Key{Pitch: -12 + sign - 1.1*shoulders, Yaw: -6 * sign}
		pose[side+"Hand"] = Key{Pitch: 3 + .55*release, Roll: -2 * sign}
		setGrip(pose, side, .19+.014*sign+.012*release)
	}
	return pose
}
