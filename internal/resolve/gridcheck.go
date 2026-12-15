package resolve

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/scene3d"
)

// Search only the board. Ignoring effects that could end play or switch boards
// gives an upper bound on reachable events, never proof of a whole-game win.
func (p worldProps) checkGrids(game *scene3d.GameConfig) {
	if game == nil || p.r.diags.HasErrors() {
		return
	}
	for _, b := range game.Parts {
		if b["type"] != "board" || b["kind"] != "grid" {
			continue
		}
		name := b["name"]
		pos := p.Pos
		for _, ch := range p.Children {
			if ch.Kind == "board" && len(ch.Args) == 1 && ch.Args[0].Text == name {
				pos = ch.Pos
				break
			}
		}
		wanted := map[string]bool{}
		warn := false
		for _, r := range game.Parts {
			ev, ok := strings.CutPrefix(r["name"], name+".")
			if r["type"] != "when" || !ok {
				continue
			}
			wanted[ev] = true
			if ev == "goal" && r["need"] == "" && r["spend"] == "" && (r["win"] != "" || r["open"] != "" || r["add"] != "") {
				warn = true
			}
		}
		if len(wanted) == 0 {
			continue
		}
		result := searchGrid(b, wanted, warn)
		if !result.complete {
			p.r.diags.Warnf(pos, "playtest the remaining routes or simplify the map", "grid %q reached the search limit of %d states", name, gridSearchLimit)
		} else {
			for _, ev := range strings.Fields("move pickup key unlock push pad goal take deliver checkpoint hurt fail") {
				if wanted[ev] && !result.found[ev] {
					p.r.diags.Errorf(pos, "check walls, move limits, keys before doors, push space behind crates and letters before mailboxes", "unreachable grid event %q", name+"."+ev)
				}
			}
		}
		for _, tile := range []byte("CDO") {
			if path := result.bypass[tile]; path != "" {
				p.r.diags.Warnf(pos, "if required, gate the goal with need= or change the map", "grid %q can reach G without %s via %s", name, gridObjectives[tile], path)
			}
		}
	}
}

// A zero border prevents wrapping on all boards up to 9x9. B is a crate
// on floor and b is a crate on a pad. Keep collected cells in the state,
// since they become valid push destinations. See walk/rules/pieces.js.
type gridState struct {
	cells                                       [121]byte
	player, spawn, health, keys, letters, phase int
	pad                                         bool
}

var gridSteps = [...]int{-11, 1, 11, -1, 0}

const gridArrows = "^>v<"
const gridSearchLimit = 16384

func (s *gridState) watched(at int) bool {
	for d, delta := range gridSteps[:4] {
		i := at + delta
		for strings.IndexByte(".OCKFGHST", s.cells[i]) >= 0 {
			i += delta
		}
		if s.cells[i] == gridArrows[(d+2-s.phase+4)%4] {
			return true
		}
	}
	return false
}

// Returns the tile event (or move), with pad also implying push.
func (s *gridState) step(delta int, towers bool) string {
	at := s.player + delta
	tile := s.cells[at]
	if tile == 0 || tile == 'X' || strings.IndexByte(gridArrows, tile) >= 0 || tile == 'D' && s.keys == 0 {
		return ""
	}
	if towers {
		// Doors and crates still block the beam on the turn they move.
		hit := tile != 'D' && tile != 'B' && tile != 'b' && s.watched(at)
		s.phase = (s.phase + 1) % 4
		if hit {
			tile = 'H'
		}
	}
	if tile == 'H' {
		s.health--
		s.player = s.spawn
		return "hurt"
	}
	if delta == 0 {
		return "move"
	}
	s.player = at
	switch tile {
	case 'B', 'b':
		dest := at + delta
		if dest == s.spawn && s.health > 1 || s.cells[dest] != '.' && s.cells[dest] != 'O' {
			return ""
		}
		s.cells[at] = '.'
		if tile == 'b' {
			s.cells[at] = 'O'
		}
		if s.cells[dest] == 'O' {
			s.cells[dest] = 'b'
			s.pad = true
			return "pad"
		}
		s.cells[dest] = 'B'
		return "push"
	case 'C':
		s.cells[at] = '.'
		return "pickup"
	case 'K':
		s.cells[at] = '.'
		s.keys++
		return "key"
	case 'D':
		s.cells[at] = '.'
		s.keys--
		return "unlock"
	case 'F':
		s.cells[at] = '.'
		s.letters++
		return "take"
	case 'T':
		if s.letters > 0 {
			s.letters--
			return "deliver"
		}
	case 'S':
		s.spawn = at
		return "checkpoint"
	case 'G':
		return "goal"
	}
	return "move"
}

