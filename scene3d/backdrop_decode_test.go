package scene3d

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

func TestBackdropDimensionsCheckedBeforeDecode(t *testing.T) {
	small := image.NewRGBA(image.Rect(0, 0, 3, 2))
	var p, j bytes.Buffer
	if err := png.Encode(&p, small); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&j, small, nil); err != nil {
		t.Fatal(err)
	}

	// The patched headers claim a large allocation. No large image is built.
	ihdr := bytes.Clone(p.Bytes()[:33])
	binary.BigEndian.PutUint32(ihdr[16:20], 8192)
	binary.BigEndian.PutUint32(ihdr[20:24], 4096)
	binary.BigEndian.PutUint32(ihdr[29:33], crc32.ChecksumIEEE(ihdr[12:29]))
	oversizeJPEG := bytes.Clone(j.Bytes())
	sof := bytes.Index(oversizeJPEG, []byte{0xff, 0xc0})
	if sof < 0 {
		t.Fatal("test JPEG has no SOF0")
	}
	binary.BigEndian.PutUint16(oversizeJPEG[sof+5:], 4096)
	binary.BigEndian.PutUint16(oversizeJPEG[sof+7:], 8192)
	for _, data := range [][]byte{ihdr, oversizeJPEG} {
		_, err := DecodeBackdrop(data)
		if err == nil || !strings.Contains(err.Error(), "8192x4096") || !strings.Contains(err.Error(), "16777216") {
			t.Errorf("missing image budget diagnostic: %v", err)
		}
	}
	for _, data := range [][]byte{p.Bytes()[:15], j.Bytes()[:4]} {
		if _, err := DecodeBackdrop(data); err == nil || !strings.Contains(err.Error(), "header") {
			t.Errorf("invalid header accepted or wrong error: %v", err)
		}
	}
}

func TestBackdropFormatIndependentOfLinkedDecoders(t *testing.T) {
	palette := color.Palette{color.RGBA{77, 22, 153, 255}}
	var gifData bytes.Buffer
	if err := gif.Encode(&gifData, image.NewPaletted(image.Rect(0, 0, 1, 1), palette), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeBackdrop(gifData.Bytes()); err == nil || !strings.Contains(err.Error(), "JPEG or PNG") {
		t.Fatalf("registered GIF decoder affected backdrop: %v", err)
	}

	// A glTF base color texture still uses the previously registered decoders.
	js, buf := texturedModel(t)
	js = strings.Replace(js, `{"bufferView":2,"mimeType":"image/png"}`, `{"uri":"paint.gif"}`, 1)
	parts, err := ReadGLTF(bytes.NewReader(testGLB(js, buf)), func(name string) ([]byte, error) {
		if name != "paint.gif" {
			t.Fatalf("unexpected external asset: %s", name)
		}
		return gifData.Bytes(), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := parts[0].BaseColorTexture.NRGBAAt(0, 0); got != (color.NRGBA{77, 22, 153, 255}) {
		t.Fatalf("glTF GIF pixel = %v", got)
	}
}
