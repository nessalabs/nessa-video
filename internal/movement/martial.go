package movement

import (
	"fmt"
	"math"
)

func martialPose(name string, u float64, rest map[string][3]float64) (map[string]Key, error) {
	if math.IsNaN(u) {
		return nil, fmt.Errorf("invalid %s phase", name)
	}
	legs, err := humanLegs(rest)
	if err != nil {
		return nil, err
	}
	var tracks map[string][]performanceCue
	var feet [2]Key
	scale := (legs[0].thigh + legs[0].shin + legs[1].thigh + legs[1].shin) / 1.74
	switch name {
	case "karate":
		tracks = karatePerformance
		feet[0] = samplePerformance(karateLeadFoot, u)
		feet[0].X *= scale
		feet[0].Y *= scale
		feet[0].Z *= scale
	case "taekwondo":
		tracks = taekwondoPerformance
		feet[0].Yaw = -48 * gestureWeight(u, .16, .46, .63, .90)
	default:
		return nil, fmt.Errorf("unsupported martial motion %s", name)
	}
	pose := sampleCues(tracks, u)
	root := pose["hips"]
	root.X *= scale
	root.Y *= scale
	root.Z *= scale
	pose["hips"] = root
	if err := groundLegs(pose, rest["hips"], legs, feet); err != nil {
		return nil, err
	}
	if name == "taekwondo" {
		// Keep the support leg from the contact solve. Forward kinematics
		// let the kicking ankle rise above the hip without changing lengths.
		flight := gestureWeight(u, .23, .38, .66, .79)
		if flight > 0 {
			taekwondoKick(pose, legs[1], u, flight)
		}
	}
	grip := gestureWeight(u, 0, .18, .8, 1)
	if name == "taekwondo" {
		grip *= .72
	}
	setGrip(pose, "left", grip)
	setGrip(pose, "right", grip)
	return pose, nil
}

func taekwondoKick(pose map[string]Key, leg humanLeg, u, flight float64) {
	blend := func(rest, kick Key) Key {
		rest.Pitch += flight * (kick.Pitch - rest.Pitch)
		rest.Yaw += flight * (kick.Yaw - rest.Yaw)
		rest.Roll += flight * (kick.Roll - rest.Roll)
		return rest
	}
	hip := blend(pose["rightUpperLeg"], samplePerformance(taekwondoThigh, u))
	v := rotatedOffset(hip, [3]float64{0, -leg.thigh, 0})
	knee := blend(pose["rightLowerLeg"], samplePerformance(taekwondoShin, u))
	knee.X, knee.Y, knee.Z = hip.X+v[0], hip.Y+v[1]+leg.thigh, hip.Z+v[2]
	v = rotatedOffset(knee, [3]float64{0, -leg.shin, 0})
	foot := blend(pose["rightFoot"], samplePerformance(taekwondoInstep, u))
	foot.X, foot.Y, foot.Z = knee.X+v[0], knee.Y+v[1]+leg.shin, knee.Z+v[2]
	pose["rightUpperLeg"], pose["rightLowerLeg"], pose["rightFoot"] = hip, knee, foot
}

