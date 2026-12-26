//go:build darwin && cgo

package scene3d

import (
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
)

func TestMetalCamera(t *testing.T) {
	w := NewWorld()
	w.ShadowSpan = 20
	u := metalUniforms(w, 720, 480, 0)
	v := w.view(720, 480, 0)
	p := Vec{1.2, .75, 1}
	sample := v.project(cameraVertex{p: v.cameraPoint(p)})
	dot := func(i int) float64 {
		return float64(u[i])*p.X + float64(u[i+4])*p.Y + float64(u[i+8])*p.Z + float64(u[i+12])
	}
	if math.Abs((1+dot(0)/dot(3))*360-sample.x) > .001 || math.Abs((1-dot(1)/dot(3))*240-sample.y) > .001 || dot(2) < 0 || dot(2) >= dot(3) {
		t.Fatal("camera projection differs from CPU")
	}
	p = w.Camera.Target
	if math.Abs(dot(18)-.5) > 1e-5 {
		t.Fatal("shadow map off centre")
	}
}

func TestMetalDraw(t *testing.T) {
	r, err := NewMetalRenderer()
	if err != nil {
		if strings.Contains(err.Error(), "No Metal device") {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	defer r.Close()
	w := NewWorld()
	w.Style = Clay
	w.ShadowSpan = 12
	w.Objects = []Object{NewObject(Primitive("box"))}
	// Both the GPU row alignment and the subimage stride can add padding.
	frame := image.NewRGBA(image.Rect(0, 0, 131, 80))
	img := frame.SubImage(image.Rect(1, 1, 130, 79)).(*image.RGBA)
	if err := r.Draw(img, w, 0); err != nil {
		t.Fatal(err)
	}
	for y := 1; y < 79; y++ {
		if frame.RGBAAt(0, y) != (color.RGBA{}) || frame.RGBAAt(130, y) != (color.RGBA{}) ||
			frame.RGBAAt(1, y).A != 255 || frame.RGBAAt(129, y).A != 255 {
			t.Fatalf("incorrect readback bounds on row %d", y)
		}
	}
	c := img.RGBAAt(65, 40)
	if c.A != 255 || c == img.RGBAAt(1, 1) {
		t.Fatal("no centre geometry", c)
	}
	other := *w
	other.Camera.Eye.X = 1
	if err := r.Draw(img, &other, .5); err != nil || r.current != w {
		t.Fatal("camera change reuploaded scene", err)
	}
	other2 := other
	other2.Objects = []Object{w.Objects[0]}
	other2.Objects[0].Surface = SurfaceGold
	if err := r.Draw(img, &other2, 0); err != nil || r.current != &other2 {
		t.Fatal("surface change not uploaded", err)
	}
	bad := *w
	bad.Objects = []Object{w.Objects[0]}
	bad.Objects[0].Spin.Y = 45
	if r.Draw(img, &bad, 0) == nil {
		t.Fatal("ignored motion")
	}
	r.Close()
	if r.Draw(img, w, 0) == nil {
		t.Fatal("used closed renderer")
	}
}

func TestMetalTextureAndPointLight(t *testing.T) {
	r, err := NewMetalRenderer()
	if err != nil {
		if strings.Contains(err.Error(), "No Metal device") {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	defer r.Close()
	sample := func(w *World) color.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, 128, 128))
		if err := r.Draw(img, w, 0); err != nil {
			t.Fatal(err)
		}
		return img.RGBAAt(64, 64)
	}
	w := NewWorld()
	w.Style = Clay
	w.Lighting = DefaultLighting()
	w.Lighting.AmbientPower = 0
	w.Lighting.SunPower = 0
	o := NewObject(Primitive("box"))
	o.Color = color.RGBA{255, 255, 255, 255}
	w.Objects = []Object{o}
	dark := sample(w)
	lit := *w
	lit.Lighting = DefaultLighting()
	lit.Lighting.AmbientPower = 0
	lit.Lighting.SunPower = 0
	lit.Lighting.Points = []PointLight{{At: Vec{Z: 2}, Color: o.Color, Power: 4, Range: 5}}
	white := sample(&lit)
	if white.G <= dark.G+50 {
		t.Fatal("point light failed", white, dark)
	}
	im := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	for i := 0; i < 16; i += 4 {
		im.Pix[i+1] = 255
		im.Pix[i+3] = 255
	}
	o.BaseColorTexture = im
	tex := lit
	tex.Objects = []Object{o}
	green := sample(&tex)
	if green.G < 150 || green.R > 80 || green.B > 80 {
		t.Fatal("image texture failed", green)
	}
}

func TestMetalMaterialMaps(t *testing.T) {
	r, err := NewMetalRenderer()
	if err != nil {
		if strings.Contains(err.Error(), "No Metal device") {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	defer r.Close()
	sunPower := 0.0
	sample := func(m Material) color.RGBA {
		w := NewWorld()
		w.Style = Clay
		w.Lighting = DefaultLighting()
		w.Lighting.SunPower = sunPower
		o := NewObject(Primitive("box"))
		o.Color = color.RGBA{140, 140, 140, 255}
		o.Material = &m
		w.Objects = []Object{o}
		img := image.NewRGBA(image.Rect(0, 0, 128, 128))
		if err := r.Draw(img, w, 0); err != nil {
			t.Fatal(err)
		}
		return img.RGBAAt(64, 64)
	}
	tex := func(c color.NRGBA) MaterialMap {
		im := image.NewNRGBA(image.Rect(0, 0, 1, 1))
		im.SetNRGBA(0, 0, c)
		return MaterialMap{Image: im}
	}
	m := *DefaultMaterial()
	m.Metallic, m.Roughness = 0, 1
	base := sample(m)
	m.OcclusionMap, m.OcclusionStrength = tex(color.NRGBA{0, 255, 255, 255}), 1
	if c := sample(m); int(c.R)+25 >= int(base.R) {
		t.Fatal("AO failed", base, c)
	}
	m.OcclusionMap = MaterialMap{}
	m.NormalMap, m.NormalScale = tex(color.NRGBA{128, 255, 128, 255}), 1
	if c := sample(m); c == base {
		t.Fatal("normal map failed", base, c)
	}
	m.NormalMap = MaterialMap{}
	m.Metallic = 1
	metal := sample(m)
	m.MetallicRoughnessMap = tex(color.NRGBA{255, 255, 0, 255})
	if c := sample(m); c != base || c == metal {
		t.Fatal("metallic map failed", base, metal, c)
	}
	sunPower = 1
	m.MetallicRoughnessMap = MaterialMap{}
	rough := sample(m)
	m.Roughness = 128.0 / 255
	smooth := sample(m)
	m.Roughness = 1
	m.MetallicRoughnessMap = tex(color.NRGBA{255, 128, 255, 255})
	if c := sample(m); c != smooth || c == rough {
		t.Fatal("roughness map failed", rough, smooth, c)
	}

}

func TestMetalOpenPBRSwatches(t *testing.T) {
	r, err := NewMetalRenderer()
	if err != nil {
		if strings.Contains(err.Error(), "No Metal device") {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	defer r.Close()
	mesh := Primitive("box")
	swatch := func(open bool, metal float64, texture bool) color.RGBA {
		w := NewWorld()
		w.Camera.Eye = Vec{Z: 4}
		w.Style = Clay
		w.Lighting = DefaultLighting()
		w.Lighting.SunPower = 0
		o := NewObject(mesh)
		o.Material = DefaultMaterial()
		o.Material.OpenPBR = open
		o.Material.Metallic, o.Material.Roughness = metal, .3
		o.Color = color.RGBA{140, 140, 140, 255}
		if texture {
			img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
			img.SetNRGBA(0, 0, color.NRGBA{140, 140, 140, 255})
			o.Color = color.RGBA{255, 255, 255, 255}
			o.BaseColorTexture = img
		}
		w.Objects = []Object{o}
		img := image.NewRGBA(image.Rect(0, 0, 128, 128))
		if err := r.Draw(img, w, 0); err != nil {
			t.Fatal(err)
		}
		return img.RGBAAt(64, 64)
	}
	matte := swatch(true, 0, false)
	metal := swatch(true, 1, false)
	legacy := swatch(false, 1, false)
	mapped := swatch(true, 0, true)
	if math.Abs(float64(matte.R)-73) > 1 || metal == matte || metal.R >= legacy.R || mapped != matte {
		t.Fatalf("ambient swatches matte=%v metal=%v legacy metal=%v mapped matte=%v", matte, metal, legacy, mapped)
	}
}
