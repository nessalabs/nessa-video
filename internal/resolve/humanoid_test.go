package resolve

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestHumanStature(t *testing.T) {
	var reference []scene3d.Vec
	for _, height := range []float64{1.55, 1.8, 2} {
		w := jointWorld(t, fmt.Sprintf(`video "Sized"
scene test 4s
  world
    motion run start=.5 steps=6 stride=.65 cadence=3 stature=%g rotate=0,90,0 at=1,0,0
      asset mannequin
`, height))
		lo, hi, ok := scene3d.InitialBounds(w.Objects)
		if !ok || math.Abs(lo.Y) > .00001 || math.Abs(hi.Y-height) > .00001 {
			t.Fatalf("height %g bounds %v %v", height, lo, hi)
		}
		var sample []scene3d.Vec
		for _, tm := range []float64{0, .5, .62, 1, 1.25, 2.5, 3.5} {
			var buf bytes.Buffer
			if err := w.ExportInstances(&buf, tm); err != nil {
				t.Fatal(err)
			}
			var groups []struct{ T [][15]float64 }
			if err := json.Unmarshal(buf.Bytes(), &groups); err != nil {
				t.Fatal(err)
			}
			for _, g := range groups {
				for _, m := range g.T {
					sample = append(sample, av((m[9]-1)/height, m[10]/height, m[11]/height))
				}
			}
		}
		if len(sample) < 55*7 {
			t.Fatal("missing mannequin geometry")
		}
		if reference == nil {
			reference = sample
			continue
		}
		for i, v := range sample {
			a := reference[i]
			if math.Abs(v.X-a.X)+math.Abs(v.Y-a.Y)+math.Abs(v.Z-a.Z) > .00002 {
				t.Fatalf("non-proportional movement %d %v %v", i, a, v)
			}
		}
	}
}

func TestHumanHandFollowsChain(t *testing.T) {
	w := jointWorld(t, `video "Watch"
part dot
  sphere scale=.02 inspect=watch
scene wave 3s
  world
    motion wave duration=2
      asset mannequin
      use dot at=.225,.853,0 joint=leftHand
`)
	var buf bytes.Buffer
	if err := w.ExportInstances(&buf, 1); err != nil {
		t.Fatal(err)
	}
	var groups []struct {
		Labels []string
		T      [][15]float64
	}
	if err := json.Unmarshal(buf.Bytes(), &groups); err != nil {
		t.Fatal(err)
	}
	for _, g := range groups {
		for i, l := range g.Labels {
			if l == "watch" {
				if g.T[i][10] < 1.45 {
					t.Fatalf("wrist did not rise above shoulder: %v", g.T[i])
				}
				return
			}
		}
	}
	t.Fatal("missing watch")
}

func TestHumanDiagnostics(t *testing.T) {
	for _, c := range []struct{ body, msg string }{
		{"motion punch\n      box", "requires a humanoid"},
		{"motion walk stature=1.8\n      asset human", "requires a humanoid"},
		{"motion jump stature=0\n      asset mannequin", "invalid stature"},
		{"motion run\n      asset mannequin\n      asset human-arm joint=right-arm", "mixed humanoid"},
		{"motion run\n      asset mannequin\n      asset mannequin at=1,0,0", "conflicting pivots"},
	} {
		assertDiagContains(t, "video \"Test\"\nscene test 3s\n  world\n    "+c.body+"\n", c.msg)
	}
}

func TestChaseControls(t *testing.T) {
	const src = `video "Chase"
scene test 4s
  world
    motion run style=chase steps=12 cadence=4 glance=1.2 start=.25
      asset mannequin
`
	w := jointWorld(t, src)
	if len(w.Objects) < 55 {
		t.Fatal("missing rig")
	}
	for _, tc := range []struct{ motion, actor, want string }{
		{"run style=chase", "human", "requires a humanoid"},
		{"run style=unknown", "mannequin", "invalid style"},
		{"run style=chase glance=-1", "mannequin", "invalid glance"},
		{"run style=chase stride=2", "mannequin", "stride exceeds"},
	} {
		assertDiagContains(t, "video \"Test\"\nscene test 3s\n  world\n    motion "+tc.motion+"\n      asset "+tc.actor+"\n", tc.want)
	}
}

func TestHumanBlockingProfiles(t *testing.T) {
	for _, name := range []string{"open-door", "open-cabinet", "point", "stairs-up", "stairs-down", "listen", "peek", "sit", "eat", "high-five"} {
		t.Run(name, func(t *testing.T) {
			w := jointWorld(t, fmt.Sprintf("video \"Stage\"\nscene take 4s\n  world\n    motion %s start=.25 duration=3 stature=1.65\n      asset mannequin\n", name))
			snapshot := func(at float64) string {
				var buf bytes.Buffer
				if err := w.ExportInstances(&buf, at); err != nil {
					t.Fatal(err)
				}
				return buf.String()
			}
			before := snapshot(0)
			if before != snapshot(.25) || before == snapshot(1.93) || snapshot(3.25) != snapshot(4) {
				t.Fatal("expected held start, motion and held finish")
			}
		})
	}
	for _, bad := range []string{"steps=0", "steps=25", "steps=2.5", "rise=.3", "tread=.12"} {
		assertDiagContains(t, "video \"Stairs\"\nscene shot 3s\n  world\n    motion stairs-up "+bad+"\n      asset mannequin\n", "invalid "+bad[:strings.IndexByte(bad, '=')])
	}
}

func TestSequenceBinding(t *testing.T) {
	const prefix = `video "Sequence"
scene passage 5s
  world
    motion sequence start=.2 rotate=0,90,0 stature=1.7 blend=.28
      asset mannequin
      motion listen duration=1
      motion `
	w := jointWorld(t, prefix+"run style=chase steps=6 cadence=3\n")
	var buf bytes.Buffer
	if err := w.ExportInstances(&buf, 3.2); err != nil {
		t.Fatal(err)
	}
	var groups []struct{ T [][15]float64 }
	if err := json.Unmarshal(buf.Bytes(), &groups); err != nil {
		t.Fatal(err)
	}
	for _, g := range groups {
		for _, m := range g.T {
			if m[9] < 6 || math.Abs(m[11]) > .5 {
				t.Fatalf("missing motion travel or outer transform: %v", m)
			}
		}
	}
	for _, tc := range []struct{ src, want string }{
		{"listen at=0,0,1", "unknown motion property"},
		{"run style=fast", "invalid style"},
		{"flutter", "invalid sequence action"},
		{"point\n        asset mannequin", "no children"},
		{"sequence", "invalid sequence action"},
	} {
		assertDiagContains(t, prefix+tc.src+"\n", tc.want)
	}
}

func TestHumanNamespace(t *testing.T) {
	const src = "video \"Actor\"\nscene stage 3s\n  world\n    motion "
	for name := range scopedDurations {
		t.Run(name, func(t *testing.T) {
			jointWorld(t, src+"human."+name+"\n      asset performer\n")
		})
	}
	jointWorld(t, src+"human.sequence\n      asset mannequin\n      motion human.walk\n      motion human.joy\n")
	for _, tc := range []struct{ action, want string }{
		{"human.flutter", "unknown human motion"}, {"human.unknown", "unknown human motion"},
		{"human.talk emotion=unknown", "invalid emotion"}, {"joy", "unknown motion profile"},
	} {
		assertDiagContains(t, src+tc.action+"\n      asset performer\n", tc.want)
	}
}
