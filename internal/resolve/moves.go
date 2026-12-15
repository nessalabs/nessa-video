package resolve

import (
	"slices"
	"strings"

	"github.com/nessalabs/nessa-video/scene3d"
)

func (p worldProps) movement(game *scene3d.GameConfig) {
	if raw, ok := p.Prop("moves"); ok {
		if p.hasAny("rules") || worldEvents(game) == "" {
			p.bad("moves", "use island, meadow, sunset, city or arena without a rules preset")
			return
		}
		for _, move := range strings.Split(raw, ",") {
			switch move {
			case "jump", "glide", "flight", "dash":
			default:
				p.bad("moves", "choose a comma-separated list from jump, glide, flight and dash")
				return
			}
			if slices.Contains(game.Moves, move) {
				p.bad("moves", "list each move only once")
				return
			}
			game.Moves = append(game.Moves, move)
		}
		if slices.Contains(game.Moves, "glide") {
			if !p.hasAny("glide") {
				game.Glide = 2.4
			} else if game.Glide == 0 {
				p.bad("glide", "use a positive glide speed when moves includes glide")
			}
		} else if game.Glide > 0 {
			p.bad("glide", "include glide in moves or remove its speed")
		}
	}
	flight := slices.Contains(game.Moves, "flight")
	if game.Environment == "arena" {
		game.Abilities = arenaDefaults()
		if game.Moves != nil && !flight {
			delete(game.Abilities, "flight")
		}
	} else if flight {
		game.Abilities = map[string]map[string][4]float64{"flight": flightDefaults()}
	}
}

// A flat host has no ledges. A ground spawn needs a way into the air
// before it can trigger a descent event.
func (p worldProps) checkAirMoves(g *scene3d.GameConfig) {
	if (g.Environment != "arena" && g.Environment != "city") || !slices.Contains(g.Moves, "glide") || slices.Contains(g.Moves, "flight") || slices.Contains(g.Moves, "jump") {
		return
	}
	for _, e := range g.Entities {
		if e.Role == "player" && e.Low.Y > 0.00001 {
			return
		}
	}
	for _, part := range g.Parts {
		if part["type"] == "when" && (part["name"] == "world.glide" || part["name"] == "world.land") {
			p.r.diags.Errorf(p.Pos, "include jump or flight in moves, or start above ground", "%s needs a way to leave the ground", part["name"])
			return
		}
	}
}
