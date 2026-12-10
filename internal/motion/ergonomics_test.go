package motion

import (
	"math"
	"testing"

	"github.com/nessalabs/nessa-video/internal/resolve"
)

func TestWithBlockConcurrency(t *testing.T) {
	p := plan(t, `video "t"
scene s
  box #a "A"
  box #b "B"
  box #c "C"
  focus #a for=0.4s
  with
    focus #b for=0.3s
    dim #c for=0.9s
    pulse #a for=0.5s
  rest
`)
	sp := p.Scenes[0]
	tl := sp.Timeline()
	// 0: focus #a (0.4), 1: focus #b (0.3), 2: dim #c (0.9), 3: pulse #a (0.5), 4: rest
	if len(tl) != 5 {
		t.Fatalf("timeline len = %d, want 5", len(tl))
	}
	blockStart := tl[0].Start + tl[0].Dur
	for i := 1; i <= 3; i++ {
		if !near(tl[i].Start, blockStart) {
			t.Errorf("with block step %d starts at %.3f, want %.3f", i, tl[i].Start, blockStart)
		}
	}
	// Next step after with block waits for the longest child (0.9s)
	if !near(tl[4].Start, blockStart+0.9) {
		t.Errorf("step after with block starts at %.3f, want %.3f", tl[4].Start, blockStart+0.9)
	}
}

func TestSendArriveAndReplyHooks(t *testing.T) {
	p := plan(t, `video "t"
scene s
  box #a "A"
  box #b "B"
  box #c "C"
  #a -> #b -> #c
  send #a to=#c "GET" reply="200 OK" for=0.5s
    on arrive pulse #c for=0.3s
    on reply focus #a for=0.4s
  rest
`)
	sp := p.Scenes[0]
	tl := sp.Timeline()
	// 0: send, 1: pulse #c (arrive), 2: focus #a (reply), 3: rest
	if len(tl) != 4 || len(sp.sends) != 1 {
		t.Fatalf("timeline=%d sends=%d", len(tl), len(sp.sends))
	}
	snd := sp.sends[0]
	if !near(tl[1].Start, snd.ArriveAt()) {
		t.Errorf("on arrive starts at %.3f, want %.3f", tl[1].Start, snd.ArriveAt())
	}
	if !near(tl[2].Start, snd.ReplyAt()) {
		t.Errorf("on reply starts at %.3f, want %.3f", tl[2].Start, snd.ReplyAt())
	}
	if snd.ArriveAt() >= snd.ReplyAt() {
		t.Errorf("arrive (%.3f) should precede reply (%.3f)", snd.ArriveAt(), snd.ReplyAt())
	}
	if !near(tl[3].Start, tl[2].Start+tl[2].Dur) {
		t.Errorf("step after send+reply hook starts at %.3f, want %.3f", tl[3].Start, tl[2].Start+tl[2].Dur)
	}
}

func TestFocusOnlyAndBareRest(t *testing.T) {
	p := plan(t, `video "t"
scene s
  row
    box #a "A"
    box #b "B"
    box #c "C"
  focus #b only
  wait 0.5s
  rest
`)
	sp := p.Scenes[0]
	a, b, cEl := el(t, sp.Scene, "#a"), el(t, sp.Scene, "#b"), el(t, sp.Scene, "#c")
	tl := sp.Timeline()
	mid := sp.At(tl[0].Start + tl[0].Dur + 0.05)
	if mid.Look(b).State != "focus" || mid.Look(a).State != "dim" || mid.Look(cEl).State != "dim" {
		t.Errorf("after focus #b only: a=%s b=%s c=%s", mid.Look(a).State, mid.Look(b).State, mid.Look(cEl).State)
	}
	end := sp.End()
	if end.Look(a).State != "rest" || end.Look(b).State != "rest" || end.Look(cEl).State != "rest" {
		t.Errorf("after bare rest: a=%s b=%s c=%s", end.Look(a).State, end.Look(b).State, end.Look(cEl).State)
	}
}

func TestUnifiedZoomCameraAndPlot(t *testing.T) {
	p := plan(t, `video "t"
scene s
  box #a "A"
  plot #p x=0..4 y=-1..1
    y = sin(x)
  zoom #a
  zoom #p x=0..2 y=-0.5..0.5
  zoom
`)
	sp := p.Scenes[0]
	a := el(t, sp.Scene, "#a")
	pl := el(t, sp.Scene, "#p")
	// 2 camera moves: nil->#a, #a->nil; 1 plot zoom
	if len(sp.camera) != 2 {
		t.Fatalf("camera moves = %d, want 2", len(sp.camera))
	}
	if sp.camera[0].To != a || sp.camera[1].From != a || sp.camera[1].To != nil {
		t.Errorf("camera moves = %+v", sp.camera)
	}
	if zs := sp.End().PlotZooms(pl); len(zs) != 1 || zs[0].To == nil || zs[0].To.X1 != 2 {
		t.Errorf("plot zooms = %+v", zs)
	}
}

