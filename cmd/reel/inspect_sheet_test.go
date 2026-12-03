package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestInspectSheetShowsTheSampledFramesAndPreservesOutputOnErrors(t *testing.T) {
	dir := t.TempDir()
	src, dest := filepath.Join(dir, "sequence.reel"), filepath.Join(dir, "frames.png")
	script := "video \"Sequence\"\n  size 320x180 fps 30\nscene red 1s\n  world bg=#E82210\nscene blue 1s\n  world bg=#1244E8\n"
	if err := os.WriteFile(src, []byte(script), 0600); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	run := func(args ...string) int {
		out.Reset()
		errs.Reset()
		return inspect(append(args, src), &out, &errs)
	}
	// --sheet alone selects the whole sequence, one thumbnail per second.
	if status := run("--json", "--sheet", dest, "--thumb-width", "96"); status != 0 {
		t.Fatal(errs.String())
	}
	var report struct {
		Frames []struct {
			Frame int `json:"frame"`
		} `json:"frames"`
	}
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Frames) != 2 || report.Frames[0].Frame != 0 || report.Frames[1].Frame != 30 {
		t.Fatal("incorrect sheet frame indices", report)
	}
	first, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := png.Decode(bytes.NewReader(first))
	if err != nil {
		t.Fatal(err)
	}
	// 2 columns, 6 px gutters and a 20 px caption under each 96x54 frame.
	if sheet.Bounds() != image.Rect(0, 0, 210, 86) {
		t.Fatal("unexpected size", sheet.Bounds())
	}
	red, _, blue, _ := sheet.At(54, 33).RGBA()
	if red <= blue {
		t.Fatal("first thumbnail should show the red scene")
	}
	red, _, blue, _ = sheet.At(156, 33).RGBA()
	if blue <= red {
		t.Fatal("second thumbnail should show the blue scene")
	}
	for _, args := range [][]string{
		{"--sheet", dest, "--from", "1", "--to", ".5"},
		{"--sheet", dest, "--every-frames", "1", "--thumb-width", "1024"},
	} {
		if status := run(args...); status == 0 {
			t.Fatalf("invalid sheet request passed: %v", args)
		}
		after, err := os.ReadFile(dest)
		if err != nil || !bytes.Equal(first, after) {
			t.Fatal("failed sheet replaced the original", err)
		}
	}
}
