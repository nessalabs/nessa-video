package movement

import "math"

type emotionPerformance struct {
	tracks map[string][]performanceCue
	gaze   []performanceCue
	left   []performanceCue
	right  []performanceCue
}

func emotionPose(name string, u float64) map[string]Key {
	performance, ok := emotionPerformances[name]
	if !ok || math.IsNaN(u) {
		return nil
	}
	u = min(1, max(0, u))
	pose := sampleCues(performance.tracks, u)
	gaze := samplePerformance(performance.gaze, u)
	pose["leftEye"], pose["rightEye"] = gaze, gaze
	for _, hand := range []struct {
		side  string
		sign  float64
		track []performanceCue
	}{
		{"left", 1, performance.left},
		{"right", -1, performance.right},
	} {
		shape := samplePerformance(hand.track, u)
		setGrip(pose, hand.side, shape.Pitch)
		// Spread at the knuckles. Curl still propagates down every finger.
		for finger, spread := range emotionFingerSpread {
			name := hand.side + finger + "Proximal"
			key := pose[name]
			key.Pitch = spread * shape.Yaw
			pose[name] = key
		}
		thumb := hand.side + "ThumbMetacarpal"
		key := pose[thumb]
		key.Roll += hand.sign * 15 * shape.Yaw
		pose[thumb] = key
	}
	return pose
}

func handShape(at, curl, spread float64) performanceCue {
	return turn(at, curl, spread, 0)
}

func emotionTrack(neutral Key, beats ...performanceCue) []performanceCue {
	track := make([]performanceCue, 0, len(beats)+2)
	track = append(track, performanceCue{at: 0, key: neutral})
	track = append(track, beats...)
	return append(track, performanceCue{at: 1, key: neutral})
}

var (
	emotionFingerSpread  = map[string]float64{"Index": -8, "Middle": -1, "Ring": 4, "Little": 11}
	emotionHips          = Key{Y: -.016}
	emotionLeftUpperArm  = Key{Pitch: -2, Roll: 6}
	emotionRightUpperArm = Key{Pitch: -2, Roll: -6}
	emotionLowerArm      = Key{Pitch: -9}
	emotionGrip          = Key{Pitch: .18}
)

