package motion

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/source"
)

// Appearance is how one element looks at one moment.
type Appearance struct {
	Opacity float64 // 0 hidden, 1 fully shown
	Draw    float64 // how much of the outline is traced, 0 to 1
	FillIn  float64 // fills and text inside a drawn shape, 0 to 1
	Rise    float64 // upward offset still to travel, in design units (kept for backwards compatibility)
	ShiftX  float64 // horizontal offset in design units (+right, -left)
	ShiftY  float64 // vertical offset in design units (+down, -up)
	Scale   float64 // scale multiplier around element center (1.0 default)
	Pulse   float64 // pulse halo expansion progress in (0, 1] while pulsing, 0 otherwise
	Reveal  float64 // share of text typed so far, 0 to 1
	State   string  // the state being moved to
	From    string  // the state being left
	Mix     float64 // 0 at From, 1 at State
}

// Moment is a scene at one time.
type Moment struct {
	plan *ScenePlan
	T    float64
}

// At returns the moment t seconds into the scene.
func (sp *ScenePlan) At(t float64) Moment { return Moment{plan: sp, T: t} }

// End returns the moment after all steps, before the exits that make room
// for the next scene.
func (sp *ScenePlan) End() Moment {
	t := sp.Dur
	if sp.closeAt > 0 {
		t = sp.closeAt
	}
	// stop short of the caption's fade at the scene's end, but not before
	// the last step has finished
	return Moment{plan: sp, T: math.Min(sp.Dur, math.Max(sp.stepsEnd, t-0.35))}
}

func applyMode(mode string, p float64, ap *Appearance) {
	switch mode {
	case "draw":
		ap.Draw = clamp(p * 1.4)
		ap.FillIn = clamp((p - 0.45) / 0.55)
		ap.Opacity = 1
		if p <= 0 {
			ap.Opacity = 0
		}
	case "rise":
		ap.Opacity = clamp(p)
		ap.Rise = (1 - p) * 14
		ap.ShiftY = -(1 - p) * 14
	case "pop":
		ap.Opacity = clamp(p)
		ap.Scale = 0.8 + 0.2*p
	case "slide-left":
		ap.Opacity = clamp(p)
		ap.ShiftX = (1 - p) * 48
	case "slide-right":
		ap.Opacity = clamp(p)
		ap.ShiftX = -(1 - p) * 48
	case "slide-up":
		ap.Opacity = clamp(p)
		ap.ShiftY = (1 - p) * 32
	case "slide-down":
		ap.Opacity = clamp(p)
		ap.ShiftY = -(1 - p) * 32
	case "none":
		ap.Opacity = 1
		if p <= 0 {
			ap.Opacity = 0
		}
	default: // fade, type
		ap.Opacity = clamp(p)
	}
}

