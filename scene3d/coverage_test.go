package scene3d

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestSubpixelStripRetainsCoverageAndOcclusion(t *testing.T) {
	const width, height = 128, 96
	w := NewWorld()
	w.Style = Studio
	w.Camera = Camera{Eye: Vec{Z: 3}, FOV: 40}
	v := w.view(width, height, 0)
	strip := NewObject(Primitive("box"))
	// At this pose an opaque half-pixel-wide strip straddles two pixel
	// columns. Both pixel centers miss it.
	strip.Scale = Vec{.5 * 3 / v.focal, 1.7, .03}
	strip.Color = color.RGBA{192, 161, 113, 255}
	cap := NewObject(Primitive("box"))
	cap.At, cap.Scale = Vec{0, .34, .3}, Vec{.5, .42, .08}
	cap.Color = color.RGBA{36, 75, 131, 255}
	r := &Renderer{TransparentBackground: true, EnablePicking: true}
	draw := func(objects ...Object) *image.RGBA {
		w.Objects = objects
		im := image.NewRGBA(image.Rect(0, 0, width, height))
		if err := r.Draw(im, w, 0); err != nil {
			t.Fatal(err)
		}
		return im
	}
	stripOnly := draw(strip)
	row := height/2 + 5
	for _, x := range []int{width/2 - 1, width / 2} {
		if alpha := stripOnly.RGBAAt(x, row).A; alpha != 64 {
			t.Fatalf("quarter-covered column %d: alpha %d", x, alpha)
		}
		if _, ok := r.ObjectAt(x, row); ok {
			t.Fatal("point picking should sample the center ray")
		}
	}
	coverOnly := draw(cap)
	frontFirst, frontLast := draw(cap, strip), draw(strip, cap)
	if !bytes.Equal(frontFirst.Pix, frontLast.Pix) {
		t.Fatal("depth-tested subpixel coverage changed with the draw order")
	}
	// A cap in front erases all traces of the strip in its interior.
	for y := 29; y <= 35; y++ {
		for x := width/2 - 1; x <= width/2; x++ {
			a, b := coverOnly.RGBAAt(x, y), frontLast.RGBAAt(x, y)
			if a.A != 255 || a != b {
				t.Fatalf("occluded strip at (%d,%d) changed cap from %v to %v", x, y, a, b)
			}
		}
	}
}

func TestCoveredSamplesUseWinningSurfaceColor(t *testing.T) {
	old := color.RGBA{255, 0, 0, 255}
	live := color.RGBA{0, 0, 255, 255}
	// The second face crosses the first at screen x=.5. Both completely cover the
	// pixel, but off-center rays alternate which face is in front.
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst.SetRGBA(0, 0, old)
	cell := coveragePixel{centerDepth: 1, depth: [4]float32{1, 1, 1, 1}, color: [4]color.RGBA{old, old, old, old}}
	buf := coverageBuffer{width: 1, height: 1, bounds: dst.Rect, cells: []coveragePixel{cell}, rows: []int{0, 1}, weight: 1}
	a := sample{x: -2, y: -2, q: .75}
	b := sample{x: 4, y: -2, q: 1.35}
	c := sample{x: -2, y: 4, q: .75}
	p := palette{plain: true}
	p.colors[0][0] = live
	f := fragmentShader{a: &a, b: &b, c: &c, ux: 1. / 6, vx: 0, paint: &p}
	buf.triangle(dst, []float32{1}, &f, 0, 1./6)
	// Positive X offsets are closer; their color comes from the new surface.
	for k, o := range coverageOffsets {
		if o.x > 0 && buf.cells[0].color[k] != live {
			t.Errorf("offset %d now has new depth %.4f, wrong color %v", k, buf.cells[0].depth[k], buf.cells[0].color[k])
		}
	}
}

func TestNearClippedStripRetainsCoverage(t *testing.T) {
	w := NewWorld()
	w.Style = Studio
	w.Camera = Camera{Eye: Vec{Z: 3}, FOV: 40}
	// Same front face and sides until after the camera. Changing only the
	// invisible tail behind the camera shifts the bounding-box center.
	draw := func(nearEnd, farEnd float64) ([]byte, int, int) {
		o := NewObject(Primitive("box"))
		o.Scale = Vec{.002, .35, farEnd - nearEnd}
		o.At = Vec{.032, 0, (nearEnd + farEnd) * .5}
		w.Objects = []Object{o}
		img := image.NewRGBA(image.Rect(0, 0, 128, 96))
		r := &Renderer{TransparentBackground: true}
		if e := r.Draw(img, w, 0); e != nil {
			t.Fatal(e)
		}
		n := 0
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] > 0 && img.Pix[i] < 255 {
				n++
			}
		}
		return img.Pix, len(r.detail.cells), n
	}
	a, ca, pa := draw(2.05, 3.04)
	b, cb, pb := draw(2.05, 4.10)
	if ca == 0 || cb == 0 || pa == 0 || pb == 0 || !bytes.Equal(a, b) {
		t.Fatalf("moving only the hidden tail changed coverage: short tail %d cells, %d partial pixels; long tail %d cells, %d partial pixels", ca, pa, cb, pb)
	}
}
