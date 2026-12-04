package canvas

import (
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
