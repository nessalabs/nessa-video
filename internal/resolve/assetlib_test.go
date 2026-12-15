package resolve

import (
	"github.com/nessalabs/nessa-video/internal/assetlib"
	"github.com/nessalabs/nessa-video/scene3d"
	"io"
	"testing"
)

func TestBundledAssets(t *testing.T) {
	models, err := assetlib.Models()
	if err != nil || len(models) == 0 {
		t.Fatalf("catalog: %v", err)
	}
	seen := map[string]bool{}
	for _, m := range models {
		if seen[m.Name] {
			t.Fatalf("duplicate asset %s", m.Name)
		}
		seen[m.Name] = true
		t.Run(m.Name, func(t *testing.T) {
			for _, v := range [][2]string{{"", "asset " + m.Name}, {m.Source, "use " + m.Name}, {m.Import() + "\n", "use " + m.Name}} {
				r := Script(v[0] + "video \"Check\"\nscene test\n  world\n    " + v[1] + "\n")
				if r.Diags.HasErrors() {
					t.Fatal(r.Diags)
				}
				w := r.Video.Scenes[0].World
				lo, hi, ok := scene3d.InitialBounds(w.Objects)
				if !ok || !(hi.X > lo.X && hi.Y > lo.Y && hi.Z > lo.Z) {
					t.Fatalf("bad bounds %v %v", lo, hi)
				}
				if v[0] == "" {
					if err := w.ExportGLB(io.Discard, 0); err != nil {
						t.Fatal(err)
					}
				}
			}
		})
	}
}

func TestGameEnvironment(t *testing.T) {
	for _, kind := range []string{"island", "meadow", "unknown"} {
		r := Script("video \"Game\"\nscene test\n  world game=" + kind + " seed=31\n    asset trail-adventurer\n")
		if kind == "unknown" {
			if !r.Diags.HasErrors() {
				t.Fatal("invalid environment accepted")
			}
			continue
		}
		if r.Diags.HasErrors() {
			t.Fatal(r.Diags)
		}
		if g := r.Video.Scenes[0].World.Game; g == nil || g.Environment != kind || g.Seed != 31 {
			t.Fatalf("game config %v", g)
		}
	}
}

func TestFollowCamera(t *testing.T) {
	r := Script("video \"Follow\"\nscene shot 3s\n  world\n    camera follow=subject eye=0,1,5 target=0,0,0\n    motion walk id=subject at=4,0,10\n      asset trail-adventurer\n")
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	w := r.Video.Scenes[0].World
	a, b := w.CameraAt(0), w.CameraAt(1)
	if a.Target.Z < 9 || a.Target.Z > 11 || b.Target.Z <= a.Target.Z || b.Eye.Z-b.Target.Z < 4.999 || b.Eye.Z-b.Target.Z > 5.001 {
		t.Fatalf("%+v -> %+v", a, b)
	}
	bad := Script("video \"Camera\"\nscene test\n  world\n    camera follow=missing\n    asset sofa\n")
	if !bad.Diags.HasErrors() {
		t.Error("missing camera target accepted")
	}
}
