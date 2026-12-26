// Package motion gives steps their meaning over time. It turns a video's
// scenes into a plan: when each element enters and leaves, when states
// change, where the camera points and which caption shows. A frame is then
// a pure function of time, so frames can be drawn in parallel.
package motion

import (
	"github.com/nessalabs/nessa-video/internal/diag"
	"github.com/nessalabs/nessa-video/internal/markup"
	"github.com/nessalabs/nessa-video/internal/selector"
	"math"
	"strconv"
	"strings"
	"time"

	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/source"
)

// Timings are durations in seconds, normally read from the theme.
type Timings struct {
	Draw, Fade, Rise, State, Camera, Send, CharTyping float64
	Stagger, PartStagger, Lead, Hold, WordsPerSec     float64
}

// DefaultTimings match the hairline theme.
func DefaultTimings() Timings {
	return Timings{Draw: .6, Fade: .35, Rise: .45, State: .3, Camera: .7, Send: .8, CharTyping: .02,
		Stagger: .15, PartStagger: .06, Lead: .2, Hold: .8, WordsPerSec: 2.8}
}

// Anim is one timed effect on one element, in scene seconds.
type Anim struct {
	Mode       string // draw, fade, rise, pop, slide-*, type, none
	Start, Dur float64
	Ease       string // linear, in, out, in-out, spring ("" -> in-out)
}

func (a Anim) progress(t float64) float64 {
	if a.Dur <= 0 {
		if t >= a.Start {
			return 1
		}
		return 0
	}
	return EaseFunc(a.Ease, clamp((t-a.Start)/a.Dur))
}

func (a Anim) end() float64 { return a.Start + a.Dur }

// Effect is a transient attention animation on one element (pulse or shake).
type Effect struct {
	Kind       string // "pulse" or "shake"
	Start, Dur float64
	Ease       string
}

// StateChange moves an element from one state to another.
type StateChange struct {
	El       *c.Element
	From, To string
	Start    float64
	Dur      float64
	Ease     string
}

// CameraMove frames a target (nil for the whole stage).
type CameraMove struct {
	From, To   *c.Element
	Start, Dur float64
	Ease       string
}

// Caption is a line of text shown from Start until the next caption or the
// scene's end. Step is the say step's index in its scene; Speech is the
// narration length when the line is spoken.
type Caption struct {
	Text   string
	Start  float64
	Step   int
	Speech float64
	Words  []c.WordTime
	Said   []c.SaidWord // the spoken words, timed from the voice when it spoke
}

// Mark changes which lines of a code block, or cells of an array, are emphasised.
type Mark struct {
	Lines      source.Selection
	Cells      []int
	Names      []string // chart rows or timeline spans (row=, span=)
	Note       string   // the readout a timeline shows for its span
	Start, Dur float64
	Ease       string
}

// PointerMove moves a named array pointer to another cell.
type PointerMove struct {
	Name       string
	To         int
	Start, Dur float64
	Ease       string
}

// SwapMove exchanges two array cells.
type SwapMove struct {
	I, J       int
	Start, Dur float64
	Ease       string
}

// Send moves a packet along a connector. Reply brings it back after Hold;
// Drop turns it red where it arrives; a ping (Ping) is a small dot that
// turns green, or red when OK is false because its target is down.
type Send struct {
	Edge        *c.Element
	Carry       *c.Element // an element that rides the connector instead of the dot
	Start, Dur  float64
	Hold        float64
	Ease        string
	Reply, Drop bool
	Ping, OK    bool

	// Hops are the connectors it travels, Edge the first; Legs time a
	// send that is more than a dot along one connector (see Leg).
	Hops      []*c.Element
	Legs      []Leg
	Text      string     // shown on a card instead of the dot
	ReplyText string     // the card's text on the way back (reply=)
	Spend     *c.Element // a meter it takes one token from (spend=)
	SpendSlot int        // which of the meter's dots it takes
	SpendAt   float64    // when the token is on the card
}

// FlowChange is a child of a live container (`flow=live`) joining its
// flow (In) or leaving it, its siblings gliding over Dur from Start.
type FlowChange struct {
	El         *c.Element
	In         bool
	Start, Dur float64
}

// TextSet is a `set` step: El's text becomes Text from Start over Dur.
type TextSet struct {
	El         *c.Element
	Text       string
	Start, Dur float64
	Ease       string
}

// Isolation lifts El out of its scene to a spotlight from Start over Dur,
// with Aside (if any) beside it, and brings it back from Back over
// BackDur (Back is +Inf until a return step).
type Isolation struct {
	El, Aside        *c.Element
	Layout, Backdrop string
	Start, Dur       float64
	Back, BackDur    float64
}

// Fly moves an element between its own place and Src's: in, from Src to
// its place as it appears; out, back to Src as it leaves.
type Fly struct {
	Src        *c.Element
	Out        bool
	Start, Dur float64
	Ease       string
	// a move: from From's place (nil: its own) to Src's, staying there
	Stay bool
	From *c.Element
}

// IsoTime is how long an isolated element takes to lift out or go back.
const IsoTime = 0.9

// FlowTime is how long siblings take to make room or close a gap.
const FlowTime = 0.5

// live reports whether e sits directly in a live container.
func live(e *c.Element) bool {
	p := e.ParentElement()
	return p != nil && prop(p, "flow", "") == "live"
}

type Sound c.Sound

// ScenePlan is the timeline of one scene.
type ScenePlan struct {
	Sounds     []Sound
	Moments    []NamedMoment
	Scene      *c.Scene
	Start, Dur float64 // Start is in video seconds

	enter      map[*c.Element]Anim
	exit       map[*c.Element]Anim
	types      map[*c.Element]Anim
	effects    map[*c.Element][]Effect
	initial    map[*c.Element]string
	changes    map[*c.Element][]StateChange
	camera     []CameraMove
	camInit    *c.Element
	captions   []Caption
	sends      []Send
	timeline   []StepTime
	marks      map[*c.Element][]Mark
	ptrs       map[*c.Element][]PointerMove
	swaps      map[*c.Element][]SwapMove
	plays      map[*c.Element][]PlaySeg
	flow       []FlowChange // children joining or leaving live containers
	isos       []Isolation
	flys       map[*c.Element][]Fly
	travellers map[*c.Element]bool // elements only seen riding a connector
	sets       []TextSet
	tones      map[*c.Element][]ToneSet // colour changes from set … tone=
	orders     []OrderChange            // move #x first|last
	lanes      map[*c.Element]bool      // connectors with a reply lane
	endState   map[*c.Element]string    // by identity
	endCam     *c.Element               // identity
	closeAt    float64                  // when exits for the next scene's clear begin; 0 if none
	stepsEnd   float64                  // when the last step finishes

	// chart sets, sorts and growth, and elements a show step brought in (data.go)
	data map[*c.Element]*dataPlan
	late map[*c.Element]bool
}

