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
