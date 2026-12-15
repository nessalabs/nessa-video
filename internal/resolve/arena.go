package resolve

import (
	"maps"
	"slices"
	"strings"

	"github.com/nessalabs/nessa-video/scene3d"
)

// Allocate per world so live overrides never leak into another scene.
func flightDefaults() map[string][4]float64 {
	return map[string][4]float64{"speed": {11, 2, 25, .5}, "climb": {6, 1, 15, .5}, "bank": {.4, 0, 1, .01}, "ceiling": {9, 2, 20, .5}}
}

func arenaDefaults() map[string]map[string][4]float64 {
	return map[string]map[string][4]float64{
		"pulse":  {"cooldown": {.25, .1, 2, .01}, "speed": {23, 5, 45, 1}},
		"arc":    {"cooldown": {.58, .1, 2, .01}, "speed": {15, 5, 45, 1}, "height": {4, .5, 9, .1}},
		"fan":    {"cooldown": {.42, .1, 2, .01}, "speed": {20, 5, 45, 1}, "spread": {.32, .05, 1, .01}},
		"star":   {"cooldown": {.86, .1, 2, .01}, "speed": {19, 5, 45, 1}, "reach": {11, 2, 25, .5}},
		"swipe":  {"cooldown": {.38, .1, 2, .01}, "reach": {4, 1, 8, .1}},
		"flight": flightDefaults(),
	}
}

func (p worldProps) ability(game *scene3d.GameConfig, seen map[string]bool) {
	if game == nil || len(game.Abilities) == 0 {
		p.r.diags.Errorf(p.Pos, "enable moves=flight for flight tuning or use game=arena", "no configurable abilities in this world")
		return
	}
	if len(p.Args) != 1 || p.With || game.Abilities[p.Args[0].Text] == nil {
		p.r.diags.Errorf(p.Pos, "choose one of "+strings.Join(slices.Sorted(maps.Keys(game.Abilities)), ", "), "expected one known ability name")
		return
	}
	name := p.Args[0].Text
	if seen[name] {
		p.r.diags.Errorf(p.Pos, "combine settings in one declaration", "duplicate ability %q", name)
		return
	}
	seen[name] = true
	params := game.Abilities[name]
	p.noChildren()
	p.uniqueProps()
	names := slices.Sorted(maps.Keys(params))
	p.propertyKeys(strings.Join(names, " "))
	for _, key := range names {
		setting := params[key]
		setting[0] = p.number(key, setting[0], setting[1], setting[2])
		params[key] = setting
	}
}

func (p worldProps) arenaBot() *scene3d.BotProfile {
	p.uniqueProps()
	presets := map[string]scene3d.BotSettings{
		"easy":   {Aggression: .25, Accuracy: .5, Reaction: 1.3},
		"normal": {Aggression: .55, Accuracy: .75, Reaction: .75},
		"hard":   {Aggression: .9, Accuracy: .95, Reaction: .3},
	}
	level, ok := p.Prop("difficulty")
	if !ok {
		level = "normal"
	}
	base, ok := presets[level]
	if !ok {
		p.bad("difficulty", "choose easy, normal or hard")
		return nil
	}
	base.Aggression = p.number("aggression", base.Aggression, 0, 1)
	base.Accuracy = p.number("accuracy", base.Accuracy, 0, 1)
	base.Reaction = p.number("reaction", base.Reaction, .1, 3)
	return &scene3d.BotProfile{Difficulty: level, BotSettings: base, Presets: presets}
}