// Plan is the whole video's timeline.
type Plan struct {
	Diags  diag.List
	Scenes []*ScenePlan
	Total  float64
}

// New plans every scene of v.
func New(v *c.Video, tm Timings) *Plan {
	p := &Plan{}
	var prev *ScenePlan
	for i, sc := range v.Scenes {
		sp := planScene(sc, prev, tm, &p.Diags)
		if err := sp.bindSpeech(tm); err != nil {
			p.Diags.Errorf(sc.Pos, "use a short spoken scene with one human.talk actor", "%s", err)
		}
		sp.checkMoments(&p.Diags)
		// elements that the next scene clears leave at the end of this one
		if i+1 < len(v.Scenes) {
			sp.planClearExits(v.Scenes[i+1], tm)
		}
		sp.Start = p.Total
		p.Total += sp.Dur
		p.Scenes = append(p.Scenes, sp)
		prev = sp
	}
	return p
}

// At finds the scene playing at video time t and the time within it.
func (p *Plan) At(t float64) (*ScenePlan, float64) {
	for _, sp := range p.Scenes {
		if t < sp.Start+sp.Dur {
			return sp, math.Max(0, t-sp.Start)
		}
	}
	last := p.Scenes[len(p.Scenes)-1]
	return last, last.Dur
}

func modeDur(mode string, tm Timings) float64 {
	switch mode {
	case "draw":
		return tm.Draw
	case "rise", "slide-left", "slide-right", "slide-up", "slide-down":
		return tm.Rise
	case "pop":
		return tm.Fade
	case "none":
		return 0
	default:
		return tm.Fade
	}
}

func prop(e *c.Element, key, def string) string {
	if v, ok := e.Computed[key]; ok {
		return v.Value
	}
	return def
}

func seconds(s string) (float64, bool) {
	d, err := time.ParseDuration(strings.TrimPrefix(s, "+"))
	if err != nil {
		return 0, false
	}
	return d.Seconds(), true
}

