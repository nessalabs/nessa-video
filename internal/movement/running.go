package movement

import "math"

// ChaseDefaults sets a faster, forward-driving run on the humanoid rig.
// Explicit script controls can override each of the pace and stride values.
func ChaseDefaults() map[string]float64 {
	p := Defaults("run")
	p["_chase"] = 1
	p["stride"], p["cadence"], p["lift"], p["bob"] = 1.19, 3.8, .285, .077
	return p
}

// A cycle begins at mid-stance. The trailing heel stays behind the hip as
// it lifts, then the knee leads the foot through. Z is measured in strides,
// Y in multiples of the lift control, and pitch tips the shoe down.
var runSwing = []performanceCue{
	{at: .25},
	{at: .36, key: Key{Z: .009, Y: .33, Pitch: 29}},
	{at: .52, key: Key{Z: .065, Y: .68, Pitch: 58}},
	{at: .73, key: Key{Z: .225, Y: 1.12, Pitch: 73}},
	{at: .95, key: Key{Z: .58, Y: 1.38, Pitch: 66}},
	{at: 1.12, key: Key{Z: .94, Y: 1.28, Pitch: 50}},
	{at: 1.34, key: Key{Z: 1.51, Y: .79, Pitch: 26}},
	{at: 1.52, key: Key{Z: 1.82, Y: .4, Pitch: 4}},
	{at: 1.65, key: Key{Z: 1.943, Y: .162, Pitch: -6}},
	{at: 1.75, key: Key{Z: 2}},
}

func runningFoot(step, phase, steps, stride, lift float64) Key {
	plant := 2*math.Floor((step-phase)/2) + phase
	u := step - plant
	// The first and last swing each connect two feet at rest to a moving
	// cycle. Only one stride is available instead of two.
	amplitude := 1.
	if plant < 0 {
		plant = 0
		u = .25 + 1.5*min(1, step/.75)
		amplitude = .5
	} else if plant+2 > steps {
		u = .25 + 1.5*max(0, (u-.25)/.75)
		amplitude = .5
	}
	k := samplePerformance(runSwing, u)
	k.Z = (plant + k.Z*amplitude) * stride
	k.Y *= lift * amplitude
	// Bound rotation by the available clearance for the toe or heel.
	edge := .21
	if k.Pitch < 0 {
		edge = .09
	}
	limit := math.Asin(min(1, k.Y/edge)) / degRad
	k.Pitch = max(-limit, min(limit, k.Pitch))
	return k
}
