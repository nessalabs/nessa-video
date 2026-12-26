// Package movement describes model-independent motion in local metres,
// degrees and seconds. Both the CLI and the catalog compile these tracks.
package movement

import "math"

type Control struct {
	Name                    string
	Default, Min, Max, Step float64
}
type Key struct {
	Time, X, Y, Z, Pitch, Yaw, Roll, Hop float64
	Smooth                               bool
}
type Tracks map[string][]Key

var endCadence = Control{"end-cadence", 0, 0, 10, .1}
var gait = []Control{{"steps", 6, 2, 64, 1}, {"stride", .42, .01, 3, .01}, {"cadence", 2, .1, 10, .1}, {"bob", .035, 0, .6, .005}, {"lift", .09, 0, .6, .01}, endCadence}
var Controls = map[string][]Control{
	"flutter": flutterControls,
	"walk":    gait,
	"jog":     {{"steps", 8, 2, 64, 1}, {"stride", .54, .01, 3, .01}, {"cadence", 2.7, .1, 10, .1}, {"bob", .06, 0, .6, .005}, {"lift", .12, 0, .6, .01}, endCadence},
	"run":     {{"steps", 8, 2, 64, 1}, {"stride", .65, .01, 3, .01}, {"cadence", 3.5, .1, 10, .1}, {"bob", .09, 0, .6, .005}, {"lift", .16, 0, .6, .01}, endCadence},
	"jump":    {{"height", 1, 0, 8, .05}, {"distance", 0, -10, 10, .1}, {"duration", .8, .1, 6, .05}},
	"climb":   {{"steps", 6, 2, 64, 1}, {"rise", .26, .05, 1, .01}, {"cadence", 2, .1, 8, .1}, {"leap", 0, 0, 3, .05}},
	"swing":   {{"length", 3, 1, 7, .1}, {"angle", 50, 10, 75, 1}, {"release", .78, .55, 1, .01}, {"gravity", 9.81, 0, 100, .01}},
	"paddle":  {{"cadence", 1.3, .4, 3, .1}, {"dip", 42, 25, 55, 1}, {"speed", 1.4, 0, 5, .1}, {"waves", .04, 0, .2, .01}},
	"sail":    {{"wind", 5, 0, 16, .5}, {"gust", .35, 0, 1, .05}, {"trim", 25, -65, 65, 1}, {"flutter", 6, 0, 24, 1}, {"waves", .12, 0, .45, .01}},
	"drive":   {{"speed", 3, .1, 30, .1}, {"turn", 0, -180, 180, 1}, {"duration", 2, .1, 10, .1}},
	"fly":     {{"speed", 4, 0, 40, .1}, {"turn", 35, -180, 180, 1}, {"rise", 1, -12, 12, .1}, {"yaw", 0, -360, 360, 1}, {"pitch", 0, -90, 90, 1}, {"bank", 15, -65, 65, 1}, {"duration", 2, .1, 10, .1}, {"rotor", 1, 0, 3, .1}},
	"dash":    {{"distance", 2, -10, 10, .1}, {"duration", .45, .1, 3, .05}},
	"spin":    {{"turns", 1, -8, 8, 1}, {"duration", 2, .1, 10, .1}},
	"float":   {{"height", .3, 0, 3, .01}, {"period", 1.8, .2, 8, .1}, {"cycles", 2, 1, 8, 1}},
	"pulse":   {{"distance", 3, .1, 15, .1}, {"duration", .6, .1, 4, .05}, {"height", .2, 0, 3, .05}},
}

func Defaults(name string) map[string]float64 {
	p := map[string]float64{}
	for _, c := range Controls[name] {
		p[c.Name] = c.Default
	}
	return p
}

