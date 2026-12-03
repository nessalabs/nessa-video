// Package floatview displays an animated, transparent 3D scene over the desktop.
package floatview

import (
	"image"
	"time"
)

type Options struct {
	Title    string
	Duration float64 // Length of the authored timeline, in seconds.
	FPS      int
	AudioWAV []byte        // Optional WAV mixed against the same timeline.
	Timeout  time.Duration // Additional wall-clock limit, including time spent paused.
}

// Draw fills dst with premultiplied RGBA. Pixels outside the model should be
// transparent. The backing memory is valid only during this call. Yaw and
// pitch are offsets in degrees and zoom starts at 1.
type Draw func(dst *image.RGBA, seconds, yaw, pitch, zoom float64) error
