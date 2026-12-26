package movement

import "math"

// gesturePose samples a stationary action in the humanoid's bind space.
// The lower-body solver keeps the shoes planted through weight shifts.
func gesturePose(action string, u float64) map[string]Key {
	if math.IsNaN(u) {
		return nil
	}
	var tracks map[string][]performanceCue
	switch action {
	case "point":
		tracks = pointPerformance
	case "listen":
		tracks = listenPerformance
	case "peek":
		tracks = peekPerformance
	case "high-five":
		tracks = highFivePerformance
	default:
		return nil
	}
	u = min(1, max(0, u))
	pose := sampleCues(tracks, u)
	if action == "point" {
		// The other fingers close as the index straightens.
		weight := gestureWeight(u, .11, .47, .72, .96)
		setGrip(pose, "right", .2+.58*weight)
		for _, link := range []string{"Proximal", "Intermediate", "Distal"} {
			name := "rightIndex" + link
			key := pose[name]
			key.Roll *= 1 - weight
			pose[name] = key
		}
	}
	if action == "high-five" {
		open := gestureWeight(u, .08, .40, .67, .96)
		setGrip(pose, "right", .17*(1-open))
	}
	return pose
}

// The gaze acquires the target before the index travels into alignment.
// Reference: Human pointing motion during interaction with an autonomous
// blimp, doi:10.1038/s41598-022-15016-w.
var pointPerformance = map[string][]performanceCue{
	"hips": {
		hips(0, 0, -.016, 0, 0, 0, 0),
		hips(.31, -.010, -.031, -.003, 0, 1, 0),
		hips(.53, -.015, -.022, .035, 2, 4, 0),
		hips(.69, -.014, -.022, .032, 2, 4, 0),
		hips(.81, -.010, -.026, .018, 0, 2, 0),
		hips(1, 0, -.016, 0, 0, 0, 0),
	},
	"spine":         {turn(0, 0, 0, 0), turn(.31, 0, 1, 0), turn(.53, 1, 2, 0), turn(.69, 1, 2, 0), turn(.81, 0, 1, 0), turn(1, 0, 0, 0)},
	"chest":         {turn(0, 0, 0, 0), turn(.31, 0, -1, -1), turn(.53, 3, 3, 0), turn(.69, 2, 3, 0), turn(.81, 1, 1, 0), turn(1, 0, 0, 0)},
	"neck":          {turn(0, 0, -8, 0), turn(.13, -1, 1, 1), turn(.37, -1, -6, -1), turn(.63, 1, -6, -1), turn(.85, 0, -8, 0), turn(1, 0, -8, 0)},
	"head":          {turn(0, 0, 0, 0), turn(.20, 2, 2, 0), turn(.45, -1, -3, 0), turn(.72, 1, -3, 0), turn(.91, 0, 0, 0)},
	"leftEye":       {turn(0, 0, -3, 0), turn(.08, 1, 7, 0), turn(.27, 0, 0, 0), turn(.87, 0, -3, 0)},
	"rightEye":      {turn(0, 0, -3, 0), turn(.08, 1, 7, 0), turn(.27, 0, 0, 0), turn(.87, 0, -3, 0)},
	"rightShoulder": {turn(0, 0, 0, 0), turn(.31, 0, 0, -3), turn(.53, 0, 5, -3), turn(.69, 0, 4, -3), turn(.81, 0, 2, -2), turn(1, 0, 0, 0)},
	"rightUpperArm": {
		turn(0, 0, 0, -6),
		turn(.12, 3, 4, -8),
		turn(.31, -17.2, 27.3, -37.4),
		turn(.53, -51.6, -4.8, -35.3),
		turn(.69, -50.8, -3.2, -35.3),
		turn(.81, -16.3, 21.7, -38.1),
		turn(1, 0, 0, -6),
	},
	"rightLowerArm": {
		turn(0, -9, 0, 0),
		turn(.14, -27, 0, -4),
		turn(.31, -113.7, -18, -35.2),
		turn(.53, -85.3, 6.2, -52.7),
		turn(.69, -85.6, 6.3, -54.8),
		turn(.81, -114.1, -27.6, -46),
		turn(1, -9, 0, 0),
	},
	"rightHand": {
		turn(0, 0, 0, 0),
		turn(.22, 14, -5, 17),
		turn(.31, 54.2, -15.5, 39.1),
		turn(.53, 35.6, -7.1, 30.5),
		turn(.69, 35.2, -7.6, 32.2),
		turn(.81, 52.3, -16.7, 45.7),
		turn(1, 0, 0, 0),
	},
}

