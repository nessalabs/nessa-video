package app

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"

	"github.com/nessalabs/nessa-video/internal/voice"
	"golang.org/x/image/riff"
)

// Soundtrack holds signed 16-bit PCM interleaved in the WAV's channel order.
type Soundtrack struct {
	Rate, Channels int
	samples        []int16
}

func ReadSoundtrack(path string) (*Soundtrack, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	track, err := readWAV(file)
	if err != nil {
		return nil, fmt.Errorf("soundtrack %s: %w", path, err)
	}
	return track, nil
}

func readWAV(src io.Reader) (*Soundtrack, error) {
	form, chunks, err := riff.NewReader(src)
	if err != nil {
		return nil, err
	}
	if string(form[:]) != "WAVE" {
		return nil, errors.New("expected a RIFF/WAVE file")
	}
	var t Soundtrack
	var foundData bool
	for {
		id, _, chunk, err := chunks.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch string(id[:]) {
		case "fmt ":
			if t.Channels != 0 {
				return nil, errors.New("duplicate WAV format")
			}
			var header [16]byte
			if _, err := io.ReadFull(chunk, header[:]); err != nil {
				return nil, fmt.Errorf("reading WAV format: %w", err)
			}
			le := binary.LittleEndian
			format := le.Uint16(header[:])
			t.Channels = int(le.Uint16(header[2:]))
			t.Rate = int(le.Uint32(header[4:]))
			if format == 0xfffe {
				// WAVEFORMATEXTENSIBLE with the integer PCM subtype and 16 valid bits.
				var ext [24]byte
				pcmID := []byte{1, 0, 0, 0, 0, 0, 0x10, 0, 0x80, 0, 0, 0xaa, 0, 0x38, 0x9b, 0x71}
				if _, err := io.ReadFull(chunk, ext[:]); err == nil && le.Uint16(ext[:]) >= 22 &&
					le.Uint16(ext[2:]) == 16 && bytes.Equal(ext[8:], pcmID) {
					format = 1
				}
			}
			if format != 1 || le.Uint16(header[14:]) != 16 || (t.Channels != 1 && t.Channels != 2) {
				return nil, errors.New("use a mono or stereo 16-bit PCM WAV")
			}
			if t.Rate <= 0 || int(le.Uint16(header[12:])) != 2*t.Channels {
				return nil, errors.New("invalid WAV sample rate or block alignment")
			}
		case "data":
			if t.Channels == 0 || foundData {
				return nil, errors.New("expected one WAV data chunk following the format")
			}
			data, err := io.ReadAll(chunk)
			if err != nil {
				return nil, err
			}
			if len(data)%(2*t.Channels) != 0 {
				return nil, errors.New("partial PCM frame in WAV data")
			}
			t.samples = make([]int16, len(data)/2)
			for i := range t.samples {
				t.samples[i] = int16(binary.LittleEndian.Uint16(data[2*i:]))
			}
			foundData = true
		}
	}
	if !foundData {
		return nil, errors.New("missing WAV data")
	}
	return &t, nil
}

// Mix fits the score to the movie duration and centers the mono narration
// in both stereo channels. The returned PCM uses the score's sample rate.
func (t *Soundtrack) Mix(narration []int16, duration float64) []int16 {
	frames := int(math.Round(duration * float64(t.Rate)))
	if frames <= 0 {
		return nil
	}
	out := make([]int16, frames*t.Channels)
	copy(out, t.samples)
	for i := 0; i < frames; i++ {
		pos := int64(i) * voice.Rate
		index := int(pos / int64(t.Rate))
		if index >= len(narration) {
			break
		}
		value := int(narration[index])
		if fraction := pos % int64(t.Rate); fraction != 0 && index+1 < len(narration) {
			value += int(fraction * int64(int(narration[index+1])-value) / int64(t.Rate))
		}
		for ch := range t.Channels {
			j := i*t.Channels + ch
			out[j] = int16(max(-32768, min(32767, int(out[j])+value)))
		}
	}
	return out
}
