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

	"google.golang.org/genai"
)

func TestGoogleDryRun(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GOOGLE_CLOUD_PROJECT", "")
	run := func(extra ...string) error {
		return prepareMovie(t.Context(), "google", "missing", append([]string{"--text", "a bird", "--dry-run"}, extra...), io.Discard)
	}
	if err := run(); err != nil {
		t.Fatal(err)
	}
	if err := run("--model", "veo-3.1-fast-generate-001", "--project", "my-project"); err != nil {
		t.Fatal(err)
	}
	for _, opts := range [][]string{{"--project", "my-project"}, {"--model", "veo-3.1-generate-001"}, {"--model", "bytedance-seedance-v2", "--project", "my-project"}, {"--seconds", "16"}} {
		if run(opts...) == nil {
			t.Fatal(opts)
		}
	}
	if _, err := os.Stat("movies"); !os.IsNotExist(err) {
		t.Fatal("dry run wrote files")
	}
}

func TestGoogleCLI(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	tool := filepath.Join(dir, "gemini-api")
	t.Setenv("GEMINI_API_KEY", "dummy-secret-for-test")
	if err := os.WriteFile(tool, []byte(`#!/bin/sh
echo "$@" >> calls
case "$1 $2" in
 "auth login"|"auth logout") exit 0;;
 "whoami -o") echo '{"credentials":{"api-key":{"source":"env","value":"sensitive"},"access-token":{"source":"unset"}}}';;
 "video --model") echo '{"id":"v1_example"}';;
 "video --resume") test "$3" = v1_example && test "$4" = --out && cp sample.mp4 "$5";;
 *) exit 1;;
esac
`), 0700); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	for _, action := range []string{"set", "status", "unset"} {
		if err := googleAPI(t.Context(), tool, action, &out); err != nil {
			t.Fatal(err)
		}
	}
	if out.String() != "api-key: env\naccess-token: unset\n" {
		t.Fatal("unexpected credential output")
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip(err)
	}
	run := func() error {
		out.Reset()
		return prepareMovie(t.Context(), "google", tool, []string{"--text", "a bird", "--seconds", "4"}, &out)
	}
	if run() == nil {
		t.Fatal("expected failed download")
	}
	if err := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=size=96x64:rate=24:duration=1", "-c:v", "mpeg4", "sample.mp4").Run(); err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"prepared", "cached"} {
		if err := run(); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), status) || !strings.Contains(out.String(), `"frames":24`) {
			t.Fatal("bad movie metadata")
		}
	}
	calls, err := os.ReadFile("calls")
	if err != nil || strings.Count(string(calls), "video --model") != 1 || strings.Count(string(calls), "video --resume") != 2 {
		t.Fatal("wrong submission count")
	}
	files, _ := filepath.Glob("movies/*/source.json")
	if len(files) != 1 {
		t.Fatal(files)
	}
	data, err := os.ReadFile(files[0])
	if err != nil || strings.Contains(string(calls)+out.String()+string(data), os.Getenv("GEMINI_API_KEY")) {
		t.Fatal("unexpected credential in output")
	}
}

func TestGoogleVeoSDK(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GOOGLE_API_KEY", "")
	const model = "veo-3.1-fast-generate-001"
	const name = "projects/my-project/locations/us-central1/publishers/google/models/" + model + "/operations/example"
	calls := 0
	transport := movieTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		b, _ := io.ReadAll(r.Body)
		var payload map[string]any
		if err := json.Unmarshal(b, &payload); err != nil {
			t.Fatal(err)
		}
		var data string
		switch {
		case strings.HasSuffix(r.URL.Path, model+":predictLongRunning"):
			params := payload["parameters"].(map[string]any)
			if params["generateAudio"] != false || params["durationSeconds"] != float64(4) || params["sampleCount"] != float64(1) {
				t.Fatal(params)
			}
			data = `{"name":"` + name + `"}`
		case strings.HasSuffix(r.URL.Path, model+":fetchPredictOperation"):
			if payload["operationName"] != name {
				t.Fatal(payload)
			}
			data = `{"name":"` + name + `","done":true,"response":{"videos":[{"mimeType":"video/mp4","bytesBase64Encoded":"dGVzdA=="}]}}`
		default:
			t.Fatal(r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data)), Header: make(http.Header)}, nil
	})
	client, err := genai.NewClient(t.Context(), &genai.ClientConfig{Backend: genai.BackendVertexAI, Project: "my-project", Location: "us-central1", HTTPClient: &http.Client{Transport: transport}})
	if err != nil {
		t.Fatal(err)
	}
	v := videoRecord{Request: videoRequest{Project: "my-project", Generation: &videoPrompt{Model: model, Prompt: "a bird", Seconds: 4, Aspect: "16:9"}}}
	result, err := v.generateVeo(t.Context(), client, filepath.Join(t.TempDir(), "test.job"))
	if err != nil || string(result) != "test" || calls != 2 {
		t.Fatal(err, calls)
	}
}
