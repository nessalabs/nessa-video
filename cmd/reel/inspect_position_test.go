package main

import (
	"testing"

	"github.com/nessalabs/nessa-video/internal/app"
)

func TestInspectScreenPositionUsesTheAuthoredViewport(t *testing.T) {
	screen := inspectScreen(540, 960)
	if text := screen.String(); text != "screen 540x960 px (9:16)  origin=top-left  +x=right +y=down" {
		t.Fatal(text)
	}
	part := app.InspectionObject{Visibility: "in-frame", Bounds: app.InspectionBounds{X: 25, Y: 10, W: 50, H: 30}}
	got := screen.position(part)
	want := screenPosition{
		BoundsPX: pixelBounds{X: 135, Y: 96, W: 270, H: 288},
		CenterPX: screenPoint{270, 240}, CenterPct: screenPoint{50, 25},
	}
	if got == nil || *got != want {
		t.Fatalf("position: %+v, want %+v", got, want)
	}
	if text := got.String(); text != "px(x,y,w,h)=135,96,270,288  center=270,240 px (50%,25%)" {
		t.Fatal(text)
	}
}

func TestInspectScreenPositionUsesClippedBoundsBeforeRounding(t *testing.T) {
	screen := inspectScreen(4000, 2000)
	// The left portion extends outside the viewport. The app has already
	// clipped the box and preserves subpixel precision as viewport percentages.
	part := app.InspectionObject{Visibility: "partial", Bounds: app.InspectionBounds{X: 0, Y: 50, W: 3.0048, H: 50}}
	position := screen.position(part)
	if position == nil || position.BoundsPX.W != 120.2 || position.CenterPX != (screenPoint{60.1, 1500}) {
		t.Fatalf("clipped position: %+v", position)
	}
	for _, status := range []string{"offscreen", "hidden"} {
		part.Visibility = status
		if got := screen.position(part); got != nil || got.String() != "no on-screen bounds" {
			t.Errorf("%s: %v", status, got)
		}
	}
}
