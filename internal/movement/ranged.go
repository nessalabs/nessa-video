package movement

import "math"

// rangedPose samples prop pantomime on the grounded humanoid.
func rangedPose(name string, u float64) map[string]Key {
	if math.IsNaN(u) {
		return nil
	}
	u = min(1, max(0, u))
	switch name {
	case "shoot":
		pose := sampleCues(shootPerformance, u)
		setGrip(pose, "right", .68)
		setGrip(pose, "left", .18+.47*gestureWeight(u, .1, .32, .77, .95))
		// Mirror the arm arc to keep both hands together through recoil.
		for _, part := range []string{"UpperArm", "LowerArm", "Hand"} {
			k := pose["right"+part]
			k.Yaw, k.Roll = -k.Yaw, -k.Roll
			pose["left"+part] = k
		}
		return pose
	case "archery":
		pose := sampleCues(archeryPerformance, u)
		setGrip(pose, "left", .64)
		setGrip(pose, "right", .20+.43*gestureWeight(u, .16, .37, .65, .71))
		return pose
	default:
		return nil
	}
}

// The front foot lands before the arms extend. Hold the contact through
// the entire gesture, then lift it again to recover the common stance.
func rangedStep(name string, u float64) Key {
	reach := gestureWeight(u, .05, .25, .78, .97)
	lift := gestureWeight(u, .05, .13, .14, .25) + gestureWeight(u, .78, .86, .87, .97)
	x, z := .10, .21
	if name == "archery" {
		x, z = .19, .095
	}
	return Key{X: x * reach, Y: .052 * lift, Z: z * reach, Yaw: 12 * reach}
}

// Turn first, gather both arms, then extend. The prop rises before
// the shoulders absorb the accent and settles before the stance unwinds.
var shootPerformance = map[string][]performanceCue{
	"hips": {
		hips(0, 0, -.018, 0, 0, 0, 0), hips(.13, -.061, -.058, -.016, 1, -9, 0),
		hips(.34, .044, -.085, .072, 4, -8, -1), hips(.55, .048, -.074, .085, 4, -8, -1),
		hips(.63, .041, -.09, .065, 2, -9, -1), hips(.76, .057, -.072, .087, 4, -8, -1),
		hips(.87, -.035, -.058, .015, 2, -6, 0), hips(1, 0, -.018, 0, 0, 0, 0)},
	"spine": {
		turn(0, 0, 0, 0),
		turn(.28, 5, 5, 0),
		turn(.55, 5, 5, 0),
		turn(.61, 2, 5, 0),
		turn(.73, 5, 5, 0),
		turn(1, 0, 0, 0),
	},
	"chest": {
		turn(0, 0, 0, 0),
		turn(.26, 4, 3, 1),
		turn(.55, 3, 3, 1),
		turn(.60, 0, 3, 1),
		turn(.69, 3, 3, 1),
		turn(1, 0, 0, 0),
	},
	"neck": {
		turn(0, 5, -19, 1),
		turn(.12, -5, 4, -1),
		turn(.36, -9, 0, -3),
		turn(.58, -9, 0, -3),
		turn(.63, -5, 0, -2),
		turn(.8, -8, 0, -2),
		turn(1, 5, -19, 1),
	},
	"rightUpperArm": {
		turn(0, -8, 0, -8),
		turn(.19, -32, 24, -12),
		turn(.32, -61, 21, -15),
		turn(.44, -94, 19, -9),
		turn(.55, -94, 19, -9),
		turn(.75, -94, 19, -9),
		turn(.87, -42, 24, -13),
		turn(1, -8, 0, -8),
	},
	"rightLowerArm": {
		turn(0, -17, 0, 0),
		turn(.19, -73, 0, 0),
		turn(.32, -58, 0, 0),
		turn(.44, -28, 0, 0),
		turn(.55, -28, 0, 0),
		turn(.586, -37, 0, 0),
		turn(.66, -26, 0, 0),
		turn(.75, -28, 0, 0),
		turn(.87, -62, 0, 0),
		turn(1, -17, 0, 0),
	},
	"rightHand": {
		turn(0, 14, 0, 0),
		turn(.25, 14, -10, 0),
		turn(.44, 23, 53, 0),
		turn(.55, 23, 53, 0),
		turn(.58, 7, 53, 0),
		turn(.65, 24, 53, 0),
		turn(.75, 23, 53, 0),
		turn(1, 14, 0, 0),
	},
}

