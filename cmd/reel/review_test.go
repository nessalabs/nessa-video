package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReviewStructureAndPreview(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "layout.reel")
	if err := os.WriteFile(src, []byte(`video "Draft"
  size 320x180 fps 24
scene steps 1s
  world style=clay
    stack
      box scale=2,.3,2 color=#884422
      box scale=2,.1,2 color=#ACACAC
`), 0600); err != nil {
		t.Fatal(err)
	}
	if review([]string{"--structure", "--scene", "steps", "-o", dir, src}) != 0 {
		t.Fatal("structure")
	}
	var d reviewData
	data, err := os.ReadFile(filepath.Join(dir, "review.json"))
	if err != nil || json.Unmarshal(data, &d) != nil || len(d.Shots) != 1 || d.Shots[0].Image != "" || !strings.Contains(d.Shots[0].Tree, "L5  stack") || !strings.Contains(d.Shots[0].Audit.Plan, "camera") {
		t.Fatal(string(data), err)
	}
	if review([]string{"-o", dir, src}) != 0 {
		t.Fatal("preview")
	}
	if _, err := os.Stat(filepath.Join(dir, "shot-001.png")); err != nil {
		t.Fatal(err)
	}
	photo := filepath.Join(dir, "shot-001.png")
	if review([]string{"--profile", "--temporal", "--reference", photo, "-o", dir, src}) != 0 {
		t.Fatal("temporal")
	}
	data, err = os.ReadFile(filepath.Join(dir, "review.json"))
	if err != nil || json.Unmarshal(data, &d) != nil || len(d.Sheets) != 2 || d.Sheets[0] != "sheet.png" || d.Sheets[1] != "timeline-001.png" {
		t.Fatal(string(data), err)
	}
	c := d.Shots[0].Audit.Cost
	if c.FrameMS <= 0 || c.Triangles != 24 || len(c.Components) == 0 || c.Components[0].IsolatedMS <= 0 {
		t.Fatal(c)
	}
	f := d.Shots[0].Audit.Feedback
	if f == nil || f.Reference == nil || len(f.TemporalDelta) != 2 {
		t.Fatal(f)
	}
	strip, err := os.ReadFile(filepath.Join(dir, d.Sheets[1]))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(strip))
	if err != nil || cfg.Width != 480 || cfg.Height != 90 {
		t.Fatal(cfg, err)
	}
}

func TestReviewImageDefaultAndTextAlias(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "example.reel")
	var b strings.Builder
	b.WriteString("video \"Test\"\n  size 960x540 fps 24\n")
	for _, n := range []string{"a", "b", "c", "d", "e"} {
		b.WriteString("scene " + n + " 1s\n  world style=clay\n    box\n")
	}
	if err := os.WriteFile(src, []byte(b.String()), 0600); err != nil {
		t.Fatal(err)
	}
	for _, flagName := range []string{"--text", "--structure"} {
		if review([]string{flagName, "-o", dir, src}) != 0 {
			t.Fatal(flagName)
		}
		if matches, _ := filepath.Glob(filepath.Join(dir, "*.png")); len(matches) != 0 {
			t.Fatalf("text review wrote images %v", matches)
		}
	}
	if review([]string{"-o", dir, src}) != 0 {
		t.Fatal("default review")
	}
	for name, want := range map[string]image.Point{"sheet.png": {900, 508}, "sheet-002.png": {448, 252}, "shot-005.png": {480, 270}} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if img.Bounds().Size() != want {
			t.Errorf("%s: got %v want %v", name, img.Bounds().Size(), want)
		}
	}
}
