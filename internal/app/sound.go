package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"

	"github.com/nessalabs/nessa-video/internal/motion"
	"github.com/nessalabs/nessa-video/internal/sound"
	"github.com/nessalabs/nessa-video/internal/voice"
)

type soundtrack map[string]sound.Clip

func loadSounds(ctx context.Context, dir string, p *motion.Plan) (soundtrack, error) {
	var root *os.Root
	remaining := int64(64 << 20)
	clips := soundtrack{}
	count := 0
	for _, sp := range p.Scenes {
		for _, cue := range sp.Sounds {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			count++
			if count > 4096 {
				return nil, errors.New("movie exceeds 4096 sound cues")
			}
			if _, ok := clips[cue.Path]; ok {
				continue
			}
			if root == nil {
				if dir == "" {
					return nil, errors.New("sound requires a project directory")
				}
				r, err := os.OpenRoot(dir)
				if err != nil {
					return nil, err
				}
				root = r
				defer root.Close()
			}
			clip, size, err := loadClip(root, cue.Path, remaining)
			if err != nil {
				return nil, fmt.Errorf("%s: sound %q: %w", cue.Pos, cue.Path, err)
			}
			remaining -= size
			clips[cue.Path] = clip
		}
	}
	return clips, nil
}

func loadClip(root *os.Root, path string, budget int64) (sound.Clip, int64, error) {
	info, err := root.Stat(path)
	if err != nil {
		return sound.Clip{}, 0, err
	}
	if !info.Mode().IsRegular() || info.Size() > min(budget, sound.MaxFileBytes) {
		return sound.Clip{}, 0, errors.New("expected a regular WAV file up to 32 MiB (64 MiB total)")
	}
	f, err := root.Open(path)
	if err != nil {
		return sound.Clip{}, 0, err
	}
	defer f.Close()
	data := make([]byte, info.Size())
	if _, err := io.ReadFull(f, data); err != nil {
		return sound.Clip{}, 0, err
	}
	clip, err := sound.DecodeWAV(data)
	return clip, info.Size(), err
}

func (clips soundtrack) mix(ctx context.Context, p *motion.Plan, speech map[[2]int]voice.Spoken) ([]int16, error) {
	if len(clips) == 0 {
		return mixNarration(p, speech), nil
	}
	if p.Total > 1800 {
		return nil, errors.New("sound mix exceeds 30 minutes")
	}
	mix := narrationTrack(p, speech)
	index := func(t float64) int { return int(math.Round(max(0, min(t, p.Total)) * voice.Rate)) }
	for _, sp := range p.Scenes {
		for _, cue := range sp.Sounds {
			start := sp.Start + cue.Start
			end := sp.Start + sp.Dur
			if cue.Across {
				end = p.Total
			}
			if cue.Duration > 0 {
				end = min(end, start+cue.Duration)
			}
			env := sound.Envelope{Gain: cue.Gain, Loop: cue.Loop, FadeIn: int(math.Round(cue.FadeIn * voice.Rate)), FadeOut: int(math.Round(cue.FadeOut * voice.Rate))}
			if err := clips[cue.Path].Mix(ctx, mix[index(start):index(end)], voice.Rate, env); err != nil {
				return nil, err
			}
		}
	}
	var peak int32
	for _, s := range mix {
		peak = max(peak, s, -s)
	}
	if peak > 29204 {
		for i, s := range mix {
			mix[i] = int32(int64(s) * 29204 / int64(peak))
		}
	}
	return quantize(mix), nil
}
