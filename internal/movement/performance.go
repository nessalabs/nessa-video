package movement

import "math"

// Performance samples a staged action at a fraction of its duration. Rotations
// are local to the VRM bone hierarchy. Only the hips translate. Grounded lower
// limbs are left for the rig's contact solver.
func Performance(action string, u float64) map[string]Key {
	if math.IsNaN(u) {
		return nil
	}
	var tracks map[string][]performanceCue
	switch action {
	case "breathe":
		tracks = breathePerformance
	case "wave":
		tracks = wavePerformance
	case "punch":
		tracks = punchPerformance
	case "drink":
		tracks = drinkPerformance
	default:
		return nil
	}
	u = min(1, max(0, u))
	pose := make(map[string]Key, len(tracks)+30)
	for joint, track := range tracks {
		pose[joint] = samplePerformance(track, u)
	}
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
	p := min(1, max(0, min((u-start)/(rise-start), (end-u)/(end-lower))))
	return p * p * (3 - 2*p)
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

var breathePerformance = map[string][]performanceCue{
	"hips":          {hips(0, 0, -.012, 0, 0, 0, 0), hips(.41, 0, -.008, .002, 0, 0, 0), hips(1, 0, -.012, 0, 0, 0, 0)},
	"spine":         {turn(0, 0, 0, 0), turn(.37, -1, 0, 0), turn(1, 0, 0, 0)},
	"chest":         {turn(0, 0, 0, 0), turn(.43, -1.8, 0, 0), turn(1, 0, 0, 0)},
	"upperChest":    {turn(0, 0, 0, 0), turn(.47, -1.1, 0, 0), turn(1, 0, 0, 0)},
	"neck":          {turn(0, 0, 0, 0), turn(.52, 3.8, 0, 0), turn(1, 0, 0, 0)},
	"leftShoulder":  {turn(0, 0, 0, 0), turn(.44, 0, 0, 2), turn(1, 0, 0, 0)},
	"rightShoulder": {turn(0, 0, 0, 0), turn(.46, 0, 0, -1.6), turn(1, 0, 0, 0)},
	"leftUpperArm":  {turn(0, -4, 0, 6), turn(.53, -5, 0, 6), turn(1, -4, 0, 6)},
	"rightUpperArm": {turn(0, 2, 0, -6), turn(.51, 1, 0, -6), turn(1, 2, 0, -6)},
}

var wavePerformance = map[string][]performanceCue{
	"hips": {
		hips(0, 0, -.016, 0, 0, 0, 0),
		hips(.23, -.032, -.024, .007, 0, -3, 0),
		hips(.64, -.025, -.02, .006, 0, -2, 0),
		hips(1, 0, -.016, 0, 0, 0, 0),
	},
	"spine":        {turn(0, 0, 0, 0), turn(.24, 0, 2, -3), turn(.72, 0, 1, -2), turn(1, 0, 0, 0)},
	"chest":        {turn(0, 0, 0, 0), turn(.22, -4, 4, -3), turn(.45, -3, 3, -1), turn(.72, -3, 3, -3), turn(1, 0, 0, 0)},
	"neck":         {turn(0, 0, 0, 0), turn(.14, -2, 9, 3), turn(.68, 0, 7, 4), turn(.95, 0, 0, 0)},
	"head":         {turn(0, 0, 0, 0), turn(.14, 2, 2, -1), turn(.27, 4, 1, 0), turn(.42, 1, 1, 0), turn(.84, 1, 0, 0), turn(1, 0, 0, 0)},
	"leftShoulder": {turn(0, 0, 0, 0), turn(.13, 0, -4, 7), turn(.25, 0, -6, 13), turn(.76, 0, -6, 11), turn(1, 0, 0, 0)},
	"leftUpperArm": {
		turn(0, -4, 0, 7),
		turn(.14, -18, 36, 13),
		turn(.26, -65.3, 68.1, 1.6),
		turn(.46, -67.8, 70.6, -2.6),
		turn(.67, -66.2, 69.5, .2),
		turn(.81, -39.9, 65.6, 1.1),
		turn(.91, -17, 24, 9),
		turn(1, -4, 0, 7),
	},
	"leftLowerArm": {
		turn(0, -10, 0, 0),
		turn(.15, -60, 0, 0),
		turn(.26, -96.8, 0, 0),
		turn(.46, -91.4, 0, 0),
		turn(.67, -95.4, 0, 0),
		turn(.81, -109, 0, 0),
		turn(.91, -41, 0, 0),
		turn(1, -10, 0, 0),
	},
	"leftHand": {
		turn(0, 0, 0, 0),
		turn(.17, -16, -17, 3),
		turn(.27, -33, -24, 5),
		turn(.37, 12, -23, 6),
		turn(.46, -39, -23, 7),
		turn(.55, 9, -23, 5),
		turn(.65, -36, -24, 6),
		turn(.73, 6, -23, 7),
		turn(.81, -18, -22, 13),
		turn(.93, 0, -4, 3),
		turn(1, 0, 0, 0),
	},
	"rightUpperArm": {turn(0, 2, 0, -6), turn(.26, 5, 2, -10), turn(.74, 3, 1, -7), turn(1, 2, 0, -6)},
	"rightLowerArm": {turn(0, -8, 0, 0), turn(.29, -13, 0, 0), turn(.74, -9, 0, 0), turn(1, -8, 0, 0)},
}

// The beats are for a staged screen gesture. Keep the gaze ahead while the
// hips and chest wind up, lead the arm with the shoulders and let the chest
// settle after the hand slows.
var punchPerformance = map[string][]performanceCue{
	"hips": {
		hips(0, 0, -.035, 0, 0, -6, 0),
		hips(.22, -.045, -.074, -.023, -3, -19, 0),
		hips(.38, -.018, -.073, -.008, 1, -9, 0),
		hips(.50, .028, -.067, .034, 4, 9, 0),
		hips(.61, .041, -.069, .045, 5, 11, 0),
		hips(.77, .016, -.054, .018, 2, 0, 0),
		hips(1, 0, -.035, 0, 0, -6, 0),
	},
	"spine": {turn(0, 0, 0, 0), turn(.27, -3, -6, -3), turn(.48, 4, 8, 2), turn(.63, 6, 9, 3), turn(.81, 1, 3, 0), turn(1, 0, 0, 0)},
	"chest": {
		turn(0, 1, 0, 0),
		turn(.31, -4, -9, -5),
		turn(.47, 2, 0, 1),
		turn(.56, 5, 8, 5),
		turn(.67, 4, 11, 4),
		turn(.83, 2, 1, 1),
		turn(1, 1, 0, 0),
	},
	"upperChest": {turn(0, 0, 0, 0), turn(.33, 0, -7, 0), turn(.50, 0, 6, 1), turn(.62, 1, 9, 1), turn(.85, 0, 1, 0), turn(1, 0, 0, 0)},
	"neck":       {turn(0, 1, 5, 0), turn(.3, 3, 23, 2), turn(.46, 0, 5, 0), turn(.6, -8, -19, -3), turn(.75, -4, -9, -1), turn(1, 1, 5, 0)},
	"head":       {turn(0, 0, 1, 0), turn(.33, 3, 9, 2), turn(.57, -3, -12, -3), turn(.76, -1, -4, 0), turn(1, 0, 1, 0)},
	"rightShoulder": {
		turn(0, 0, 0, 0),
		turn(.34, 0, -13, -3),
		turn(.45, 0, 0, -2),
		turn(.56, 0, 17, -4),
		turn(.65, 0, 15, -4),
		turn(.83, 0, 0, 0),
	},
	"rightUpperArm": {
		turn(0, -18, -3, -9),
		turn(.18, -24, 0, -10),
		turn(.34, 13, -8, -21),
		turn(.43, -23, -5, -16),
		turn(.54, -75, -22, -8),
		turn(.62, -77, -28, -8),
		turn(.71, -51, -15, -13),
		turn(.86, -28, -9, -11),
		turn(1, -18, -3, -9),
	},
	"rightLowerArm": {
		turn(0, -54, 0, 0),
		turn(.27, -107, 0, 0),
		turn(.42, -102, -3, 0),
		turn(.49, -53, -8, 0),
		turn(.57, -10, -36, 0),
		turn(.63, -7, -37, 0),
		turn(.76, -82, -12, 0),
		turn(.9, -69, -2, 0),
		turn(1, -54, 0, 0),
	},
	"rightHand":    {turn(0, 1, 0, 0), turn(.40, -4, 0, 5), turn(.57, -3, 0, 0), turn(.65, 6, 5, 1), turn(.81, -2, 0, -2), turn(1, 1, 0, 0)},
	"leftShoulder": {turn(0, 0, 0, 0), turn(.36, 0, 7, 5), turn(.59, 0, -7, 2), turn(.81, 0, -1, 0), turn(1, 0, 0, 0)},
	"leftUpperArm": {turn(0, -19, 0, 8), turn(.32, -42, 6, 12), turn(.53, -14, 0, 17), turn(.69, -24, 0, 11), turn(1, -19, 0, 8)},
	"leftLowerArm": {turn(0, -63, 0, 0), turn(.35, -105, 0, 0), turn(.58, -112, 0, 0), turn(.74, -82, 0, 0), turn(1, -63, 0, 0)},
}

// Follow the stages in the drinking motion-capture protocol (doi:10.3791/57228):
// transport, drink and return. The arm and mug angles were fitted to the
// reference mannequin. The nearest rim point stays at the lips during the sip.
var drinkPerformance = map[string][]performanceCue{
	"hips": {
		hips(0, 0, -.012, 0, 0, 0, 0),
		hips(.10, 0, -.012, 0, 0, 0, 0),
		hips(.24, -.012, -.019, .005, 0, 0, 0),
		hips(.37, -.018, -.025, .010, 0, 0, 0),
		hips(.46, -.018, -.027, .012, 0, 0, 0),
		hips(.58, -.019, -.026, .014, 0, 0, 0),
		hips(.66, -.018, -.025, .011, 0, 0, 0),
		hips(.73, -.012, -.021, .007, 0, 0, 0),
		hips(.89, -.004, -.016, .002, 0, 0, 0),
		hips(1, 0, -.012, 0, 0, 0, 0),
	},
	"chest": {
		turn(0, 0, -3, 0),
		turn(.10, 0, -3, 0),
		turn(.24, 2, -1, 1),
		turn(.37, 3, 2, 2),
		turn(.46, 3, 4, 2),
		turn(.58, 2, 4, 2),
		turn(.66, 2, 3, 2),
		turn(.73, 2, 1, 1),
		turn(.89, 1, -2, 0),
		turn(1, 0, -3, 0),
	},
	"neck": {
		turn(0, 0, 0, 0),
		turn(.10, 6, 1, 0),
		turn(.24, 3, 1, 0),
		turn(.37, 1, 0, 0),
		turn(.46, 1, 0, 0),
		turn(.58, -3, 0, 0),
		turn(.66, -1, 0, 0),
		turn(.73, 0, 0, 0),
		turn(.89, 2, 0, 0),
		turn(1, 0, 0, 0),
	},
	"head": {
		turn(0, 0, 0, 0),
		turn(.10, 8, -6, 2),
		turn(.24, 5, -8, 0),
		turn(.37, -2, -5, -1),
		turn(.46, -2, -4, -1),
		turn(.58, -3, -3, -1),
		turn(.66, -2, -4, -1),
		turn(.73, 0, -5, 0),
		turn(.89, 4, -5, 0),
		turn(1, 0, 0, 0),
	},
	"rightShoulder": {
		turn(0, 0, 0, 0),
		turn(.10, 0, 0, 0),
		turn(.24, -2, 3, -2),
		turn(.37, -4, 3, -4),
		turn(.46, -3, 2, -4),
		turn(.58, -3, 2, -4),
		turn(.66, -2, 2, -3),
		turn(.73, -1, 1, -2),
		turn(.89, 0, 0, 0),
		turn(1, 0, 0, 0),
	},
	"rightUpperArm": {
		turn(0, -43.7, 53.5, -65.4),
		turn(.10, -43.7, 53.5, -65.4),
		turn(.24, -25, 28.9, -46.3),
		turn(.37, -59.8, 18.9, -41.2),
		turn(.46, -83.8, 31.5, -45.5),
		turn(.58, -83.5, 23.2, -42.2),
		turn(.66, -85.2, 29.5, -45.9),
		turn(.73, -60.5, 19.9, -43.4),
		turn(.89, -34.4, 45.4, -58.4),
		turn(1, -43.7, 53.5, -65.4),
	},
	"rightLowerArm": {
		turn(0, -69.3, 0, 0),
		turn(.10, -69.3, 0, 0),
		turn(.24, -109, 0, 0),
		turn(.37, -130.8, 0, 0),
		turn(.46, -129.1, 0, 0),
		turn(.58, -123.3, 0, 0),
		turn(.66, -128.3, 0, 0),
		turn(.73, -131.2, 0, 0),
		turn(.89, -88.3, 0, 0),
		turn(1, -69.3, 0, 0),
	},
	"rightHand": {
		turn(0, -73.8, -45.8, -65.5),
		turn(.10, -73.8, -45.8, -65.5),
		turn(.24, -50, -16.1, -53.1),
		turn(.37, -9.3, 26.2, -42.7),
		turn(.46, -7.8, 50.4, -35.7),
		turn(.58, -32.9, 40.7, -36),
		turn(.66, -10.2, 48.2, -34.5),
		turn(.73, -6.6, 24.3, -43.6),
		turn(.89, -65.9, -31.9, -62.4),
		turn(1, -73.8, -45.8, -65.5),
	},
	"leftUpperArm": {turn(0, -5, 0, 6), turn(.2, -5, 0, 6), turn(.51, 3, 0, 7), turn(.69, 1, 1, 8), turn(1, -5, 0, 6)},
	"leftLowerArm": {turn(0, -12, 0, 0), turn(.41, -19, 0, 0), turn(.75, -14, 0, 0), turn(1, -12, 0, 0)},
}
