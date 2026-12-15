package resolve

import (
	"io"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestArchitectureReference(t *testing.T) {
	data, err := os.ReadFile("../../skills/reel/references/architecture.md")
	if err != nil {
		t.Fatal(err)
	}
	_, src, ok := strings.Cut(string(data), "```reel\n")
	if !ok {
		t.Fatal("missing example")
	}
	src, _, _ = strings.Cut(src, "```")
	r := Script(src)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	w := r.Video.Scenes[0].World
	if len(w.Objects) < 10 || len(w.Objects) > 60 {
		t.Fatal(len(w.Objects))
	}
	if err := w.ExportInstances(io.Discard, 0); err != nil {
		t.Fatal(err)
	}
}
func TestArchitectureLOD(t *testing.T) {
	for _, tc := range []struct {
		cam    string
		coarse bool
	}{
		{"", true}, {" orbit=30", false}, {"\n      pose 1s eye=0,1,-1000", false},
	} {
		r := Script(partWorldHeader + "    camera eye=0,1,7" + tc.cam + `
    part roof
      hip-roof detail=auto
    use roof
    use roof at=0,0,-500
`)
		if r.Diags.HasErrors() {
			t.Fatal(r.Diags)
		}
		w := r.Video.Scenes[0].World
		if got := w.Objects[0].Mesh != w.Objects[len(w.Objects)/2].Mesh; got != tc.coarse {
			t.Errorf("coarse=%v for %q", got, tc.cam)
		}
	}
}
func TestArchitectureBounds(t *testing.T) {
	r := Script(partWorldHeader + `    terrace width=8 height=2 depth=6 run=4
    window cols=2
    lattice rows=1
    street
    ornament
    hip-roof ridge=0
`)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	w := r.Video.Scenes[0].World
	lo, hi, ok := scene3d.InitialBounds(w.Objects[:w.Layout[0].ObjectCount])
	if !ok || lo != (scene3d.Vec{X: -4, Z: -3}) || hi != (scene3d.Vec{X: 4, Y: 2, Z: 7}) {
		t.Fatal(lo, hi)
	}
	if err := w.ExportInstances(io.Discard, 0); err != nil {
		t.Fatal(err)
	}
}
func TestArchitectureWindowBase(t *testing.T) {
	for _, kind := range []string{"window", "lattice"} {
		r := Script(partWorldHeader + "    " + kind + " width=2 height=3\n")
		if r.Diags.HasErrors() {
			t.Fatal(r.Diags)
		}
		lo, hi, ok := scene3d.InitialBounds(r.Video.Scenes[0].World.Objects)
		if !ok || math.Abs(lo.Y) > 1e-8 || math.Abs(hi.Y-3) > 1e-8 || math.Abs(hi.X-lo.X-2) > 1e-8 {
			t.Fatal(kind, lo, hi)
		}
	}
}

func TestArchitectureInvalid(t *testing.T) {
	for _, line := range []string{"hip-roof tiles=128 courses=48", "hip-roof rafters=on", "hip-roof ridge=11", "window rows=0", "facade bays=-1", "pavement palette=bad", "terrace stair-width=11", "balustrade detail=bad", "street width=NaN", "colonnade bays=1e8"} {
		if !Script(partWorldHeader + "    " + line + "\n").Diags.HasErrors() {
			t.Errorf("accepted %s", line)
		}
	}
}

func TestArchitectureStreetscape(t *testing.T) {
	type snapshot struct {
		lo, hi scene3d.Vec
		size   int
	}
	build := func(seed, detail string) snapshot {
		r := Script(partWorldHeader + "    streetscape width=30 count=6 floors=3 depth=5 palette=newar seed=" + seed + " detail=" + detail + "\n")
		if r.Diags.HasErrors() {
			t.Fatal(r.Diags)
		}
		w := r.Video.Scenes[0].World
		lo, hi, ok := scene3d.InitialBounds(w.Objects)
		if !ok || lo.X != -15 || hi.X != 15 || lo.Y != 0 || len(w.Objects) > 8 {
			t.Fatal(lo, hi, len(w.Objects))
		}
		var buf strings.Builder
		if err := w.ExportInstances(&buf, 0); err != nil {
			t.Fatal(err)
		}
		return snapshot{lo, hi, buf.Len()}
	}
	a := build("4", "low")
	if a != build("4", "low") || a == build("7", "low") || a.size*3 >= build("4", "high").size {
		t.Fatal("unexpected seed variation or detail cost")
	}
}