// The left side holds the prop silhouette while the free hand opens and
// sweeps away. The gesture resolves through separate hand and torso arcs.
var archeryPerformance = map[string][]performanceCue{
	"hips": {
		hips(0, 0, -.026, 0, 0, -5, 0),
		hips(.14, -.045, -.045, -.005, 0, -11, -2),
		hips(.44, .061, -.039, .006, 1, -17, 1),
		hips(.65, .068, -.037, .010, 1, -19, 1),
		hips(.76, .055, -.044, .018, 2, -15, 0),
		hips(.87, -.045, -.045, 0, 0, -9, 0), hips(1, 0, -.026, 0, 0, -5, 0),
	},
	"chest": {
		turn(0, 0, 0, 0),
		turn(.22, 1, -6, -3),
		turn(.45, -2, -10, 2),
		turn(.65, -2, -11, 2),
		turn(.74, -1, -16, 3),
		turn(1, 0, 0, 0),
	},
	"neck": {
		turn(0, 5, 5, 0),
		turn(.14, 0, 22, -2),
		turn(.43, -1, 45, -2),
		turn(.69, 0, 48, -3),
		turn(.83, 3, 34, -1),
		turn(1, 5, 5, 0),
	},
	"head": {
		turn(0, 0, 0, 0),
		turn(.21, -3, 7, 2),
		turn(.44, -1, 6, 2),
		turn(.7, 0, 6, 2),
		turn(.86, 4, 5, 0),
		turn(1, 0, 0, 0),
	},
	"leftShoulder": {
		turn(0, 0, 0, 0),
		turn(.27, 0, 8, 6),
		turn(.47, 0, 13, 5),
		turn(.71, 0, 12, 5),
		turn(1, 0, 0, 0),
	},
	"leftUpperArm": {
		turn(0, -13, 0, 12),
		turn(.24, -40, 12, 23),
		turn(.46, -74, 33, 14),
		turn(.66, -75, 35, 13),
		turn(.74, -74, 36, 12),
		turn(.85, -50, 22, 20),
		turn(1, -13, 0, 12),
	},
	"leftLowerArm": {
		turn(0, -23, 0, 0),
		turn(.26, -52, -1, 0),
		turn(.46, -18, 5, 0),
		turn(.66, -16, 5, 0),
		turn(.76, -16, 6, 0),
		turn(.86, -41, 3, 0),
		turn(1, -23, 0, 0),
	},
	"leftHand": {
		turn(0, -29, 17, -15),
		turn(.25, 12, 4, -8),
		turn(.46, 3, 0, -10),
		turn(.66, 3, 0, -10),
		turn(.75, 1, 0, -6),
		turn(.87, -5, 6, -10),
		turn(1, -29, 17, -15),
	},
	"rightShoulder": {
		turn(0, 0, 0, 0),
		turn(.25, 0, 10, -4),
		turn(.48, 0, 9, -7),
		turn(.7, 0, -6, -7),
		turn(1, 0, 0, 0),
	},
	"rightUpperArm": {
		turn(0, -10, 0, -8), turn(.25, -67, 50, 0), turn(.35, -76, 16, -41), turn(.49, -75, -39, -83), turn(.65, -87, -25, -70), turn(.72, -59, -35, -55), turn(.86, -26, -13, -29), turn(1, -10, 0, -8)},
	"rightLowerArm": {
		turn(0, -12, 0, 0),
		turn(.25, -37, 0, 0),
		turn(.35, -84, 0, 0),
		turn(.49, -125, 0, 0),
		turn(.65, -121, 0, 0),
		turn(.72, -141, 0, 0),
		turn(.86, -57, 0, 0),
		turn(1, -12, 0, 0),
	},
	"rightHand": {
		turn(0, 0, 0, 0),
		turn(.25, 8, 0, 0),
		turn(.49, 12, 3, 5),
		turn(.65, 12, 3, 5),
		turn(.73, -7, -10, -5),
		turn(1, 0, 0, 0),
	},
}
