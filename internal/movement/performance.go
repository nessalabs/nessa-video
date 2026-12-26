package movement

import "math"

// Performance samples a staged action at a fraction of its duration. Rotations
// are local to the VRM bone hierarchy. Only the hips translate. Grounded lower
// limbs are left for the rig's contact solver.
func Performance(action string, u float64) map[string]Key {
	if math.IsNaN(u) {
		return nil
	}
	u = min(1, max(0, u))
	var tracks map[string][]performanceCue
	switch action {
	case "joy", "sadness", "fear", "anger", "surprise", "affection":
		return emotionPose(action, u)
	case "shoot", "archery":
		return rangedPose(action, u)
	case "breathe":
		return breathingPose(u)
	case "point", "listen", "peek", "high-five":
		return gesturePose(action, u)
	case "open-door", "open-cabinet", "push-door":
		return openPose(action, u)
	case "sit", "eat":
		return seatedPose(action, u)
	case "wave":
		tracks = wavePerformance
	case "punch":
		tracks = punchPerformance
	case "drink":
		tracks = drinkPerformance
	default:
		return nil
	}
	pose := sampleCues(tracks, u)
	switch action {
	case "drink":
		setGrip(pose, "right", .58)
	case "punch":
		setGrip(pose, "right", gestureWeight(u, .03, .29, .63, .88))
		setGrip(pose, "left", .45*gestureWeight(u, .04, .28, .66, .92))
	case "wave":
		setGrip(pose, "left", .18*(1-gestureWeight(u, 0, .2, .78, 1)))
	}
	return pose
}

func smoothStep(u float64) float64 {
	u = max(0, min(1, u))
	return u * u * (3 - 2*u)
}

func sampleCues(tracks map[string][]performanceCue, u float64) map[string]Key {
	pose := make(map[string]Key, len(tracks)+15)
	for joint, track := range tracks {
		pose[joint] = samplePerformance(track, u)
	}
	return pose
}

type performanceCue struct {
	at  float64
	key Key
}

func turn(at, pitch, yaw, roll float64) performanceCue {
	return performanceCue{at: at, key: Key{Pitch: pitch, Yaw: yaw, Roll: roll}}
}

func hips(at, x, y, z, pitch, yaw, roll float64) performanceCue {
	return performanceCue{at: at, key: Key{X: x, Y: y, Z: z, Pitch: pitch, Yaw: yaw, Roll: roll}}
}

// Interior knots carry velocity when the movement continues in the same
// direction. The harmonic mean keeps interpolation between the authored values.
func samplePerformance(track []performanceCue, u float64) Key {
	i := 0
	for i < len(track) && track[i].at < u {
		i++
	}
	if i == 0 {
		return track[0].key
	}
	if i == len(track) {
		return track[i-1].key
	}
	// Preserve exact authored values at joins, including the return to rest.
	if track[i].at == u {
		return track[i].key
	}
	a, b := track[i-1], track[i]
	d := b.at - a.at
	p := (u - a.at) / d
	mix := func(read func(Key) float64) float64 {
		av, bv := read(a.key), read(b.key)
		tangent := func(j int) float64 {
			if j == 0 || j+1 == len(track) {
				return 0
			}
			prev, here, next := track[j-1], track[j], track[j+1]
			prevSpan, nextSpan := here.at-prev.at, next.at-here.at
			left := (read(here.key) - read(prev.key)) / prevSpan
			right := (read(next.key) - read(here.key)) / nextSpan
			if left*right <= 0 {
				return 0
			}
			wl, wr := 2*nextSpan+prevSpan, nextSpan+2*prevSpan
			return (wl + wr) / (wl/left + wr/right)
		}
		return av + p*p*(3-2*p)*(bv-av) + p*(1-p)*d*((1-p)*tangent(i-1)-p*tangent(i))
	}
	return Key{
		X: mix(func(k Key) float64 { return k.X }), Y: mix(func(k Key) float64 { return k.Y }),
		Z: mix(func(k Key) float64 { return k.Z }), Pitch: mix(func(k Key) float64 { return k.Pitch }),
		Yaw: mix(func(k Key) float64 { return k.Yaw }), Roll: mix(func(k Key) float64 { return k.Roll }),
	}
}

