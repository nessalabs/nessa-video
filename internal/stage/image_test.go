package stage

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
	"testing"

	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/motion"
	"github.com/nessalabs/nessa-video/internal/render"
	"github.com/nessalabs/nessa-video/internal/render/canvas"
	"github.com/nessalabs/nessa-video/internal/resolve"
	"github.com/nessalabs/nessa-video/internal/selector"
)

func makeTestPNG(t *testing.T, w, h int, fill color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, fill)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func findByID(t *testing.T, root *c.Element, id string) *c.Element {
	t.Helper()
	sel, err := selector.ParseSelector("#" + id)
	if err != nil {
		t.Fatalf("selector #%s: %v", id, err)
	}
	els := c.Select(root, sel)
	if len(els) != 1 {
		t.Fatalf("expected 1 element for #%s, got %d", id, len(els))
	}
	return els[0]
}

func TestImagePrimitiveEndToEnd(t *testing.T) {
	magenta := color.RGBA{R: 220, G: 40, B: 180, A: 255}
	shotPNG := makeTestPNG(t, 400, 200, magenta)
	bigPNG := makeTestPNG(t, 800, 400, magenta)
	iconPNG := makeTestPNG(t, 64, 48, magenta)

	files := map[string][]byte{
		"shot.png": shotPNG,
		"big.png":  bigPNG,
		"icon.png": iconPNG,
	}
	opt := resolve.Options{
		ReadFile: func(path string) ([]byte, error) {
			b, ok := files[path]
			if !ok {
				return nil, fmt.Errorf("not found: %s", path)
			}
			return b, nil
		},
	}

	res := resolve.ScriptWith(`video "img" size=1280x720
scene main
  image #shot file="shot.png" w=320 r=12
`, opt)
	if res.Diags.HasErrors() {
		t.Fatalf("unexpected resolve errors: %v", res.Diags)
	}
	sc := res.Video.Scenes[0]
	shotEl := findByID(t, sc.Root, "shot")
	if shotEl.Image == nil {
		t.Fatal("#shot Image is nil after resolve")
	}

	ras, err := canvas.New()
	if err != nil {
		t.Fatalf("canvas.New: %v", err)
	}
	p := motion.New(res.Video, motion.DefaultTimings())
	st := &Stage{Tokens: res.Video.Tokens, Measure: ras, W: 1280, H: 720}
	lay := st.Layouts(p)[sc]

	box, ok := lay.Boxes[shotEl]
	if !ok {
		t.Fatal("#shot missing from layout boxes")
	}
	// 400x200 image with only w=320 must preserve 2:1 aspect ratio -> 320x160.
	if math.Abs(box.W-320) > 0.01 || math.Abs(box.H-160) > 0.01 {
		t.Errorf("laid out box = %.2fx%.2f, want 320x160", box.W, box.H)
	}

	frame := st.Frame(sc, lay, p.Scenes[0].End())
	var imgOp *render.Op
	for i := range frame.Ops {
		if frame.Ops[i].Kind == render.ImageOp {
			imgOp = &frame.Ops[i]
			break
		}
	}
	if imgOp == nil {
		t.Fatalf("expected ImageOp in display list (%d ops)", len(frame.Ops))
	}
	if imgOp.R != 12 {
		t.Errorf("ImageOp.R = %v, want 12", imgOp.R)
	}
	if math.Abs(imgOp.Opacity-1.0) > 0.01 {
		t.Errorf("ImageOp.Opacity = %v, want 1.0", imgOp.Opacity)
	}

	dst := image.NewRGBA(image.Rect(0, 0, 1280, 720))
	if err := ras.Rasterize(frame, dst); err != nil {
		t.Fatalf("Rasterize: %v", err)
	}

	// Verify rendered center pixel matches the source magenta PNG.
	cx, cy := apply(imgOp.M, box.CX(), box.CY())
	got := dst.RGBAAt(int(math.Round(cx)), int(math.Round(cy)))
	if math.Abs(float64(got.R)-float64(magenta.R)) > 4 ||
		math.Abs(float64(got.G)-float64(magenta.G)) > 4 ||
		math.Abs(float64(got.B)-float64(magenta.B)) > 4 {
		t.Errorf("center pixel at (%d,%d) = %+v, want ~%+v", int(cx), int(cy), got, magenta)
	}

	// Verify corner outside the r=12 rounded mask stayed background (not magenta).
	tlx, tly := apply(imgOp.M, box.X+1, box.Y+1)
	corner := dst.RGBAAt(int(math.Round(tlx)), int(math.Round(tly)))
	if math.Abs(float64(corner.R)-float64(magenta.R)) < 40 {
		t.Errorf("rounded corner pixel (%d,%d) = %+v should be masked to background, not magenta", int(tlx), int(tly), corner)
	}

	// Verify h-only scaling, default fit-down scaling, and no-upscale for small icons.
	res2 := resolve.ScriptWith(`video "sizing" size=1280x720
scene sizing
  row
    image #honly file="shot.png" h=100
    image #big file="big.png"
    image #icon file="icon.png"
`, opt)
	if res2.Diags.HasErrors() {
		t.Fatalf("sizing resolve errors: %v", res2.Diags)
	}
	sc2 := res2.Video.Scenes[0]
	lay2 := st.Layout(sc2)
	hBox := lay2.Boxes[findByID(t, sc2.Root, "honly")]
	if math.Abs(hBox.W-200) > 0.01 || math.Abs(hBox.H-100) > 0.01 {
		t.Errorf("h-only box = %.2fx%.2f, want 200x100", hBox.W, hBox.H)
	}
	bigBox := lay2.Boxes[findByID(t, sc2.Root, "big")]
	if math.Abs(bigBox.W-480) > 0.01 || math.Abs(bigBox.H-240) > 0.01 {
		t.Errorf("default fit-down box = %.2fx%.2f, want 480x240", bigBox.W, bigBox.H)
	}
	iconBox := lay2.Boxes[findByID(t, sc2.Root, "icon")]
	if math.Abs(iconBox.W-64) > 0.01 || math.Abs(iconBox.H-48) > 0.01 {
		t.Errorf("small icon box = %.2fx%.2f, want 64x48 (no upscaling)", iconBox.W, iconBox.H)
	}
}

