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
		setGrip(pose, "left", .18)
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

// A head turn leads the lift. A short accent breaks the hold, then the
// shoulder settles before the wrist and prop come down.
var shootPerformance = map[string][]performanceCue{
	"hips": {
		hips(0, 0, -.018, 0, 0, 0, 0),
		hips(.25, -.018, -.034, -.012, 0, -4, 0),
		hips(.46, -.012, -.028, .026, 2, 1, 0),
		hips(.61, -.009, -.034, .010, -1, 1, 0),
		hips(.78, -.008, -.024, .019, 0, 1, 0),
		hips(1, 0, -.018, 0, 0, 0, 0),
	},
	"chest": {
		turn(0, 0, 0, 0),
		turn(.23, -3, -4, -2),
		turn(.45, 2, 3, 1),
		turn(.60, -9, 1, -2),
		turn(.72, 1, 2, 0),
		turn(1, 0, 0, 0),
	},
	"neck": {
		turn(0, 5, -8, 1),
		turn(.12, -1, -3, -2),
		turn(.42, 1, -4, -3),
		turn(.62, 3, -3, 0),
		turn(.79, 1, -3, 0),
		turn(1, 5, -8, 1),
	},
	"rightShoulder": {
		turn(0, 0, 0, 0),
		turn(.28, 0, 2, -3),
		turn(.44, 1, 3, -4),
		turn(.60, -6, -2, -4),
		turn(.76, 0, 1, -2),
		turn(1, 0, 0, 0),
	},
	"rightUpperArm": {
		turn(0, -8, 0, -8),
		turn(.24, -24, 2, -12),
		turn(.42, -71, 1, -9),
		turn(.55, -73, 1, -8),
		turn(.59, -77, 1, -9),
		turn(.66, -72, 1, -8),
		turn(.78, -63, 2, -9),
		turn(1, -8, 0, -8),
	},
	"rightLowerArm": {
		turn(0, -17, 0, 0),
		turn(.23, -48, 0, 0),
		turn(.43, -23, 0, 0),
		turn(.55, -20, 0, 0),
		turn(.59, -27, 0, 0),
		turn(.68, -22, 0, 0),
		turn(.81, -25, 0, 0),
		turn(1, -17, 0, 0),
	},
	"rightHand": {
		turn(0, 14, 0, 0),
		turn(.26, 11, 0, 3),
		turn(.43, 8, 2, 3),
		turn(.55, 8, 2, 3),
		turn(.585, -5, 0, 3),
		turn(.67, 8, 2, 3),
		turn(.84, 13, 0, 1),
		turn(1, 14, 0, 0),
	},
	"leftUpperArm": {
		turn(0, -5, 0, 8),
		turn(.29, 7, 0, 14),
		turn(.45, 4, 0, 12),
		turn(.65, 7, -2, 15),
		turn(1, -5, 0, 8),
	},
	"leftLowerArm": {turn(0, -9, 0, 0), turn(.40, -19, 0, 0), turn(.70, -24, 0, 0), turn(1, -9, 0, 0)},
}

// The left side holds the prop silhouette while the free hand opens and
// sweeps away. The gesture resolves through separate hand and torso arcs.
var archeryPerformance = map[string][]performanceCue{
	"hips": {
		hips(0, 0, -.026, 0, 0, -5, 0),
		hips(.19, .024, -.045, -.005, 0, -11, -2),
		hips(.44, -.022, -.039, .006, 1, -17, 1),
		hips(.65, -.028, -.037, .010, 1, -19, 1),
		hips(.76, -.017, -.044, .018, 2, -15, 0),
		hips(1, 0, -.026, 0, 0, -5, 0),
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
		turn(0, -10, 0, -8),
		turn(.25, -43, 51, -17),
		turn(.48, -58, 59, -32),
		turn(.65, -57, 55, -34),
		turn(.72, -53, 15, -49),
		turn(.84, -21, 8, -27),
		turn(1, -10, 0, -8),
	},
	"rightLowerArm": {
		turn(0, -12, 0, 0),
		turn(.25, -72, 10, 0),
		turn(.46, -108, 10, 0),
		turn(.65, -112, 9, 0),
		turn(.72, -93, -10, 0),
		turn(.86, -40, -7, 0),
		turn(1, -12, 0, 0),
	},
	"rightHand": {
		turn(0, 0, 0, 0),
		turn(.24, 18, 8, 8),
		turn(.46, 35, 10, 12),
		turn(.65, 38, 10, 12),
		turn(.72, 9, -15, -9),
		turn(.85, -4, -7, -7),
		turn(1, 0, 0, 0),
	},
}
