package app

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/nessalabs/nessa-video/internal/cycles"
	"github.com/nessalabs/nessa-video/internal/motion"
)

// Sample the same global frame grid as the encoder. A scene can start between
// frames or contain no output frames at all, particularly in narrated videos.
func renderWorlds(ctx context.Context, dir string, plan *motion.Plan, w, h, fps, count int, opt cycles.Options, log func(string)) ([]string, error) {
	paths := make([]string, count)
	for start := 0; start < count; {
		sp, local := plan.At(float64(start) / float64(fps))
		times := []float64{local}
		end := start + 1
		for ; end < count; end++ {
			next, t := plan.At(float64(end) / float64(fps))
			if next != sp {
				break
			}
			times = append(times, t)
		}
		if world := sp.Scene.World; world != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			film, err := world.Film(sp.Scene.Name, w, h, fps, times)
			if err != nil {
				return nil, fmt.Errorf("Cycles scene %q: %w", sp.Scene.Name, err)
			}
			output := filepath.Join(dir, fmt.Sprintf("scene-%d", start))
			if err := os.Mkdir(output, 0700); err != nil {
				return nil, err
			}
			if log != nil {
				log(fmt.Sprintf("Cycles: rendering scene %q (%d frames)", sp.Scene.Name, len(times)))
			}
			if err := cycles.Render(ctx, output, film, opt); err != nil {
				return nil, fmt.Errorf("Cycles scene %q: %w", sp.Scene.Name, err)
			}
			for index := range times {
				paths[start+index] = cycles.FramePath(output, index)
			}
		}
		start = end
	}
	return paths, nil
}

func readWorldFrame(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	frame, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decoding Cycles frame %s: %w", filepath.Base(path), err)
	}
	return frame, nil
}
