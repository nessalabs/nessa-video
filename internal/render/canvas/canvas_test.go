package canvas_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/nessalabs/nessa-video/internal/render"
	"github.com/nessalabs/nessa-video/internal/render/canvas"
)

func newSolidImage(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func assertPixelNear(t *testing.T, img *image.RGBA, x, y int, want color.RGBA, tol uint8) {
	t.Helper()
	got := img.RGBAAt(x, y)
	diff := func(a, b uint8) uint8 {
		if a > b {
			return a - b
		}
		return b - a
	}
	if diff(got.R, want.R) > tol || diff(got.G, want.G) > tol || diff(got.B, want.B) > tol || diff(got.A, want.A) > tol {
		t.Fatalf("pixel (%d,%d) = %+v, want %+v (tol %d)", x, y, got, want, tol)
	}
}

func newTestCanvas(t *testing.T) *canvas.Canvas {
	t.Helper()
	c, err := canvas.New()
	if err != nil {
		t.Fatalf("canvas.New() failed: %v", err)
	}
	return c
}

func TestImageOpPlacementScalingAndOrientation(t *testing.T) {
	c := newTestCanvas(t)

	// 4-quadrant source image (20x20) to verify orientation (top/bottom, left/right).
	src := image.NewRGBA(image.Rect(0, 0, 20, 20))
	topLeft := color.RGBA{220, 30, 30, 255}
	topRight := color.RGBA{30, 220, 30, 255}
	botLeft := color.RGBA{30, 30, 220, 255}
	botRight := color.RGBA{220, 220, 30, 255}
	for y := 0; y < 20; y++ {
		for x := 0; x < 20; x++ {
			switch {
			case y < 10 && x < 10:
				src.SetRGBA(x, y, topLeft)
			case y < 10 && x >= 10:
				src.SetRGBA(x, y, topRight)
			case y >= 10 && x < 10:
				src.SetRGBA(x, y, botLeft)
			default:
				src.SetRGBA(x, y, botRight)
			}
		}
	}

	bg := color.NRGBA{20, 30, 40, 255}
	bgRGBA := color.RGBA{20, 30, 40, 255}
	dst := image.NewRGBA(image.Rect(0, 0, 140, 120))
	list := &render.List{
		W:  140,
		H:  120,
		BG: bg,
		Ops: []render.Op{
			{
				Kind:    render.ImageOp,
				M:       render.Identity(),
				Img:     src,
				X:       30,
				Y:       20,
				W:       60, // 3x horizontal scale
				H:       40, // 2x vertical scale
				Opacity: 1.0,
			},
		},
	}
	if err := c.Rasterize(list, dst); err != nil {
		t.Fatalf("Rasterize failed: %v", err)
	}

	// Outside target rect [30, 90) x [20, 60) must remain background.
	for _, pt := range [][2]int{{5, 5}, {29, 30}, {90, 30}, {50, 19}, {50, 60}, {135, 115}} {
		assertPixelNear(t, dst, pt[0], pt[1], bgRGBA, 0)
	}

	// Inside each quadrant of [30, 90) x [20, 60):
	assertPixelNear(t, dst, 40, 28, topLeft, 2)
	assertPixelNear(t, dst, 75, 28, topRight, 2)
	assertPixelNear(t, dst, 40, 50, botLeft, 2)
	assertPixelNear(t, dst, 75, 50, botRight, 2)
}

func TestImageOpTransformAndSubImage(t *testing.T) {
	c := newTestCanvas(t)

	// Sub-image with non-zero Bounds().Min = (10, 10).
	full := newSolidImage(40, 40, color.RGBA{0, 0, 0, 255})
	subCol := color.RGBA{180, 90, 210, 255}
	for y := 10; y < 30; y++ {
		for x := 10; x < 30; x++ {
			full.SetRGBA(x, y, subCol)
		}
	}
	sub := full.SubImage(image.Rect(10, 10, 30, 30))

	bg := color.NRGBA{10, 10, 10, 255}
	bgRGBA := color.RGBA{10, 10, 10, 255}
	dst := image.NewRGBA(image.Rect(0, 0, 160, 160))

	// Local rect [10, 20] size 20x20 transformed by ScaleAt(2, 0, 0) + Translate(5, 5)
	// => frame rect [25, 65) x [45, 85).
	m := render.Translate(5, 5).Mul(render.ScaleAt(2, 0, 0))
	list := &render.List{
		W:  160,
		H:  160,
		BG: bg,
		Ops: []render.Op{
			{
				Kind:    render.ImageOp,
				M:       m,
				Img:     sub,
				X:       10,
				Y:       20,
				W:       20,
				H:       20,
				Opacity: 1.0,
			},
			// Singular zero-scale op must be safely skipped.
			{
				Kind:    render.ImageOp,
				M:       render.ScaleAt(0, 50, 50),
				Img:     sub,
				X:       0,
				Y:       0,
				W:       20,
				H:       20,
				Opacity: 1.0,
			},
		},
	}
	if err := c.Rasterize(list, dst); err != nil {
		t.Fatalf("Rasterize failed: %v", err)
	}

	assertPixelNear(t, dst, 24, 60, bgRGBA, 0)
	assertPixelNear(t, dst, 65, 60, bgRGBA, 0)
	assertPixelNear(t, dst, 45, 44, bgRGBA, 0)
	assertPixelNear(t, dst, 45, 85, bgRGBA, 0)
	assertPixelNear(t, dst, 45, 65, subCol, 1)
}

func TestImageOpOpacity(t *testing.T) {
	c := newTestCanvas(t)

	src := newSolidImage(40, 40, color.RGBA{200, 100, 0, 255})
	bg := color.NRGBA{0, 0, 100, 255}
	bgRGBA := color.RGBA{0, 0, 100, 255}
	dst := image.NewRGBA(image.Rect(0, 0, 160, 80))

	list := &render.List{
		W:  160,
		H:  80,
		BG: bg,
		Ops: []render.Op{
			// 50% opacity at [10, 50) x [20, 60)
			{
				Kind:    render.ImageOp,
				M:       render.Identity(),
				Img:     src,
				X:       10,
				Y:       20,
				W:       40,
				H:       40,
				Opacity: 0.5,
			},
			// 0 opacity at [60, 100) x [20, 60) -> skipped
			{
				Kind:    render.ImageOp,
				M:       render.Identity(),
				Img:     src,
				X:       60,
				Y:       20,
				W:       40,
				H:       40,
				Opacity: 0,
			},
			// >1 opacity at [110, 150) x [20, 60) -> clamped to full opacity
			{
				Kind:    render.ImageOp,
				M:       render.Identity(),
				Img:     src,
				X:       110,
				Y:       20,
				W:       40,
				H:       40,
				Opacity: 1.5,
			},
		},
	}
	if err := c.Rasterize(list, dst); err != nil {
		t.Fatalf("Rasterize failed: %v", err)
	}

	// 50% blend of (200,100,0) over (0,0,100) = (100, 50, 50, 255)
	assertPixelNear(t, dst, 30, 40, color.RGBA{100, 50, 50, 255}, 2)
	// Opacity 0 skipped -> pure background
	assertPixelNear(t, dst, 80, 40, bgRGBA, 0)
	// Opacity > 1 clamped -> pure source
	assertPixelNear(t, dst, 130, 40, color.RGBA{200, 100, 0, 255}, 1)
}

func TestImageOpRoundedCorners(t *testing.T) {
	c := newTestCanvas(t)

	src := newSolidImage(80, 80, color.RGBA{240, 50, 50, 255})
	bg := color.NRGBA{10, 20, 30, 255}
	bgRGBA := color.RGBA{10, 20, 30, 255}
	dst := image.NewRGBA(image.Rect(0, 0, 120, 120))

	list := &render.List{
		W:  120,
		H:  120,
		BG: bg,
		Ops: []render.Op{
			{
				Kind:    render.ImageOp,
				M:       render.Identity(),
				Img:     src,
				X:       20,
				Y:       20,
				W:       80,
				H:       80,
				R:       20,
				Opacity: 1.0,
			},
		},
	}
	if err := c.Rasterize(list, dst); err != nil {
		t.Fatalf("Rasterize failed: %v", err)
	}

	// All four outer corners of [20, 100) x [20, 100) must remain background due to R=20.
	for _, pt := range [][2]int{{20, 20}, {99, 20}, {20, 99}, {99, 99}} {
		assertPixelNear(t, dst, pt[0], pt[1], bgRGBA, 0)
	}
	// Center and inner edge midpoints must show the image.
	wantImg := color.RGBA{240, 50, 50, 255}
	for _, pt := range [][2]int{{60, 60}, {60, 23}, {60, 96}, {23, 60}, {96, 60}} {
		assertPixelNear(t, dst, pt[0], pt[1], wantImg, 1)
	}
}

func TestImageOpRoundedCornersWithOpacity(t *testing.T) {
	c := newTestCanvas(t)

	src := newSolidImage(80, 80, color.RGBA{200, 0, 0, 255})
	bg := color.NRGBA{0, 0, 200, 255}
	bgRGBA := color.RGBA{0, 0, 200, 255}
	dst := image.NewRGBA(image.Rect(0, 0, 120, 120))

	list := &render.List{
		W:  120,
		H:  120,
		BG: bg,
		Ops: []render.Op{
			{
				Kind:    render.ImageOp,
				M:       render.Identity(),
				Img:     src,
				X:       20,
				Y:       20,
				W:       80,
				H:       80,
				R:       20,
				Opacity: 0.5,
			},
		},
	}
	if err := c.Rasterize(list, dst); err != nil {
		t.Fatalf("Rasterize failed: %v", err)
	}

	assertPixelNear(t, dst, 20, 20, bgRGBA, 0)
	assertPixelNear(t, dst, 60, 60, color.RGBA{100, 0, 100, 255}, 3)
}

func TestDrawOrderPathImagePath(t *testing.T) {
	c := newTestCanvas(t)

	bg := color.NRGBA{15, 15, 15, 255}
	bgRGBA := color.RGBA{15, 15, 15, 255}
	blue := color.NRGBA{20, 60, 220, 255}
	green := color.RGBA{30, 200, 50, 255}
	red := color.NRGBA{230, 30, 30, 255}

	img := newSolidImage(60, 60, green)
	dst := image.NewRGBA(image.Rect(0, 0, 120, 120))

	list := &render.List{
		W:  120,
		H:  120,
		BG: bg,
		Ops: []render.Op{
			// 1. Background PathOp covering [10, 110) x [10, 110)
			{
				Kind: render.PathOp,
				M:    render.Identity(),
				D:    "M 10 10 L 110 10 L 110 110 L 10 110 Z",
				Fill: blue,
			},
			// 2. ImageOp covering [30, 90) x [30, 90) on top of first PathOp
			{
				Kind:    render.ImageOp,
				M:       render.Identity(),
				Img:     img,
				X:       30,
				Y:       30,
				W:       60,
				H:       60,
				Opacity: 1.0,
			},
			// 3. Overlay PathOp covering [50, 70) x [50, 70) on top of ImageOp
			{
				Kind: render.PathOp,
				M:    render.Identity(),
				D:    "M 50 50 L 70 50 L 70 70 L 50 70 Z",
				Fill: red,
			},
		},
	}
	if err := c.Rasterize(list, dst); err != nil {
		t.Fatalf("Rasterize failed: %v", err)
	}

	assertPixelNear(t, dst, 5, 5, bgRGBA, 0)
	assertPixelNear(t, dst, 20, 20, color.RGBA{20, 60, 220, 255}, 1)
	assertPixelNear(t, dst, 40, 40, green, 1)
	assertPixelNear(t, dst, 60, 60, color.RGBA{230, 30, 30, 255}, 1)
}

func TestClipPathOp(t *testing.T) {
	c := newTestCanvas(t)

	bg := color.NRGBA{25, 25, 25, 255}
	bgRGBA := color.RGBA{25, 25, 25, 255}
	red := color.NRGBA{220, 40, 40, 255}
	redRGBA := color.RGBA{220, 40, 40, 255}

	t.Run("rect clip", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 120, 120))
		clip := [4]float64{30, 40, 50, 30}
		list := &render.List{
			W:  120,
			H:  120,
			BG: bg,
			Ops: []render.Op{
				{
					Kind: render.PathOp,
					M:    render.Identity(),
					D:    "M 0 0 L 120 0 L 120 120 L 0 120 Z",
					Fill: red,
					Clip: &clip,
				},
			},
		}
		if err := c.Rasterize(list, dst); err != nil {
			t.Fatalf("Rasterize failed: %v", err)
		}

		// Inside clip [30, 80) x [40, 70)
		assertPixelNear(t, dst, 30, 40, redRGBA, 1)
		assertPixelNear(t, dst, 55, 55, redRGBA, 1)
		assertPixelNear(t, dst, 79, 69, redRGBA, 1)

		// Outside clip
		for _, pt := range [][2]int{{5, 5}, {29, 55}, {80, 55}, {55, 39}, {55, 70}, {110, 110}} {
			assertPixelNear(t, dst, pt[0], pt[1], bgRGBA, 0)
		}
	})

	t.Run("rounded clip with transform", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 160, 160))
		// Local clip [10, 10, 40, 40] with ClipR=10 scaled by 2x => frame [20, 100) x [20, 100) with radius 20.
		clip := [4]float64{10, 10, 40, 40}
		list := &render.List{
			W:  160,
			H:  160,
			BG: bg,
			Ops: []render.Op{
				{
					Kind:  render.PathOp,
					M:     render.ScaleAt(2, 0, 0),
					D:     "M 0 0 L 80 0 L 80 80 L 0 80 Z",
					Fill:  red,
					Clip:  &clip,
					ClipR: 10,
				},
			},
		}
		if err := c.Rasterize(list, dst); err != nil {
			t.Fatalf("Rasterize failed: %v", err)
		}

		// Center of transformed clip is red.
		assertPixelNear(t, dst, 60, 60, redRGBA, 1)
		// Corners of transformed clip rect are masked out by ClipR.
		for _, pt := range [][2]int{{20, 20}, {99, 20}, {20, 99}, {99, 99}} {
			assertPixelNear(t, dst, pt[0], pt[1], bgRGBA, 0)
		}
		// Outside transformed clip is background.
		assertPixelNear(t, dst, 10, 60, bgRGBA, 0)
		assertPixelNear(t, dst, 110, 60, bgRGBA, 0)
	})
}

