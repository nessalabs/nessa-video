package resolve

import (
	"fmt"
	"strings"
	"testing"
	"time"

	c "github.com/nessalabs/nessa-video/internal/composition"
)

func TestOneLineVideoHeaderAndSizeShorthands(t *testing.T) {
	r := Script(`video "Compact Demo" theme=paper size=portrait fps=60 voice="phonon Harper"
scene s
  box #a "A"
`)
	if len(r.Diags) > 0 {
		t.Fatalf("unexpected diags: %v", r.Diags)
	}
	v := r.Video
	if v.Title != "Compact Demo" || v.Theme != "paper" || v.Width != 1080 || v.Height != 1920 || v.FPS != 60 {
		t.Fatalf("video = %+v", v)
	}
	if v.Voice == nil || v.Voice.Engine != "phonon" || v.Voice.ID != "Harper" {
		t.Fatalf("voice = %+v", v.Voice)
	}

	// voice=phonon without ID uses default voice; size=square & size=landscape
	r2 := Script(`video "Square" size=square voice=phonon
scene s
  box #a "A"
`)
	if len(r2.Diags) > 0 {
		t.Fatalf("unexpected diags: %v", r2.Diags)
	}
	if r2.Video.Width != 1080 || r2.Video.Height != 1080 || r2.Video.Voice == nil || r2.Video.Voice.ID != phononDefault {
		t.Fatalf("square video = %+v voice=%+v", r2.Video, r2.Video.Voice)
	}

	// Indented size portrait / square / landscape still work
	r3 := Script(`video "Indented"
  size portrait
scene s
  box #a "A"
`)
	if len(r3.Diags) > 0 || r3.Video.Width != 1080 || r3.Video.Height != 1920 {
		t.Fatalf("indented portrait = %+v diags=%v", r3.Video, r3.Diags)
	}

	r4 := Script(`video "Landscape" size=landscape
scene s
  box #a "A"
`)
	if len(r4.Diags) > 0 || r4.Video.Width != 1920 || r4.Video.Height != 1080 {
		t.Fatalf("landscape = %+v diags=%v", r4.Video, r4.Diags)
	}
}

func TestStickySceneHeading(t *testing.T) {
	r := Script(`video "t"
scene intro "How Caching Works" 4s
  box #cache "Cache"
  say "First we check the cache."
  say "Custom Heading" speak="Then we fall back."
scene second 5s "Second Heading"
  box #db "DB"
  say "Database responds."
`)
	if len(r.Diags) > 0 {
		t.Fatalf("unexpected diags: %v", r.Diags)
	}
	s0 := r.Video.Scenes[0]
	if s0.Heading != "How Caching Works" || s0.Duration != 4*time.Second {
		t.Fatalf("scene 0 heading=%q dur=%v", s0.Heading, s0.Duration)
	}
	if s0.Steps[0].Text != "How Caching Works" || s0.Steps[0].Spoken() != "First we check the cache." {
		t.Fatalf("step 0 = text=%q spoken=%q", s0.Steps[0].Text, s0.Steps[0].Spoken())
	}
	if s0.Steps[1].Text != "Custom Heading" || s0.Steps[1].Spoken() != "Then we fall back." {
		t.Fatalf("step 1 = text=%q spoken=%q", s0.Steps[1].Text, s0.Steps[1].Spoken())
	}
	s1 := r.Video.Scenes[1]
	if s1.Heading != "Second Heading" || s1.Duration != 5*time.Second {
		t.Fatalf("scene 1 heading=%q dur=%v", s1.Heading, s1.Duration)
	}
	if s1.Steps[0].Text != "Second Heading" || s1.Steps[0].Spoken() != "Database responds." {
		t.Fatalf("scene 1 step 0 = text=%q spoken=%q", s1.Steps[0].Text, s1.Steps[0].Spoken())
	}
}

