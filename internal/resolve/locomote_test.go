package resolve

import (
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestStandardWalkRendersAndTracksTheSameJointsAsDirectFrames(t *testing.T) {
	const src = `import {walk as stroll} from "std:people"
video "Arrival"
part shoe
  box at=.12,0,0 scale=.34,.12,.18 color=#B76463
part legs
  use shoe as=foot at=0,.15,.08
    oscillate clock=travel at=0,.2,0 period=.3s phase=.2
  box scale=.18,.5,.18 at=0,.48,0 color=#323A49
scene s 6s
  world
    camera follow=walker.foot eye=2,.8,6 target=0,.3,0
    box at=.6,.5,1
    use legs as=walker
      do stroll via=route duration=4s delay=1s stride=2
    path route
      point 0 0 -4
      point 0 0 4`
	direct := strings.NewReplacer(
		"clock=travel at=0,.2,0 period=.3s", "clock=time at=0,.2,0 period=1s start=1s stop=5s",
		"do stroll via=route duration=4s delay=1s stride=2", "pose 1s at=0,0,-4 rotate=0,-90,0\n      pose 5s at=0,0,4 rotate=0,-90,0",
	).Replace(src)
	got, want := referenceWorld(t, src), referenceWorld(t, direct)
	sameReferenceFrames(t, got, want, 3.25, .25, 1, 1.1, 3.25, 4.9, 5, 5.9)
}

func TestWalkAndTravelClockDiagnostics(t *testing.T) {
	header := "video \"Walk\"\npart foot\n  box\nscene s\n  world\n    path lane\n      point 0 0 0\n      point 2 0 0\n    use foot\n      "
	for _, tc := range []struct{ line, want string }{
		{"oscillate clock=frame at=0,.2,0 period=.3s", "invalid clock="},
		{"locomote via=bad stride=1 duration=1s", "invalid via="},
		{"locomote via=lane stride=0 duration=1s", "stride must be a positive"},
		{"locomote via=lane duration=1s", "needs stride"},
		{"locomote via=lane stride=1", "needs duration"},
	} {
		r := Script(header + tc.line)
		found := false
		for _, d := range r.Diags {
			found = found || strings.Contains(d.Msg, tc.want) && d.Pos.Line == 10
		}
		if !found {
			t.Errorf("%q: expected positioned %q in %v", tc.line, tc.want, r.Diags)
		}
	}
}

func TestTravelClockFallsBackWhenThePartIsUsedOnItsOwn(t *testing.T) {
	const src = `video "Walk in place"
part shoe
  box at=.12,-.2,0 scale=.3,.14,.2
scene s 3s
  world
    use shoe
      oscillate clock=travel rotate=0,0,34 period=.9s phase=.17 start=.3s stop=2s`
	sameReferenceFrames(t, referenceWorld(t, src), referenceWorld(t, strings.Replace(src, "clock=travel", "clock=time", 1)), .1, .3, .52, 1.25, 2, 2.8)
}

func TestWalkCarriesSnappedAndTransferredHandPropsAtEachActorsStride(t *testing.T) {
	const src = `import walk from "std:people"
import place from "std:actions"
video "Passing a ring"
part hand
  landmark grip at=.09,.04,0
  box scale=.18,.08,.07
part ring
  ring scale=.09,.05,.09 color=#E59857
part hands period=.3s
  use hand as=left at=-.25,0,0
    oscillate clock=travel at=0,.2,0 period={period}
  use hand as=right at=.25,0,0
    oscillate clock=travel at=0,.2,0 period={period} phase=.5
  use ring as=clasp snap=left.grip
  use ring as=item
    do place from=clasp to=right.grip via="0,.6,.1" delay=1.25s duration=1.1s
scene trial 6s
  world
    camera follow=first.item eye=0,.3,4 target=0,0,0
    use hands as=first
      do walk via=lane duration=4s delay=1s stride=2
    use hands as=second at=0,.7,0
      do walk via=lane duration=4s delay=1s stride=1
    path lane
      point -4 0 0
      point 4 0 0`
	// The actors share the same compiled hands. At 2 m/s, each full gait
	// cycle takes one second for the first actor and half a second for the other.
	direct := strings.NewReplacer(
		"clock=travel", "clock=time start=1s stop=5s",
		"use hands as=first", "use hands as=first period=1s",
		"use hands as=second", "use hands as=second period=.5s",
	).Replace(src)
	w := referenceWorld(t, src)
	sameReferenceFrames(t, w, referenceWorld(t, direct),
		5.7, .85, 1.23, 1.25, 1.251, 1.84, 2.349, 2.35, 4.23, 2.7)
	for _, actor := range []string{"first.", "second."} {
		left, _ := w.LookupAnchor(actor + "left.grip")
		clasp, _ := w.LookupAnchor(actor + "clasp")
		right, _ := w.LookupAnchor(actor + "right.grip")
		item, _ := w.LookupAnchor(actor + "item")
		for frame := 0; frame < 180; frame++ {
			at := float64(frame) / 30
			matches := [][]*scene3d.Object{{left, clasp}}
			if at <= 1.25 {
				matches = append(matches, []*scene3d.Object{left, item})
			} else if at >= 2.35 {
				matches = append(matches, []*scene3d.Object{right, item})
			}
			for _, points := range matches {
				result, err := w.Measure(points, at)
				if err != nil || result.Gap > 1e-12 {
					t.Fatalf("%s at %.3f: contact gap %g, err %v", actor, at, result.Gap, err)
				}
			}
		}
	}
}
