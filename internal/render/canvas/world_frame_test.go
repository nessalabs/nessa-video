package canvas

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/nessalabs/nessa-video/internal/render"
	"github.com/nessalabs/nessa-video/scene3d"
)

func TestOfflineWorldFrameKeepsBackgroundAndStageOverlay(t *testing.T) {
	cv, err := New()
	if err != nil {
		t.Fatal(err)
	}
	bounds := image.Rect(0, 0, 48, 24)
	w := scene3d.NewWorld()
	w.Background = color.RGBA{185, 87, 33, 255}
	layer := image.NewNRGBA(bounds)
	layer.SetNRGBA(5, 5, color.NRGBA{15, 47, 233, 255})
	frame := &render.List{
		W: 48, H: 24, World: w, WorldFrame: layer,
		Ops: []render.Op{{Kind: render.PathOp, M: render.Identity(), D: "M20 1H42V20H20Z", Draw: 1, Fill: color.NRGBA{34, 186, 112, 255}}},
	}
	dst := image.NewRGBA(bounds)
	if err := cv.Rasterize(frame, dst); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		x, y int
		want color.RGBA
	}{
		{0, 0, w.Background},
		{5, 5, color.RGBA{15, 47, 233, 255}},
		{30, 10, color.RGBA{34, 186, 112, 255}},
	} {
		if got := dst.RGBAAt(tc.x, tc.y); got != tc.want {
			t.Errorf("pixel (%d,%d) = %v, want %v", tc.x, tc.y, got, tc.want)
		}
	}
}

func TestOfflineBackdropMatchesNativeAtEveryCameraAngle(t *testing.T) {
	cv, err := New()
	if err != nil {
		t.Fatal(err)
	}
	w := scene3d.NewWorld()
	w.Backdrop = image.NewNRGBA(image.Rect(0, 0, 32, 16))
	for y := range 16 {
		for x := range 32 {
			w.Backdrop.SetNRGBA(x, y, color.NRGBA{uint8(x * 7), uint8(y * 13), 51, 255})
		}
	}
	w.Camera.Orbit = 122
	b := image.Rect(0, 0, 120, 60)
	for _, seconds := range []float64{0, .33, .98} {
		dst := image.NewRGBA(b)
		list := &render.List{W: 120, H: 60, World: w, Seconds: seconds}
		if err := cv.Rasterize(list, dst); err != nil {
			t.Fatal(err)
		}
		list.WorldFrame = image.NewNRGBA(b)
		offline := image.NewRGBA(b)
		if err := cv.Rasterize(list, offline); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(dst.Pix, offline.Pix) {
			t.Fatalf("native/offline sky mismatch at %.2fs", seconds)
		}
	}
}
