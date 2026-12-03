package main

import (
	"cmp"
	"fmt"
	"io"
	"math"
	"slices"
	"strings"

	"github.com/nessalabs/nessa-video/internal/app"
)

type inspectOverlap struct {
	A              string      `json:"a"`
	B              string      `json:"b"`
	APct           float64     `json:"a_pct"`
	BPct           float64     `json:"b_pct"`
	IntersectionPX pixelBounds `json:"intersection_px"`
}

type inspectOverlaps []inspectOverlap

// Overlap is measured on the viewport-clipped projection of the current
// selection. A plane in that selection participates like any other shape.
// An assembly and its own placed descendants describe the same geometry.
func findInspectOverlaps(objects []app.InspectionObject, screen screenInfo) inspectOverlaps {
	pairs := inspectOverlaps{}
	boxes := make([]*app.InspectionObject, 0, len(objects))
	left, top := math.Inf(1), math.Inf(1)
	var right, bottom, totalWidth, totalHeight float64
	for i := range objects {
		o := &objects[i]
		b := o.Bounds
		if (o.Visibility != "in-frame" && o.Visibility != "partial") || b.W <= 0 || b.H <= 0 {
			continue
		}
		boxes = append(boxes, o)
		left, right = min(left, b.X), max(right, b.X+b.W)
		top, bottom = min(top, b.Y), max(bottom, b.Y+b.H)
		totalWidth += b.W
		totalHeight += b.H
	}
	if len(boxes) < 2 {
		return pairs
	}
	// Sweep along the axis with the smaller mean box extent relative to its
	// occupied span. Both rows and columns of separated objects skip peers.
	vertical := totalHeight*(right-left) < totalWidth*(bottom-top)
	interval := func(b app.InspectionBounds) (float64, float64) {
		if vertical {
			return b.Y, b.Y + b.H
		}
		return b.X, b.X + b.W
	}
	slices.SortFunc(boxes, func(a, b *app.InspectionObject) int {
		startA, _ := interval(a.Bounds)
		startB, _ := interval(b.Bounds)
		return cmp.Compare(startA, startB)
	})
	for i, a := range boxes {
		_, end := interval(a.Bounds)
		for _, b := range boxes[i+1:] {
			start, _ := interval(b.Bounds)
			if start >= end {
				break
			}
			if pair, ok := screen.overlap(a, b); ok {
				pairs = append(pairs, pair)
			}
		}
	}
	// Stable pair ordering makes comparisons across animation frames useful,
	// including when the placements cross or the sweep changes axis.
	slices.SortFunc(pairs, func(a, b inspectOverlap) int {
		if n := cmp.Compare(a.A, b.A); n != 0 {
			return n
		}
		return cmp.Compare(a.B, b.B)
	})
	return pairs
}

func (screen screenInfo) overlap(a, b *app.InspectionObject) (inspectOverlap, bool) {
	if b.ID < a.ID {
		a, b = b, a
	}
	x, y := a.Bounds, b.Bounds
	left, top := max(x.X, y.X), max(x.Y, y.Y)
	w := min(x.X+x.W, y.X+y.W) - left
	h := min(x.Y+x.H, y.Y+y.H) - top
	if w <= inspectionEdgeTolerance(min(x.W, y.W)) || h <= inspectionEdgeTolerance(min(x.H, y.H)) {
		return inspectOverlap{}, false
	}
	if a.ID == b.ID || (a.Layer == "3d" && b.Layer == "3d" && strings.HasPrefix(b.ID, a.ID+"/")) {
		return inspectOverlap{}, false
	}
	px, py := float64(screen.Width)/100, float64(screen.Height)/100
	return inspectOverlap{
		A: a.ID, B: b.ID,
		APct: compactInspectionValue(100 * min(1, w/x.W) * min(1, h/x.H)),
		BPct: compactInspectionValue(100 * min(1, w/y.W) * min(1, h/y.H)),
		IntersectionPX: pixelBounds{
			X: compactInspectionValue(left * px), Y: compactInspectionValue(top * py),
			W: compactInspectionValue(w * px), H: compactInspectionValue(h * py),
		},
	}, true
}

func (pairs inspectOverlaps) WriteText(out io.Writer) {
	if len(pairs) == 0 {
		fmt.Fprintln(out, "  overlaps: none")
		return
	}
	fmt.Fprintf(out, "  overlaps: %d\n", len(pairs))
	for _, pair := range pairs {
		b := pair.IntersectionPX
		fmt.Fprintf(out, "    %s (%g%%) + %s (%g%%)  intersection px(x,y,w,h)=%g,%g,%g,%g\n",
			pair.A, pair.APct, pair.B, pair.BPct, b.X, b.Y, b.W, b.H)
	}
}