func planScene(sc *c.Scene, prev *ScenePlan, tm Timings, ds *diag.List) *ScenePlan {
	sp := &ScenePlan{Scene: sc, enter: map[*c.Element]Anim{}, exit: map[*c.Element]Anim{},
		types: map[*c.Element]Anim{}, effects: map[*c.Element][]Effect{},
		initial: map[*c.Element]string{}, changes: map[*c.Element][]StateChange{},
		marks: map[*c.Element][]Mark{},
		ptrs:  map[*c.Element][]PointerMove{}, swaps: map[*c.Element][]SwapMove{},
		plays: map[*c.Element][]PlaySeg{}, flys: map[*c.Element][]Fly{}, travellers: map[*c.Element]bool{},
		endState: map[*c.Element]string{}, tones: map[*c.Element][]ToneSet{}}
	meterVal := map[*c.Element]float64{} // meters' values as steps leave them
	meterAt := func(e *c.Element) float64 {
		if v, ok := meterVal[e]; ok {
			return v
		}
		return meterNum(e.Text)
	}
	textVal := map[*c.Element]string{} // elements' text values as steps leave them (for relative set)
	textAt := func(e *c.Element) string {
		if v, ok := textVal[e]; ok {
			return v
		}
		return e.Text
	}

	// carried elements keep their state and the camera keeps its target
	byIdentity := map[*c.Element]*c.Element{}
	prevByID := map[*c.Element]*c.Element{}
	if prev != nil {
		prev.Scene.Root.Walk(func(e *c.Element) { prevByID[e.Identity()] = e })
	}
	sc.Root.Walk(func(e *c.Element) {
		byIdentity[e.Identity()] = e
		if prev != nil && e.Carried {
			if s, ok := prev.endState[e.Identity()]; ok {
				sp.initial[e] = s
			}
			// pointers and marks stay where the last scene left them
			if pe := prevByID[e.Identity()]; pe != nil {
				for _, mv := range prev.ptrs[pe] {
					mv.Start, mv.Dur = -1, 0
					sp.ptrs[e] = append(sp.ptrs[e], mv)
				}
				if mk := prev.marks[pe]; len(mk) > 0 {
					last := mk[len(mk)-1]
					last.Start, last.Dur = -1, 0
					sp.marks[e] = append(sp.marks[e], last)
				}
				sp.carryData(prev, pe, e)
				sp.carryPlot(prev, pe, e)
			}
		}
	})
	if prev != nil && prev.endCam != nil {
		sp.camInit = byIdentity[prev.endCam]
	}

	// elements a show step names wait for it instead of entering now
	waiting := map[*c.Element]bool{}
	// a diagram with reveal=steps starts empty: walk and show bring in its parts
	building := map[*c.Element]bool{}
	sc.Root.Walk(func(e *c.Element) {
		if e.Carried || prop(e, "reveal", "") != "steps" {
			return
		}
		building[e] = true
		for _, ch := range e.Children {
			if ch.Edge == nil {
				waiting[ch] = true
			}
		}
	})
	// parts the last scene never showed are still to come
	if prev != nil {
		sc.Root.Walk(func(e *c.Element) {
			if !e.Carried || e.Edge != nil {
				return
			}
			if pe := prevByID[e.Identity()]; pe != nil {
				if a, ok := prev.enter[pe]; ok && math.IsInf(a.Start, 1) {
					waiting[e] = true
					if p := e.ParentElement(); p != nil {
						building[p] = true
					}
				}
			}
		})
	}
	linkAt := map[*c.Element]float64{} // links a walk draws as it reaches the next part
	// an aside appears only when an isolate step brings it in
	sc.Root.Walk(func(e *c.Element) {
		if e.Kind() == "aside" {
			waiting[e] = true
		}
	})
	shownLater := map[*c.Element]bool{} // brought in by a show step of their own
	for _, st := range sc.Steps {
		if st.Verb == "show" && st.Target != nil {
			for _, e := range c.Select(sc.Root, st.Target) {
				waiting[e] = true
				shownLater[e] = true
			}
		}
	}
	// inWaiting reports whether e, or something holding it, waits for show
	inWaiting := func(e *c.Element) bool {
		for x := e; x != nil; x = x.ParentElement() {
			if waiting[x] {
				return true
			}
		}
		return false
	}

	// entering: new top-level elements one after another, parts staggered
	cursor := tm.Lead
	var enterEnd float64
	showing := false // place is entering an element for a show step
	var place func(e *c.Element, start float64)
	place = func(e *c.Element, start float64) {
		if (e.Carried && !showing) || e.Edge != nil || (waiting[e] && !showing) {
			return
		}
		mode := prop(e, "enter", "fade")
		a := Anim{Mode: mode, Start: start, Dur: modeDur(mode, tm), Ease: prop(e, "ease", "")}
		sp.enter[e] = a
		enterEnd = math.Max(enterEnd, sp.planGrow(e, a))
		stagger := tm.PartStagger
		if v, ok := seconds(prop(e, "stagger", "")); ok {
			stagger = v
		}
		i := 0
		for _, ch := range e.Children {
			if ch.Edge != nil || showing && shownLater[ch] {
				continue // a part with its own show step waits for it
			}
			place(ch, start+float64(i)*stagger)
			i++
		}
	}
	for _, e := range sc.Root.Children {
		if e.Carried || e.Edge != nil {
			continue
		}
		place(e, cursor)
		cursor += tm.Stagger
	}
	// connectors draw once both ends are visible; those touching an element
	// that waits for show are timed after the steps
	var later []*c.Element
	connect := func(e *c.Element, from float64) float64 {
		start := from
		for _, end := range endsOf(sc, e) {
			a, ok := sp.enter[end]
			if !ok && inWaiting(end) { // an end never shown: the link stays hidden
				start = math.Inf(1)
				continue
			}
			if ok {
				start = math.Max(start, a.end())
			}
		}
		if at, ok := linkAt[e]; ok && !math.IsInf(start, 1) {
			start = at
		}
		if math.IsInf(start, 1) {
			sp.enter[e] = Anim{Mode: "fade", Start: math.Inf(1)}
			return 0
		}
		mode := prop(e, "enter", "draw")
		a := Anim{Mode: mode, Start: start, Dur: modeDur(mode, tm), Ease: prop(e, "ease", "")}
		sp.enter[e] = a
		return a.end()
	}
	sc.Root.Walk(func(e *c.Element) {
		if e.Edge == nil {
			return
		}
		for _, end := range endsOf(sc, e) {
			if inWaiting(end) {
				later = append(later, e)
				return
			}
		}
		if e.Carried {
			return
		}
		if o := e.OwnerElement(); o != nil && inWaiting(o) {
			later = append(later, e)
			return
		}
		enterEnd = math.Max(enterEnd, connect(e, tm.Lead))
	})

	// steps
	state := func(e *c.Element) string {
		if ch := sp.changes[e]; len(ch) > 0 {
			return ch[len(ch)-1].To
		}
		if s, ok := sp.initial[e]; ok {
			return s
		}
		return prop(e, "state", "rest")
	}
	cam := sp.camInit
	t := enterEnd
	if t > 0 {
		t += 0.15
	}
	prevStart := t
	moments := map[string]momentTime{}
	var cursorPrecision, prevPrecision, wordPrecision, voicePrecision, sendPrecision precision
	var captionNeed, voiceFree float64
	var hold float64
	var line *spokenLine // the last say line, for on=
	var lastSendArrive, lastSendReply float64
	hasSend := false
	// the scene's opening line may start as the scene draws in when only
	// instant steps (clear, or with-less state set-up) come before it
	firstStep := 0
	for firstStep < len(sc.Steps) && (sc.Steps[firstStep].Verb == "clear" || sc.Steps[firstStep].Sound != nil) {
		firstStep++
	}
	for si, st := range sc.Steps {
		start := t
		startPrecision := cursorPrecision
		if st.With {
			startPrecision = prevPrecision
			start = prevStart
		}
		phrase, onWord := st.Lookup("on")
		if onWord && line != nil {
			start = line.at(phrase)
			startPrecision = wordPrecision
		}
		if st.Hook != "" && hasSend {
			startPrecision = sendPrecision
			switch st.Hook {
			case "arrive":
				start = lastSendArrive
			case "reply":
				start = lastSendReply
			}
		}
		if v, ok := st.Lookup("at"); ok {
			if st.MomentRef != "" {
				ref := moments[st.MomentRef]
				start = ref.seconds + st.MomentOffset
				startPrecision = ref.precision
			} else if d, ok := seconds(v); ok {
				startPrecision = scripted
				if strings.HasPrefix(v, "+") {
					startPrecision = prevPrecision
					start = prevStart + d
				} else {
					start = d
				}
			}
		}
		if st.Sound != nil {
			cue := Sound(*st.Sound)
			if _, timed := st.Lookup("at"); !timed && !st.With && !onWord && st.Hook == "" {
				start = 0
			}
			cue.Start = start
			sp.Sounds = append(sp.Sounds, cue)
			sp.timeline = append(sp.timeline, StepTime{Verb: st.Verb, Line: st.Pos.Line, Start: start, Dur: cue.Duration, Text: cue.Path})
			continue
		}
		var durationPrecision precision
		stepEase, _ := st.Lookup("ease")
		var targets []*c.Element
		if st.Target != nil {
			targets = c.Select(sc.Root, st.Target)
		}
		dur := 0.0
		switch st.Verb {
		case "focus", "dim", "active", "select", "trace", "rest", "mark":
			dur = tm.State
		case "pulse", "shake":
			dur = 0.55
		case "leave":
			if len(targets) > 0 {
				mode := prop(targets[0], "exit", "fade")
				if v, ok := st.Lookup("exit"); ok {
					mode = v
				}
				dur = modeDur(mode, tm)
			}
		case "camera", "zoom":
			dur = tm.Camera
		case "send", "ping":
			dur = tm.Send
			if st.Verb == "ping" {
				dur = tm.Send * 1.3
			}
			for _, a := range st.Args {
				switch a {
				case "reply":
					dur = 2*tm.Send + .4
				case "drop":
					dur = tm.Send + .5
				}
			}
		case "fail", "recover":
			dur = tm.State * 1.6
		case "move":
			dur = tm.Camera
		case "isolate":
			dur = IsoTime
		case "return":
			dur = IsoTime
		case "ptr":
			dur = .45
		case "swap":
			dur = .6
		case "set":
			dur = FlowTime
		case "play":
			dur = 2
		case "show":
			if _, ok := st.Lookup("from"); ok {
				dur = .7
			}
			for _, e := range targets {
				dur = math.Max(dur, modeDur(prop(e, "enter", "fade"), tm))
				if live(e) {
					dur = math.Max(dur, FlowTime)
				}
			}
		case "walk":
			dur = float64(len(st.Args)) * walkStep(targets, building)
		case "type":
			chars := 0
			for _, e := range targets {
				for _, ln := range e.Body {
					chars += len(ln)
				}
				chars += len(e.Text)
			}
			dur = math.Max(.4, float64(chars)*tm.CharTyping)
		case "wait":
			if len(st.Args) > 0 {
				dur, _ = seconds(st.Args[0])
			}
		case "hold":
			if len(st.Args) > 0 {
				h, _ := seconds(st.Args[0])
				hold += h
			}
		}
		// a play started while a line is spoken lasts the rest of the line,
		// so a diagram unfolds as it is talked through
		_, stepwise := st.Lookup("to")
		if st.Verb == "play" && stepwise {
			dur = .8 // one step of a diagram told piece by piece
			// a git history gets time for every command it runs
			for _, e := range targets {
				if e.Git == nil {
					continue
				}
				from := 0.0
				if segs := sp.plays[e]; len(segs) > 0 {
					from = segs[len(segs)-1].To
				}
				v, _ := st.Lookup("to")
				steps := (playTo(e, v) - from) * float64(len(e.Git.Cmds))
				dur = math.Max(dur, steps*.75)
			}
		} else if st.Verb == "play" && line != nil && start >= line.start && start < line.start+line.speech {
			durationPrecision = voicePrecision
			dur = math.Max(1, line.start+line.speech-start)
			for _, e := range targets {
				if e.Git != nil { // at least a beat per command left to run
					from := 0.0
					if segs := sp.plays[e]; len(segs) > 0 {
						from = segs[len(segs)-1].To
					}
					dur = math.Max(dur, (1-from)*float64(len(e.Git.Cmds))*.6)
				}
			}
		}
		if st.Verb == "play" {
			inLine := line != nil && start >= line.start && start < line.start+line.speech
			dur = sp.plotPlayDur(st, targets, dur, inLine)
		}
		dur = dataDur(st, targets, dur)
		if v, ok := st.Lookup("for"); ok {
			if d, ok := seconds(v); ok {
				dur = d
				durationPrecision = scripted
			}
		}

		switch st.Verb {
		case "focus", "dim", "active", "select", "trace", "rest", "fail", "recover":
			if st.Verb == "rest" && st.Target == nil {
				// Bare `rest` resets every non-rest element in the scene back to rest.
				sc.Root.Walk(func(e *c.Element) {
					if e == sc.Root {
						return
					}
					if cur := state(e); cur != "rest" {
						sp.changes[e] = append(sp.changes[e], StateChange{El: e, From: cur, To: "rest", Start: start, Dur: dur, Ease: stepEase})
					}
				})
				break
			}
			to := st.Verb
			switch to {
			case "fail":
				to = "down"
			case "recover":
				to = "rest"
			}
			for _, e := range targets {
				sp.changes[e] = append(sp.changes[e], StateChange{El: e, From: state(e), To: to, Start: start, Dur: dur, Ease: stepEase})
			}
			if st.Verb == "focus" && hasArg(st.Args, "only") {
				focused := map[*c.Element]bool{}
				for _, e := range targets {
					focused[e] = true
				}
				dimmed := map[*c.Element]bool{}
				for _, e := range targets {
					p := e.ParentElement()
					if p == nil {
						continue
					}
					for _, sib := range p.Children {
						if sib == e || focused[sib] || dimmed[sib] || sib.Edge != nil || sib.Kind() == "aside" || sib.Kind() == "badge" || containsAny(sib, focused) {
							continue
						}
						dimmed[sib] = true
						sp.changes[sib] = append(sp.changes[sib], StateChange{El: sib, From: state(sib), To: "dim", Start: start, Dur: dur, Ease: stepEase})
					}
				}
			}
		case "pulse", "shake":
			for _, e := range targets {
				sp.effects[e] = append(sp.effects[e], Effect{Kind: st.Verb, Start: start, Dur: dur, Ease: stepEase})
			}
		case "leave":
			for _, e := range targets {
				mode := prop(e, "exit", "fade")
				if v, ok := st.Lookup("exit"); ok {
					mode = v
				}
				exitEase := prop(e, "ease", "")
				if stepEase != "" {
					exitEase = stepEase
				}
				sp.exit[e] = Anim{Mode: mode, Start: start, Dur: dur, Ease: exitEase}
				if v, ok := st.Lookup("to"); ok {
					if sel, err := selector.ParseSelector(v); err == nil {
						if dst := c.Select(sc.Root, sel); len(dst) > 0 {
							sp.flys[e] = append(sp.flys[e], Fly{Src: dst[0], Out: true, Start: start, Dur: dur, Ease: exitEase})
						}
					}
				}
				if live(e) { // the gap closes once it has gone
					sp.flow = append(sp.flow, FlowChange{El: e, Start: start + dur, Dur: FlowTime})
				}
			}
			if len(targets) > 0 && live(targets[0]) {
				dur += FlowTime
			}
		case "camera":
			var to *c.Element
			if len(st.Args) == 0 || st.Args[0] != "reset" {
				if len(targets) > 0 {
					to = targets[0]
				}
			}
			sp.camera = append(sp.camera, CameraMove{From: cam, To: to, Start: start, Dur: dur, Ease: stepEase})
			cam = to
		case "zoom":
			if sp.planData(st, targets, start, dur) {
				break
			}
			var to *c.Element
			if len(targets) > 0 && (len(st.Args) == 0 || st.Args[0] != "reset") {
				to = targets[0]
			}
			sp.camera = append(sp.camera, CameraMove{From: cam, To: to, Start: start, Dur: dur, Ease: stepEase})
			cam = to
		case "send", "ping":
			var to *selector.Selector
			if v, ok := st.Lookup("to"); ok {
				to, _ = selector.ParseSelector(v)
			}
			snd := Send{Start: start, Dur: dur, Ease: stepEase, Ping: st.Verb == "ping", OK: true}
			if v, ok := st.Lookup("carry"); ok {
				if sel, err := selector.ParseSelector(v); err == nil {
					if cs := c.Select(sc.Root, sel); len(cs) > 0 {
						snd.Carry = cs[0]
						sp.travellers[cs[0]] = true
					}
				}
			}
			for _, a := range st.Args {
				switch a {
				case "reply":
					snd.Reply, snd.Dur, snd.Hold = true, tm.Send, .4
				case "drop":
					snd.Drop, snd.Dur = true, tm.Send
				}
			}
			snd.Text = st.Text
			if v, ok := st.Lookup("reply"); ok {
				snd.Reply, snd.ReplyText, snd.Dur, snd.Hold = true, v, tm.Send, .4
			}
			var spend *c.Element
			if v, ok := st.Lookup("spend"); ok {
				if sel, err := selector.ParseSelector(v); err == nil {
					if ms := c.Select(sc.Root, sel); len(ms) > 0 {
						spend = firstMeter(ms[0])
					}
				}
			}
			legsEnd := start
			var stepArrive, stepReply float64
			stepHasSend := false
			for _, e := range targets {
				hops := pathFrom(sc, e, to)
				if len(hops) == 0 {
					continue
				}
				s := snd
				s.Edge, s.Hops = hops[0], hops
				if _, ends := hops[0].Edge.Ends(sc.Root); len(ends) > 0 && s.Ping {
					s.OK = state(ends[0]) != "down"
				}
				if spend != nil && meterAt(spend) >= 1 {
					s.Spend = spend
				}
				if s.usesLegs() {
					d := tm.Send
					if v, ok := st.Lookup("for"); ok {
						if f, ok := seconds(v); ok {
							d = f
						}
					}
					legsEnd = math.Max(legsEnd, s.planLegs(start, d))
					if s.Spend != nil { // the token leaves the meter as it reaches the card
						v := meterAt(s.Spend)
						s.SpendSlot = int(math.Ceil(v-1e-9)) - 1
						meterVal[s.Spend] = v - 1
						nextTxt := strconv.FormatFloat(v-1, 'f', -1, 64)
						textVal[s.Spend] = nextTxt
						sp.sets = append(sp.sets, TextSet{El: s.Spend, Text: nextTxt, Start: s.SpendAt, Dur: .5})
					}
				}
				if !stepHasSend || s.ArriveAt() > stepArrive {
					stepArrive = s.ArriveAt()
				}
				if !stepHasSend || s.ReplyAt() > stepReply {
					stepReply = s.ReplyAt()
				}
				stepHasSend = true
				sp.sends = append(sp.sends, s)
			}
			if stepHasSend {
				sendPrecision = startPrecision
				lastSendArrive, lastSendReply, hasSend = stepArrive, stepReply, true
			}
			if legsEnd > start {
				dur = legsEnd - start
			}
		case "type":
			for _, e := range targets {
				sp.types[e] = Anim{Mode: "type", Start: start, Dur: dur, Ease: stepEase}
			}
		case "mark":
			mk := Mark{Start: start, Dur: dur, Ease: stepEase}
			mk.Names, mk.Note = markNames(st)
			if v, ok := st.Lookup("lines"); ok {
				mk.Lines, _ = source.ParseSelection(v)
			}
			if v, ok := st.Lookup("cells"); ok {
				mk.Cells, _ = source.ParseCells(v)
			}
			for _, e := range targets {
				sp.marks[e] = append(sp.marks[e], mk)
			}
		case "ptr":
			for _, e := range targets {
				for _, d := range st.Decls {
					if i, err := strconv.Atoi(d.Value); err == nil && !c.TimingProp(d.Key) {
						sp.ptrs[e] = append(sp.ptrs[e], PointerMove{Name: d.Key, To: i, Start: start, Dur: dur, Ease: stepEase})
					}
				}
			}
		case "swap":
			if len(st.Args) == 2 {
				i, err1 := strconv.Atoi(st.Args[0])
				j, err2 := strconv.Atoi(st.Args[1])
				if err1 == nil && err2 == nil {
					for _, e := range targets {
						sp.swaps[e] = append(sp.swaps[e], SwapMove{I: i, J: j, Start: start, Dur: dur, Ease: stepEase})
					}
				}
			}
		case "play":
			for _, e := range targets {
				if rings := countdowns(e); len(rings) > 0 {
					// a ring starts full at every play
					for _, x := range rings {
						sp.plays[x] = append(sp.plays[x], PlaySeg{Start: start, Dur: dur, From: 0, To: 1})
					}
					continue
				}
				from := 0.0
				if segs := sp.plays[e]; len(segs) > 0 {
					from = segs[len(segs)-1].To
				}
				to := 1.0
				if v, ok := st.Lookup("to"); ok {
					to = playTo(e, v)
				}
				sp.plays[e] = append(sp.plays[e], PlaySeg{Start: start, Dur: dur, From: from, To: to})
			}
		case "move":
			if len(st.Args) > 0 && (st.Args[0] == "first" || st.Args[0] == "last") {
				for _, e := range targets {
					sp.orders = append(sp.orders, OrderChange{El: e, Where: st.Args[0], Start: start, Dur: dur})
				}
				break
			}
			var dst *c.Element
			if v, ok := st.Lookup("to"); ok {
				if sel, err := selector.ParseSelector(v); err == nil {
					if d := c.Select(sc.Root, sel); len(d) > 0 {
						dst = d[0]
					}
				}
			}
			for _, e := range targets {
				var from *c.Element
				for _, f := range sp.flys[e] {
					if f.Stay {
						from = f.Src
					}
				}
				sp.flys[e] = append(sp.flys[e], Fly{Src: dst, From: from, Stay: true, Start: start, Dur: dur, Ease: stepEase})
			}
		case "isolate":
			if len(targets) == 0 {
				break
			}
			iso := Isolation{El: targets[0], Layout: "left", Backdrop: "dim", Start: start, Dur: IsoTime, Back: math.Inf(1)}
			if v, ok := st.Lookup("backdrop"); ok {
				iso.Backdrop = v
			}
			if v, ok := st.Lookup("aside"); ok {
				if sel, err := selector.ParseSelector(v); err == nil {
					if as := c.Select(sc.Root, sel); len(as) > 0 {
						iso.Aside = as[0]
						iso.Layout = prop(as[0], "layout", "left")
					}
				}
			}
			if v, ok := st.Lookup("layout"); ok {
				iso.Layout = v
			}
			sp.isos = append(sp.isos, iso)
			if iso.Aside != nil {
				showing = true
				place(iso.Aside, start+IsoTime*0.55)
				showing = false
				end := start
				iso.Aside.Walk(func(x *c.Element) {
					if a, ok := sp.enter[x]; ok && !math.IsInf(a.Start, 1) {
						end = math.Max(end, a.end())
					}
				})
				dur = math.Max(dur, end-start)
			}
		case "return":
			k := -1
			for i := len(sp.isos) - 1; i >= 0; i-- {
				if math.IsInf(sp.isos[i].Back, 1) && (len(targets) == 0 || sp.isos[i].El == targets[0]) {
					k = i
					break
				}
			}
			if k < 0 {
				break
			}
			iso := &sp.isos[k]
			order, _ := st.Lookup("order")
			back := start
			if iso.Aside != nil {
				var shown []*c.Element
				for _, ch := range iso.Aside.Children {
					if a, ok := sp.enter[ch]; ok && !math.IsInf(a.Start, 1) && a.Start <= start && ch.Edge == nil {
						if _, gone := sp.exit[ch]; !gone && prop(ch, "keep", "false") != "true" {
							shown = append(shown, ch)
						}
					}
				}
				for i := range shown {
					ch := shown[len(shown)-1-i]
					at := start + float64(i)*0.08
					mode := prop(ch, "exit", "fade")
					if order == "together" || order == "cut" {
						at = start
					}
					if order == "cut" {
						mode = "none"
					}
					d := modeDur(mode, tm)
					if fl := sp.flys[ch]; len(fl) > 0 && order != "cut" {
						d = .6
						sp.flys[ch] = append(sp.flys[ch], Fly{Src: fl[0].Src, Out: true, Start: at, Dur: d})
					}
					sp.exit[ch] = Anim{Mode: mode, Start: at, Dur: d, Ease: prop(ch, "ease", "")}
					back = math.Max(back, at+d*0.6)
				}
			}
			iso.Back, iso.BackDur = back, IsoTime
			dur = back - start + IsoTime
		case "show":
			showing = true
			for _, e := range targets {
				if e.Carried && !waiting[e] {
					continue // already on screen from the last scene
				}
				if live(e) { // room opens while it fades in
					sp.flow = append(sp.flow, FlowChange{El: e, In: true, Start: start, Dur: FlowTime})
					place(e, start+FlowTime*0.4)
					if stepEase != "" {
						if a, ok := sp.enter[e]; ok {
							a.Ease = stepEase
							sp.enter[e] = a
						}
					}
					sp.noteShown(e)
					continue
				}
				place(e, start)
				if stepEase != "" {
					if a, ok := sp.enter[e]; ok {
						a.Ease = stepEase
						sp.enter[e] = a
					}
				}
				sp.noteShown(e)
				if v, ok := st.Lookup("from"); ok {
					if sel, err := selector.ParseSelector(v); err == nil {
						if src := c.Select(sc.Root, sel); len(src) > 0 {
							sp.flys[e] = append(sp.flys[e], Fly{Src: src[0], Start: start, Dur: math.Max(dur, .7), Ease: stepEase})
						}
					}
				}
			}
			showing = false
		case "sort", "note":
			sp.planData(st, targets, start, dur)
		case "set":
			if sp.planData(st, targets, start, dur) {
				break
			}
			sp.planToneSet(st, targets, start, math.Max(dur, .6))
			for _, e := range targets {
				if st.NoText {
					continue
				}
				nextText := applyRelativeText(textAt(e), st.Text)
				textVal[e] = nextText
				if e.Kind() == "meter" {
					meterVal[e] = meterNum(nextText)
				}
				sp.sets = append(sp.sets, TextSet{El: e, Text: nextText, Start: start, Dur: dur, Ease: stepEase})
				if !c.IsBuiltinKind(e.Kind()) && e.Text != "" {
					// a component shows its text through parts: set those too
					e.Walk(func(d *c.Element) {
						if d != e && d.Text == e.Text {
							textVal[d] = nextText
							sp.sets = append(sp.sets, TextSet{El: d, Text: nextText, Start: start, Dur: dur, Ease: stepEase})
						}
					})
				}
			}
		case "walk":
			step := walkStep(targets, building)
			for _, e := range targets {
				var prev *c.Element
				for k, id := range st.Args {
					node := partOf(e, id)
					if node == nil {
						continue
					}
					at := start + float64(k)*step
					// building the diagram: the link into a new part draws
					// first, then the part appears where it lands
					if _, in := sp.enter[node]; waiting[node] && !in {
						if prev != nil {
							if link := linkBetween(e, prev, node); link != nil {
								linkAt[link] = at - step*0.5
							}
						}
						showing = true
						place(node, math.Max(0, at-0.15))
						showing = false
					}
					sp.changes[node] = append(sp.changes[node], StateChange{El: node, From: state(node), To: "focus", Start: at, Dur: tm.State, Ease: stepEase})
					if prev != nil {
						if link := linkBetween(e, prev, node); link != nil {
							sp.changes[link] = append(sp.changes[link], StateChange{El: link, From: state(link), To: "focus", Start: at - .2, Dur: tm.State, Ease: stepEase})
						}
					}
					prev = node
				}
			}
		case "say":
			// The first line starts as the scene draws in, so the voice
			// carries from one scene into the next without a silent gap.
			_, timed := st.Lookup("at")
			if si == firstStep && !st.With && !timed && !onWord {
				start = math.Min(start, tm.Lead+0.3)
			}
			// narration never overlaps: a line waits for the previous one
			if start < voiceFree {
				if st.MomentRef != "" {
					ds.Errorf(st.Pos, "move the cue after the preceding line", "speech at @%s overlaps the previous narration", st.MomentRef)
				}
				startPrecision = voicePrecision
			}
			start = math.Max(start, voiceFree)
			voicePrecision = max(startPrecision, measured)
			if st.Speech <= 0 {
				voicePrecision = estimated
			}
			wordPrecision = voicePrecision
			if st.EstimatedWords || len(st.Said) == 0 {
				wordPrecision = estimated
			}
			speech := st.Speech
			if speech <= 0 {
				words := len(strings.Fields(markup.Strip(st.Spoken())))
				speech = float64(words) / tm.WordsPerSec
			}
			sp.captions = append(sp.captions, Caption{Text: st.Text, Start: start, Step: si, Speech: st.Speech, Words: st.Words, Said: st.Said})
			voiceFree = start + speech + 0.2
			line = &spokenLine{start: start, speech: speech, said: st.Said, spoken: st.Spoken()}
			captionNeed = math.Max(captionNeed, start+speech)
			// the next step waits for this line, like any other step;
			// `with` puts a step alongside the line instead
			if _, set := st.Lookup("for"); !set {
				durationPrecision = voicePrecision
				dur = speech + 0.2
			}
		}
		text := st.Text
		if onWord {
			text = "on " + phrase
		} else if st.Hook != "" {
			text = "on " + st.Hook
		}
		sp.timeline = append(sp.timeline, StepTime{Verb: st.Verb, Line: st.Pos.Line, Start: start, Dur: dur, Target: targetSrc(st), Text: text})
		endPrecision := max(startPrecision, durationPrecision)
		sp.recordMoments(st, momentTime{start, startPrecision}, momentTime{start + dur, endPrecision}, moments)
		if st.Hook == "" {
			prevStart, prevPrecision = start, startPrecision
		}
		if start+dur > t || (!st.With && !onWord && st.Hook == "") {
			t, cursorPrecision = start+dur, endPrecision
		}
	}
	// parts waiting for a show or walk that never came stay off screen
	for e := range waiting {
		if _, in := sp.enter[e]; !in {
			sp.enter[e] = Anim{Mode: "fade", Start: math.Inf(1)}
		}
	}
	for _, e := range later {
		connect(e, 0)
	}
	sp.planLanes()
	t = math.Max(t, enterEnd) // a chart still growing in holds the scene
	sp.stepsEnd = t
	sp.Dur = math.Max(t+tm.Hold+hold, captionNeed+0.5)
	if sc.Duration > 0 {
		sp.Dur = sc.Duration.Seconds()
	}

	// end state, keyed by identity, for the next scene
	sc.Root.Walk(func(e *c.Element) { sp.endState[e.Identity()] = state(e) })
	if cam != nil {
		sp.endCam = cam.Identity()
	}
	return sp
}

