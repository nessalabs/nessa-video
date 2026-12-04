//go:build cgo

// Package aac encodes audio to AAC-LC for the MP4 audio track, using
// the VisualOn encoder compiled into the binary.
package aac

import (
	"bytes"
	"errors"
	"sync"

	vo "github.com/gen2brain/aac-go"

	"github.com/nessalabs/nessa-video/internal/encode"
)

var mu sync.Mutex // the VisualOn encoder keeps global state

// The VisualOn MDCT delay buffer (BLOCK_SWITCHING_OFFSET) delays the stream
// by 1,600 samples per channel. Flush that delay and tell the muxer where
// the original PCM starts for sample-aligned playback.
const primingSamples = 1600

// Encode turns mono 16-bit PCM into raw AAC frames of 1024 samples each.
func Encode(pcm []int16, rate int) (*encode.Audio, error) {
	return EncodeChannels(pcm, rate, 1)
}

// EncodeChannels encodes interleaved mono or stereo samples.
func EncodeChannels(pcm []int16, rate, channels int) (*encode.Audio, error) {
	idx, ok := rateIndex[rate]
	if !ok {
		return nil, errors.New("aac: unsupported sample rate")
	}
	if (channels != 1 && channels != 2) || len(pcm)%channels != 0 {
		return nil, errors.New("aac: expected complete mono or stereo PCM frames")
	}
	mu.Lock()
	defer mu.Unlock()
	samples := len(pcm) / channels
	blocks := (samples + primingSamples + 1023) / 1024
	var in bytes.Buffer
	in.Grow(blocks * 1024 * channels * 2)
	for _, s := range pcm {
		in.WriteByte(byte(s))
		in.WriteByte(byte(uint16(s) >> 8))
	}
	in.Write(make([]byte, (blocks*1024*channels-len(pcm))*2))
	var out bytes.Buffer
	enc, err := vo.NewEncoder(&out, &vo.Options{SampleRate: rate, NumChannels: channels, BitRate: 96000 * channels})
	if err != nil {
		return nil, err
	}
	if err := enc.Encode(&in); err != nil {
		enc.Close()
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	frames, err := splitADTS(out.Bytes())
	if err != nil {
		return nil, err
	}
	// AudioSpecificConfig contains the AAC-LC object type, rate index and channel configuration.
	asc := []byte{byte(2<<3 | idx>>1), byte((idx&1)<<7 | channels<<3)}
	return &encode.Audio{Rate: rate, Channels: channels, Config: asc, Frames: frames, SamplesPerFrame: 1024,
		PrimingSamples: primingSamples, Samples: samples}, nil
}

// splitADTS strips ADTS headers and returns the raw frames.
func splitADTS(b []byte) ([][]byte, error) {
	var frames [][]byte
	for len(b) >= 7 {
		if b[0] != 0xFF || b[1]&0xF0 != 0xF0 {
			return nil, errors.New("aac: lost ADTS sync")
		}
		protAbsent := b[1]&1 == 1
		size := int(b[3]&3)<<11 | int(b[4])<<3 | int(b[5])>>5
		head := 7
		if !protAbsent {
			head = 9
		}
		if size < head || size > len(b) {
			return nil, errors.New("aac: bad ADTS frame length")
		}
		frames = append(frames, append([]byte(nil), b[head:size]...))
		b = b[size:]
	}
	return frames, nil
}
