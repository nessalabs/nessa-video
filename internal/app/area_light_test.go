package app

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

const lampStudy = `video "Linked lighting"
part panel
  box color=#666666
scene study 2s
  world style=daylight sun-intensity=0 sky-intensity=.3
    camera eye=0,0,7
    area-light warm at=0,2,3 aim=left only=@aim width=2 height=1 power=80 color=#FF0000
    use panel as=left
      pose 0s at=-1,0,0
      pose 1s at=-1,1,0
    use panel as=right at=1,0,0
`

func TestLinkedAreaLightTargetsAndPixels(t *testing.T) {
	rep := Check(lampStudy)
	if !rep.OK {
		t.Fatal(rep.FormatText("light.reel"))
	}
	world := rep.video.Scenes[0].World
	film, err := world.Film("studio", 160, 90, 24, []float64{0, 1})
	if err != nil {
		t.Fatal(err)
	}
	l := film.AreaLights[0]
	if l.Targets[0] != [3]float64{-1, 0, 0} || l.Targets[1] != [3]float64{-1, 1, 0} || !slices.Equal(l.Only, []int{0}) || l.Color != "FF0000" || l.Width != 2 || l.Height != 1 || l.Power != 80 {
		t.Fatalf("unexpected Cycles area light %+v", l)
	}
	r := scene3d.Renderer{EnablePicking: true}
	img := image.NewRGBA(image.Rect(0, 0, 160, 90))
	unlit := *world
	unlit.AreaLights = nil
	ref := image.NewRGBA(img.Rect)
	for _, seconds := range []float64{0, .5, 1, 0} {
		if err := r.Draw(ref, &unlit, seconds); err != nil {
			t.Fatal(err)
		}
		if err := r.Draw(img, world, seconds); err != nil {
			t.Fatal(err)
		}
		var seen [2]int
		for y := range img.Rect.Dy() {
			for x := range img.Rect.Dx() {
				idx, ok := r.ObjectAt(x, y)
				if !ok {
					continue
				}
				before, after := ref.RGBAAt(x, y), img.RGBAAt(x, y)
				if idx == 0 && after.R > before.R {
					seen[0]++
				}
				if idx == 1 {
					seen[1]++
				}
				if before.G != after.G || before.B != after.B || idx == 1 && before != after {
					t.Fatalf("%.2fs pixel %d,%d receiver %d, %v became %v", seconds, x, y, idx, before, after)
				}
			}
		}
		if min(seen[0], seen[1]) < 100 {
			t.Fatalf("%.2fs insufficient receiver pixels: %v", seconds, seen)
		}
	}
}

func TestAreaLightSelectorDiagnostics(t *testing.T) {
	for _, replace := range [][2]string{
		{"aim=left", "aim=panel"}, {"aim=left", "aim=missing"}, {"only=@aim", "only=missing"},
		{"aim=left", ""}, {"at=0,2,3", ""}, {"width=2", "width=0"}, {"height=1", "height=-1"}, {"power=80", "power=NaN"}, {"color=#FF0000", "color=red"},
		{"    use panel as=left", "    area-light warm at=0,2,3 aim=left\n    use panel as=left"},
	} {
		if rep := Check(strings.Replace(lampStudy, replace[0], replace[1], 1)); rep.OK {
			t.Errorf("accepted replacement %q", replace)
		}
	}
	for _, tc := range []struct {
		only      string
		receivers []int
	}{{"", nil}, {"only=right", []int{1}}, {"only=panel", []int{0, 1}}} {
		rep := Check(strings.Replace(lampStudy, "only=@aim", tc.only, 1))
		if !rep.OK {
			t.Fatal(rep.FormatText("receive.reel"))
		}
		f, err := rep.video.Scenes[0].World.Film("receive", 64, 48, 24, []float64{0})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(f.AreaLights[0].Only, tc.receivers) {
			t.Errorf("%q linked %v, want %v", tc.only, f.AreaLights[0].Only, tc.receivers)
		}
	}
}

func TestImportedAreaLightReceiversAndZeroPower(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "doors.reel"), []byte("part panel\n  box color=#666666\n"), 0600); err != nil {
		t.Fatal(err)
	}
	source := strings.Replace(lampStudy, "part panel\n  box color=#666666\n", "", 1)
	source = "import panel from \"./doors.reel\"\n" + source
	noLight := strings.Replace(source, "power=80", "power=0", 1)
	r := scene3d.Renderer{EnablePicking: true}
	draw := func(s string) *image.RGBA {
		rep := CheckIn(s, dir)
		if !rep.OK {
			t.Fatal(rep.FormatText("entry.reel"))
		}
		img := image.NewRGBA(image.Rect(0, 0, 160, 90))
		if err := r.Draw(img, rep.video.Scenes[0].World, 0); err != nil {
			t.Fatal(err)
		}
		return img
	}
	base := draw(noLight)
	var noLamp strings.Builder
	for _, line := range strings.Split(source, "\n") {
		if !strings.Contains(line, "area-light") {
			noLamp.WriteString(line + "\n")
		}
	}
	if !bytes.Equal(base.Pix, draw(noLamp.String()).Pix) {
		t.Fatal("0 W differs from no emitter")
	}
	for _, tc := range []struct {
		link         string
		rightChanges bool
	}{{"only=@aim", false}, {"", true}} {
		img := draw(strings.Replace(source, "only=@aim", tc.link, 1))
		var changed [2]int
		for y := range img.Rect.Dy() {
			for x := range img.Rect.Dx() {
				if id, ok := r.ObjectAt(x, y); ok && base.RGBAAt(x, y) != img.RGBAAt(x, y) {
					changed[id]++
				}
			}
		}
		if changed[0] < 100 || (changed[1] > 0) != tc.rightChanges {
			t.Fatalf("imported receivers %q, changed pixels %v", tc.link, changed)
		}
	}
}
