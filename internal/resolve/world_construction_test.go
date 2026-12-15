package resolve

import (
	"bytes"
	"image"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestStackAndStairsBuildFromBase(t *testing.T) {
	r := Script(partWorldHeader + `    stack at=1,2,3
      box scale=4,2,4 color=#ff0000
      box scale=2,1,2 color=#0000ff
    stairs at=1,2,9 count=2 width=2 height=3 run=4
`)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	w := r.Video.Scenes[0].World
	want := []struct{ at, scale scene3d.Vec }{
		{scene3d.Vec{X: 1, Y: 3, Z: 3}, scene3d.Vec{X: 4, Y: 2, Z: 4}},
		{scene3d.Vec{X: 1, Y: 4.5, Z: 3}, scene3d.Vec{X: 2, Y: 1, Z: 2}},
		{scene3d.Vec{X: 1, Y: 2.75, Z: 7}, scene3d.Vec{X: 2, Y: 1.5, Z: 4}},
		{scene3d.Vec{X: 1, Y: 4.25, Z: 6}, scene3d.Vec{X: 2, Y: 1.5, Z: 2}},
	}
	if len(w.Objects) != len(want) {
		t.Fatal(len(w.Objects))
	}
	for i, o := range w.Objects {
		if o.At != want[i].at || o.Scale != want[i].scale {
			t.Errorf("box %d at %v scale %v, want %+v", i, o.At, o.Scale, want[i])
		}
	}
	if hits := w.SurfaceConflicts(0, 1); len(hits) != 0 {
		t.Fatalf("adjoining layers should not conflict: %+v", hits)
	}
}

func TestGridVariationRepeatsBySeedAndTintsWholeCell(t *testing.T) {
	colors := func(seed string) []byte {
		t.Helper()
		r := Script(partWorldHeader + "    grid cols=8 variation=0.5 seed=" + seed + `
      box color=#808080
      box color=#808080 at=0,1,0
`)
		if r.Diags.HasErrors() {
			t.Fatal(r.Diags)
		}
		objects := r.Video.Scenes[0].World.Objects
		if len(objects) != 16 {
			t.Fatal(len(objects))
		}
		var result []byte
		for i := 0; i < len(objects); i += 2 {
			c := objects[i].Color
			if c != objects[i+1].Color || c.R < 64 || c.R > 192 {
				t.Fatalf("cell %d: %v %v", i/2, c, objects[i+1].Color)
			}
			result = append(result, c.R)
		}
		return result
	}
	a := colors("7")
	if !bytes.Equal(a, colors("7")) || bytes.Equal(a, colors("8")) {
		t.Fatalf("unexpected seeded variation %v", a)
	}
}

func TestCameraPosesInterpolateAndHoldInRender(t *testing.T) {
	world := func(camera string) *scene3d.World {
		t.Helper()
		r := Script(partWorldHeader + "    camera " + camera + "\n    box\n")
		if r.Diags.HasErrors() {
			t.Fatal(r.Diags)
		}
		return r.Video.Scenes[0].World
	}
	w := world(`eye=0,0,6 target=0,0,0
      pose 1s eye=2,0,6
      pose 2s target=2,0,0`)
	for _, tc := range []struct{ time, eye, target float64 }{{0, 0, 0}, {.5, 1, 0}, {1, 2, 0}, {1.5, 2, 1}, {3, 2, 2}} {
		c := w.CameraAt(tc.time)
		if c.Eye != (scene3d.Vec{X: tc.eye, Z: 6}) || c.Target != (scene3d.Vec{X: tc.target}) {
			t.Errorf("at %g: %+v", tc.time, c)
		}
	}
	render := func(w *scene3d.World) []byte {
		t.Helper()
		dst := image.NewRGBA(image.Rect(0, 0, 160, 90))
		if err := new(scene3d.Renderer).Draw(dst, w, 1.5); err != nil {
			t.Fatal(err)
		}
		return dst.Pix
	}
	if !bytes.Equal(render(w), render(world("eye=2,0,6 target=1,0,0"))) {
		t.Error("render missed interpolated camera pose")
	}
}

func TestWorldConstructionDiagnostics(t *testing.T) {
	for _, tc := range []struct{ body, msg string }{
		{"grid cols=0\n      box", "invalid cols"},
		{"grid cols=1000 rows=1000\n      box", "oversized grid"},
		{"stack\n      sphere", "stack expects box"},
		{"stairs count=0", "invalid count"},
		{"stairs count=1000000", "instance expansion"},
		{"camera eye=0,0,1 target=0,0,0\n      pose 1s eye=0,0,-1", "invalid camera path"},
		{"camera\n      pose 1s eye=0,0,1\n      pose 1s eye=0,0,2", "invalid camera path"},
	} {
		diags := Script(partWorldHeader + "    " + tc.body + "\n    box\n").Diags
		found := false
		for _, d := range diags {
			found = found || strings.Contains(d.Msg, tc.msg)
		}
		if !found || !diags.HasErrors() {
			t.Errorf("%s: want %q, got %v", tc.body, tc.msg, diags)
		}
	}
}

func TestRoofPanel(t *testing.T) {
	r := Script(partWorldHeader + "    roof-panel width=6 top=2 run=2 lift=.3 tiles=4 courses=3 color=#914733\n")
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	objects := r.Video.Scenes[0].World.Objects
	if len(objects) != 1 || objects[0].Color.R != 145 {
		t.Fatal("expected one clay roof batch")
	}
	for _, bad := range []string{"tiles=0", "top=-1", "courses=1024 tiles=1024", "seed=foo"} {
		if !Script(partWorldHeader + "    roof-panel " + bad + "\n").Diags.HasErrors() {
			t.Error(bad)
		}
	}
}

func TestStairNosing(t *testing.T) {
	r := Script(partWorldHeader + "    stairs count=3 height=.6 run=.9 width=2 nosing=#ffaa88\n")
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	w := r.Video.Scenes[0].World
	if len(w.Objects) != 6 || len(w.SurfaceConflicts(0, 1)) != 0 {
		t.Fatal("nosing should meet each riser without overlapping its top")
	}
}

func TestSurfaceTags(t *testing.T) {
	r := Script(partWorldHeader + `    box surface=tile
    stack
      box scale=1,1,1 surface=brick
    stairs count=1 width=2 height=1 run=1 surface=stone
`)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	for i, want := range []scene3d.Surface{scene3d.SurfaceTile, scene3d.SurfaceBrick, scene3d.SurfaceStone} {
		if got := r.Video.Scenes[0].World.Objects[i].Surface; got != want {
			t.Errorf("object %d got %d want %d", i, got, want)
		}
	}
	if !Script(partWorldHeader + "    box surface=unknown\n").Diags.HasErrors() {
		t.Fatal("expected invalid surface diagnostic")
	}
}
