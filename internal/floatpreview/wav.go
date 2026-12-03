package floatpreview

import (
	"encoding/binary"
	"errors"
	"math"

	"github.com/nessalabs/nessa-video/internal/voice"
)

// encodeWAV wraps the mixed mono narration as standard little-endian PCM.
func encodeWAV(pcm []int16) ([]byte, error) {
	const header = 44
	if uint64(len(pcm)) > (math.MaxUint32-36)/2 || len(pcm) > (math.MaxInt-header)/2 {
		return nil, errors.New("narration exceeds the WAV size limit")
	}
	wav := make([]byte, header+2*len(pcm))
	le := binary.LittleEndian
	copy(wav, "RIFF")
	le.PutUint32(wav[4:], uint32(len(wav)-8))
	copy(wav[8:], "WAVEfmt ")
	le.PutUint32(wav[16:], 16) // PCM format chunk size
	le.PutUint16(wav[20:], 1)  // PCM format
	le.PutUint16(wav[22:], 1)  // mono
	le.PutUint32(wav[24:], voice.Rate)
	le.PutUint32(wav[28:], voice.Rate*2)
	le.PutUint16(wav[32:], 2)  // bytes per sample frame
	le.PutUint16(wav[34:], 16) // bits per sample
	copy(wav[36:], "data")
	le.PutUint32(wav[40:], uint32(len(wav)-header))
	for i, sample := range pcm {
		le.PutUint16(wav[header+i*2:], uint16(sample))
	}
	return wav, nil
}
