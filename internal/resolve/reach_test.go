package resolve

import (
	"strings"
	"testing"
)

func TestRuleReach(t *testing.T) {
	const grid = composePrefix + "    board field kind=grid map=PC/.G\n    counter coin\n"
	const pickup = "    when field.pickup add=coin:1\n"
	const win = "    when field.pickup need=coin:1 win=true\n"
	const vault = "    board vault kind=shop cost=coin:1\n"
	const clear = "    when vault.win win=true\n"
	const world = coursePrefix + "game=island" + courseObjects + "    counter coin\n"
	const garden = coursePrefix + "game=meadow moves=jump,flight" + coursePlayer + `    counter pass
    counter coin
    counter seal
    board garden kind=grid map=P.C/XX./C.G cost=pass:1
    when world.land add=pass:1 open=garden
    when garden.goal need=coin:2 add=seal:1 open=world
    when world.takeoff need=seal:1 win=true
`
	const reward = "    when garden.pickup add=coin:1\n"
	for _, tc := range []struct {
		name, source string
		possible     bool
	}{
		{"missing source", garden, false},
		{"insufficient finite source", strings.Replace(garden, "C.G", "..G", 1) + reward, false},
		{"circular source", garden + "    action mint need=seal:1 add=coin:2\n", false},
		{"sufficient finite source", garden + reward, true},
		{"saturated supply", garden + "    when garden.pickup add=coin:9007199254740991\n", true},
		{"one use", grid + win + pickup, false},
		{"ordered", grid + pickup + win, true},
		{"overspend", grid + pickup + "    when field.pickup spend=coin:1\n" + win, false},
		{"alternative", grid + win + "    when field.goal win=true\n", true},
		{"paid tab", grid + vault + pickup + clear, true},
		{"double charge", grid + vault + pickup + "    when vault.win need=coin:1 win=true\n", false},
		{"circular payment", grid + vault + "    when vault.point add=coin:1\n" + clear, false},
		{"rollback", grid + vault + "    when field.pickup add=coin:1 open=vault\n" + win, false},
		{"atomic open", grid + vault + "    when field.pickup add=coin:1 open=vault\n" + clear, true},
		{"failed payment", grid + vault + "    when field.pickup add=coin:1 spend=coin:1 open=vault\n" + clear, false},
		{"failed event", grid + "    when field.pickup fail=true\n" + pickup + win, false},
		{"guard cycle", world + "    guard world.pickup need=coin:1\n    when world.pickup add=coin:1 win=true\n", false},
		{"guarded completion", world + "    guard world.pickup need=coin:1\n    when world.complete add=coin:1 win=true\n", false},
		{"spent guard", world + "    guard world.pickup need=coin:1\n    action earn add=coin:1\n    when world.pickup spend=coin:1\n    when world.complete win=true\n", true},
		{"last tick", grid + "    timer claim every=120 need=coin:1 win=true\n    timer award every=120 add=coin:1\n", false},
		{"ordered timers", grid + "    timer award every=120 add=coin:1\n    timer claim every=120 need=coin:1 win=true\n", true},
		{"world supply", world + "    when world.pickup add=coin:1\n    when world.finish need=coin:2 win=true\n", false},
		{"deadline", grid + "    timer payday every=61 add=coin:1\n    action leave need=coin:2 win=true\n", false},
		{"counter limit", grid + "    action buy add=coin:9007199254740991\n    action finish need=coin:1 add=coin:1 win=true\n", false},
		{"bounded search", grid + "    action earn add=coin:1\n    action finish need=coin:99999 win=true\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := Script(tc.source).Diags
			if tc.possible {
				if d.HasErrors() {
					t.Fatal(d)
				}
				return
			}
			for _, issue := range d {
				if strings.Contains(issue.Msg, "unreachable victory") {
					return
				}
			}
			t.Fatalf("expected unreachable victory, got %v", d)
		})
	}
}
