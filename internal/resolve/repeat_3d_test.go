package resolve

import (
	"bytes"
	"image"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestRepeatPlacesTheWholeAnimatedPartAlongItsLocalStep(t *testing.T) {
	const model = `part latch
  box at=.041,.06,-.025 scale=.12,.19,.13
  sphere at=-.05,.12,0 scale=.09 spin=0,0,52
part rack n=5
`
	const shot = `scene detail 2s
  world
    camera eye=.17,.79,2 target=.03,.13,0 fov=34
    use rack rotate=11,29,-8 scale=1.3 mirror=x
`
	manual := `  use latch at=.40,-.17,-.04
  use latch at=.21,-.07,-.02
  use latch at=.02,.03,0
  use latch at=-.17,.13,.02
  use latch at=-.36,.23,.04
`
	repeated := `  repeat {n} at=.4,-.17,-.04 step=-.19,.10,.02
    use latch
`
	var frames [2][]byte
	for i, body := range []string{manual, repeated} {
		result := Script("video demo\n" + model + body + shot)
		if result.Diags.HasErrors() {
			t.Fatal(result.Diags)
		}
		world := result.Video.Scenes[0].World
		if len(world.Objects) != 10 || world.Objects[0].Mesh != world.Objects[8].Mesh {
			t.Fatal("expected five copies of two shared meshes")
		}
		for _, seconds := range []float64{0, .53, 1.93} {
			frame := image.NewRGBA(image.Rect(0, 0, 350, 220))
			if err := new(scene3d.Renderer).Draw(frame, world, seconds); err != nil {
				t.Fatal(err)
			}
			frames[i] = append(frames[i], frame.Pix...)
		}
	}
	if !bytes.Equal(frames[0], frames[1]) {
		t.Fatal("repeat rendered differently from explicit instance locations")
	}
}

func TestRepeatScopesAndDiagnostics(t *testing.T) {
	src := partWorldHeader + `    repeat 0 step=0,1,0
      sphere
    radial count=2 axis=z
      repeat 3 step=.25,0,0
        box name=tile scale=.10
        landmark mount on=tile bounds=center
        use knob snap=mount
    part knob
      sphere scale=.12
`
	result := Script(src)
	if result.Diags.HasErrors() || len(result.Video.Scenes[0].World.Objects) != 12 {
		t.Fatal("nested copies must keep references within each copy", result.Diags)
	}
	for _, tc := range []struct{ body, message string }{
		{"repeat 2\n      box", "needs step"},
		{"repeat count=2 step=1,0,0\n      box", "needs a whole-number count"},
		{"repeat -1 step=1,0,0\n      box", "invalid repeat count"},
		{"repeat 2.5 step=1,0,0\n      box", "invalid repeat count"},
		{"repeat 2 step=0,NaN,0\n      box", "invalid step"},
		{"repeat 2 step=0,1,0 at=0,0\n      box", "invalid at"},
		{"repeat 2147483647 step=.2,0,0\n      sphere", "exceeds"},
		{"repeat 3 step=3e38,0,0\n      sphere", "cannot place repeat"},
		{"repeat 0 step=1,0,0", "empty repeat"},
	} {
		diags := Script(partWorldHeader + "    " + tc.body + "\n").Diags
		found := false
		for _, d := range diags {
			found = found || strings.Contains(d.Msg, tc.message)
		}
		if !found {
			t.Errorf("%s: expected %q, got %v", tc.body, tc.message, diags)
		}
	}
}
