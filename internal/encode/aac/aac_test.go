//go:build cgo

package aac

import "testing"

func TestEncodeStereoKeepsPartialFinalBlock(t *testing.T) {
	const samples = 1025
	audio, err := EncodeChannels(make([]int16, samples*2), 48000, 2)
	if err != nil {
		t.Fatal(err)
	}
	if audio.Channels != 2 || audio.Config[1]>>3&15 != 2 ||
		audio.Samples != samples || audio.PrimingSamples != 1600 ||
		len(audio.Frames) != (samples+audio.PrimingSamples+1023)/1024 {
		t.Fatalf("invalid stereo framing, config %x, channels %d, priming %d, samples %d, frames %d",
			audio.Config, audio.Channels, audio.PrimingSamples, audio.Samples, len(audio.Frames))
	}
	if _, err := EncodeChannels([]int16{123}, 48000, 2); err == nil {
		t.Fatal("accepted a partial stereo frame")
	}
}
