package stage

import (
	"fmt"
	"image/color"
	"math"

	"github.com/nessalabs/nessa-video/internal/layout"
	"github.com/nessalabs/nessa-video/internal/render"
	"github.com/nessalabs/nessa-video/scene3d"
)

// swingCounters arranges labelled readings in rows below the apparatus.
// Returns the space to leave between the subtitle baseline and the footer.
func (p *painter) swingCounters(counters []scene3d.SwingCount, width, height float64) float64 {
	if len(counters) == 0 {
		return 0
	}
	const margin, gap, pad, swatch = 18., 12., 18., 17.
	label, number := p.opt.Type["caption"], p.opt.Type["caption"]
	number.Font, number.Size = "sans600", label.Size*1.25
	rowH := max(label.Size, number.Size) + 2*12
	available := width - 2*margin
	cellW := 235.
	readings := make([]string, len(counters))
	for i, c := range counters {
		unit := "swings"
		if c.Completed == 1 {
			unit = "swing"
		}
		readings[i] = fmt.Sprintf("%d %s", c.Completed, unit)
		labelW := p.s.Measure.Measure(c.Label, label.Font, label.Size)
		// Reserve the plural and two digits from the opening frame so the
		// cards stay still as the count switches between zero and one.
		numberW := max(p.s.Measure.Measure("88 swings", number.Font, number.Size), p.s.Measure.Measure(readings[i], number.Font, number.Size))
		cellW = max(cellW, 2*pad+swatch+2*gap+labelW+numberW)
	}
	cellW = min(available, cellW)
	cols := min(len(counters), max(1, int((available+gap)/(cellW+gap))))
	rows := (len(counters) + cols - 1) / cols
	footerH := float64(rows)*rowH + float64(rows-1)*gap
	top := height - margin - footerH
	panel, ink := p.s.col("panel"), p.s.col("ink")
	p.opacity = 1
	for i, c := range counters {
		row, col := i/cols, i%cols
		n := min(cols, len(counters)-row*cols)
		span := float64(n)*cellW + float64(n-1)*gap
		x := (width-span)/2 + float64(col)*(cellW+gap)
		y := top + float64(row)*(rowH+gap)
		d := rr(layout.Rect{X: x, Y: y, W: cellW, H: rowH}, 12)
		p.fill(d, panel)
		p.stroke(d, lerpColor(panel, ink, .20), false)
		p.fill(circle(x+pad+swatch/2, y+rowH/2, swatch/2), color.NRGBA{R: c.Color.R, G: c.Color.G, B: c.Color.B, A: 255})
		size := label
		remaining := cellW - 2*pad - swatch - 2*gap - p.s.Measure.Measure(readings[i], number.Font, number.Size)
		labelW := p.s.Measure.Measure(c.Label, label.Font, label.Size)
		if labelW > remaining {
			size.Size *= math.Max(0, remaining) / labelW
		}
		p.text(c.Label, x+pad+swatch+gap, y+rowH/2+.34*size.Size, size, ink, render.Start)
		p.text(readings[i], x+cellW-pad, y+rowH/2+.34*number.Size, number, ink, render.End)
	}
	return footerH + gap
}
