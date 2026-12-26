package app

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

	"github.com/nessalabs/nessa-video/internal/render/canvas"
)

func TestMovieSeeksInSceneTime(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer
	for _, v := range []color.RGBA{{240, 10, 10, 255}, {10, 10, 240, 255}} {
		im := image.NewRGBA(image.Rect(0, 0, 64, 48))
		for i := range 64 {
			for j := range 48 {
				im.SetRGBA(i, j, v)
			}
		}
		if err := jpeg.Encode(&buf, im, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "take.mjpeg"), buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	cv, err := canvas.New()
	if err != nil {
		t.Fatal(err)
	}
	defer cv.Close()
	stills := Stills{Dir: dir, Measure: cv, Raster: cv}
	src := `video "test"
  size 640x360 fps 24
scene demo 3s
  movie #take file="take.mjpeg" enter=none w=320 at=1s loop=true
`
	for _, sample := range []struct {
		frame int
		want  string
	}{{23, "empty"}, {24, "red"}, {25, "blue"}, {26, "red"}, {25, "blue"}} {
		img, r, err := stills.RenderAt(src, float64(sample.frame)/24)
		if err != nil {
			t.Fatalf("%v: %v", err, r.Diags)
		}
		pix := img.RGBAAt(320, 180)
		got := "empty"
		if pix.R > 180 {
			got = "red"
		} else if pix.B > 180 {
			got = "blue"
		}
		if got != sample.want {
			t.Fatalf("frame %d got %s (%v), want %s", sample.frame, got, pix, sample.want)
		}
	}
	for _, bad := range []string{"file=../take.mjpeg", "file=missing.mjpeg", "file=take.mjpeg loop=maybe", "file=take.mjpeg at=-1s", "file=raw.mp4"} {
		if r := CheckIn("video \"test\"\nscene test 2s\n  movie "+bad+"\n", dir); r.OK {
			t.Fatal(bad)
		}
	}
}
