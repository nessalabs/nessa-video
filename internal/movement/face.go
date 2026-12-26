package movement

import "math"

// FaceBones adds optional head-local controls to the standard humanoid.
// The lower lip follows the jaw in FacePose so the rig can also seal the lips.
func FaceBones() []Bone {
	bones := []Bone{
		{"upperLip", "head", [3]float64{0, 1.643, .111}},
		{"lowerLip", "head", [3]float64{0, 1.637, .111}},
		{"tongue", "head", [3]float64{0, 1.635, .099}},
	}
	for _, side := range faceSides {
		add := func(name string, x, y, z float64) {
			bones = append(bones, Bone{side.name + name, "head", [3]float64{side.sign * x, y, z}})
		}
		add("BrowInner", .020, 1.723, .103)
		add("BrowOuter", .048, 1.725, .096)
		add("UpperLid", .034, 1.7086, .110)
		add("LowerLid", .034, 1.6926, .110)
		add("Cheek", .047, 1.670, .096)
		add("MouthCorner", .026, 1.640, .104)
		add("UpperLip", .014, 1.642, .109)
		add("LowerLip", .014, 1.638, .109)
	}
	return bones
}

var faceSides = [...]struct {
	name string
	sign float64
}{{"left", 1}, {"right", -1}}

// Each channel describes a visible action. See docs/face.md for the FACS
// references and the limits of this joint approximation.
type faceActions struct {
	inner, outer, knit                              float64
	raiseLid, tighten, droop, cheek, blink          float64
	smile, depress, stretch, press, funnel, liftLip float64
}

func expression(name string, u float64) faceActions {
	beat := func(start, apex, hold, end float64) float64 {
		return gestureWeight(u, start, apex, hold, end)
	}
	switch name {
	case "joy":
		return faceActions{
			outer: .38 * beat(.04, .20, .30, .50),
			smile: beat(.05, .31, .69, .99),
			cheek: .76*beat(.10, .36, .73, .96) + .24*beat(.54, .65, .68, .82),
			blink: beat(.46, .50, .52, .59),
		}
	case "sadness":
		return faceActions{
			inner: beat(.05, .42, .70, .98), knit: .52 * beat(.09, .33, .73, .96),
			droop: .85 * beat(.02, .24, .72, .90), blink: beat(.31, .36, .40, .49),
			depress: beat(.17, .53, .73, .99), press: .48 * beat(.46, .61, .67, .79),
		}
	case "anger":
		return faceActions{
			knit: beat(.02, .19, .75, .98), tighten: beat(.07, .26, .69, .94),
			press:   beat(.08, .24, .31, .44) + beat(.57, .68, .78, .95),
			liftLip: beat(.30, .45, .58, .69), depress: .40 * beat(.16, .37, .62, .90),
			blink: beat(.76, .79, .81, .87),
		}
	case "fear":
		return faceActions{
			inner: beat(.01, .12, .67, .95), outer: .66 * beat(.01, .14, .48, .90),
			knit: .60 * beat(.06, .24, .66, .94), raiseLid: beat(.01, .10, .57, .91),
			tighten: .56 * beat(.12, .30, .70, .93), stretch: beat(.07, .23, .64, .97),
			blink: beat(.67, .70, .72, .77),
		}
	case "surprise":
		return faceActions{
			inner: beat(.01, .11, .28, .64), outer: beat(.02, .14, .31, .69),
			raiseLid: beat(.01, .09, .30, .56), funnel: .63 * beat(.07, .22, .32, .57),
			blink: beat(.56, .59, .61, .68),
		}
	case "affection":
		return faceActions{
			inner: .36 * beat(.08, .32, .55, .85), smile: .55 * beat(.11, .49, .75, .99),
			cheek: .43 * beat(.17, .50, .72, .97), droop: .40 * beat(.22, .54, .68, .89),
			blink: beat(.31, .36, .39, .48),
		}
	default:
		return faceActions{blink: beat(.60, .64, .66, .73)}
	}
}

