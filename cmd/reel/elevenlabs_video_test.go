package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type movieTransport func(*http.Request) (*http.Response, error)

func (f movieTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestVideoDryRun(t *testing.T) {
	t.Chdir(t.TempDir())
	var b bytes.Buffer
	run := func(args ...string) error { return prepareVideo(t.Context(), "missing", args, &b) }
	if err := run("--text", "test", "--dry-run"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), `"generate_audio":false`) || !strings.Contains(b.String(), `"status":"dry-run"`) {
		t.Fatal(b.String())
	}
	if _, err := os.Stat("movies"); !os.IsNotExist(err) {
		t.Fatal("dry run wrote a file")
	}
	for _, args := range [][]string{{"--seconds", "3"}, {"--seconds", "5"}, {"--aspect", "square"}, {"--model", "unknown"}, {"--file", "bad.mp4"}, {"--dir", "../outside"}} {
		if run(append(args, "--dry-run", "--text", "test")...) == nil {
			t.Fatal(args)
		}
	}
	for _, url := range []string{"http://storage.googleapis.com/x", "https://storage.googleapis.com.example.org/clip", "https://localhost/"} {
		if _, err := downloadVideo(t.Context(), url); err == nil || !strings.Contains(err.Error(), "unrecognized") {
			t.Fatal(url, err)
		}
	}
}

func TestVideoResumeAndCache(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	t.Chdir(dir)
	data, err := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=size=96x64:rate=24:duration=1", "-c:v", "mpeg4", "-movflags", "frag_keyframe+empty_moov", "-f", "mp4", "pipe:1").Output()
	if err != nil {
		t.Fatal(err)
	}
	tool := filepath.Join(dir, "elevenlabs")
	if err = os.WriteFile(tool, []byte(`#!/bin/sh
if [ "$1" = --version ]; then echo "elevenlabs 1.21.0"; exit; fi
echo "$@" >> requests
case "$3" in
create) echo '{"id":"abc","status":"pending"}';;
get) echo '{"id":"abc","status":"completed","content_mime_type":"video/mp4","content_url":"https://storage.googleapis.com/movie?secret"}';;
*) exit 1;;
esac
`), 0700); err != nil {
		t.Fatal(err)
	}
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	downloads := 0
	http.DefaultTransport = movieTransport(func(r *http.Request) (*http.Response, error) {
		downloads++
		status := 200
		if downloads == 1 {
			status = 503
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(bytes.NewReader(data))}, nil
	})
	var out bytes.Buffer
	run := func() error {
		out.Reset()
		return prepareVideo(t.Context(), tool, []string{"--text", "one rotating cup", "--aspect", "9:16"}, &out)
	}
	if err := run(); err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatal(err)
	}
	if err := run(); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Status, Path, Original string
		Frames                 int
	}
	if json.Unmarshal(out.Bytes(), &got) != nil || got.Frames != 24 || got.Status != "prepared" {
		t.Fatal(out.String())
	}
	requests, _ := os.ReadFile("requests")
	if strings.Count(string(requests), "video create") != 1 || strings.Count(string(requests), "video get") != 2 || !bytes.Contains(requests, []byte(`"aspect_ratio":"9:16"`)) {
		t.Fatal(string(requests))
	}
	manifest, err := os.ReadFile(filepath.Join(filepath.Dir(got.Path), "source.json"))
	if err != nil || bytes.Contains(manifest, []byte("secret")) {
		t.Fatal(err)
	}
	if err := os.Remove(tool); err != nil {
		t.Fatal(err)
	}
	if err := prepareVideo(t.Context(), tool, []string{"--file", got.Original}, io.Discard); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "")
	if err := run(); err != nil || !strings.Contains(out.String(), `"status":"cached"`) || downloads != 2 {
		t.Fatal(err, out.String())
	}
	if err := os.WriteFile(got.Path, []byte("modified"), 0600); err != nil {
		t.Fatal(err)
	}
	if run() == nil {
		t.Fatal("modified clip reused")
	}
}
