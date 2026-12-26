package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepareAndReuseWAV(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	wav := []byte("RIFF\x26\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\xc0\x5d\x00\x00\x80\xbb\x00\x00\x02\x00\x10\x00data\x02\x00\x00\x00\x00\x01")
	if err := os.WriteFile("local.wav", wav, 0600); err != nil {
		t.Fatal(err)
	}
	tool := filepath.Join(dir, "elevenlabs")
	if err := os.WriteFile(tool, []byte(`#!/bin/sh
if [ "$1" = "--version" ]; then echo 'elevenlabs 1.21.0'; exit 0; fi
printf '%s\n' "$@" >> calls
while [ "$1" != "--output" ]; do shift || exit 1; done
case "$FAIL" in
  invalid) echo bad > "$2";;
  error) echo 'credential-secret' >&2; exit 1;;
  *) cp local.wav "$2";;
esac
`), 0700); err != nil {
		t.Fatal(err)
	}
	run := func(want string, args ...string) string {
		t.Helper()
		var b bytes.Buffer
		err := prepareEffect(context.Background(), tool, args, &b)
		if want == "error" {
			if err == nil || strings.Contains(err.Error(), "credential-secret") || b.Len() != 0 {
				t.Fatalf("failure: %v %s", err, b.String())
			}
			return ""
		}
		var got struct{ Status, Path, Provider, SHA256 string }
		if err != nil || json.Unmarshal(b.Bytes(), &got) != nil || got.Status != want || got.Path == "" {
			t.Fatalf("%v: %s", err, b.String())
		}
		return got.Path
	}
	args := []string{"--text", "a latch; echo test", "--seconds", "1", "--loop"}
	preview := run("dry-run", append(args, "--dry-run")...)
	if _, err := os.Stat("sounds"); !os.IsNotExist(err) {
		t.Fatal("dry run wrote output")
	}
	path := run("prepared", args...)
	if preview != path {
		t.Fatal("unexpected destination")
	}
	payload, _ := os.ReadFile("calls")
	for _, v := range []string{"text-to-sound-effects\nconvert", "--text=a latch; echo test", "--duration-seconds\n1", "--loop\ntrue", "--no-retry", "wav_24000"} {
		if !strings.Contains(string(payload), v) {
			t.Fatal(string(payload))
		}
	}
	for _, failure := range []string{"invalid", "error"} {
		t.Setenv("FAIL", failure)
		run("error", "--text", failure)
	}
	if err := os.Remove(tool); err != nil {
		t.Fatal(err)
	}
	run("error", "--text", "new")
	if run("cached", args...) != path {
		t.Fatal("cache miss")
	}
	local := run("prepared", "--file", "local.wav")
	if local == path {
		t.Fatal("local and provider inputs collided")
	}
	if err := os.WriteFile(path, []byte("modified"), 0600); err != nil {
		t.Fatal(err)
	}
	run("error", args...)
	if pending, _ := filepath.Glob("sounds/*.pending"); len(pending) != 0 {
		t.Fatal(pending)
	}
}

func TestSoundFindsPrivateCLIThroughBrewSymlink(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"bin/reel", "libexec/elevenlabs"} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0700); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(dir, "reel")
	if err := os.Symlink("bin/reel", link); err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(filepath.Join(dir, "libexec/elevenlabs"))
	if err != nil {
		t.Fatal(err)
	}
	if got := elevenPath(link); got != want {
		t.Fatal(got)
	}
}