func TestRelativeSet(t *testing.T) {
	p := plan(t, `video "t"
scene s
  meter #m "3" max=5
  metric #rev "$1,200"
  label #n "served 1"
  set #m +1
  set #m -2
  set #rev "+350"
  set #n +1
`)
	sp := p.Scenes[0]
	if len(sp.sets) != 4 {
		t.Fatalf("sets = %+v, want 4", sp.sets)
	}
	if sp.sets[0].Text != "4" || sp.sets[1].Text != "2" {
		t.Errorf("meter relative sets = %q, %q; want 4, 2", sp.sets[0].Text, sp.sets[1].Text)
	}
	if sp.sets[2].Text != "$1,550" {
		t.Errorf("metric relative set = %q, want $1,550", sp.sets[2].Text)
	}
	if sp.sets[3].Text != "served 2" {
		t.Errorf("label relative set = %q, want served 2", sp.sets[3].Text)
	}
}

func TestEaseFuncAndWiring(t *testing.T) {
	for _, name := range []string{"linear", "in", "out", "in-out", "spring", ""} {
		if v := EaseFunc(name, 0); !near(v, 0) {
			t.Errorf("EaseFunc(%q, 0) = %v, want 0", name, v)
		}
		if v := EaseFunc(name, 1); !near(v, 1) {
			t.Errorf("EaseFunc(%q, 1) = %v, want 1", name, v)
		}
	}
	if v := EaseFunc("linear", 0.25); !near(v, 0.25) {
		t.Errorf("linear(0.25) = %v", v)
	}
	if !(EaseFunc("in", 0.25) < 0.25 && EaseFunc("out", 0.25) > 0.25) {
		t.Errorf("in/out curves unexpected: in=%v out=%v", EaseFunc("in", 0.25), EaseFunc("out", 0.25))
	}
	if v := EaseFunc("spring", 0.4); v <= 1.0 {
		t.Errorf("spring(0.4) = %v, expected overshoot > 1.0", v)
	}

	p := plan(t, `video "t"
scene s
  box #a "A" enter=fade ease=linear
  zoom #a for=1s ease=linear
`)
	sp := p.Scenes[0]
	a := el(t, sp.Scene, "#a")
	ea := sp.enter[a]
	// At 25% of enter duration, linear ease gives opacity == 0.25 (cubic in-out would be 0.0625)
	if ap := sp.At(ea.Start + ea.Dur*0.25).Look(a); !near(ap.Opacity, 0.25) {
		t.Errorf("linear enter opacity at 25%% = %v, want 0.25", ap.Opacity)
	}
	mv := sp.camera[0]
	if _, _, mix := sp.At(mv.Start + mv.Dur*0.25).Camera(); !near(mix, 0.25) {
		t.Errorf("linear camera mix at 25%% = %v, want 0.25", mix)
	}
}

