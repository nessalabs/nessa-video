package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInspectSamplesRealFramesAndSceneLocalTime(t *testing.T) {
	file := filepath.Join(t.TempDir(), "two.reel")
	source := "video \"Inspect\"\n  size 320x180 fps 10\nscene first 1s\n  world\n    box\nscene second 1s\n  world\n    sphere\n"
	if err := os.WriteFile(file, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	var output, warnings bytes.Buffer
	run := func(args ...string) int {
		output.Reset()
		warnings.Reset()
		return inspect(append(args, file), &output, &warnings)
	}
	if code := run("--json", "--ascii", "--width", "20", "--from", "0.89", "--to", "1.5", "--every-frames", "3"); code != 0 {
		t.Fatal(warnings.String())
	}
	var report struct {
		FPS    int `json:"fps"`
		Frames []struct {
			Frame     int               `json:"frame"`
			Time      float64           `json:"time"`
			Scene     string            `json:"scene"`
			SceneTime float64           `json:"scene_time"`
			ASCII     []string          `json:"ascii"`
			Objects   []json.RawMessage `json:"objects"`
		} `json:"frames"`
	}
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.FPS != 10 || len(report.Frames) != 3 {
		t.Fatalf("unexpected samples: %s", output.Bytes())
	}
	for i, x := range report.Frames {
		if x.Frame != 8+3*i || x.Time != float64(x.Frame)/10 || len(x.ASCII) == 0 || len(x.ASCII[0]) != 22 || len(x.Objects) == 0 {
			t.Fatalf("bad frame: %+v", x)
		}
	}
	if report.Frames[0].Scene != "first" || report.Frames[1].Scene != "second" || report.Frames[1].SceneTime != 0.1 {
		t.Fatal("scene boundary lost")
	}
	if code := run("--at", "2", "--ascii=false"); code != 0 || !strings.Contains(output.String(), "f19  1.900s  second") {
		t.Fatalf("endpoint: %s %s", output.Bytes(), warnings.Bytes())
	}
	for _, args := range [][]string{{"--at", "NaN"}, {"--from", "1", "--to", "0.5"}, {"--every-frames", "0"}, {"--at", "0", "--every-frames", "3"}, {"--width", "0"}} {
		if code := run(args...); code != 2 {
			t.Errorf("%v: expected usage error, got %d", args, code)
		}
	}
}
