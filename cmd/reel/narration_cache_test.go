//go:build !phonon || !cgo

package main

import (
	"context"
	"errors"
	"slices"
	"testing"

	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/voice"
	"github.com/nessalabs/nessa-video/internal/voice/phonon"
)

type recordedTestLine string

func (l recordedTestLine) Key() string { return string(l) }

func (recordedTestLine) Speak(context.Context, string) (voice.Spoken, error) {
	return voice.Spoken{Audio: voice.Speech{0, 2000, -1000, 0}}, nil
}

func TestDevelopmentBuildRendersCachedPhononSpeech(t *testing.T) {
	cached := localVoice(&c.VoiceSpec{Engine: "phonon", ID: "Harper"})
	cached.Dir = t.TempDir()
	recording := voice.Cached{Voice: recordedTestLine(cached.Key()), Dir: cached.Dir}
	ctx := context.Background()
	line := "The piston moves down."
	want, err := recording.Speak(ctx, line)
	if err != nil {
		t.Fatal(err)
	}
	got, err := cached.Speak(ctx, line)
	if err != nil || !slices.Equal(got.Audio, want.Audio) {
		t.Fatalf("cached speech = %v, %v", got.Audio, err)
	}
	if _, err := cached.Speak(ctx, "A new sentence."); !errors.Is(err, phonon.ErrNotBuilt) {
		t.Fatalf("uncached speech: %v", err)
	}
}
