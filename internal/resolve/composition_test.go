package resolve

import (
	"reflect"
	"strings"
	"testing"
)

const composePrefix = coursePrefix + "game=island rules=compose deadline=120 seed=29\n"

func TestComposeExport(t *testing.T) {
	g := exportedGame(t, composePrefix+`    when grove.pickup add=coins:1 cue=chime
    counter coins start=0
    board grove kind=grid map=XP.BO/KDCGH/SFT^v/<>... lives=2 moves=8 hint="Go here"
    board market kind=shop target=5 cost=coins:2
    when grove.pickup need=coins:3 open=market
    action buy spend=coins:2 cue=click
    timer payday every=2 add=coins:1
    when market.win win=true
`)
	want := []map[string]string{
		{"type": "when", "name": "grove.pickup", "add": "coins:1", "cue": "chime"},
		{"type": "counter", "name": "coins", "start": "0"},
		{"type": "board", "name": "grove", "kind": "grid", "map": "XP.BO/KDCGH/SFT^v/<>...", "lives": "2", "moves": "8", "hint": "Go here"},
		{"type": "board", "name": "market", "kind": "shop", "target": "5", "cost": "coins:2"},
		{"type": "when", "name": "grove.pickup", "need": "coins:3", "open": "market"},
		{"type": "action", "name": "buy", "spend": "coins:2", "cue": "click"},
		{"type": "timer", "name": "payday", "every": "2", "add": "coins:1"},
		{"type": "when", "name": "market.win", "win": "true"},
	}
	if g.Rules != "compose" || g.Seed != 29 || g.Deadline != 120 || !reflect.DeepEqual(g.Parts, want) {
		t.Fatalf("exported %+v", g)
	}
	for _, kind := range strings.Fields(ruleNames) {
		exportedGame(t, composePrefix+"    board a kind="+kind+"\n    when a.point win=true\n")
	}
}

func TestLinearGridExport(t *testing.T) {
	for _, tiles := range []string{"PG", "P/G", "P.......G", "P/./././././././G"} {
		g := exportedGame(t, composePrefix+"    board lane kind=grid map="+tiles+"\n    when lane.goal win=true\n")
		if got := g.Parts[0]["map"]; got != tiles {
			t.Errorf("exported %q, want %q", got, tiles)
		}
	}
}

func TestComposeDiagnostics(t *testing.T) {
	const board = "    board a kind=shop\n"
	const win = "    when a.win win=true\n"
	for _, body := range []string{board, win, "    counter c\n    board a kind=shop cost=c:1\n" + win, board + strings.Repeat(win, 41), board + win + "    board b kind=shop\n    board c kind=shop\n    board d kind=shop\n    board e kind=shop\n    board f kind=shop\n"} {
		if !Script(composePrefix + body).Diags.HasErrors() {
			t.Errorf("accepted %q", body)
		}
	}
	for _, line := range []string{
		"board world kind=shop", "when world.move win=true", "action leave open=world", "board b kind=grid", "board b kind=grid map=P./.. target=1", "board b kind=grid map=P./.. moves=1000",
		"board b kind=grid map=P./.. lives=0", "board b kind=grid map=PP/..", "board b kind=grid map=P./.", "board b kind=grid map=../..", "board b kind=grid map=P?/.G",
		"board b kind=grid map=P", "board b kind=grid map=P/", "board b kind=grid map=P/././././././././G", "board b kind=grid map=P........./..........", "board a kind=shop", "board b kind=boxes target=4", "board b kind=compose", "board b kind=shop cost=c:0",
		"counter c", "counter Bad", "counter x start=-1", "when b.win win=true", "when a.pickup win=true", "when a.move win=true fail=true", "when a.move win=false",
		"when a.move add=missing:1", "when a.move need=c:1", "when a.move open=b", "when a.move cue=oops", "when a.move add=c:0.5", "when a.move spend=c:-1", "when a.move add=c:1 add=c:2",
		"action x every=1 win=true", "action x open=no", "timer x add=c:1", "timer x every=0.24 add=c:1", "timer x every=301 fail=true", "timer x every=1",
	} {
		if !Script(composePrefix + board + win + "    counter c\n    " + line + "\n").Diags.HasErrors() {
			t.Errorf("accepted %s", line)
		}
	}
	for _, world := range []string{"game=island rules=compose target=2", "game=island rules=shop", "game=meadow rules=compose", ""} {
		if !Script(coursePrefix + world + "\n" + board + win).Diags.HasErrors() {
			t.Errorf("accepted %q", world)
		}
	}
}

