package floatpreview

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/voice"
)

func writeEntry(t *testing.T, dir, name, source string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

type testVoice struct{}

func (testVoice) Key() string { return "test" }
func (testVoice) Speak(_ context.Context, text string) (voice.Spoken, error) {
	samples, level := 4*voice.Rate, int16(3500)
	if text == "closing" {
		samples, level = voice.Rate/4, -8000
	} else if text != "opening" {
		return voice.Spoken{}, errors.New("unexpected narration: " + text)
	}
	audio := make(voice.Speech, samples)
	for i := range audio {
		audio[i] = level
	}
	return voice.Spoken{Audio: audio}, nil
}

func TestPreviewUsesTheWholeSpokenTimeline(t *testing.T) {
	dir := t.TempDir()
	writeEntry(t, dir, "housing.reel", "part housing\n  box scale=2,0.5,1 color=#FFFFFF spin=0,30,0")
	entry := writeEntry(t, dir, "main.reel", `import housing from "./housing.reel"
video "How it moves"
  size 320x180 fps 24
  voice silent
scene first
  world style=clay
    camera eye=0,0,5
    use housing
  say "one" speak="opening" at=0.5s
scene interlude 1s
  clear
  p "Wait"
scene last 2s
  clear
  world style=clay
    camera eye=0,0,5
    use housing
  say "two" speak="closing" at=0.5s
`)
	var opened int
	opt := Options{NewVoice: func(*composition.VoiceSpec) (voice.Voice, error) { opened++; return testVoice{}, nil }}
	p, err := Open(context.Background(), entry, opt)
	if err != nil {
		t.Fatal(err)
	}
	if opened != 1 || p.Title != "How it moves" || p.FPS != 24 || len(p.plan.Scenes) != 3 {
		t.Fatalf("unexpected playback: %s, fps %d, scenes %+v, voice calls %d", p.Title, p.FPS, len(p.plan.Scenes), opened)
	}
	first, middle, last := p.plan.Scenes[0], p.plan.Scenes[1], p.plan.Scenes[2]
	if first.Scene.Name != "first" || first.Dur < 4.5 || middle.Start != first.Dur || last.Start != middle.Start+middle.Dur || p.Duration != last.Start+2 {
		t.Fatalf("inconsistent scene times: %+v, total %g", p.plan.Scenes, p.Duration)
	}
	wav := p.AudioWAV
	get32 := binary.LittleEndian.Uint32
	if len(wav) != 44+2*int(math.Ceil(voice.Rate*p.Duration)) || string(wav[:4]) != "RIFF" || string(wav[8:16]) != "WAVEfmt " || get32(wav[24:]) != voice.Rate || string(wav[36:40]) != "data" || int(get32(wav[40:])) != len(wav)-44 {
		t.Fatal("preview audio is not a full-duration 24 kHz PCM WAV")
	}
	for _, tc := range []struct {
		at   float64
		want int16
	}{{0, 0}, {.49, 0}, {.51, 3500}, {4.49, 3500}, {4.51, 0}, {middle.Start, 0}, {last.Start + .49, 0}, {last.Start + .51, -8000}, {last.Start + .76, 0}} {
		if got := int16(binary.LittleEndian.Uint16(wav[44+2*int(tc.at*voice.Rate):])); got != tc.want {
			t.Errorf("sample at %gs = %d, want %d", tc.at, got, tc.want)
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, 160, 90))
	frame := func(at, yaw, pitch, zoom float64) []byte {
		t.Helper()
		if err := p.Draw(img, at, yaw, pitch, zoom); err != nil {
			t.Fatal(err)
		}
		return bytes.Clone(img.Pix)
	}
	initial := frame(.2, 0, 0, 1)
	if img.RGBAAt(0, 0).A != 0 || img.RGBAAt(80, 45).A != 255 {
		t.Fatal("wrong background or mesh alpha")
	}
	if bytes.Equal(initial, frame(.2, 90, 20, 1.3)) {
		t.Fatal("manual orbit and zoom did not change the pixels")
	}
	if !bytes.Equal(frame(middle.Start+.2, 0, 0, 1), make([]byte, len(initial))) {
		t.Fatal("2D-only cut did not clear the previous model")
	}
	if !bytes.Equal(initial, frame(last.Start+.2, 0, 0, 1)) {
		t.Fatal("new scene did not restart its local clock and authored camera")
	}
	opt.Mute = true
	muted, err := Open(context.Background(), entry, opt)
	if err != nil || len(muted.AudioWAV) != 0 || muted.Duration >= p.Duration || opened != 1 {
		t.Fatalf("mute did not skip the voice and use estimated timings: err=%v", err)
	}
}

func TestInvalidPreviewAvoidsNarration(t *testing.T) {
	dir := t.TempDir()
	writeEntry(t, dir, "bad.reel", "part broken\n  sphere scale=1,0,1")
	for _, tc := range []struct{ script, want string }{
		{"video \"2d\"\n  voice silent\nscene flat\n  say \"hello\"", "3D world"},
		{"import broken from \"./bad.reel\"\nvideo \"err\"\nscene s\n  world\n    use broken", "bad.reel"},
	} {
		entry := writeEntry(t, dir, "main.reel", tc.script)
		_, err := Open(context.Background(), entry, Options{NewVoice: func(*composition.VoiceSpec) (voice.Voice, error) {
			t.Fatal("created a voice for an unplayable project")
			return nil, nil
		}})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("error %v does not mention %q", err, tc.want)
		}
	}
}
