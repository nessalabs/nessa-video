package resolve

import (
	"fmt"
	"strings"
	"testing"
)

const snapAssembly = `video "Keyed socket"
part arrow
  landmark base at=.25,0,0
  landmark tip at=1.25,0,0
  box at=.65,0,0 scale=.8,.08,.11 color=#EE8750
part socket
  landmark center at=.2,.15,0
  landmark north at=.2,1.15,0
  sphere at=.2,.15,0 scale=.13
part jig
  use arrow as=arm snap=platform.center pin=base aim=tip toward=platform.north scale=.7 mirror=z
  use socket as=platform at=-.45,.2,.1 scale=1.8
    pose 0s rotate=0,15,0
    pose 3s rotate=15,30,65
scene test 3s
  world
    use jig as=fixture scale=1.3 rotate=0,8,-12
    camera follow=fixture.arm.base eye=0,.3,5 target=0,0,0 orbit=4`

func TestSnapAimsAndFollowsSocketInMovingRig(t *testing.T) {
	// Independent composition: rotate the arrow at its pivot in a rigid parent.
	// The platform is scaled 1.8, so its center (.2,.15) is (.36,.27).
	// The pin sits .175 units from the arrow origin after child scaling.
	direct := strings.Replace(snapAssembly, "part jig\n", "part mounted\n  use arrow as=arm at=.36,.095,0 rotate=0,0,90 scale=.7 mirror=z\n  use socket scale=1.8\npart jig\n", 1)
	direct = strings.Replace(direct, "  use arrow as=arm snap=platform.center pin=base aim=tip toward=platform.north scale=.7 mirror=z\n  use socket as=platform at=-.45,.2,.1 scale=1.8", "  use mounted as=platform at=-.45,.2,.1", 1)
	direct = strings.Replace(direct, "follow=fixture.arm.base", "follow=fixture.platform.arm.base", 1)
	sameReferenceFrames(t, referenceWorld(t, snapAssembly), referenceWorld(t, direct), 2.9, .1, 1.33, 0, 3, 1.33)
}

func TestSnapRejectsAmbiguousFramesOrAxes(t *testing.T) {
	for _, tc := range []struct{ before, after, want string }{
		{"toward=platform.north", "", "both aim and toward"},
		{"toward=platform.north", "toward=arm.tip", "cyclic placement"},
		{"toward=platform.north", "toward=platform.center", "distinct points"},
		{"aim=tip", "aim=bad", "invalid aim="},
		{"part jig\n", "part jig\n  landmark north at=0,1,0\n", ""},
	} {
		s := strings.Replace(snapAssembly, tc.before, tc.after, 1)
		want := tc.want
		if want == "" {
			s = strings.Replace(s, "toward=platform.north", "toward=north", 1)
			want = "invalid toward="
		}
		if ds := Script(s).Diags; !ds.HasErrors() || !strings.Contains(fmt.Sprint(ds), want) {
			t.Fatalf("wanted %s, got %v", want, ds)
		}
	}
}
