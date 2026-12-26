//go:build cgo

package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/encode"
	"github.com/nessalabs/nessa-video/internal/encode/aac"
	"github.com/nessalabs/nessa-video/internal/encode/x264"
	"github.com/nessalabs/nessa-video/internal/render/canvas"
	"github.com/nessalabs/nessa-video/internal/sound"
	"github.com/nessalabs/nessa-video/internal/voice"
)

func soundVideo(t *testing.T) Videos {
	t.Helper()
	cv, err := canvas.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cv.Close)
	return Videos{Raster: cv, Measure: cv, Dir: t.TempDir(), Workers: 2,
		NewEncoder:  func(w io.Writer, o encode.Options) (encode.Encoder, error) { return x264.New(w, o) },
		EncodeAudio: aac.Encode, NewVoice: func(*c.VoiceSpec) (voice.Voice, error) { return tone{}, nil }}
}

func writeClip(t *testing.T, name string, samples []int16) {
	t.Helper()
	var b bytes.Buffer
	b.WriteString("RIFF")
	for _, v := range []any{uint32(36 + len(samples)*2), []byte("WAVEfmt "), uint32(16), uint16(1), uint16(1), uint32(24000), uint32(48000), uint16(2), uint16(16), []byte("data"), uint32(2 * len(samples)), samples} {
		if err := binary.Write(&b, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(name, b.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestSoundExportWithSpeechAndLoop(t *testing.T) {
	vs := soundVideo(t)
	impulse := make([]int16, 96)
	for i := range impulse {
		impulse[i] = int16(24000 * math.Sin(2*math.Pi*3000*float64(i)/24000))
	}
	writeClip(t, filepath.Join(vs.Dir, "click.wav"), impulse)
	bed := make([]int16, 2400)
	for i := range bed {
		bed[i] = int16(5000 * math.Sin(2*math.Pi*220*float64(i)/24000))
	}
	writeClip(t, filepath.Join(vs.Dir, "bed.wav"), bed)
	src := `video "effects"
  size 320x180 fps 24
  voice silent
scene before 2s
  box #api
  say "hello" at=0s
  pulse #api at=500ms mark-start=arrival
  sound "click.wav" at=@arrival
  sound "bed.wav" at=1500ms loop=true across=true for=1s gain=0.5 fade-out=20ms
scene after 1s
  pulse #api
`
	var out bytes.Buffer
	stats, rep, err := vs.Render(src, &out, nil)
	if err != nil || stats.Frames != 72 || stats.Spoken != 1 {
		t.Fatalf("%v %v %s", err, stats, rep.FormatText("test"))
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg unavailable")
	}
	cmd := exec.Command("ffmpeg", "-v", "error", "-i", "pipe:0", "-f", "s16le", "pipe:1")
	cmd.Stdin = &out
	data, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	samples := make([]int16, len(data)/2)
	if err := binary.Read(bytes.NewReader(data), binary.LittleEndian, samples); err != nil {
		t.Fatal(err)
	}
	if math.Abs(float64(len(samples)-72000)) > 2048 {
		t.Fatal(len(samples))
	}
	peak := func(start, end int) (int, int) {
		maxVal, at := 0, 0
		for i := start; i < end; i++ {
			v := int(math.Abs(float64(samples[i])))
			if v > maxVal {
				maxVal, at = v, i
			}
		}
		return maxVal, at
	}
	if v, i := peak(0, 30000); v < 14000 || i < 12000-2048 || i > 12000+2048 {
		t.Errorf("click peak %d at %d", v, i)
	}
	for _, tc := range []struct{ from, to, lo, hi int }{
		{5000, 9000, 4500, 11000}, {40000, 45000, 1200, 3500}, {51500, 57000, 1200, 3500}, {66000, 69000, 0, 100},
	} {
		if v, _ := peak(tc.from, tc.to); v < tc.lo || v > tc.hi {
			t.Errorf("window %v peak %d", tc, v)
		}
	}
}

func TestSoundExportFailuresAndMute(t *testing.T) {
	vs := soundVideo(t)
	src := "video \"sound\"\n  size 320x180 fps 24\nscene a 1s\n  box #a\n  sound \"fx.wav\"\n"
	file := filepath.Join(vs.Dir, "fx.wav")
	for _, kind := range []string{"missing", "corrupt", "oversize"} {
		if kind == "corrupt" {
			if err := os.WriteFile(file, []byte("bad"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if kind == "oversize" {
			if err := os.Truncate(file, sound.MaxFileBytes+1); err != nil {
				t.Fatal(err)
			}
		}
		var buf bytes.Buffer
		_, _, err := vs.Render(src, &buf, nil)
		if err == nil || !strings.Contains(err.Error(), "fx.wav") || buf.Len() != 0 {
			t.Fatal(kind, err, buf.Len())
		}
	}
	vs.Mute = true
	vs.EncodeAudio = nil
	if _, _, err := vs.Render(src, io.Discard, nil); err != nil {
		t.Fatal(err)
	}
	vs.Mute = false
	vs.EncodeAudio = aac.Encode
	writeClip(t, file, []int16{12345})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	_, _, err := vs.RenderContext(ctx, src, io.Discard, func(done, total int) { cancel() })
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
