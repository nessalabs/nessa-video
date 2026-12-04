package scene3d

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func studioFrame(t *testing.T, r *Renderer, w *World, seconds float64) *image.RGBA {
	t.Helper()
	dst := image.NewRGBA(image.Rect(0, 0, 160, 120))
	if err := r.Draw(dst, w, seconds); err != nil {
		t.Fatal(err)
	}
	return dst
}

func TestStudioFinishesPreserveSphereAndTint(t *testing.T) {
	w := NewWorld()
	w.Light = Vec{Y: 1} // Straight up must also define a usable lighting basis.
	w.Camera = Camera{Eye: Vec{Z: 2}, FOV: 42, Orbit: 40}
	w.Objects = []Object{NewObject(Primitive("sphere"))}
	o := &w.Objects[0]
	o.Color = color.RGBA{190, 65, 28, 255}
	r := &Renderer{TransparentBackground: true}
	w.Style = Clay
	diffuse := studioFrame(t, r, w, 0)
	w.Style = Studio
	if !bytes.Equal(diffuse.Pix, studioFrame(t, r, w, 0).Pix) {
		t.Fatal("studio changed a plain diffuse surface")
	}
	var metal *image.RGBA
	for _, finish := range []string{"metal", "wood"} {
		o.Finish = finish
		w.Style = Clay
		old := studioFrame(t, r, w, 0)
		w.Style = Studio
		warm := studioFrame(t, r, w, 0)
		if bytes.Equal(old.Pix, warm.Pix) {
			t.Fatalf("%s received no studio treatment with an overhead light", finish)
		}
		if finish == "metal" {
			metal = warm
		} else if bytes.Equal(metal.Pix, warm.Pix) {
			t.Fatal("wood and metal with the same tint drew identically")
		}
		o.Color.R, o.Color.B = o.Color.B, o.Color.R
		cool := studioFrame(t, r, w, 0)
		o.Color.R, o.Color.B = o.Color.B, o.Color.R
		red, blue := 0, 0
		for i := 0; i < len(warm.Pix); i += 4 {
			if warm.Pix[i+3] != diffuse.Pix[i+3] {
				t.Fatalf("%s changed the sphere silhouette", finish)
			}
			red += int(warm.Pix[i]) - int(cool.Pix[i])
			blue += int(cool.Pix[i+2]) - int(warm.Pix[i+2])
		}
		if red <= 0 || blue <= 0 {
			t.Fatalf("%s lost the authored tint", finish)
		}
		studioFrame(t, r, w, 1)
		if !bytes.Equal(warm.Pix, studioFrame(t, r, w, 0).Pix) {
			t.Fatalf("%s changed when returning to the same camera pose", finish)
		}
	}
}

func TestStudioResolvesReflectionInsideFlatPanel(t *testing.T) {
	w := NewWorld()
	w.Style, w.Light = Studio, Vec{Z: 1}
	w.Camera = Camera{Eye: Vec{Z: 2.2}, FOV: 65}
	o := NewObject(Primitive("box"))
	o.Finish, o.Scale = "metal", Vec{4, 2, .02}
	o.Color = color.RGBA{153, 110, 62, 255}
	w.Objects = []Object{o}
	r := &Renderer{}
	front := studioFrame(t, r, w, 0)
	// All four front corners have the same normal and incidence angle.
	// Lighting only the corners makes the entire interior a constant tint.
	lo, hi := uint8(255), uint8(0)
	for y := 25; y < 95; y++ {
		for x := 20; x < 140; x++ {
			c := front.RGBAAt(x, y).R
			lo, hi = min(lo, c), max(hi, c)
		}
	}
	if int(hi)-int(lo) < 10 {
		t.Fatalf("reflection varied by only %d levels across the front of the panel", hi-lo)
	}
	w.Camera.Eye = Vec{X: 1.5, Z: 1.6}
	angled := studioFrame(t, r, w, 0)
	if front.RGBAAt(80, 60) == angled.RGBAAt(80, 60) {
		t.Fatal("reflection on the flat front stayed fixed when the camera moved")
	}
}

func TestStudioFiltersUnresolvedSurfaceDetail(t *testing.T) {
	w := NewWorld()
	w.Style = Studio
	board := NewObject(Primitive("box"))
	board.Color = color.RGBA{65, 118, 155, 255}
	w.Objects = []Object{board}
	r := &Renderer{}
	// Slide a large board parallel to its front face. The light, view and
	// silhouette at the sampled pixels stay fixed, so a difference comes
	// from the grain. At a distance many fibers fit within a single pixel.
	change := func(distance, size float64) int {
		w.Camera = Camera{Eye: Vec{Z: distance}, FOV: 40}
		w.Objects[0].Scale = Vec{size, size, .1}
		w.Objects[0].At.Y = 0
		first := studioFrame(t, r, w, 0)
		w.Objects[0].At.Y = .213
		second := studioFrame(t, r, w, 0)
		total := 0
		for y := 35; y < 85; y++ {
			for x := 55; x < 105; x++ {
				d := int(first.RGBAAt(x, y).G) - int(second.RGBAAt(x, y).G)
				total += max(d, -d)
			}
		}
		return total
	}
	for _, tc := range []struct {
		finish        string
		light         Vec
		closeDistance float64
	}{
		{"wood", Vec{Z: 1}, 1.5},
		{"stone", Vec{Z: 1}, 1.5},
		{"brushed-metal", Vec{.2, .5, 1}, .25},
	} {
		t.Run(tc.finish, func(t *testing.T) {
			w.Light, w.Objects[0].Finish = tc.light, tc.finish
			near, far := change(tc.closeDistance, 2), change(100, 100)
			if near < 2500 || far > near/10 {
				t.Fatalf("expected resolved surface detail up close and filtered detail at distance: near %d, far %d", near, far)
			}
		})
	}
}