var listenPerformance = map[string][]performanceCue{
	// Turn one ear toward the speaker, then nod subtly at the end of the hold.
	"hips": {
		hips(0, 0, -.016, 0, 0, 0, 0),
		hips(.13, -.009, -.020, 0, 0, 0, 0),
		hips(.38, -.036, -.030, .025, 2, 0, 0),
		hips(.72, -.035, -.026, .026, 2, 0, 0),
		hips(1, 0, -.016, 0, 0, 0, 0),
	},
	"spine": {turn(0, 0, 0, 0), turn(.32, 4, -1, 3), turn(.70, 4, -1, 3), turn(1, 0, 0, 0)},
	"chest": {turn(0, 0, 0, 0), turn(.30, 3, -5, 2), turn(.58, 4, -4, 2), turn(.77, 3, -3, 2), turn(1, 0, 0, 0)},
	"neck": {
		turn(0, 0, 0, 0),
		turn(.14, -3, -13, 5),
		turn(.38, -5, -18, 8),
		turn(.65, -5, -17, 8),
		turn(.76, -1, -16, 6),
		turn(.86, -3, -10, 4),
		turn(1, 0, 0, 0),
	},
	"head":          {turn(0, 0, 0, 0), turn(.23, -1, -10, 6), turn(.51, -1, -10, 6), turn(.70, 4, -8, 5), turn(.81, 0, -5, 4), turn(1, 0, 0, 0)},
	"rightEye":      {turn(0, 0, 0, 0), turn(.09, 0, -13, 0), turn(.25, 0, 7, 0), turn(.74, 1, 8, 0), turn(1, 0, 0, 0)},
	"leftEye":       {turn(0, 0, 0, 0), turn(.09, 0, -13, 0), turn(.25, 0, 7, 0), turn(.74, 1, 8, 0), turn(1, 0, 0, 0)},
	"rightShoulder": {turn(0, 0, 0, 0), turn(.42, 0, -1, -4), turn(.76, 0, -1, -3), turn(1, 0, 0, 0)},
	"rightUpperArm": {turn(0, 0, 0, -5), turn(.39, -9, -4, -8), turn(.72, -7, -3, -8), turn(1, 0, 0, -5)},
	"leftUpperArm":  {turn(0, -3, 0, 5), turn(.43, 4, 0, 7), turn(.73, 2, 0, 6), turn(1, -3, 0, 5)},
}

var peekPerformance = map[string][]performanceCue{
	// The head clears a cover edge toward the actor's left before the chest.
	"hips": {
		hips(0, 0, -.024, 0, 0, 0, 0),
		hips(.18, -.013, -.049, -.014, 0, -3, 0),
		hips(.40, .056, -.078, .008, 1, 4, -4),
		hips(.57, .078, -.072, .026, 1, 6, -5),
		hips(.72, .055, -.066, .016, 1, 4, -4),
		hips(.88, -.008, -.040, -.01, 0, -1, 0),
		hips(1, 0, -.024, 0, 0, 0, 0),
	},
	"spine": {
		turn(0, 0, 0, 0),
		turn(.17, 1, 0, .8),
		turn(.36, 4, 1, -9),
		turn(.52, 6, 2, -11),
		turn(.68, 5, 2, -9),
		turn(.88, 2, 0, 3),
		turn(1, 0, 0, 0),
	},
	"chest": {
		turn(0, 0, 0, 0),
		turn(.20, -2, -4, -2.5),
		turn(.40, 3, 3, -8),
		turn(.55, 3, 4, -9),
		turn(.69, 2, 2, -6),
		turn(.88, 0, 0, 2),
		turn(1, 0, 0, 0),
	},
	"neck": {
		turn(0, 0, 0, 0),
		turn(.19, 1, 7, -18),
		turn(.36, -3, 12, -12),
		turn(.54, -3, 12, -3),
		turn(.68, 0, 9, -5),
		turn(.88, 0, -1, 1),
		turn(1, 0, 0, 0),
	},
	"head": {
		turn(0, 0, 0, 0),
		turn(.19, 0, 10, -5),
		turn(.36, -2, 15, 5),
		turn(.55, 0, 8, 15),
		turn(.67, -1, -6, 12),
		turn(.80, 0, -4, 7),
		turn(1, 0, 0, 0),
	},
	"leftEye":       {turn(0, 0, 0, 0), turn(.09, 0, 10, 0), turn(.36, 0, 8, 0), turn(.60, 0, -5, 0), turn(.71, 0, -8, 0), turn(.93, 0, 0, 0)},
	"rightEye":      {turn(0, 0, 0, 0), turn(.09, 0, 10, 0), turn(.36, 0, 8, 0), turn(.60, 0, -5, 0), turn(.71, 0, -8, 0), turn(.93, 0, 0, 0)},
	"leftUpperArm":  {turn(0, -3, 0, 6), turn(.21, -4, -4, 9), turn(.49, 12, 5, 8), turn(.68, 10, 4, 8), turn(.88, -3, 0, 7), turn(1, -3, 0, 6)},
	"rightUpperArm": {turn(0, 0, 0, -6), turn(.24, -10, 1, -9), turn(.51, -17, 3, -9), turn(.72, -13, 1, -9), turn(1, 0, 0, -6)},
	"leftLowerArm":  {turn(0, -9, 0, 0), turn(.39, -13, 0, 0), turn(.61, -17, 0, 0), turn(1, -9, 0, 0)},
	"rightLowerArm": {turn(0, -7, 0, 0), turn(.35, -23, 0, 0), turn(.59, -31, 0, 0), turn(.78, -19, 0, 0), turn(1, -7, 0, 0)},
}

