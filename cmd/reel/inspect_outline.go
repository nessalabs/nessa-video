package main

import (
	"image"
	"image/color"
	"math"

	"github.com/nessalabs/nessa-video/internal/app"
)

// Corner brackets keep the projected rectangle legible without laying a line
// across every bolt or material edge inside the selected component.
func drawInspectOutlines(tile *image.RGBA, objects []app.InspectionObject) {
	view := tile.Bounds()
	w, h := float64(view.Dx())/100, float64(view.Dy())/100
	preferredArm := min(12, max(3, min(view.Dx(), view.Dy())/36))
	cyan := color.RGBA{20, 235, 218, 255}
	shadow := color.RGBA{13, 58, 63, 255}
	for _, o := range objects {
		if o.Visibility != "partial" && o.Visibility != "in-frame" {
			continue
		}
		b := o.Bounds
		if b.W <= 0 || b.H <= 0 {
			continue
		}
		// Projected bounds are continuous. Include each covered pixel and
		// keep a box touching the right or bottom edge inside the thumbnail.
		rect := image.Rect(int(math.Floor(b.X*w)), int(math.Floor(b.Y*h)),
			int(math.Ceil((b.X+b.W)*w)), int(math.Ceil((b.Y+b.H)*h))).Add(view.Min).Intersect(view)
		if rect.Empty() {
			continue
		}
		short := min(rect.Dx(), rect.Dy())
		arm := min(preferredArm, max(1, short/4))
		type edge struct{ start, inward int }
		for _, col := range [2]edge{{rect.Min.X, 1}, {rect.Max.X - 1, -1}} {
			for _, row := range [2]edge{{rect.Min.Y, 1}, {rect.Max.Y - 1, -1}} {
				x, y, sx, sy := col.start, row.start, col.inward, row.inward
				for i := 0; i < arm; i++ {
					tile.SetRGBA(x+sx*i, y, cyan)
					tile.SetRGBA(x, y+sy*i, cyan)
					if arm >= 3 && i > 0 {
						tile.SetRGBA(x+sx*i, y+sy, shadow)
						tile.SetRGBA(x+sx, y+sy*i, shadow)
					}
				}
			}
		}
	}
}
