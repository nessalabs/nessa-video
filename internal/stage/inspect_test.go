package stage

import (
	"math"
	"testing"

	"github.com/nessalabs/nessa-video/internal/layout"
)

func TestInspect2DFollowsPaintedFrame(t *testing.T) {
	s, plan, scene := liveScene(t, `video "Layout"
  size 960x540
scene example 5s
  row flow=live
    box #mark "lamp" w=116 h=42
    box #later "lens" w=76 h=64
    col hidden=true
      label #hidden "hidden child"
  say "Inside a ==camera=="
  show #later at=1s
  camera zoom #mark at=2s for=1s
`)
	lay := s.Layouts(plan)[scene]
	mark := byID(scene, "mark")
	var first layout.Rect
	for _, at := range []float64{0.8, 1.4, 2.5, 3.8} {
		m := plan.Scenes[0].At(at)
		inspected := s.Inspect2D(scene, lay, m)
		var got layout.Rect
		var hidden, heading bool
		for _, item := range inspected {
			switch {
			case item.Element == mark:
				got = item.Rect
			case item.Element != nil && item.Element.ID() == "hidden":
				hidden = item.Hidden
			case item.ID == "@heading":
				heading = item.Kind == "heading" && item.Label == "Inside a camera" && item.Rect.W > 0
			}
		}
		if got.W == 0 || !hidden || !heading {
			t.Fatalf("at %g: missing visible box/hidden child/heading: %+v", at, inspected)
		}
		box := lay.At(at).Boxes[mark]
		var found bool
		for _, op := range s.Frame(scene, lay, m).Ops {
			if op.D == rr(box, 6) {
				found = true
				want := frameRect(op.M, box)
				if math.Abs(got.X-want.X)+math.Abs(got.Y-want.Y)+math.Abs(got.W-want.W)+math.Abs(got.H-want.H) > 1e-6 {
					t.Fatalf("at %g: inspect %+v, actual paint %+v", at, got, want)
				}
			}
		}
		if !found {
			t.Fatalf("box path missing from rendered frame at %g", at)
		}
		if at == 0.8 {
			first = got
		}
		if at == 3.8 && got.W <= first.W {
			t.Fatalf("camera zoom did not change output width: %+v to %+v", first, got)
		}
	}
}