func TestIndentedSaySendAndWithBlocks(t *testing.T) {
	r := Script(`video "t"
scene flow "Request Flow"
  box #client "Client"
  box #cache "Cache"
  box #db "DB"
  #client -> #cache -> #db
  say "First the client checks the cache."
    focus #client
    on "cache" focus #cache only
    pulse #client at=+0.2s
  with
    focus #db
    pulse #db
    shake #cache
  send #client to=#db "GET" reply="200 OK"
    on arrive pulse #db
    on reply focus #client only
  rest
`)
	if len(r.Diags) > 0 {
		t.Fatalf("unexpected diags: %v", r.Diags)
	}
	steps := r.Video.Scenes[0].Steps
	// 0: say, 1: focus #client (With=true), 2: focus #cache only (on="cache"),
	// 3: pulse #client (at=+0.2s, With=false), 4: focus #db (With=false),
	// 5: pulse #db (With=true), 6: shake #cache (With=true),
	// 7: send, 8: pulse #db (Hook="arrive"), 9: focus #client only (Hook="reply"), 10: rest
	if len(steps) != 11 {
		t.Fatalf("got %d steps, want 11: %+v", len(steps), steps)
	}
	if !steps[1].With || steps[1].Verb != "focus" {
		t.Errorf("step 1 = %+v, want With=true focus", steps[1])
	}
	if on, ok := steps[2].Lookup("on"); !ok || on != "cache" || len(steps[2].Args) != 1 || steps[2].Args[0] != "only" {
		t.Errorf("step 2 = %+v, want on=cache and args=[only]", steps[2])
	}
	if steps[3].With || steps[3].Verb != "pulse" {
		t.Errorf("step 3 = %+v, want With=false pulse with at=", steps[3])
	}
	if steps[4].With || !steps[5].With || !steps[6].With {
		t.Errorf("with block flags = %v, %v, %v; want false, true, true", steps[4].With, steps[5].With, steps[6].With)
	}
	if steps[8].Hook != "arrive" || steps[8].Verb != "pulse" {
		t.Errorf("step 8 = %+v, want Hook=arrive pulse", steps[8])
	}
	if steps[9].Hook != "reply" || steps[9].Verb != "focus" {
		t.Errorf("step 9 = %+v, want Hook=reply focus", steps[9])
	}
	if steps[10].Verb != "rest" || steps[10].Target != nil {
		t.Errorf("step 10 = %+v, want bare rest", steps[10])
	}
}

func TestChainedConnectors(t *testing.T) {
	r := Script(`video "t"
scene s
  box #a "A"
  box #b "B"
  box #c "C"
  #a -> #b ..> #c .hot
  #a -> #c "direct" .fast
`)
	if len(r.Diags) > 0 {
		t.Fatalf("unexpected diags: %v", r.Diags)
	}
	var edges []*c.Element
	r.Video.Scenes[0].Root.Walk(func(e *c.Element) {
		if e.Edge != nil {
			edges = append(edges, e)
		}
	})
	if len(edges) != 3 {
		t.Fatalf("edges = %d, want 3", len(edges))
	}
	if edges[0].Edge.Op != "->" || edges[0].Edge.From.Src != "#a" || edges[0].Edge.To.Src != "#b" || !edges[0].HasClass("hot") {
		t.Errorf("edge 0 = %+v", edges[0].Edge)
	}
	if edges[1].Edge.Op != "..>" || edges[1].Edge.From.Src != "#b" || edges[1].Edge.To.Src != "#c" || !edges[1].HasClass("hot") {
		t.Errorf("edge 1 = %+v", edges[1].Edge)
	}
	if edges[2].Text != "direct" || !edges[2].HasClass("fast") {
		t.Errorf("single edge label/class broken: text=%q classes=%v", edges[2].Text, edges[2].Classes())
	}
}

