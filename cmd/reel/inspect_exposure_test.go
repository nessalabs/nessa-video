package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/internal/app"
	"github.com/nessalabs/nessa-video/internal/render"
	"github.com/nessalabs/nessa-video/internal/render/canvas"
	"github.com/nessalabs/nessa-video/scene3d"
)

const exposureScene = `video "Door exposure"
  size 320x180 fps 10
part door
  box scale=1,1,.1 color=#050505
scene entry 1s
  world style=clay bg=#FAFAFA
    camera eye=0,0,6 target=0,0,0 fov=40
    use door at=0,0,1
    use door at=0,0,-1
`

func TestInspectExposureDistinguishesDarkDoorBrightFrameAndHiddenDoor(t *testing.T) {
	file := filepath.Join(t.TempDir(), "doors.reel")
	if err := os.WriteFile(file, []byte(exposureScene), 0600); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	if status := inspect([]string{"--exposure", "--focus", "door", "--from", "0", "--to", ".4", "--every-frames", "4", "--json", file}, &out, &errs); status != 0 {
		t.Fatal(errs.String())
	}
	var report struct{ Frames []exposureSample }
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Frames) != 2 || report.Frames[1].Frame != 4 {
		t.Fatalf("wrong frame sampling: %s", out.Bytes())
	}
	for _, f := range report.Frames {
		if f.Display.Pixels != 320*180 || f.Display.Levels.Dark > .1 || f.Display.Levels.Mean < .8 || len(f.Components) != 2 {
			t.Fatalf("unexpected display: %+v", f)
		}
		front, back := f.Components[0], f.Components[1]
		if front.ID != "3d/door-1" || front.Pixels < 100 || front.Levels.Dark != 1 || back.Pixels != 0 || back.Levels != nil {
			t.Fatalf("unexpected focused exposures: %s", out.Bytes())
		}
	}
	out.Reset()
	if status := inspect([]string{"--exposure", "--focus", "door", "--at", "0", file}, &out, &errs); status != 0 {
		t.Fatal(errs.String())
	}
	f := report.Frames[0]
	wantDelta := fmt.Sprintf("dark share vs frame %+.1f pp", 100*(f.Components[0].Levels.Dark-f.Display.Levels.Dark))
	if !strings.Contains(out.String(), wantDelta) || strings.Count(out.String(), "dark share vs frame") != 1 {
		t.Fatalf("expected only the visible door to show %q: %s", wantDelta, out.String())
	}
	out.Reset()
	if status := inspect([]string{"--exposure", "--focus", "missing", "--at", "0", file}, &out, &errs); status != 1 {
		t.Fatalf("missing selector status %d", status)
	}
}

func TestInspectExposureExcludesAnnotationsAndMatchesDisplayedPixels(t *testing.T) {
	cv, err := canvas.New()
	if err != nil {
		t.Fatal(err)
	}
	in, err := app.NewInspector(app.CheckWith(exposureScene, "", offlineVoice), cv)
	if err != nil {
		t.Fatal(err)
	}
	list, _ := in.DisplayFrame(0)
	list.Ops = append(list.Ops, render.Op{Kind: render.PathOp, D: "M0 0H320V180H0Z", M: render.Identity(), Fill: color.NRGBA{255, 0, 0, 255}})
	dst := image.NewRGBA(image.Rect(0, 0, 320, 180))
	picker := &scene3d.Renderer{EnablePicking: true}
	mask, err := cv.RasterizePicked(list, dst, picker)
	if err != nil {
		t.Fatal(err)
	}
	normal := image.NewRGBA(dst.Rect)
	if err := cv.Rasterize(list, normal); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(dst.Pix, normal.Pix) {
		t.Fatal("picked display differs from normal export")
	}
	groups, err := list.World.SelectComponents("door")
	if err != nil {
		t.Fatal(err)
	}
	all, parts := measureDisplay(dst, mask, picker, groups, len(list.World.Objects))
	if all.Levels.Clipped < .99 || all.Levels.Mean < .21 || all.Levels.Mean > .22 || parts[0].Pixels != 0 {
		t.Fatalf("overlay should close the view of the door while saturating the frame: %+v, %+v", all.Levels, parts)
	}
}

func TestExposureThresholdsUseDisplayRec709AndAnyClippedChannel(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 5, 1))
	for x, c := range []color.RGBA{{6, 6, 6, 255}, {7, 7, 7, 255}, {51, 51, 51, 255}, {0, 0, 252, 255}, {0, 0, 253, 255}} {
		img.SetRGBA(x, 0, c)
	}
	all, _ := measureDisplay(img, nil, nil, nil, 0)
	if v := all.Levels; v.NearBlack != .2 || v.Dark != .8 || v.Clipped != .2 {
		t.Fatalf("wrong thresholds: %+v", v)
	}
}
