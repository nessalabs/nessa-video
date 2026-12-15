package resolve

import (
	"slices"
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/scene3d"
)

// Rules operate on at most five counters, five boards, 40 distinct events
// and four timers. Only limited events and timers need occurrence counts.
type reachState struct {
	balance        [5]int64
	used           [44]uint16
	paid, finished uint8
	passed         uint8
}

type charge struct {
	index  int
	amount int64
}

type reachBoard struct {
	bit  uint8
	cost charge
}

type reachRule struct {
	need       []charge
	spend, add charge
	open       reachBoard
	win, fail  bool
}

type reachEvent struct {
	source   uint8
	passed   uint8
	terminal bool
	guard    []charge
	requires uint8
	rules    []reachRule
	limit    int // -1 allows arbitrary repetitions
	slot     int
}

func (s *reachState) enough(need []charge) bool {
	for _, c := range need {
		if s.balance[c.index] < c.amount {
			return false
		}
	}
	return true
}

// Match composite.js. A failed payment rolls back the entire effect. Later
// handlers on this event see the result of each successful transaction.
func (s *reachState) apply(r *reachRule) bool {
	if !s.enough(r.need) || s.balance[r.spend.index] < r.spend.amount {
		return false
	}
	next := s.balance
	next[r.spend.index] -= r.spend.amount
	next[r.add.index] += r.add.amount
	if next[r.add.index] > 1<<53-1 {
		return false
	}
	if b := r.open; s.paid&b.bit == 0 {
		next[b.cost.index] -= b.cost.amount
		if next[b.cost.index] < 0 {
			return false
		}
		s.paid |= b.bit
	}
	s.balance = next
	return true
}

// Use upper bounds only. In particular, grid goals and pads are reusable,
// city parcels can be dropped, and preset score increments vary by game.
func eventLimit(g *scene3d.GameConfig, board map[string]string, event string) int {
	switch event {
	case "complete":
		if traversalGame(g.Environment) && len(g.Route) == 0 && eventLimit(g, nil, "pickup") == 0 && eventLimit(g, nil, "finish") == 0 {
			return 0
		}
		return 1
	case "win", "fail", "delivered":
		return 1
	}
	if board["kind"] == "grid" {
		raw := board["map"]
		switch event {
		case "pickup":
			return strings.Count(raw, "C")
		case "key":
			return strings.Count(raw, "K")
		case "unlock":
			return min(strings.Count(raw, "K"), strings.Count(raw, "D"))
		case "take", "deliver":
			return strings.Count(raw, "F")
		case "hurt":
			lives, _ := strconv.Atoi(board["lives"])
			return max(lives, 1)
		}
		if moves, _ := strconv.Atoi(board["moves"]); moves > 0 {
			return moves
		}
	}
	if board == nil && traversalGame(g.Environment) {
		switch event {
		case "lap":
			return max(0, g.Laps-1)
		case "pickup", "finish", "checkpoint":
			if event == "checkpoint" {
				if len(g.Route) == 0 {
					return 0
				}
				event = "platform"
			}
			n := 0
			for _, e := range g.Entities {
				if e.Role == event && (len(g.Route) == 0 || slices.Contains(g.Route, e.ID)) {
					n++
				}
			}
			return n * max(g.Laps, 1)
		}
	}
	return -1
}

func splitAmount(item string) (name string, amount int64) {
	name, value, _ := strings.Cut(item, ":")
	amount, _ = strconv.ParseInt(value, 10, 64)
	return name, amount
}