func hasArg(args []string, want string) bool {
	for _, a := range args {
		if a == want {
			return true
		}
	}
	return false
}

func containsAny(root *c.Element, set map[*c.Element]bool) bool {
	found := false
	root.Walk(func(e *c.Element) {
		if set[e] {
			found = true
		}
	})
	return found
}

// planClearExits makes elements dropped by the next scene's clear leave at
// the end of this scene, extending it by the exit time.
func (sp *ScenePlan) planClearExits(next *c.Scene, tm Timings) {
	if len(next.Steps) == 0 && len(next.Root.Children) == len(sp.Scene.Root.Children) {
		return
	}
	kept := map[*c.Element]bool{}
	for _, e := range next.Root.Children {
		if e.Carried {
			kept[e.Identity()] = true
		}
	}
	// holds reports whether e is kept or contains something kept
	var holds func(e *c.Element) bool
	holds = func(e *c.Element) bool {
		if kept[e.Identity()] {
			return true
		}
		for _, ch := range e.Children {
			if holds(ch) {
				return true
			}
		}
		return false
	}
	var longest float64
	sp.closeAt = sp.Dur
	var leave func(e *c.Element)
	leave = func(e *c.Element) {
		if kept[e.Identity()] {
			return
		}
		if holds(e) { // a container of something kept: only its other parts leave
			for _, ch := range e.Children {
				leave(ch)
			}
			return
		}
		if _, gone := sp.exit[e]; gone {
			return
		}
		mode := prop(e, "exit", "fade")
		d := modeDur(mode, tm)
		sp.exit[e] = Anim{Mode: mode, Start: sp.Dur, Dur: d, Ease: prop(e, "ease", "")}
		longest = math.Max(longest, d)
	}
	for _, e := range sp.Scene.Root.Children {
		leave(e)
	}
	sp.Dur += longest
}