// FacePose samples head-local displacements in metres and rotations in degrees
// at normalized action time u. A zero MouthShape leaves the staged jaw intact.
// The returned jaw replaces the body track. Eye direction stays with the body.
func FacePose(emotion string, u float64, s MouthShape) map[string]Key {
	return faceSample(emotion, u, s, false)
}

// During dialogue the audio controls jaw opening even during silent pauses.
func faceSample(emotion string, u float64, s MouthShape, dialogue bool) map[string]Key {
	if math.IsNaN(u) {
		return nil
	}
	u = min(1, max(0, u))
	a := expression(emotion, u)
	var jaw Key
	if performance, ok := emotionPerformances[emotion]; ok && !dialogue {
		jaw = samplePerformance(performance.tracks["jaw"], u)
	}

	// Speech takes over progressively. A bilabial seal or labiodental
	// contact can interrupt even the widest laugh without cutting off the smile.
	free := (1 - s.Close) * (1 - s.Bite)
	speech := max(s.Open, s.Wide, s.Round, s.Bite, s.Close, s.Tongue)
	jaw.Pitch = max(jaw.Pitch*(1-speech), 19*s.Open) * free
	jaw.Yaw *= 1 - speech
	open := jaw.Pitch / 22
	round := max(a.funnel*(1-speech), s.Round) * free
	press := max(a.press*(1-speech), s.Close)
	upper := Key{Y: .002*max(a.liftLip*(1-speech), open)*free - .001*press, Z: .004 * round}
	lower := Key{Y: -.018*open + .001*press + .003*s.Bite, Z: .004*round - .003*open - .003*s.Bite}
	pose := map[string]Key{
		"jaw": jaw, "upperLip": upper, "lowerLip": lower,
		"tongue": {Y: -.011*open + .006*s.Tongue*free, Z: .006 * s.Tongue * free},
	}
	for _, side := range faceSides {
		name, sign := side.name, side.sign
		inner := Key{X: -sign * .004 * a.knit, Y: .009*a.inner - .006*a.knit}
		outer := Key{X: -sign * .001 * a.knit, Y: .008*a.outer - .001*a.knit}
		inner.Roll = sign * math.Atan2(outer.Y-inner.Y, .028) * 180 / math.Pi
		outer.Roll = inner.Roll
		pose[name+"BrowInner"], pose[name+"BrowOuter"] = inner, outer

		// Blend toward a shared seam, even when a lid is already raised.
		top := .004*a.raiseLid - .003*a.tighten - .004*a.droop
		bottom := .003*a.cheek + .002*a.tighten
		pose[name+"UpperLid"] = Key{Y: top*(1-a.blink) - .013*a.blink}
		pose[name+"LowerLid"] = Key{Y: bottom*(1-a.blink) + .003*a.blink}
		pose[name+"Cheek"] = Key{X: sign * .001 * a.cheek, Y: .005 * a.cheek, Z: .002 * a.cheek}

		pull := max(.83*a.smile, a.stretch, s.Wide)
		corner := Key{
			X: sign * .006 * (pull*(1-round) - round),
			Y: .007*(a.smile-a.depress)*(1-round) - .004*open,
			Z: .003*round - .002*pull,
		}
		pose[name+"MouthCorner"] = corner
		pose[name+"UpperLip"] = lipBridge(upper, corner, sign, -.003)
		pose[name+"LowerLip"] = lipBridge(lower, corner, sign, .003)
	}
	return pose
}

// The side of the lip spans the moving centre and corner. Subtract the
// resting slope so a neutral mouth contributes no rotation.
func lipBridge(center, corner Key, sign, rise float64) Key {
	angle := math.Atan2(rise+corner.Y-center.Y, .026+sign*corner.X)
	return Key{
		X: .45 * corner.X, Y: .55*center.Y + .45*corner.Y, Z: .55*center.Z + .45*corner.Z,
		Roll: sign * (angle - math.Atan2(rise, .026)) * 180 / math.Pi,
	}
}
