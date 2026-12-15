package resolve

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestModelGeometryExamples(t *testing.T) {
	doc, err := os.ReadFile("../../skills/reel/references/geometry.md")
	if err != nil {
		t.Fatal(err)
	}
	blocks := strings.Split(string(doc), "```reel\n")
	for i, want := range []int{5, 34} {
		src, _, _ := strings.Cut(blocks[i+1], "```")
		result := Script(src)
		if len(result.Diags) > 0 {
			t.Fatal(result.Diags)
		}
		objects := result.Video.Scenes[0].World.Objects
		if len(objects) != want {
			t.Fatalf("got %d objects, want %d", len(objects), want)
		}
		if i == 1 {
			again := Script(src).Video.Scenes[0].World.Objects
			if objects[10].Mesh != objects[11].Mesh || !reflect.DeepEqual(objects, again) {
				t.Fatal("scatter must reuse geometry and be deterministic")
			}
		}
	}
}

func TestModelGeometryErrors(t *testing.T) {
	for _, src := range []string{"beam from=0,0,0", "box bevel=.6", "pattern\n      box", "along count=300000\n      box", "scatter count=8 size=0,0,0\n      sphere", "extrude depth=.2 bevel=.1", "profile-loft\n      section 1", "sweep\n      point 0 0 0\n      point 0 0 0"} {
		if len(Script("video \"test\"\nscene s\n  world\n    "+src+"\n").Diags) == 0 {
			t.Errorf("accepted %q", src)
		}
	}
}
