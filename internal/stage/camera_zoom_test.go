package stage

import (
	"math"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/internal/resolve"
)

func TestCameraZoomUsesLiveTargetAndCarriesItsScale(t *testing.T) {
	s, p, sc := liveScene(t, `video "Stage zoom"
scene initial
  row flow=live gap=12
    box #new "Incoming" w=240 h=50
    box #target "Tracked" w=60 h=50
  camera follow=#target zoom=1.4 for=0.2s
  show #new for=0.3s
  camera follow=#target zoom=.6 for=0.4s
  wait 0.3s
scene next
  clear keep="#target"
  wait 1s
  camera reset for=.4s`)
	_, _, physical := s.Design()
	layouts := s.Layouts(p)
	target := byID(sc, "target")
	first := p.Scenes[0]
	tl := first.Timeline()
	hold := tl[0].Start + tl[0].Dur + .001
	mid := tl[2].Start + .5*tl[2].Dur
	end := first.End().T
	check := func(scene int, at, expected float64) {
		t.Helper()
		sp := p.Scenes[scene]
		lay := layouts[sp.Scene]
		target := byID(sp.Scene, "target")
		m := sp.At(at)
		ops := s.Frame(sp.Scene, lay, m).Ops
		foundGlyph := false
		for _, op := range ops {
			if op.Text == "Tracked" {
				if got := op.M.Scale() / physical; math.Abs(got-expected) > .000001 {
					t.Fatalf("scene %d @ %.3f rendered scale %.5f, want %.5f", scene, at, got, expected)
				}
				foundGlyph = true
			}
		}
		if !foundGlyph {
			t.Fatal("tracked box text missing from frame")
		}
		for _, row := range s.Inspect2D(sp.Scene, lay, m) {
			if row.Element == target {
				if row.Hidden {
					t.Fatal("tracked element invisible")
				}
				if got := row.Rect.W / (lay.At(m.T).Boxes[target].W * physical); math.Abs(got-expected) > .000001 {
					t.Fatalf("scene %d @ %.3f inspected scale %g, want %g", scene, at, got, expected)
				}
				return
			}
		}
		t.Fatal("tracked element missing from inspection")
	}
	if layouts[sc].At(hold).Boxes[target].CX() == layouts[sc].At(mid).Boxes[target].CX() {
		t.Fatal("target should move as the live row opens")
	}
	// Seek out of order, including an interpolated scale and a carried target.
	check(0, end, .6)
	check(0, mid, 1)
	check(0, hold, 1.4)
	check(0, mid, 1)
	check(1, .01, .6)
	check(1, p.Scenes[1].End().T, 1)
}

func TestCameraZoomDiagnosticsAreLocalToCamera(t *testing.T) {
	header := "video \"Stage\"\nscene s\n  box #a \"A\"\n  "
	for _, line := range []string{"camera follow=#a zoom=0", "camera follow=#a zoom=6", "camera follow=#a zoom=NaN", "camera follow=#a zoom=Inf", "camera follow=#a zoom=1.2 zoom=2", "camera reset zoom=1.2", "focus #a zoom=2"} {
		ds := resolve.Script(header + line).Diags
		found := false
		for _, d := range ds {
			found = found || d.Pos.Line == 4 && strings.Contains(d.Msg, "zoom")
		}
		if !found {
			t.Errorf("%q missing positioned zoom error: %v", line, ds)
		}
	}
	for _, line := range []string{"camera zoom #a zoom=5", "camera pan #a zoom=.25", "camera follow=#a zoom=.8"} {
		if ds := resolve.Script(header + line).Diags; ds.HasErrors() {
			t.Errorf("valid shot %s: %v", line, ds)
		}
	}
}

func TestCameraZoomInterruptBeginsAtSampledScale(t *testing.T) {
	s, p, sc := liveScene(t, `video "Interrupt"
scene s 6s
  box #a "A" w=56 h=40
  camera follow=#a zoom=.75 at=3s for=1s
  camera follow=#a at=2s for=2s`)
	lay := s.Layouts(p)[sc]
	sp := p.Scenes[0]
	// The first move targets automatic 2.5x. Halfway into that move the
	// second takes over from 1.75x. Source order intentionally differs.
	for _, sample := range []struct{ t, z float64 }{{4, .75}, {3, 1.75}, {2, 1}, {3.5, 1.25}, {3, 1.75}} {
		z, _, _ := s.cameraAt(lay.At(sample.t), sp.At(sample.t))
		if math.Abs(sample.z-z) > .000001 {
			t.Fatalf("at %g got %g, want %g", sample.t, z, sample.z)
		}
	}
}
