package app

import (
	"math"
	"reflect"
	"testing"

	"github.com/nessalabs/nessa-video/internal/render/canvas"
)

func TestInspectorSamplesSceneLocalTimeAndSeparatePartInstances(t *testing.T) {
	const src = `video "Layout"
  size 640x360 fps 24
part craft
  sphere at=-0.2,0,0 scale=0.3
  sphere at=0.2,0,0 scale=0.3
scene first 2s
  world style=clay
    camera eye=0,0,5 fov=35
    use craft at=-1,0,0
    use craft at=1,0,0 mirror=x
  label #readout "Compare"
scene second 1s
  world style=clay
    camera eye=0,0,5 fov=35
    use craft
`
	cv, err := canvas.New()
	if err != nil {
		t.Fatal(err)
	}
	insp, err := NewInspector(Check(src), cv)
	if err != nil {
		t.Fatal(err)
	}
	if insp.FrameCount != 72 || insp.Width != 640 || insp.Height != 360 || insp.Duration != 3 {
		t.Fatalf("bad timeline: %v frames, %.3fs", insp.FrameCount, insp.Duration)
	}
	f, err := insp.At(1)
	if err != nil {
		t.Fatal(err)
	}
	if f.Scene != "first" || len(f.Objects) < 3 || f.Time != 1 || f.SceneTime != 1 {
		t.Fatalf("wrong scene %+v", f)
	}
	a, b := f.Objects[0], f.Objects[1]
	if a.ID != "3d/craft-1" || b.ID != "3d/craft-2" || a.Label != "craft" || a.Visibility != "in-frame" || b.Visibility != "in-frame" || a.Bounds.X+a.Bounds.W >= 50 || b.Bounds.X <= 50 {
		t.Fatal("lost identities or normalized positions", a, b)
	}
	found := false
	for _, obj := range f.Objects {
		if obj.ID == "2d/#readout" && obj.Label == "Compare" && obj.Layer == "2d" && obj.Bounds.W > 0 && obj.Bounds.H > 0 {
			found = true
		}
	}
	if !found {
		t.Fatal("missing stage layout", f)
	}
	later, err := insp.At(2.25)
	if err != nil || later.Scene != "second" || later.SceneTime != .25 {
		t.Fatalf("bad scene boundary: %+v %v", later, err)
	}
	again, err := insp.At(1)
	if err != nil || !reflect.DeepEqual(again.Objects[0], a) || !reflect.DeepEqual(again.Objects[1], b) {
		t.Fatal("random-access samples changed", again, err)
	}
	for _, bad := range []float64{-1, 3.01, math.NaN(), math.Inf(1)} {
		if _, err := insp.At(bad); err == nil {
			t.Fatalf("accepted invalid time %v", bad)
		}
	}
}
