package scene3d

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"
)

func TestMotionTrailFollowsPastPositionsAndRespectsOpaqueGeometry(t *testing.T) {
	w := NewWorld()
	w.Camera = Camera{Eye: Vec{Z: 5}, FOV: 40}
	ball := NewObject(Primitive("sphere"))
	ball.At.Y = -1
	ball.Scale = Vec{.2, .2, .2}
	ball.Bounce = 2
	ball.Release = .4
	ball.Color = color.RGBA{255, 80, 30, 255}
	block := NewObject(Primitive("box"))
	block.At.Z = 1
	block.Scale = Vec{1, .4, .4}
	w.Objects = []Object{ball, block}

	var r Renderer
	frame := func(at, trail float64) *image.RGBA {
		w.Objects[0].Trail = trail
		img := image.NewRGBA(image.Rect(0, 0, 240, 180))
		if err := r.Draw(img, w, at); err != nil {
			t.Fatal(err)
		}
		return img
	}
	landing := ball.Release + math.Sqrt(2*ball.Bounce/w.Gravity)
	plain, trail := frame(landing, 0), frame(landing, .7)
	// The projected centre path is vertical. At the middle the raised box
	// hides it, at the bottom the ball hides it, and both sides of the box
	// should contain part of the streak.
	for _, tc := range []struct {
		y       int
		visible bool
	}{{52, true}, {90, false}, {126, true}, {139, false}} {
		changed := plain.RGBAAt(120, tc.y) != trail.RGBAAt(120, tc.y)
		if changed != tc.visible {
			t.Errorf("trail at y=%d visible=%v", tc.y, changed)
		}
	}
	if !bytes.Equal(frame(.3, 1).Pix, frame(.3, 0).Pix) {
		t.Fatal("trail appeared before release")
	}
	if !bytes.Equal(trail.Pix, frame(landing, .7).Pix) {
		t.Fatal("seeking changed the trail")
	}

	w.Cadence = StopMotion
	if !bytes.Equal(frame(1.01, .7).Pix, frame(1.07, .7).Pix) {
		t.Fatal("trail moved between held poses")
	}
	w.Gravity = 0
	if !bytes.Equal(frame(2, 1).Pix, frame(2, 0).Pix) {
		t.Fatal("stationary centre left a trail")
	}
}

func TestTrailOnlyDrawsItsVisibleCameraSpace(t *testing.T) {
	v := view{cx: 50, cy: 50, focal: 50}
	box := image.Rect(0, 0, 100, 100)
	seg := v.trailSegment(Vec{.075, 0, -1}, Vec{.2, 0, 1}, 0, 1, 3, box)
	if seg.bounds.Empty() || math.Abs(seg.a.q-1/near) > 1e-8 || seg.from <= 0 || seg.from >= 1 {
		t.Fatal("missing intersection with near plane", seg)
	}
	if !v.trailSegment(Vec{0, 0, -1}, Vec{1, 0, -2}, 0, 1, 3, box).bounds.Empty() {
		t.Fatal("trail behind the camera was visible")
	}
}

func TestTransparentWorldPreservesGeometryAndTrailAlpha(t *testing.T) {
	w := NewWorld()
	w.Camera = Camera{Eye: Vec{Z: 5}, FOV: 40}
	ball := NewObject(Primitive("sphere"))
	ball.Color = color.RGBA{255, 255, 255, 255}
	ball.Scale = Vec{.4, .4, .4}
	ball.Bounce = 1
	ball.Trail = 1
	w.Objects = []Object{ball}
	landing := math.Sqrt(2 * ball.Bounce / w.Gravity)
	opaque := picture(new(Renderer), w, landing)
	// The center matches the background color exactly. Its geometry must remain.
	w.Background = opaque.RGBAAt(80, 60)
	opaque = picture(new(Renderer), w, landing)
	layer := picture(&Renderer{TransparentBackground: true}, w, landing)
	if layer.RGBAAt(80, 60) != w.Background || layer.RGBAAt(0, 0) != (color.RGBA{}) {
		t.Fatal("background removal erased the model or left an opaque corner")
	}
	var trailPixels int
	for i := 0; i < len(layer.Pix); i += 4 {
		a := layer.Pix[i+3]
		if a == 255 {
			if !bytes.Equal(layer.Pix[i:i+4], opaque.Pix[i:i+4]) {
				t.Fatal("mesh pixels differ between transparent and opaque renders")
			}
		} else if a > 0 {
			trailPixels++
			for _, ch := range layer.Pix[i : i+3] {
				if ch > a {
					t.Fatal("trail is not premultiplied")
				}
			}
		}
	}
	if trailPixels == 0 {
		t.Fatal("motion trail did not survive clear-background rendering")
	}
}
