package scene3d

import (
	"bytes"
	"image/color"
	"slices"
	"testing"
)

func TestShadowAndPaletteReuseAfterEdits(t *testing.T) {
	w := NewWorld()
	w.Camera = Camera{Eye: Vec{2, 3, 5}, FOV: 40}
	floor, box := NewObject(Primitive("plane")), NewObject(Primitive("box"))
	floor.Scale = Vec{5, 1, 5}
	box.At.Y = 1
	w.Objects = []Object{floor, box}
	w.ShadowSpan = 6
	var r Renderer
	check := func() {
		t.Helper()
		fresh := Renderer{CutX: r.CutX}
		got, want := picture(&r, w, 0), picture(&fresh, w, 0)
		if !bytes.Equal(got.Pix, want.Pix) || !slices.Equal(r.shadow.depth, fresh.shadow.depth) {
			t.Fatal("reused renderer diverged from fresh renderer")
		}
	}
	check()
	w.Camera.Eye.X++
	w.Objects[1].Texture = Checker
	check()
	w.Objects[1].At.X += .25
	check()
	w.Objects[1].Scale.Y *= 2
	check()
	w.Objects[1].Mesh = Primitive("sphere")
	check()
	w.Light.X += 1
	check()
	w.ShadowSpan = 7
	check()
	cut := .5
	r.CutX = &cut
	check()
	cut = -.1
	check()
	r.CutX = nil
	w.ShadowSpan = 0
	check()
	w.ShadowSpan = 7
	w.Style = Clay
	w.Objects[1].Color = color.RGBA{55, 128, 245, 255}
	check()
}

func TestRowSpanRetainsCoveredPixels(t *testing.T) {
	const n = 4096
	for _, u0 := range []float64{-1e6, -1, -1e-10, 0, .5, 1, 1e6} {
		for _, v0 := range []float64{-1, 0, .3, 1, 1e6} {
			for _, du := range []float64{0, -.0005, .0005, -u0 / n, -2 * u0 / n} {
				for _, dv := range []float64{0, -.0005, .0005, -v0 / n, -2 * v0 / n, -du} {
					lo, hi := rowSpan(u0, v0, du, dv, n)
					u, v := u0, v0
					for x := 0; x <= n; x++ {
						if u >= -1e-10 && v >= -1e-10 && u+v <= 1+1e-10 && (x < lo || x > hi) {
							t.Fatalf("covered pixel %d outside [%d,%d]", x, lo, hi)
						}
						u += du
						v += dv
					}
				}
			}
		}
	}
}

func TestFrustumRetainsVisibleGeometry(t *testing.T) {
	w := NewWorld()
	w.Camera = Camera{Eye: Vec{0, 1, 5}, Target: Vec{0, 1, 0}, FOV: 56}
	for i := range 17 {
		obj := NewObject(Primitive("box"))
		obj.At = Vec{float64(i-8) * .9, float64(i % 3), float64(i % 7)}
		obj.Scale = Vec{.21, 3, .8}
		obj.Rotate = Vec{13, float64(17 * i), 32}
		w.Objects = append(w.Objects, obj)
	}
	want := picture(new(Renderer), w, 0)
	// Zero-radius meshes follow the uncullable fallback.
	m := *Primitive("box")
	m.radius = 0
	for i := range w.Objects {
		w.Objects[i].Mesh = &m
	}
	got := picture(new(Renderer), w, 0)
	if !bytes.Equal(want.Pix, got.Pix) {
		t.Fatal("incorrect frustum rejection")
	}
}
