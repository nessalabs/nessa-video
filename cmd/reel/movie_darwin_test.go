//go:build darwin && cgo

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const movieSource = `video "test"
  size 640x360 fps 24
scene one 1s
  world style=clay
    box
scene two 1s
  world style=clay
    camera eye=1,2,7 target=0,0,0
    box
`

func TestMoviePacketCache(t *testing.T) {
	dir := t.TempDir()
	load := func(src, want string) {
		t.Helper()
		p, status, err := moviePacket([]byte(src), dir)
		if err != nil || status != want || len(p.Frames) != 48 || p.Frames[0] == p.Frames[24] {
			t.Fatalf("expected %s got %s: %v", want, status, err)
		}
	}
	load(movieSource, "miss")
	load(movieSource, "hit")
	paths, _ := filepath.Glob(filepath.Join(dir, "*.bin"))
	if len(paths) != 1 {
		t.Fatal(paths)
	}
	if err := os.WriteFile(paths[0], []byte("partial"), 0600); err != nil {
		t.Fatal(err)
	}
	load(movieSource, "miss")
	load(movieSource, "hit")
	load(strings.ReplaceAll(movieSource, "box", "sphere"), "miss")
	for _, bad := range []string{movieSource + "  text \"overlay\"\n", strings.Replace(movieSource, "box", "sphere", 1), strings.Replace(movieSource, "box", "box spin=1,2,3", 1), strings.Replace(movieSource, "1s", "1.01s", 1)} {
		if _, err := compileMovie([]byte(bad)); err == nil {
			t.Errorf("expected rejection of %s", bad)
		}
	}
}
