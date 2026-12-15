package resolve

import (
	"github.com/nessalabs/nessa-video/scene3d"
	"math"
	"strings"
	"testing"
)

const testHills = `video "Hills"
scene test 2s
  world
    terrain width=60 depth=60 relief=0 seed=42
      clearing at=8,0,5 radius=4
        box at=0,.5,0
      road width=3 max-grade=10 lamp-spacing=4
        point 0 0 10
        point 0 0 -10
      forest count=60 spacing=3 height=5
      lake at=0,-2,-22 width=10 depth=10
      vista from=0,2,-10 to=0,-2,-22 width=5
    camera eye=0,2,12 target=0,0,0
`

func TestTerrainScene(t *testing.T) {
	r := Script(testHills)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	w := r.Video.Scenes[0].World
	a := w.ReviewTerrain(0)[0]
	if a.Trees != 60 || a.Lanterns != 10 || a.Length != 20 || a.VistaBlocker != "" || a.RouteBlocker != "" {
		t.Fatalf("%+v", a)
	}
	other := Script(testHills).Video.Scenes[0].World
	for i, o := range w.Objects {
		if o.At != other.Objects[i].At {
			t.Fatal("seed instability")
		}
		if o.Inspect != "pine" {
			continue
		}
		x, z := o.At.X, o.At.Z
		if math.Hypot(x-8, z-5) < 4 || math.Abs(x) < 1.5 && math.Abs(z) < 10 || math.Abs(x) < 2.5 && z <= -10 && z >= -22 {
			t.Fatal(o.At)
		}
		for _, prev := range w.Objects[:i] {
			if prev.Inspect == "pine" && math.Hypot(x-prev.At.X, z-prev.At.Z) < 3 {
				t.Fatal("spacing")
			}
		}
	}
}
func TestTerrainProbes(t *testing.T) {
	r := Script(strings.Replace(testHills, "    camera", "    box at=0,1,1 scale=3,3,1\n    box at=0,0,-16 scale=2,5,1\n    camera", 1))
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	a := r.Video.Scenes[0].World.ReviewTerrain(0)[0]
	if a.RouteBlocker == "" || a.VistaBlocker == "" {
		t.Fatal("missed obstructions")
	}
}
func TestTerrainErrors(t *testing.T) {
	for _, bad := range []string{"point 0 5 -10", "point 0 0 10", "point 0 0 -23", "point 0 0 32", ""} {
		if !Script(strings.Replace(testHills, "point 0 0 -10", bad, 1)).Diags.HasErrors() {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestTrailShoulderAndOverhead(t *testing.T) {
	for _, tc := range []struct {
		at      string
		blocked bool
	}{{".29,1,2", true}, {".37,1,2", false}, {"0,1.82,2", true}, {"0,1.94,2", false}} {
		r := Script(strings.Replace(testHills, "    camera", "    box at="+tc.at+" scale=.06,.06,.06\n    camera", 1))
		if r.Diags.HasErrors() {
			t.Fatal(r.Diags)
		}
		if got := r.Video.Scenes[0].World.ReviewTerrain(0)[0].RouteBlocker != ""; got != tc.blocked {
			t.Errorf("%s blocked=%v", tc.at, got)
		}
	}
}
func TestThermalErosion(t *testing.T) {
	g := make([]scene3d.Vec, 9)
	g[4].Y = 10
	erodeGrid(g, 2, 1, 1, 4)
	sum := 0.
	for _, v := range g {
		sum += v.Y
	}
	if math.Abs(sum-10) > 1e-8 || g[4].Y >= 10 || g[4].Y < 0 {
		t.Fatal(g)
	}
	s := strings.Replace(strings.Replace(testHills, "relief=0", "relief=6 erosion=6", 1), "height=5", "height=5 branches=1", 1)
	r := Script(s)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	if a := r.Video.Scenes[0].World.ReviewTerrain(0)[0]; a.RouteBlocker != "" || a.VistaBlocker != "" {
		t.Fatal(a.RouteBlocker, a.VistaBlocker)
	}
}
