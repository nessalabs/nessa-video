package app

import (
	"bytes"
	"encoding/binary"
	"slices"
	"testing"
)

func stereoWAV(samples []int16) []byte {
	var data bytes.Buffer
	data.WriteString("WAVEJUNK")
	binary.Write(&data, binary.LittleEndian, uint32(1))
	data.Write([]byte{'X', 0}) // RIFF pads an odd-sized metadata chunk.
	data.WriteString("fmt ")
	binary.Write(&data, binary.LittleEndian, []uint32{16})
	binary.Write(&data, binary.LittleEndian, []uint16{1, 2})
	binary.Write(&data, binary.LittleEndian, []uint32{48000, 192000})
	binary.Write(&data, binary.LittleEndian, []uint16{4, 16})
	data.WriteString("data")
	binary.Write(&data, binary.LittleEndian, uint32(2*len(samples)))
	binary.Write(&data, binary.LittleEndian, samples)
	var file bytes.Buffer
	file.WriteString("RIFF")
	binary.Write(&file, binary.LittleEndian, uint32(data.Len()))
	file.Write(data.Bytes())
	return file.Bytes()
}

func TestSoundtrackStereoDurationAndNarration(t *testing.T) {
	wav := stereoWAV([]int16{9, 6, 8, 5})
	track, err := readWAV(bytes.NewReader(wav))
	if err != nil {
		t.Fatal(err)
	}
	if track.Rate != 48000 || track.Channels != 2 {
		t.Fatalf("unexpected WAV format: %v", track)
	}
	for _, tc := range []struct {
		speech []int16
		frames int
		want   []int16
	}{
		{nil, 1, []int16{9, 6}},
		{nil, 3, []int16{9, 6, 8, 5, 0, 0}},
		{[]int16{10, 20}, 5, []int16{19, 16, 23, 20, 20, 20, 20, 20, 0, 0}},
		{[]int16{32767}, 1, []int16{32767, 32767}},
	} {
		if got := track.Mix(tc.speech, float64(tc.frames)/float64(track.Rate)); !slices.Equal(got, tc.want) {
			t.Fatalf("mixed %v, want %v", got, tc.want)
		}
	}
	for _, damaged := range [][]byte{wav[:11], wav[:len(wav)-2], stereoWAV([]int16{1, 2, 3})} {
		if _, err := readWAV(bytes.NewReader(damaged)); err == nil {
			t.Fatal("accepted truncated WAV or incomplete stereo frame")
		}
	}
}
