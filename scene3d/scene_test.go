package scene3d

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
)

func picture(r *Renderer, w *World, t float64) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 160, 120))
	r.Draw(img, w, t)
	return img
}

func TestDepthAndRandomAccess(t *testing.T) {
	w := NewWorld()
	w.Camera = Camera{Eye: Vec{Z: 5}, FOV: 40}
	front, back := NewObject(Primitive("sphere")), NewObject(Primitive("box"))
	front.At.Z = 1
	front.Color = color.RGBA{248, 55, 25, 255}
	front.Bounce = .7
	back.Scale = Vec{2, 2, 1}
	back.Color = color.RGBA{5, 40, 239, 255}
	w.Objects = []Object{front, back}
	var r Renderer
	floorTime := math.Sqrt(2 * front.Bounce / w.Gravity)
	before := picture(&r, w, floorTime)
	if c := before.RGBAAt(80, 60); c.R <= c.B {
		t.Fatal("foreground sphere did not cover the box", c)
	}
	if bytes.Equal(before.Pix, picture(&r, w, 0).Pix) {
		t.Fatal("ball did not move")
	}
	slices.Reverse(w.Objects)
	if after := picture(&r, w, floorTime); !bytes.Equal(before.Pix, after.Pix) {
		t.Fatal("draw order or intervening frame changed the image")
	}
}

func TestLensClipsTrianglesAtTheEye(t *testing.T) {
	w := NewWorld()
	w.Style = Clay
	w.Camera = Camera{Eye: Vec{}, Target: Vec{Z: -1}, FOV: 50}
	renderTri := func(z float64) *image.RGBA {
		m, err := NewMesh([]Vertex{{Position: Vec{-1, -1, -2}}, {Position: Vec{1, -1, -2}}, {Position: Vec{0, 1, z}}}, [][3]int{{0, 1, 2}})
		if err != nil {
			t.Fatal(err)
		}
		w.Objects = []Object{NewObject(m)}
		return picture(new(Renderer), w, 0)
	}
	img := renderTri(.1)
	if img.RGBAAt(80, 60) == w.Background || img.RGBAAt(0, 0) != w.Background {
		t.Fatal("crossing triangle was lost or leaked beyond its projected edges")
	}
	w.Objects[0].At.Z = 5
	if img := picture(new(Renderer), w, 0); img.RGBAAt(80, 60) != w.Background {
		t.Fatal("triangle behind the camera was visible")
	}
}

func TestMotionInMetresAndSeconds(t *testing.T) {
	w := NewWorld()
	// At 90 degrees, K(sin(pi/4)) = 1.8540746773. The small-angle
	// approximation would cross the bottom substantially too early.
	pair := Pendulum(Vec{Y: 3}, 1, 90, .2, color.RGBA{}, Solid)
	bob := pair[1]
	bob.Release = 2
	quarter := 1.8540746773 / math.Sqrt(w.Gravity)
	for _, tc := range []struct{ seconds, x, y float64 }{{0, 1, 3}, {2, 1, 3}, {2 + quarter, 0, 2}, {2 + 2*quarter, -1, 3}, {2 + 4*quarter, 1, 3}} {
		p, _ := bob.pose(tc.seconds, w.Gravity)
		if math.Abs(p.X-tc.x) > 1e-5 || math.Abs(p.Y-tc.y) > 1e-5 {
			t.Fatalf("at %.3fs bob is %v", tc.seconds, p)
		}
	}
	long := Pendulum(Vec{}, 4, 90, .2, color.RGBA{}, Solid)[1]
	p, _ := long.pose(2*quarter, w.Gravity)
	if math.Abs(p.Y+4) > 1e-5 {
		t.Fatal("quadrupling length should double the period", p)
	}
	o := NewObject(Primitive("sphere"))
	o.At.Y, o.Bounce = .25, 2
	fall := math.Sqrt(4 / w.Gravity)
	for _, tc := range []struct{ sec, g, y float64 }{{0, 9.81, 2.25}, {fall, 9.81, .25}, {2 * fall, 9.81, 2.25}, {100, 0, 2.25}} {
		p, _ := o.pose(tc.sec, tc.g)
		if math.Abs(p.Y-tc.y) > 1e-8 {
			t.Fatal("bounce", tc, p)
		}
	}
}

func TestPresetsChangeTheRenderedSurfaceAndCadence(t *testing.T) {
	w := NewWorld()
	w.Objects = []Object{NewObject(Primitive("sphere"))}
	o := &w.Objects[0]
	o.Scale = Vec{2, 2, 2}
	o.Spin.Y = 130
	var r Renderer
	solid := picture(&r, w, 0)
	o.Texture = Checker
	checker := picture(&r, w, 0)
	w.Style = Clay
	clay := picture(&r, w, 0)
	if bytes.Equal(solid.Pix, checker.Pix) || bytes.Equal(checker.Pix, clay.Pix) {
		t.Fatal("texture or style was ignored")
	}
	w.Cadence = StopMotion
	if !bytes.Equal(clay.Pix, picture(&r, w, .06).Pix) || bytes.Equal(clay.Pix, picture(&r, w, .09).Pix) {
		t.Fatal("expected a held pose followed by the next twelfth-second pose")
	}
}

