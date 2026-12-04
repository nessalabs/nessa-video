package scene3d

import (
	"image"
	"image/color"
	"testing"
)

func TestStudioWoodBreaksUpRepeatedBands(t *testing.T) {
	w := NewWorld()
	w.Style, w.Camera = Studio, Camera{Eye: Vec{Z: 4}, FOV: 40}
	board := NewObject(Primitive("box"))
	board.Scale, board.Color, board.Finish = Vec{2, 2, .1}, color.RGBA{65, 118, 155, 255}, "wood"
	w.Objects = []Object{board}
	r := &Renderer{}
	panel := func() *image.RGBA {
		t.Helper()
		img := image.NewRGBA(image.Rect(0, 0, 512, 512))
		if err := r.Draw(img, w, 0); err != nil {
			t.Fatal(err)
		}
		return img
	}
	first := panel()
	// At this distance the old sinusoidal grain repeats about every 21
	// pixels. Check many cross-grain profiles on the flat face, away from
	// edges. Returning to the same stripe should not erase most variation.
	difference := func(dy int) int {
		total := 0
		for x := 145; x < 375; x += 9 {
			for y := 145; y < 345; y++ {
				d := int(first.RGBAAt(x, y).G) - int(first.RGBAAt(x, y+dy).G)
				total += max(d, -d)
			}
		}
		return total
	}
	half, whole := difference(10), difference(21)
	if half == 0 || whole*2 < half {
		t.Fatalf("grain repeated across the board: half-period difference %d, full-period %d", half, whole)
	}
	// Track a moving board with the same camera pose relative to it. Its
	// fibers should stay on the same surface points.
	shift := Vec{4, -2, 1}
	w.Objects[0].At = shift
	w.Camera.Eye, w.Camera.Target = w.Camera.Eye.add(shift), w.Camera.Target.add(shift)
	moved := panel()
	for y := 150; y < 365; y += 4 {
		for x := 150; x < 365; x += 4 {
			if first.RGBAAt(x, y) != moved.RGBAAt(x, y) {
				t.Fatalf("grain slid on the board at pixel (%d,%d)", x, y)
			}
		}
	}
}

func TestStudioWoodFiltersUnresolvedFibers(t *testing.T) {
	w := NewWorld()
	w.Style, w.Light = Studio, Vec{Z: 1}
	board := NewObject(Primitive("box"))
	board.Color, board.Finish = color.RGBA{65, 118, 155, 255}, "wood"
	w.Objects = []Object{board}
	r := &Renderer{}
	// Slide a large board parallel to its front face. The light, view and
	// silhouette at the sampled pixels stay fixed, so a difference comes
	// from the grain. At a distance many fibers fit within a single pixel.
	change := func(distance, size float64) int {
		w.Camera = Camera{Eye: Vec{Z: distance}, FOV: 40}
		w.Objects[0].Scale = Vec{size, size, .1}
		w.Objects[0].At.Y = 0
		first := studioFrame(t, r, w, 0)
		w.Objects[0].At.Y = .213
		second := studioFrame(t, r, w, 0)
		total := 0
		for y := 35; y < 85; y++ {
			for x := 55; x < 105; x++ {
				d := int(first.RGBAAt(x, y).G) - int(second.RGBAAt(x, y).G)
				total += max(d, -d)
			}
		}
		return total
	}
	near, far := change(1.5, 2), change(100, 100)
	if near < 2500 || far > near/10 {
		t.Fatalf("expected resolved fibers up close and filtered grain at distance: near %d, far %d", near, far)
	}
}
