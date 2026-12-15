package resolve

import (
	"slices"
	"strings"

	"github.com/nessalabs/nessa-video/internal/assetlib"
	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

func (p worldProps) gameConfig(gravity float64) *scene3d.GameConfig {
	kind, ok := p.Prop("game")
	if !ok {
		if p.hasAny("seed moves speed jump drive glide impacts cues " + traversalKeys) {
			p.r.diags.Errorf(p.Pos, "use game=island, game=sunset, game=expedition, game=city, game=meadow, game=arena or game=duel", "game controls require a game world")
		}
		return nil
	}
	if kind != "island" && kind != "meadow" && kind != "sunset" && kind != "expedition" && kind != "city" && kind != "duel" && kind != "arena" {
		p.bad("game", "use game=island, game=sunset, game=expedition, game=city, game=meadow, game=arena or game=duel")
		return nil
	}
	if gravity < 1 || gravity > 100 {
		p.bad("gravity", "game gravity must be between 1 and 100")
	}
	b := building{worldProps: p}
	game := &scene3d.GameConfig{Environment: kind, Seed: b.count("seed", 73, 0, 1<<30), Gravity: gravity, Glide: p.number("glide", 0, 0, 10), Speed: p.number("speed", 5.5, 1, 20), Jump: p.number("jump", 1.56, .2, 8), Drive: p.number("drive", 15, 2, 40)}
	game.Impacts = p.impacts()
	game.Cues = p.cues()
	p.movement(game)
	return game
}

const traversalKeys = "route laps deadline lives rules target"
const ruleNames = "boxes match tactics cards shop build rhythm stealth waves carry delivery"

func traversalGame(kind string) bool {
	return kind == "island" || kind == "meadow" || kind == "sunset"
}

func maxRuleTarget(kind string) int {
	switch kind {
	case "boxes", "stealth":
		return 3
	case "build":
		return 12
	}
	return 999
}

// Resolve the route after all top-level placements have acquired their roles.
func (p worldProps) traversalRules(game *scene3d.GameConfig, hasComposition bool) {
	if !p.hasAny(traversalKeys) {
		return
	}
	b := building{worldProps: p}
	if rules, ok := p.Prop("rules"); ok {
		if game.Environment != "island" || rules != "compose" && !slices.Contains(strings.Fields(ruleNames), rules) {
			p.bad("rules", "use game=island and choose rules=compose or a preset from "+ruleNames)
			return
		}
		if p.hasAny("route laps lives") {
			p.bad("rules", "remove route, laps and lives when using a rules preset")
			return
		}
		game.Rules = rules
		if rules == "compose" {
			p.bad("target", "set target on individual preset boards")
		} else {
			game.Target = b.count("target", 0, 1, maxRuleTarget(rules))
		}
		game.Deadline = p.number("deadline", 0, .01, 86400)
		return
	}
	p.bad("target", "set rules to a game preset first")
	if !traversalGame(game.Environment) {
		if hasComposition && worldEvents(game) != "" && !p.hasAny("route laps lives") {
			game.Deadline = p.number("deadline", 0, .01, 86400)
			return
		}
		p.r.diags.Errorf(p.Pos, "use game=island, game=meadow or game=sunset", "route, laps, deadline and lives require a traversal game")
		return
	}
	game.Lives = b.count("lives", 0, 1, 999)
	game.Deadline = p.number("deadline", 0, .01, 86400)
	raw, ok := p.Prop("route")
	if !ok {
		p.bad("laps", "set route to a list of checkpoint IDs first")
		return
	}
	game.Laps = b.count("laps", 1, 1, 999)
	checkpoints := make(map[string]bool)
	for _, e := range game.Entities {
		switch e.Role {
		case "finish", "platform", "pickup":
			if e.ID != "" {
				checkpoints[e.ID] = true
			}
		}
	}
	for id := range strings.SplitSeq(raw, ",") {
		if !checkpoints[id] {
			p.bad("route", "list each finish, platform or pickup ID once. Check entry '"+id+"'")
			return
		}
		game.Route = append(game.Route, id)
		delete(checkpoints, id)
	}
}

func gameRole(n *script.Node) (*script.Node, string) {
	if n.Kind != "asset" && n.Kind != "use" || len(n.Args) != 1 {
		return n, "solid"
	}
	if role, ok := n.Prop("role"); ok {
		cp := *n
		cp.Props = slices.DeleteFunc(slices.Clone(n.Props), func(v script.Prop) bool {
			if v.Key == "role" {
				return true
			}
			if role == "bot" || role == "enemy" {
				switch v.Key {
				case "difficulty", "aggression", "accuracy", "reaction":
					return true
				}
			}
			return false
		})
		return &cp, role
	}
	name := n.Args[0].Text
	var path string
	if n.Kind == "asset" {
		path, _ = assetlib.Path(name)
	}
	return n, assetlib.DefaultRole(name, path)
}

func (r *resolver) gameEntity(w *scene3d.World, ch *script.Node, role string, node scene3d.LayoutNode, g partGeometry) {
	allowed := " player car solid decor pickup platform swing ladder ramp finish bounce "
	if traversalGame(w.Game.Environment) {
		allowed += "hazard "
	}
	if w.Game.Environment == "city" {
		allowed += " clerk resident officer courier parcel delivery rival room "
	}
	if w.Game.Environment == "arena" {
		allowed = " player target bot enemy "
	}
	if w.Game.Environment == "duel" {
		allowed = " player opponent solid decor shield boost "
		if role == "solid" && len(ch.Args) > 0 {
			switch ch.Args[0].Text {
			case "star-shield":
				role = "shield"
			case "dash-boots":
				role = "boost"
			}
		}
	}
	if !strings.Contains(allowed, " "+role+" ") || strings.ContainsAny(role, " \t") {
		r.diags.Errorf(ch.Pos, "use one of"+allowed, "unknown game role %q", role)
		return
	}
	lo, hi, _ := scene3d.InitialBounds(g.objects)
	id, _ := ch.Prop("id")
	entity := scene3d.GameEntity{ID: id, Role: role, Name: node.Name, First: len(w.Objects), Count: len(g.objects), Low: lo, High: hi}
	r.physics(ch, &entity)
	if role == "bot" || role == "enemy" {
		entity.Bot = worldProps{numericNode(ch), r}.arenaBot()
	}
	w.Game.Entities = append(w.Game.Entities, entity)
}

func stripPhysics(ch *script.Node) *script.Node {
	if ch.Kind != "asset" && ch.Kind != "use" {
		return ch
	}
	cp := *ch
	cp.Props = slices.DeleteFunc(slices.Clone(ch.Props), func(v script.Prop) bool { return v.Key == "wind-response" || v.Key == "surface" || v.Key == "mass" })
	return &cp
}

func (r *resolver) physics(ch *script.Node, e *scene3d.GameEntity) {
	if ch.Kind != "asset" && ch.Kind != "use" {
		return
	}
	q := worldProps{ch, r}
	if _, ok := ch.Prop("wind-response"); ok {
		v := q.number("wind-response", 1, 0, 4)
		e.WindResponse = &v
	}
	e.Mass = q.number("mass", 0, 0, 1e6)
	if v, ok := ch.Prop("surface"); ok {
		if gameSurface(v) {
			e.Material = v
		} else {
			q.bad("surface", "use metal, wood, soft, glass, rubber, stone or plastic")
		}
	}
}

func gameSurface(name string) bool {
	switch name {
	case "metal", "wood", "soft", "glass", "rubber", "stone", "plastic":
		return true
	}
	return false
}

func (p worldProps) impacts() map[string]string {
	value, ok := p.Prop("impacts")
	if !ok {
		return nil
	}
	out := make(map[string]string)
	for rule := range strings.SplitSeq(value, ",") {
		pair, sound, hasSound := strings.Cut(rule, ":")
		a, b, hasPair := strings.Cut(pair, "+")
		if !hasSound || !hasPair || a == "" || b == "" {
			p.bad("impacts", "use impacts=metal+wood:thud,metal+soft:mute")
			return nil
		}
		for _, name := range []string{a, b} {
			if !gameSurface(name) {
				if _, err := assetlib.Path(name); err != nil {
					p.bad("impacts", "replace "+name+" with a game surface or bundled asset name")
					return nil
				}
			}
		}
		switch sound {
		case "thud", "knock", "clink", "crack", "mute":
		default:
			p.bad("impacts", "use thud, knock, clink, crack or mute")
			return nil
		}
		key := min(a, b) + "/" + max(a, b)
		if _, exists := out[key]; exists {
			p.bad("impacts", "specify each pair only once, in either order")
			return nil
		}
		out[key] = sound
	}
	return out
}

const cueEvents = "jump land pickup finish fail enter exit swing climb glide cast hit select footstep checkpoint talk drop alert"
const cueSounds = cueEvents + " error splash rustle chime click boost blast bow mute"

func (p worldProps) cues() map[string]string {
	value, ok := p.Prop("cues")
	if !ok {
		return nil
	}
	eventNames, soundNames := strings.Fields(cueEvents), strings.Fields(cueSounds)
	out := make(map[string]string)
	for rule := range strings.SplitSeq(value, ",") {
		event, sound, found := strings.Cut(rule, ":")
		if !found {
			p.bad("cues", "use cues=pickup:chime,jump:mute")
			return nil
		}
		if !slices.Contains(eventNames, event) {
			p.bad("cues", "choose an event from "+cueEvents)
			return nil
		}
		if !slices.Contains(soundNames, sound) {
			p.bad("cues", "choose a sound from "+cueSounds)
			return nil
		}
		if _, exists := out[event]; exists {
			p.bad("cues", "specify each event only once")
			return nil
		}
		out[event] = sound
	}
	return out
}
