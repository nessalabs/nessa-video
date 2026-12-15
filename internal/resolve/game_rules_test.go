package resolve

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

const coursePrefix = "video \"Course\"\nscene run\n  world "
const coursePlayer = "\n    asset cloud-pilot id=pilot\n"
const courseObjects = coursePlayer + `    asset finish-arch id=gate at=0,0,-12
    asset platform-block id=step at=0,0,-4
    asset collectible-star id=star at=0,1,-8
    asset platform-block role=hazard id=pit at=3,0,-4
`

func exportedGame(t *testing.T, src string) scene3d.GameConfig {
	t.Helper()
	r := Script(src)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	data, err := json.Marshal(r.Video.Scenes[0].World.Game)
	if err != nil {
		t.Fatal(err)
	}
	var g scene3d.GameConfig
	if err := json.Unmarshal(data, &g); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestTraversalRules(t *testing.T) {
	for _, kind := range []string{"island", "meadow", "sunset"} {
		g := exportedGame(t, coursePrefix+"game="+kind+" route=step,star,gate laps=2 deadline=30.5 lives=3"+courseObjects)
		if !slices.Equal(g.Route, []string{"step", "star", "gate"}) || g.Laps != 2 || g.Lives != 3 || g.Deadline != 30.5 || len(g.Entities) != 5 || g.Entities[4].Role != "hazard" {
			t.Fatalf("%s course exported as %+v", kind, g)
		}
	}
	g := exportedGame(t, coursePrefix+"game=island route=gate"+courseObjects)
	if g.Laps != 1 || g.Lives != 0 || g.Deadline != 0 {
		t.Fatalf("unexpected defaults %+v", g)
	}
	for _, props := range []string{
		"route=pilot", "route=pit", "route=missing", "route=gate,gate", "route=step,,gate",
		"laps=2", "route=gate laps=0", "route=gate laps=1.5", "deadline=NaN", "deadline=0", "lives=-1", "lives=1000",
	} {
		if !Script(coursePrefix + "game=island " + props + courseObjects).Diags.HasErrors() {
			t.Errorf("accepted %s", props)
		}
	}
}

func TestIslandRules(t *testing.T) {
	for _, name := range strings.Fields("boxes match tactics cards shop build rhythm stealth waves carry delivery") {
		g := exportedGame(t, coursePrefix+"game=island rules="+name+" target=2 deadline=42\n")
		if g.Rules != name || g.Target != 2 || g.Deadline != 42 {
			t.Fatalf("%s exported as %+v", name, g)
		}
	}
	for _, props := range []string{
		"rules=boxes", "game=expedition deadline=30", "game=meadow rules=match", "game=island rules=unknown",
		"game=island target=1", "game=island rules=boxes target=0", "game=island rules=boxes target=1000",
		"game=island rules=boxes target=1.5", "game=island rules=boxes lives=1", "game=island rules=boxes laps=1",
		"game=island rules=boxes route=gate", "game=island rules=boxes target=4", "game=island rules=build target=13", "game=island rules=stealth target=4",
	} {
		if !Script(coursePrefix + props + "\n").Diags.HasErrors() {
			t.Errorf("accepted %s", props)
		}
	}
	if !Script(coursePrefix + "game=island rules=boxes\n    asset finish-arch\n").Diags.HasErrors() {
		t.Error("accepted 3D object in board game")
	}
}
