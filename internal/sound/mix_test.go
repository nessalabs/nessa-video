package sound

import (
	"context"
	"encoding/binary"
	"errors"
	"slices"
	"testing"
)

func TestStereoLoopResamplingAndFades(t *testing.T) {
	c := Clip{pcm: make([]byte, 8), rate: 12000, channels: 2}
	binary.LittleEndian.PutUint16(c.pcm, 400)
	binary.LittleEndian.PutUint16(c.pcm[4:], 1200)
	for _, tc := range []struct {
		env  Envelope
		want []int32
	}{
		{Envelope{Gain: 1}, []int32{200, 400, 600, 600, 0, 0, 0, 0}},
		{Envelope{Gain: .5, Loop: true, FadeIn: 2, FadeOut: 2}, []int32{0, 100, 300, 200, 100, 200, 150, 0}},
	} {
		dst := make([]int32, len(tc.want))
		if err := c.Mix(t.Context(), dst, 24000, tc.env); err != nil || !slices.Equal(dst, tc.want) {
			t.Fatal(err, dst)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := c.Mix(ctx, make([]int32, 4), 24000, Envelope{Gain: 1}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func FuzzDecodeWAV(f *testing.F) {
	f.Add([]byte("RIFF\x0c\x00\x00\x00WAVEdata\xff\xff\xff\xff"))
	f.Fuzz(func(t *testing.T, b []byte) {
		c, err := DecodeWAV(b)
		if err == nil {
			if err := c.Mix(t.Context(), make([]int32, 16), 24000, Envelope{Gain: 1}); err != nil {
				t.Fatal(err)
			}
		}
	})
}
