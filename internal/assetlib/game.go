package assetlib

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/nessalabs/nessa-video/internal/diag"
)

// DefaultRole is shared by the game resolver and the placement search.
// Local parts have an empty module path.
func DefaultRole(name, path string) string {
	switch name {
	case "takeoff-marker", "route-beacon", "trail-sign":
		return "decor"
	case "ladder":
		return "ladder"
	case "swing-frame":
		return "swing"
	case "race-checkpoint", "finish-arch":
		return "finish"
	case "collectible-star", "arcade-token", "prism-gem":
		return "pickup"
	case "platform-block", "floating-platform":
		return "platform"
	case "ramp":
		return "ramp"
	case "spring-trampoline", "bounce-mushroom", "spring-pad":
		return "bounce"
	case "city-car", "pickup-truck", "city-bus", "delivery-van":
		return "car"
	}
	switch path {
	case Prefix + "heroes.reel":
		return "player"
	case Prefix + "vehicles.reel":
		return "car"
	}
	return "solid"
}

// Each role has one starter placement. Aliases are search terms only,
// never implicit renames in authored scenes.
type placement struct {
	name, role, world, aliases string
}

var starters = []placement{
	{"cloud-pilot", "player", "", "hero avatar character"},
	{"rally-car", "car", "", "vehicle auto"},
	{"motocross-bike", "car", "", "bike"},
	{"collectible-star", "pickup", "", "star stars collectible"},
	{"arcade-token", "pickup", "", "coin token"},
	{"prism-gem", "pickup", "", "gem"},
	{"finish-arch", "finish", "", "goal finish-line"},
	{"platform-block", "platform", "", "block"},
	{"swing-frame", "swing", "", ""},
	{"ladder", "ladder", "", ""},
	{"ramp", "ramp", "", ""},
	{"spring-trampoline", "bounce", "", "trampoline"},
	{"boulder", "solid", "", "obstacle rock"},
	{"route-beacon", "decor", "", "decoration"},
	{"platform-block", "hazard", "island", "danger"},
	{"parcel", "parcel", "city", "package mail letter"},
	{"mailbox", "delivery", "city", "deliver dropoff destination"},
	{"village-healer", "clerk", "city", ""},
	{"trail-adventurer", "resident", "city", ""},
	{"frost-ranger", "officer", "city", ""},
	{"forest-archer", "courier", "city", ""},
	{"hooded-scout", "rival", "city", ""},
	{"record-shop", "room", "city", ""},
	{"prism-gem", "target", "arena", ""},
	{"scout-bot", "bot", "arena", ""},
	{"hooded-scout", "enemy", "arena", ""},
	{"frost-ranger", "opponent", "duel", ""},
	{"star-shield", "shield", "duel", ""},
	{"dash-boots", "boost", "duel", ""},
}

func (p placement) line() string {
	line := "asset " + p.name + " role=" + p.role
	if p.world != "" {
		line += " # game=" + p.world
	}
	return line
}

func matchGame(query string, names map[string]string) (placement, bool) {
	q := strings.Join(strings.Fields(strings.ToLower(query)), "-")
	for _, p := range starters {
		if p.role == q || slices.Contains(strings.Fields(p.aliases), q) {
			return p, names[p.name] != ""
		}
	}
	if path := names[q]; path != "" {
		return placement{name: q, role: DefaultRole(q, path)}, true
	}
	// A whole word must be unambiguous to stand in for a model name.
	var match string
	for name := range names {
		if slices.Contains(strings.Split(name, "-"), q) {
			if match != "" {
				return placement{}, false
			}
			match = name
		}
	}
	if match != "" {
		return placement{name: match, role: DefaultRole(match, names[match])}, true
	}
	return placement{}, false
}

// GamePlacement returns a pasteable world child without building any geometry.
func GamePlacement(query string) (string, error) {
	names, err := index()
	if err != nil {
		return "", err
	}
	if p, ok := matchGame(query, names); ok {
		return p.line(), nil
	}
	return "", unknownAsset(query, names)
}

func unknownAsset(name string, names map[string]string) error {
	if p, ok := matchGame(name, names); ok {
		return fmt.Errorf("unknown asset %q, try asset %s (in games: %s)", name, p.name, p.line())
	}
	if len(name) > 1 && len(name) <= 64 {
		candidates := slices.Sorted(maps.Keys(names))
		for _, p := range starters {
			candidates = append(candidates, p.role)
		}
		if near := diag.Closest(strings.ToLower(name), candidates); near != "" {
			if p, ok := matchGame(near, names); ok {
				return fmt.Errorf("unknown asset %q, did you mean asset %s?", name, p.name)
			}
		}
	}
	return fmt.Errorf("unknown asset %q, run reel assets for names", name)
}
