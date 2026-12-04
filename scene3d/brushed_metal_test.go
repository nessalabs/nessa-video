package scene3d

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestBrushedMetalDirectionFollowsSurface(t *testing.T) {
	w := NewWorld()
	w.Style, w.Light = Studio, Vec{.2, .5, 1}
	// Close enough to resolve the fine surface marks at this test resolution.
	w.Camera = Camera{Eye: Vec{Z: .25}, FOV: 42}
	plate := NewObject(Primitive("box"))
	plate.Scale, plate.Color = Vec{2, 2, .05}, color.RGBA{212, 166, 83, 255}
	w.Objects = []Object{plate}
	r := &Renderer{}
	draw := func(finish string, angle float64) *image.RGBA {
		w.Objects[0].Finish, w.Objects[0].Rotate.Z = finish, angle
		return studioFrame(t, r, w, 0)
	}
	// A quarter-turn keeps the plate geometry, surface normals and viewing
	// angles the same, but rotates its brush direction beneath the light.
	for _, strength := range []float64{0, 1} {
		w.StudioFalloff = strength
		first, rotated := draw("brushed-metal", 0), draw("brushed-metal", 90)
		changed := 0
		for y := 25; y < 95; y++ {
			for x := 30; x < 130; x++ {
				if first.RGBAAt(x, y) != rotated.RGBAAt(x, y) {
					changed++
				}
			}
		}
		if changed < 100 {
			t.Fatalf("brushing stayed fixed as the plate turned under studio-falloff=%g: %d changed pixels", strength, changed)
		}
		if !bytes.Equal(first.Pix, draw("brushed-metal", 0).Pix) {
			t.Fatal("revisiting the same pose redrew a different brushed finish")
		}
	}
	for _, style := range []Style{Clay, Cartoon} {
		w.Style = style
		if !bytes.Equal(draw("metal", 0).Pix, draw("brushed-metal", 0).Pix) {
			t.Fatalf("brushed-metal lost the metal base in style %d", style)
		}
	}
}
