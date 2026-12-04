package cycles

import (
	"image/png"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestOptionsValidate(t *testing.T) {
	for _, opt := range []Options{{}, {Samples: 1, Device: "auto"}, {Samples: 1 << 24, Device: "Metal"}, {Device: "CPU"}} {
		if err := opt.Validate(); err != nil {
			t.Errorf("%+v: %v", opt, err)
		}
	}
	for _, tc := range []struct {
		opt  Options
		want string
	}{
		{Options{Samples: -1}, "samples"},
		{Options{Samples: (1 << 24) + 1}, "samples"},
		{Options{Device: "tpu"}, "device"},
	} {
		if err := tc.opt.Validate(); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("Validate(%+v) = %v, want %s error", tc.opt, err, tc.want)
		}
		if err := Render(t.Context(), "", nil, tc.opt); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("Render(%+v) = %v, want %s error before inspecting scene", tc.opt, err, tc.want)
		}
	}
}

func TestRenderAnimatedTransparentFrames(t *testing.T) {
	if os.Getenv("REEL_TEST_BLENDER") == "" {
		t.Skip("set REEL_TEST_BLENDER=1 to exercise the optional Blender installation")
	}
	world := scene3d.NewWorld()
	box := scene3d.NewObject(scene3d.Primitive("box"))
	box.MaterialName, box.Finish = "copper", "metal"
	box.Scale = scene3d.Vec{X: 27, Y: 35, Z: .05}
	world.Objects = []scene3d.Object{box}
	world.Camera.Eye = scene3d.Vec{Z: 5}
	world.Camera.Target = scene3d.Vec{}
	world.Camera.FOV = 175 // Both positions fall outside a lens clamped to Blender's 1 mm minimum on a 24 mm sensor.
	film, err := world.Film("motion", 96, 64, 24, []float64{0, 1. / 24})
	if err != nil {
		t.Fatal(err)
	}
	left := film.Objects[0].Poses[0]
	left[0][0] = -112
	right := left
	right[0][0] = 112
	film.Objects[0].Poses = []scene3d.FilmPose{left, right}
	dir := t.TempDir()
	var progress []int
	opts := Options{Samples: 2, Device: "cpu", Progress: func(done, total int) {
		if total != 2 {
			t.Errorf("frame count = %d", total)
		}
		progress = append(progress, done)
	}}
	if err := Render(t.Context(), dir, film, opts); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(progress, []int{1, 2}) {
		t.Fatalf("frame callbacks = %v", progress)
	}
	for index := range 2 {
		f, err := os.Open(FramePath(dir, index))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		bounds := img.Bounds()
		if bounds.Dx() != film.Width || bounds.Dy() != film.Height {
			t.Fatalf("frame %d dimensions = %v", index, bounds)
		}
		_, _, _, background := img.At(0, 0).RGBA()
		if background != 0 {
			t.Fatalf("background alpha = %d", background)
		}
		var leftPixels, rightPixels int
		for y := range film.Height {
			for x := range film.Width {
				_, _, _, alpha := img.At(x, y).RGBA()
				if alpha < 1<<15 {
					continue
				}
				if x < film.Width/2 {
					leftPixels++
				} else {
					rightPixels++
				}
			}
		}
		if index == 0 && (leftPixels == 0 || rightPixels != 0) ||
			index == 1 && (rightPixels == 0 || leftPixels != 0) {
			t.Errorf("frame %d opaque pixels: left %d, right %d", index, leftPixels, rightPixels)
		}
	}
}