func reachInputs(g *scene3d.GameConfig) (reachState, []reachEvent) {
	var start reachState
	counters := map[string]int{}
	specs := map[string]map[string]string{}
	for _, part := range g.Parts {
		name := part["name"]
		switch part["type"] {
		case "counter":
			i := len(counters)
			counters[name] = i
			start.balance[i], _ = strconv.ParseInt(part["start"], 10, 64)
		case "board":
			specs[name] = part
		}
	}
	parse := func(raw string) charge {
		name, n := splitAmount(raw)
		return charge{counters[name], n}
	}
	require := func(raw string) []charge {
		var list []charge
		if raw != "" {
			for item := range strings.SplitSeq(raw, ",") {
				list = append(list, parse(item))
			}
		}
		return list
	}
	var events []reachEvent
	boards := map[string]reachBoard{}
	guards := map[string][]charge{}
	for _, part := range g.Parts {
		name := part["name"]
		switch part["type"] {
		case "guard":
			guards[name] = require(part["need"])
		case "board":
			b := reachBoard{1 << len(boards), parse(part["cost"])}
			boards[name] = b
			if part["cost"] != "" {
				// The player may always pay directly via the board tab.
				events = append(events, reachEvent{limit: -1, rules: []reachRule{{open: b}}})
			} else {
				start.paid |= b.bit
			}
		}
	}
	handlers := map[string]int{}
	timerIndex := -1
	var timerPeriod float64
	slots := 0
	for _, part := range g.Parts {
		name := part["name"]
		r := reachRule{
			need: require(part["need"]), spend: parse(part["spend"]), add: parse(part["add"]),
			open: boards[part["open"]], win: part["win"] == "true", fail: part["fail"] == "true",
		}
		e := reachEvent{limit: -1, rules: []reachRule{r}}
		switch part["type"] {
		case "when":
			if i, ok := handlers[name]; ok {
				events[i].rules = append(events[i].rules, r)
				continue
			}
			handlers[name] = len(events)
			id, kind, _ := strings.Cut(name, ".")
			e.source = boards[id].bit
			e.guard = guards[name]
			e.terminal = kind == "win" || kind == "fail"
			e.limit = eventLimit(g, specs[id], kind)
		case "timer":
			period, _ := strconv.ParseFloat(part["every"], 64)
			// Equal periods are always due together, in declaration order.
			if timerIndex >= 0 && timerPeriod == period {
				events[timerIndex].rules = append(events[timerIndex].rules, r)
				continue
			}
			timerIndex, timerPeriod = len(events), period
			if g.Deadline > 0 && (g.Rules == "compose" || !traversalGame(g.Environment)) {
				e.limit = int((g.Deadline + 1e-8) / period)
			}
		case "action":
		default:
			continue
		}
		if e.limit >= 0 && e.limit <= 65535 {
			e.slot = slots
			slots++
		} else {
			e.limit = -1
		}
		events = append(events, e)
	}
	// Course completion and parcel delivery imply earlier guarded interactions.
	// The counter can have been spent since then. Remember whether the guard
	// could ever have been satisfied, even if no handler observes that event.
	for i, kind := range []string{"pickup", "finish"} {
		guard := guards["world."+kind]
		if len(guard) == 0 || eventLimit(g, nil, kind) == 0 {
			continue
		}
		bit := uint8(1 << i)
		events = append(events, reachEvent{limit: -1, guard: guard, passed: bit})
		if h, ok := handlers["world.complete"]; ok {
			events[h].requires |= bit
		}
		if kind == "pickup" {
			for _, name := range []string{"world.delivered", "world.drop"} {
				if h, ok := handlers[name]; ok {
					events[h].requires |= bit
				}
			}
		}
	}
	return start, events
}

// Bound total supply before exploring individual balances. An unrelated
// repeatable reward can otherwise consume the whole search budget. Ignore
// consumption, event order and terminal states, granting every enabled rule
// its full lifetime production once. These balances only increase.
func victorySupplied(s reachState, events []reachEvent) bool {
	const maxCounter = 1<<53 - 1
	counted := map[*reachRule]bool{}
	for changed := true; changed; {
		changed = false
		for i := range events {
			e := &events[i]
			if e.limit == 0 || e.source&s.paid != e.source || !s.enough(e.guard) {
				continue
			}
			for j := range e.rules {
				r := &e.rules[j]
				if counted[r] || r.fail || !s.enough(r.need) || s.balance[r.spend.index] < r.spend.amount {
					continue
				}
				// The award can cover first entry on this very transaction.
				cost := r.open.cost
				available := s.balance[cost.index]
				if cost.index == r.add.index {
					available += r.add.amount
				}
				if r.open.bit&s.paid == 0 && available < cost.amount {
					continue
				}
				if r.win {
					return true
				}
				counted[r] = true
				changed = true
				s.paid |= r.open.bit
				if a := r.add; a.amount > 0 {
					total := &s.balance[a.index]
					if e.limit < 0 || int64(e.limit) > (maxCounter-*total)/a.amount {
						*total = maxCounter
					} else {
						*total += int64(e.limit) * a.amount
					}
				}
			}
		}
	}
	return false
}

const ruleSearchLimit = 8192

// Explore an optimistic game. Permit any event on an unlocked board in any
// order and any action or timer between events. A path may be unplayable,
// but exhausting this superset without a win proves the script cannot win.
func ruleReach(g *scene3d.GameConfig) (won, exhausted bool) {
	start, events := reachInputs(g)
	if !victorySupplied(start, events) {
		return false, true
	}
	seen := map[reachState]bool{start: true}
	queue := []reachState{start}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
	nextEvent:
		for i := range events {
			e := &events[i]
			if e.requires&s.passed != e.requires || e.source&s.paid != e.source || e.source&s.finished != 0 || !s.enough(e.guard) {
				continue
			}
			next := s
			next.passed |= e.passed
			if e.limit >= 0 {
				if int(next.used[e.slot]) >= e.limit {
					continue
				}
				next.used[e.slot]++
			}
			if e.terminal {
				next.finished |= e.source
			}
			for j := range e.rules {
				r := &e.rules[j]
				if next.apply(r) {
					if r.win {
						return true, false
					}
					if r.fail {
						continue nextEvent
					}
				}
			}
			if !seen[next] {
				if len(seen) >= ruleSearchLimit {
					return false, false
				}
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	return false, true
}

func (p worldProps) checkReach(game *scene3d.GameConfig) {
	if len(game.Parts) == 0 {
		return
	}
	won, exhausted := ruleReach(game)
	if won {
		return
	}
	if !exhausted {
		p.r.diags.Warnf(p.Pos, "playtest a winning sequence", "rule search reached its limit of %d states before finding a victory", ruleSearchLimit)
		return
	}
	for _, ch := range p.Children {
		if value, _ := ch.Prop("win"); value == "true" && compositionPart(ch.Kind) {
			p.r.diags.Errorf(ch.Pos, "check counter sources, one-use events, handler order, guards, spending and board entry costs", "unreachable victory: no sequence of rule effects can win (including %s %s)", ch.Kind, ch.Args[0].Text)
			return
		}
	}
}