func gestureWeight(u, start, rise, lower, end float64) float64 {
	return smoothStep(min((u-start)/(rise-start), (end-u)/(end-lower)))
}

func setGrip(pose map[string]Key, side string, amount float64) {
	mirror := -1.
	if side == "right" {
		mirror = 1
	}
	for _, finger := range []string{"Index", "Middle", "Ring", "Little"} {
		pose[side+finger+"Proximal"] = Key{Roll: mirror * 69 * amount}
		pose[side+finger+"Intermediate"] = Key{Roll: mirror * 88 * amount}
		pose[side+finger+"Distal"] = Key{Roll: mirror * 48 * amount}
	}
	pose[side+"ThumbMetacarpal"] = Key{Yaw: mirror * 16 * amount, Roll: mirror * 10 * amount}
	pose[side+"ThumbProximal"] = Key{Pitch: 32 * amount}
	pose[side+"ThumbDistal"] = Key{Pitch: 24 * amount}
}

var wavePerformance = map[string][]performanceCue{
	// A recognition glance leads the lift. The elbow carries the greeting arc and the palm turns a beat later.
	"hips": {
		hips(0, 0, -0.016, 0, 0, 0, 0),
		hips(0.14, -0.015, -0.018, 0.006, 0, -1, 0),
		hips(0.32, -0.036, -0.028, 0.013, 0, -3, 0),
		hips(0.54, -0.03, -0.022, 0.01, 0, -2, 0),
		hips(0.65, -0.026, -0.02, 0.009, 0, -2, 0),
		hips(0.85, -0.012, -0.017, 0.003, 0, -1, 0),
		hips(1, 0, -0.016, 0, 0, 0, 0),
	},
	"spine": {turn(0, 0, 0, 0), turn(.24, 0, 2, -3), turn(.72, 0, 1, -2), turn(1, 0, 0, 0)},
	"chest": {turn(0, 0, 0, 0), turn(.22, -4, 4, -3), turn(.45, -3, 3, -1), turn(.72, -3, 3, -3), turn(1, 0, 0, 0)},
	"neck": {
		turn(0, 0, 0, 0),
		turn(0.09, -2, 10, 2),
		turn(0.29, 0, 9, 3),
		turn(0.69, -1, 7, 3),
		turn(0.87, 1, 5, 0),
		turn(1, 0, 0, 0),
	},
	"head": {
		turn(0, 0, 0, 0),
		turn(0.115, 1.5, 3, -1),
		turn(0.237, -1, 2, -3),
		turn(0.33, 5, 1, -1),
		turn(0.48, 1.0, 1, 0),
		turn(0.78, 2, 1, 0),
		turn(1, 0, 0, 0),
	},
	"leftShoulder": {
		turn(0, 0, 0, 0),
		turn(0.1, 0, -2, 4),
		turn(0.24, 0, -6, 10),
		turn(0.32, 0, -6, 13),
		turn(0.65, 0, -6, 12),
		turn(0.83, 0, -3, 8),
		turn(0.97, 0, 0, 0),
	},
	"leftUpperArm": {
		turn(0, -4, 0, 7),
		turn(0.075, -4, 0, 7),
		turn(0.14, -12, 29, 15),
		turn(0.24, -31.5, 63.3, 11),
		turn(0.32, -60.6, 64.5, 6.2),
		turn(0.43, -64.4, 71.2, -2.8),
		turn(0.54, -57.9, 63.8, 6),
		turn(0.65, -59.8, 70.1, -2.2),
		turn(0.74, -53.2, 67.2, 3.2),
		turn(0.83, -16.1, 60.3, 7.5),
		turn(0.94, -7, 12, 7),
		turn(1, -4, 0, 7),
	},
	"leftLowerArm": {
		turn(0, -10, 0, 0),
		turn(0.115, -19, 0, 0),
		turn(0.17, -64, 0, 0),
		turn(0.24, -106.8, 0, 0),
		turn(0.32, -102, 0, 0),
		turn(0.43, -83.5, 0, 0),
		turn(0.54, -99.5, 0, 0),
		turn(0.65, -90.1, 0, 0),
		turn(0.74, -101, 0, 0),
		turn(0.83, -117.8, 0, 0),
		turn(0.93, -35, 0, 0),
		turn(1, -10, 0, 0),
	},
	"leftHand": {
		turn(0, 0, 0, 0),
		turn(0.15, -7, -9, 4),
		turn(0.24, -21.1, -23.3, 17),
		turn(0.338, -12, -27, 5.4),
		turn(0.447, -56, -20.4, 10.6),
		turn(0.554, -17, -27.5, 8.9),
		turn(0.669, -46, -21.3, 10.2),
		turn(0.749, -23, -23.7, 9.1),
		turn(0.839, -28.5, -21.9, 22.3),
		turn(0.94, 6, -3, 3),
		turn(1, 0, 0, 0),
	},
	"rightUpperArm": {
		turn(0, 2, 0, -6),
		turn(0.23, 5, 2, -12),
		turn(0.45, 1, -1, -10),
		turn(0.75, 4, 2, -8),
		turn(0.91, 3, 1, -6),
		turn(1, 2, 0, -6),
	},
	"rightLowerArm": {
		turn(0, -8, 0, 0),
		turn(0.29, -13, 0, 0),
		turn(0.52, -10, 0, 0),
		turn(0.82, -14, 0, 0),
		turn(1, -8, 0, 0),
	},
	"leftEye": {
		turn(0, 0, 0, 0),
		turn(0.07, 0, 6, 0),
		turn(0.165, 0, 3, 0),
		turn(0.79, 0, 3, 0),
		turn(0.97, 0, 0, 0),
	},
	"rightEye": {
		turn(0, 0, 0, 0),
		turn(0.07, 0, 6, 0),
		turn(0.165, 0, 3, 0),
		turn(0.79, 0, 3, 0),
		turn(0.97, 0, 0, 0),
	},
}