// Look returns e's appearance.
func (m Moment) Look(e *c.Element) Appearance {
	sp, t := m.plan, m.T
	ap := Appearance{Opacity: 1, Draw: 1, FillIn: 1, Scale: 1, Reveal: 1, Mix: 1}
	if a, ok := sp.enter[e]; ok {
		if t < a.Start {
			ap.Opacity, ap.Draw, ap.FillIn = 0, 0, 0
		} else {
			applyMode(a.Mode, a.progress(t), &ap)
		}
	}
	if a, ok := sp.exit[e]; ok && t >= a.Start {
		out := Appearance{Opacity: 1, Draw: 1, FillIn: 1, Scale: 1}
		applyMode(a.Mode, 1-a.progress(t), &out)
		ap.Opacity = math.Min(ap.Opacity, out.Opacity)
		ap.Draw = math.Min(ap.Draw, out.Draw)
		ap.FillIn = math.Min(ap.FillIn, out.FillIn)
		ap.Rise = math.Max(ap.Rise, out.Rise)
		ap.ShiftX += out.ShiftX
		ap.ShiftY += out.ShiftY
		ap.Scale *= out.Scale
	}
	if a, ok := sp.types[e]; ok {
		ap.Reveal = 0
		if t >= a.Start {
			ap.Reveal = clamp((t - a.Start) / a.Dur)
		}
	}
	// attention effects: pulse and shake
	for _, ef := range sp.effects[e] {
		if t < ef.Start || ef.Dur <= 0 || t > ef.Start+ef.Dur {
			continue
		}
		raw := clamp((t - ef.Start) / ef.Dur)
		p := raw
		if ef.Ease != "" {
			p = EaseFunc(ef.Ease, raw)
		}
		switch ef.Kind {
		case "pulse":
			ap.Scale *= 1 + 0.06*math.Sin(math.Pi*clamp(p))
			if raw > ap.Pulse {
				ap.Pulse = raw
			}
		case "shake":
			ap.ShiftX += 8 * math.Sin(4*math.Pi*raw) * (1 - raw)
		}
	}
	// state
	base := "rest"
	if s, ok := sp.initial[e]; ok {
		base = s
	} else if v, ok := e.Computed["state"]; ok {
		base = v.Value
	}
	ap.State, ap.From = base, base
	for _, ch := range sp.changes[e] {
		if t < ch.Start {
			break
		}
		ap.From, ap.State = ch.From, ch.To
		ap.Mix = 1
		if ch.Dur > 0 {
			ap.Mix = clamp(EaseFunc(ch.Ease, (t-ch.Start)/ch.Dur))
		}
	}
	return ap
}

// Camera returns the camera move in effect: from and to targets (nil is
// the whole stage) and progress between them.
func (m Moment) Camera() (from, to *c.Element, mix float64) {
	sp := m.plan
	from, to, mix = sp.camInit, sp.camInit, 1
	for _, mv := range sp.camera {
		if m.T < mv.Start {
			break
		}
		from, to = mv.From, mv.To
		mix = 1
		if mv.Dur > 0 {
			mix = EaseFunc(mv.Ease, (m.T-mv.Start)/mv.Dur)
		}
	}
	return
}

// Spoken returns the current caption's word timings and how long it has been
// showing, so captions can follow the voice. Words is nil without timings.
func (m Moment) Spoken() (words []c.WordTime, elapsed float64) {
	sp := m.plan
	var cur *Caption
	for i := range sp.captions {
		if m.T >= sp.captions[i].Start {
			cur = &sp.captions[i]
		}
	}
	if cur == nil {
		return nil, 0
	}
	return cur.Words, m.T - cur.Start
}

// Caption returns the caption text and its opacity.
func (m Moment) Caption() (string, float64) {
	sp := m.plan
	text, start := "", 0.0
	for _, cp := range sp.captions {
		if m.T >= cp.Start {
			text, start = cp.Text, cp.Start
		}
	}
	if text == "" {
		return "", 0
	}
	op := clamp((m.T - start) / 0.3)
	op = math.Min(op, clamp((sp.Dur-m.T)/0.3))
	return text, op
}

// Packet is a dot travelling along a connector. Opacity fades it in and
// out; Fail (0 to 1) turns it red, Good (0 to 1) green; Fall drops it
// below the line once it is refused; Ping makes it a smaller dot.
type Packet struct {
	Edge              *c.Element
	Carry             *c.Element // drawn instead of the dot
	Progress, Opacity float64
	Fail, Good, Fall  float64
	Ping              bool

	// Lane is which lane of a two-lane connector it rides: -1 the
	// request lane, 1 the reply lane, between while it turns round.
	Lane float64
	// Text is shown on a card instead of the dot; while it changes, Was
	// is the text going and TextMix how far the change has got.
	Text, Was string
	TextMix   float64
	// Alt is the card's other text (the reply, or the request), so the
	// card keeps one stopping place for both
	Alt string
	// Spend is a meter it takes a token from: SpendFly is 0 before, between
	// while the token arcs from dot SpendSlot onto the card, 1 once there.
	Spend     *c.Element
	SpendSlot int
	SpendFly  float64
}

