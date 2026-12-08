package resolve

import (
	"bytes"
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

const partWorldHeader = "video \"test\"\nscene test 2s\n  world style=clay shadows=5\n"

func TestPartInstancesMatchManuallyPlacedObjects(t *testing.T) {
	src := partWorldHeader + `    use pair at=0,0.3,0
    part pair
      use peg at=-0.75,0,0
      use peg at=0.75,0,0 rotate=0,0,180
    part peg
      box at=0.1,0.2,0 scale=0.4,0.3,0.3 spin=0,0,40 color=#FB7521
`
	flat := partWorldHeader + `    box at=-0.65,0.5,0 scale=0.4,0.3,0.3 spin=0,0,40 color=#FB7521
    box at=0.65,0.1,0 scale=0.4,0.3,0.3 rotate=0,0,180 spin=0,0,40 color=#FB7521
`
	render := func(src string, time float64) []byte {
		t.Helper()
		result := Script(src)
		if result.Diags.HasErrors() {
			t.Fatal(result.Diags)
		}
		w := result.Video.Scenes[0].World
		if len(w.Objects) != 2 {
			t.Fatalf("got %d objects, expected two", len(w.Objects))
		}
		img := image.NewRGBA(image.Rect(0, 0, 250, 150))
		if err := new(scene3d.Renderer).Draw(img, w, time); err != nil {
			t.Fatal(err)
		}
		return img.Pix
	}
	for _, time := range []float64{0, .35, 1.6} {
		if !bytes.Equal(render(src, time), render(flat, time)) {
			t.Fatalf("part instances differ from placed objects at %.2fs", time)
		}
	}
}

func TestPartReportsNamingAndCompositionMistakes(t *testing.T) {
	for _, tc := range []struct{ body, problem string }{
		{"    part a\n      use b\n    part b\n      use a\n", "cyclic use"},
		{"    part empty\n", "empty part"},
		{"    part a\n      use absent\n", "unknown part"},
		{"    part a\n      sphere\n    part a\n      box\n", "duplicate part"},
		{"    part 9invalid\n      sphere\n", "needs a part name"},
		{"    part a\n      camera\n", "cannot be nested"},
		{"    part a\n      sphere\n    use a scale=1,2,1\n", "invalid scale"},
		{"    part a\n      box\n    use a color=#FFFFFF\n", "unknown use property"},
		{"    part a\n      box\n    use a mirror=w\n", "invalid mirror"},
		{"    part a\n      box\n    use a\n      box\n", "unexpected child of use"},
	} {
		t.Run(tc.problem, func(t *testing.T) {
			diags := Script(partWorldHeader + tc.body).Diags
			for _, d := range diags {
				if strings.Contains(d.Msg, tc.problem) {
					return
				}
			}
			t.Fatalf("wanted %s, got %v", tc.problem, diags)
		})
	}
}

func TestUnusedPartDoesNotDrawAndInstancesShareInlineMesh(t *testing.T) {
	src := partWorldHeader + "    part wing\n      mesh\n        " + "```obj\n" +
		"        v 0 0 0\n        v 1 0 0\n        v 0 1 0\n        f 1 2 3\n        ```\n"
	result := Script(src)
	if result.Diags.HasErrors() || len(result.Video.Scenes[0].World.Objects) != 0 {
		t.Fatal("an unplaced definition should not draw", result.Diags)
	}
	result = Script(src + "    use wing\n    use wing at=2,0,0\n")
	objects := result.Video.Scenes[0].World.Objects
	if result.Diags.HasErrors() || len(objects) != 2 || objects[0].Mesh != objects[1].Mesh {
		t.Fatal("instances should share their compiled inline mesh", result.Diags)
	}
}

func TestModulePartsValidateWithoutPlacementAndShareGeometryAcrossWorlds(t *testing.T) {
	res := Script(partWorldHeader + "part a\n  use b\npart b\n  use a\n")
	if !res.Diags.HasErrors() {
		t.Fatal("unused cycle passed check")
	}
	src := "video \"two worlds\"\npart tile\n  mesh\n    " + "```obj\n" +
		"    v 0 0 0\n    v 1 0 0\n    v 0 1 0\n    f 1 2 3\n    ```\n" +
		"scene a\n  world\n    use tile\nscene b\n  world\n    use tile\n"
	res = Script(src)
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	scenes := res.Video.Scenes
	if scenes[0].World.Objects[0].Mesh != scenes[1].World.Objects[0].Mesh {
		t.Fatal("worlds did not share the compiled module part")
	}
}

func TestRadialMatchesExplicitRotationsAroundOffsetAxis(t *testing.T) {
	prefix := partWorldHeader + "    part blades\n      box at=0.73,0.09,0.16 scale=0.22,0.37,0.13 spin=15,0,42\n      sphere at=0.41,0.24,0 scale=0.15\n"
	radial := prefix + "    radial count=5 axis=z start=12 at=0.2,0.3,-0.1\n      use blades\n"
	explicit := prefix
	for i := 0; i < 5; i++ {
		explicit += fmt.Sprintf("    use blades at=0.2,0.3,-0.1 rotate=0,0,%d\n", 12+i*72)
	}
	results := [2][]byte{}
	for i, src := range []string{radial, explicit} {
		res := Script(src)
		if res.Diags.HasErrors() {
			t.Fatal(res.Diags)
		}
		w := res.Video.Scenes[0].World
		if len(w.Objects) != 10 || w.Objects[0].Mesh != w.Objects[2].Mesh {
			t.Fatal("radial did not instance its children")
		}
		img := image.NewRGBA(image.Rect(0, 0, 300, 200))
		if err := new(scene3d.Renderer).Draw(img, w, .6); err != nil {
			t.Fatal(err)
		}
		results[i] = img.Pix
	}
	if !bytes.Equal(results[0], results[1]) {
		t.Fatal("radial rotation differs from manually placed copies")
	}
}

func TestRadialDiagnosticsAndExpansionBudget(t *testing.T) {
	for _, body := range []string{
		"    radial count=1.5\n      sphere\n", "    radial count=0\n      sphere\n", "    radial\n      box\n",
		"    radial count=2 axis=foo\n      box\n", "    radial count=7\n",
		"    radial count=2147483647\n      sphere\n",
		"    part a\n      radial count=100\n        sphere\n    part b\n      radial count=100\n        use a\n    radial count=100\n      use b\n",
	} {
		r := Script(partWorldHeader + body)
		if !r.Diags.HasErrors() || len(r.Video.Scenes[0].World.Objects) != 0 {
			t.Fatalf("expected rejected radial for %q, got %v", body, r.Diags)
		}
	}
}

// Compare the scoped layout with the actual placed objects. The pendulum emits
// two draw meshes but represents one authored leaf in each assembly.
func TestInspectComponentCountsPlacedInstancesAndKeepsTheirPaths(t *testing.T) {
	result := Script(partWorldHeader + `    part mount count=2
      pendulum inspect="weight" length=0.2
      radial axis=z count={count}
        cylinder inspect="bolt" at=0,0.3,0 scale=0.1
    part housing count=2
      use mount count={count}
    use housing at=-1.5,0,0 count=4
    use housing at=1.5,0,0 count=12 mirror=x
    box inspect="ballast"
`)
	if result.Diags.HasErrors() {
		t.Fatal(result.Diags)
	}
	w := result.Video.Scenes[0].World
	p := new(scene3d.LayoutProjector)
	focus := func(selector string) []scene3d.ProjectedGroup {
		t.Helper()
		rows, err := p.ProjectComponent(w, 640, 360, 0.5, selector)
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	roots, err := p.Project(w, 640, 360, 0.5)
	if err != nil || len(roots) != 3 {
		t.Fatalf("bad overview: %+v, %v", roots, err)
	}
	mounts := focus("mount")
	if len(mounts) != 2 || mounts[0].X >= mounts[1].X {
		t.Fatalf("wrong filtered rows: %+v", mounts)
	}
	for i, bolts := range []int{4, 12} {
		mount := mounts[i]
		path := fmt.Sprintf("3d/housing-%d/mount-1", i+1)
		if mount.ID != path || mount.X != roots[i].X || mount.W != roots[i].W || mount.Visibility != "in-frame" {
			t.Fatalf("wrong instance placement: %+v", mount)
		}
		if len(mount.Children) != 1 || mount.Children[0].ID != path+"/radial-1" {
			t.Fatalf("unexpected immediate assembly paths: %+v", mount.Children)
		}
		wantBolts := scene3d.InstanceCount{Kind: "cylinder", Label: "bolt", Count: bolts}
		wantWeight := scene3d.InstanceCount{Kind: "pendulum", Label: "weight", Count: 1}
		if len(mount.Contents) != 2 || mount.Contents[0] != wantWeight || mount.Contents[1] != wantBolts {
			t.Fatalf("wrong leaf tally for %s: %+v", mount.ID, mount.Contents)
		}
		selected := focus(mount.Children[0].ID)
		if len(selected) != 1 || len(selected[0].Contents) != 1 || selected[0].Contents[0] != wantBolts {
			t.Fatalf("wrong radial selection: %+v", selected)
		}
	}
	allBolts := focus("bolt")
	if len(allBolts) != 16 || allBolts[15].ID != "3d/housing-2/mount-1/radial-1/cylinder-12" {
		t.Fatalf("wrong number or identity of bolt placements: %+v", allBolts)
	}
	for _, bolt := range allBolts {
		single := focus(bolt.ID)
		if len(single) != 1 || single[0].X != bolt.X || single[0].Y != bolt.Y || single[0].ID != bolt.ID {
			t.Fatalf("path did not select the same placement: %+v and %+v", single, bolt)
		}
	}
	if rows := focus("3d/housing-1/mount-2"); len(rows) != 0 {
		t.Fatalf("unexpected rows for an absent instance: %+v", rows)
	}
}

func TestPartPoseKeysResolveAndMoveProjectedLayout(t *testing.T) {
	// A nested use forwards a prop into its local pose key.
	script := partWorldHeader + `    part peg
      box scale=0.2
    part carriage travel=1
      use peg
        pose 0s at=0,0,0
        pose 2s at={travel},0,0
    use carriage travel=2
`
	res := Script(script)
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	w := res.Video.Scenes[0].World
	projector := &scene3d.LayoutProjector{}
	var prev float64
	for _, tm := range []float64{0, 1, 2} {
		positions, err := projector.Project(w, 640, 360, tm)
		if err != nil || len(positions) != 1 {
			t.Fatalf("project: %v %v", positions, err)
		}
		if tm > 0 && positions[0].X <= prev+10 {
			t.Fatalf("expected the carriage's projected x to advance: %+v", positions[0])
		}
		prev = positions[0].X
	}
	for _, tc := range []struct{ old, new, want string }{
		{"pose 2s at={travel},0,0", "pose 0s at=1,0,0", "pose times must increase"},
		{"pose 2s at={travel},0,0", "pose bad at=1,0,0", "bad duration"},
		{"pose 2s at={travel},0,0", "pose 2s", "pose needs a scene time and transform"},
	} {
		result := Script(strings.ReplaceAll(script, tc.old, tc.new))
		found := false
		for _, d := range result.Diags {
			if strings.Contains(d.Msg, tc.want) {
				found = true
			}
		}
		if !found {
			t.Fatalf("expected %q: %v", tc.want, result.Diags)
		}
	}
}

func TestPartPoseKeysTakeEaseHopAndHidden(t *testing.T) {
	script := partWorldHeader + `    part peg
      box scale=0.2
    part carriage travel=1 gone=true
      use peg
        pose 0s at=0,0,0
        pose 2s at={travel},0,0 ease=in-out hop=0.5
        pose 3s at={travel},0,0 hidden={gone}
    use carriage travel=2
`
	res := Script(script)
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	projector := &scene3d.LayoutProjector{}
	shown, err := projector.Project(res.Video.Scenes[0].World, 640, 360, 2.5)
	if err != nil || len(shown) != 1 || shown[0].W == 0 {
		t.Fatalf("expected the peg on screen before it hides: %+v %v", shown, err)
	}
	gone, err := projector.Project(res.Video.Scenes[0].World, 640, 360, 3)
	if err != nil || len(gone) != 1 || gone[0].W != 0 {
		t.Fatalf("expected a hidden peg to cover nothing: %+v %v", gone, err)
	}
	for _, tc := range []struct{ old, new, want string }{
		{"ease=in-out", "ease=wobble", `invalid ease="wobble"`},
		{"hop=0.5", "hop=x", `invalid hop="x"`},
		{"hidden={gone}", "hidden=maybe", `invalid hidden="maybe"`},
	} {
		result := Script(strings.ReplaceAll(script, tc.old, tc.new))
		found := false
		for _, d := range result.Diags {
			if strings.Contains(d.Msg, tc.want) {
				found = true
			}
		}
		if !found {
			t.Fatalf("expected %q: %v", tc.want, result.Diags)
		}
	}
}
