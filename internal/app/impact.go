package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"image/color"
	"math"
	"sort"
	"strings"

	"github.com/nessalabs/nessa-video/internal/layout"
	"github.com/nessalabs/nessa-video/internal/render"
	"github.com/nessalabs/nessa-video/internal/stage"
)

const impactVersion = 1

type ImpactSnapshot struct {
	Version int          `json:"version"`
	FPS     int          `json:"fps"`
	Shots   []ImpactShot `json:"shots"`
}

type ImpactShot struct {
	Name      string  `json:"name"`
	Start     float64 `json:"start_s"`
	Duration  float64 `json:"duration_s"`
	First     int     `json:"first_frame"` // -1 when no encoded frame belongs to this shot
	Frames    int     `json:"frames"`
	World     string  `json:"world,omitempty"`
	Display   string  `json:"display"`
	Narration string  `json:"narration,omitempty"`
}

// Impact hashes each resolved world once. For 2D, read the same drawing commands
// the encoder consumes on each frame, including transitions from earlier shots.
func (r CheckReport) Impact(measure layout.Measurer) (ImpactSnapshot, error) {
	var snapshot ImpactSnapshot
	if !r.OK || r.plan == nil || len(r.plan.Scenes) == 0 {
		return snapshot, fmt.Errorf("impact needs a valid Reel script with at least one scene")
	}
	v := r.video
	snapshot = ImpactSnapshot{Version: impactVersion, FPS: v.FPS}
	st := stage.Stage{Tokens: v.Tokens, Measure: measure, W: v.Width, H: v.Height}
	lays := st.Layouts(r.plan)
	n := frameCount(r.plan.Total, v.FPS)
	frame := 0
	for _, sp := range r.plan.Scenes {
		world, err := sp.Scene.World.InputDigest()
		if err != nil {
			return snapshot, err
		}
		shot := ImpactShot{Name: sp.Scene.Name, Start: sp.Start, Duration: sp.Dur, First: -1, World: world}
		display := sha256.New()
		enc := json.NewEncoder(display)
		end := firstFrameAt(n, v.FPS, sp.Start+sp.Dur)
		for frame < end {
			t := float64(frame) / float64(v.FPS)
			if shot.First < 0 {
				shot.First = frame
			}
			list := st.Frame(sp.Scene, lays[sp.Scene], sp.At(math.Max(0, t-sp.Start)))
			// 3D pixels cover the stage background; its overlays still draw on top.
			bg := list.BG
			if list.World != nil {
				bg = color.NRGBA{}
			}
			input := struct {
				W, H int
				BG   color.NRGBA
				Ops  []render.Op
			}{list.W, list.H, bg, list.Ops}
			if err := enc.Encode(input); err != nil {
				return snapshot, err
			}
			shot.Frames++
			frame++
		}
		shot.Display = hashString(display)
		if v.Voice != nil {
			h := sha256.New()
			lines := json.NewEncoder(h)
			spoken := false
			for i, step := range sp.Scene.Steps {
				if step.Verb != "say" || strings.TrimSpace(step.Spoken()) == "" {
					continue
				}
				if !spoken {
					if err := lines.Encode(v.Voice); err != nil {
						return snapshot, err
					}
					spoken = true
				}
				timing := sp.Timeline()[i]
				line := struct {
					Text            string
					Start, Duration float64
				}{step.Spoken(), timing.Start, timing.Dur}
				if err := lines.Encode(line); err != nil {
					return snapshot, err
				}
			}
			if spoken {
				shot.Narration = hashString(h)
			}
		}
		snapshot.Shots = append(snapshot.Shots, shot)
	}
	return snapshot, nil
}

func hashString(h hash.Hash) string { return hex.EncodeToString(h.Sum(nil)) }

// Match the encoder's half-open shot interval using the frame's actual sample
// time. Ceil(seconds*fps) can round a fractional boundary onto the wrong frame.
func firstFrameAt(n, fps int, seconds float64) int {
	return sort.Search(n, func(i int) bool { return float64(i)/float64(fps) >= seconds })
}