// Packets returns the packets in flight.
func (m Moment) Packets() []Packet {
	var out []Packet
	for _, s := range m.plan.sends {
		t := m.T - s.Start
		if t < 0 {
			continue
		}
		if len(s.Legs) > 0 {
			if pk, ok := s.legPacket(m.T); ok {
				out = append(out, pk)
			}
			continue
		}
		pk := Packet{Edge: s.Edge, Ping: s.Ping, Opacity: 1, Carry: s.Carry, Text: s.Text}
		edge := func(p float64) float64 { return clamp(math.Min(p, 1-p) * 8) }
		switch {
		case t <= s.Dur:
			pk.Progress = EaseFunc(s.Ease, t/s.Dur)
			pk.Opacity = clamp(pk.Progress * 8)
			if !s.Reply && !s.Drop {
				pk.Opacity = edge(pk.Progress)
			}
			if s.Ping {
				f := clamp((t/s.Dur - .5) / .5)
				f = f * f * (3 - 2*f)
				if s.OK {
					pk.Good = f
				} else {
					pk.Fail = f
				}
			}
		case s.Drop && t <= s.Dur+.5:
			f := (t - s.Dur) / .5
			pk.Progress, pk.Fail, pk.Fall, pk.Opacity = 1, math.Min(1, f*3), Ease(f)*14, 1-Ease(f)
		case s.Reply && t > s.Dur+s.Hold && t <= 2*s.Dur+s.Hold:
			pk.Progress = 1 - EaseFunc(s.Ease, (t-s.Dur-s.Hold)/s.Dur)
			pk.Opacity = clamp(math.Min(1-pk.Progress, pk.Progress) * 8)
		default:
			continue
		}
		out = append(out, pk)
	}
	return out
}

// Focus returns the emphasised lines of a code or diff block: the selection
// being left, the one being moved to (nil means all lines) and progress.
func (m Moment) Focus(e *c.Element) (from, to source.Selection, mix float64) {
	if e.Code != nil {
		from, to = e.Code.Focus, e.Code.Focus
	}
	mix = 1
	for _, mk := range m.plan.marks[e] {
		if m.T < mk.Start {
			break
		}
		from, to = to, mk.Lines
		mix = 1
		if mk.Dur > 0 {
			mix = clamp(EaseFunc(mk.Ease, (m.T-mk.Start)/mk.Dur))
		}
	}
	return
}

// Cells returns which array cells are emphasised: the set being left, the
// set being moved to (nil means all) and progress.
func (m Moment) Cells(e *c.Element) (from, to []int, mix float64) {
	mix = 1
	for _, mk := range m.plan.marks[e] {
		if mk.Cells == nil || m.T < mk.Start {
			continue
		}
		from, to = to, mk.Cells
		mix = 1
		if mk.Dur > 0 {
			mix = clamp(EaseFunc(mk.Ease, (m.T-mk.Start)/mk.Dur))
		}
	}
	return
}

// PointerPos is where a named pointer is, in cells; fractional while moving.
type PointerPos struct {
	Name string
	Pos  float64
}

// Pointers returns the array's pointers at this moment.
func (m Moment) Pointers(e *c.Element) []PointerPos {
	if e.Array == nil {
		return nil
	}
	pos := map[string]float64{}
	var names []string
	for _, p := range e.Array.Pointers {
		pos[p.Name] = float64(p.Index)
		names = append(names, p.Name)
	}
	for _, mv := range m.plan.ptrs[e] {
		if m.T < mv.Start {
			break
		}
		if _, ok := pos[mv.Name]; !ok {
			names = append(names, mv.Name)
			pos[mv.Name] = float64(mv.To)
			continue
		}
		f := 1.0
		if mv.Dur > 0 {
			f = EaseFunc(mv.Ease, (m.T-mv.Start)/mv.Dur)
		}
		pos[mv.Name] += (float64(mv.To) - pos[mv.Name]) * f
	}
	out := make([]PointerPos, len(names))
	for i, n := range names {
		out[i] = PointerPos{n, pos[n]}
	}
	return out
}

