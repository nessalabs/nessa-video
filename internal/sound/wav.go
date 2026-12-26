package sound

import (
	"encoding/binary"
	"errors"
)

const MaxFileBytes = 32 << 20

type Clip struct {
	pcm            []byte
	rate, channels int
}

func DecodeWAV(data []byte) (Clip, error) {
	var c Clip
	if len(data) > MaxFileBytes {
		return Clip{}, errors.New("WAV exceeds 32 MiB")
	}
	le := binary.LittleEndian
	if len(data) < 12 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" || le.Uint32(data[4:]) != uint32(len(data)-8) {
		return Clip{}, errors.New("invalid WAV header or file length")
	}
	for b := data[12:]; len(b) > 0; {
		if len(b) < 8 {
			return Clip{}, errors.New("truncated WAV chunk header")
		}
		n := le.Uint32(b[4:])
		if uint64(n)+uint64(n&1) > uint64(len(b)-8) {
			return Clip{}, errors.New("truncated WAV chunk")
		}
		payload := b[8 : 8+n]
		switch string(b[:4]) {
		case "fmt ":
			if c.rate != 0 || n < 16 || le.Uint16(payload) != 1 || le.Uint16(payload[14:]) != 16 {
				return Clip{}, errors.New("expected one 16-bit PCM WAV format")
			}
			c.channels = int(le.Uint16(payload[2:]))
			c.rate = int(le.Uint32(payload[4:]))
			if c.channels < 1 || c.channels > 2 || c.rate < 8000 || c.rate > 96000 {
				return Clip{}, errors.New("use mono or stereo PCM WAV at 8000–96000 Hz")
			}
			if int(le.Uint16(payload[12:])) != 2*c.channels || int(le.Uint32(payload[8:])) != 2*c.channels*c.rate {
				return Clip{}, errors.New("inconsistent WAV sample stride or byte rate")
			}
		case "data":
			if c.pcm != nil || n == 0 {
				return Clip{}, errors.New("expected one nonempty WAV data chunk")
			}
			c.pcm = payload
		}
		b = b[8+n+(n&1):]
	}
	if c.pcm == nil || c.rate == 0 || len(c.pcm)%(2*c.channels) != 0 {
		return Clip{}, errors.New("incomplete WAV format or samples")
	}
	return c, nil
}

func (c Clip) sample(frame int) float64 {
	b := c.pcm[frame*2*c.channels:]
	v := float64(int16(binary.LittleEndian.Uint16(b)))
	if c.channels == 1 {
		return v
	}
	return (v + float64(int16(binary.LittleEndian.Uint16(b[2:])))) / 2
}