// Body-action cues draw on Dael, Mortillaro and Scherer (10.1037/a0025737)
// and the moving point-light displays of Atkinson et al. (10.1068/p5096).
// The beats and angles are staged poses for the grounded Reel humanoid.
var emotionPerformances = map[string]emotionPerformance{
	"joy": {
		// Compress before the lift, then let the laugh travel back through the ribs.
		tracks: map[string][]performanceCue{
			"hips":          emotionTrack(emotionHips, hips(.16, -.011, -.042, .008, 2, -2, 1), hips(.36, .015, -.007, .023, -3, 3, -2), hips(.55, .013, -.025, .035, 1, 1, -2), hips(.65, .008, -.012, .027, -2, 2, -1), hips(.80, .003, -.023, .009, 1, 1, 0)),
			"spine":         emotionTrack(Key{}, turn(.17, 2.35, 0.0, 1.2), turn(.38, -2.35, 1.4, -1.2), turn(.55, 1.41, 0.7, -1.2), turn(.67, -1.41, 1.4, -0.6)),
			"chest":         emotionTrack(Key{}, turn(.20, 1.41, -2.1, 0.6), turn(.41, -3.76, 2.8, -1.2), turn(.56, 0.47, 1.4, -0.6), turn(.68, -2.35, 1.4, -0.6)),
			"upperChest":    emotionTrack(Key{}, turn(.24, 0.94, -1.4, 0.0), turn(.42, -2.35, 1.4, -1.2), turn(.56, 1.88, 0.7, 0.0), turn(.68, -1.88, 1.4, 0.0)),
			"neck":          emotionTrack(Key{}, turn(.13, -1.41, -2.1, -1.8), turn(.41, -2.82, -2.8, 2.4), turn(.56, 1.88, -1.4, 2.4), turn(.69, -1.41, -2.1, 1.2)),
			"head":          emotionTrack(Key{}, turn(.18, -1.88, -2.1, -1.2), turn(.42, -3.76, -4.2, 2.4), turn(.56, 2.82, -1.4, 1.2), turn(.68, -1.88, -2.1, 2.4)),
			"jaw":           emotionTrack(Key{}, turn(.20, 2, 0, 0), turn(.40, 14, 0, 0), turn(.54, 5, 0, 0), turn(.65, 11, 0, 0), turn(.80, 3, 0, 0)),
			"leftShoulder":  emotionTrack(Key{}, turn(.23, 1, 4, -2), turn(.38, -3, 8, 8), turn(.63, 0, 4, 5)),
			"rightShoulder": emotionTrack(Key{}, turn(.24, 1, -2, 2), turn(.43, -2, -6, -7), turn(.64, 0, -4, -4)),
			"leftUpperArm":  emotionTrack(emotionLeftUpperArm, turn(.18, 6, -3, 9), turn(.42, -39, 10, 69), turn(.62, -34, 7, 50), turn(.79, -15, 1, 27)),
			"rightUpperArm": emotionTrack(emotionRightUpperArm, turn(.19, 5, 3, -10), turn(.45, -33, -10, -58), turn(.63, -27, -8, -46), turn(.79, -13, -4, -24)),
			"leftLowerArm":  emotionTrack(emotionLowerArm, turn(.24, -23, -2, 0), turn(.45, -65, -15, 6), turn(.63, -48, -10, 3)),
			"rightLowerArm": emotionTrack(emotionLowerArm, turn(.25, -18, 2, 0), turn(.46, -54, 15, -5), turn(.64, -40, 10, -3)),
			"leftHand":      emotionTrack(Key{}, turn(.33, 3, -6, -5), turn(.48, 13, -14, -8), turn(.69, 5, -6, -4)),
			"rightHand":     emotionTrack(Key{}, turn(.34, 3, 6, 4), turn(.52, 12, 13, 7), turn(.69, 4, 5, 3)),
		},
		gaze:  emotionTrack(Key{}, turn(.09, -5, -5, 0), turn(.25, -2, -2, 0), turn(.46, 8, 4, 0), turn(.72, 0, 1, 0)),
		left:  emotionTrack(emotionGrip, handShape(.19, .32, 0), handShape(.45, .05, .86), handShape(.70, .10, .47)),
		right: emotionTrack(emotionGrip, handShape(.21, .29, 0), handShape(.48, .08, .66), handShape(.72, .11, .33)),
	},
	"sadness": {
		// Eyes fall first, then the weight sinks and the hands hang heavily.
		tracks: map[string][]performanceCue{
			"hips":          emotionTrack(emotionHips, hips(.26, -.005, -.028, -.008, 0, -1, 0), hips(.56, -.019, -.060, -.018, 3, -3, 1), hips(.75, -.021, -.055, -.013, 2, -3, 1)),
			"spine":         emotionTrack(Key{}, turn(.31, 5, -1, 1), turn(.58, 11, -2, 2), turn(.77, 8, -2, 1)),
			"chest":         emotionTrack(Key{}, turn(.28, 3, -1, 1), turn(.60, 10, -3, 2), turn(.79, 7, -2, 1)),
			"upperChest":    emotionTrack(Key{}, turn(.27, 2, 0, 0), turn(.59, 6, -2, 2), turn(.79, 4, -1, 1)),
			"neck":          emotionTrack(Key{}, turn(.21, 8, -2, 2), turn(.53, 13, -5, 4), turn(.71, 11, -4, 3)),
			"head":          emotionTrack(Key{}, turn(.20, 10, -4, 1), turn(.56, 15, -9, 4), turn(.72, 10, -6, 2), turn(.84, 1, -3, 1)),
			"jaw":           emotionTrack(Key{}, turn(.27, 1, 0, 0), turn(.46, 3, 0, 0), turn(.63, 1, 0, 0), turn(.77, 2, 0, 0)),
			"leftShoulder":  emotionTrack(Key{}, turn(.37, 1, 5, -3), turn(.62, 4, 14, -10), turn(.80, 3, 11, -7)),
			"rightShoulder": emotionTrack(Key{}, turn(.38, 1, -5, 3), turn(.63, 3, -12, 8), turn(.81, 2, -9, 6)),
			"leftUpperArm":  emotionTrack(emotionLeftUpperArm, turn(.39, -2, 3, 9), turn(.66, -3, 10, 12), turn(.81, -2, 7, 10)),
			"rightUpperArm": emotionTrack(emotionRightUpperArm, turn(.41, -4, -3, -9), turn(.67, -5, -7, -9), turn(.82, -3, -4, -7)),
			"leftLowerArm":  emotionTrack(emotionLowerArm, turn(.47, -6, -1, 0), turn(.70, -3, -3, 0), turn(.84, -6, -1, 0)),
			"rightLowerArm": emotionTrack(emotionLowerArm, turn(.45, -6, 1, 0), turn(.70, -5, 3, 0), turn(.84, -7, 1, 0)),
			"leftHand":      emotionTrack(Key{}, turn(.49, 3, 0, 0), turn(.70, 11, -3, 4)),
			"rightHand":     emotionTrack(Key{}, turn(.50, 3, 0, 0), turn(.71, 8, 3, -3)),
		},
		gaze:  emotionTrack(Key{}, turn(.14, 15, -6, 0), turn(.34, 10, -3, 0), turn(.61, 7, -4, 0), turn(.84, -3, -2, 0)),
		left:  emotionTrack(emotionGrip, handShape(.34, .25, 0), handShape(.65, .36, 0), handShape(.85, .28, 0)),
		right: emotionTrack(emotionGrip, handShape(.36, .21, 0), handShape(.67, .27, 0), handShape(.86, .22, 0)),
	},
	"fear": {
		// A quick recoil turns into a sustained crouch with hands shielding the chest.
		tracks: map[string][]performanceCue{
			"hips":          emotionTrack(emotionHips, hips(.19, -.013, -.039, -.061, -4, -3, 0), hips(.35, -.032, -.105, -.105, -5, -6, 2), hips(.65, -.034, -.098, -.093, -4, -6, 2), hips(.82, -.014, -.057, -.045, -2, -2, 1)),
			"spine":         emotionTrack(Key{}, turn(.18, -5, -2, 2), turn(.35, 6, -3, 3), turn(.63, 7, -4, 3), turn(.82, 3, -2, 1)),
			"chest":         emotionTrack(Key{}, turn(.17, -7, -2, 1), turn(.34, 9, -4, 2), turn(.63, 10, -4, 2), turn(.82, 5, -1, 1)),
			"upperChest":    emotionTrack(Key{}, turn(.16, -5, 0, 0), turn(.35, 8, -2, 1), turn(.64, 7, -2, 1)),
			"neck":          emotionTrack(Key{}, turn(.15, -9, 3, -2), turn(.32, -10, 8, -2), turn(.54, -6, 8, -3), turn(.68, -8, 6, -2)),
			"head":          emotionTrack(Key{}, turn(.14, -9, 5, -4), turn(.32, 5, 8, -5), turn(.53, 8, 4, -4), turn(.68, 4, 6, -3)),
			"jaw":           emotionTrack(Key{}, turn(.14, 13, 0, 0), turn(.33, 7, -1, 0), turn(.52, 8, 1, 0), turn(.71, 4, 0, 0)),
			"leftShoulder":  emotionTrack(Key{}, turn(.20, 0, -9, 11), turn(.34, 1, -17, 14), turn(.66, 1, -14, 12)),
			"rightShoulder": emotionTrack(Key{}, turn(.18, 0, 10, -10), turn(.32, 1, 17, -14), turn(.65, 1, 15, -12)),
			"leftUpperArm":  emotionTrack(emotionLeftUpperArm, turn(.22, -15, -4, 20), turn(.37, -28, 3, 18), turn(.66, -23, 2, 17), turn(.82, -12, 1, 13)),
			"rightUpperArm": emotionTrack(emotionRightUpperArm, turn(.20, -16, 0, -20), turn(.35, -33, 0, -16), turn(.64, -28, 0, -15), turn(.80, -13, 0, -12)),
			"leftLowerArm":  emotionTrack(emotionLowerArm, turn(.22, -46, 0, 0), turn(.38, -85.6, 32.6, 70.6), turn(.66, -80, 29, 63)),
			"rightLowerArm": emotionTrack(emotionLowerArm, turn(.20, -48, 0, 0), turn(.35, -95.7, -38.4, -56.8), turn(.65, -89, -34, -51)),
			"leftHand":      emotionTrack(Key{}, turn(.24, -3, -12, 3), turn(.40, -13, -41, 11), turn(.66, -10, -34, 9)),
			"rightHand":     emotionTrack(Key{}, turn(.22, -2, 10, -2), turn(.37, -10, 29, -9), turn(.65, -8, 25, -8)),
		},
		gaze:  emotionTrack(Key{}, turn(.075, -5, 10, 0), turn(.25, 5, 4, 0), turn(.48, 0, -6, 0), turn(.64, 3, 3, 0), turn(.80, 1, 2, 0)),
		left:  emotionTrack(emotionGrip, handShape(.20, .38, 0), handShape(.39, .22, .35), handShape(.68, .31, .20)),
		right: emotionTrack(emotionGrip, handShape(.18, .34, 0), handShape(.36, .17, .50), handShape(.67, .27, .25)),
	},
	"anger": {
		// Fix the gaze, clench, then drive the shoulders and sternum forward.
		tracks: map[string][]performanceCue{
			"hips":          emotionTrack(emotionHips, hips(.26, .006, -.032, -.014, -2, 2, 0), hips(.45, -.011, -.056, .087, 4, -5, -1), hips(.67, -.011, -.054, .077, 4, -3, -1), hips(.82, -.004, -.033, .037, 2, -1, 0)),
			"spine":         emotionTrack(Key{}, turn(.27, -3, 2, 1), turn(.46, 7, -4, 1), turn(.67, 6, -2, 1)),
			"chest":         emotionTrack(Key{}, turn(.28, -4, 4, 2), turn(.47, 8, -4, 1), turn(.68, 6, -2, 1)),
			"upperChest":    emotionTrack(Key{}, turn(.28, -3, 3, 2), turn(.48, 5, -2, 0), turn(.68, 3, -2, 0)),
			"neck":          emotionTrack(Key{}, turn(.18, 3, -3, 0), turn(.44, -5, 7, 0), turn(.66, -4, 5, 0)),
			"head":          emotionTrack(Key{}, turn(.20, 7, -4, -1), turn(.47, 1, 6, -1), turn(.63, 3, 5, -1), turn(.81, 2, 1, 0)),
			"jaw":           emotionTrack(Key{}, turn(.25, 0, 1, 0), turn(.45, 7, 0, 0), turn(.51, 4, -1, 0), turn(.57, 6, 0, 0), turn(.68, 0, -1, 0)),
			"leftShoulder":  emotionTrack(Key{}, turn(.27, -2, 8, 3), turn(.44, 1, -12, 5), turn(.67, 0, -9, 4)),
			"rightShoulder": emotionTrack(Key{}, turn(.28, -2, -9, -3), turn(.46, 1, 14, -6), turn(.68, 0, 11, -4)),
			"leftUpperArm":  emotionTrack(emotionLeftUpperArm, turn(.26, 10, 1, 21), turn(.46, -15, 10, 18), turn(.68, -11, 10, 16)),
			"rightUpperArm": emotionTrack(emotionRightUpperArm, turn(.27, 15, -1, -23), turn(.48, -21, -11, -19), turn(.69, -15, -10, -17)),
			"leftLowerArm":  emotionTrack(emotionLowerArm, turn(.29, -33, 0, 0), turn(.45, -38, 0, 5), turn(.68, -30, 0, 4)),
			"rightLowerArm": emotionTrack(emotionLowerArm, turn(.30, -39, 0, 0), turn(.47, -49, 0, -5), turn(.69, -37, 0, -4)),
			"leftHand":      emotionTrack(Key{}, turn(.29, -6, 4, 3), turn(.47, -12, 6, 6), turn(.69, -8, 3, 4)),
			"rightHand":     emotionTrack(Key{}, turn(.31, -8, -4, -3), turn(.48, -14, -5, -6), turn(.70, -9, -3, -4)),
		},
		gaze:  emotionTrack(Key{}, turn(.12, -5, 5, 0), turn(.27, -8, -1, 0), turn(.47, -13, 0, 0), turn(.67, -10, 0, 0)),
		left:  emotionTrack(emotionGrip, handShape(.16, .33, 0), handShape(.35, .94, 0), handShape(.67, .89, 0), handShape(.85, .48, 0)),
		right: emotionTrack(emotionGrip, handShape(.15, .41, 0), handShape(.36, .97, 0), handShape(.69, .93, 0), handShape(.87, .51, 0)),
	},
	"surprise": {
		// A small recoil follows the eyes. Counter-rotate the head as the
		// ribs lift so the gaze stays near the source of the surprise.
		tracks: map[string][]performanceCue{
			"hips":          emotionTrack(emotionHips, hips(.18, .002, -.018, -.007, -.5, 1, 0), hips(.30, .004, -.024, -.012, -.5, 1, 0), hips(.56, .003, -.021, -.004, 0, 1, 0)),
			"spine":         emotionTrack(Key{}, turn(.2, -1, 0, -.5), turn(.31, -1.5, .5, -.5), turn(.58, 0, 0, 0)),
			"chest":         emotionTrack(Key{}, turn(.18, -2, 0, .5), turn(.29, -2, .5, 0), turn(.52, .4, .5, 0)),
			"upperChest":    emotionTrack(Key{}, turn(.15, -1.5, 0, 0), turn(.29, -1, .5, 0), turn(.48, .3, 0, 0)),
			"neck":          emotionTrack(Key{}, turn(.11, -2.5, 1, 0), turn(.26, -1, 1, .5), turn(.46, .5, 0, .5)),
			"head":          emotionTrack(Key{}, turn(.1, -4, 1, 0), turn(.24, -.5, 0, .5), turn(.42, 1.5, -1, .5), turn(.62, .5, 0, 0)),
			"jaw":           emotionTrack(Key{}, turn(.15, 15, 0, 0), turn(.29, 19, 0, 0), turn(.46, 8, 0, 0), turn(.60, 2, 0, 0)),
			"leftShoulder":  emotionTrack(Key{}, turn(.17, -1, -3, 6), turn(.32, 1, -1, 4), turn(.54, 0, 0, 2)),
			"rightShoulder": emotionTrack(Key{}, turn(.18, -1, 3, -5), turn(.33, 1, 1, -4), turn(.55, 0, 0, -2)),
			"leftUpperArm":  emotionTrack(emotionLeftUpperArm, turn(.19, -14, 1, 18), turn(.34, -17, 3, 24), turn(.52, -10, 2, 16), turn(.70, -6, 1, 13)),
			"rightUpperArm": emotionTrack(emotionRightUpperArm, turn(.20, -16, -1, -17), turn(.35, -16, -3, -21), turn(.53, -9, -2, -15), turn(.71, -5, -1, -12)),
			"leftLowerArm":  emotionTrack(emotionLowerArm, turn(.19, -35, 0, 0), turn(.32, -77, -8, 5), turn(.51, -54, -5, 4), turn(.69, -22, 0, 0)),
			"rightLowerArm": emotionTrack(emotionLowerArm, turn(.20, -34, 0, 0), turn(.34, -67, 7, -5), turn(.53, -51, 5, -4), turn(.71, -21, 0, 0)),
			"leftHand":      emotionTrack(Key{}, turn(.22, 7, -8, 0), turn(.35, 25, -26, 12), turn(.55, 7, -8, 4)),
			"rightHand":     emotionTrack(Key{}, turn(.23, 8, 8, 0), turn(.36, 24, 25, -11), turn(.56, 7, 8, -4)),
		},
		gaze:  emotionTrack(Key{}, turn(.065, -3, 2, 0), turn(.22, 6, 0, 0), turn(.46, 0, 0, 0)),
		left:  emotionTrack(emotionGrip, handShape(.12, .18, 0), handShape(.34, .02, 1), handShape(.57, .12, .40), handShape(.74, .18, 0)),
		right: emotionTrack(emotionGrip, handShape(.13, .18, 0), handShape(.35, .03, .92), handShape(.58, .12, .37), handShape(.75, .18, 0)),
	},
	"affection": {
		// A tilted look and small forward lean lead a hand toward the heart.
		tracks: map[string][]performanceCue{
			"hips":          emotionTrack(emotionHips, hips(.24, .006, -.021, .012, 1, 1, 0), hips(.53, .024, -.032, .044, 2, 3, -1), hips(.70, .019, -.031, .038, 2, 2, -1), hips(.84, .010, -.025, .020, 1, 1, 0)),
			"spine":         emotionTrack(Key{}, turn(.27, 2, 1, -1), turn(.57, 4, 2, -2), turn(.73, 3, 2, -1)),
			"chest":         emotionTrack(Key{}, turn(.30, 2, 1, -1), turn(.55, 3, 3, -2), turn(.72, 3, 2, -1)),
			"upperChest":    emotionTrack(Key{}, turn(.31, 1, 1, 0), turn(.55, 2, 2, -1), turn(.73, 1, 1, -1)),
			"neck":          emotionTrack(Key{}, turn(.22, 0, -3, -5), turn(.53, -3, -5, -9), turn(.69, -1, -4, -8), turn(.82, 1, -2, -5)),
			"head":          emotionTrack(Key{}, turn(.21, -1, -3, -5), turn(.51, 4, -4, -12), turn(.64, 6, -3, -11), turn(.77, 1, -2, -8)),
			"jaw":           emotionTrack(Key{}, turn(.30, 1, 0, 0), turn(.53, 3, 0, 0), turn(.70, 2, 0, 0)),
			"leftShoulder":  emotionTrack(Key{}, turn(.39, 0, -2, -1), turn(.63, 1, -4, -3), turn(.81, 1, -2, -1)),
			"rightShoulder": emotionTrack(Key{}, turn(.36, -1, 3, -2), turn(.56, -1, 7, -3), turn(.73, 0, 5, -2)),
			"leftUpperArm":  emotionTrack(emotionLeftUpperArm, turn(.41, -5, 2, 11), turn(.64, -12, 4, 13), turn(.81, -5, 2, 7)),
			"rightUpperArm": emotionTrack(emotionRightUpperArm, turn(.36, -22, 4, -12), turn(.54, -32, 18, -4), turn(.71, -30, 16, -4), turn(.83, -16, 7, -8)),
			"leftLowerArm":  emotionTrack(emotionLowerArm, turn(.45, -17, -2, 0), turn(.66, -25, -4, 0), turn(.82, -16, -2, 0)),
			"rightLowerArm": emotionTrack(emotionLowerArm, turn(.36, -43, 0, 0), turn(.56, -105, 0, 35), turn(.71, -102, 0, 32), turn(.84, -63, 0, 8)),
			"leftHand":      emotionTrack(Key{}, turn(.46, 3, -4, 1), turn(.66, 5, -9, 4), turn(.84, 3, -4, 2)),
			"rightHand":     emotionTrack(Key{}, turn(.42, 8, -5, 9), turn(.57, 15, -9, 24), turn(.72, 14, -9, 21), turn(.85, 8, -4, 9)),
		},
		gaze:  emotionTrack(Key{}, turn(.10, -2, -5, 0), turn(.27, 2, -2, 0), turn(.48, 3, 2, 0), turn(.65, 1, 2, 0), turn(.81, -2, 1, 0)),
		left:  emotionTrack(emotionGrip, handShape(.44, .15, .13), handShape(.67, .10, .30), handShape(.83, .14, .10)),
		right: emotionTrack(emotionGrip, handShape(.38, .25, .05), handShape(.57, .13, .35), handShape(.73, .15, .25), handShape(.86, .20, .10)),
	},
}