// Slots returns, for each value of the array in its original order, the
// cell it sits in; fractional while a swap is under way.
func (m Moment) Slots(e *c.Element) []float64 {
	if e.Array == nil {
		return nil
	}
	n := len(e.Array.Values)
	at := make([]int, n) // value index -> slot
	in := make([]int, n) // slot -> value index
	for i := range at {
		at[i], in[i] = i, i
	}
	out := make([]float64, n)
	for i := range out {
		out[i] = float64(i)
	}
	for _, sw := range m.plan.swaps[e] {
		if m.T < sw.Start || sw.I < 0 || sw.J < 0 || sw.I >= n || sw.J >= n {
			continue
		}
		a, b := in[sw.I], in[sw.J]
		f := 1.0
		if sw.Dur > 0 {
			f = EaseFunc(sw.Ease, (m.T-sw.Start)/sw.Dur)
		}
		if f < 1 {
			for v := range out {
				out[v] = float64(at[v])
			}
			out[a] = float64(sw.I) + float64(sw.J-sw.I)*f
			out[b] = float64(sw.J) + float64(sw.I-sw.J)*f
			return out
		}
		at[a], at[b] = sw.J, sw.I
		in[sw.I], in[sw.J] = b, a
	}
	for v := range out {
		out[v] = float64(at[v])
	}
	return out
}

// Playhead returns the playhead of a timeline: its share of the axis and
// whether it is showing.
func (m Moment) Playhead(e *c.Element) (float64, bool) {
	segs := m.plan.plays[e]
	if len(segs) == 0 || m.T < segs[0].Start {
		return 0, false
	}
	pos := 0.0
	for _, sg := range segs {
		if m.T < sg.Start {
			break
		}
		f := 1.0
		if sg.Dur > 0 {
			f = clamp((m.T - sg.Start) / sg.Dur)
		}
		pos = sg.From + (sg.To-sg.From)*f
	}
	return pos, true
}

// HasPlay reports whether the element has a play step in this scene, and
// whether it has not started yet, so content it reveals can stay hidden.
func (m Moment) HasPlay(e *c.Element) (Anim, bool) {
	segs := m.plan.plays[e]
	if len(segs) == 0 {
		return Anim{}, false
	}
	a := Anim{Mode: "play", Start: segs[0].Start, Dur: segs[0].Dur}
	return a, m.T < a.Start
}

// Heading returns the scene's heading: the current say line's caption, the
// one it replaces and how far the change has got, and an opacity. The first
// heading shows from the scene's start, so a scene opens with its idea.
func (m Moment) Heading() (text, prev string, mix, op float64) {
	sp := m.plan
	cur := -1
	for i, cp := range sp.captions {
		if i == 0 || m.T >= cp.Start {
			cur = i
		}
	}
	if cur < 0 {
		if sp.Scene.Heading != "" {
			op = math.Min(clamp(m.T/0.3), clamp((sp.Dur-m.T)/0.3))
			return sp.Scene.Heading, "", 1, op
		}
		return "", "", 0, 0
	}
	text, mix = sp.captions[cur].Text, 1
	if cur > 0 && sp.captions[cur-1].Text != text {
		prev = sp.captions[cur-1].Text
		mix = clamp((m.T - sp.captions[cur].Start) / 0.35)
	}
	op = math.Min(clamp(m.T/0.3), clamp((sp.Dur-m.T)/0.3))
	return text, prev, mix, op
}

// Subtitle returns the words being spoken now, the seconds since their line
// began and an opacity. Only lines with real speech have subtitles.
func (m Moment) Subtitle() (words []c.SaidWord, elapsed, op float64) {
	for _, cp := range m.plan.captions {
		if cp.Speech <= 0 || len(cp.Said) == 0 {
			continue
		}
		end := cp.Start + cp.Speech
		if m.T >= cp.Start && m.T <= end+0.35 {
			words, elapsed = cp.Said, m.T-cp.Start
			op = math.Min(clamp(elapsed/0.12), clamp((end+0.35-m.T)/0.3))
		}
	}
	return words, elapsed, op
}

