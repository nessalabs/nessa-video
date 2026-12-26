package motion

import (
	"bytes"
	"testing"

	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/resolve"
)

func TestTalkFollowsSpokenWordsAndReplans(t *testing.T) {
	const src = `video "Take"
scene line
  world
    motion human.talk emotion=affection
      asset performer
  say "Greeting" speak="ah"
`
	r := resolve.Script(src)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	step := &r.Video.Scenes[0].Steps[0]
	step.Speech = 2
	makePlan := func(sound string) *ScenePlan {
		step.Said = []c.SaidWord{{Text: sound, Start: .3, End: 1.1}}
		p := New(r.Video, DefaultTimings())
		if p.Diags.HasErrors() {
			t.Fatal(p.Diags)
		}
		return p.Scenes[0]
	}
	frame := func(sp *ScenePlan, at float64) string {
		var b bytes.Buffer
		if err := sp.Scene.World.ExportInstances(&b, sp.captions[0].Start+at); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	open := makePlan("ah")
	before := frame(open, .6)
	sealed := makePlan("mmm")
	if before == frame(sealed, .6) || before != frame(open, .6) {
		t.Fatal("changing speech must change the mouth and preserve earlier plans")
	}
	if frame(open, 1.6) != frame(sealed, 1.6) {
		t.Fatal("mouth kept moving after speech")
	}
	if open.Scene.World == r.Video.Scenes[0].World {
		t.Fatal("mutated source world")
	}
}

func TestTalkNeedsDialogue(t *testing.T) {
	p := plan(t, "video \"Quiet\"\nscene one 2s\n  world\n    motion human.talk\n      asset performer\n")
	if !p.Diags.HasErrors() {
		t.Fatal("expected a missing say line error")
	}
}
