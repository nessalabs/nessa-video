package movement

import "math"

// Talk drives a shared facial clock. Preserve fast lip closures even in
// exports below 60 fps. Longer lines have several expression and blink beats.
func Talk(words []SpeechWord, emotion string, seconds float64) Tracks {
	n := max(1, int(math.Ceil(seconds*60)))
	times := make([]float64, n+1)
	for i := range times {
		times[i] = seconds * float64(i) / float64(n)
	}
	shapes := SpeechShapes(words, times)
	out := Tracks{}
	for _, b := range extendedBones {
		if SpeechRole(b) {
			out[b.Name] = make([]Key, len(times))
		}
	}
	beats := max(1, math.Round(seconds/3.8))
	nod := phraseNods(words, times)
	for i, t := range times {
		u := math.Mod(t/seconds*beats, 1)
		shape := shapes[i]
		shape.Open = jawEnvelope(shapes, i)
		pose := faceSample(emotion, u, shape, true)
		weight := nod[i]
		sway := math.Sin(2 * math.Pi * u)
		pose["head"] = Key{Pitch: 1.4*weight - .7*sway, Roll: .65 * sway, Yaw: 1.9 * sway}
		for _, side := range faceSides {
			pose[side.name+"Eye"] = Key{Pitch: -weight, Yaw: -2*sway + 1.2*weight}
		}
		for role, keys := range out {
			k := pose[role]
			k.Time = t
			keys[i] = k
		}
	}
	return out
}

// Give the jaw more inertia than the lips. The symmetric window at 60 Hz
// adds no delay. Face articulation still enforces exact lip contacts.
func jawEnvelope(shapes []MouthShape, i int) float64 {
	var value float64
	for offset := -4; offset <= 4; offset++ {
		j := i + offset
		if j >= 0 && j < len(shapes) {
			value += (5 - math.Abs(float64(offset))) * shapes[j].Open
		}
	}
	return value / 25
}

// Phrase starts carry a nod across short words. A new word must never
// truncate the recovery of the preceding gesture.
func phraseNods(words []SpeechWord, times []float64) []float64 {
	nod := make([]float64, len(times))
	first := 0
	for i, w := range words {
		if w.End <= w.Start || i > 0 && w.Start-words[i-1].End < .12 {
			continue
		}
		for first < len(times) && times[first] < w.Start-.14 {
			first++
		}
		for j := first; j < len(times) && times[j] < w.Start+.33; j++ {
			nod[j] = max(nod[j], gestureWeight(times[j]-w.Start, -.14, .06, .085, .33))
		}
	}
	return nod
}
