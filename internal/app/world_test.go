package app

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/internal/render/canvas"
)

func TestWorldShadowSoftnessInScript(t *testing.T) {
	const start = "video \"Shadows\"\nscene box 1s\n  world style=studio shadows=6"
	for _, tc := range []struct {
		option string
		want   float64
	}{{"", 0}, {" shadow-softness=.45", .45}} {
		rep := Check(start + tc.option + "\n    box\n")
		if !rep.OK {
			t.Fatal(rep.FormatText("test.reel"))
		}
		if got := rep.video.Scenes[0].World.ShadowSoftness; got != tc.want {
			t.Errorf("shadow softness = %v, want %v", got, tc.want)
		}
	}
	if rep := Check(start + " shadow-softness=-1\n    box\n"); rep.OK {
		t.Fatal("negative shadow softness passed script validation")
	}
}

func TestStudioFalloffInScript(t *testing.T) {
	const world = "video \"Lighting\"\nscene room 1s\n  world style=studio"
	for _, tc := range []struct {
		option string
		want   float64
	}{{"", 0}, {" studio-falloff=.6", .6}, {" studio-falloff=1", 1}} {
		rep := Check(world + tc.option + "\n    box\n")
		if !rep.OK {
			t.Fatal(rep.FormatText("room.reel"))
		}
		if got := rep.video.Scenes[0].World.StudioFalloff; got != tc.want {
			t.Errorf("studio falloff = %g, want %g", got, tc.want)
		}
	}
	for _, value := range []string{"-.1", "1.1"} {
		if rep := Check(world + " studio-falloff=" + value + "\n    box\n"); rep.OK {
			t.Errorf("accepted studio-falloff=%s outside 0..1", value)
		}
	}
}

func TestWorldUsesSceneTimeBehindRegularHeadings(t *testing.T) {
	src := "video \"lesson\"\n  size 320x180\nscene shot 3s\n  world bg=#FFEEDD\n    camera eye=0,0,4\n    box spin=0,90,0 texture=checker\n"
	cv, err := canvas.New()
	if err != nil {
		t.Fatal(err)
	}
	st := Stills{Raster: cv, Measure: cv}
	frame := func(src string, at float64) *image.RGBA {
		img, rep, err := st.RenderAt(src, at)
		if err != nil {
			t.Fatal(rep.FormatText("test"), err)
		}
		return img
	}
	still := frame(src, 1)
	mixed := frame(src+"  say \"Look up\"\n", 1)
	if bytes.Equal(still.Pix[:still.Stride*40], mixed.Pix[:still.Stride*40]) || !bytes.Equal(still.Pix[still.Stride*41:], mixed.Pix[still.Stride*41:]) {
		t.Fatal("heading did not overlay the 3D frame")
	}
	if mixed.RGBAAt(160, 90) == mixed.RGBAAt(1, 1) {
		t.Fatal("missing 3D object under overlay")
	}
	if bytes.Equal(still.Pix, frame(src, 1.3).Pix) {
		t.Fatal("still did not sample its timestamp")
	}
	twoScenes := src + "scene next 2s\n  world bg=#FFEEDD\n    camera eye=0,0,4\n    box spin=0,90,0 texture=checker\n"
	if !bytes.Equal(still.Pix, frame(twoScenes, 4).Pix) {
		t.Fatal("new world's clock did not restart")
	}
}

func TestWorldDiagnosesAgentInputBeforeRendering(t *testing.T) {
	src := "video \"t\"\nscene s\n  world style=watercolour\n    sphere scale=1,0,2\n    pendulum length=-1\n    mesh file=absent.obj\n    cone spinn=3\n  world\n"
	rep := Check(src)
	if rep.OK {
		t.Fatal("bad world passed check")
	}
	for _, line := range []int{3, 4, 5, 6, 7, 8} {
		found := false
		for _, d := range rep.Diags {
			if d.Pos.Line == line && d.Hint != "" {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing diagnostic for line %d: %v", line, rep.Diags)
		}
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "part.obj"), []byte("v 0 1 0\nv 1 0 0\nv 0 0 0\nf 1 2 3"), 0600); err != nil {
		t.Fatal(err)
	}
	valid := "video \"t\"\nscene s\n  world\n" + strings.Repeat("    mesh file=part.obj\n", 27)
	if rep := CheckIn(valid, dir); !rep.OK {
		t.Fatalf("custom geometry or instance count: %v", rep.Diags)
	}
}