func TestCompactPipeTable(t *testing.T) {
	r := Script(`video "t"
scene s
  table #users
    Name | Role | Status
    #ada Ada Lovelace | Admin | Active
    #liskov Barbara Liskov | Team | #grace Invited
  show #liskov
  set #grace "Active"
`)
	if len(r.Diags) > 0 {
		t.Fatalf("unexpected diags: %v", r.Diags)
	}
	tbl := r.Video.Scenes[0].Root.Children[0]
	if tbl.Kind() != "table" || len(tbl.Children) != 3 {
		t.Fatalf("table children = %d, want 3 rows", len(tbl.Children))
	}
	// Header row uses label cells
	hdr := tbl.Children[0]
	if hdr.Kind() != "row" || len(hdr.Children) != 3 || hdr.Children[0].Kind() != "label" || hdr.Children[0].Text != "Name" {
		t.Fatalf("header row = %+v", hdr)
	}
	// Data rows use p cells and preserve row & cell IDs
	r1 := tbl.Children[1]
	if r1.ID() != "ada" || r1.Children[0].Kind() != "p" || r1.Children[0].Text != "Ada Lovelace" {
		t.Fatalf("row 1 = id=%q cell0=%+v", r1.ID(), r1.Children[0])
	}
	r2 := tbl.Children[2]
	if r2.ID() != "liskov" || r2.Children[0].Text != "Barbara Liskov" || r2.Children[2].ID() != "grace" || r2.Children[2].Text != "Invited" {
		t.Fatalf("row 2 = id=%q cell0=%+v cell2=%+v", r2.ID(), r2.Children[0], r2.Children[2])
	}
}

func TestRepeatInSceneBody(t *testing.T) {
	r := Script(`video "t"
scene s
  row gap=16
    repeat 3
      box #node{i} "Node {i}"
  repeat 3
    pulse #node{i}
`)
	if len(r.Diags) > 0 {
		t.Fatalf("unexpected diags: %v", r.Diags)
	}
	row := r.Video.Scenes[0].Root.Children[0]
	if len(row.Children) != 3 {
		t.Fatalf("row children = %d, want 3", len(row.Children))
	}
	for i, ch := range row.Children {
		wantID := fmt.Sprintf("node%d", i+1)
		wantText := fmt.Sprintf("Node %d", i+1)
		if ch.ID() != wantID || ch.Text != wantText {
			t.Errorf("child %d = id=%q text=%q, want %q %q", i, ch.ID(), ch.Text, wantID, wantText)
		}
	}
	if len(r.Video.Scenes[0].Steps) != 3 {
		t.Fatalf("steps = %d, want 3", len(r.Video.Scenes[0].Steps))
	}
	for i, st := range r.Video.Scenes[0].Steps {
		want := fmt.Sprintf("#node%d", i+1)
		if st.Verb != "pulse" || st.Target.Src != want {
			t.Errorf("step %d = %s %v, want pulse %s", i, st.Verb, st.Target, want)
		}
	}
}

func TestUnifiedZoomRelativeSetAndModes(t *testing.T) {
	r := Script(`video "t"
scene s
  box #a "A" enter=pop exit=slide-left ease=spring
  box #b "B" enter=slide-right exit=slide-up ease=out
  box #c "C" enter=slide-down ease=linear
  meter #m "3" max=5
  metric #k "$1,200"
  zoom #a ease=out
  zoom reset
  zoom
  set #m +1
  set #m -1
  set #k "+250"
  pulse #a for=0.4s
  shake #b for=0.6s
`)
	if len(r.Diags) > 0 {
		t.Fatalf("unexpected diags: %v", r.Diags)
	}
	// Invalid ease reports an error
	bad := Script(`video "t"
scene s
  box #a "A" ease=bouncy
`)
	if !bad.Diags.HasErrors() || !strings.Contains(fmt.Sprint(bad.Diags), "unknown ease mode") {
		t.Errorf("expected ease error, got %v", bad.Diags)
	}
}