func TestTraversalComposition(t *testing.T) {
	const parts = `    counter coins
    when world.pickup add=coins:1 cue=pickup
    action buy spend=coins:1 cue=boost
    timer clock every=.25 add=coins:1
    when world.complete need=coins:2 win=true
`
	for _, env := range []string{"island", "meadow", "sunset"} {
		g := exportedGame(t, coursePrefix+"game="+env+" route=gate deadline=10"+courseObjects+parts)
		if len(g.Parts) != 5 || g.Parts[1]["name"] != "world.pickup" || g.Rules != "" || len(g.Route) != 1 || len(g.Entities) != 5 {
			t.Fatalf("exported %+v", g)
		}
	}
	for _, body := range []string{"    counter coins\n", "    when world.jump open=a\n" + parts, "    when world.win win=true\n", "    when a.jump win=true\n"} {
		if !Script(coursePrefix + "game=island" + coursePlayer + body).Diags.HasErrors() {
			t.Errorf("accepted %s", body)
		}
	}
}

func TestWorldBoards(t *testing.T) {
	const city = coursePrefix + "game=city" + coursePlayer + `    asset cloud-pilot role=resident id=guest
    asset master-tape role=parcel
    asset studio-sign role=delivery
`
	for _, tc := range []struct{ source, event, invalid string }{
		{coursePrefix + "game=island" + coursePlayer, "pickup", "talk"},
		{coursePrefix + "game=meadow" + coursePlayer, "jump", "land"},
		{coursePrefix + "game=sunset" + coursePlayer, "drive", "cast"},
		{city, "talk", "glide"},
		{arenaScene, "target", "drive"},
	} {
		parts := "    when world." + tc.event + ` add=coins:1 open=gate
    board gate kind=grid map=PG/.. cost=coins:1
    when gate.goal open=world
    board store kind=shop
    when store.win win=true
    counter coins
`
		with := func(props string) string {
			return strings.Replace(tc.source, "\n    asset", " "+props+"\n    asset", 1)
		}
		g := exportedGame(t, with(`deadline=30 hint="Find the gate"`)+parts)
		if len(g.Parts) != 6 || g.Rules != "" || g.Deadline != 30 || g.Hint != "Find the gate" || g.Parts[1]["cost"] != "coins:1" || g.Parts[2]["open"] != "world" {
			t.Fatalf("exported %+v", g)
		}
		for _, line := range []string{"counter world", "board world kind=shop", "when world." + tc.invalid + " win=true", "when gate.key win=true", "when store.goal win=true", "action leave open=missing"} {
			if !Script(tc.source + parts + "    " + line + "\n").Diags.HasErrors() {
				t.Errorf("accepted %s in %s", line, g.Environment)
			}
		}
		if g.Environment == "city" || g.Environment == "arena" {
			exportedGame(t, tc.source+"    when world."+tc.event+" win=true\n")
			for _, bad := range []string{with("deadline=30"), with("deadline=0") + parts, with("lives=1") + parts} {
				if !Script(bad).Diags.HasErrors() {
					t.Errorf("accepted %s", bad)
				}
			}
		}
	}
}

