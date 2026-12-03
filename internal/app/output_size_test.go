package app

import (
	"math"
	"testing"

	"github.com/nessalabs/nessa-video/internal/render/canvas"
)

func TestDraftUsesScaledPixelsAndOriginalClock(t *testing.T) {
	const scene = "video \"draft\"\n  size 640x360 fps 30\nscene demo 2s\n  world bg=#FFFFFF\n    box color=#216987\n"
	cv, err := canvas.New()
	if err != nil {
		t.Fatal(err)
	}
	for _, scale := range []float64{.25, 1.5} {
		stills := Stills{Raster: cv, Measure: cv, Scale: &scale}
		frame, report, err := stills.RenderAt(scene, 1)
		if err != nil {
			t.Fatal(err)
		}
		bounds := frame.Bounds()
		if bounds.Dx() != int(640*scale) || bounds.Dy() != int(360*scale) || report.Seconds != 2 || report.FPS != 30 {
			t.Fatalf("incorrect bounds or time at scale %g: %v, %v", scale, bounds, report)
		}
		if frame.RGBAAt(bounds.Dx()/2, bounds.Dy()/2) == frame.RGBAAt(0, 0) {
			t.Fatal("expected the box at frame centre")
		}
	}
	for _, scale := range []float64{0, -1, math.NaN(), math.Inf(1), 1e30} {
		stills := Stills{Scale: &scale}
		if _, _, err := stills.RenderAt(scene, 1); err == nil {
			t.Fatalf("accepted --scale=%g", scale)
		}
	}
}