func endsOf(sc *c.Scene, edge *c.Element) []*c.Element {
	scope := sc.Root
	if o := edge.OwnerElement(); o != nil {
		scope = o
	}
	var out []*c.Element
	from, to := edge.Edge.Ends(scope)
	if len(from) > 0 {
		out = append(out, from[0])
	}
	if len(to) > 0 {
		out = append(out, to[0])
	}
	return out
}

// edgeFrom finds the first connector that starts at e.
func edgeFrom(sc *c.Scene, e *c.Element, to *selector.Selector) *c.Element {
	var found *c.Element
	sc.Root.Walk(func(x *c.Element) {
		if found != nil || x.Edge == nil {
			return
		}
		ends := endsOf(sc, x)
		if len(ends) == 0 || !within(ends[0], e) {
			return
		}
		if to != nil && (len(ends) < 2 || !matchesIn(to, ends[1])) {
			return
		}
		found = x
	})
	return found
}

// within reports whether x is e or one of its parts.
func within(x, e *c.Element) bool {
	for ; x != nil; x = x.ParentElement() {
		if x == e {
			return true
		}
	}
	return false
}

// matchesIn reports whether sel matches x or an element x sits in, so
// `to=#s2` finds a connector that ends on a part of #s2.
func matchesIn(sel *selector.Selector, x *c.Element) bool {
	for ; x != nil; x = x.ParentElement() {
		if sel.Matches(x) {
			return true
		}
	}
	return false
}

