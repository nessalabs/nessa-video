//go:build darwin && cgo

package main

import (
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/nessalabs/nessa-video/internal/resolve"
	"github.com/nessalabs/nessa-video/scene3d"
)

// Only self-contained scripts are accepted so the source hash includes
// every dependency. Bump the namespace when compiler semantics change.
func compileMovie(src []byte) (*scene3d.MetalPacket, error) {
	return resolveMovie(src, resolve.Options{})
}
func resolveMovie(src []byte, opt resolve.Options) (*scene3d.MetalPacket, error) {
	res := resolve.ScriptWith(string(src), opt)
	if res.Diags.HasErrors() {
		return nil, fmt.Errorf("metal-video requires a valid self-contained script: %v", res.Diags)
	}
	v := res.Video
	if v.Voice != nil || len(v.Scenes) == 0 {
		return nil, fmt.Errorf("metal-video requires silent 3D scenes")
	}
	p := &scene3d.MetalPacket{Width: v.Width, Height: v.Height, FPS: v.FPS}
	for _, s := range v.Scenes {
		frames := s.Duration.Seconds() * float64(v.FPS)
		if s.World == nil || len(s.Root.Children) > 0 || len(s.Steps) > 0 || frames < 1 || math.Abs(frames-math.Round(frames)) > 1e-6 || frames > 1e6-float64(len(p.Frames)) {
			return nil, fmt.Errorf("scene %q needs a 3D world, explicit whole-frame duration and no overlays or steps (one million frames maximum per movie)", s.Name)
		}
		if err := p.AddShot(s.World, int(math.Round(frames))); err != nil {
			return nil, fmt.Errorf("%s: %w", s.Name, err)
		}
	}
	return p, nil
}

func moviePacket(src []byte, dir string) (*scene3d.MetalPacket, string, error) {
	path := ""
	if dir != "" {
		path = filepath.Join(dir, fmt.Sprintf("movie-v8-%x.bin", sha256.Sum256(src)))
		if p, err := scene3d.LoadMetalPacket(path); err == nil {
			return p, "hit", nil
		}
	}
	p, err := compileMovie(src)
	if err != nil || dir == "" {
		return p, "off", err
	}
	if err = os.MkdirAll(dir, 0700); err == nil {
		err = p.Save(path)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "reel: cache unavailable:", err)
		return p, "off", nil
	}
	return p, "miss", nil
}

func renderMovie(src []byte, file, out string, cache bool) error {
	start := time.Now()
	dir := ""
	if cache {
		if base, err := os.UserCacheDir(); err == nil {
			dir = filepath.Join(base, "nessa-video", "metal")
		}
	}
	p, status, err := moviePacket(src, dir)
	if err != nil {
		// External resources must be resolved relative to the script every run.
		status = "external"
		p, _, err = resolveMovieFile(src, file)
	}
	if err != nil {
		return err
	}
	setup := time.Since(start)
	if err := writeMovieAtomic(out, p.WriteMovie); err != nil {
		return err
	}
	fmt.Printf("%s: %d frames, %d instances, %d batches, cache %s, setup %s, total %s\n", out, len(p.Frames), p.InstanceCount(), len(p.Batches)/4, status, setup, time.Since(start))
	return nil
}

// Track actual reads, including transitive imports and asset lookups.
func resolveMovieFile(src []byte, file string) (*scene3d.MetalPacket, bool, error) {
	external := false
	p, err := resolveMovie(src, resolve.Options{ReadFile: func(path string) ([]byte, error) {
		external = true
		if !filepath.IsAbs(path) {
			path = filepath.Join(filepath.Dir(file), path)
		}
		return os.ReadFile(path)
	}})
	return p, external, err
}

func writeMovieAtomic(out string, write func(string) error) error {
	temp, err := os.MkdirTemp(filepath.Dir(out), ".reel-movie-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "movie.mp4")
	if err = write(path); err != nil {
		return err
	}
	if err = os.Rename(path, out); err != nil {
		return err
	}
	return nil
}