// The staged kata phrase opens into a planted stance. The pelvis turns
// through the two arm accents before the lead shoe returns to its mark.
// Reverse-punch reference: doi:10.1038/s41597-021-00801-5.
var karatePerformance = map[string][]performanceCue{
	"hips": {
		hips(0, 0, 0, 0, 0, 0, 0),
		hips(.12, -.034, -.067, -.025, 0, -13, 1),
		hips(.28, .016, -.135, .139, 2, -26, -2),
		hips(.38, .017, -.132, .141, 1, -26, -2),
		hips(.49, .020, -.122, .180, 3, 13, -2),
		hips(.55, .018, -.123, .175, 2, 12, -2),
		hips(.65, .017, -.125, .181, 3, -14, -2),
		hips(.72, .017, -.126, .171, 2, -13, -2),
		hips(.84, -.036, -.076, .035, 1, -7, 1),
		hips(1, 0, 0, 0, 0, 0, 0),
	},
	"spine": {
		turn(0, 0, 0, 0), turn(.13, 0, 9, 1), turn(.28, 2, 7, -2),
		turn(.40, 0, 3, -1), turn(.49, 2, 6, 0), turn(.65, 2, -7, 1), turn(1, 0, 0, 0),
	},
	"chest": {
		turn(0, 0, 0, 0), turn(.18, 0, 13, 0), turn(.28, 0, 5, 0),
		turn(.40, -1, 2, 0), turn(.49, 3, 6, 1), turn(.55, 3, 5, 0),
		turn(.65, 3, -7, -1), turn(.72, 3, -6, 0), turn(1, 0, 0, 0),
	},
	"neck": {
		turn(0, 0, 0, 0), turn(.28, -3, 12, 3), turn(.40, 0, 12, 0),
		turn(.49, -5, -16, 1), turn(.55, -5, -15, 1),
		turn(.65, -5, 17, 1), turn(.72, -4, 17, 0), turn(1, 0, 0, 0),
	},
	"leftUpperArm": {
		turn(0, 0, 0, 0), turn(.12, -30, -34, 9),
		turn(.27, -91, 20, 34), turn(.35, -89, 19, 34),
		turn(.48, 18, 4, 12), turn(.53, 18, 3, 11),
		turn(.66, -85, 19, 0), turn(.72, -83, 18, 1),
		turn(.82, -18, 2, 7), turn(1, 0, 0, 0),
	},
	"leftLowerArm": {
		turn(0, 0, 0, 0), turn(.12, -102, -7, 0),
		turn(.27, -105, -10, -22), turn(.35, -105, -10, -22),
		turn(.48, -101, 6, -5), turn(.53, -101, 6, -5),
		turn(.66, -7, 3, -3), turn(.72, -8, 3, -3),
		turn(.83, -78, 0, 0), turn(1, 0, 0, 0),
	},
	"leftHand": {
		turn(0, 0, 0, 0), turn(.27, 3, -7, 4), turn(.48, 0, -19, 4),
		turn(.66, 2, 0, -8), turn(.72, 2, 0, -8), turn(1, 0, 0, 0),
	},
	"rightUpperArm": {
		turn(0, 0, 0, 0), turn(.13, -12, 15, -9),
		turn(.28, 18, -5, -12), turn(.39, 21, -6, -12),
		turn(.49, -85, -20, 0), turn(.55, -83, -20, -1),
		turn(.64, 18, -4, -12), turn(.73, 18, -4, -12), turn(1, 0, 0, 0),
	},
	"rightLowerArm": {
		turn(0, 0, 0, 0), turn(.13, -95, 0, 6),
		turn(.28, -101, -6, 6), turn(.39, -106, -6, 6),
		turn(.49, -7, -5, 2), turn(.55, -8, -5, 2),
		turn(.64, -103, -6, 6), turn(.73, -100, -6, 6), turn(1, 0, 0, 0),
	},
	"rightHand": {
		turn(0, 0, 0, 0), turn(.28, 0, 18, -3), turn(.39, 0, 18, -3),
		turn(.49, 2, 0, 8), turn(.55, 2, 0, 8), turn(.64, 0, 18, -3), turn(1, 0, 0, 0),
	},
}

var karateLeadFoot = []performanceCue{
	hips(0, 0, 0, 0, 0, 0, 0),
	hips(.12, 0, 0, 0, 0, 0, 0),
	hips(.195, .035, .065, .20, 0, 4, 0),
	hips(.275, .069, 0, .43, 0, 8, 0),
	hips(.76, .069, 0, .43, 0, 8, 0),
	hips(.845, .037, .066, .22, 0, 4, 0),
	hips(.945, 0, 0, 0, 0, 0, 0),
	hips(1, 0, 0, 0, 0, 0, 0),
}

