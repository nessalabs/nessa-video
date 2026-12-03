package main

import (
	"image"
	"image/color"
	"testing"

	"github.com/nessalabs/nessa-video/internal/app"
)

func TestFocusOutlineMarksOnlyTheCornersOfTheClippedBox(t *testing.T) {
	sheet := image.NewRGBA(image.Rect(0, 0, 128, 100))
	tile := sheet.SubImage(image.Rect(11, 7, 111, 87)).(*image.RGBA)
	// A fractional left edge covers screen pixel 20. The right and bottom
	// edges coincide with the tile's exclusive maximum.
	bounds := app.InspectionBounds{X: 20.4, Y: 25, W: 79.6, H: 75}
	drawInspectOutlines(tile, []app.InspectionObject{
		{Visibility: "partial", Bounds: bounds},
		{Visibility: "hidden", Bounds: app.InspectionBounds{W: 5, H: 5}},
		{Visibility: "offscreen"},
	})
	cyan := color.RGBA{20, 235, 218, 255}
	for _, p := range []image.Point{{31, 27}, {110, 27}, {31, 86}, {110, 86}, {32, 27}, {31, 28}} {
		if got := sheet.RGBAAt(p.X, p.Y); got != cyan {
			t.Errorf("bracket %v: got %v", p, got)
		}
	}
	for _, p := range []image.Point{{30, 27}, {111, 86}, {110, 87}, {70, 27}, {70, 55}, {11, 7}} {
		if got := sheet.RGBAAt(p.X, p.Y); got.A != 0 {
			t.Errorf("unexpected ink at %v: %v", p, got)
		}
	}
}

func TestFocusOutlineFitsSubpixelBounds(t *testing.T) {
	tile := image.NewRGBA(image.Rect(0, 0, 100, 100))
	drawInspectOutlines(tile, []app.InspectionObject{
		{Visibility: "in-frame", Bounds: app.InspectionBounds{X: 10.3, Y: 20.7, W: 0.1, H: 0.1}},
	})
	for y := range tile.Bounds().Dy() {
		for x := range tile.Bounds().Dx() {
			if marked := tile.RGBAAt(x, y).A != 0; marked != (x == 10 && y == 20) {
				t.Fatalf("unexpected pixel at (%d,%d), marked=%v", x, y, marked)
			}
		}
	}
}
