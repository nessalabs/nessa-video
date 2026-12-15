package resolve

import (
	"io"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestCarvingReference(t *testing.T) {
	data, err := os.ReadFile("../../skills/reel/references/carving.md")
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
	if err := r.Video.Scenes[0].World.ExportInstances(io.Discard, 0); err != nil {
		t.Fatal(err)
	}
}

func TestCarvingDetail(t *testing.T) {
	for _, kind := range []string{"carved-bracket", "diamond-window", "gilded-animal", "stone-guardian"} {
		count := func(detail string) int {
			r := Script(partWorldHeader + "    " + kind + " width=2 height=3 depth=4 detail=" + detail + "\n")
			if r.Diags.HasErrors() {
				t.Fatal(r.Diags)
			}
			objects := r.Video.Scenes[0].World.Objects
			lo, hi, ok := scene3d.InitialBounds(objects)
			if !ok || math.Abs(lo.Y) > 1e-7 || math.Abs(hi.Y-3) > 1e-7 || math.Abs(hi.X-lo.X-2) > 1e-7 || math.Abs(hi.Z-lo.Z-4) > 1e-7 {
				t.Fatal(kind, detail, lo, hi)
			}
			n := 0
			for _, o := range objects {
				n += o.Mesh.TriangleCount()
			}
			return n
		}
		low, high := count("low"), count("high")
		t.Log(kind, low, high)
		if low >= high || high > 650 {
			t.Errorf("%s has %d low and %d high triangles", kind, low, high)
		}
	}
}
func TestCarvingInvalid(t *testing.T) {
	for _, line := range []string{"diamond-window cols=33", "diamond-window rows=0", "carved-bracket depth=-1", "stone-guardian cols=3", "gilded-animal height=0"} {
		if !Script(partWorldHeader + "    " + line + "\n").Diags.HasErrors() {
			t.Errorf("accepted %s", line)
		}
	}
}
