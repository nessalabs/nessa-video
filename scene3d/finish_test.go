package scene3d

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestNamedFinishesAtEqualTint(t *testing.T) {
	for _, style := range []Style{Cartoon, Clay} {
		w := NewWorld()
		w.Style, w.Light = style, Vec{Z: 1}
		w.Camera = Camera{Eye: Vec{Z: 4}, FOV: 40}
		w.Objects = []Object{NewObject(Primitive("box"))}
		o := &w.Objects[0]
		o.Color, o.Scale = color.RGBA{137, 90, 61, 255}, Vec{2, 1, .1}
		r := new(Renderer)
		plain := picture(r, w, 0)
		o.MaterialName = "cabinet"
		if !bytes.Equal(plain.Pix, picture(r, w, 0).Pix) {
			t.Fatal("a material name alone changed the original diffuse shading")
		}
		o.Finish = "wood"
		wood := picture(r, w, 0)
		rowColors := map[color.RGBA]bool{}
		for y := 48; y < 72; y++ {
			rowColors[wood.RGBAAt(80, y)] = true
		}
		if len(rowColors) < 8 {
			t.Fatalf("expected visible grain on a flat panel, saw %d shades", len(rowColors))
		}
		// Translate only the object by exactly eight pixels on its front plane.
		view := w.view(160, 120, 0)
		o.At.X = 8 * (w.Camera.Eye.Z - o.Scale.Z/2) / view.focal
		shifted := picture(r, w, 0)
		for y := 48; y < 72; y++ {
			for x := 66; x < 95; x++ {
				if wood.RGBAAt(x, y) != shifted.RGBAAt(x+8, y) {
					t.Fatal("grain moved across the board when translating the object")
				}
			}
		}
		o.At.X = 0
		o.Finish = "metal"
		metal := picture(r, w, 0)
		if metal.RGBAAt(80, 60).R <= plain.RGBAAt(80, 60).R+20 {
			t.Fatal("expected a bright metal highlight looking along the light")
		}
		w.Camera.Eye = w.Camera.Target.add(Vec{X: 3.2, Z: 2.4})
		if c := picture(r, w, 0).RGBAAt(80, 60); int(c.R)+20 >= int(metal.RGBAAt(80, 60).R) {
			t.Fatalf("metal highlight failed to recede at a different view angle: %v", c)
		}
	}
}

func TestFinishesModulateImportedBaseColor(t *testing.T) {
	w := NewWorld()
	w.Camera = Camera{Eye: Vec{Z: 4}, FOV: 40}
	o := NewObject(Primitive("box"))
	o.Color = color.RGBA{255, 255, 255, 255}
	o.BaseColorTexture = image.NewNRGBA(image.Rect(0, 0, 1, 1))
	w.Objects = []Object{o}
	for _, finish := range []string{"wood", "metal"} {
		w.Objects[0].Finish = finish
		o.BaseColorTexture.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
		red := picture(new(Renderer), w, 0).RGBAAt(80, 60)
		o.BaseColorTexture.SetNRGBA(0, 0, color.NRGBA{B: 255, A: 255})
		blue := picture(new(Renderer), w, 0).RGBAAt(80, 60)
		if red.R <= red.B || blue.B <= blue.R {
			t.Errorf("%s failed to preserve the underlying image colours: %v, %v", finish, red, blue)
		}
	}
}
