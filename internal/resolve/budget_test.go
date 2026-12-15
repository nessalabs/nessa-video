package resolve

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func budgetCount(w *scene3d.World) int {
	n := 0
	for i := range w.Objects {
		n += w.Objects[i].TriangleCount()
	}
	return n
}

func TestBudgetMatchingShots(t *testing.T) {
	src := `video "T"
part streetline
  sphere at=0,0,0
  sphere at=10,0,0
  sphere at=30,0,0
scene A 2s
  world triangles=4100
    camera eye=0,1,3
    use streetline
scene B 2s
  world triangles=4100
    camera eye=30,1,3
    use streetline
`
	s := &Session{}
	for j, code := range []string{src, strings.Replace(src, "eye=30", "eye=10", 1)} {
		r := ScriptWith(code, Options{Session: s})
		if len(r.Diags) > 0 {
			t.Fatal(r.Diags)
		}
		for _, scene := range r.Video.Scenes {
			w := scene.World
			if budgetCount(w) > 4100 {
				t.Fatal(budgetCount(w))
			}
			for i, o := range w.Objects {
				if (o.Mesh != scene3d.Primitive("sphere")) != (i == j+1) {
					t.Fatalf("edit %d, shot %s, sphere %d", j, scene.Name, i)
				}
			}
		}
	}
}

func TestBudgetMinimum(t *testing.T) {
	for _, kind := range []string{"hip-roof", "streetscape", "pagoda", "palace", "diamond-window", "carved-bracket", "townhouse", "stone-guardian", "plinth", "gilded-animal", "pavement"} {
		t.Run(kind, func(t *testing.T) {
			src := partWorldHeader + "    " + kind
			low := Script(src + " detail=low\n")
			if low.Diags.HasErrors() {
				t.Fatal(low.Diags)
			}
			floor := budgetCount(low.Video.Scenes[0].World)
			r := Script(strings.Replace(src, "world ", "world triangles=1 ", 1) + "\n")
			if len(r.Diags) != 1 || r.Diags.HasErrors() || !strings.Contains(r.Diags[0].Msg, fmt.Sprintf("minimum is %d ", floor)) || budgetCount(r.Video.Scenes[0].World) != floor {
				t.Fatalf("low costs %d, actual %d, %v", floor, budgetCount(r.Video.Scenes[0].World), r.Diags)
			}
		})
	}
}

func TestBudgetPreservesFixedAndUnbudgeted(t *testing.T) {
	r := Script(`video "T"
part roof
  hip-roof
scene A 1s
  world triangles=1
    use roof
    hip-roof detail=high
    box
scene B 1s
  world
    use roof
`)
	if len(r.Diags) != 1 || r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	a, b := r.Video.Scenes[0].World, r.Video.Scenes[1].World
	n := len(b.Objects)
	if a.Objects[0].Mesh == b.Objects[0].Mesh || a.Objects[n].TriangleCount() != b.Objects[0].TriangleCount() || a.Objects[2*n].TriangleCount() != 12 {
		t.Fatal("fixed or unbudgeted mesh changed")
	}
	for _, v := range []string{"0", "-1", "1.5", "NaN"} {
		if !Script(strings.Replace(partWorldHeader, "world ", "world triangles="+v+" ", 1) + "    box\n").Diags.HasErrors() {
			t.Error(v)
		}
	}
}

func TestBudgetPath(t *testing.T) {
	for _, camera := range []string{
		"eye=-30,1,0 target=0,0,0\n      pose 1s eye=30,1,0",
		"eye=0,1,4 orbit=45 target=0,0,0\n      pose 1s eye=60,1,4 target=60,0,0\n      pose 2s eye=1,1,4 target=1,0,0",
	} {
		r := Script(strings.Replace(partWorldHeader, "world ", "world triangles=2200 ", 1) + "    camera " + camera + "\n    sphere\n    sphere at=0,0,14\n")
		if len(r.Diags) > 0 {
			t.Fatal(r.Diags)
		}
		o := r.Video.Scenes[0].World.Objects
		if o[0].TriangleCount() <= o[1].TriangleCount() {
			t.Fatal(camera)
		}
	}
}

func TestBudgetReference(t *testing.T) {
	data, err := os.ReadFile("../../skills/reel/references/budget.md")
	if err != nil {
		t.Fatal(err)
	}
	_, src, _ := strings.Cut(string(data), "```reel\n")
	src, _, _ = strings.Cut(src, "```")
	r := Script(src)
	if len(r.Diags) != 0 || len(r.Video.Scenes) != 2 {
		t.Fatal(r.Diags)
	}
	for _, s := range r.Video.Scenes {
		if count := budgetCount(s.World); count > 30000 {
			t.Fatal(count)
		}
	}
}