// Ease is the standard ease-in-out curve used for all motion.
func Ease(x float64) float64 {
	x = clamp(x)
	if x < .5 {
		return 4 * x * x * x
	}
	return 1 - math.Pow(-2*x+2, 3)/2
}

// EaseFunc evaluates a named easing curve at progress x in [0, 1].
// Supported names: "linear", "in", "out", "in-out", "spring" (empty defaults to "in-out").
func EaseFunc(name string, x float64) float64 {
	x = clamp(x)
	switch name {
	case "linear":
		return x
	case "in":
		return x * x * x
	case "out":
		return 1 - math.Pow(1-x, 3)
	case "spring":
		if x <= 0 {
			return 0
		}
		if x >= 1 {
			return 1
		}
		return 1 - math.Exp(-6*x)*math.Cos(2.5*math.Pi*x)
	default: // "", "in-out"
		return Ease(x)
	}
}

func clamp(x float64) float64 { return math.Max(0, math.Min(1, x)) }

// TimingsFrom reads timing tokens like "motion-draw" = "0.6" over the defaults.
func TimingsFrom(tokens map[string]string) Timings {
	tm := DefaultTimings()
	set := func(key string, dst *float64) {
		if v, ok := tokens[key]; ok {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				*dst = f
			}
		}
	}
	set("motion-draw", &tm.Draw)
	set("motion-fade", &tm.Fade)
	set("motion-rise", &tm.Rise)
	set("motion-state", &tm.State)
	set("motion-camera", &tm.Camera)
	set("motion-send", &tm.Send)
	set("motion-stagger", &tm.Stagger)
	set("motion-hold", &tm.Hold)
	return tm
}

