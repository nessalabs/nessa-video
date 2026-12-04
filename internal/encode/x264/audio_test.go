//go:build cgo

package x264

import (
	"bytes"
	"encoding/binary"
	"os/exec"
	"testing"

	"github.com/nessalabs/nessa-video/internal/encode"
	"github.com/nessalabs/nessa-video/internal/encode/aac"
)

func TestStereoTrackPresentsAuthoredSamples(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is needed to verify decoded sample positions")
	}
	const rate, channels, fps = 48000, 2, 24
	const samples = rate / fps // one frame lasts a fractional number of milliseconds
	pcm := make([]int16, samples*channels)
	peaks := [2]int{350, samples - 150} // second impulse is in the final partial AAC block
	for ch, where := range peaks {
		pcm[where*channels+ch] = 26000
	}
	audio, err := aac.EncodeChannels(pcm, rate, channels)
	if err != nil {
		t.Fatal(err)
	}
	var movie bytes.Buffer
	enc, err := New(&movie, encode.Options{Width: 32, Height: 32, FPS: fps})
	if err != nil {
		t.Fatal(err)
	}
	frame := encode.NewFrame(32, 32)
	defer encode.Release(frame)
	if err := enc.Write(frame); err != nil {
		t.Fatal(err)
	}
	enc.SetAudio(audio)
	if err := enc.Close(); err != nil {
		t.Fatal(err)
	}
	decoder := exec.CommandContext(t.Context(), "ffmpeg", "-v", "error", "-i", "pipe:0", "-map", "0:a:0", "-f", "s16le", "pipe:1")
	decoder.Stdin = &movie
	decoded, err := decoder.Output()
	if err != nil {
		t.Fatal(err)
	}
	if len(decoded) != 2*len(pcm) {
		t.Fatalf("decoded %d bytes of stereo PCM, want %d", len(decoded), 2*len(pcm))
	}
	for ch, want := range peaks {
		loudest, position := 0, -1
		for i := range samples {
			value := int(int16(binary.LittleEndian.Uint16(decoded[2*(channels*i+ch):])))
			if magnitude := max(value, -value); magnitude > loudest {
				loudest, position = magnitude, i
			}
		}
		if position != want {
			t.Fatalf("channel %d peaked at sample %d, want %d", ch, position, want)
		}
	}
}
