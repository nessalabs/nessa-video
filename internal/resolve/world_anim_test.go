package resolve

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func assertDiagContains(t *testing.T, src, want string) {
	t.Helper()
	res := Script(src)
	for _, d := range res.Diags {
		if strings.Contains(d.Msg, want) {
			return
		}
	}
	t.Fatalf("expected diagnostic containing %q, got %v", want, res.Diags)
}

func renderWorld(t *testing.T, w *scene3d.World, width, height int, tm float64) *image.RGBA {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	if err := new(scene3d.Renderer).Draw(img, w, tm); err != nil {
		t.Fatalf("Draw at %.2fs: %v", tm, err)
	}
	return img
}

func countNonBackground(img *image.RGBA, bg color.RGBA) int {
	b := img.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y) != bg {
				n++
			}
		}
	}
	return n
}

func TestCameraKeysAndInheritance(t *testing.T) {
	src := `video "cam"
scene s 4s
  world
    camera eye=0,2,8 target=0,0,0 fov=34
      key 0s
      key 1s eye=2,2,8
      key 3s eye=3,1.5,5 target=0,0.5,0 fov=24 ease=in-out
    box color=#E05533
`
	res := Script(src)
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	w := res.Video.Scenes[0].World
	keys := w.Camera.Keys
	if len(keys) != 3 {
		t.Fatalf("got %d camera keys, want 3", len(keys))
	}
	// Key 0 inherits everything from base camera line.
	if keys[0].Seconds != 0 || keys[0].Eye != (scene3d.Vec{X: 0, Y: 2, Z: 8}) ||
		keys[0].Target != (scene3d.Vec{X: 0, Y: 0, Z: 0}) || keys[0].FOV != 34 {
		t.Fatalf("key 0 = %+v", keys[0])
	}
	// Key 1 overrides eye, inherits target and fov from key 0.
	if keys[1].Seconds != 1 || keys[1].Eye != (scene3d.Vec{X: 2, Y: 2, Z: 8}) ||
		keys[1].Target != (scene3d.Vec{X: 0, Y: 0, Z: 0}) || keys[1].FOV != 34 {
		t.Fatalf("key 1 = %+v", keys[1])
	}
	// Key 2 overrides all fields and sets ease=in-out.
	if keys[2].Seconds != 3 || keys[2].Eye != (scene3d.Vec{X: 3, Y: 1.5, Z: 5}) ||
		keys[2].Target != (scene3d.Vec{X: 0, Y: 0.5, Z: 0}) || keys[2].FOV != 24 ||
		keys[2].Ease != scene3d.EaseInOut {
		t.Fatalf("key 2 = %+v", keys[2])
	}

	// Render at t=0 and t=3; zoomed-in camera should produce a visibly different frame.
	f0 := renderWorld(t, w, 160, 120, 0)
	f3 := renderWorld(t, w, 160, 120, 3)
	if bytes.Equal(f0.Pix, f3.Pix) {
		t.Fatal("animated camera rendered identical frames at t=0 and t=3")
	}
}

func TestCameraKeysValidationErrors(t *testing.T) {
	header := "video \"cam\"\nscene s 4s\n  world\n"
	for _, tc := range []struct {
		name, body, want string
	}{
		{"decreasing time", "    camera eye=0,2,8\n      key 2s eye=1,2,8\n      key 1s eye=2,2,8\n", "camera key times must increase"},
		{"duplicate time", "    camera eye=0,2,8\n      key 1s eye=1,2,8\n      key 1s eye=2,2,8\n", "camera key times must increase"},
		{"negative time", "    camera eye=0,2,8\n      key -1s eye=1,2,8\n", "bad duration"},
		{"eye equals target", "    camera eye=0,2,8 target=0,0,0\n      key 0s eye=0,0,0\n", "camera key has no view direction"},
		{"bad fov", "    camera eye=0,2,8\n      key 0s fov=180\n", `invalid fov="180"`},
		{"bad ease", "    camera eye=0,2,8\n      key 0s ease=bounce\n", `invalid ease="bounce"`},
		{"unknown prop", "    camera eye=0,2,8\n      key 0s zoom=2\n", `unknown key property "zoom"`},
		{"unexpected child", "    camera eye=0,2,8\n      box\n", "unexpected child of camera"},
		{"missing time", "    camera eye=0,2,8\n      key eye=1,2,8\n", "camera key needs a scene time"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertDiagContains(t, header+tc.body, tc.want)
		})
	}
}