func TestShadowPreservesChannelsMatchingInk(t *testing.T) {
	// A fully occluded strip sweeps through every byte of direct illumination.
	// Its red and blue already match the ink. Only its green should darken.
	const width = 256
	w := NewWorld()
	w.Camera = Camera{Eye: Vec{Z: 2}, FOV: 40}
	v := w.view(width, width, 0)
	var shadow shadowMap
	shadow.begin(Vec{}, Vec{Z: 1}, 4)
	for i := range shadow.depth {
		shadow.depth[i] = 2
	}
	dst := image.NewRGBA(image.Rect(0, 0, width, 1))
	var depth [width]float32
	var illumination [width]uint8
	for x := range width {
		dst.SetRGBA(x, 0, color.RGBA{57, 175, 89, 255})
		depth[x], illumination[x] = 1, uint8(x)
	}
	shadow.shade(dst, v, depth[:], illumination[:])
	for x := range width {
		if rgb := dst.RGBAAt(x, 0); rgb.R != 57 || rgb.B != 89 {
			t.Fatalf("cast shadow changed a channel equal to its ink at illumination %d: %v", x, rgb)
		}
	}
	if dst.RGBAAt(width-1, 0).G >= dst.RGBAAt(0, 0).G {
		t.Fatal("expected stronger shadowing with more direct illumination to remove")
	}
}

func TestShadowOnReceiver(t *testing.T) {
	w := NewWorld()
	w.Camera = Camera{Eye: Vec{2, 3, 5}, FOV: 40}
	floor := NewObject(Primitive("plane"))
	floor.Scale = Vec{5, 1, 5}
	ball := NewObject(Primitive("sphere"))
	ball.At.Y = 1
	w.Objects = []Object{floor, ball}
	var r Renderer
	lit := picture(&r, w, 0)
	w.ShadowSpan = 6
	shadow := picture(&r, w, 0)
	w.Objects = []Object{floor}
	bare := picture(&r, w, 0)
	receiverPixels := 0
	for y := range 120 {
		for x := range 160 {
			if lit.RGBAAt(x, y) == bare.RGBAAt(x, y) && shadow.RGBAAt(x, y).R < lit.RGBAAt(x, y).R {
				receiverPixels++
			}
		}
	}
	if receiverPixels < 15 {
		t.Fatal("the ball did not cast a shadow onto the ground", receiverPixels)
	}
}

func TestCustomMesh(t *testing.T) {
	model := "v -1 -1 0\nv 1 -1 0\nv 1 1 0\nv -1 1 0\nvt 0 0\nvn 0 0 1\nf -4/1/1 -3/1/1 -2/1/1 -1/1/1\n"
	m, err := ReadOBJ(strings.NewReader(model))
	if err != nil || len(m.faces) != 2 {
		t.Fatalf("OBJ quad: %v", err)
	}
	w := NewWorld()
	w.Objects = []Object{NewObject(m)}
	if picture(new(Renderer), w, 0).RGBAAt(80, 60) == w.Background {
		t.Fatal("OBJ missing from image")
	}
	for _, f := range []string{"0 1 2", "1 2 99", "1/2/1 2 3", "1//2 2 3"} {
		if _, err := ReadOBJ(strings.NewReader(model + "f " + f)); err == nil {
			t.Fatal("accepted invalid indices", f)
		}
	}
	if _, err := NewMesh([]Vertex{{}}, [][3]int{{0, 1, 2}}); err == nil {
		t.Fatal("accepted missing indexed vertices")
	}
}

// Go reports warm single-worker frame time. The CLI includes the parallel
// frame pipeline, captions, conversion to I420, x264 and MP4 finalization.
func BenchmarkClassroom(b *testing.B) {
	for _, count := range []int{20, 100} {
		b.Run(fmt.Sprintf("%d-spheres-1080p", count), func(b *testing.B) {
			w := NewWorld()
			w.ShadowSpan = 15
			w.Camera = Camera{Eye: Vec{0, 0, 12}, FOV: 42}
			cols := int(math.Ceil(math.Sqrt(float64(count) * 1.6)))
			rows := (count + cols - 1) / cols
			for i := range count {
				o := NewObject(Primitive("sphere"))
				o.At = Vec{(float64(i%cols) - float64(cols-1)/2) * 11 / float64(cols), (float64(i/cols) - float64(rows-1)/2) * 6 / float64(rows), 0}
				d := min(9./float64(cols), 5./float64(rows))
				o.Scale = Vec{d, d, d}
				o.Texture = Checker
				o.Spin = Vec{Y: 51}
				w.Objects = append(w.Objects, o)
			}
			dst := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
			var r Renderer
			r.Draw(dst, w, 0)
			b.ResetTimer()
			for i := range b.N {
				r.Draw(dst, w, float64(i)/30)
			}
		})
	}
}

func TestDrawReportsInvalidObjectBeforeChangingPixels(t *testing.T) {
	w := NewWorld()
	o := NewObject(Primitive("sphere"))
	o.Scale.Y = 0
	w.Objects = []Object{o}
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	before := slices.Clone(img.Pix)
	if err := new(Renderer).Draw(img, w, 0); err == nil || !bytes.Equal(before, img.Pix) {
		t.Fatal("expected an error and intact destination")
	}
}
