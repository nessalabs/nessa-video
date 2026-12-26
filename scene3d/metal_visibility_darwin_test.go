//go:build darwin && cgo

package scene3d

import (
	"bytes"
	"image"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMetalVisibilityOrder(t *testing.T) {
	r, err := NewMetalRenderer()
	if err != nil {
		if strings.Contains(err.Error(), "No Metal device") {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	defer r.Close()
	w := NewWorld()
	w.Style = Clay
	box := NewObject(Primitive("box"))
	box.Scale = Vec{2, 1, .5}
	box.Rotate.Y = 35
	sphere := NewObject(Primitive("sphere"))
	sphere.At.X = 1
	w.Objects = []Object{box, sphere}
	draw := func(w *World) []byte {
		img := image.NewRGBA(image.Rect(0, 0, 192, 128))
		if err := r.Draw(img, w, 0); err != nil {
			t.Fatal(err)
		}
		return img.Pix
	}
	want := draw(w)
	// A coplanar object in a later SIMD iteration must still win depth
	// ties. The second mesh uses a nonzero base instance and index start.
	other := *w
	hidden := box
	hidden.At.X = 1e4
	first := box
	first.Color = color.RGBA{0, 255, 0, 255}
	other.Objects = []Object{first}
	for range 97 {
		other.Objects = append(other.Objects, hidden)
	}
	other.Objects = append(other.Objects, box, sphere)
	if !bytes.Equal(draw(&other), want) {
		t.Fatal("compaction changed visible pixels")
	}
}

func TestMetalWorkerShadowCache(t *testing.T) {
	// Capture native diagnostics without redirecting process-wide stderr.
	if os.Getenv("REEL_TEST_SHADOW_CHILD") == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestMetalWorkerShadowCache$", "-test.v")
		cmd.Env = append(os.Environ(), "REEL_TEST_SHADOW_CHILD=1", "REEL_METAL_PROFILE=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if bytes.Contains(out, []byte("--- SKIP")) {
			t.Skip(string(out))
		}
		var states []string
		for _, line := range strings.Split(string(out), "\n") {
			if _, state, ok := strings.Cut(line, "shadow_cache="); ok {
				states = append(states, state)
			}
		}
		if strings.Join(states, ",") != "miss,hit,miss,miss" {
			t.Fatalf("unexpected cache results\n%s", out)
		}
		t.Logf("%s", out)
		return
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
	w.ShadowSpan = 12
	w.Objects = []Object{NewObject(Primitive("box"))}
	p := MetalPacket{Width: 320, Height: 180, FPS: 24}
	if err := p.AddShot(w, 1); err != nil {
		t.Fatal(err)
	}
	encoded := false
	write := func() {
		if err := worker.WriteMovie(&p, filepath.Join(t.TempDir(), "test.mp4")); err != nil {
			if !encoded && strings.HasSuffix(err.Error(), "Cannot prepare hardware H.264 encoder (-12908)") {
				t.Skip(err)
			}
			t.Fatal(err)
		}
		encoded = true
	}
	write()
	p.Frames[0][12] += .1
	write()
	p.Frames[0][28] += .1
	write()
	p.Instances[3] += .1
	write()
}
