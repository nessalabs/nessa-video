package resolve

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestGeometryDetailReference(t *testing.T) {
	doc, err := os.ReadFile("../../skills/reel/references/geometry-detail.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(doc), "```reel\n")
	if !ok {
		t.Fatal("missing example")
	}
	src, _, _ := strings.Cut(rest, "```")
	r := Script(src)
	if len(r.Diags) > 0 {
		t.Fatal(r.Diags)
	}
	o := r.Video.Scenes[0].World.Objects
	if len(o) != 4 || o[1].Mesh != o[2].Mesh || o[2].Mesh != o[3].Mesh || o[1].TriangleCount() != 116 {
		t.Fatal("expected three shared fins with 14 steps")
	}
	for i, x := range []float64{-1.3, 0, 1.3} {
		at, _, ok := o[i+1].StaticBounds()
		if !ok || math.Abs(at.X-x) > 1e-6 || math.Abs(at.Y-.75*o[i+1].Scale.X-.15) > 1e-6 {
			t.Fatalf("fin %d at %v, scale %v", i, at, o[i+1].Scale)
		}
	}
}

func TestBevelDetailAndSharing(t *testing.T) {
	r := Script(`video "Boxes"
scene test
  world triangles=1080
    box bevel=.05 detail=high
    beveled-box
scene distance
  world
    camera eye=0,0,5 target=0,0,0
    box bevel=.05 detail=auto
    beveled-box at=0,0,-1 detail=auto color=#ABCDEF
    beveled-box at=0,0,-200 detail=auto
    beveled-box detail=low
    beveled-box at=0,0,-200
`)
	if len(r.Diags) > 0 {
		t.Fatal(r.Diags)
	}
	a, b := r.Video.Scenes[0].World.Objects, r.Video.Scenes[1].World.Objects
	if a[0].TriangleCount() != 972 || a[1].TriangleCount() != 108 || b[4].TriangleCount() != 972 {
		t.Fatal("budget leaked into high or unbudgeted placements")
	}
	if b[0].Mesh != b[1].Mesh || b[0].Color == b[1].Color || b[0].TriangleCount() != 972 || b[2].Mesh != b[3].Mesh || b[2].TriangleCount() != 108 {
		t.Fatal("wrong camera detail or mesh sharing")
	}
}

func TestInvalidGeometryModifiers(t *testing.T) {
	for _, line := range []string{"beveled-box detail=no", "beveled-box detail=low segments=40", "pattern\n      point 0 0 0 mirror=u\n      box", "pattern\n      point 0 0 0 scale=0\n      box", "extrude twist=120 steps=1", "extrude taper=0", "extrude bevel=.1 twist=30"} {
		if strings.HasPrefix(line, "extrude") {
			line += "\n      point 0 0\n      point 1 0\n      point 0 1"
		}
		if !Script(partWorldHeader + "    " + line + "\n").Diags.HasErrors() {
			t.Error(line)
		}
	}
}
