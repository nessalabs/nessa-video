package main

import (
	"image"
	"image/color"
	"math"
)

// Visit the union of the pairwise intersections, mapped from authored pixels
// to preview cells. Scanline events avoid repainting a dense stack of boxes
// once for every pair. Coverage includes any cell touched by positive area.
func visitOverlapCells(size image.Point, overlaps inspectOverlaps, screen screenInfo, visit func(x, y int)) {
	if len(overlaps) == 0 || size.X <= 0 || size.Y <= 0 {
		return
	}
	type span struct{ left, right, delta int }
	events := make([][]span, size.Y+1)
	sx := float64(size.X) / float64(screen.Width)
	sy := float64(size.Y) / float64(screen.Height)
	viewport := image.Rectangle{Max: size}
	for _, pair := range overlaps {
		b := pair.IntersectionPX
		rect := image.Rect(int(math.Floor(b.X*sx)), int(math.Floor(b.Y*sy)),
			int(math.Ceil((b.X+b.W)*sx)), int(math.Ceil((b.Y+b.H)*sy))).Intersect(viewport)
		if !rect.Empty() {
			events[rect.Min.Y] = append(events[rect.Min.Y], span{rect.Min.X, rect.Max.X, 1})
			events[rect.Max.Y] = append(events[rect.Max.Y], span{rect.Min.X, rect.Max.X, -1})
		}
	}
	edges := make([]int, size.X+1)
	for y := range size.Y {
		for _, e := range events[y] {
			edges[e.left] += e.delta
			edges[e.right] -= e.delta
		}
		active := 0
		for x := range size.X {
			active += edges[x]
			if active > 0 {
				visit(x, y)
			}
		}
	}
}

func markOverlapCells(grid [][]byte, overlaps inspectOverlaps, screen screenInfo) {
	visitOverlapCells(image.Pt(len(grid[0]), len(grid)), overlaps, screen, func(x, y int) {
		// Preserve the instance letters and numbers used by the legend.
		c := grid[y][x]
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '*') {
			grid[y][x] = '!'
		}
	})
}

func drawOverlapHatches(tile *image.RGBA, overlaps inspectOverlaps, screen screenInfo) {
	b := tile.Bounds()
	red := color.RGBA{R: 229, G: 62, B: 64, A: 255}
	visitOverlapCells(b.Size(), overlaps, screen, func(x, y int) {
		if (x+y)%9 < 2 {
			tile.SetRGBA(b.Min.X+x, b.Min.Y+y, red)
		}
	})
}
