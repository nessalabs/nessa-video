package movement

import "math"

// Each cycle uses the centre of support as step zero. The planted foot
// rolls over its forefoot, swings through, and lands on its heel for a walk.
// The jog uses a shorter plant and thus leaves a flight interval between feet.
var walkSwing = [...]performanceCue{
	{at: .27},
	{at: .60, key: Key{Pitch: 25}},
	{at: .78, key: Key{Z: .11, Y: .44, Pitch: 31}},
	{at: .98, key: Key{Z: .42, Y: .93, Pitch: 24}},
	{at: 1.15, key: Key{Z: .99, Y: 1, Pitch: 8}},
	{at: 1.31, key: Key{Z: 1.65, Y: .62, Pitch: -9}},
	{at: 1.46, key: Key{Z: 2, Pitch: -13}},
	{at: 1.73, key: Key{Z: 2}},
}

var jogSwing = [...]performanceCue{
	{at: .26},
	{at: .42, key: Key{Pitch: 23}},
	{at: .60, key: Key{Z: .095, Y: .61, Pitch: 46}},
	{at: .82, key: Key{Z: .39, Y: 1.31, Pitch: 49}},
	{at: 1.03, key: Key{Z: .90, Y: 1.39, Pitch: 34}},
	{at: 1.25, key: Key{Z: 1.51, Y: 1, Pitch: 13}},
	{at: 1.45, key: Key{Z: 1.91, Y: .38, Pitch: 2}},
	{at: 1.61, key: Key{Z: 2, Pitch: -3}},
	{at: 1.74, key: Key{Z: 2}},
}

func walkJogFoot(name string, step, phase float64, p map[string]float64) Key {
	track := walkSwing[:]
	if name == "jog" {
		track = jogSwing[:]
	}
	plant := 2*math.Floor((step-phase)/2) + phase
	local := step - plant
	amplitude := 1.
	rotation := 1.
	first, last := track[0].at, track[len(track)-1].at
	if plant < 0 {
		// The entering swing starts from two feet at rest. Fit the same
		// recovery and landing into one stride, blending in the rocker.
		plant = 0
		local = first + (last-first)*min(1, step/(last-1))
		amplitude = .5
		rotation = smoothStep(step / .32)
	} else if plant+2 > p["steps"] && plant < p["steps"] {
		// Close the final step with both feet flat under the body.
		local = first + (last-first)*max(0, (local-first)/(1-first))
		amplitude = .5
		rotation = smoothStep((p["steps"] - step) / .3)
	}
	foot := samplePerformance(track, local)
	foot.Z = (plant + amplitude*foot.Z) * p["stride"]
	foot.Y *= p["lift"] * math.Sqrt(amplitude)
	foot.Pitch *= rotation

	// Rotate around the point of support, so the shoe edge stays in place
	// when rolling and stays clear of the ground in swing. These dimensions
	// use the humanoid bind metres just like the running clearance guard.
	edge := .196
	if foot.Pitch < 0 {
		edge = -.071
	}
	sine, cosine := math.Sincos(foot.Pitch * degRad)
	rockerY := max(0, .09*(cosine-1)+edge*sine)
	rockerZ := .09*sine + edge*(1-cosine)
	if name == "jog" {
		// A swing key places the ankle directly. Fade the planted toe
		// offset as it leaves the ground, so clearance does not lift the
		// recovery knee twice. Reapply the heel offset for touchdown.
		plantWeight := 1 - smoothStep((local-.42)/.26) + smoothStep((local-1.45)/.16)
		foot.Y = max(rockerY, foot.Y+plantWeight*rockerY)
		foot.Z += plantWeight * rockerZ
	} else {
		foot.Y += rockerY
		foot.Z += rockerZ
	}
	return foot
}

func walkJogHips(name string, step, wave float64, p map[string]float64) float64 {
	fade := smoothStep(min(step, p["steps"]-step) * 2)
	if name == "walk" {
		// Walking raises the pelvis over the stance leg and lowers it
		// as weight transfers to the next foot in double support.
		return -p["bob"] * (.14 + .86*wave*wave) * fade
	}
	// Jogging lowers the pelvis under load and rises into flight.
	// The pelvis falls through touchdown and compresses after the foot
	// takes weight. The first and last cues overlap the adjacent cycle so
	// vertical velocity flows through the middle of stance.
	phase := step - math.Floor(step)
	return p["bob"] * samplePerformance(jogPelvis[:], phase).Y * fade
}

var jogPelvis = [...]performanceCue{
	{at: -.22, key: Key{Y: -.90}},
	{at: 0, key: Key{Y: -.68}},
	{at: .19, key: Key{Y: -.48}},
	{at: .38, key: Key{Y: -.04}},
	{at: .49, key: Key{Y: .11}},
	{at: .61, key: Key{Y: -.33}},
	{at: .78, key: Key{Y: -.90}},
	{at: 1, key: Key{Y: -.68}},
	{at: 1.19, key: Key{Y: -.48}},
}
