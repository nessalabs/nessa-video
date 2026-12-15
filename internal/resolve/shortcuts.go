package resolve

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/scene3d"
)

// Opening a board does not force play. The player can switch back immediately.
// Keep the opening costs and all other effects, but remove that board's events.
func (p worldProps) checkShortcuts(game *scene3d.GameConfig) {
	var index int
	for _, ch := range p.Children {
		if !compositionPart(ch.Kind) {
			continue
		}
		part := game.Parts[index]
		index++
		name := part["name"]
		switch part["type"] {
		case "board":
			without := *game
			without.Parts = nil
			for _, rule := range game.Parts {
				if rule["type"] != "when" || !strings.HasPrefix(rule["name"], name+".") {
					without.Parts = append(without.Parts, rule)
				}
			}
			if won, _ := ruleReach(&without); won {
				hint := "require a separate counter earned only by completing the board"
				if pass, _, ok := strings.Cut(part["cost"], ":"); ok {
					hint = fmt.Sprintf("%s instead of relying on entry currency %q", hint, pass)
				}
				p.r.diags.Warnf(ch.Pos, hint, "possible shortcut: victory may bypass board %q", name)
			}
		case "when":
			switch name {
			case "world.pickup", "world.finish", "world.delivered":
				if missing := missingGuard(game.Parts, part); missing != "" {
					p.r.diags.Warnf(ch.Pos, "add or strengthen guard "+name+" need="+missing+" and retain any other requirements",
						"%s can be consumed before the player meets %s", name, missing)
				}
			}
		}
	}
}

// A handler condition skips the effect, while a guard blocks the event itself.
// Avoid suggesting a circular guard on progress earned by this very event.
func missingGuard(parts []map[string]string, handler map[string]string) string {
	if handler["need"] == "" && handler["spend"] == "" {
		return ""
	}
	required := map[string]int64{}
	covered := map[string]int64{}
	earned := map[string]bool{}
	spent := map[string]bool{}
	read := func(amounts map[string]int64, raw string) {
		for item := range strings.SplitSeq(raw, ",") {
			if id, n := splitAmount(item); id != "" {
				amounts[id] = max(amounts[id], n)
			}
		}
	}
	read(required, handler["need"])
	read(required, handler["spend"])
	for _, part := range parts {
		switch part["type"] {
		case "guard":
			if part["name"] == handler["name"] {
				read(covered, part["need"])
			}
		case "when":
			if part["name"] == handler["name"] {
				id, _, _ := strings.Cut(part["add"], ":")
				earned[id] = true
			}
		}
		for _, key := range []string{"cost", "spend"} {
			id, _, _ := strings.Cut(part[key], ":")
			spent[id] = true
		}
	}
	var missing []string
	for _, part := range parts {
		if part["type"] != "counter" {
			continue
		}
		id := part["name"]
		start, _ := strconv.ParseInt(part["start"], 10, 64)
		if required[id] > covered[id] && !earned[id] && (spent[id] || required[id] > start) {
			missing = append(missing, fmt.Sprintf("%s:%d", id, required[id]))
		}
	}
	return strings.Join(missing, ",")
}