func TestClipImageOpAndTextOp(t *testing.T) {
	c := newTestCanvas(t)

	bg := color.NRGBA{10, 10, 10, 255}
	bgRGBA := color.RGBA{10, 10, 10, 255}
	imgCol := color.RGBA{40, 210, 180, 255}
	src := newSolidImage(100, 100, imgCol)

	t.Run("clipped ImageOp", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 120, 120))
		clip := [4]float64{40, 40, 40, 40}
		list := &render.List{
			W:  120,
			H:  120,
			BG: bg,
			Ops: []render.Op{
				{
					Kind:    render.ImageOp,
					M:       render.Identity(),
					Img:     src,
					X:       10,
					Y:       10,
					W:       100,
					H:       100,
					Opacity: 1.0,
					Clip:    &clip,
				},
			},
		}
		if err := c.Rasterize(list, dst); err != nil {
			t.Fatalf("Rasterize failed: %v", err)
		}

		assertPixelNear(t, dst, 60, 60, imgCol, 1)
		// Inside image rect [10, 110) but outside clip [40, 80) -> must stay background.
		assertPixelNear(t, dst, 20, 20, bgRGBA, 0)
		assertPixelNear(t, dst, 95, 95, bgRGBA, 0)
	})

	t.Run("clipped TextOp", func(t *testing.T) {
		dst := image.NewRGBA(image.Rect(0, 0, 200, 80))
		clip := [4]float64{10, 10, 35, 50}
		list := &render.List{
			W:  200,
			H:  80,
			BG: bg,
			Ops: []render.Op{
				{
					Kind:  render.TextOp,
					M:     render.Identity(),
					Text:  "MMMMMMMMMM",
					X:     10,
					Y:     45,
					Size:  28,
					Font:  "sans600",
					Color: color.NRGBA{255, 255, 255, 255},
					Clip:  &clip,
				},
			},
		}
		if err := c.Rasterize(list, dst); err != nil {
			t.Fatalf("Rasterize failed: %v", err)
		}

		// Expect non-background glyph pixels inside clip [10, 45) x [10, 60).
		insideNonBG := 0
		for y := 10; y < 60; y++ {
			for x := 10; x < 45; x++ {
				if dst.RGBAAt(x, y) != bgRGBA {
					insideNonBG++
				}
			}
		}
		if insideNonBG == 0 {
			t.Fatalf("expected text pixels inside clip rect, found none")
		}

		// Expect zero non-background pixels to the right of clip x >= 45.
		for y := 0; y < 80; y++ {
			for x := 45; x < 200; x++ {
				if got := dst.RGBAAt(x, y); got != bgRGBA {
					t.Fatalf("text leaked outside clip at (%d,%d): got %+v, want %+v", x, y, got, bgRGBA)
				}
			}
		}
	})
}