func TestCutStaticSweepAndKeyframed(t *testing.T) {
	// 1. Static cut
	resStatic := Script(`video "cut"
scene s 2s
  world
    camera eye=0,0,6 target=0,0,0
    cut x=-0.25
    box scale=2,2,2 color=#DD4422
`)
	if resStatic.Diags.HasErrors() {
		t.Fatal(resStatic.Diags)
	}
	wStatic := resStatic.Video.Scenes[0].World
	if wStatic.CutX == nil || *wStatic.CutX != -0.25 || len(wStatic.CutTrack) != 0 {
		t.Fatalf("static cut = CutX:%v CutTrack:%+v", wStatic.CutX, wStatic.CutTrack)
	}
	_ = renderWorld(t, wStatic, 120, 90, 0)

	// 2. Inline sweep shorthand with default at=0s and explicit at/ease
	resSweep := Script(`video "cut"
scene s 5s
  world
    camera eye=0,0,6 target=0,0,0
    cut from=2 to=-2 for=3s at=1s ease=in-out
    box scale=2,2,2 color=#DD4422
`)
	if resSweep.Diags.HasErrors() {
		t.Fatal(resSweep.Diags)
	}
	wSweep := resSweep.Video.Scenes[0].World
	if wSweep.CutX != nil || len(wSweep.CutTrack) != 2 {
		t.Fatalf("sweep cut = CutX:%v CutTrack:%+v", wSweep.CutX, wSweep.CutTrack)
	}
	if wSweep.CutTrack[0] != (scene3d.CutKey{Seconds: 1, X: 2}) ||
		wSweep.CutTrack[1] != (scene3d.CutKey{Seconds: 4, X: -2, Ease: scene3d.EaseInOut}) {
		t.Fatalf("unexpected sweep track: %+v", wSweep.CutTrack)
	}
	// At t=0 (cut at +2) the box is fully visible; at t=4 (cut at -2) the box is fully clipped.
	full := renderWorld(t, wSweep, 120, 90, 0)
	clipped := renderWorld(t, wSweep, 120, 90, 4)
	if countNonBackground(full, wSweep.Background) == 0 {
		t.Fatal("expected box to be visible at t=0 when cut x=2")
	}
	if countNonBackground(clipped, wSweep.Background) != 0 {
		t.Fatal("expected box to be completely clipped at t=4 when cut x=-2")
	}

	// 3. Keyframed form
	resKeys := Script(`video "cut"
scene s 4s
  world
    camera eye=0,0,6 target=0,0,0
    cut
      key 0s x=2
      key 2s x=0 ease=out
      key 4s x=-2 ease=in-out
    box scale=2,2,2 color=#DD4422
`)
	if resKeys.Diags.HasErrors() {
		t.Fatal(resKeys.Diags)
	}
	wKeys := resKeys.Video.Scenes[0].World
	if wKeys.CutX != nil || len(wKeys.CutTrack) != 3 {
		t.Fatalf("keyed cut = CutX:%v CutTrack:%+v", wKeys.CutX, wKeys.CutTrack)
	}
	if wKeys.CutTrack[0] != (scene3d.CutKey{Seconds: 0, X: 2}) ||
		wKeys.CutTrack[1] != (scene3d.CutKey{Seconds: 2, X: 0, Ease: scene3d.EaseOut}) ||
		wKeys.CutTrack[2] != (scene3d.CutKey{Seconds: 4, X: -2, Ease: scene3d.EaseInOut}) {
		t.Fatalf("unexpected keyed track: %+v", wKeys.CutTrack)
	}
	_ = renderWorld(t, wKeys, 120, 90, 2)
}