// Compile assumes validated control values. The renderer shares each
// role's immutable track across all mesh instances bound to that role.
func Compile(name string, p map[string]float64) Tracks {
	if name == "flutter" {
		return flutterTracks(p)
	}
	if t, ok := vehicleTracks(name, p); ok {
		return t
	}
	out := Tracks{}
	d := p["duration"]
	switch name {
	case "walk", "jog", "run", "climb":
		n := int(p["steps"])
		// Sample a bounded angular gait. Travel belongs to the root only. Each
		// limb and its endpoint share a rigid transform about one joint.
		for i := 0; i <= n*16; i++ {
			u := float64(i) / 16
			wave := math.Sin(u * math.Pi)
			root := Key{Time: StepTime(p, u), Z: u * p["stride"], Y: wave * wave * p["bob"]}
			if name == "climb" {
				t := max(0., min(1., u-float64(n/2)))
				root.Y = u*p["rise"] + 4*p["leap"]*t*(1-t)
			}
			out["body"] = append(out["body"], root)
			for _, side := range []string{"left", "right"} {
				phase := wave
				if side == "right" {
					phase = -phase
				}
				leg := math.Min(54, p["stride"]*54+p["lift"]*75) * phase
				arm := -leg * .78
				if name == "climb" {
					arm = -112 + phase*38
					leg = -24 - phase*22
				}
				lower, upper := root, root
				lower.Pitch = leg
				upper.Pitch = arm
				out[side+"-leg"] = append(out[side+"-leg"], lower)
				out[side+"-arm"] = append(out[side+"-arm"], upper)
			}
		}
		for _, side := range []string{"left", "right"} {
			out[side+"-hand"] = out[side+"-arm"]
			out[side+"-foot"] = out[side+"-leg"]
		}
	case "drive", "fly":
		angle := p["turn"] * math.Pi / 180
		for i := 0; i <= 48; i++ {
			u := float64(i) / 48
			k := Key{Time: u * d, Z: u * d * p["speed"], Yaw: p["turn"] * u}
			if name == "fly" {
				// Yaw adds a sweep relative to the tangent. Positive pitch lifts +Z.
				k.Y = p["rise"] * u
				k.Yaw += p["yaw"] * u
				k.Pitch = -p["pitch"]
				k.Roll = -p["bank"] * math.Sin(math.Pi*u)
			}
			if angle != 0 {
				r := d * p["speed"] / angle
				k.X = r * (1 - math.Cos(angle*u))
				k.Z = r * math.Sin(angle*u)
			}
			out["body"] = append(out["body"], k)
		}
		if name == "fly" {
			flightJoints(out, p)
		}
	case "swing":
		length := p["length"]
		amp := p["angle"] * math.Pi / 180
		gravity := p["gravity"]
		if gravity == 0 {
			// Released from rest without gravity, the rider remains at the starting angle.
			a := Key{X: -length * math.Sin(amp), Y: length * (1 - math.Cos(amp))}
			b := a
			b.Time = 1
			out["body"] = []Key{a, b}
			a.Pitch, b.Pitch = -165, -165
			out["left-arm"] = []Key{a, b}
			out["left-hand"] = out["left-arm"]
			break
		}
		omega := math.Sqrt(gravity / length)
		release := p["release"] * math.Pi / omega
		a := -amp * math.Cos(omega*release)
		speed := length * amp * omega * math.Sin(omega*release)
		vy := speed * math.Sin(a)
		flight := (vy + math.Sqrt(vy*vy+2*gravity*length*(1-math.Cos(a)))) / gravity
		for i := 0; i <= 96; i++ {
			t := float64(i) * (release + flight) / 96
			angle := -amp * math.Cos(omega*min(t, release))
			free := max(0., t-release)
			k := Key{Time: t, X: length*math.Sin(angle) + speed*math.Cos(a)*free, Y: length*(1-math.Cos(angle)) + vy*free - .5*gravity*free*free}
			out["body"] = append(out["body"], k)
			hand := k
			hand.Pitch = -165 * max(0., 1-free/.28)
			out["left-arm"] = append(out["left-arm"], hand)
			out["left-hand"] = out["left-arm"]
		}
	case "paddle", "sail":
		travel := 0.0
		for i := 0; i <= 144; i++ {
			t := float64(i) / 24
			// Shared heave and surge, with separate local joints for each rig.
			wind := windAt(p, t)
			if i > 0 {
				travel += (p["speed"] + .42*windAt(p, t-1./48)) / 24
			}
			k := Key{Time: t, Y: p["waves"] * math.Sin(t*3), Z: travel}
			out["body"] = append(out["body"], k)
			if name == "paddle" {
				a := t * p["cadence"] * math.Pi
				torso := k
				torso.Yaw = 14 * math.Cos(a)
				out["paddler"] = append(out["paddler"], torso)
				blade := k
				blade.Roll = p["dip"] * math.Sin(a)
				blade.Yaw = -26 * math.Cos(a)
				// Rotate the blade assembly about its grip at local (0,.81,.26).
				yaw, roll := blade.Yaw*math.Pi/180, blade.Roll*math.Pi/180
				blade.X = .81*math.Sin(roll) - .26*math.Sin(yaw)*math.Cos(roll)
				blade.Y += .81*(1-math.Cos(roll)) - .26*math.Sin(yaw)*math.Sin(roll)
				blade.Z += .26 * (1 - math.Cos(yaw))
				out["paddle"] = append(out["paddle"], blade)
				// Rotate each sleeve from shoulder to grip. Constant lengths overlap
				// the glove and vest at the extremes of the stroke.
				for _, side := range []float64{1, -1} {
					role := "sleeve-l"
					if side < 0 {
						role = "sleeve-r"
					}
					shoulder := .19 * side
					dx := .29*side*math.Cos(yaw)*math.Cos(roll) - shoulder
					dy := .29 * side * math.Cos(yaw) * math.Sin(roll)
					dz := .26 - .29*side*math.Sin(yaw)
					pitch := -math.Atan2(dy, math.Hypot(dx, dz))
					turn := math.Atan2(dx, dz) - math.Atan2(.1*side, .26)
					sleeve := k
					sleeve.Pitch = pitch * 180 / math.Pi
					sleeve.Yaw = turn * 180 / math.Pi
					sleeve.X = shoulder*(1-math.Cos(turn)) - .81*math.Sin(pitch)*math.Sin(turn)
					sleeve.Y += .81 * (1 - math.Cos(pitch))
					sleeve.Z += shoulder*math.Sin(turn) - .81*math.Sin(pitch)*math.Cos(turn)
					out[role] = append(out[role], sleeve)
				}
			} else {
				sail := k
				sail.Yaw = p["trim"] + p["flutter"]*min(1., wind/6)*(.2*math.Sin(t*math.Pi)+.09*math.Sin(t*math.Pi*3))
				angle := sail.Yaw * math.Pi / 180
				sail.X = -.287 * math.Sin(angle)
				sail.Z += .287 * (1 - math.Cos(angle))
				out["sail"] = append(out["sail"], sail)
				out["boom"] = out["sail"]
			}
		}
	case "float":
		for i := 0; i <= int(p["cycles"])*48; i++ {
			u := float64(i) / 48
			k := Key{Time: u * p["period"]}
			k.Y = p["height"] * .5 * (1 - math.Cos(2*math.Pi*u))
			out["body"] = append(out["body"], k)
		}
	default:
		out["body"] = []Key{{}, {Time: d, Z: p["distance"], Hop: p["height"], Yaw: 360 * p["turns"], Smooth: name == "dash"}}
	}
	return out
}
