package movement

import "fmt"

const MaxActions = 32

// Action uses the same validated controls as a standalone humanoid motion.
type Action struct {
	Name   string
	Params map[string]float64
}

// Sequence carries the ending support position into the next action. Blend
// is the requested time on either side of each cut, in seconds. Keep ankle
// paths intact and solve the knees only after smoothing the pelvis.
// Work and storage are linear in the total number of joint keys.
func Sequence(actions []Action, rest map[string][3]float64, blend float64, keyBudget int) (Tracks, error) {
	if len(actions) == 1 {
		return HumanTracks(actions[0].Name, actions[0].Params, rest)
	}
	if len(actions) < 2 || len(actions) > MaxActions || !(blend > 0) {
		return nil, fmt.Errorf("invalid humanoid sequence")
	}
	legs, err := humanLegs(rest)
	if err != nil {
		return nil, err
	}
	out := Tracks{}
	var time, y, z float64
	var cuts []int
	for i, a := range actions {
		tracks, err := sampleAction(a.Name, a.Params, rest, legs, false)
		if err != nil {
			return nil, fmt.Errorf("action %d (%s): %w", i+1, a.Name, err)
		}
		start := 0
		if i > 0 {
			cuts = append(cuts, len(out["hips"])-1)
			start = 1
		}
		last := len(tracks["hips"]) - 1
		if (len(out["hips"])+last+1-start)*len(bones) > keyBudget {
			return nil, fmt.Errorf("too many humanoid keys, shorten the sequence")
		}
		for role, keys := range tracks {
			for j := start; j <= last; j++ {
				k := &keys[j]
				k.Time += time
				if role == "hips" || role == "leftFoot" || role == "rightFoot" {
					k.Y += y
					k.Z += z
				}
			}
			out[role] = append(out[role], keys[start:]...)
		}
		end := tracks["leftFoot"][last]
		time, y, z = end.Time, end.Y, end.Z
	}
	blendCuts(out, actions, cuts, blend)
	clock := out["hips"]
	pose := make(map[string]Key, 7)
	for i, k := range clock {
		pose["hips"] = k
		feet := [2]Key{out["leftFoot"][i], out["rightFoot"][i]}
		if err := groundLegs(pose, rest["hips"], legs, feet); err != nil {
			return nil, fmt.Errorf("sequence at %.3fs: %w", k.Time, err)
		}
		for name, key := range pose {
			key.Time = k.Time
			out[name][i] = key
		}
	}
	return out, nil
}

func blendCuts(out Tracks, actions []Action, cuts []int, blend float64) {
	clock := out["hips"]
	for i, cut := range cuts {
		first, last := 0, len(clock)-1
		if i > 0 {
			first = cuts[i-1]
		}
		if i+1 < len(cuts) {
			last = cuts[i+1]
		}
		left, right := cut-1, cut+1
		t := clock[cut].Time
		before, after := min(blend, .2*(t-clock[first].Time)), min(blend, .2*(clock[last].Time-t))
		// Keep at least the first and last full support beats of fast gaits.
		if isGait(actions[i].Name) {
			before = min(before, t-clock[cut-gaitSamples*3/4].Time)
		}
		if isGait(actions[i+1].Name) {
			after = min(after, clock[cut+gaitSamples*3/4].Time-t)
		}
		for left > first+1 && t-clock[left-1].Time <= before {
			left--
		}
		for right < last-1 && clock[right+1].Time-t <= after {
			right++
		}
		for role, keys := range out {
			if SolvedLeg(role) || role == "leftToes" || role == "rightToes" {
				continue
			}
			// Adjacent samples supply the incoming and outgoing slopes. The
			// monotone interpolator bounds the transition by its two endpoints.
			var cues [4]performanceCue
			for j, index := range [...]int{left - 1, left, right, right + 1} {
				cues[j] = performanceCue{keys[index].Time, keys[index]}
			}
			for j := left + 1; j < right; j++ {
				t := keys[j].Time
				keys[j] = samplePerformance(cues[:], t)
				keys[j].Time = t
			}
		}
	}
}

func isGait(name string) bool { return name == "walk" || name == "jog" || name == "run" }
