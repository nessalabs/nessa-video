package scene3d

import (
	"image"
	"image/color"
	"testing"
)

func TestSoftShadowSurvivesTranslationAlongLightAxis(t *testing.T) {
	w := NewWorld()
	w.Style, w.Light, w.ShadowSoftness = Studio, Vec{Y: 1}, .28
	floor, panel := NewObject(Primitive("plane")), NewObject(Primitive("plane"))
	floor.Scale, floor.Color = Vec{5, 1, 5}, color.RGBA{200, 200, 200, 255}
	panel.Scale = Vec{2, 1, 2}
	w.Objects = []Object{floor, panel}
	r := &Renderer{EnablePicking: true}
	for _, height := range []float64{0, 100} {
		// The target stays put, so the pair remains centered in the same
		// six-metre footprint regardless of its distance along the light axis.
		w.Camera = Camera{Eye: Vec{0, height + 4, 6}, FOV: 130}
		w.Objects[0].At.Y, w.Objects[1].At.Y = height, height+.7
		render := func(span float64) *image.RGBA {
			t.Helper()
			w.ShadowSpan = span
			img := image.NewRGBA(image.Rect(0, 0, 256, 256))
			if err := r.Draw(img, w, 0); err != nil {
				t.Fatal(err)
			}
			return img
		}
		lit, shadow := render(0), render(6)
		minRatio := 1.
		for y := range lit.Rect.Dy() {
			for x := range lit.Rect.Dx() {
				id, visible := r.ObjectAt(x, y)
				if visible && id == 0 {
					base, shaded := lit.RGBAAt(x, y).R, shadow.RGBAAt(x, y).R
					if base > 0 {
						minRatio = min(minRatio, float64(shaded)/float64(base))
					}
				}
			}
		}
		if minRatio > .55 {
			t.Errorf("receiver at height %.0f lost the shadow core: darkest visible floor sample is %.0f%% as bright as the unshadowed floor", height, 100*minRatio)
		}
	}
}
