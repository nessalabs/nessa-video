package resolve

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestWorldLightingAndMaterial(t *testing.T) {
	r := Script(strings.TrimSuffix(partWorldHeader, "\n") + ` sun-color=#FF0000 ambient-color=#0000FF sun-power=2 ambient-power=0 exposure=1.25
    point-light at=1,2,3 color=#00FF00 power=5 range=6
    point-light
    stack
      box metallic=0.5 roughness=0 emission=3 repeat=2,4 texture=checker
    sphere roughness=1
`)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	w := r.Video.Scenes[0].World
	l := w.Lighting
	if l == nil || l.SunColor != (color.RGBA{R: 255, A: 255}) || l.AmbientColor != (color.RGBA{B: 255, A: 255}) || l.SunPower != 2 || l.AmbientPower != 0 || l.Exposure != 1.25 || len(l.Points) != 2 {
		t.Fatalf("lighting %+v", l)
	}
	if l.Points[0] != (scene3d.PointLight{At: scene3d.Vec{X: 1, Y: 2, Z: 3}, Color: color.RGBA{G: 255, A: 255}, Power: 5, Range: 6}) || l.Points[1] != (scene3d.PointLight{Color: white, Power: 1, Range: 10}) {
		t.Fatal(l.Points)
	}
	want := []scene3d.Material{{Metallic: .5, Roughness: 0, Emission: 3, Repeat: [2]float64{2, 4}}, {Metallic: -1, Roughness: 1, Repeat: [2]float64{1, 1}}}
	for i, o := range w.Objects {
		if o.Material == nil || *o.Material != want[i] {
			t.Errorf("material %d: %+v", i, o.Material)
		}
	}
	legacy := Script(partWorldHeader + "    box\n").Video.Scenes[0].World
	if legacy.Lighting != nil || legacy.Objects[0].Material != nil {
		t.Fatal("unexpected overrides on legacy scene")
	}
}

func TestAlbedoReuseAndTint(t *testing.T) {
	var pngData, jpegData bytes.Buffer
	im := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	im.SetNRGBA(0, 0, color.NRGBA{R: 250, A: 255})
	if err := png.Encode(&pngData, im); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&jpegData, im, nil); err != nil {
		t.Fatal(err)
	}
	reads := 0
	opt := Options{ReadFile: func(path string) ([]byte, error) {
		reads++
		if path == "wood.jpg" {
			return jpegData.Bytes(), nil
		}
		if path != "a.png" {
			t.Fatal(path)
		}
		return pngData.Bytes(), nil
	}}
	r := ScriptWith(partWorldHeader+`    box albedo=a.png repeat=4,2
    sphere albedo=./a.png color=#123456
    stairs count=1 albedo=wood.jpg
`, opt)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	o := r.Video.Scenes[0].World.Objects
	img := o[0].BaseColorTexture
	if reads != 2 || img == nil || img.NRGBAAt(0, 0).R != 250 || o[1].BaseColorTexture != img || o[2].BaseColorTexture == nil {
		t.Fatal("missing or duplicated image", reads)
	}
	if o[0].Color != white || o[0].WrapS != scene3d.WrapRepeat || o[0].WrapT != scene3d.WrapRepeat || o[1].Color != (color.RGBA{0x12, 0x34, 0x56, 255}) {
		t.Fatal("wrong tint or wrapping")
	}
}

func TestInvalidLightingAndMaterials(t *testing.T) {
	var large bytes.Buffer
	if err := png.Encode(&large, image.NewGray(image.Rect(0, 0, 8193, 1))); err != nil {
		t.Fatal(err)
	}
	opt := Options{ReadFile: func(path string) ([]byte, error) {
		if path == "large.png" {
			return large.Bytes(), nil
		}
		return []byte("invalid"), nil
	}}
	for _, suffix := range []string{
		" sun-power=NaN", " ambient-color=green", " exposure=0", " ambient-power=-1", " sun-power=1 sun-power=2",
		strings.Repeat("\n    point-light", 5), "\n    point-light range=0", "\n    point-light power=Inf", "\n    point-light at=0,NaN,2",
		"\n    box metallic=1.1", "\n    sphere roughness=-1", "\n    box emission=-1", "\n    box repeat=1", "\n    box repeat=NaN,1", "\n    box repeat=1,0",
		"\n    box albedo=large.png", "\n    box albedo=bad.png", "\n    box albedo=bad.png texture=checker",
	} {
		if r := ScriptWith(strings.TrimSuffix(partWorldHeader, "\n")+suffix+"\n    box\n", opt); !r.Diags.HasErrors() {
			t.Errorf("accepted %q", suffix)
		}
	}
}
