package movie

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"math"
)

const (
	FPS       = 24
	MaxFrames = 15 * FPS
	MaxBytes  = 96 << 20
)

type Clip struct {
	frames [][]byte
	First  image.Image
}

func (c *Clip) Count() int { return len(c.frames) }

func Decode(data []byte) (*Clip, error) {
	if len(data) == 0 || len(data) > MaxBytes {
		return nil, errors.New("expected a nonempty Motion JPEG clip up to 96 MiB")
	}
	c := new(Clip)
	for len(data) > 0 {
		if len(c.frames) >= MaxFrames {
			return nil, errors.New("movie exceeds 15 seconds at 24 fps")
		}
		end := bytes.Index(data, []byte{0xff, 0xd9})
		if end < 0 {
			return nil, errors.New("truncated movie frame")
		}
		frame := data[:end+2]
		data = data[end+2:]
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(frame))
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || max(cfg.Width, cfg.Height) > 1280 || cfg.Width*cfg.Height > 1280*720 {
			return nil, fmt.Errorf("invalid or oversized movie frame %d", len(c.frames))
		}
		img, err := jpeg.Decode(bytes.NewReader(frame))
		if err != nil {
			return nil, fmt.Errorf("frame %d: %w", len(c.frames), err)
		}
		if c.First == nil {
			c.First = img
		} else if img.Bounds() != c.First.Bounds() {
			return nil, errors.New("movie frame dimensions changed")
		}
		c.frames = append(c.frames, frame)
	}
	return c, nil
}

func (c *Clip) At(seconds float64, loop bool) image.Image {
	if seconds < 0 {
		return nil
	}
	index := int(math.Floor(seconds*FPS + 1e-9))
	if loop {
		index %= len(c.frames)
	} else {
		index = min(index, len(c.frames)-1)
	}
	if index == 0 {
		return c.First
	}
	frame, _ := jpeg.Decode(bytes.NewReader(c.frames[index]))
	return frame
}
