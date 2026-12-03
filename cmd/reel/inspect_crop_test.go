package main

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/internal/app"
)

func TestInspectCropMeasuresTheAreaAndSidesRemovedByEachRectangle(t *testing.T) {
	screen := inspectScreen(2000, 1000)
	guides, err := parseInspectGuides("golden,square,safe", screen.Width, screen.Height)
	if err != nil {
		t.Fatal(err)
	}
	objects := []app.InspectionObject{
		{ID: "left", Visibility: "in-frame", Bounds: app.InspectionBounds{X: 20, Y: 2, W: 20, H: 8}},
		{ID: "fits", Visibility: "in-frame", Bounds: app.InspectionBounds{X: 30, Y: 20, W: 30, H: 60}},
		{ID: "partial", Visibility: "partial", Bounds: app.InspectionBounds{X: 0, Y: 40, W: 2, H: 10}},
		{ID: "transparent", Visibility: "hidden", Bounds: app.InspectionBounds{X: 20, Y: 40, W: 10, H: 10}},
		{ID: "away", Visibility: "offscreen"},
	}
	rows := inspectCrops(objects, guides, screen)
	if len(rows) != 9 {
		t.Fatalf("expected 3 objects × 3 crop rectangles, got %d", len(rows))
	}
	left, fits, partial := rows[0], rows[1], rows[2]
	if left.Guide != "square" || left.ID != "left" || left.Status != "cut" ||
		left.CutPct != 25 || left.RetainedPct != 75 || left.CutPX == nil || *left.CutPX != (cropEdges{Left: 100}) {
		t.Fatalf("wrong left crop: %+v", left)
	}
	if fits.Status != "inside" || fits.RetainedPct != 100 || fits.CutPct != 0 || fits.ClearancePX == nil ||
		*fits.ClearancePX != 100 || fits.CutPX != nil {
		t.Fatalf("wrong fitting crop: %+v", fits)
	}
	if partial.Status != "outside" || !partial.ViewportClipped || partial.RetainedPct != 0 ||
		partial.CutPct != 100 || partial.CutPX == nil || *partial.CutPX != (cropEdges{Left: 40}) {
		t.Fatalf("outside should lose the width of its clipped box: %+v", partial)
	}
	if rows[3].Guide != "safe/action" || rows[3].CutPct != 37.5 || rows[3].CutPX.Top != 30 ||
		rows[6].Guide != "safe/title" || rows[6].Status != "outside" {
		t.Fatal("safe rectangles lost their independent extents", rows)
	}
	var out bytes.Buffer
	writeInspectCrops(&out, rows)
	for _, need := range []string{"crop square  left  cut", "left=100px", "clearance=100px", "(viewport-clipped box)"} {
		if !strings.Contains(out.String(), need) {
			t.Fatalf("missing %q in %s", need, &out)
		}
	}
	j, err := json.Marshal(partial)
	if err != nil || !strings.Contains(string(j), `"cut_px":{"left":40}`) ||
		!strings.Contains(string(j), `"viewport_clipped":true`) {
		t.Fatal("missing numeric crop evidence in JSON", string(j), err)
	}
	if got := inspectCrops(nil, guides, screen); got == nil || len(got) != 0 {
		t.Fatal("expected an empty, requested crop report", got)
	}
	if got := inspectCrops(objects, guides[:1], screen); got != nil {
		t.Fatal("a grid has no crop diagnostics", got)
	}
}

func TestInspectCropAtSharedEdgesAndCorners(t *testing.T) {
	screen := inspectScreen(500, 1000)
	// A square crop in a portrait frame cuts along the vertical axis.
	portraitGuides, _ := parseInspectGuides("square", screen.Width, screen.Height)
	portal := app.InspectionObject{ID: "portal", Visibility: "in-frame", Bounds: app.InspectionBounds{X: 20, Y: 20, W: 60, H: 60}}
	got := inspectCrops([]app.InspectionObject{portal}, portraitGuides, screen)[0]
	if got.CutPct != 16.67 || got.RetainedPct != 83.33 || *got.CutPX != (cropEdges{Top: 50, Bottom: 50}) {
		t.Fatal("incorrect portrait crop", got)
	}

	rect := inspectGuideRect{Left: 25, Top: 25, Right: 75, Bottom: 75}
	portal.Bounds = app.InspectionBounds{X: 20, Y: 20, W: 10, H: 10}
	cut := measureCrop(portal, "square", rect, screen)
	if cut.CutPct != 75 || cut.RetainedPct != 25 || *cut.CutPX != (cropEdges{Left: 25, Top: 50}) {
		t.Fatalf("corner area counted twice: %+v", cut)
	}
	portal.Bounds = app.InspectionBounds{X: 15, Y: 25, W: math.Nextafter(10, 11), H: 20}
	cut = measureCrop(portal, "square", rect, screen)
	if cut.Status != "outside" || cut.CutPct != 100 {
		t.Fatalf("an edge touches with zero intersection area: %+v", cut)
	}
	portal.Bounds = app.InspectionBounds{X: math.Nextafter(25, 24), Y: 25, W: 10, H: 20}
	cut = measureCrop(portal, "square", rect, screen)
	if cut.Status != "inside" || cut.ClearancePX == nil || *cut.ClearancePX != 0 {
		t.Fatalf("false cut at the inside edge: %+v", cut)
	}
	portal.Bounds.X = 25 - .00000001
	cut = measureCrop(portal, "square", rect, screen)
	if cut.Status != "cut" || cut.CutPct <= 0 || cut.CutPct >= .01 || cut.RetainedPct == 100 || cut.CutPX.Left <= 0 {
		t.Fatalf("small positive cuts need positive percentage and width: %+v", cut)
	}
}