// GlideTime is how long carried elements take to move to their new places.
const GlideTime = 0.7

// Glide returns how far carried elements have moved from where the
// previous scene left them (0) to their places in this scene (1).
func (m Moment) Glide() float64 { return Ease(clamp(m.T / GlideTime)) }

// Isolation returns the isolation in effect and how far its element has
// lifted out (0 in its place, 1 in the spotlight), or nil.
func (m Moment) Isolation() (*Isolation, float64) {
	for i := range m.plan.isos {
		iso := &m.plan.isos[i]
		if m.T < iso.Start {
			continue
		}
		if m.T < iso.Back {
			return iso, Ease(clamp((m.T - iso.Start) / iso.Dur))
		}
		if m.T < iso.Back+iso.BackDur {
			return iso, 1 - Ease(clamp((m.T-iso.Back)/iso.BackDur))
		}
	}
	return nil, 0
}

// Flying returns the elements away from their own place at this moment:
// each is between A and B (nil is its own place), W of the way to B.
func (m Moment) Flying() map[*c.Element]FlyAt {
	var out map[*c.Element]FlyAt
	for e, fl := range m.plan.flys {
		var cur *FlyAt
		for _, f := range fl {
			if m.T < f.Start {
				break
			}
			p := EaseFunc(f.Ease, clamp((m.T-f.Start)/f.Dur))
			switch {
			case f.Stay:
				cur = &FlyAt{A: f.From, B: f.Src, W: p}
			case m.T > f.Start+f.Dur:
				cur = nil // arrived home, or gone
			case f.Out:
				cur = &FlyAt{B: f.Src, W: p, Resize: true}
			default:
				cur = &FlyAt{A: f.Src, W: p, Resize: true}
			}
		}
		if cur == nil || cur.A == nil && cur.B == nil || cur.B == nil && cur.W >= 1 {
			continue
		}
		if out == nil {
			out = map[*c.Element]FlyAt{}
		}
		out[e] = *cur
	}
	return out
}

// FlyAt places a travelling element W of the way from A's place to B's
// (nil is its own place). Resize grows or shrinks it to the size of the
// place it is at; otherwise it keeps its own size.
type FlyAt struct {
	A, B   *c.Element
	W      float64
	Resize bool
}

// Travellers are the elements send steps carry along connectors in
// place of a dot; they are seen only while they ride.
func (m Moment) Travellers() map[*c.Element]bool { return m.plan.travellers }

// NumFormat describes a numeric string with optional prefix, suffix,
// thousands commas, and decimal precision (e.g. "$1,250.50", "99.5%", "42 ms").
type NumFormat struct {
	Prefix   string
	Suffix   string
	Value    float64
	Decimals int
	Commas   bool
}

var (
	numTokenRe = regexp.MustCompile(`^([^\d]*?)([+-]?(?:\d{1,3}(?:,\d{3})+|\d+)(?:\.\d+)?)([^\d]*)$`)
	relDeltaRe = regexp.MustCompile(`^[+-]\d+(?:\.\d+)?$`)
)

