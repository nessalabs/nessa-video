package resolve

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestArenaExample(t *testing.T) {
	src, err := os.ReadFile("../../examples/arena.reel")
	if err != nil {
		t.Fatal(err)
	}
	r := Script(string(src))
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	g := r.Video.Scenes[0].World.Game
	if g.Environment != "arena" || len(g.Entities) != 9 || len(g.Abilities) != 6 || g.Abilities["arc"]["height"][0] != 4.5 || g.Abilities["flight"]["climb"][0] != 7 || g.Abilities["swipe"]["reach"][0] != 4 {
		t.Fatalf("unexpected arena %+v", g)
	}
	if arenaDefaults()["flight"]["climb"][0] != 6 {
		t.Fatal("overrides affected defaults")
	}
}

const arenaWorld = "video \"Arena\"\nscene test\n  world game=arena\n    asset cloud-pilot\n"
const arenaScene = arenaWorld + "    asset prism-gem role=target at=0,1,4\n"

func TestArenaLimits(t *testing.T) {
	for name, params := range arenaDefaults() {
		for key, limits := range params {
			if limits[0] < limits[1] || limits[0] > limits[2] || limits[3] <= 0 {
				t.Errorf("%s %s invalid limits %+v", name, key, limits)
			}
			for _, v := range limits[1:3] {
				r := Script(arenaScene + fmt.Sprintf("    ability %s %s=%g\n", name, key, v))
				if r.Diags.HasErrors() {
					t.Fatal(r.Diags)
				}
				if got := r.Video.Scenes[0].World.Game.Abilities[name][key][0]; got != v {
					t.Errorf("%s %s got %g, want %g", name, key, got, v)
				}
			}
		}
	}
}

func TestArenaInvalid(t *testing.T) {
	for _, src := range []string{
		arenaWorld,
		arenaScene + "    ability flight climb=0\n",
		arenaScene + "    ability flight speed=NaN\n",
		arenaScene + "    ability flight speed=5 speed=8\n",
		arenaScene + "    ability flight\n    ability flight\n",
		arenaScene + "    ability flight reach=2\n",
		arenaScene + "    ability flight\n      box\n",
		arenaScene + "    ability\n",
		arenaScene + "    ability unknown\n",
		arenaScene + "    ability arc star\n",
		strings.Replace(arenaWorld, "game=arena", "game=island", 1) + "    ability flight\n",
		strings.Replace(arenaWorld, "game=arena", "", 1) + "    ability flight\n",
	} {
		if r := Script(src); !r.Diags.HasErrors() {
			t.Errorf("accepted %q", src)
		}
	}
}

func TestArenaRival(t *testing.T) {
	src, err := os.ReadFile("../../examples/prism-race.reel")
	if err != nil {
		t.Fatal(err)
	}
	r := Script(string(src))
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	entities := r.Video.Scenes[0].World.Game.Entities
	if len(entities) != 11 || entities[0].Bot != nil || entities[1].Role != "enemy" || entities[1].Bot == nil {
		t.Fatalf("missing race participants: %+v", entities)
	}
	bot := entities[1].Bot
	if bot.Difficulty != "normal" || bot.BotSettings != bot.Presets["normal"] || len(bot.Presets) != 3 {
		t.Fatalf("wrong preset: %+v", bot)
	}
	for _, v := range []struct {
		src                            string
		level                          string
		aggression, accuracy, reaction float64
	}{
		{"asset frost-ranger role=bot", "normal", .55, .75, .75},
		{"asset frost-ranger role=enemy difficulty=easy accuracy=1", "easy", .25, 1, 1.3},
		{"asset frost-ranger role=bot difficulty=hard aggression=0 reaction=.1 accuracy=0 mass=50 surface=soft", "hard", 0, 0, .1},
		{"use rival role=bot aggression=1 reaction=3", "normal", 1, .75, 3},
	} {
		result := Script(arenaScene + "    part rival\n      box\n    " + v.src + "\n")
		if result.Diags.HasErrors() {
			t.Fatal(result.Diags)
		}
		b := result.Video.Scenes[0].World.Game.Entities[2].Bot
		if b == nil || b.Difficulty != v.level || b.Aggression != v.aggression || b.Accuracy != v.accuracy || b.Reaction != v.reaction || b.Presets["normal"] != bot.BotSettings {
			t.Errorf("%s: %+v", v.src, b)
		}
	}
	for _, invalid := range []string{"difficulty=pro", "aggression=-.1", "accuracy=1.1", "reaction=.09", "reaction=3.1", "reaction=NaN", "accuracy=.5 accuracy=1"} {
		if r := Script(arenaScene + "    asset frost-ranger role=enemy " + invalid + "\n"); !r.Diags.HasErrors() {
			t.Errorf("accepted %q", invalid)
		}
	}
}