// The beats are for a staged screen gesture. Keep the gaze ahead while the
// hips and chest wind up, lead the arm with the shoulders and let the chest
// settle after the hand slows.
var punchPerformance = map[string][]performanceCue{
	// Keep the body readable through the windup, reach and release. The arm relaxes while the hips are still settling.
	"hips": {
		hips(0, 0, -0.016, 0, 0, -5, 0),
		hips(0.075, -0.004, -0.019, 0, 0, -6, 0),
		hips(0.22, -0.044, -0.066, -0.025, -3, -17, 0),
		hips(0.34, -0.035, -0.077, -0.023, -1, -16, 0),
		hips(0.43, 0.008, -0.071, 0.022, 2, 1, 0),
		hips(0.52, 0.042, -0.056, 0.062, 4, 10, 0),
		hips(0.61, 0.044, -0.058, 0.066, 3, 12, 0),
		hips(0.71, 0.026, -0.054, 0.039, 2, 4, 0),
		hips(0.85, 0.002, -0.037, 0.006, 0, -2, 0),
		hips(1, 0, -0.016, 0, 0, -5, 0),
	},
	"spine": {
		turn(0, 0, 0, 0),
		turn(0.11, 0, -1, -1),
		turn(0.29, -3, -6, -3),
		turn(0.41, 1, 0, -2),
		turn(0.49, 5, 8, 2),
		turn(0.64, 5, 9, 3),
		turn(0.76, 3, 5, 1),
		turn(0.9, -0.5, -1, 0),
		turn(1, 0, 0, 0),
	},
	"chest": {
		turn(0, 1, 0, 0),
		turn(0.12, 0, -1, 0),
		turn(0.31, -4, -9, -5),
		turn(0.42, -1, -4, -3),
		turn(0.5, 4, 7, 2),
		turn(0.6, 6, 12, 4),
		turn(0.67, 5, 10, 4),
		turn(0.82, 2, 2, 1),
		turn(0.94, 0, -1, 0),
		turn(1, 1, 0, 0),
	},
	"upperChest": {
		turn(0, 0, 0, 0),
		turn(0.33, 0, -7, 0),
		turn(0.44, 0, 1, 0),
		turn(0.53, 1, 7, 1),
		turn(0.64, 1, 9, 1),
		turn(0.79, 0, 3, 0),
		turn(0.92, 0, -1, 0),
		turn(1, 0, 0, 0),
	},
	"neck": {turn(0, 1, 5, 0), turn(.3, 3, 23, 2), turn(.46, 0, 5, 0), turn(.6, -8, -19, -3), turn(.75, -4, -9, -1), turn(1, 1, 5, 0)},
	"head": {turn(0, 0, 1, 0), turn(.33, 3, 9, 2), turn(.57, -3, -12, -3), turn(.76, -1, -4, 0), turn(1, 0, 1, 0)},
	"rightShoulder": {
		turn(0, 0, 0, 0),
		turn(0.12, 0, -2, -1),
		turn(0.34, 0, -11, -4),
		turn(0.45, 0, 3, -2),
		turn(0.54, 0, 15, -4),
		turn(0.64, 0, 13, -3),
		turn(0.76, 0, 4, -1),
		turn(0.9, 0, -1, 0),
		turn(1, 0, 0, 0),
	},
	"rightUpperArm": {
		turn(0, -12, -3, -7),
		turn(0.18, -22, 0, -10),
		turn(0.34, 10, -7, -19),
		turn(0.41, -2, -8, -13),
		turn(0.47, -38, -14, -9),
		turn(0.54, -77, -25, -5),
		turn(0.6, -78, -30, -7),
		turn(0.7, -51, -17, -12),
		turn(0.82, -28, -5, -10),
		turn(0.94, -12, -2, -8),
		turn(1, -12, -3, -7),
	},
	"rightLowerArm": {
		turn(0, -45, 0, 0),
		turn(0.14, -61, 0, 0),
		turn(0.28, -98, 0, 0),
		turn(0.4, -102, -3, 0),
		turn(0.46, -78, -6, 0),
		turn(0.52, -32, -23, 0),
		turn(0.57, -12, -33, 0),
		turn(0.62, -8, -35, 0),
		turn(0.7, -49, -18, 0),
		turn(0.79, -73, -9, 0),
		turn(0.89, -53, -3, 0),
		turn(1, -45, 0, 0),
	},
	"rightHand": {turn(0, 1, 0, 0), turn(.40, -4, 0, 5), turn(.57, -3, 0, 0), turn(.65, 6, 5, 1), turn(.81, -2, 0, -2), turn(1, 1, 0, 0)},
	"leftShoulder": {
		turn(0, 0, 0, 0),
		turn(0.25, 0, 5, 3),
		turn(0.38, 0, 7, 5),
		turn(0.54, 0, -4, 3),
		turn(0.67, 0, -7, 2),
		turn(0.83, 0, 1, 1),
		turn(1, 0, 0, 0),
	},
	"leftUpperArm": {
		turn(0, -15, 0, 7),
		turn(0.16, -27, 4, 8),
		turn(0.32, -36, 6, 12),
		turn(0.52, -24, 1, 14),
		turn(0.66, -27, -1, 10),
		turn(0.82, -19, 1, 10),
		turn(1, -15, 0, 7),
	},
	"leftLowerArm": {
		turn(0, -52, 0, 0),
		turn(0.19, -79, 0, 0),
		turn(0.37, -104, 0, 0),
		turn(0.55, -108, 0, 0),
		turn(0.64, -114, 0, 0),
		turn(0.75, -94, 0, 0),
		turn(0.87, -63, 0, 0),
		turn(1, -52, 0, 0),
	},
}

