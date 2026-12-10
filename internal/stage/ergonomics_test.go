package stage

import (
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/internal/render"
)

func TestStageScaleShiftPulseHaloAndShake(t *testing.T) {
	st, p, sc := liveScene(t, `video "t"
scene s
  box #a "Alpha" enter=pop
  box #b "Beta" enter=slide-left
  pulse #a for=0.6s
  shake #b for=0.5s
`)
	sp := p.Scenes[0]
	lay := st.Layouts(p)[sc]
	tl := sp.Timeline()

	// At rest (before pulse/shake), capture baseline op count and transforms
	restFrame := st.Frame(sc, lay, sp.At(tl[0].Start-0.05))
	pulseFrame := st.Frame(sc, lay, sp.At(tl[0].Start+tl[0].Dur*0.5))
	if len(pulseFrame.Ops) <= len(restFrame.Ops) {
		t.Errorf("pulse frame ops (%d) should include expanding halo ring (> %d)", len(pulseFrame.Ops), len(restFrame.Ops))
	}
	// Verify scale transform is applied on Alpha during pulse (M[0] > baseline M[0])
	baseScale := textOpMatrix(t, restFrame, "Alpha")[0]
	pulseScale := textOpMatrix(t, pulseFrame, "Alpha")[0]
	if pulseScale <= baseScale*1.04 {
		t.Errorf("pulse scale = %v, baseline = %v (expected ~1.06x)", pulseScale, baseScale)
	}

	// Verify shake translates Beta horizontally (M[4] shifts right then left)
	baseX := textOpMatrix(t, restFrame, "Beta")[4]
	shakePosFrame := st.Frame(sc, lay, sp.At(tl[1].Start+tl[1].Dur*0.125))
	shakeNegFrame := st.Frame(sc, lay, sp.At(tl[1].Start+tl[1].Dur*0.375))
	if x := textOpMatrix(t, shakePosFrame, "Beta")[4]; x <= baseX+4 {
		t.Errorf("shake positive X = %v, baseline = %v", x, baseX)
	}
	if x := textOpMatrix(t, shakeNegFrame, "Beta")[4]; x >= baseX-3 {
		t.Errorf("shake negative X = %v, baseline = %v", x, baseX)
	}
}

func TestStageRollingMetricCounter(t *testing.T) {
	st, p, sc := liveScene(t, `video "t"
scene s
  metric #m "$1,000"
  set #m "$2,000" for=1s ease=linear
`)
	sp := p.Scenes[0]
	lay := st.Layouts(p)[sc]
	tl := sp.Timeline()

	midFrame := st.Frame(sc, lay, sp.At(tl[0].Start+0.5))
	var joined strings.Builder
	var minAlpha uint8 = 255
	for _, op := range midFrame.Ops {
		if op.Kind == render.TextOp {
			joined.WriteString(op.Text)
			if op.Color.A < minAlpha {
				minAlpha = op.Color.A
			}
		}
	}
	if got := joined.String(); got != "$1,500" {
		t.Errorf("mid rolling metric rendered %q, want $1,500", got)
	}
	// Unlike text cross-fade (which hits alpha=0 at 50%), rolling counter stays opaque!
	if minAlpha < 200 {
		t.Errorf("rolling metric alpha = %d, expected full opacity without fade dip", minAlpha)
	}
}

func TestStageCompactPipeTable(t *testing.T) {
	st, p, sc := liveScene(t, `video "t"
scene s
  table #users
    Name | Role | Status
    #ada Ada Lovelace | Admin | Active
    #liskov Barbara Liskov | Team | #grace Invited
  show #liskov
  set #grace "Active"
`)
	sp := p.Scenes[0]
	lay := st.Layouts(p)[sc]

	endFrame := st.Frame(sc, lay, sp.End())
	foundLiskov, foundActive := false, false
	for _, op := range endFrame.Ops {
		if op.Kind != render.TextOp {
			continue
		}
		if op.Text == "Barbara Liskov" {
			foundLiskov = true
		}
		if op.Text == "Active" {
			foundActive = true
		}
	}
	if !foundLiskov || !foundActive {
		t.Errorf("compact pipe table end frame missing expected text: liskov=%v active=%v", foundLiskov, foundActive)
	}
}

func textOpMatrix(t *testing.T, l *render.List, text string) render.Affine {
	t.Helper()
	for _, op := range l.Ops {
		if op.Kind == render.TextOp && op.Text == text {
			return op.M
		}
	}
	t.Fatalf("text op %q not found in %d ops", text, len(l.Ops))
	return render.Affine{}
}