func TestCutValidationErrors(t *testing.T) {
	header := "video \"cut\"\nscene s 4s\n  world\n"
	for _, tc := range []struct {
		name, body, want string
	}{
		{"duplicate cut", "    cut x=0\n    cut x=1\n", "second 3D cut"},
		{"nested in part", "    part p\n      cut x=0\n", "cannot be nested"},
		{"bare cut", "    cut\n", "cut needs x="},
		{"mix x and sweep", "    cut x=0 from=2 to=0 for=2s\n", "cannot mix x="},
		{"missing sweep prop", "    cut from=2 to=0\n", "cut sweep needs from=, to= and for="},
		{"zero for", "    cut from=2 to=0 for=0s\n", `invalid for="0s"`},
		{"bad x", "    cut x=NaN\n", `invalid x="NaN"`},
		{"bad ease", "    cut from=2 to=0 for=2s ease=zippy\n", `invalid ease="zippy"`},
		{"keys with inline prop", "    cut x=1\n      key 0s x=2\n", "cannot also take inline properties"},
		{"key decreasing time", "    cut\n      key 2s x=2\n      key 1s x=0\n", "cut key times must increase"},
		{"key missing x", "    cut\n      key 0s ease=in-out\n", "cut key needs x="},
		{"key unexpected child", "    cut\n      box\n", "unexpected child of cut"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertDiagContains(t, header+tc.body, tc.want)
		})
	}
}

func TestPoseScaleColorAndInheritance(t *testing.T) {
	src := `video "pose"
scene s 5s
  world bg=#101010
    camera eye=0,0,7 target=0,0,0
    part cube
      box scale=0.8 color=#2244FF
    use cube
      pose 0s at=1,0,0 rotate=0,0,45 scale=1 color=#FF0000
      pose 2s scale=2 color=#00FF00 ease=in-out
      pose 4s hidden=true
`
	res := Script(src)
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	w := res.Video.Scenes[0].World
	proj := new(scene3d.LayoutProjector)

	// At t=0: visible at x=1, scale=1
	r0, err := proj.Project(w, 320, 240, 0)
	if err != nil || len(r0) != 1 || r0[0].W == 0 {
		t.Fatalf("t=0 projection = %+v, %v", r0, err)
	}
	// At t=2: scale=2 (larger width) and still at x=1 (inherited at & rotate)
	r2, err := proj.Project(w, 320, 240, 2)
	if err != nil || len(r2) != 1 || r2[0].W <= r0[0].W*1.5 {
		t.Fatalf("expected t=2 width (%+v) to grow from t=0 (%+v)", r2, r0)
	}
	// Center X should remain on the right half (at x=1 inherited, not reset to 0)
	cx0 := r0[0].X + r0[0].W/2
	cx2 := r2[0].X + r2[0].W/2
	if math.Abs(cx2-cx0) > 5 {
		t.Fatalf("expected center X to be inherited: t=0 %.1f vs t=2 %.1f", cx0, cx2)
	}
	// At t=3 (between t=2 and t=4 hidden=true): still at x=1 and scale=2 (inherited, no drift back to origin or scale 1)
	r3, err := proj.Project(w, 320, 240, 3)
	if err != nil || len(r3) != 1 || math.Abs(r3[0].W-r2[0].W) > 1 || math.Abs((r3[0].X+r3[0].W/2)-cx2) > 1 {
		t.Fatalf("expected hidden key to inherit at/rotate/scale: t=2 %+v vs t=3 %+v", r2[0], r3[0])
	}
	// At t=4: hidden
	r4, err := proj.Project(w, 320, 240, 4)
	if err != nil || len(r4) != 1 || r4[0].W != 0 {
		t.Fatalf("expected hidden at t=4, got %+v", r4)
	}

	// Render t=0 (red) and t=2 (green) and verify color override took effect.
	img0 := renderWorld(t, w, 160, 120, 0)
	img2 := renderWorld(t, w, 160, 120, 2)
	maxChannel := func(img *image.RGBA) (maxR, maxG uint8) {
		b := img.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				c := img.RGBAAt(x, y)
				if c == w.Background {
					continue
				}
				if c.R > maxR {
					maxR = c.R
				}
				if c.G > maxG {
					maxG = c.G
				}
			}
		}
		return maxR, maxG
	}
	rMax0, gMax0 := maxChannel(img0)
	rMax2, gMax2 := maxChannel(img2)
	if !(rMax0 > gMax0+50) {
		t.Fatalf("expected red tint at t=0, got maxR=%d maxG=%d", rMax0, gMax0)
	}
	if !(gMax2 > rMax2+50) {
		t.Fatalf("expected green tint at t=2, got maxR=%d maxG=%d", rMax2, gMax2)
	}

	// Pose scale and color validation errors.
	for _, tc := range []struct{ old, bad, want string }{
		{"scale=2", "scale=0", `invalid scale="0"`},
		{"scale=2", "scale=-1", `invalid scale="-1"`},
		{"color=#00FF00", "color=red", `invalid color="red"`},
		{"color=#00FF00", "color=#12345", `invalid color="#12345"`},
	} {
		badSrc := strings.Replace(src, tc.old, tc.bad, 1)
		assertDiagContains(t, badSrc, tc.want)
	}
}