// partOf finds the part named id inside owner.
func partOf(owner *c.Element, id string) *c.Element {
	var found *c.Element
	owner.Walk(func(x *c.Element) {
		if found == nil && x.OwnerElement() == owner && x.PartName() == id {
			found = x
		}
	})
	if found == nil { // a node of a tree written in the scene, by its id
		owner.Walk(func(x *c.Element) {
			if found == nil && x != owner && x.ID() == id {
				found = x
			}
		})
	}
	return found
}

// linkBetween finds a connector inside owner from a to b.
func linkBetween(owner, a, b *c.Element) *c.Element {
	var found *c.Element
	for _, x := range owner.Children {
		if found != nil || x.Edge == nil || x.Edge.From == nil || x.Edge.To == nil {
			continue
		}
		from, to := x.Edge.Ends(owner)
		if len(from) > 0 && len(to) > 0 && from[0] == a && to[0] == b {
			found = x
		}
	}
	return found
}

// StepTime is when one step runs, in scene seconds.
type StepTime struct {
	Verb, Target, Text string
	Line               int
	Start, Dur         float64
}

// Timeline returns when each step of the scene runs.
func (sp *ScenePlan) Timeline() []StepTime { return sp.timeline }

func targetSrc(st c.Step) string {
	if st.Target != nil {
		return st.Target.Src
	}
	return strings.Join(st.Args, " ")
}