func TestEnterExitModesAndPulseShake(t *testing.T) {
	p := plan(t, `video "t"
scene s
  box #pop "Pop" enter=pop
  box #sl "Left" enter=slide-left
  box #sr "Right" enter=slide-right
  box #su "Up" enter=slide-up
  box #sd "Down" enter=slide-down
  box #r "Rise" enter=rise
  pulse #pop for=0.6s
  shake #sl for=0.5s
`)
	sp := p.Scenes[0]
	tm := DefaultTimings()

	// Pop scales from 0.8 -> 1.0
	popEl := el(t, sp.Scene, "#pop")
	apPop := sp.At(sp.enter[popEl].Start + sp.enter[popEl].Dur*0.5).Look(popEl)
	if apPop.Scale <= 0.8 || apPop.Scale >= 1.0 {
		t.Errorf("pop mid-enter scale = %v, want in (0.8, 1.0)", apPop.Scale)
	}
	// Slide directions
	slEl := el(t, sp.Scene, "#sl")
	srEl := el(t, sp.Scene, "#sr")
	suEl := el(t, sp.Scene, "#su")
	sdEl := el(t, sp.Scene, "#sd")
	rEl := el(t, sp.Scene, "#r")
	if ap := sp.At(sp.enter[slEl].Start + tm.Rise*0.25).Look(slEl); ap.ShiftX <= 0 {
		t.Errorf("slide-left ShiftX = %v, want > 0", ap.ShiftX)
	}
	if ap := sp.At(sp.enter[srEl].Start + tm.Rise*0.25).Look(srEl); ap.ShiftX >= 0 {
		t.Errorf("slide-right ShiftX = %v, want < 0", ap.ShiftX)
	}
	if ap := sp.At(sp.enter[suEl].Start + tm.Rise*0.25).Look(suEl); ap.ShiftY <= 0 {
		t.Errorf("slide-up ShiftY = %v, want > 0", ap.ShiftY)
	}
	if ap := sp.At(sp.enter[sdEl].Start + tm.Rise*0.25).Look(sdEl); ap.ShiftY >= 0 {
		t.Errorf("slide-down ShiftY = %v, want < 0", ap.ShiftY)
	}
	if ap := sp.At(sp.enter[rEl].Start + tm.Rise*0.25).Look(rEl); ap.Rise <= 0 || !near(ap.ShiftY, -ap.Rise) {
		t.Errorf("rise compat broken: Rise=%v ShiftY=%v", ap.Rise, ap.ShiftY)
	}

	// Pulse peaks at ~1.06x scale and emits Pulse halo progress
	tl := sp.Timeline()
	pulseMid := sp.At(tl[0].Start + tl[0].Dur*0.5).Look(popEl)
	if !near(pulseMid.Scale, 1.06) || !near(pulseMid.Pulse, 0.5) {
		t.Errorf("pulse mid = scale:%v pulse:%v, want 1.06, 0.5", pulseMid.Scale, pulseMid.Pulse)
	}
	pulseAfter := sp.At(tl[0].Start + tl[0].Dur + 0.05).Look(popEl)
	if !near(pulseAfter.Scale, 1.0) || pulseAfter.Pulse != 0 {
		t.Errorf("pulse after = scale:%v pulse:%v, want 1.0, 0", pulseAfter.Scale, pulseAfter.Pulse)
	}

	// Shake oscillates horizontally then returns to 0
	shakePos := sp.At(tl[1].Start + tl[1].Dur*0.125).Look(slEl)
	shakeNeg := sp.At(tl[1].Start + tl[1].Dur*0.375).Look(slEl)
	shakeAfter := sp.At(tl[1].Start + tl[1].Dur + 0.05).Look(slEl)
	if shakePos.ShiftX <= 5 || shakeNeg.ShiftX >= -3 || !near(shakeAfter.ShiftX, 0) {
		t.Errorf("shake ShiftX = pos:%v neg:%v after:%v", shakePos.ShiftX, shakeNeg.ShiftX, shakeAfter.ShiftX)
	}
}

func TestRollingMetricCounterAndStickyHeading(t *testing.T) {
	r := resolve.Script(`video "t"
scene stats "Live Metrics"
  metric #m "$1,000"
  metric #pct "50.0%"
  metric #txt "Ready"
  set #m "$2,000" for=1s ease=linear
  with set #pct "100.0%" for=1s ease=linear
  with set #txt "Done" for=1s
`)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	sp := New(r.Video, DefaultTimings()).Scenes[0]
	// Silent scene with sticky heading still displays scene heading
	if text, _, _, op := sp.At(0.5).Heading(); text != "Live Metrics" || op <= 0 {
		t.Errorf("sticky heading = %q op=%v", text, op)
	}

	mEl := el(t, sp.Scene, "#m")
	pctEl := el(t, sp.Scene, "#pct")
	txtEl := el(t, sp.Scene, "#txt")
	tl := sp.Timeline()
	mid := sp.At(tl[0].Start + 0.5)

	if txt, rolling := mid.MetricText(mEl); !rolling || txt != "$1,500" {
		t.Errorf("rolling currency metric = %q (rolling=%v), want $1,500", txt, rolling)
	}
	if txt, rolling := mid.MetricText(pctEl); !rolling || txt != "75.0%" {
		t.Errorf("rolling percent metric = %q (rolling=%v), want 75.0%%", txt, rolling)
	}
	if _, rolling := mid.MetricText(txtEl); rolling {
		t.Errorf("non-numeric metric should not roll")
	}
	// After set completes, rolling is false
	if _, rolling := sp.At(tl[0].Start + 1.1).MetricText(mEl); rolling {
		t.Errorf("completed metric set should not still report rolling")
	}
	// Verify ParseNumeric / FormatNumeric with decimals, commas, suffixes, negative zero
	if nf, ok := ParseNumeric("42 ms"); !ok || nf.Value != 42 || nf.Suffix != " ms" || FormatNumeric(nf, 18) != "18 ms" {
		t.Errorf("ParseNumeric(42 ms) = %+v ok=%v", nf, ok)
	}
	if nf, ok := ParseNumeric("1.2k"); !ok || math.Abs(nf.Value-1.2) > 1e-9 || FormatNumeric(nf, 3.45) != "3.5k" {
		t.Errorf("ParseNumeric(1.2k) = %+v ok=%v", nf, ok)
	}
	if _, ok := ParseNumeric("2026-04-01"); ok {
		t.Errorf("date string should not parse as single numeric")
	}
}
