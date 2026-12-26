package motion

import (
	"fmt"
	"strings"
	"testing"

	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/resolve"
)

func TestArrivalSamples(t *testing.T) {
	for _, fps := range []int{24, 30} {
		p := plan(t, fmt.Sprintf(`video "request"
  size 1280x720 fps %d
scene route 3s
  box #a
  box #b
  #a -> #b
  send #a at=1s for=1s mark-start=departure mark-end=arrival
  focus #b at=@arrival mark-start=response
  pulse #a at=@response-100ms
  pulse #b at=@arrival+100ms
scene done
  dim #a at=0s mark-start=arrival
`, fps))
		if p.Diags.HasErrors() {
			t.Fatal(p.Diags)
		}
		sp := p.Scenes[0]
		if len(sp.Moments) != 3 || sp.Moments[0].Start != 1 || sp.Moments[1].Start != 2 || sp.Moments[2].Start != 2 || sp.Moments[1].Pos.Line != 7 || sp.Moments[1].Precision != "scripted" || p.Scenes[1].Moments[0].Start != 0 {
			t.Fatal(sp.Moments, p.Scenes[1].Moments)
		}
		if !near(sp.Timeline()[2].Start, 1.9) || !near(sp.Timeline()[3].Start, 2.1) {
			t.Fatal(sp.Timeline())
		}
		b := el(t, sp.Scene, "#b")
		for _, frame := range []int{2*fps - 1, 2 * fps, 2*fps + 1, 2*fps - 1} {
			scene, at := p.At(float64(frame) / float64(fps))
			if got := scene.At(at).Look(b).State == "focus"; got != (frame >= 2*fps) {
				t.Fatalf("focus at %d/%d = %t", frame, fps, got)
			}
		}
		if scene, at := p.At(sp.Dur); scene != p.Scenes[1] || at != 0 {
			t.Fatal("wrong scene at cut")
		}
	}
}

func TestNamedPhrasePrecision(t *testing.T) {
	r := resolve.Script(`video "t"
scene sync
  box #a
  say "now ready" mark-end=spoken
    on "ready" pulse #a mark-start=cue
  focus #a at=@cue mark-start=light
`)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	say := &r.Video.Scenes[0].Steps[0]
	say.Speech = 2
	say.Said = []c.SaidWord{{Text: "now", Start: 0}, {Text: "ready", Start: .7}}
	for _, want := range []string{"measured", "estimated"} {
		say.EstimatedWords = want == "estimated"
		sp := New(r.Video, DefaultTimings()).Scenes[0]
		if len(sp.Moments) != 3 || sp.Moments[0].Precision != "measured" || sp.Moments[1].Precision != want || sp.Moments[2].Precision != want || !near(sp.Moments[1].Start, sp.Timeline()[0].Start+.7-HighlightLead) || sp.Moments[2].Start != sp.Moments[1].Start {
			t.Fatal(sp.Moments)
		}
	}
}

func TestNamedMomentDiagnostics(t *testing.T) {
	for steps, want := range map[string]string{
		"dim #a at=@missing": "unknown moment",
		"dim #a at=@a mark-start=b\n  pulse #a at=@b mark-end=a": "moment cycle",
		"dim #a mark-start=a\n  pulse #a mark-end=a":             "ambiguous moment",
		"dim #a mark-start=bad-name":                             "invalid moment name",
		"dim #a mark-start=a\n  pulse #a at=@a+bad":              "invalid moment offset",
		"dim #a at=1s mark-start=a\n  pulse #a at=@a-2s":         "outside scene",
		"dim #a at=1s mark-start=a\n  pulse #a at=@a+2s":         "outside scene",
		"dim #a at=3s mark-start=a":                              "outside scene",
		"dim #a mark-start=a\nscene other\n  pulse #a at=@a":     "unknown moment",
	} {
		r := resolve.Script("video \"t\"\nscene s 3s\n  box #a\n  " + steps + "\n")
		ds := append(r.Diags, New(r.Video, DefaultTimings()).Diags...)
		found := false
		for _, d := range ds {
			if strings.Contains(d.Msg, want) && d.Pos.Line >= 4 {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: want %s, got %v", steps, want, ds)
		}
	}
}

func TestNamedMomentSequence(t *testing.T) {
	sp := plan(t, `video "test"
sequence flash name
  pulse #a mark-start={name}
  focus #a at=@{name}
scene one
  box #a
  flash first
  flash second
`).Scenes[0]
	if len(sp.Moments) != 2 || sp.Moments[0].Name != "first" || sp.Moments[1].Name != "second" || sp.Moments[1].Start <= sp.Moments[0].Start {
		t.Fatal(sp.Moments)
	}
}