// The standing study starts with a held mug and follows the lift, sip and
// return phases of the drinking protocol (doi:10.3791/57228). The gaze leads
// the lift, as gaze leads manual manipulation (doi:10.1523/JNEUROSCI.21-17-06917.2001).
// The shoulder and elbow clear the torso, and the cup takes a different path
// on release. Rim contact was fitted to the standing bind pose.
var drinkPerformance = map[string][]performanceCue{
	"hips": {
		hips(0, 0, -.01, 0, 0, 0, 0),
		hips(.08, -.003, -.01, .001, 0, 0, 0),
		hips(.17, -.006, -.013, .003, 0, 0, 0),
		hips(.26, -.012, -.017, .011, 0, 0, 0),
		hips(.34, -.016, -.022, .017, 0, 0, 0),
		hips(.43, -.017, -.024, .018, 0, 0, 0),
		hips(.49, -.018, -.024, .018, 0, 0, 0),
		hips(.55, -.017, -.023, .016, 0, 0, 0),
		hips(.59, -.016, -.023, .014, 0, 0, 0),
		hips(.64, -.015, -.023, .013, 0, 0, 0),
		hips(.69, -.014, -.022, .013, 0, 0, 0),
		hips(.75, -.01, -.018, .009, 0, 0, 0),
		hips(.83, -.005, -.016, .004, 0, 0, 0),
		hips(.94, -.002, -.012, .001, 0, 0, 0),
		hips(1, 0, -.01, 0, 0, 0, 0),
	},
	"chest": {
		turn(0, 0, -2, 0),
		turn(.08, 0, -2, 0),
		turn(.17, 2, -2, 0),
		turn(.26, 3, 0, 1),
		turn(.34, 3, 2, 1),
		turn(.43, 3, 3, 1),
		turn(.49, 3, 3, 1),
		turn(.55, 2, 3, 1),
		turn(.59, 2, 3, 1),
		turn(.64, 2, 3, 1),
		turn(.69, 2, 2, 1),
		turn(.75, 2, 0, 0),
		turn(.83, 1, -1, 0),
		turn(.94, 1, -2, 0),
		turn(1, 0, -2, 0),
	},
	"neck": {
		turn(0, 0, 0, 0),
		turn(.08, 5, -2, 0),
		turn(.17, 6, -3, 0),
		turn(.26, 4, -2, 0),
		turn(.34, 2, -1, 1),
		turn(.43, 1, 0, 1),
		turn(.49, -1, 0, 1),
		turn(.55, -3, 0, 0),
		turn(.59, -4, 0, 0),
		turn(.64, -2, 0, 0),
		turn(.69, 0, 0, 0),
		turn(.75, 1, -1, 0),
		turn(.83, 3, -2, 0),
		turn(.94, 1, -1, 0),
		turn(1, 0, 0, 0),
	},
	"head": {
		turn(0, 0, 0, 0),
		turn(.08, 8, -7, 1),
		turn(.17, 7, -8, 1),
		turn(.26, 5, -7, 0),
		turn(.34, 2, -4, 0),
		turn(.43, 0, -4, -1),
		turn(.49, -2, -3, -1),
		turn(.55, -4, -2, -1),
		turn(.59, -5, -2, -1),
		turn(.64, -4, -2, -1),
		turn(.69, -2, -3, -1),
		turn(.75, -1, -4, 0),
		turn(.83, 3, -4, 1),
		turn(.94, 2, -2, 0),
		turn(1, 0, 0, 0),
	},
	"rightShoulder": {
		turn(0, 0, 0, 0),
		turn(.08, 0, 0, 0),
		turn(.17, -1, 1, -2),
		turn(.26, -3, 2, -3),
		turn(.34, -4, 3, -4),
		turn(.43, -4, 3, -4),
		turn(.49, -3, 3, -4),
		turn(.55, -3, 3, -4),
		turn(.59, -3, 3, -4),
		turn(.64, -2, 2, -3),
		turn(.69, -2, 2, -3),
		turn(.75, -2, 1, -3),
		turn(.83, -1, 0, -1),
		turn(.94, 0, 0, 0),
		turn(1, 0, 0, 0),
	},
	"rightUpperArm": {
		turn(0, -18.955, 50.522, -46.548),
		turn(.08, -19.262, 50.899, -46.674),
		turn(.17, -14.902, 39.251, -41.896),
		turn(.26, -27.402, 22.447, -37.882),
		turn(.34, -61.349, 23.112, -36.015),
		turn(.43, -76.696, 38.774, -36.462),
		turn(.49, -78.938, 33.831, -36.796),
		turn(.55, -80.987, 29.326, -35.996),
		turn(.59, -82.12, 27.72, -35.929),
		turn(.64, -82.068, 33.087, -38.005),
		turn(.69, -81.569, 39.127, -38.992),
		turn(.75, -52.702, 21.851, -36.925),
		turn(.83, -22.134, 29.231, -40.305),
		turn(.94, -18.902, 49.826, -47.379),
		turn(1, -18.955, 50.522, -46.548),
	},
	"rightLowerArm": {
		turn(0, -78.221, 0, 0),
		turn(.08, -78.377, 0, 0),
		turn(.17, -97.579, 0, 0),
		turn(.26, -125.833, 0, 0),
		turn(.34, -131.013, 0, 0),
		turn(.43, -129.596, 0, 0),
		turn(.49, -127.343, 0, 0),
		turn(.55, -123.677, 0, 0),
		turn(.59, -122.864, 0, 0),
		turn(.64, -125.684, 0, 0),
		turn(.69, -128.903, 0, 0),
		turn(.75, -131.473, 0, 0),
		turn(.83, -119.8, 0, 0),
		turn(.94, -82.068, 0, 0),
		turn(1, -78.221, 0, 0),
	},
	"rightHand": {
		turn(0, -68.373, -35.969, -79.543),
		turn(.08, -68.256, -35.615, -79.995),
		turn(.17, -64.228, -21.287, -68.222),
		turn(.26, -35.044, 10.157, -52.79),
		turn(.34, -9.303, 36.875, -38.314),
		turn(.43, -13.198, 55.897, -30.397),
		turn(.49, -22.066, 51.023, -30.433),
		turn(.55, -34.264, 45.635, -30.381),
		turn(.59, -36.778, 44.531, -29.95),
		turn(.64, -23.826, 50.1, -29.36),
		turn(.69, -9.202, 57.093, -28.176),
		turn(.75, -15.998, 28.279, -42.985),
		turn(.83, -45.849, 2.271, -58.054),
		turn(.94, -69.019, -34.03, -77.681),
		turn(1, -68.373, -35.969, -79.543),
	},
	"leftShoulder": {
		turn(0, 1, 0, 1),
		turn(.25, 2, -1, 2),
		turn(.6, 2, -1, 3),
		turn(.82, 1, 0, 2),
		turn(1, 1, 0, 1),
	},
	"leftUpperArm": {
		turn(0, -2, 0, 6),
		turn(.2, -3, 0, 6),
		turn(.46, 1, 1, 7),
		turn(.63, 1, 2, 7),
		turn(.84, -1, 1, 6),
		turn(1, -2, 0, 6),
	},
	"leftLowerArm": {
		turn(0, -8, -1, 0),
		turn(.29, -9, -2, 0),
		turn(.59, -11, -2, 0),
		turn(.88, -8, -1, 0),
		turn(1, -8, -1, 0),
	},
	"leftHand": {
		turn(0, -1, 0, -3),
		turn(.33, 0, 1, -2),
		turn(.68, -1, 2, -1),
		turn(1, -1, 0, -3),
	},
	"leftEye": {
		turn(0, 0, 0, 0),
		turn(.06, 7, -6, 0),
		turn(.21, 5, -3, 0),
		turn(.37, 2, -1, 0),
		turn(.56, 0, 0, 0),
		turn(.76, 1, -1, 0),
		turn(1, 0, 0, 0),
	},
	"rightEye": {
		turn(0, 0, 0, 0),
		turn(.06, 7, -6, 0),
		turn(.21, 5, -3, 0),
		turn(.37, 2, -1, 0),
		turn(.56, 0, 0, 0),
		turn(.76, 1, -1, 0),
		turn(1, 0, 0, 0),
	},
	"jaw": {
		turn(0, 0, 0, 0),
		turn(.38, 0, 0, 0),
		turn(.43, 2, 0, 0),
		turn(.55, 1, 0, 0),
		turn(.68, 1, 0, 0),
		turn(.73, 0, 0, 0),
		turn(1, 0, 0, 0),
	},
}