// ParseNumeric parses a string containing a single numeric value with optional
// prefix, suffix, commas, and decimals. Strings with inline markup or multiple
// numbers return ok=false.
func ParseNumeric(s string) (NumFormat, bool) {
	if s == "" || strings.ContainsAny(s, "{}") || strings.Contains(s, "==") || strings.Contains(s, "__") {
		return NumFormat{}, false
	}
	m := numTokenRe.FindStringSubmatch(s)
	if m == nil {
		return NumFormat{}, false
	}
	prefix, numStr, suffix := m[1], m[2], m[3]
	neg := false
	if strings.HasPrefix(prefix, "-") && isCurrencyPrefix(prefix[1:]) && !strings.HasPrefix(numStr, "-") && !strings.HasPrefix(numStr, "+") {
		neg = true
		prefix = prefix[1:]
	}
	commas := strings.Contains(numStr, ",")
	clean := strings.ReplaceAll(numStr, ",", "")
	val, err := strconv.ParseFloat(clean, 64)
	if err != nil {
		return NumFormat{}, false
	}
	if neg {
		val = -val
	}
	dec := 0
	if _, frac, ok := strings.Cut(clean, "."); ok {
		dec = len(frac)
	}
	return NumFormat{Prefix: prefix, Suffix: suffix, Value: val, Decimals: dec, Commas: commas}, true
}

// FormatNumeric formats val using the prefix, suffix, commas, and decimals of nf.
func FormatNumeric(nf NumFormat, val float64) string {
	scale := math.Pow(10, float64(nf.Decimals))
	rounded := math.Round(val*scale) / scale
	neg := rounded < 0
	absVal := math.Abs(rounded)
	if absVal == 0 {
		neg = false
	}
	raw := strconv.FormatFloat(absVal, 'f', nf.Decimals, 64)
	intPart, fracPart, hasDot := strings.Cut(raw, ".")
	if nf.Commas && len(intPart) > 3 {
		intPart = addCommas(intPart)
	}
	numStr := intPart
	if hasDot {
		numStr += "." + fracPart
	}
	if neg {
		if isCurrencyPrefix(nf.Prefix) {
			return "-" + nf.Prefix + numStr + nf.Suffix
		}
		return nf.Prefix + "-" + numStr + nf.Suffix
	}
	return nf.Prefix + numStr + nf.Suffix
}

func addCommas(digits string) string {
	n := len(digits)
	var b strings.Builder
	rem := n % 3
	if rem == 0 {
		rem = 3
	}
	b.WriteString(digits[:rem])
	for i := rem; i < n; i += 3 {
		b.WriteByte(',')
		b.WriteString(digits[i : i+3])
	}
	return b.String()
}

func isCurrencyPrefix(s string) bool {
	return s == "$" || s == "€" || s == "£" || s == "¥"
}

func applyRelativeText(cur, next string) string {
	if !relDeltaRe.MatchString(next) {
		return next
	}
	delta, err := strconv.ParseFloat(next, 64)
	if err != nil {
		return next
	}
	nf, ok := ParseNumeric(cur)
	if !ok {
		return next
	}
	if _, frac, hasDot := strings.Cut(next, "."); hasDot && len(frac) > nf.Decimals {
		nf.Decimals = len(frac)
	}
	return FormatNumeric(nf, nf.Value+delta)
}

// MetricText returns the interpolated display text when a `metric` element is
// rolling smoothly between two numeric values via a `set` step, with rolling=true.
// Outside a numeric transition, it returns ("", false).
func (m Moment) MetricText(e *c.Element) (text string, rolling bool) {
	if e.Kind() != "metric" {
		return "", false
	}
	cur := e.Text
	for _, ts := range m.plan.sets {
		if ts.El != e {
			continue
		}
		if m.T < ts.Start {
			break
		}
		prev := cur
		cur = ts.Text
		if ts.Dur > 0 && m.T < ts.Start+ts.Dur {
			nfA, okA := ParseNumeric(prev)
			nfB, okB := ParseNumeric(cur)
			if !okA || !okB || nfA.Prefix != nfB.Prefix || nfA.Suffix != nfB.Suffix {
				return "", false
			}
			f := EaseFunc(ts.Ease, clamp((m.T-ts.Start)/ts.Dur))
			nf := nfB
			nf.Commas = nfA.Commas || nfB.Commas
			if nfA.Decimals > nf.Decimals {
				nf.Decimals = nfA.Decimals
			}
			val := nfA.Value + (nfB.Value-nfA.Value)*f
			return FormatNumeric(nf, val), true
		}
	}
	return "", false
}