func TestVisibleShorthandOnUse(t *testing.T) {
	src := `video "vis"
scene s 5s
  world
    camera eye=0,0,7 target=0,0,0
    part spark
      sphere scale=0.4 color=#FFEE33
    use spark at=-2,0,0 visible=0.5s..2s
    use spark at=0,0,0 visible=0s..0.48s
    use spark at=2,0,0 visible=2s..
    use spark at=0,1.5,0 visible=0.5s..2.5s
      pose 0.5s at=0,0,0
      pose 2s at=1,0,0
`
	res := Script(src)
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	w := res.Video.Scenes[0].World
	proj := new(scene3d.LayoutProjector)

	visibleAt := func(tm float64) [4]bool {
		t.Helper()
		rows, err := proj.Project(w, 320, 240, tm)
		if err != nil || len(rows) != 4 {
			t.Fatalf("project at %.2fs: %+v %v", tm, rows, err)
		}
		return [4]bool{rows[0].W > 0, rows[1].W > 0, rows[2].W > 0, rows[3].W > 0}
	}

	// [0]: 0.5..2, [1]: 0..0.48, [2]: 2.., [3]: 0.5..2.5 with pose motion
	cases := []struct {
		t    float64
		want [4]bool
	}{
		{0.0, [4]bool{false, true, false, false}},
		{0.47, [4]bool{false, true, false, false}},
		{0.48, [4]bool{false, false, false, false}},
		{0.5, [4]bool{true, false, false, true}},
		{1.5, [4]bool{true, false, false, true}},
		{2.0, [4]bool{false, false, true, true}},
		{2.5, [4]bool{false, false, true, false}},
	}
	for _, tc := range cases {
		if got := visibleAt(tc.t); got != tc.want {
			t.Fatalf("at %.2fs visibility = %v, want %v", tc.t, got, tc.want)
		}
	}

	// Verify the composed use (#3) actually moved between t=0.5 and t=2.0.
	rA, _ := proj.Project(w, 320, 240, 0.5)
	rB, _ := proj.Project(w, 320, 240, 2.0)
	if rB[3].X <= rA[3].X+10 {
		t.Fatalf("expected composed visible+pose part to move: t=0.5 %+v vs t=2.0 %+v", rA[3], rB[3])
	}

	// Validation errors for visible=
	for _, tc := range []struct{ name, body, want string }{
		{"reserved part prop", "    part p visible=1\n      box\n", `part prop "visible" is reserved`},
		{"no separator", "    part p\n      box\n    use p visible=1s\n", `invalid visible="1s"`},
		{"both empty", "    part p\n      box\n    use p visible=..\n", `invalid visible=".."`},
		{"end before start", "    part p\n      box\n    use p visible=2s..1s\n", `invalid visible="2s..1s"`},
		{"end equals start", "    part p\n      box\n    use p visible=1s..1s\n", `invalid visible="1s..1s"`},
		{"bad duration", "    part p\n      box\n    use p visible=nope..2s\n", "bad duration"},
		{"conflict with pose hidden", "    part p\n      box\n    use p visible=0s..2s\n      pose 0s at=0,0,0\n      pose 1s hidden=true\n", "visible= conflicts with pose hidden="},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertDiagContains(t, partWorldHeader+tc.body, tc.want)
		})
	}
}

