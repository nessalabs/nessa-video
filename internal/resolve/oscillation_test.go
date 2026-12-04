package resolve

import (
	"strings"
	"testing"
)

const oscillationSource = `video "A plucked tine"
part tine
  box at=0,0,-.32 scale=.08,.02,.64
scene strike 2s
  world
    use tine
      oscillate rotate=6,0,0 period=.124s `

func TestOscillationDurationMatchesAbsoluteStop(t *testing.T) {
	for _, start := range []string{"", "start=.79s "} {
		stop := ".32s"
		if start != "" {
			stop = "1.11s"
		}
		withStop := referenceWorld(t, oscillationSource+start+"stop="+stop)
		withDuration := referenceWorld(t, oscillationSource+start+"duration=.32s")
		sameReferenceFrames(t, withDuration, withStop, 0, .021, .17, .32, .61, .79, .826, 1.04, 1.11, 1.2)
	}
}

func TestOscillationRejectsInvalidDuration(t *testing.T) {
	for _, tc := range []struct{ timing, want string }{
		{"stop=2s duration=.3s", "invalid duration="},
		{"stop=never duration=.3s", "invalid duration="},
		{"duration=-1s", "bad duration"},
		{"duration=when", "bad duration"},
		{"duration=0s", "invalid duration="},
		{"start=2562047h47m16.8547758s duration=8ns", "invalid duration="},
		{"start=2000000h duration=1ns", "invalid duration="},
	} {
		r := Script(oscillationSource + tc.timing)
		found := false
		for _, d := range r.Diags {
			found = found || strings.Contains(d.Msg, tc.want) && d.Pos.Line == 7
		}
		if !found {
			t.Errorf("timing %q: expected a positioned %q, got %v", tc.timing, tc.want, r.Diags)
		}
	}
}
