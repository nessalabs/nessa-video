package resolve

import (
	"bytes"
	"encoding/json"
	"math"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func jointWorld(t *testing.T, src string) *scene3d.World {
	t.Helper()
	res := Script(src)
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	return res.Video.Scenes[0].World
}

func TestLimbRenderIndependentOfGeometryOrder(t *testing.T) {
	const shirt = "  box at=0,1,0 scale=.1,.4,.12 color=#334A83 inspect=left-arm\n"
	const cuff = "  box at=0,.74,0 scale=.15,.095,.15 color=#EE9911 inspect=left-arm\n"
	const scene = `scene run 2s
  world
    camera eye=3,1,1 target=0,.8,.25 fov=30
    motion run cadence=2
      use sleeve
`
	before := jointWorld(t, "video \"Order\"\npart sleeve\n"+shirt+cuff+scene)
	after := jointWorld(t, "video \"Order\"\npart sleeve\n"+cuff+shirt+scene)
	for _, tm := range []float64{.125, .25, .625} {
		a := renderWorld(t, before, 280, 180, tm)
		b := renderWorld(t, after, 280, 180, tm)
		if countNonBackground(a, before.Background) < 20 || !bytes.Equal(a.Pix, b.Pix) {
			t.Fatalf("reordering a cuff changed the rendered limb at %gs", tm)
		}
	}
}

func TestExplicitJointBindSpaceAndInstances(t *testing.T) {
	w := jointWorld(t, `video "Joint"
part sleeve
  box at=0,.5,0 scale=.04 inspect=shoulder
  box at=0,0,0 scale=.15,.06,.02 inspect=watch
part rig
  use sleeve joint=left-arm pivot=0,1/2,0 rotate=90,0,0 scale=2
scene test 2s
  world
    motion run cadence=2 bob=0 stride=.5
      use rig at=0,1,0 scale=.5 mirror=z
    motion run cadence=2 bob=0 stride=.5 at=4,0,0 rotate=0,90,0
      use rig at=0,2,0
`)
	var data bytes.Buffer
	if err := w.ExportInstances(&data, .25); err != nil {
		t.Fatal(err)
	}
	var groups []struct {
		Labels []string
		T      [][15]float64
	}
	if err := json.Unmarshal(data.Bytes(), &groups); err != nil {
		t.Fatal(err)
	}
	// A quarter-cycle moves the two shoulders .25 m along their local +Z axes.
	var shoulders, watches []scene3d.Vec
	for _, g := range groups {
		for i, l := range g.Labels {
			m := g.T[i]
			at := av(m[9], m[10], m[11])
			switch l {
			case "shoulder":
				shoulders = append(shoulders, at)
			case "watch":
				watches = append(watches, at)
			default:
				t.Fatalf("joint replaced surface label %q", l)
			}
		}
	}
	if len(shoulders) != 2 || len(watches) != 2 {
		t.Fatal(shoulders, watches)
	}
	for i, want := range []scene3d.Vec{av(0, 1, -.25), av(5.25, 2, 0)} {
		a, b := shoulders[i], watches[i]
		if math.Abs(a.X-want.X)+math.Abs(a.Y-want.Y)+math.Abs(a.Z-want.Z) > 1e-6 {
			t.Fatalf("shoulder %d at %v, expected %v", i, a, want)
		}
		distance := math.Hypot(math.Hypot(a.X-b.X, a.Y-b.Y), a.Z-b.Z)
		if math.Abs(distance-float64(i+1)*.5) > 1e-6 || math.Abs(a.Y-b.Y) < .01 {
			t.Fatalf("watch %d failed to rotate around shoulder %v: %v", i, a, b)
		}
	}
}

func TestJointDiagnostics(t *testing.T) {
	const src = `video "Invalid joint"
part limb
  box
part bound
  use limb joint=right-arm
scene test
  world
    motion walk
      `
	for _, tt := range []struct{ body, want string }{
		{"use limb joint=lef-leg", "invalid joint"},
		{"use limb pivot=0,0,0", "invalid pivot"},
		{"use limb joint=left-leg pivot=0,1", "invalid pivot"},
		{"use bound joint=left-hand", "invalid joint"},
		{"use limb joint=left-leg pivot=0,1,0\n      use limb joint=left-leg pivot=0,2,0", "conflicting pivots"},
	} {
		assertDiagContains(t, src+tt.body+"\n", tt.want)
	}
}

func TestRigidExtremitySharesPivot(t *testing.T) {
	wrist := av(0, .4, 0)
	hip := av(0, 1, 0)
	ankle := av(0, .1, 0)
	pivots, err := motionPivots([]scene3d.Object{
		{Joint: &scene3d.Joint{Role: "left-hand", Pivot: &wrist}},
		{Joint: &scene3d.Joint{Role: "left-leg", Pivot: &hip}},
		{Joint: &scene3d.Joint{Role: "left-foot", Pivot: &ankle}},
		{Joint: &scene3d.Joint{Role: "right-foot", Pivot: &ankle}},
	})
	if err != nil || pivots["left-arm"] != wrist || pivots["left-leg"] != hip || pivots["left-foot"] != ankle || pivots["right-leg"] != ankle {
		t.Fatal(pivots, err)
	}
}

func TestShinLabelAlonePreservesRigidMotion(t *testing.T) {
	jointWorld(t, `video "Legacy label"
scene test
  world
    motion run
      box inspect=left-shin
`)
}
