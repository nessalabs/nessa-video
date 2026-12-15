package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"
)

func sceneScript(t *testing.T, src string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "scene.reel")
	if err := os.WriteFile(path, []byte("video \"test\"\nscene first 2s\n  world\n"+src), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCheckSurfacesOnlyFailsForConflictingColours(t *testing.T) {
	for _, tc := range []struct {
		at, color string
		want      int
	}{
		{"0,0,0", "#ff0000", 0},
		{"0,1,0", "#0000ff", 0},
		{"0.5,0,0.5", "#0000ff", 1},
	} {
		path := sceneScript(t, "    box color=#ff0000\n    box at="+tc.at+" color="+tc.color+"\n")
		if got := check([]string{path}); got != 0 {
			t.Fatal("normal check failed", got)
		}
		if got := check([]string{"--surfaces", "--json", path}); got != tc.want {
			t.Errorf("at %s colour %s: exit %d, want %d", tc.at, tc.color, got, tc.want)
		}
	}
}

func TestExportSceneSamplesNamedSceneAndSkipsHiddenParts(t *testing.T) {
	path := sceneScript(t, `    sphere
scene yard 2s
  world
    part wall
      grid cols=2 rows=2 step=2,0,0 row=0,0,4 stagger=1,0,0
        box inspect=brick color=#ff0000
    use wall
      pose 0s at=0,0,0
      pose 2s at=4,0,0
    use wall
      pose 0s at=0,4,0
      pose 1s hidden=true
`)
	export := func(ext string) string {
		t.Helper()
		out := filepath.Join(filepath.Dir(path), "yard."+ext)
		if got := exportScene([]string{"--scene", "yard", "--at", "1", "-o", out, path}); got != 0 {
			t.Fatalf("export %s: exit %d", ext, got)
		}
		return out
	}
	data, err := os.ReadFile(export("json"))
	if err != nil {
		t.Fatal(err)
	}
	var shapes []struct {
		P, N   []float64
		I      [][3]int
		T      [][15]float64
		IDs    []int
		Labels []string
	}
	if err := json.Unmarshal(data, &shapes); err != nil {
		t.Fatal(err)
	}
	if len(shapes) != 1 {
		t.Fatalf("expected one shared mesh, got %d", len(shapes))
	}
	mesh := shapes[0]
	if len(mesh.I) != 12 || len(mesh.P) == 0 || len(mesh.P) != len(mesh.N) {
		t.Fatalf("invalid box geometry: %d faces, %d position and %d normal components", len(mesh.I), len(mesh.P), len(mesh.N))
	}
	if len(mesh.T) != 4 || !slices.Equal(mesh.IDs, []int{0, 1, 2, 3}) ||
		!slices.Equal(mesh.Labels, []string{"brick", "brick", "brick", "brick"}) {
		t.Fatalf("unexpected visible instances: %+v", shapes)
	}
	for i, xz := range [][2]float64{{2, 0}, {4, 0}, {3, 4}, {5, 4}} {
		want := [15]float64{1, 0, 0, 0, 1, 0, 0, 0, 1, xz[0], 0, xz[1], 255, 0, 0}
		if got := mesh.T[i]; got != want {
			t.Errorf("instance %d: %v, want %v", i, got, want)
		}
	}

	doc, err := gltf.Open(export("glb"))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Nodes) != 1 || doc.Nodes[0].Name != "wall" || doc.Nodes[0].Translation != [3]float64{3.5, -.5, 2} {
		t.Fatalf("expected a single wall pivot at the base: %+v", doc.Nodes)
	}
	prim := doc.Meshes[*doc.Nodes[0].Mesh].Primitives[0]
	positions, err := modeler.ReadPosition(doc, doc.Accessors[prim.Attributes["POSITION"]], nil)
	if err != nil || len(positions) == 0 {
		t.Fatalf("missing positions: %v", err)
	}
	lo, hi := positions[0], positions[0]
	for _, p := range positions {
		for i, v := range p {
			lo[i] = min(lo[i], v)
			hi[i] = max(hi[i], v)
		}
	}
	if lo != [3]float32{-2, 0, -2.5} || hi != [3]float32{2, 1, 2.5} {
		t.Fatalf("wrong wall bounds relative to pivot: %v to %v", lo, hi)
	}
	colors, err := modeler.ReadColor(doc, doc.Accessors[prim.Attributes["COLOR_0"]], nil)
	if err != nil || len(colors) != len(positions) {
		t.Fatalf("missing vertex colours: %v", err)
	}
	for i, c := range colors {
		if c != [4]uint8{255, 0, 0, 255} {
			t.Fatalf("vertex %d: %v", i, c)
		}
	}
}

func TestExportSceneFailurePreservesOutput(t *testing.T) {
	path := sceneScript(t, "    box\nscene textured 2s\n  world\n    box texture=checker\n")
	if got := check([]string{path}); got != 0 {
		t.Fatal("invalid scene fixture", got)
	}
	out := filepath.Join(filepath.Dir(path), "snapshot.glb")
	if err := os.WriteFile(out, []byte("previous"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"--scene", "missing"}, {"--at", "-1"}, {"--scene", "textured"}} {
		if got := exportScene(append(args, "-o", out, path)); got != 1 {
			t.Fatalf("export %v: exit %d", args, got)
		}
		if data, err := os.ReadFile(out); err != nil || string(data) != "previous" {
			t.Fatalf("export %v changed previous file: %q %v", args, data, err)
		}
	}
}
