package scene3d

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestEquirectangularAxesAndCameraMotion(t *testing.T) {
	w := NewWorld()
	w.Backdrop = image.NewNRGBA(image.Rect(12, 14, 76, 46))
	red, green, blue, yellow, zenith, nadir := color.NRGBA{200, 0, 0, 255}, color.NRGBA{0, 190, 0, 255}, color.NRGBA{0, 0, 180, 255}, color.NRGBA{200, 190, 0, 255}, color.NRGBA{210, 215, 255, 255}, color.NRGBA{60, 52, 29, 255}
	for y := range 32 {
		for x := range 64 {
			cl := [4]color.NRGBA{red, green, blue, yellow}[((x+8)/16)%4]
			if y < 4 {
				cl = zenith
			} else if y >= 28 {
				cl = nadir
			}
			w.Backdrop.SetNRGBA(x+12, y+14, cl)
		}
	}
	r := Renderer{}
	img := image.NewRGBA(image.Rect(3, 7, 12, 16))
	for _, tc := range []struct {
		axis Vec
		want color.NRGBA
	}{{Vec{Z: 1}, red}, {Vec{X: -1}, green}, {Vec{Z: -1}, blue}, {Vec{X: 1}, yellow}, {Vec{Y: 1}, zenith}, {Vec{Y: -1}, nadir}} {
		w.Camera.Target = Vec{X: 3, Y: 2}
		w.Camera.Eye = w.Camera.Target.sub(tc.axis)
		if err := r.Draw(img, w, 0); err != nil {
			t.Fatal(err)
		}
		if got := img.RGBAAt(7, 11); got != color.RGBA(tc.want) {
			t.Errorf("%v sampled %v, want %v", tc.axis, got, tc.want)
		}
	}
	w.Camera.Target = Vec{}
	w.Camera.Eye = Vec{Z: 3}
	w.Camera.Orbit = 90
	if err := r.Draw(img, w, 1); err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(7, 11); got != color.RGBA(green) {
		t.Fatal("orbit did not rotate panorama", got)
	}
	r.TransparentBackground = true
	if err := r.Draw(img, w, 1); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(img.Pix, make([]byte, len(img.Pix))) {
		t.Fatal("panorama is visible on the floating transparent layer")
	}
}

func TestPanoramaSeamAndPartialAlpha(t *testing.T) {
	w := NewWorld()
	w.Background = color.RGBA{0, 50, 0, 255}
	w.Camera.Eye, w.Camera.Target = Vec{Z: -3}, Vec{}
	w.Backdrop = image.NewNRGBA(image.Rect(0, 0, 4, 2))
	for y := range 2 {
		w.Backdrop.SetNRGBA(0, y, color.NRGBA{100, 0, 0, 255})
		w.Backdrop.SetNRGBA(3, y, color.NRGBA{0, 0, 100, 0})
	}
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst.SetRGBA(0, 0, color.RGBA{0, 0, 80, 128})
	w.CompositePanorama(dst, 0)
	// The seam averages red 100 and flat backdrop green 50. A half-covered
	// foreground surface transmits half of that average.
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{25, 12, 80, 255}) {
		t.Fatalf("seam or alpha compositing: %v", got)
	}
}
