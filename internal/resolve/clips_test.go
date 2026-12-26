package resolve

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

const clipDef = `clip bounce height:number=1
  curve at=0,4*{height}*{t}*(1-{t}),0
`

func TestImportedClipMatchesLocalPoses(t *testing.T) {
	const src = `import {bounce as jump} from "clips.reel"
video "Clips"
part bead
  box scale=.2
part pair
  use bead at=-1,0,0
    clip jump height=2 for=1s
  use bead at=1,0,0
    clip jump for=2s
scene first 3s
  world
    use pair rotate=0,0,30
scene next 3s
  world
    use pair rotate=0,0,-60
`
	manual := strings.NewReplacer("clip jump height=2 for=1s", "pose 0s at=0,0,0\n    pose 1s hop=2", "clip jump for=2s", "pose 0s at=0,0,0\n    pose 2s hop=1").Replace(src)
	opt := moduleFiles(map[string]string{"clips.reel": clipDef}, nil)
	a, b := ScriptWith(src, opt), ScriptWith(manual, opt)
	if a.Diags.HasErrors() || b.Diags.HasErrors() {
		t.Fatal(a.Diags, b.Diags)
	}
	for i, sc := range a.Video.Scenes {
		if len(sc.World.Objects) != 2 {
			t.Fatal("missing instances")
		}
		for _, at := range []float64{2, 0, .5, 1, .25, 1.5, 0, 2.5} {
			var got, want bytes.Buffer
			if err := sc.World.ExportInstances(&got, at); err != nil {
				t.Fatal(err)
			}
			if err := b.Video.Scenes[i].World.ExportInstances(&want, at); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got.Bytes(), want.Bytes()) {
				t.Errorf("scene %d at %g differs from explicit hop", i, at)
			}
		}
	}
}

func TestClipKeyEasingAndLexicalScope(t *testing.T) {
	opt := moduleFiles(map[string]string{"source.reel": `clip spin
  pose 0 rotate=0,0,0
  pose 1 rotate=0,0,90 ease=in
part wheel
  use arm
    clip spin for=2s
part arm
  box at=1,0,0
`}, nil)
	src := `import wheel from "source.reel"
clip spin
  curve at={t},0,0
` + partWorldHeader + "    use wheel\n"
	a := ScriptWith(src, opt)
	b := Script(partWorldHeader + `    part arm
      box at=1,0,0
    use arm
      pose 0s rotate=0,0,0
      pose 2s rotate=0,0,90 ease=in
`)
	if a.Diags.HasErrors() || b.Diags.HasErrors() {
		t.Fatal(a.Diags, b.Diags)
	}
	var got, want bytes.Buffer
	if err := a.Video.Scenes[0].World.ExportInstances(&got, 1); err != nil {
		t.Fatal(err)
	}
	if err := b.Video.Scenes[0].World.ExportInstances(&want, 1); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Bytes(), want.Bytes()) {
		t.Error("lost easing or lexical scope")
	}
}

func TestClipErrors(t *testing.T) {
	for _, tc := range []struct{ decl, body, want string }{
		{clipDef, "clip bounce for=1s", "local target"},
		{clipDef, "use absent\n      clip bounce for=1s", "unknown part"},
		{clipDef, "use bead\n      clip missing for=1s", "unknown clip"},
		{clipDef, "use bead\n      clip bounce for=0s", "positive duration"},
		{clipDef, "use bead\n      clip bounce for=-1s", "positive duration"},
		{clipDef, "use bead\n      clip bounce height=Inf for=1s", "invalid number"},
		{clipDef, "use bead\n      clip bounce for=1s\n      pose 0s scale=2", "conflicting placement"},
		{clipDef, "use bead\n      clip bounce for=1s\n      clip bounce for=1s", "conflicting placement"},
		{"clip broken\n  curve at=0,1/({t}-.5),0\n", "use bead", "invalid at"},
		{"clip a\n  clip b for=1s\nclip b\n  clip a for=1s\n", "use bead", "cannot call other clips"},
		{"clip wrong\n  pose 0 at=0,0,0\n  pose 2 at=0,1,0\n", "use bead", "normalized clip time"},
		{"clip bad\n  pose 0 hidden=true\n  pose 1 hidden=false\n", "use bead visible=1s..\n      clip bad for=1s", "conflicts with pose"},
	} {
		src := fmt.Sprintf("%spart bead\n  box\n%s    %s\n", tc.decl, partWorldHeader, tc.body)
		ds := Script(src).Diags
		found := false
		for _, d := range ds {
			if strings.Contains(d.Msg, tc.want) && d.Pos.Line > 0 {
				found = true
			}
		}
		if !found {
			t.Errorf("expected %q, got %v", tc.want, ds)
		}
	}
}
