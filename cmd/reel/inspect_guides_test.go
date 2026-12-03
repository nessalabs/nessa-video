package main

import (
	"bytes"
	"encoding/json"
	"image"
	"math"
	"strings"
	"testing"
)

func TestInspectGuideCoordinates(t *testing.T) {
	for _, size := range []struct {
		w, h int
		x, y float64
	}{
		{1920, 1080, 21.875, 0},
		{1080, 1920, 0, 21.875},
		{512, 512, 0, 0},
	} {
		guides, err := parseInspectGuides("square, thirds,golden,center,safe,diagonals,square", size.w, size.h)
		if err != nil || len(guides) != 6 {
			t.Fatalf("guides=%v err=%v", guides, err)
		}
		r := guides[0].Rectangles[0]
		if r.Left != size.x || r.Right != 100-size.x || r.Top != size.y || r.Bottom != 100-size.y {
			t.Errorf("wrong square at %dx%d: %+v", size.w, size.h, r)
		}
		if guides[1].X[0] != 100.0/3 || guides[3].Y[0] != 50 || math.Abs(guides[2].Y[0]-38.1966) > 0.0001 {
			t.Errorf("wrong composition grids: %+v", guides[1:4])
		}
		safe := guides[4].Rectangles
		if safe[0] != (inspectGuideRect{"action", 5, 5, 95, 95}) || safe[1] != (inspectGuideRect{"title", 10, 10, 90, 90}) {
			t.Errorf("wrong safe margins: %+v", safe)
		}
		j, err := json.Marshal(guides)
		if err != nil || !bytes.Contains(j, []byte(`"segments":[[0,0,100,100],[0,100,100,0]]`)) {
			t.Errorf("missing guide segments: %s (err=%v)", j, err)
		}
		var out strings.Builder
		guides.WriteText(&out)
		if !strings.Contains(out.String(), "x=38.2,61.8  y=38.2,61.8") ||
			!strings.Contains(out.String(), "action=(5,5)..(95,95)  title=(10,10)..(90,90)") {
			t.Errorf("unexpected text coordinates: %s", out.String())
		}
	}
}

func TestInspectGuideSamplesMatchInASCIIAndImage(t *testing.T) {
	for _, name := range []string{"square", "thirds", "golden", "safe", "center", "diagonals"} {
		guides, err := parseInspectGuides(name, 40, 25)
		if err != nil {
			t.Fatal(err)
		}
		// Contact sheets can pass a subimage whose origin is its tile position.
		img := image.NewRGBA(image.Rect(0, 0, 55, 36))
		tile := image.Rect(3, 6, 43, 31)
		grid := make([][]byte, tile.Dy())
		for i := range grid {
			grid[i] = bytes.Repeat([]byte{' '}, tile.Dx())
		}
		guides.DrawImage(img.SubImage(tile).(*image.RGBA))
		guides.DrawASCII(grid)
		pixels := 0
		for y := range img.Bounds().Dy() {
			for x := range img.Bounds().Dx() {
				painted := img.RGBAAt(x, y).A != 0
				marked := image.Pt(x, y).In(tile) && grid[y-tile.Min.Y][x-tile.Min.X] == guides[0].Mark[0]
				if painted != marked {
					t.Fatalf("%s disagrees on cell %d,%d", name, x, y)
				}
				if painted {
					pixels++
				}
			}
		}
		if pixels == 0 {
			t.Fatalf("%s empty", name)
		}
		if name == "square" && (grid[0][7] != '#' || grid[0][32] != '#' || grid[0][6] != ' ' || grid[1][9] != ' ') {
			t.Fatal("square missing or misplaced")
		}
	}
}

func TestInspectGuideInput(t *testing.T) {
	if guides, err := parseInspectGuides("", 1920, 1080); err != nil || len(guides) > 0 {
		t.Fatalf("unexpected defaults: %v, %v", guides, err)
	}
	for _, s := range []string{"triangle", "thirds,,square", ",center", "safe,"} {
		if _, err := parseInspectGuides(s, 30, 20); err == nil {
			t.Errorf("accepted invalid guides %q", s)
		}
	}
}

func TestCenteredCropRatiosUseAuthoredPixelsAndShareEquivalentGuides(t *testing.T) {
	for _, tc := range []struct {
		w, h int
		spec string
		want inspectGuideRect
	}{
		{1920, 1080, "8:10", inspectGuideRect{"4:5", 27.5, 0, 72.5, 100}},
		{1080, 1920, "5:4", inspectGuideRect{"5:4", 0, 27.5, 100, 72.5}},
		{1920, 1080, "16:9", inspectGuideRect{"16:9", 0, 0, 100, 100}},
	} {
		got, err := inspectGuides(nil).withCrop(tc.spec, tc.w, tc.h)
		if err != nil || len(got) != 1 || got[0].Rectangles[0] != tc.want {
			t.Fatalf("crop %s in %dx%d: got %+v (%v)", tc.spec, tc.w, tc.h, got, err)
		}
	}
	guides, err := parseInspectGuides("golden,square", 1280, 720)
	if err != nil {
		t.Fatal(err)
	}
	got, err := guides.withCrop("1080:1080", 1280, 720)
	if err != nil || len(got) != 2 || got[1].Name != "square" {
		t.Fatalf("duplicate square guide: %+v, %v", got, err)
	}
}
