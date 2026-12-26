package resolve

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func TestOpenPBRSurface112(t *testing.T) {
	for _, tc := range []struct {
		props        string
		tint         color.RGBA
		metal, rough float64
	}{
		{"", color.RGBA{231, 231, 231, 255}, 0, .3},
		{"base-color=1,0,0.5 base-metalness=1 specular-roughness=0", color.RGBA{255, 0, 188, 255}, 1, 0},
		{"base-color=.003,.18,1 base-metalness=0 specular-roughness=1", color.RGBA{10, 118, 255, 255}, 0, 1},
	} {
		r := Script(partWorldHeader + "    sphere profile=openpbr " + tc.props + "\n")
		if r.Diags.HasErrors() {
			t.Fatal(r.Diags)
		}
		o := r.Video.Scenes[0].World.Objects[0]
		if m := o.Material; m == nil || !m.OpenPBR || m.Metallic != tc.metal || m.Roughness != tc.rough || m.Emission != 0 || o.Color != tc.tint {
			t.Errorf("%q got %+v, %v", tc.props, m, o.Color)
		}
	}
}

func TestOpenPBRInvalidRequests(t *testing.T) {
	for _, props := range []string{
		"profile=other", "base-color=1,1,1", "base-metalness=1", "specular-roughness=0",
		"profile=openpbr base-color=1,0", "profile=openpbr base-color=1,NaN,0",
		"profile=openpbr base-color=1.00001,0,0", "profile=openpbr base-color=-.1,0,0",
		"profile=openpbr base-metalness=-1", "profile=openpbr base-metalness=NaN",
		"profile=openpbr specular-roughness=Inf", "profile=openpbr specular-roughness=1.1",
		"profile=openpbr emission-luminance=15", "profile=openpbr color=#ffffff", "profile=openpbr metallic=0",
		"profile=openpbr roughness=.4", "profile=openpbr emission=1", "profile=openpbr surface=gold",
		"profile=openpbr texture=checker albedo=a.png", "profile=openpbr texture=checker",
	} {
		if r := Script(partWorldHeader + "    box " + props + "\n"); !r.Diags.HasErrors() {
			t.Errorf("accepted %q", props)
		}
	}
}

func TestOpenPBRAlbedoAndNamedOverrides(t *testing.T) {
	var data bytes.Buffer
	img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	img.SetNRGBA(0, 0, color.NRGBA{100, 150, 180, 255})
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	r := ScriptWith(partWorldHeader+`    material stone profile=openpbr base-metalness=.25 albedo=a.png
    box material=stone
    sphere material=stone base-color=.5,0,0 base-metalness=.75 repeat=2,3
`, moduleFiles(map[string]string{"a.png": data.String()}, nil))
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	o := r.Video.Scenes[0].World.Objects
	if o[0].Color != white || o[0].Material.Metallic != .25 || o[1].Color != (color.RGBA{188, 0, 0, 255}) || o[1].Material.Metallic != .75 || o[1].Material.Repeat != ([2]float64{2, 3}) {
		t.Fatal("wrong resolved material", o)
	}
	if tex := o[0].BaseColorTexture; tex == nil || tex != o[1].BaseColorTexture || tex.NRGBAAt(0, 0) != img.NRGBAAt(0, 0) {
		t.Fatal("expected shared encoded sRGB data")
	}
}

func TestOpenPBRGLTFPrecedence(t *testing.T) {
	model := `{"asset":{"version":"2.0"},"scene":0,"scenes":[{"nodes":[0]}],"nodes":[{"mesh":0}],
"meshes":[{"primitives":[{"attributes":{"POSITION":0},"material":0}]}],
"materials":[{"pbrMetallicRoughness":{"baseColorFactor":[0.5,0,1,1],"metallicFactor":0.25,"roughnessFactor":0.75}}],
"buffers":[{"uri":"pos.bin","byteLength":36}],"bufferViews":[{"buffer":0,"byteLength":36}],
"accessors":[{"bufferView":0,"componentType":5126,"count":3,"type":"VEC3"}]}`
	var positions bytes.Buffer
	if err := binary.Write(&positions, binary.LittleEndian, [9]float32{0, 0, 0, 1, 0, 0, 0, 1, 0}); err != nil {
		t.Fatal(err)
	}
	r := ScriptWith(partWorldHeader+`    mesh file=m.gltf profile=openpbr specular-roughness=.5
    mesh file=m.gltf profile=openpbr base-color=0,1,0 base-metalness=1
    mesh file=m.gltf
`, moduleFiles(map[string]string{"pos.bin": positions.String(), "m.gltf": model}, nil))
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	o := r.Video.Scenes[0].World.Objects
	if o[0].Color != (color.RGBA{188, 0, 255, 255}) || !o[0].Material.OpenPBR || o[0].Material.Metallic != .25 || o[0].Material.Roughness != .5 ||
		o[1].Color != (color.RGBA{0, 255, 0, 255}) || !o[1].Material.OpenPBR || o[1].Material.Metallic != 1 || o[1].Material.Roughness != .75 ||
		o[2].Color != o[0].Color || o[2].Material.OpenPBR || o[2].Material.Metallic != .25 || o[2].Material.Roughness != .75 {
		t.Fatal("glTF properties leaked or lost", o)
	}
}

func TestOpenPBRConflictingMaps(t *testing.T) {
	var tex bytes.Buffer
	img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, white)
	if err := png.Encode(&tex, img); err != nil {
		t.Fatal(err)
	}
	model := `{"asset":{"version":"2.0"},"scene":0,"scenes":[{"nodes":[0]}],"nodes":[{"mesh":0}],
"meshes":[{"primitives":[{"attributes":{"POSITION":0,"TEXCOORD_0":1},"material":0}]}],
"materials":[{"pbrMetallicRoughness":{"baseColorTexture":{"index":0}}}],
"textures":[{"source":0}],"images":[{"uri":"paint.png"}],
"buffers":[{"uri":"pos.bin","byteLength":60}],"bufferViews":[{"buffer":0,"byteLength":60}],
"accessors":[{"bufferView":0,"componentType":5126,"count":3,"type":"VEC3"},
{"bufferView":0,"byteOffset":36,"componentType":5126,"count":3,"type":"VEC2"}]}`
	var positions bytes.Buffer
	if err := binary.Write(&positions, binary.LittleEndian, [15]float32{0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 1}); err != nil {
		t.Fatal(err)
	}
	files := moduleFiles(map[string]string{"pos.bin": positions.String(), "m.gltf": model, "paint.png": tex.String()}, nil)
	src := partWorldHeader + "    mesh file=m.gltf profile=openpbr"
	r := ScriptWith(src+"\n", files)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	if r.Video.Scenes[0].World.Objects[0].BaseColorTexture == nil {
		t.Fatal("lost glTF map")
	}
	conflict := ScriptWith(src+" albedo=paint.png\n", files)
	for _, d := range conflict.Diags {
		if strings.Contains(d.Hint, "imported texture") {
			return
		}
	}
	t.Fatalf("missing map conflict: %v", conflict.Diags)
}