// Cue is one narrated line placed on the video's timeline.
type Cue struct {
	At    float64 // seconds into the video
	Scene int     // index into the video's scenes
	Step  int     // index of the say step in that scene
}

// Narration lists every say step that has speech, in time order.
func (p *Plan) Narration() []Cue {
	var out []Cue
	for i, sp := range p.Scenes {
		for _, cp := range sp.captions {
			if cp.Speech > 0 {
				out = append(out, Cue{At: sp.Start + cp.Start, Scene: i, Step: cp.Step})
			}
		}
	}
	return out
}

// spokenLine is a say line as on= sees it: when it starts and when each
// of its words is said.
type spokenLine struct {
	start, speech float64
	said          []c.SaidWord
	spoken        string
}

// HighlightLead starts a step this long before its word is said, so the
// eye arrives as the ear does.
const HighlightLead = 0.12

// at returns the scene time a step with on=phrase starts: just before the
// phrase's first word is said. Without word timings it estimates the word's
// place from its position in the line. A phrase the line does not say
// starts with the line; reel check reports it.
func (l *spokenLine) at(phrase string) float64 {
	if len(l.said) > 0 {
		var words []string
		var idx []int
		for i, w := range l.said {
			for _, n := range c.SpokenWords(w.Text) {
				words = append(words, n)
				idx = append(idx, i)
			}
		}
		if k := c.FindWords(words, phrase); k >= 0 {
			return l.start + math.Max(0, l.said[idx[k]].Start-HighlightLead)
		}
		return l.start
	}
	words := c.SpokenWords(l.spoken)
	k := c.FindWords(words, phrase)
	if k < 0 || len(words) == 0 {
		return l.start
	}
	return l.start + math.Max(0, l.speech*float64(k)/float64(len(words))-HighlightLead)
}

// PlaySeg moves a block's playhead from one place to another, 0 to 1.
type PlaySeg struct {
	Start, Dur, From, To float64
}

// playTo turns a play step's to= into a playhead position: a count of rows
// for a sequence diagram, a time for a timeline, else a fraction.
func playTo(e *c.Element, v string) float64 {
	if e.Plot != nil {
		f, _ := e.Plot.Fraction(v)
		return f
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 1
	}
	switch {
	case e.Git != nil:
		if n := len(e.Git.Cmds); n > 0 {
			return clamp(f / float64(n))
		}
	case e.Sequence != nil:
		rows := 0
		for _, it := range e.Sequence.Items {
			if it.Kind != "close" {
				rows++
			}
		}
		if rows > 0 {
			return clamp(f / float64(rows))
		}
	case e.Timeline != nil:
		end := 0.0
		for _, l := range e.Timeline.Lanes {
			for _, sp := range l.Spans {
				end = math.Max(end, sp.To)
			}
		}
		if end > 0 {
			return clamp(f / end)
		}
	}
	return clamp(f)
}

// walkStep is the time between the parts a walk visits: longer while it is
// building a diagram, so each new part has time to land.
func walkStep(targets []*c.Element, building map[*c.Element]bool) float64 {
	for _, e := range targets {
		if building[e] {
			return .8
		}
	}
	return .45
}

// Layouts lists the moments a scene's layout changes, in time order: a
// child joining or leaving a live container, or text set by `set`. Out is
// the set of live children out of the flow when the scene starts (those a
// later step shows).
func (sp *ScenePlan) Layouts() (out map[*c.Element]bool, flow []FlowChange, sets []TextSet) {
	out = map[*c.Element]bool{}
	seen := map[*c.Element]bool{}
	for _, f := range sp.flow {
		if !seen[f.El] && f.In {
			out[f.El] = true
		}
		seen[f.El] = true
	}
	return out, sp.flow, sp.sets
}
