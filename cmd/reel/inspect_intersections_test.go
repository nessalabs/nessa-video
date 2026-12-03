package main

import (
	"image"
	"testing"
)

func TestOverlapMaskPaintsUnionOnceAtScaledSize(t *testing.T) {
	screen := inspectScreen(80, 40)
	overlaps := inspectOverlaps{
		{IntersectionPX: pixelBounds{X: 10, Y: 10, W: 30, H: 15}},
		{IntersectionPX: pixelBounds{X: 20, Y: 20, W: 25, H: 20}},
	}
	visits := make(map[image.Point]int)
	visitOverlapCells(image.Pt(8, 4), overlaps, screen, func(x, y int) {
		visits[image.Pt(x, y)]++
	})
	// The first rectangle covers rows 1,2 and columns 1..3. The second
	// covers rows 2,3 and columns 2..4, including fractional edge cells.
	for y := range 4 {
		for x := range 8 {
			want := 0
			if (x >= 1 && x <= 3 && y >= 1 && y <= 2) || (x >= 2 && x <= 4 && y >= 2) {
				want = 1
			}
			if got := visits[image.Pt(x, y)]; got != want {
				t.Fatalf("cell %d,%d visited %d times; want %d", x, y, got, want)
			}
		}
	}
}
