package main

import (
	"fmt"
	"math"

	"github.com/nessalabs/nessa-video/internal/app"
)

type screenInfo struct {
	Width  int    `json:"width_px"`
	Height int    `json:"height_px"`
	Aspect string `json:"aspect"`
	Origin string `json:"origin"`
	XAxis  string `json:"x_axis"`
	YAxis  string `json:"y_axis"`
}

func aspectRatio(width, height int) string {
	divisor, remainder := width, height
	for remainder != 0 {
		divisor, remainder = remainder, divisor%remainder
	}
	return fmt.Sprintf("%d:%d", width/divisor, height/divisor)
}

// The inspector supplies the positive dimensions of the authored viewport.
func inspectScreen(width, height int) screenInfo {
	return screenInfo{
		Width: width, Height: height, Aspect: aspectRatio(width, height),
		Origin: "top-left", XAxis: "right", YAxis: "down",
	}
}

func (s screenInfo) String() string {
	return fmt.Sprintf("screen %dx%d px (%s)  origin=%s  +x=%s +y=%s", s.Width, s.Height, s.Aspect, s.Origin, s.XAxis, s.YAxis)
}

type screenPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type pixelBounds struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type screenPosition struct {
	BoundsPX  pixelBounds `json:"bounds_px"`
	CenterPX  screenPoint `json:"center_px"`
	CenterPct screenPoint `json:"center_pct"`
}

// Positions describe the clipped, on-screen rectangle in continuous screen
// coordinates. An offscreen object's zero-area bounds have no screen center.
func (s screenInfo) position(o app.InspectionObject) *screenPosition {
	if o.Visibility != "in-frame" && o.Visibility != "partial" {
		return nil
	}
	b := o.Bounds
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	pixels := func(percent float64, extent int) float64 {
		return math.Round(percent/100*float64(extent)*10) / 10
	}
	return &screenPosition{
		BoundsPX: pixelBounds{
			X: pixels(b.X, s.Width), Y: pixels(b.Y, s.Height),
			W: pixels(b.W, s.Width), H: pixels(b.H, s.Height),
		},
		CenterPX:  screenPoint{pixels(cx, s.Width), pixels(cy, s.Height)},
		CenterPct: screenPoint{roundPercent(cx), roundPercent(cy)},
	}
}

func (p *screenPosition) String() string {
	if p == nil {
		return "no on-screen bounds"
	}
	b := p.BoundsPX
	return fmt.Sprintf("px(x,y,w,h)=%g,%g,%g,%g  center=%g,%g px (%g%%,%g%%)",
		b.X, b.Y, b.W, b.H, p.CenterPX.X, p.CenterPX.Y, p.CenterPct.X, p.CenterPct.Y)
}
