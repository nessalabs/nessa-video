package resolve

import (
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/internal/diag"
)

func shortcutWarning(t *testing.T, src, warning, hint string) {
	t.Helper()
	diags := Script(src).Diags
	if diags.HasErrors() {
		t.Fatalf("unexpected errors: %v", diags)
	}
	for _, d := range diags {
		if strings.Contains(d.Msg, "possible shortcut") || strings.Contains(d.Msg, "can be consumed") {
			if warning == "" || d.Severity != diag.Warning || !strings.Contains(d.Msg, warning) || !strings.Contains(d.Hint, hint) {
				t.Errorf("unexpected warning: %v", d)
			}
			return
		}
	}
	if warning != "" {
		t.Errorf("missing %q: %v", warning, diags)
	}
}

func TestShortcutPass(t *testing.T) {
	const src = coursePrefix + "game=meadow" + courseObjects + `    counter stars
    counter pass
    board huts kind=build target=2 cost=pass:1
    when world.pickup add=stars:1
    when world.pickup need=stars:1 add=pass:1
    when huts.win add=pass:1 open=world
    when world.jump need=stars:1,pass:1 win=true
`
	shortcutWarning(t, src, "bypass board \"huts\"", "entry currency \"pass\"")
	fixed := strings.Replace(src, "when huts.win add=pass", "counter built\n    when huts.win add=built", 1)
	shortcutWarning(t, strings.Replace(fixed, ",pass:1", ",built:1", 1), "", "")
	shortcutWarning(t, composePrefix+"    board play kind=build\n    action skip win=true\n", "bypass board", "separate counter")
}

func TestShortcutGuards(t *testing.T) {
	const city = coursePrefix + "game=city" + coursePlayer + `    asset master-tape role=parcel
    asset studio-sign role=delivery
`
	for _, event := range []string{"pickup", "finish", "delivered"} {
		src := coursePrefix + "game=island" + courseObjects
		if event == "delivered" {
			src = city
		}
		src += `    counter solved
    board task kind=build
    when task.win add=solved:2 open=world
    when world.` + event + " need=solved:2 win=true\n"
		guard := "guard world." + event + " need=solved:"
		shortcutWarning(t, src, "world."+event+" can be consumed", guard+"2")
		shortcutWarning(t, src+"    "+guard+"1\n", "can be consumed", guard+"2")
		shortcutWarning(t, src+"    "+guard+"2\n", "", "")
	}
}

func TestShortcutGuardSpending(t *testing.T) {
	const src = coursePrefix + "game=island" + courseObjects + `    counter tickets
    counter ready
    action prepare add=tickets:2
    action start add=ready:1
    when world.finish need=ready:1,tickets:1 spend=tickets:2 win=true
`
	shortcutWarning(t, src+"    guard world.finish need=ready:1,tickets:1\n", "can be consumed", "need=tickets:2")
	shortcutWarning(t, src+"    guard world.finish need=tickets:2,ready:1\n", "", "")
}
