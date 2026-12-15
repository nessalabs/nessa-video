package resolve

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

// Set REEL_BENCH_SCENE to a self-contained Reel file to benchmark a real world.
func BenchmarkSceneFrames(b *testing.B) {
	path := os.Getenv("REEL_BENCH_SCENE")
	if path == "" {
		b.Skip("set REEL_BENCH_SCENE")
	}
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		b.Fatal(err)
	}
	r := Script(string(data))
	if r.Diags.HasErrors() {
		b.Fatal(r.Diags)
	}
	w := r.Video.Scenes[0].World
	dst := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	renderer := new(scene3d.Renderer)
	if err := renderer.Draw(dst, w, 0); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		if err := renderer.Draw(dst, w, float64(i%192)/24); err != nil {
			b.Fatal(err)
		}
	}
}
