package scene3d

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestSoftShadowWidensWithBlockerHeight(t *testing.T) {
	w := NewWorld()
	w.Style, w.ShadowSpan = Studio, 6
	w.Camera = Camera{Eye: Vec{0, 5, 6}, FOV: 36}
	w.Light = Vec{0, 1, -.8}
	floor, panel := NewObject(Primitive("plane")), NewObject(Primitive("plane"))
	floor.Scale = Vec{12, 1, 12}
	floor.Color = color.RGBA{200, 200, 200, 255}
	panel.Scale = Vec{3, 1, 1.6}
	w.Objects = []Object{floor, panel}
	r := &Renderer{EnablePicking: true}

	// Walk from the lit foreground toward the panel. Picking restricts the
	// profile to the receiver, so the panel cannot masquerade as a shadow.
	transition := func(height, softness float64) int {
		t.Helper()
		w.Objects[1].At.Y, w.ShadowSoftness = height, softness
		img := image.NewRGBA(image.Rect(0, 0, 320, 240))
		if err := r.Draw(img, w, 0); err != nil {
			t.Fatal(err)
		}
		var profile []int
		lo, hi := 255, 0
		for y := img.Rect.Dy() - 1; y >= 0; y-- {
			x := img.Rect.Dx() / 2
			id, visible := r.ObjectAt(x, y)
			if !visible {
				continue
			}
			if id != 0 {
				break
			}
			v := int(img.RGBAAt(x, y).R)
			profile = append(profile, v)
			lo, hi = min(lo, v), max(hi, v)
		}
		if hi-lo < 15 {
			t.Fatalf("no clear umbra on the receiver at height %.2f, softness %.2f: red range %d..%d", height, softness, lo, hi)
		}
		count := 0
		for _, v := range profile {
			if v > lo+(hi-lo)/10 && v < hi-(hi-lo)/10 {
				count++
			}
		}
		return count
	}
	hard := transition(.8, 0)
	contact := transition(.08, .45)
	elevated := transition(.8, .45)
	t.Logf("transition pixels on receiver: hard %d, near contact %d, elevated %d", hard, contact, elevated)
	if elevated < max(contact, hard)+3 {
		t.Fatalf("expected a broader penumbra above the table: hard %d, near contact %d, elevated %d pixels", hard, contact, elevated)
	}
	if again := transition(.8, 0); again != hard {
		t.Fatalf("switching the renderer back to a point light left a %d-pixel penumbra; expected %d", again, hard)
	}
}

func TestSoftShadowOnBareSlopedReceiver(t *testing.T) {
	w := NewWorld()
	w.Style = Studio
	w.Camera = Camera{Eye: Vec{0, 4, 6}, FOV: 38}
	w.Light = Vec{-.45, 1, .7}
	floor := NewObject(Primitive("plane"))
	floor.Scale, floor.Rotate = Vec{3, 1, 3}, Vec{-33, 12, 9}
	w.Objects = []Object{floor}
	r := &Renderer{TransparentBackground: true}
	render := func() *image.RGBA {
		t.Helper()
		img := image.NewRGBA(image.Rect(0, 0, 160, 120))
		if err := r.Draw(img, w, 0); err != nil {
			t.Fatal(err)
		}
		return img
	}
	bare := render()
	w.ShadowSpan, w.ShadowSoftness = 6, .65
	if got := render(); !bytes.Equal(got.Pix, bare.Pix) {
		t.Fatal("soft shadows darkened an unoccluded sloped plane or changed transparent pixels")
	}
}
