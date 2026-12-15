package resolve

import (
	"strings"
	"testing"
)

func TestGridSearch(t *testing.T) {
	for _, tc := range []struct {
		tiles, event, moves string
		reachable           bool
	}{
		{"PX/XG", "goal", "", false},
		{"P./.G", "goal", "1", false},
		{"P./.G", "goal", "2", true},
		{"PDKG/XXXX", "goal", "", false},
		{"PKDDG/XXXXX", "goal", "", false},
		{"PKDG/XXXX", "goal", "", true},
		{"P../BO.", "pad", "", false},
		{"PBO/...", "pad", "", true},
		{"PBO/...", "push", "", true},
		{"PBT/XXX", "push", "", false},
		{"PTF/XXX", "deliver", "2", false},
		{"PTF/XXX", "deliver", "3", true},
		{"PHG/XXX", "goal", "", false},
		{"PG/X^", "goal", "1", false},
		{"PG/X^", "goal", "2", true},
		{"PBO/X^X", "pad", "1", true},
		{"PX/XC", "pickup", "", false},
	} {
		t.Run(tc.tiles+tc.event+tc.moves, func(t *testing.T) {
			result := searchGrid(map[string]string{"map": tc.tiles, "moves": tc.moves}, map[string]bool{tc.event: true}, false)
			if !result.complete || result.found[tc.event] != tc.reachable {
				t.Fatalf("%+v", result)
			}
		})
	}
}

func TestGridBypass(t *testing.T) {
	for _, tc := range []struct{ tiles, objective string }{
		{"XXXXX/X...X/PKD.G/X...X/XXXXX", "unlocking all doors"},
		{".../PBO/..G", "pushing a crate onto a pad"},
		{"P.C/..C/..G", "collecting all coins"},
	} {
		src := composePrefix + "    board a kind=grid map=" + tc.tiles + "\n    when a.goal win=true\n"
		result := Script(src)
		found := false
		for _, d := range result.Diags {
			if strings.Contains(d.Msg, "without "+tc.objective+" via ") {
				found = true
			}
		}
		if !found || result.Diags.HasErrors() {
			t.Errorf("%s: %+v", tc.tiles, result.Diags)
		}
	}
}

func TestGridSearchBudget(t *testing.T) {
	result := searchGrid(map[string]string{"map": "PCCCCCCCC/CCCCCCCCC/CCCCCCCCC/CCCCCCCCC/CCCCCCCCC/CCCCCCCCC/CCCCCCCCC/XXXXXXXXX/XXXXXXXXG"}, map[string]bool{"goal": true}, false)
	if result.complete {
		t.Fatal("reported exhaustive result at state limit")
	}
}

func TestGridUnreachableDiagnostic(t *testing.T) {
	src := composePrefix + "    board a kind=grid map=PDKG/XXXX\n    when a.goal win=true\n"
	for _, d := range Script(src).Diags {
		if strings.Contains(d.Msg, `unreachable grid event "a.goal"`) && d.Pos.Line == 4 {
			return
		}
	}
	t.Fatal("missing unreachable event at the board declaration")
}