func TestImageFocusPopAndPulse(t *testing.T) {
	pngBytes := makeTestPNG(t, 200, 100, color.RGBA{R: 50, G: 180, B: 230, A: 255})
	opt := resolve.Options{
		ReadFile: func(path string) ([]byte, error) {
			if path == "shot.png" {
				return pngBytes, nil
			}
			return nil, fmt.Errorf("missing %s", path)
		},
	}

	res := resolve.ScriptWith(`video "t" size=1280x720
scene s
  image #shot file="shot.png" w=300 r=10 opacity=0.8 enter=pop
  focus #shot
  pulse #shot for=0.6s
`, opt)
	if res.Diags.HasErrors() {
		t.Fatalf("resolve errors: %v", res.Diags)
	}
	sc := res.Video.Scenes[0]
	p := motion.New(res.Video, motion.DefaultTimings())
	sp := p.Scenes[0]
	st := &Stage{Tokens: res.Video.Tokens, Measure: mono{}, W: 1280, H: 720}
	lay := st.Layouts(p)[sc]
	tl := sp.Timeline()

	findImageOp := func(l *render.List) (render.Op, bool) {
		for _, op := range l.Ops {
			if op.Kind == render.ImageOp {
				return op, true
			}
		}
		return render.Op{}, false
	}
	countStrokePaths := func(l *render.List) int {
		n := 0
		for _, op := range l.Ops {
			if op.Kind == render.PathOp && op.Stroke.A > 0 {
				if op.Fill.A > 0 {
					t.Errorf("image border should not have opaque fill, got %+v", op.Fill)
				}
				n++
			}
		}
		return n
	}

	// Rest frame (after enter=pop completes, just before focus step starts).
	restFrame := st.Frame(sc, lay, sp.At(tl[0].Start-0.05))
	restImg, ok := findImageOp(restFrame)
	if !ok {
		t.Fatal("missing ImageOp in rest frame")
	}
	if math.Abs(restImg.Opacity-0.8) > 0.02 {
		t.Errorf("rest ImageOp.Opacity = %v, want 0.8", restImg.Opacity)
	}
	if n := countStrokePaths(restFrame); n != 0 {
		t.Errorf("rest frame had %d border stroke paths, want 0", n)
	}

	// Mid-enter=pop frame: scale should be less than rest scale.
	popFrame := st.Frame(sc, lay, sp.At(motion.DefaultTimings().Lead+0.12))
	popImg, ok := findImageOp(popFrame)
	if !ok {
		t.Fatal("missing ImageOp during enter=pop")
	}
	if popImg.M[0] >= restImg.M[0] {
		t.Errorf("mid-pop scale M[0]=%v should be < rest M[0]=%v", popImg.M[0], restImg.M[0])
	}

	// Focused frame (after focus finishes, before pulse starts): border stroke appears.
	focusFrame := st.Frame(sc, lay, sp.At(tl[1].Start-0.05))
	if n := countStrokePaths(focusFrame); n != 1 {
		t.Errorf("focus frame stroke paths = %d, want 1 crisp highlight border", n)
	}

	// Mid-pulse frame: image scales up AND expanding pulse halo ring is drawn in addition to focus border.
	pulseFrame := st.Frame(sc, lay, sp.At(tl[1].Start+tl[1].Dur*0.5))
	pulseImg, ok := findImageOp(pulseFrame)
	if !ok {
		t.Fatal("missing ImageOp during pulse")
	}
	if pulseImg.M[0] <= restImg.M[0]*1.04 {
		t.Errorf("pulse scale M[0]=%v, rest M[0]=%v (expected ~1.06x)", pulseImg.M[0], restImg.M[0])
	}
	if n := countStrokePaths(pulseFrame); n < 2 {
		t.Errorf("pulse frame stroke paths = %d, want >= 2 (pulse halo + focus border)", n)
	}
}

