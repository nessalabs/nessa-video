package movie

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

func TestFrames(t *testing.T) {
	var b bytes.Buffer
	for _, v := range []uint8{20, 100, 240} {
		img := image.NewGray(image.Rect(0, 0, 8, 8))
		for i := range img.Pix {
			img.Pix[i] = v
		}
		if err := jpeg.Encode(&b, img, nil); err != nil {
			t.Fatal(err)
		}
	}
	clip, err := Decode(b.Bytes())
	if err != nil || clip.Count() != 3 {
		t.Fatal(err)
	}
	for _, step := range []struct {
		index int
		loop  bool
		want  int
	}{{2, false, 240}, {0, false, 20}, {1, false, 100}, {4, true, 100}, {4, false, 240}, {3, true, 20}} {
		got := int(color.GrayModel.Convert(clip.At(float64(step.index)/FPS, step.loop).At(0, 0)).(color.Gray).Y)
		if got != step.want {
			t.Fatalf("at %+v got %d", step, got)
		}
	}
	if clip.At(-1, false) != nil {
		t.Fatal("visible before start")
	}
	for _, bad := range [][]byte{nil, b.Bytes()[:b.Len()-1], bytes.Repeat(b.Bytes(), 121)} {
		if _, err := Decode(bad); err == nil {
			t.Fatal("invalid clip accepted")
		}
	}
}
