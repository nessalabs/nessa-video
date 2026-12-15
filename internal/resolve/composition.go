package resolve

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/scene3d"
)

var gamePartID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,23}$`)

func compositionPart(kind string) bool {
	return kind == "board" || kind == "counter" || kind == "when" || kind == "guard" || kind == "action" || kind == "timer"
}

func worldEvents(game *scene3d.GameConfig) string {
	var events string
	switch {
	case traversalGame(game.Environment):
		events = "pickup checkpoint drive ladder swing release impact recover lap finish complete"
	case game.Environment == "city":
		events = "drive exit talk pickup drop delivered dispatch stopped cast hit hurt impact"
	case game.Environment == "arena":
		events = "target complete cast"
	default:
		return ""
	}
	if game.Moves == nil && game.Environment != "arena" {
		if traversalGame(game.Environment) && game.Glide > 0 {
			return events + " jump glide"
		}
		return events + " jump"
	}
	if game.Moves == nil {
		return events + " move takeoff land"
	}
	events += " move"
	airborne := false
	for _, move := range game.Moves {
		if move == "flight" {
			move = "takeoff"
		}
		if move != "dash" {
			airborne = true
		}
		events += " " + move
	}
	if airborne {
		events += " land"
	}
	return events
}

// Index declarations before checking references. Handlers still fire in source order.
func (p worldProps) composition(events string) []map[string]string {
	boards := map[string]worldProps{}
	counters := map[string]bool{}
	guards := map[string]bool{}
	var nodes []worldProps
	var parts []map[string]string
	// An empty event list means a standalone board game.
	standalone := events == ""
	names := map[string]bool{"world": true}
	counts := map[string]int{}
	var victory bool
	for _, ch := range p.Children {
		if !compositionPart(ch.Kind) {
			continue
		}
		q := worldProps{ch, p.r}
		q.uniqueProps()
		q.noChildren()
		if len(ch.Args) != 1 || ch.With {
			p.r.diags.Errorf(ch.Pos, "give one name or board.event", "invalid arguments on %s", ch.Kind)
			continue
		}
		name := ch.Args[0].Text
		if ch.Kind != "when" && ch.Kind != "guard" {
			if !gamePartID.MatchString(name) || names[name] {
				p.r.diags.Errorf(ch.Pos, "choose a unique name matching [a-z][a-z0-9-]{0,23} other than world", "invalid or repeated game name %q", name)
				continue
			}
			names[name] = true
		}
		counts[ch.Kind]++
		b := building{worldProps: q}
		switch ch.Kind {
		case "board":
			if standalone && len(boards) == 0 {
				q.bad("cost", "the first board must be free")
			}
			kind, _ := q.Prop("kind")
			boards[name] = q
			switch {
			case kind == "grid":
				q.propertyKeys("kind map moves lives cost hint")
				b.count("lives", 1, 1, 99)
				b.count("moves", 0, 1, 999)
				q.gridMap()
			case slices.Contains(strings.Fields(ruleNames), kind):
				q.propertyKeys("kind target cost hint")
				b.count("target", 0, 1, maxRuleTarget(kind))
			default:
				p.r.diags.Errorf(ch.Pos, "choose grid or "+ruleNames, "invalid board kind %q", kind)
			}
		case "counter":
			q.propertyKeys("start")
			if raw, ok := q.Prop("start"); ok {
				if _, err := strconv.ParseUint(raw, 10, 53); err != nil {
					q.bad("start", "use a nonnegative whole number")
				}
			}
			counters[name] = true
		case "guard":
			q.propertyKeys("need")
			if !q.hasAny("need") {
				p.r.diags.Errorf(ch.Pos, "set need, such as need=solved:1", "guard needs a counter requirement")
			}
			event, world := strings.CutPrefix(name, "world.")
			if !world || (event != "pickup" && event != "finish" && event != "delivered") || !slices.Contains(strings.Fields(events), event) {
				p.r.diags.Errorf(ch.Pos, "guard world.pickup or world.finish in traversal, or world.pickup or world.delivered in city", "unsupported guard event %q", name)
			}
			if guards[name] {
				p.r.diags.Errorf(ch.Pos, "combine requirements in one need list", "duplicate guard for %q", name)
			}
			guards[name] = true
		case "when", "action", "timer":
			keys := "need spend add cue open win fail"
			if ch.Kind == "timer" {
				keys += " every"
				if raw, ok := q.Prop("every"); !ok {
					p.r.diags.Errorf(ch.Pos, "set every in seconds, such as every=2", "timer needs an interval")
				} else if strings.ContainsAny(raw, "_xX") {
					q.bad("every", "use a decimal number of seconds")
				} else {
					q.number("every", 0, .25, 300)
				}
			}
			q.propertyKeys(keys)
			if v, _ := q.Prop("win"); v == "true" {
				victory = true
			}
		}
		part := map[string]string{"type": ch.Kind, "name": name}
		for _, prop := range ch.Props {
			part[prop.Key] = prop.Value
		}
		parts = append(parts, part)
		nodes = append(nodes, q)
	}
	if standalone && len(boards) == 0 || len(boards) > 5 {
		p.r.diags.Errorf(p.Pos, "use 1 to 5 boards", "invalid board count")
	}
	if len(counters) > 5 || counts["when"] > 40 || counts["action"] > 4 || counts["timer"] > 4 {
		p.r.diags.Errorf(p.Pos, "use up to 5 counters, 4 actions, 4 timers and 40 when rules", "invalid composition size")
	}
	if !victory {
		p.r.diags.Errorf(p.Pos, "add a rule with win=true", "composition needs a victory condition")
	}
	for _, q := range nodes {
		for _, key := range []string{"cost", "need", "spend", "add"} {
			if raw, ok := q.Prop(key); ok {
				q.counterAmounts(key, raw, counters)
			}
		}
		if q.Kind == "when" {
			q.gameEvent(boards, events)
		}
		if q.Kind == "when" || q.Kind == "action" || q.Kind == "timer" {
			q.gameEffects(boards, !standalone)
		}
	}
	return parts
}

func (p worldProps) counterAmounts(key, raw string, counters map[string]bool) {
	seen := map[string]bool{}
	for item := range strings.SplitSeq(raw, ",") {
		id, n, _ := strings.Cut(item, ":")
		amount, err := strconv.ParseUint(n, 10, 53)
		if !counters[id] || err != nil || amount == 0 {
			p.bad(key, "use a declared counter and positive whole amount, such as coins:1")
			return
		}
		if key != "need" && len(seen) > 0 {
			p.bad(key, "use only one counter for "+key)
			return
		}
		if seen[id] {
			p.bad(key, "list each required counter only once")
			return
		}
		seen[id] = true
	}
}

func (p worldProps) gameEvent(boards map[string]worldProps, events string) {
	id, event, _ := strings.Cut(p.Args[0].Text, ".")
	if id == "world" && events != "" {
		if !slices.Contains(strings.Fields(events), event) {
			p.r.diags.Errorf(p.Pos, "use world.EVENT with an event from "+events, "unknown world event %q", p.Args[0].Text)
		}
		return
	}
	board, ok := boards[id]
	if !ok {
		p.r.diags.Errorf(p.Pos, "use a declared board name", "unknown board %q", id)
		return
	}
	if kind, _ := board.Prop("kind"); kind == "grid" {
		p.gridEvent(event, board)
		return
	}
	const boardEvents = "win fail move point"
	if !slices.Contains(strings.Fields(boardEvents), event) {
		p.r.diags.Errorf(p.Pos, "choose an event from "+boardEvents, "unknown event %q", p.Args[0].Text)
	}
}

var gridEventTiles = map[string]string{
	"pickup": "C", "key": "K", "unlock": "KD", "push": "B", "pad": "BO",
	"goal": "G", "take": "F", "deliver": "FT", "checkpoint": "S",
}

// Check tile presence only. Walls and puzzle geometry can still prevent a move.
func (p worldProps) gridEvent(event string, board worldProps) {
	raw, _ := board.Prop("map")
	switch event {
	case "move":
		return
	case "hurt", "fail":
		if strings.ContainsAny(raw, "H^v<>") || event == "fail" && board.hasAny("moves") {
			return
		}
		hint := "add a hazard H or a sentry ^ v < >"
		if event == "fail" {
			hint += " or set moves"
		}
		p.r.diags.Errorf(p.Pos, hint, "grid event %q cannot fire", p.Args[0].Text)
	default:
		tiles, ok := gridEventTiles[event]
		if !ok {
			p.r.diags.Errorf(p.Pos, "use move, fail, pickup, key, unlock, push, pad, goal, take, deliver, checkpoint or hurt", "unknown grid event %q", p.Args[0].Text)
			return
		}
		for _, tile := range tiles {
			if !strings.ContainsRune(raw, tile) {
				p.r.diags.Errorf(p.Pos, "add the missing tile to the board map", "grid event %q requires tile %c", p.Args[0].Text, tile)
				return
			}
		}
	}
}

func (p worldProps) gameEffects(boards map[string]worldProps, hasWorld bool) {
	if !p.hasAny("spend add cue open win fail") {
		p.r.diags.Errorf(p.Pos, "add spend, add, cue, open, win or fail", "%s needs an effect", p.Kind)
	}
	if id, ok := p.Prop("open"); ok {
		if _, exists := boards[id]; !exists && !(hasWorld && id == "world") {
			p.bad("open", "choose a declared board")
		}
	}
	if cue, ok := p.Prop("cue"); ok && !slices.Contains(strings.Fields(cueSounds), cue) {
		p.bad("cue", "choose a sound from "+cueSounds)
	}
	for _, key := range []string{"win", "fail"} {
		if value, ok := p.Prop(key); ok && value != "true" {
			p.bad(key, "set true or omit the effect")
		}
	}
	if p.hasAny("win") {
		p.bad("fail", "choose only one of win or fail")
	}
}

func (p worldProps) gridMap() {
	raw, ok := p.Prop("map")
	if !ok {
		p.r.diags.Errorf(p.Pos, "add a slash-separated map such as map=P./.G", "grid board needs a map")
		return
	}
	rows := strings.Split(raw, "/")
	width := len(rows[0])
	if len(rows) > 9 || width > 9 || width*len(rows) < 2 || strings.Count(raw, "P") != 1 {
		p.bad("map", "use at least two cells, up to 9 rows and 9 columns, with exactly one P")
		return
	}
	for _, row := range rows {
		if len(row) != width || strings.Trim(row, "X.PBOKDCGHSFT^v<>") != "" {
			p.bad("map", "use equal length rows of X.PBOKDCGHSFT^v<> separated by /")
			return
		}
	}
}

// Check roles that the runtime needs before it can emit an event.
func (p worldProps) checkWorldEvents(environment string, count map[string]int) {
	if environment != "arena" && environment != "city" {
		return
	}
	for _, ch := range p.Children {
		if (ch.Kind != "when" && ch.Kind != "guard") || len(ch.Args) != 1 {
			continue
		}
		var roles string
		switch ch.Args[0].Text {
		case "world.target", "world.complete":
			roles = "target"
		case "world.cast":
			if environment == "arena" {
				roles = "target"
			}
		case "world.drive", "world.exit":
			roles = "car"
		case "world.talk", "world.hit", "world.dispatch":
			roles = "clerk resident officer courier rival"
		case "world.hurt":
			roles = "rival officer"
		case "world.pickup", "world.drop", "world.delivered":
			roles = "parcel"
		case "world.stopped":
			roles = "officer"
		}
		if roles != "" && !slices.ContainsFunc(strings.Fields(roles), func(role string) bool { return count[role] > 0 }) {
			p.r.diags.Errorf(ch.Pos, "add an entity with one of these roles: "+roles, "missing entity for %s", ch.Args[0].Text)
		}
	}
}
