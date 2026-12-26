package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/nessalabs/nessa-video/internal/sound"
)

type effectRequest struct {
	Text     string  `json:"text,omitempty"`
	Duration float64 `json:"seconds,omitempty"`
	Loop     bool    `json:"loop,omitempty"`
	Model    string  `json:"model,omitempty"`
	File     string  `json:"source,omitempty"`
	Rights   string  `json:"rights"`
}

type effectRecord struct {
	Request  effectRequest `json:"request"`
	Provider string        `json:"provider"`
	Digest   string        `json:"sha256"`
}

func elevenPath(executable string) string {
	if path, err := filepath.EvalSymlinks(executable); err == nil {
		private := filepath.Join(filepath.Dir(path), "..", "libexec", "elevenlabs")
		if info, err := os.Stat(private); err == nil && info.Mode().IsRegular() {
			return private
		}
	}
	return "elevenlabs"
}

func elevenLabsCommand(args []string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	executable, _ := os.Executable()
	tool := elevenPath(executable)
	if len(args) == 1 && args[0] == "login" {
		cmd := exec.CommandContext(ctx, tool, "auth", "login")
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	if len(args) == 0 || (args[0] != "prepare" && args[0] != "video") {
		fmt.Fprintln(os.Stderr, "usage: reel elevenlabs login | reel elevenlabs video --text BRIEF [--dry-run] | reel elevenlabs prepare --text BRIEF [--dry-run] | reel elevenlabs prepare --file FILE.wav")
		return 2
	}
	run, timeout := prepareEffect, 2*time.Minute
	if args[0] == "video" {
		run, timeout = prepareVideo, 20*time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := run(ctx, tool, args[1:], os.Stdout); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		fmt.Fprintln(os.Stderr, "reel elevenlabs:", err)
		return 1
	}
	return 0
}

func readAsset(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("expected a regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err = f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.New("expected a regular file within size limits")
	}
	return io.ReadAll(io.LimitReader(f, limit+1))
}

func assetDigest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func prepareEffect(ctx context.Context, tool string, args []string, out io.Writer) error {
	var req effectRequest
	fs := flag.NewFlagSet("reel elevenlabs prepare", flag.ContinueOnError)
	fs.StringVar(&req.Text, "text", "", "ElevenLabs sound brief (may cost credits)")
	fs.StringVar(&req.File, "file", "", "local PCM WAV instead of generation")
	fs.StringVar(&req.Model, "model", "", "eleven_text_to_sound_v2 or eleven_text_to_sound_v3")
	fs.StringVar(&req.Rights, "rights", "unknown", "source license or attribution")
	fs.Float64Var(&req.Duration, "seconds", 0, "0.5 to 30 seconds, omit for automatic")
	fs.BoolVar(&req.Loop, "loop", false, "request a seamless loop")
	dir := fs.String("dir", "sounds", "project-relative asset directory")
	dry := fs.Bool("dry-run", false, "report the request without running a provider or writing files")
	if err := fs.Parse(args); err != nil {
		return err
	}
	req.Text = strings.TrimSpace(req.Text)
	if fs.NArg() != 0 || (req.Text == "") == (req.File == "") || !filepath.IsLocal(*dir) {
		return errors.New("choose --file or --text and a project-relative directory")
	}
	durationSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "seconds" {
			durationSet = true
		}
	})
	if durationSet && (math.IsNaN(req.Duration) || req.Duration < .5 || req.Duration > 30) {
		return errors.New("duration must be 0.5 to 30 seconds")
	}
	if req.File != "" && (req.Model != "" || req.Loop || req.Duration != 0) {
		return errors.New("generation options require --text")
	}
	if req.Model != "" && req.Model != "eleven_text_to_sound_v2" && req.Model != "eleven_text_to_sound_v3" {
		return errors.New("unknown sound model")
	}
	if len(req.Text) > 4096 || len(req.Rights) > 4096 {
		return errors.New("brief or rights too long")
	}
	return prepareAsset(ctx, tool, req, *dir, *dry, out)
}

