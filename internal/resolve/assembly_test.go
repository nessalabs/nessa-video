package resolve

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

func TestAssemblyReference(t *testing.T) {
	data, err := os.ReadFile("../../skills/reel/references/assemblies.md")
	if err != nil {
		t.Fatal(err)
	}
	_, example, _ := strings.Cut(string(data), "```reel\n")
	src, _, _ := strings.Cut(example, "```")
	r := Script(src)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	if got := len(r.Video.Scenes[0].World.Layout); got != 4 {
		t.Fatal(got)
	}
}
func TestAssemblyDetails(t *testing.T) {
	for _, line := range []string{"pagoda", "plinth", "townhouse", "palace", "pagoda levels=1 tiers=0", "pagoda guardians=true tiers=9"} {
		high := 0
		for _, detail := range []string{"high", "low"} {
			r := Script(partWorldHeader + "    " + line + " detail=" + detail + "\n")
			if r.Diags.HasErrors() {
				t.Fatal(line, r.Diags)
			}
			objs := r.Video.Scenes[0].World.Objects
			lo, hi, ok := scene3d.InitialBounds(objs)
			if !ok || math.Abs(lo.Y) > 1e-6 || hi.Y <= 0 {
				t.Fatal(line, lo, hi)
			}
			count := 0
			for _, o := range objs {
				count += o.Mesh.TriangleCount()
			}
			t.Log(line, detail, count)
			if detail == "high" {
				high = count
			} else if count >= high {
				t.Error(line, count, high)
			}
		}
	}
}
func TestAssemblyInvalid(t *testing.T) {
	for _, line := range []string{"pagoda levels=0", "plinth tiers=17", "pagoda setback=3", "townhouse floors=7", "palace bays=-1", "pagoda guardians=on"} {
		if !Script(partWorldHeader + "    " + line + "\n").Diags.HasErrors() {
			t.Error(line)
		}
	}
}

// No masonry triangle may span the centreline ahead of the landing.
func TestAssemblyStairwell(t *testing.T) {
	b := building{worldProps: worldProps{Node: &script.Node{Kind: "plinth", Props: []script.Prop{
		{Key: "tier-height", Value: ".6"}, {Key: "setback", Value: ".5"}, {Key: "stair-width", Value: "3"},
	}}}}
	height, top := b.platform(18, 18, 9)
	if math.Abs(height-5.4) > 1e-8 || top != 10 {
		t.Fatal(height, top)
	}
	g := b.batches[wall]
	for _, f := range g.f {
		a, c, d := g.v[f[0]].Position, g.v[f[1]].Position, g.v[f[2]].Position
		if max(a.Z, c.Z, d.Z) > 4.5 && min(a.X, c.X, d.X) < 1.5 && max(a.X, c.X, d.X) > -1.5 {
			t.Fatal("blocked stairwell", a, c, d)
		}
	}
}