func TestImageDiagnostics(t *testing.T) {
	pngBytes := makeTestPNG(t, 16, 16, color.RGBA{R: 10, G: 20, B: 30, A: 255})
	read := func(path string) ([]byte, error) {
		switch path {
		case "ok.png":
			return pngBytes, nil
		case "corrupt.png":
			return []byte("not a png"), nil
		default:
			return nil, fmt.Errorf("no such file")
		}
	}

	cases := []struct {
		name    string
		src     string
		opt     resolve.Options
		wantMsg string
	}{
		{
			name:    "missing file prop",
			src:     "video \"t\"\nscene s\n  image #a w=200\n",
			opt:     resolve.Options{ReadFile: read},
			wantMsg: "file=",
		},
		{
			name:    "nil ReadFile",
			src:     "video \"t\"\nscene s\n  image #a file=\"ok.png\"\n",
			opt:     resolve.Options{},
			wantMsg: "cannot be read",
		},
		{
			name:    "unreadable file",
			src:     "video \"t\"\nscene s\n  image #a file=\"missing.png\"\n",
			opt:     resolve.Options{ReadFile: read},
			wantMsg: "cannot read image",
		},
		{
			name:    "corrupt image",
			src:     "video \"t\"\nscene s\n  image #a file=\"corrupt.png\"\n",
			opt:     resolve.Options{ReadFile: read},
			wantMsg: "cannot decode image",
		},
		{
			name:    "bad opacity",
			src:     "video \"t\"\nscene s\n  image #a file=\"ok.png\" opacity=1.5\n",
			opt:     resolve.Options{ReadFile: read},
			wantMsg: "bad opacity",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := resolve.ScriptWith(tc.src, tc.opt)
			if !res.Diags.HasErrors() {
				t.Fatalf("expected error containing %q, got none", tc.wantMsg)
			}
			got := fmt.Sprintf("%+v", res.Diags)
			if !strings.Contains(got, tc.wantMsg) {
				t.Errorf("diags = %q, want substring %q", got, tc.wantMsg)
			}
		})
	}
}

func TestWorldCarryOverAcrossScenes(t *testing.T) {
	res := resolve.Script(`video "t" size=1280x720
scene one 2s "First"
  world style=clay
    box at=0,0,0 scale=1,1,1 color=#4488cc
  title #t1 "Step 1"

scene two 2s "Second"
  title #t2 "Step 2"

scene three 2s "Third"
  clear
  title #t3 "Back to 2D"

scene four 2s "Fourth"
  world style=clay
    sphere at=0,0,0 scale=0.8 color=#cc4488

scene five 2s "Fifth"
  world style=clay
    cylinder at=0,0,0 scale=0.5,1,0.5 color=#44cc88
`)
	if res.Diags.HasErrors() {
		t.Fatalf("unexpected resolve errors: %v", res.Diags)
	}
	if len(res.Video.Scenes) != 5 {
		t.Fatalf("got %d scenes, want 5", len(res.Video.Scenes))
	}
	s1, s2, s3, s4, s5 := res.Video.Scenes[0], res.Video.Scenes[1], res.Video.Scenes[2], res.Video.Scenes[3], res.Video.Scenes[4]

	if s1.World == nil {
		t.Fatal("scene one should have a 3D world")
	}
	if s2.World != s1.World {
		t.Fatalf("scene two should inherit scene one's 3D world (got %p, want %p)", s2.World, s1.World)
	}
	if s3.World != nil {
		t.Fatalf("scene three starts with clear and should drop the 3D world, got %p", s3.World)
	}
	if s4.World == nil || s4.World == s1.World {
		t.Fatalf("scene four should have its own new 3D world")
	}
	if s5.World == nil || s5.World == s4.World {
		t.Fatalf("scene five defines a new world and should replace scene four's world")
	}
}
