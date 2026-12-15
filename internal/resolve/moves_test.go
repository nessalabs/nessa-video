package resolve

import (
	"slices"
	"strings"
	"testing"
)

func TestWorldMoves(t *testing.T) {
	for _, env := range strings.Fields("island meadow sunset city arena") {
		src := coursePrefix + "game=" + env + " moves=jump,glide,flight,dash" + coursePlayer + "    ability flight speed=13 ceiling=15\n"
		for _, event := range strings.Fields("jump glide takeoff land dash move") {
			g := exportedGame(t, src+"    when world."+event+" win=true\n")
			if !slices.Equal(g.Moves, []string{"jump", "glide", "flight", "dash"}) || g.Glide != 2.4 || g.Abilities["flight"]["speed"][0] != 13 || g.Abilities["flight"]["ceiling"][0] != 15 {
				t.Fatalf("%s: unexpected moves or settings %+v", env, g)
			}
			if env != "arena" && len(g.Abilities) != 1 {
				t.Fatalf("%s exported unrelated abilities", env)
			}
		}
		g := exportedGame(t, coursePrefix+"game="+env+" moves=dash"+coursePlayer+"    when world.dash win=true\n")
		if g.Abilities["flight"] != nil || g.Glide != 0 {
			t.Fatalf("%s retained disabled settings", env)
		}
	}
}

func TestWorldMoveDefaults(t *testing.T) {
	for _, tc := range []struct{ world, event string }{
		{"island", "jump"}, {"meadow glide=2", "glide"}, {"city", "jump"}, {"arena", "takeoff"},
	} {
		g := exportedGame(t, coursePrefix+"game="+tc.world+coursePlayer+"    when world."+tc.event+" win=true\n")
		if g.Moves != nil {
			t.Fatalf("unexpected explicit moves %+v", g.Moves)
		}
	}
}

func TestWorldMovesInvalid(t *testing.T) {
	for _, world := range []string{"moves=jump", "game=duel moves=jump", "game=expedition moves=jump", "game=island moves=jump,jump", "game=island moves=jump,", "game=island moves=climb", "game=island moves=glide glide=0", "game=island moves=dash glide=2"} {
		if !Script(coursePrefix + world + coursePlayer).Diags.HasErrors() {
			t.Errorf("accepted %s", world)
		}
	}
	if !Script(coursePrefix + "game=island rules=cards moves=dash\n").Diags.HasErrors() {
		t.Error("accepted moves on a board")
	}
	for _, tc := range []struct{ world, event string }{
		{"arena moves=jump", "takeoff"}, {"arena", "dash"}, {"island", "glide"}, {"city moves=flight", "jump"}, {"meadow moves=dash", "land"}, {"sunset", "takeoff"}, {"island", "move"}, {"city", "land"},
	} {
		if !Script(coursePrefix + "game=" + tc.world + coursePlayer + "    when world." + tc.event + " win=true\n").Diags.HasErrors() {
			t.Errorf("accepted disabled %s for %s", tc.event, tc.world)
		}
	}
	for _, tc := range []string{"arena moves=jump", "city moves=dash"} {
		if !Script(coursePrefix + "game=" + tc + coursePlayer + "    ability flight speed=11\n    when world.move win=true\n").Diags.HasErrors() {
			t.Errorf("accepted disabled flight tuning for %s", tc)
		}
	}
}

func TestGlideNeedsHeight(t *testing.T) {
	for _, env := range []string{"city", "arena"} {
		scene := coursePrefix + "game=" + env + " moves=glide,dash\n    asset cloud-pilot role=player at=0,0,8\n    when world.glide win=true\n"
		if !Script(scene).Diags.HasErrors() {
			t.Fatal("accepted unreachable glide in " + env)
		}
		exportedGame(t, strings.Replace(scene, "0,0,8", "0,4,8", 1))
		exportedGame(t, strings.Replace(scene, "moves=glide", "moves=jump,glide", 1))
	}
}