func prepareAsset(ctx context.Context, tool string, req effectRequest, dir string, dry bool, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var data []byte
	var err error
	rec := effectRecord{Request: req, Provider: "elevenlabs"}
	if req.File != "" {
		data, err = readAsset(req.File, sound.MaxFileBytes)
		if err != nil {
			return err
		}
		if _, err = sound.DecodeWAV(data); err != nil {
			return err
		}
		rec.Provider = "local"
		rec.Digest = assetDigest(data)
	}
	key, _ := json.Marshal(rec)
	dest := filepath.Join(dir, assetDigest(key))
	path := filepath.Join(dest, "audio.wav")
	emit := func(status string) error {
		return json.NewEncoder(out).Encode(struct {
			Status string `json:"status"`
			Path   string `json:"path"`
			effectRecord
		}{status, filepath.ToSlash(path), rec})
	}
	if _, err := os.Lstat(dest); err == nil {
		manifest, e := readAsset(filepath.Join(dest, "source.json"), 65536)
		var saved effectRecord
		if e != nil || json.Unmarshal(manifest, &saved) != nil || saved.Request != req {
			return errors.New("invalid sound provenance, choose another directory")
		}
		b, e := readAsset(path, sound.MaxFileBytes)
		if e != nil || assetDigest(b) != saved.Digest || (req.File != "" && saved.Digest != rec.Digest) {
			return errors.New("cached audio changed, restore the original or choose another directory")
		}
		if _, e = sound.DecodeWAV(b); e != nil {
			return e
		}
		rec = saved
		return emit("cached")
	} else if !os.IsNotExist(err) {
		return err
	}
	if dry {
		return emit("dry-run")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp := dest + ".pending"
	if err := os.Mkdir(tmp, 0700); err != nil {
		return fmt.Errorf("cannot reserve sound request (already preparing?): %w", err)
	}
	defer os.RemoveAll(tmp)
	if _, e := os.Lstat(dest); !os.IsNotExist(e) {
		return errors.New("sound destination changed, check the cache before retrying")
	}
	wav := filepath.Join(tmp, "audio.wav")
	if req.File != "" {
		if err = os.WriteFile(wav, data, 0600); err != nil {
			return err
		}
	} else {
		if err := rec.generate(ctx, tool, wav); err != nil {
			return err
		}
	}
	manifest, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(tmp, "source.json"), manifest, 0600); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = os.Rename(tmp, dest); err != nil {
		return err
	}
	return emit("prepared")
}

func (rec *effectRecord) generate(ctx context.Context, tool, wav string) error {
	req := rec.Request
	ver, e := exec.CommandContext(ctx, tool, "--version").Output()
	if e != nil || !strings.HasPrefix(string(ver), "elevenlabs ") || len(ver) > 100 {
		return errors.New("install the official ElevenLabs CLI (brew install elevenlabs/tap/elevenlabs)")
	}
	rec.Provider = strings.TrimSpace(string(ver))
	argv := []string{"text-to-sound-effects", "convert", "--text=" + req.Text, "--output-format", "wav_24000", "--output", wav, "--no-retry"}
	if req.Loop {
		argv = append(argv, "--loop", "true")
	}
	if req.Duration != 0 {
		argv = append(argv, "--duration-seconds", strconv.FormatFloat(req.Duration, 'f', -1, 64))
	}
	if req.Model != "" {
		argv = append(argv, "--model-id", req.Model)
	}
	if err := exec.CommandContext(ctx, tool, argv...).Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("ElevenLabs generation failed. Check reel elevenlabs login, quota and CLI version before retrying. No automatic retry")
	}
	data, err := readAsset(wav, sound.MaxFileBytes)
	if err != nil {
		return err
	}
	if _, err = sound.DecodeWAV(data); err != nil {
		return err
	}
	rec.Digest = assetDigest(data)
	return nil
}
