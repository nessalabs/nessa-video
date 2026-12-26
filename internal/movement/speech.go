package movement

import "strings"

// SpeechShapes samples English speech on a common clock. Words and sample
// times must be chronological. Spelling estimates the sounds inside a word,
// so the word boundaries are the only timing supplied by the recording.
// Work is linear in text and sample count, with one word of scratch space.
func SpeechShapes(words []SpeechWord, times []float64) []MouthShape {
	out := make([]MouthShape, len(times))
	var previous MouthShape
	var end, duration float64
	sample := 0
	// Allow lips to prepare the next sound while the jaw finishes the
	// previous one. Limit overlap to preserve a hold even for a short stop.
	transition := func(next MouthShape, start, length float64) {
		lead := min(.085, duration*.55)
		lag := min(.042, length*.32)
		for sample < len(times) && times[sample] <= start+lag {
			t := times[sample]
			jaw := smoothStep((t - end + lead) / (start - end + lead + lag))
			lips := smoothStep((t - end + lead) / (start - end + lead + lag*.4))
			out[sample] = MouthShape{
				Open:   previous.Open + (next.Open-previous.Open)*jaw,
				Wide:   previous.Wide + (next.Wide-previous.Wide)*lips,
				Round:  previous.Round + (next.Round-previous.Round)*lips,
				Close:  previous.Close + (next.Close-previous.Close)*lips,
				Bite:   previous.Bite + (next.Bite-previous.Bite)*lips,
				Tongue: previous.Tongue + (next.Tongue-previous.Tongue)*jaw,
			}
			sample++
		}
		previous, end, duration = next, start+length, length
	}
	var sounds []speechSound
	for _, word := range words {
		if sample == len(times) {
			break
		}
		if !(word.End > word.Start) {
			continue
		}
		sounds = englishSounds(sounds[:0], word.Text)
		if len(sounds) == 0 {
			continue
		}
		if duration == 0 {
			end, duration = word.Start, 1
		}
		start := max(word.Start, end)
		if start >= word.End {
			continue
		}
		if start-end > .12 {
			transition(MouthShape{}, end, start-end)
		}
		total := 0.
		for _, s := range sounds {
			total += s.weight
		}
		unit := (word.End - start) / total
		for _, s := range sounds {
			transition(s.pose, start, unit*s.weight)
			start = end
		}
		end = word.End
	}
	if duration > 0 {
		transition(MouthShape{}, end, 1)
	}
	return out
}

type speechSound struct {
	pose   MouthShape
	weight float64
}

// Relative durations give vowels more of the syllable than consonants.
// Repeated letters with the same visible articulation share one target.
func englishSounds(dst []speechSound, text string) []speechSound {
	word := strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + ('a' - 'A')
		}
		if 'a' <= r && r <= 'z' {
			return r
		}
		return -1
	}, text)
	// Respelling keeps common irregular words on the same path as regular ones.
	switch word {
	case "one", "won":
		word = "wun"
	case "two", "to", "too":
		word = "too"
	case "you":
		word = "yoo"
	case "your", "youre":
		word = "yor"
	case "are":
		word = "ar"
	case "the":
		word = "thuh"
	case "of":
		word = "uv"
	case "i", "eye", "hi":
		word = "igh"
	case "my", "by", "why", "try", "fly":
		word = word[:len(word)-1] + "igh"
	case "do":
		word = "doo"
	case "who":
		word = "oo"
	case "show", "slow", "grow", "snow", "flow", "low":
		word = word[:len(word)-1]
	case "we", "he", "me", "be", "she":
		word += "e"
	case "have", "give", "live":
		word = word[:len(word)-1]
	case "love", "come", "some", "done":
		word = word[:1] + "u" + word[2:3]
	case "people":
		word = "peepl"
	case "friend":
		word = "frend"
	case "said":
		word = "sed"
	case "know":
		word = "no"
	case "would", "could", "should":
		word = strings.Replace(word, "oul", "oo", 1)
	}
	add := func(p MouthShape, weight float64) {
		if len(dst) == 0 || dst[len(dst)-1].pose != p {
			dst = append(dst, speechSound{p, weight})
		}
	}
	wide := MouthShape{Open: .25, Wide: .93}
	open := MouthShape{Open: .93, Wide: .22}
	round := MouthShape{Open: .26, Round: 1}
	mid := MouthShape{Open: .59, Wide: .54}
	if strings.HasPrefix(word, "kn") || strings.HasPrefix(word, "wr") {
		word = word[1:]
	}
	for len(word) > 0 {
		sound := word[:1]
		if strings.HasPrefix(word, "igh") {
			sound = "igh"
		} else if len(word) >= 2 {
			switch word[:2] {
			case "th", "ch", "sh", "ph", "wh", "ee", "ea", "ue", "oo", "ou", "ow", "oa", "au", "aw", "ai", "ay", "oi", "oy":
				sound = word[:2]
			}
		}
		word = word[len(sound):]
		if len(word) == 2 && word[1] == 'e' && !strings.ContainsRune("aeiou", rune(word[0])) {
			switch sound {
			case "a":
				sound = "ay"
			case "i":
				sound = "igh"
			case "u":
				sound = "oo"
			}
		}
		switch sound {
		case "p", "b", "m":
			add(MouthShape{Close: 1}, 1.25)
		case "f", "v", "ph":
			add(MouthShape{Open: .1, Wide: .26, Bite: 1}, 1.15)
		case "th":
			add(MouthShape{Open: .28, Wide: .31, Tongue: 1}, 1)
		case "l":
			add(MouthShape{Open: .35, Tongue: .74}, .87)
		case "sh", "ch", "j":
			add(MouthShape{Open: .19, Round: .59}, 1)
		case "r":
			add(MouthShape{Open: .32, Round: .43}, .86)
		case "w", "wh":
			add(round, 1)
		case "oo", "ue":
			add(round, 2)
		case "o", "oa", "au", "aw":
			add(MouthShape{Open: .63, Round: .79}, 2)
		case "oi", "oy":
			add(MouthShape{Open: .63, Round: .79}, 1.4)
			add(wide, .9)
		case "ou", "ow":
			add(open, 1.3)
			add(round, .92)
		case "a":
			add(open, 2)
		case "ay", "ai":
			add(mid, 1.45)
			add(wide, .79)
		case "igh":
			add(open, 1.43)
			add(wide, .86)
		case "ee", "ea":
			add(wide, 2)
		case "y":
			if word == "" {
				add(wide, 1.6)
			} else {
				add(MouthShape{Open: .24, Wide: .54}, .68)
			}
		case "i":
			add(MouthShape{Open: .37, Wide: .67}, 1.6)
		case "u":
			add(MouthShape{Open: .56, Round: .15}, 1.8)
		case "e":
			if word != "" || len(dst) == 0 {
				add(mid, 1.8)
			}
		case "h": // Breath has no independent lip target.
		default:
			add(MouthShape{Open: .17, Wide: .27}, .84)
		}
	}
	return dst
}