// The high roundhouse has a chamber, quick extension and recoil. The
// supporting shoe pivots under a counter-lean as the pelvis opens.
// Roundhouse kinematics reference: doi:10.1371/journal.pone.0182645.
var taekwondoPerformance = map[string][]performanceCue{
	"hips": {
		hips(0, 0, 0, 0, 0, 0, 0),
		hips(.16, .049, -.065, -.025, 1, -11, -2),
		hips(.30, .105, -.053, -.012, 0, -19, -5),
		hips(.43, .123, -.029, .020, -4, -34, -8),
		hips(.53, .122, -.018, .073, -7, -57, -11),
		hips(.59, .120, -.027, .057, -6, -48, -9),
		hips(.71, .090, -.055, .013, 0, -22, -5),
		hips(.82, .038, -.081, -.016, 1, -8, -2),
		hips(1, 0, 0, 0, 0, 0, 0),
	},
	"spine": {turn(0, 0, 0, 0), turn(.21, 2, 3, -3), turn(.43, -5, 7, -6), turn(.53, -9, 10, -9), turn(.73, -3, 5, -3), turn(1, 0, 0, 0)},
	"chest": {turn(0, 0, 0, 0), turn(.23, 1, 10, -1), turn(.43, -3, 9, -4), turn(.53, -4, 10, -6), turn(.76, 1, 6, 1), turn(1, 0, 0, 0)},
	"neck":  {turn(0, 0, 0, 0), turn(.32, 2, 9, 2), turn(.43, 8, 16, 8), turn(.53, 12, 25, 13), turn(.72, 3, 9, 5), turn(1, 0, 0, 0)},
	"head":  {turn(0, 0, 0, 0), turn(.43, 4, 5, 5), turn(.53, 7, 9, 8), turn(.71, 2, 4, 4), turn(1, 0, 0, 0)},
	"leftUpperArm": {
		turn(0, 0, 0, 0), turn(.18, -36, -12, 13), turn(.38, -49, -16, 14),
		turn(.53, -51, -28, 12), turn(.66, -43, -14, 11), turn(.83, -30, -8, 8), turn(1, 0, 0, 0),
	},
	"leftLowerArm": {
		turn(0, 0, 0, 0), turn(.18, -115, 2, -9), turn(.38, -116, 4, -12),
		turn(.53, -109, 7, -16), turn(.67, -112, 2, -10), turn(.82, -91, 0, -5), turn(1, 0, 0, 0),
	},
	"rightUpperArm": {
		turn(0, 0, 0, 0), turn(.18, -30, 15, -16), turn(.39, -28, 19, -22),
		turn(.53, 30, 7, -34), turn(.61, 24, 8, -28), turn(.76, -25, 14, -14), turn(1, 0, 0, 0),
	},
	"rightLowerArm": {
		turn(0, 0, 0, 0), turn(.18, -106, 3, 11), turn(.39, -106, 6, 8),
		turn(.53, -29, 0, 8), turn(.62, -46, 0, 8), turn(.77, -101, 3, 8), turn(1, 0, 0, 0),
	},
}

var taekwondoThigh = []performanceCue{
	turn(.23, -42, -10, -8), turn(.39, -104, -37, -12),
	turn(.46, -120, -33, -10), turn(.53, -126, -15, -6),
	turn(.64, -108, -31, -12), turn(.79, -42, -10, -8),
}

var taekwondoShin = []performanceCue{
	turn(.23, 38, -10, -8), turn(.39, 18, -39, -11),
	turn(.46, -10, -37, -8), turn(.53, -118, -9, -4),
	turn(.64, 14, -33, -10), turn(.79, 38, -10, -8),
}

var taekwondoInstep = []performanceCue{
	turn(.23, 12, -10, 0), turn(.39, 36, -37, -10),
	turn(.46, 23, -31, -12), turn(.53, -43, -23, -16),
	turn(.64, 31, -31, -9), turn(.79, 12, -10, 0),
}
