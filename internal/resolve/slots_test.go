package resolve

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestSocketContentsAndScope(t *testing.T) {
	r := Script(partWorldHeader + `    part token
      box at=7,4,-9 scale=.12,.24,.11
    asset bookcase width=1 depth=.35 pitch=.4 rows=3 books=2
      slot shelf row=2 gap=.04
        use token
        box scale=.32,.22,.07
      slot shelf row=3
    asset bookcase width=1 depth=.35 pitch=.4 rows=3 books=2 at=2,0,0
    asset bookcase width=1 depth=.35 pitch=.4 rows=3 books=2 at=4,0,0
      slot shelf row=1
      slot shelf row=2
      slot shelf row=3
`)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	w := r.Video.Scenes[0].World
	if len(w.Layout) != 3 {
		t.Fatal(w.Layout)
	}
	for i, expected := range []int{15, 25, 7} {
		if w.Layout[i].ObjectCount != expected {
			t.Fatalf("bookcase %d has %d objects, want %d", i, w.Layout[i].ObjectCount, expected)
		}
	}
	// First seven pieces are structural, six more for the first two books.
	for i, want := range []scene3d.Vec{{X: -.24, Y: .46, Z: -.046}, {X: -.08, Y: .46, Z: -.026}} {
		lo, _, ok := scene3d.InitialBounds(w.Objects[13+i : 14+i])
		if !ok || math.Abs(lo.X-want.X) > 1e-6 || math.Abs(lo.Y-want.Y) > 1e-6 || math.Abs(lo.Z-want.Z) > 1e-6 {
			t.Errorf("item %d: got %+v want %+v", i, lo, want)
		}
	}
}

func TestSocketPlacementAndPose(t *testing.T) {
	r := Script(partWorldHeader + `    part carrier
      box scale=.8,.15,1
      socket cargo at=0,.075,0 width=.8 depth=1
    use carrier at=1,2,3 rotate=0,90,0 scale=2
      slot cargo align=left
        box scale=.2,.3,.4
      pose 0s at=0,0,0
      pose 1s at=0,1,0
`)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	w := r.Video.Scenes[0].World
	lo, _, ok := scene3d.InitialBounds(w.Objects[1:])
	if !ok || math.Abs(lo.Y-2.15) > 1e-6 || math.Abs(lo.X-.6) > 1e-6 || math.Abs(lo.Z-3.4) > 1e-6 {
		t.Fatal(lo)
	}
}

func TestSocketErrors(t *testing.T) {
	for _, row := range []string{
		"asset bookcase\n      slot shelf row=0",
		"asset bookcase\n      slot shelf row=6",
		"asset bookcase\n      slot shelf\n      slot shelf row=1",
		"asset bookcase\n      slot unknown",
		"asset bookcase\n      slot shelf align=up",
		"asset bookcase\n      slot shelf\n        box scale=.1,.35,.15",
		"asset bookcase\n      slot shelf\n        box scale=.1,.15,.3",
		"asset bookcase\n      slot shelf gap=.05\n        box scale=.4,.15,.15\n        box scale=.4,.15,.15",
		"asset coffee-table\n      slot top\n        box scale=.8,.15,.8",
		"asset mug\n      slot top",
		"part invalid\n      socket bad width=1 depth=1 rows=3",
		"part invalid\n      socket bad width=1 depth=1\n      socket bad diameter=2",
		"part invalid\n      socket bad width=1 depth=1 diameter=3",
		"part invalid\n      socket bad width=1 depth=1 rows=3 pitch=1 height=2",
		"part invalid\n      socket bad width=1 depth=1\n    use invalid\n      slot bad\n        use invalid",
	} {
		r := Script(partWorldHeader + "    " + row + "\n")
		if !r.Diags.HasErrors() {
			t.Errorf("accepted %s", row)
		}
	}
}
func TestSlotExample(t *testing.T) {
	b, err := os.ReadFile("../../skills/reel/references/slots.md")
	if err != nil {
		t.Fatal(err)
	}
	_, src, ok := strings.Cut(string(b), "```reel\n")
	if !ok {
		t.Fatal("missing example")
	}
	src, _, _ = strings.Cut(src, "```")
	if r := Script(src); r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
}