func TestComposeMultipleRequirements(t *testing.T) {
	const src = composePrefix + `    board grove kind=grid map=PG/..
    when grove.goal need=a:1,b:2 win=true
    action buy need=b:2,a:1 spend=a:1
    timer tick every=1 need=a:1,b:2 add=b:1
    counter a start=1
    counter b start=2
`
	g := exportedGame(t, src)
	for i, want := range []string{"a:1,b:2", "b:2,a:1", "a:1,b:2"} {
		if g.Parts[i+1]["need"] != want {
			t.Errorf("exported %+v", g.Parts[i+1])
		}
	}
	for _, bad := range []string{"need=a:1,a:2", "need=a:1,unknown:2", "need=a:1,", "need=a:1,b:0", "need=a:1,,b:2", "spend=a:1,b:2", "add=a:1,b:2"} {
		if !Script(strings.Replace(src, "need=a:1,b:2", bad, 1)).Diags.HasErrors() {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestGridEventTiles(t *testing.T) {
	game := func(event, tiles string) string {
		return composePrefix + "    when grove." + event + " win=true\n    board grove kind=grid map=P../" + tiles + "\n"
	}
	for event, required := range map[string]string{"pickup": "C", "key": "K", "unlock": "KD", "push": "B", "pad": "BO", "goal": "G", "take": "F", "deliver": "FT", "checkpoint": "S", "hurt": "H", "fail": "H"} {
		tiles := strings.Repeat(".", 3-len(required)) + required
		if event == "push" {
			tiles = ".B."
		}
		exportedGame(t, game(event, tiles))
		for _, tile := range required {
			if !Script(game(event, strings.ReplaceAll(tiles, string(tile), "."))).Diags.HasErrors() {
				t.Errorf("accepted %s without %c", event, tile)
			}
		}
	}
	for _, event := range []string{"hurt", "fail"} {
		exportedGame(t, game(event, ".>."))
	}
	exportedGame(t, game("fail", "... moves=2"))
	exportedGame(t, game("move", "..."))
}

func TestWorldEventRoles(t *testing.T) {
	const city = coursePrefix + "game=city" + coursePlayer
	for _, tc := range []struct{ src, events, assets string }{
		{arenaWorld, "cast target complete", "    asset prism-gem role=target\n"},
		{city, "drive exit", "    asset city-car role=car\n"},
		{city, "talk hit dispatch hurt stopped", "    asset cloud-pilot role=officer id=pat\n"},
		{city, "pickup drop delivered", "    asset master-tape role=parcel\n    asset studio-sign role=delivery\n"},
	} {
		for _, event := range strings.Fields(tc.events) {
			rule := "    when world." + event + " win=true\n"
			if !Script(tc.src + rule).Diags.HasErrors() {
				t.Errorf("accepted %s without required roles", event)
			}
			exportedGame(t, tc.src+tc.assets+rule)
		}
	}
	exportedGame(t, arenaWorld+"    when world.takeoff win=true\n")
	exportedGame(t, city+"    when world.cast win=true\n")
	for _, src := range []string{arenaWorld, city, city + "    asset master-tape role=parcel\n    when world.jump win=true\n", coursePrefix + "game=island hint=hello" + coursePlayer, coursePrefix + "game=island rules=compose hint=hello\n    board a kind=shop\n    when a.win win=true\n"} {
		if !Script(src).Diags.HasErrors() {
			t.Errorf("accepted %s", src)
		}
	}
}

func TestWorldGuards(t *testing.T) {
	const city = coursePrefix + "game=city" + coursePlayer + `    asset master-tape role=parcel
    asset studio-sign role=delivery
`
	for _, game := range []struct{ src, end, invalid string }{
		{coursePrefix + "game=island" + courseObjects, "finish", "delivered"},
		{coursePrefix + "game=meadow" + courseObjects, "finish", "delivered"},
		{coursePrefix + "game=sunset" + courseObjects, "finish", "delivered"},
		{city, "delivered", "finish"},
	} {
		body := `    when world.pickup add=taken:1
    guard world.pickup need=solved:1
    counter solved
    counter taken
    board task kind=grid map=PC/..
    when task.pickup add=solved:1
    guard world.` + game.end + ` need=solved:1,taken:1
    when world.` + game.end + " win=true\n"
		g := exportedGame(t, game.src+body)
		want := map[string]string{"type": "guard", "name": "world.pickup", "need": "solved:1"}
		if len(g.Parts) != 8 || !reflect.DeepEqual(g.Parts[1], want) || g.Parts[6]["need"] != "solved:1,taken:1" {
			t.Fatalf("exported %+v", g.Parts)
		}
		for _, bad := range []string{"world." + game.invalid + " need=solved:1", "task.pickup need=solved:1", "world.jump need=solved:1", "world.pickup", "world.pickup need=missing:1", "world.pickup need=taken:0", "world.pickup need=taken:1,taken:2", "world.pickup need=solved:1 win=true", "world.pickup need=solved:1 open=task", "world.pickup need=solved:1\n    guard world.pickup need=taken:1"} {
			if !Script(game.src + strings.Replace(body, "guard world.pickup need=solved:1", "guard "+bad, 1)).Diags.HasErrors() {
				t.Errorf("accepted %s in %s", bad, g.Environment)
			}
		}
	}
	for _, src := range []string{arenaScene, coursePrefix + "game=city" + coursePlayer, composePrefix + "    board task kind=shop\n"} {
		if !Script(src + "    counter solved\n    guard world.pickup need=solved:1\n    action done win=true\n").Diags.HasErrors() {
			t.Errorf("accepted pickup guard in %s", src)
		}
	}
}