// Same action on both actors. At .56 the palm's bind-space center
// (+.014,-.047,0) from the wrist reaches model-space (-.20,1.68,.43).
// A 180-degree facing pair centered at (+.20,0,-.43), (-.20,0,.43)
// therefore meets at the midpoint with opposing palm normals.
var highFivePerformance = map[string][]performanceCue{
	"hips": {
		hips(0, 0, -.016, 0, 0, 0, 0),
		hips(.15, -.013, -.028, -.009, 0, -3, 0),
		hips(.32, -.025, -.041, -.015, 0, -5, 0),
		hips(.47, -.021, -.027, .016, 2, 3, 0),
		hips(.56, -.019, -.022, .053, 3, 5, 0),
		hips(.64, -.016, -.025, .048, 3, 5, 0),
		hips(.79, -.013, -.025, .017, 0, 2, 0),
		hips(1, 0, -.016, 0, 0, 0, 0),
	},
	"spine": {
		turn(0, 0, 0, 0),
		turn(.32, 0, -1, 0),
		turn(.47, 1, 2, 0),
		turn(.56, 1, 2, 0),
		turn(.64, 1, 2, 0),
		turn(.79, 0, 1, 0),
		turn(1, 0, 0, 0),
	},
	"chest": {
		turn(0, 0, 0, 0),
		turn(.32, -2, -2, -2),
		turn(.47, 3, 3, -1),
		turn(.56, 5, 4, 0),
		turn(.64, 4, 3, 0),
		turn(.79, 2, 1, 0),
		turn(1, 0, 0, 0),
	},
	"neck": {turn(0, 0, 0, 0), turn(.19, -4, -4, 0), turn(.47, -3, -4, 0), turn(.59, -6, -5, 0), turn(.73, -3, -3, 0), turn(1, 0, 0, 0)},
	"head": {turn(0, 0, 0, 0), turn(.26, -2, 2, 0), turn(.46, -4, -3, -1), turn(.62, -3, -3, -1), turn(.78, 3, 0, 1), turn(1, 0, 0, 0)},
	"rightShoulder": {
		turn(0, 0, 0, 0),
		turn(.32, -1, -2, -4),
		turn(.47, 0, 6, -4),
		turn(.56, 0, 7, -3),
		turn(.64, 0, 6, -3),
		turn(.79, 0, 2, -3),
		turn(1, 0, 0, 0),
	},
	"rightUpperArm": {
		turn(0, 0, 0, -6),
		turn(.13, -5, 2, -9),
		turn(.32, -44, -3.6, -28),
		turn(.47, -59, -33.3, -30.1),
		turn(.56, -70.4, -39.7, -32),
		turn(.64, -67.1, -42, -31),
		turn(.79, -22.1, -6.6, -33.9),
		turn(1, 0, 0, -6),
	},
	"rightLowerArm": {
		turn(0, -8, 0, 0),
		turn(.15, -26, -4, -6),
		turn(.32, -104.2, -27.7, -61.5),
		turn(.47, -102.2, -27.5, -65),
		turn(.56, -98.8, -24, -69.1),
		turn(.64, -101.9, -32.4, -68.5),
		turn(.79, -103.6, -50.5, -72.5),
		turn(1, -8, 0, 0),
	},
	"rightHand": {
		turn(0, 0, 0, 0),
		turn(.17, 8, 2, 2),
		turn(.32, 28.7, 2.3, -2.7),
		turn(.47, 34.7, -.6, 8.1),
		turn(.56, 36.4, -.8, 8.1),
		turn(.64, 37.4, 1.3, 2.1),
		turn(.79, 37.2, .1, 8.1),
		turn(1, 0, 0, 0),
	},
	"leftUpperArm": {turn(0, -4, 0, 6), turn(.25, 6, 3, 10), turn(.56, 9, 2, 9), turn(.78, 3, 1, 8), turn(1, -4, 0, 6)},
	"leftLowerArm": {turn(0, -10, 0, 0), turn(.34, -19, 0, 0), turn(.60, -22, 0, 0), turn(.79, -14, 0, 0), turn(1, -10, 0, 0)},
}