func (s ImpactSnapshot) Validate() error {
	if s.Version != impactVersion {
		return fmt.Errorf("unsupported impact snapshot version %d; save a new baseline", s.Version)
	}
	if s.FPS <= 0 || len(s.Shots) == 0 {
		return fmt.Errorf("invalid impact snapshot: missing fps or shots")
	}
	total := 0.0
	for _, shot := range s.Shots {
		if shot.Start != total || !(shot.Duration > 0) || math.IsInf(shot.Duration, 0) {
			return fmt.Errorf("invalid impact timing for shot %q: expected start %gs and a finite positive duration", shot.Name, total)
		}
		total += shot.Duration
	}
	if total*float64(s.FPS)+.5 >= float64(math.MaxInt) {
		return fmt.Errorf("invalid impact snapshot: timeline exceeds the supported frame range")
	}
	n, next := frameCount(total, s.FPS), 0
	for _, shot := range s.Shots {
		end := firstFrameAt(n, s.FPS, shot.Start+shot.Duration)
		first := next
		if end == next {
			first = -1
		}
		if shot.First != first || shot.Frames != end-next {
			return fmt.Errorf("invalid impact frame range for shot %q: expected first_frame %d and %d frames", shot.Name, first, end-next)
		}
		next = end
		for _, digest := range []string{shot.Display, shot.World, shot.Narration} {
			if digest == "" {
				continue
			}
			if b, err := hex.DecodeString(digest); err != nil || len(b) != sha256.Size {
				return fmt.Errorf("invalid impact digest for shot %q", shot.Name)
			}
		}
		if shot.Display == "" {
			return fmt.Errorf("missing display digest for shot %q", shot.Name)
		}
	}
	return nil
}

type ShotChange struct {
	Shot       string   `json:"shot"`
	Occurrence int      `json:"occurrence"`
	Status     string   `json:"status"`
	Reasons    []string `json:"reasons,omitempty"`
	Timeline   string   `json:"timeline"`
	Frame      *int     `json:"first_frame,omitempty"`
	Seconds    *float64 `json:"first_frame_s,omitempty"`
}
type ImpactDiff struct {
	Changes   []ShotChange `json:"changes"`
	Unchanged int          `json:"unchanged_shots"`
}

type shotKey struct {
	name       string
	occurrence int
}

func shotKeys(shots []ImpactShot) []shotKey {
	count := map[string]int{}
	keys := make([]shotKey, len(shots))
	for i, s := range shots {
		count[s.Name]++
		keys[i] = shotKey{s.Name, count[s.Name]}
	}
	return keys
}
func changeFor(s ImpactShot, k shotKey, status, timeline string, fps int) ShotChange {
	c := ShotChange{Shot: s.Name, Occurrence: k.occurrence, Status: status, Timeline: timeline}
	if s.Frames > 0 {
		t := float64(s.First) / float64(fps)
		c.Frame = &s.First
		c.Seconds = &t
	}
	return c
}

func (s ImpactSnapshot) Since(old ImpactSnapshot) ImpactDiff {
	result := ImpactDiff{Changes: []ShotChange{}}
	prev := map[shotKey]ImpactShot{}
	oldKeys := shotKeys(old.Shots)
	for i, k := range oldKeys {
		prev[k] = old.Shots[i]
	}
	for i, k := range shotKeys(s.Shots) {
		shot := s.Shots[i]
		before, found := prev[k]
		c := changeFor(shot, k, "added", "current", s.FPS)
		if found {
			delete(prev, k)
			c.Status = "modified"
			if old.FPS != s.FPS || before.Start != shot.Start || before.Duration != shot.Duration || before.First != shot.First || before.Frames != shot.Frames {
				c.Reasons = append(c.Reasons, "timing")
			}
			if before.World != shot.World {
				c.Reasons = append(c.Reasons, "3d")
			}
			if before.Display != shot.Display {
				c.Reasons = append(c.Reasons, "display")
			}
			if before.Narration != shot.Narration {
				c.Reasons = append(c.Reasons, "narration")
			}
			if len(c.Reasons) == 0 {
				result.Unchanged++
				continue
			}
		}
		result.Changes = append(result.Changes, c)
	}
	for i, k := range oldKeys {
		if _, removed := prev[k]; removed {
			result.Changes = append(result.Changes, changeFor(old.Shots[i], k, "removed", "baseline", old.FPS))
		}
	}
	return result
}
