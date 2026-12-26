package sound

import (
	"context"
	"math"
)

type Envelope struct {
	Gain            float64
	FadeIn, FadeOut int
	Loop            bool
}

func (c Clip) Mix(ctx context.Context, dst []int32, rate int, env Envelope) error {
	frames := len(c.pcm) / (2 * c.channels)
	period := int64(frames) * int64(rate)
	if !env.Loop {
		dst = dst[:min(int64(len(dst)), (period+int64(c.rate)-1)/int64(c.rate))]
	}
	var cursor int64
	for i := range dst {
		if i%4096 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		j := int(cursor / int64(rate))
		fraction := float64(cursor%int64(rate)) / float64(rate)
		next := j + 1
		if next == frames {
			if env.Loop {
				next = 0
			} else {
				next = j
			}
		}
		sample := c.sample(j)*(1-fraction) + c.sample(next)*fraction
		gain := env.Gain
		if i < env.FadeIn {
			gain *= float64(i) / float64(env.FadeIn)
		}
		if left := len(dst) - 1 - i; left < env.FadeOut {
			gain *= float64(left) / float64(env.FadeOut)
		}
		dst[i] += int32(math.Round(sample * gain))
		cursor = (cursor + int64(c.rate)) % period
	}
	return nil
}