func TestTubeAndArrow3DResolveAndRender(t *testing.T) {
	src := `video "geom"
scene s 2s
  world bg=#F0EFEA
    camera eye=0,1,6 target=0,0,0 fov=38
    tube radius=0.12 sides=12 color=#2B6CB0 at=-1,0,0
      point -1 0 0
      point 0 0.8 0.2
      point 1 0 0
    tube color=#38A169 at=0,-0.8,0
      point -0.8,0,0
      point 0.8,0,0
    arrow3d from=-1,1.2,0 to=1,1.2,0 radius=0.06 sides=12 color=#E53E3E
    arrow3d to=0,-1.5,0 color=#DD6B20
`
	res := Script(src)
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	w := res.Video.Scenes[0].World
	if len(w.Objects) != 4 {
		t.Fatalf("got %d objects, want 4", len(w.Objects))
	}
	if w.Objects[0].Color != (color.RGBA{0x2B, 0x6C, 0xB0, 255}) ||
		w.Objects[0].At != (scene3d.Vec{X: -1}) {
		t.Fatalf("tube 0 props lost: %+v", w.Objects[0])
	}
	if w.Objects[2].Color != (color.RGBA{0xE5, 0x3E, 0x3E, 255}) {
		t.Fatalf("arrow3d color lost: %+v", w.Objects[2])
	}

	// Render end-to-end and verify geometry is visibly drawn.
	img := renderWorld(t, w, 240, 160, 0.5)
	drawn := countNonBackground(img, w.Background)
	if drawn < 500 {
		t.Fatalf("expected tube and arrow3d to render visible pixels, got only %d", drawn)
	}
}

func TestTubeAndArrow3DValidationErrors(t *testing.T) {
	header := "video \"geom\"\nscene s 2s\n  world\n"
	for _, tc := range []struct {
		name, body, want string
	}{
		{"tube too few points", "    tube\n      point 0 0 0\n", "at least two points"},
		{"tube duplicate adjacent points", "    tube\n      point 0,0,0\n      point 0,0,0\n", "must be distinct"},
		{"tube bad point args", "    tube\n      point 0 1\n      point 1 0 0\n", "invalid point"},
		{"tube bad comma point", "    tube\n      point 0,1\n      point 1,0,0\n", "invalid point"},
		{"tube unknown child", "    tube\n      section 0 1 1\n", "unknown tube row"},
		{"tube bad radius", "    tube radius=0\n      point 0 0 0\n      point 1 0 0\n", `invalid radius="0"`},
		{"tube bad sides", "    tube sides=2\n      point 0 0 0\n      point 1 0 0\n", `invalid sides="2"`},
		{"arrow missing to", "    arrow3d from=0,0,0\n", "arrow3d needs to="},
		{"arrow equal endpoints", "    arrow3d from=1,2,3 to=1,2,3\n", "arrow3d endpoints must be distinct"},
		{"arrow default from zero to zero", "    arrow3d to=0,0,0\n", "arrow3d endpoints must be distinct"},
		{"arrow bad radius", "    arrow3d to=1,0,0 radius=-0.1\n", `invalid radius="-0.1"`},
		{"arrow bad sides", "    arrow3d to=1,0,0 sides=1\n", `invalid sides="1"`},
		{"arrow unexpected child", "    arrow3d to=1,0,0\n      point 0 0 0\n", "unexpected child of arrow3d"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertDiagContains(t, header+tc.body, tc.want)
		})
	}
}
