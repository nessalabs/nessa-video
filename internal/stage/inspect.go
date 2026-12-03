package stage

import (
	"math"

	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/layout"
	"github.com/nessalabs/nessa-video/internal/motion"
	"github.com/nessalabs/nessa-video/internal/render"
)

// InspectedElement describes a logical layout box in final frame pixels.
// Rect is unclipped and is zero for items with no visible layout. Generated
// heading and subtitle lines have ID, Kind and Label instead of an Element.
type InspectedElement struct {
	Element         *c.Element
	Rect            layout.Rect
	Hidden          bool
	ID, Kind, Label string
}

type frameInspection struct {
	visible  map[*c.Element]layout.Rect
	overlays []InspectedElement
}

func (p *painter) heading(id, text string, cx, baseline float64, t layout.Type) {
	if p.inspect != nil {
		label := layout.Plain(text)
		width := p.s.Measure.Measure(label, t.Font, t.Size)
		p.inspectLine(id, "heading", label, cx, baseline, width, t.Size)
	}
	p.runs(text, cx, baseline, t, p.s.col("ink-2"), p.s.col("hi"), render.Middle)
}

// Inspect2D samples the same painter as Frame, including live layout, opacity,
// camera motion, isolation and carries. Connectors have routes instead of
// layout boxes and are excluded. Source order makes the result deterministic.
func (s *Stage) Inspect2D(sc *c.Scene, lay layout.Result, m motion.Moment) []InspectedElement {
	inspection := &frameInspection{visible: make(map[*c.Element]layout.Rect)}
	s.frame(sc, lay, m, inspection)
	var result []InspectedElement
	sc.Root.Walk(func(e *c.Element) {
		if e == sc.Root || e.Edge != nil {
			return
		}
		r, visible := inspection.visible[e]
		result = append(result, InspectedElement{Element: e, Rect: r, Hidden: !visible})
	})
	return append(result, inspection.overlays...)
}

// All element, spotlight and glide matrices in the 2D painter use axis-
// aligned scale and translation. Retain off-screen coordinates for inspection.
func frameRect(m render.Affine, r layout.Rect) layout.Rect {
	x, y := apply(m, r.X, r.Y)
	right, bottom := apply(m, r.X+r.W, r.Y+r.H)
	return layout.Rect{X: math.Min(x, right), Y: math.Min(y, bottom), W: math.Abs(right - x), H: math.Abs(bottom - y)}
}

// Overlay text uses the measured width and an em-high logical line box.
// Suppress a run whose final opacity rounds to zero in the painter.
func (p *painter) inspectLine(id, kind, label string, cx, baseline, width, size float64) {
	if p.inspect != nil && p.opacity*255 >= .5 && width > 0 {
		r := layout.Rect{X: cx - width/2, Y: baseline - size*.8, W: width, H: size}
		p.inspect.overlays = append(p.inspect.overlays, InspectedElement{Rect: frameRect(p.m, r), ID: id, Kind: kind, Label: label})
	}
}
