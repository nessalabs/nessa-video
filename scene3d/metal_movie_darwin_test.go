//go:build darwin && cgo

package scene3d

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMetalMovieFrameOrder(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg required to decode movie")
	}
	w := NewWorld()
	w.Style = Clay
	w.Objects = []Object{NewObject(Primitive("box"))}
	p := MetalPacket{Width: 320, Height: 180, FPS: 24}
	// Wrap the five-slot queue twice and leave a partial tail. Each frame
	// has a distinct, monotonically brighter sky in the upper left corner.
	if err := p.AddShot(w, 13); err != nil {
		t.Fatal(err)
	}
	for i := range p.Frames {
		v := float32(i) / 12
		p.Frames[i][40], p.Frames[i][41], p.Frames[i][42] = v, v, v
	}
	path := filepath.Join(t.TempDir(), "movie.mp4")
	if err := p.WriteMovie(path); err != nil {
		if strings.Contains(err.Error(), "No Metal device") {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	out, err := exec.Command(ffmpeg, "-v", "error", "-i", path, "-vf", "crop=8:8:0:0,scale=1:1", "-fps_mode", "passthrough", "-pix_fmt", "gray", "-f", "rawvideo", "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != len(p.Frames) {
		t.Fatalf("decoded %d frames, want %d", len(out), len(p.Frames))
	}
	for i := 1; i < len(out); i++ {
		if out[i] <= out[i-1] {
			t.Fatalf("frames out of order: %v", out)
		}
	}
}

func TestMovieWorkerReuse(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg required to decode movie")
	}
	ffprobe, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("ffprobe required to check movie timing")
	}
	worker, err := NewMovieWorker()
	if err != nil {
		if strings.Contains(err.Error(), "No Metal device") {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	defer worker.Close()
	w := NewWorld()
	w.Style = Clay
	w.Objects = []Object{NewObject(Primitive("box"))}
	p := MetalPacket{Width: 320, Height: 180, FPS: 24}
	if err := p.AddShot(w, 7); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	check := func(name string, red bool) {
		t.Helper()
		path := filepath.Join(dir, name+".mp4")
		if err := worker.WriteMovie(&p, path); err != nil {
			t.Fatal(name, err)
		}
		meta, err := exec.Command(ffprobe, "-v", "error", "-select_streams", "v:0", "-show_entries", "stream=width,height,avg_frame_rate,start_time", "-of", "csv=p=0", path).Output()
		want := fmt.Sprintf("%d,%d,%d/1,0.000000", p.Width, p.Height, p.FPS)
		if err != nil || strings.TrimSpace(string(meta)) != want {
			t.Fatalf("%s metadata %q, want %s (%v)", name, meta, want, err)
		}
		// Decode each file independently, including the last partial queue.
		out, err := exec.Command(ffmpeg, "-v", "error", "-xerror", "-i", path, "-vf", "crop=8:8,scale=1:1", "-fps_mode", "passthrough", "-pix_fmt", "rgb24", "-f", "rawvideo", "-").Output()
		if err != nil || len(out) != 3*len(p.Frames) {
			t.Fatalf("%s decoded %d frames, want %d (%v)", name, len(out)/3, len(p.Frames), err)
		}
		for i := 0; i < len(out); i += 3 {
			if (out[i] > out[i+2]) != red || out[i] == out[i+2] {
				t.Fatalf("%s frame %d unexpected box color %v", name, i/3, out[i:i+3])
			}
		}
	}
	check("first", true)
	p.Frames = p.Frames[:3]
	check("shorter", true)
	if err := worker.WriteMovie(&p, filepath.Join(dir, "missing", "bad.mp4")); err == nil {
		t.Fatal("accepted missing output directory")
	}
	// Keep the same packet and backing arrays while editing its material.
	p.Instances[24], p.Instances[25], p.Instances[26] = 0, 0, 1
	check("edited", false)
	p.Width, p.Height, p.FPS = 384, 216, 30
	check("resized", false)
	worker.Close()
	if err := worker.WriteMovie(&p, filepath.Join(dir, "closed.mp4")); err == nil {
		t.Fatal("used closed worker")
	}
}
