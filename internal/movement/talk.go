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
	word := 0
	for i, t := range times {
		u := math.Mod(t/seconds*beats, 1)
		pose := faceSample(emotion, u, shapes[i], true)
		// Let gaze lead a slight nod at a phrase opening. Keep the eyes steady
		// as the head follows, and return to neutral in longer silences.
		for word < len(words) && t > words[word].End {
			word++
		}
		weight := 0.
		if word < len(words) {
			w := words[word]
			weight = gestureWeight(t, w.Start-.09, w.Start+.02, w.Start+.03, max(w.Start+.04, w.End))
			if word > 0 && w.Start-words[word-1].End < .12 {
				weight *= .25
			}
		}
		sway := math.Sin(2 * math.Pi * u)
		pose["head"] = Key{Pitch: 1.6*weight - .9*sway, Roll: .8 * sway, Yaw: 2.4 * sway}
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
