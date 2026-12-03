package main

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/internal/app"
)

func overlapObject(id string, x, y, w, h float64) app.InspectionObject {
	return app.InspectionObject{ID: id, Layer: "3d", Visibility: "in-frame", Bounds: app.InspectionBounds{X: x, Y: y, W: w, H: h}}
}

func TestInspectOverlapsMeasuresEachClippedBox(t *testing.T) {
	large := overlapObject("3d/housing", 0, 10, 60, 40)
	large.Visibility = "partial"
	small := overlapObject("3d/port", 40, 30, 40, 25)
	objects := []app.InspectionObject{small, large}
	screen := inspectScreen(1000, 500)
	got := findInspectOverlaps(objects, screen)
	want := inspectOverlap{A: large.ID, B: small.ID, APct: 16.67, BPct: 40, IntersectionPX: pixelBounds{400, 150, 200, 100}}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("pair and shares: got %+v, want %+v", got, want)
	}
	// The pair keeps the same IDs and shares if the camera swaps their order.
	slices.Reverse(objects)
	if again := findInspectOverlaps(objects, screen); !slices.Equal(got, again) {
		t.Fatalf("input order changed the report: %+v", again)
	}
	var out bytes.Buffer
	got.WriteText(&out)
	if s := out.String(); !strings.Contains(s, "16.67%") || !strings.Contains(s, "40%") || !strings.Contains(s, "400,150,200,100") {
		t.Fatal("missing coverage or intersection", s)
	}
}

func TestInspectOverlapsRequiresPositiveAreaAndIndependentObjects(t *testing.T) {
	base := overlapObject("3d/part-1", 10, 10, 20, 20)
	for _, other := range []app.InspectionObject{
		overlapObject("3d/touches-x", 30, 10, 5, 5),
		overlapObject("3d/touches-y", 10, math.Nextafter(30, 0), 5, 5),
		overlapObject("3d/above", 10, 0, 5, 5),
		overlapObject("3d/empty", 10, 10, 0, 1),
		overlapObject("3d/part-1/port-1/bolt-4", 12, 12, 2, 2),
	} {
		pairs := findInspectOverlaps([]app.InspectionObject{other, base}, inspectScreen(800, 800))
		if len(pairs) != 0 {
			t.Fatalf("unexpected overlap: %+v", pairs)
		}
	}
	hidden := overlapObject("3d/hidden", 11, 11, 2, 2)
	for _, status := range []string{"hidden", "offscreen"} {
		hidden.Visibility = status
		got := findInspectOverlaps([]app.InspectionObject{hidden, base}, inspectScreen(800, 800))
		payload, err := json.Marshal(got)
		var out bytes.Buffer
		got.WriteText(&out)
		if err != nil || string(payload) != "[]" || !strings.Contains(out.String(), "none") {
			t.Fatalf("%s should have no overlaps: %s %s %v", status, payload, out.String(), err)
		}
	}
	// The ordinal prefix alone does not make two placements relatives.
	plate := overlapObject("3d/part-10", 12, 12, 8, 8)
	plate.Kind = "plane"
	got := findInspectOverlaps([]app.InspectionObject{base, plate}, inspectScreen(800, 800))
	if len(got) != 1 || got[0].APct != 16 || got[0].BPct != 100 {
		t.Fatalf("unrelated contained plane: %+v", got)
	}
}

func TestInspectOverlapsRetainsSubpixelIntersections(t *testing.T) {
	base := overlapObject("3d/a", 0, 0, 10, 2)
	sliver := overlapObject("3d/b", 9.999999, 0, 10, 2)
	got := findInspectOverlaps([]app.InspectionObject{sliver, base}, inspectScreen(800, 600))
	if len(got) != 1 || got[0].APct <= 0 || got[0].BPct <= 0 || got[0].IntersectionPX.W <= 0 {
		t.Fatalf("lost positive subpixel intersection: %+v", got)
	}
}
