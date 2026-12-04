package scene3d

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestDaylightFillsShadedSurfacesAndFollowsSun(t *testing.T) {
	w := NewWorld()
	w.Camera = Camera{Eye: Vec{Z: 4}, FOV: 42}
	o := NewObject(Primitive("box"))
	o.Color = color.RGBA{112, 86, 62, 255}
	w.Objects = []Object{o}
	w.Light = Vec{Z: -1}
	r := &Renderer{}
	front := func() int { return int(studioFrame(t, r, w, 0).RGBAAt(80, 60).R) }
	w.Style = Studio
	indoor := front()
	w.Style = Daylight
	sky := front()
	w.Light = Vec{Z: 1}
	sun := front()
	if sky < indoor+8 || sun < sky+12 {
		t.Fatalf("front face red levels: studio facing away %d, outdoors facing away %d, outdoors facing sun %d", indoor, sky, sun)
	}

	w.Objects[0].Finish = "metal"
	direct := studioFrame(t, r, w, 0)
	w.Light = Vec{X: 1}
	side := studioFrame(t, r, w, 0)
	if direct.RGBAAt(80, 60).R < side.RGBAAt(80, 60).R+36 {
		t.Fatal("the center of the polished front face did not reflect the authored sun")
	}
	w.Light = Vec{Z: 1}
	if !bytes.Equal(direct.Pix, studioFrame(t, r, w, 0).Pix) {
		t.Fatal("the outdoor environment changed when returning to the same sun direction")
	}
}

func TestDaylightEmittersLightEveryMaterialIndependently(t *testing.T) {
	w := NewWorld()
	w.Style, w.Light = Daylight, Vec{Z: 1}
	w.Camera = Camera{Eye: Vec{Z: 3}, FOV: 44}
	w.Objects = []Object{NewObject(Primitive("box"))}
	o := &w.Objects[0]
	o.Color = color.RGBA{140, 140, 140, 255}
	r := &Renderer{TransparentBackground: true}
	render := func(d *DaylightLighting) color.RGBA {
		w.DaylightLighting = d
		img := studioFrame(t, r, w, 0)
		if img.RGBAAt(0, 0) != (color.RGBA{}) {
			t.Fatal("light changed transparent background")
		}
		return img.RGBAAt(80, 60)
	}
	for _, finish := range []string{"", "wood", "stone", "brushed-metal", "metal", "image", "striped"} {
		t.Run(finish, func(t *testing.T) {
			o.Finish, o.Texture, o.BaseColorTexture = finish, Solid, nil
			if finish == "image" {
				o.Finish = ""
				o.BaseColorTexture = image.NewNRGBA(image.Rect(0, 0, 1, 1))
				o.BaseColorTexture.SetNRGBA(0, 0, color.NRGBA{200, 200, 200, 255})
			}
			if finish == "striped" {
				o.Finish, o.Texture = "", Stripes
			}
			dial := DaylightLighting{SunIntensity: .99, SkyIntensity: 1}
			lower := render(&dial)
			dial.SunIntensity = 1
			unit := render(&dial)
			dial.SunIntensity = 1.01
			higher := render(&dial)
			if lower.R > unit.R || unit.R > higher.R || int(higher.R)-int(lower.R) > 3 {
				t.Fatalf("sun intensity near one: %v → %v → %v", lower, unit, higher)
			}
			red, blue, white := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}, color.RGBA{255, 255, 255, 255}
			d := DaylightLighting{SunColor: red, SkyColor: blue, SunIntensity: 1, SkyIntensity: 1}
			mixed := render(&d)
			d.SkyIntensity = 0
			direct := render(&d)
			d.SkyIntensity, d.SunIntensity = 1, 0
			ambient := render(&d)
			if direct.R < 20 || ambient.B < 20 || direct.G != 0 || direct.B != 0 || ambient.R != 0 || ambient.G != 0 || mixed.R != direct.R || mixed.B != ambient.B || mixed.G != 0 {
				t.Fatalf("diffuse/reflective source separation: sun %v sky %v both %v", direct, ambient, mixed)
			}
			d.SkyIntensity = 0
			if got := render(&d); got != (color.RGBA{A: 255}) {
				t.Fatalf("unlit geometry: %v", got)
			}
			d.SkyIntensity, d.SunIntensity = 1, 1
			d.SkyColor, d.SunColor = white, white
			neutral := render(&d)
			if neutral.R != neutral.G || neutral.G != neutral.B {
				t.Fatalf("white emitters shifted gray to %v", neutral)
			}
			d.SkyIntensity, d.SunIntensity = 16, 16
			if got := render(&d); got.R <= neutral.R || got.R != got.G || got.G != got.B {
				t.Fatalf("brighter sources: %v → %v", neutral, got)
			}
		})
	}
}

func TestCustomSunShadowRetainsSkyColor(t *testing.T) {
	w := NewWorld()
	w.Style, w.ShadowSpan = Daylight, 6
	w.Camera = Camera{Eye: Vec{0, 5, 6}, FOV: 36}
	w.Light = Vec{0, 1, -.8}
	w.DaylightLighting = &DaylightLighting{SunColor: color.RGBA{255, 0, 0, 255}, SkyColor: color.RGBA{0, 0, 255, 255}, SunIntensity: 1, SkyIntensity: 1}
	floor, panel := NewObject(Primitive("plane")), NewObject(Primitive("plane"))
	floor.Scale, panel.Scale, panel.At = Vec{12, 1, 12}, Vec{3, 1, 1.6}, Vec{Y: .8}
	floor.Color = color.RGBA{180, 180, 180, 255}
	w.Objects = []Object{floor, panel}
	r := &Renderer{EnablePicking: true}
	for _, softness := range []float64{0, .13} {
		w.ShadowSoftness = softness
		img := studioFrame(t, r, w, 0)
		minR, maxR, minB, maxB := 255, 0, 255, 0
		for y := 0; y < img.Rect.Dy(); y++ {
			x := img.Rect.Dx() / 2
			if id, ok := r.ObjectAt(x, y); !ok || id != 0 {
				continue
			}
			c := img.RGBAAt(x, y)
			minR, maxR, minB, maxB = min(minR, int(c.R)), max(maxR, int(c.R)), min(minB, int(c.B)), max(maxB, int(c.B))
		}
		if minR > 2 || maxR < 75 || minB != maxB || minB < 75 {
			t.Fatalf("softness %g floor red range %d..%d, blue range %d..%d", softness, minR, maxR, minB, maxB)
		}
	}
}
