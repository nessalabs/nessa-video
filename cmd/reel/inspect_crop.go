package main

import (
	"fmt"
	"io"
	"math"
	"strconv"

	"github.com/nessalabs/nessa-video/internal/app"
)

type cropEdges struct {
	Left   float64 `json:"left,omitempty"`
	Top    float64 `json:"top,omitempty"`
	Right  float64 `json:"right,omitempty"`
	Bottom float64 `json:"bottom,omitempty"`
}

type inspectCrop struct {
	ID              string     `json:"id"`
	Guide           string     `json:"guide"`
	Status          string     `json:"status"`
	RetainedPct     float64    `json:"retained_pct"`
	CutPct          float64    `json:"cut_pct"`
	CutPX           *cropEdges `json:"cut_px,omitempty"`
	ClearancePX     *float64   `json:"clearance_px,omitempty"`
	ViewportClipped bool       `json:"viewport_clipped,omitempty"`
}

// Coordinates independently converted to viewport percentages can differ by
// several ULPs at a shared edge. Keep the tolerance below a billionth of the
// smaller extent when checking very small boxes.
func inspectionEdgeTolerance(extent float64) float64 {
	return min(1e-12, extent*1e-9)
}

// Preserve nonzero subpixel cuts at the precision the inspector reports.
func compactInspectionValue(value float64) float64 {
	rounded := math.Round(value*100) / 100
	if rounded == 0 && value != 0 {
		small, _ := strconv.ParseFloat(strconv.FormatFloat(value, 'g', 2, 64), 64)
		return small
	}
	return rounded
}

// Split the object's projected interval into the lengths removed at either
// side and the length inside the crop. A disjoint interval loses its entire
// extent; the distance between the two intervals is empty space.
func cropAxis(start, extent, low, high float64) (before, retained, after float64) {
	end := start + extent
	tol := inspectionEdgeTolerance(min(extent, high-low))
	if end <= low+tol {
		return extent, 0, 0
	}
	if start >= high-tol {
		return 0, 0, extent
	}
	if start < low-tol {
		before = low - start
	}
	if end > high+tol {
		after = end - high
	}
	if before == 0 && after == 0 {
		return 0, extent, 0
	}
	return before, min(high, end) - max(start, low), after
}

func inspectCrops(objects []app.InspectionObject, guides inspectGuides, screen screenInfo) []inspectCrop {
	var crops []inspectCrop
	for _, g := range guides {
		for _, rect := range g.Rectangles {
			if crops == nil {
				crops = []inspectCrop{} // Distinguish an empty sample from unrequested diagnostics.
			}
			name := g.Name
			if g.Name == "safe" {
				name += "/" + rect.Name
			}
			for _, o := range objects {
				if (o.Visibility == "in-frame" || o.Visibility == "partial") && o.Bounds.W > 0 && o.Bounds.H > 0 {
					crops = append(crops, measureCrop(o, name, rect, screen))
				}
			}
		}
	}
	return crops
}

func measureCrop(o app.InspectionObject, guide string, rect inspectGuideRect, screen screenInfo) inspectCrop {
	b := o.Bounds
	sx, sy := float64(screen.Width)/100, float64(screen.Height)/100
	l, w, r := cropAxis(b.X, b.W, rect.Left, rect.Right)
	t, h, bottom := cropAxis(b.Y, b.H, rect.Top, rect.Bottom)
	row := inspectCrop{ID: o.ID, Guide: guide, ViewportClipped: o.Visibility == "partial"}
	if l+r+t+bottom == 0 {
		row.Status, row.RetainedPct = "inside", 100
		clearance := compactInspectionValue(max(0, min((b.X-rect.Left)*sx, (rect.Right-b.X-b.W)*sx,
			(b.Y-rect.Top)*sy, (rect.Bottom-b.Y-b.H)*sy)))
		row.ClearancePX = &clearance
		return row
	}
	row.CutPX = &cropEdges{compactInspectionValue(l * sx), compactInspectionValue(t * sy),
		compactInspectionValue(r * sx), compactInspectionValue(bottom * sy)}
	if w == 0 || h == 0 {
		row.Status, row.CutPct = "outside", 100
		return row
	}
	row.Status = "cut"
	// Sum disjoint strips. Subtracting two nearly equal areas would erase
	// cuts on shapes very close to the crop edge.
	cut := 100 * ((l+r)/b.W + (w/b.W)*((t+bottom)/b.H))
	keep := 100 * (w / b.W) * (h / b.H)
	row.CutPct, row.RetainedPct = compactInspectionValue(cut), compactInspectionValue(keep)
	if row.CutPct == 100 && row.RetainedPct > 0 {
		row.CutPct = 100 - row.RetainedPct
	}
	if row.RetainedPct == 100 && row.CutPct > 0 {
		row.RetainedPct = 100 - row.CutPct
	}
	return row
}

func writeInspectCrops(out io.Writer, crops []inspectCrop) {
	for _, c := range crops {
		fmt.Fprintf(out, "  crop %s  %s  %s  box retained=%g%% cut=%g%%", c.Guide, c.ID, c.Status, c.RetainedPct, c.CutPct)
		if c.ClearancePX != nil {
			fmt.Fprintf(out, "  clearance=%gpx", *c.ClearancePX)
		}
		if edges := c.CutPX; edges != nil {
			if edges.Left > 0 {
				fmt.Fprintf(out, "  left=%gpx", edges.Left)
			}
			if edges.Top > 0 {
				fmt.Fprintf(out, "  top=%gpx", edges.Top)
			}
			if edges.Right > 0 {
				fmt.Fprintf(out, "  right=%gpx", edges.Right)
			}
			if edges.Bottom > 0 {
				fmt.Fprintf(out, "  bottom=%gpx", edges.Bottom)
			}
		}
		if c.ViewportClipped {
			fmt.Fprint(out, "  (viewport-clipped box)")
		}
		fmt.Fprintln(out)
	}
}