var gridObjectives = map[byte]string{
	'C': "collecting all coins",
	'D': "unlocking all doors",
	'O': "pushing a crate onto a pad",
}

type gridResult struct {
	complete bool
	found    map[string]bool
	bypass   map[byte]string
}

type gridVisit struct {
	state         gridState
	parent, depth int
	direction     string
}

func searchGrid(b map[string]string, wanted map[string]bool, warn bool) gridResult {
	moves, _ := strconv.Atoi(b["moves"])
	lives, _ := strconv.Atoi(b["lives"])
	start := gridState{health: max(1, lives)}
	raw := b["map"]
	for y, row := range strings.Split(raw, "/") {
		for x := range row {
			i := 12 + 11*y + x
			start.cells[i] = row[x]
			if row[x] == 'P' {
				start.player = i
				start.spawn = i
				start.cells[i] = '.'
			}
		}
	}
	towers := strings.ContainsAny(raw, gridArrows)
	objectives := 0
	if warn {
		for tile := range gridObjectives {
			if strings.IndexByte(raw, tile) >= 0 {
				objectives++
			}
		}
	}
	result := gridResult{true, map[string]bool{}, map[byte]string{}}
	queue := []gridVisit{{state: start, parent: -1}}
	seen := map[gridState]bool{start: true}
	dirs := strings.Fields("up right down left use")
	// BFS visits each state at the earliest turn. A later identical state has
	// no more moves available. Record events even on repeats and the final turn.
	for i := 0; i < len(queue); i++ {
		cur := queue[i]
		for d, delta := range gridSteps {
			if delta == 0 && !towers {
				continue
			}
			next := cur.state
			ev := next.step(delta, towers)
			if ev == "" {
				continue
			}
			result.found["move"] = true
			result.found[ev] = true
			if ev == "pad" {
				result.found["push"] = true
			}
			// A move budget can expire by cycling through repeated states.
			// Conservatively allow timeout after any legal move.
			if next.health == 0 || moves > 0 {
				result.found["fail"] = true
			}
			if ev == "goal" && len(result.bypass) < objectives {
				for tile := range gridObjectives {
					if result.bypass[tile] != "" || bytes.IndexByte(next.cells[:], tile) < 0 || (tile == 'O' && next.pad) {
						continue
					}
					path := make([]string, cur.depth+1)
					path[cur.depth] = dirs[d]
					for j := i; j > 0; j = queue[j].parent {
						path[queue[j].depth-1] = queue[j].direction
					}
					result.bypass[tile] = strings.Join(path, " ")
				}
			}
			if len(result.bypass) == objectives {
				done := true
				for event := range wanted {
					if !result.found[event] {
						done = false
						break
					}
				}
				if done {
					return result
				}
			}
			if next.health == 0 || moves > 0 && cur.depth+1 >= moves || seen[next] {
				continue
			}
			if len(queue) >= gridSearchLimit {
				result.complete = false
				return result
			}
			seen[next] = true
			queue = append(queue, gridVisit{next, i, cur.depth + 1, dirs[d]})
		}
	}
	return result
}
