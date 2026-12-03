// Package floatpreview prepares scene-local 3D rendering and timed narration
// for a player that composites the model over the desktop.
package floatpreview

import (
	"context"
	"errors"
	"image"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/nessalabs/nessa-video/internal/app"
	"github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/motion"
	"github.com/nessalabs/nessa-video/internal/voice"
	"github.com/nessalabs/nessa-video/scene3d"
)

type Options struct {
	Mute     bool
	NewVoice func(*composition.VoiceSpec) (voice.Voice, error)
	Log      func(string)
}

type Preview struct {
	Title    string
	FPS      int
	Duration float64
	AudioWAV []byte // mixed mono PCM WAV, empty for silent playback

	plan     *motion.Plan
	renderer scene3d.Renderer
}

// Open resolves the entry file and its imports, then prepares the same narration
// cues that a movie export uses.
func Open(ctx context.Context, entry string, opt Options) (*Preview, error) {
	src, err := os.ReadFile(entry)
	if err != nil {
		return nil, err
	}
	report := app.CheckIn(string(src), filepath.Dir(entry))
	if !report.OK {
		return nil, errors.New(strings.TrimSpace(report.FormatText(entry)))
	}
	plan, pcm, err := report.WorldPlayback(ctx, opt.Mute, opt.NewVoice, opt.Log)
	if err != nil {
		return nil, err
	}
	p := &Preview{Title: report.Title, FPS: report.FPS, Duration: plan.Total, plan: plan}
	p.renderer.TransparentBackground = true
	if len(pcm) > 0 {
		p.AudioWAV, err = encodeWAV(pcm)
		if err != nil {
			return nil, err
		}
	}
	return p, nil
}

// Draw renders only the current scene's 3D layer. Seconds are relative to the
// start of the video, yaw and pitch are in degrees, and zoom=1 is the authored
// distance. Each preview can be drawn by one goroutine at a time.
func (p *Preview) Draw(dst *image.RGBA, seconds, yaw, pitch, zoom float64) error {
	if dst == nil || seconds < 0 || zoom <= 0 || !finite(seconds) || !finite(yaw) || !finite(pitch) || !finite(zoom) {
		return errors.New("playback needs an RGBA image, a nonnegative time, finite angles and a positive zoom")
	}
	scene, local := p.plan.At(seconds)
	if scene.Scene.World == nil {
		draw.Draw(dst, dst.Bounds(), image.Transparent, image.Point{}, draw.Src)
		return nil
	}
	world := *scene.Scene.World
	world.Camera = world.Camera.OrbitView(yaw, pitch, zoom)
	return p.renderer.Draw(dst, &world, local)
}

func finite(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) }
