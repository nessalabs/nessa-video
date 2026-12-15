package resolve

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
	"github.com/qmuntal/gltf"
)

// Exercise the same native model -> binary GLB -> named mesh path used by
// catalog previews. A motion track by itself says nothing about its target.
func TestCatalogMotionBindings(t *testing.T) {
	cases := map[string][]string{
		"signal-flag":  {},
		"prop-plane":   {"propeller", "main-wheels", "tail-wheel"},
		"helicopter":   {"main-rotor", "tail-rotor"},
		"wheel-loader": {"loader-front", "loader-rear", "loader-arm", "loader-piston", "loader-ram", "loader-bucket"},
		"road-roller":  {"wheel-drum", "wheel-rear"},
	}
	for i := 1; i <= 16; i++ {
		cases["signal-flag"] = append(cases["signal-flag"], fmt.Sprintf("cloth-%d", i))
	}
	for _, name := range strings.Fields("city-car delivery-van pickup-truck city-bus motorcycle motocross-bike atv go-kart race-car rally-car sports-car tractor forklift crane-truck dump-truck") {
		cases[name] = []string{"wheel-front", "wheel-rear"}
	}
	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			r := Script("video \"Bindings\"\nscene test\n  world\n    asset " + name + "\n")
			if r.Diags.HasErrors() {
				t.Fatal(r.Diags)
			}
			w := r.Video.Scenes[0].World
			var buf bytes.Buffer
			if err := w.ExportGLB(&buf, 0); err != nil {
				t.Fatal(err)
			}
			var doc gltf.Document
			if err := gltf.NewDecoder(&buf).Decode(&doc); err != nil {
				t.Fatal(err)
			}
			counts := map[string]int{}
			for _, index := range doc.Scenes[0].Nodes {
				n := doc.Nodes[index]
				if n.Mesh == nil || doc.Meshes[*n.Mesh].Name != n.Name {
					t.Fatalf("unbound mesh %q", n.Name)
				}
				counts[n.Name]++
			}
			for _, label := range want {
				if counts[label] == 0 {
					t.Errorf("missing GLB role %q", label)
				}
			}
			if name == "signal-flag" {
				for _, label := range want {
					if counts[label] != 1 {
						t.Errorf("expected one joined panel per strip, got %d for %s", counts[label], label)
					}
				}
			}
			if name == "rally-car" {
				// The front tires must retain separate steering pivots.
				var left, right bool
				for _, n := range doc.Nodes {
					if n.Name == "wheel-front" {
						left = left || n.Translation[0] < -.5
						right = right || n.Translation[0] > .5
					}
				}
				if !left || !right {
					t.Fatal("merged left and right tire pivots")
				}
			}
		})
	}
}

func TestGamePhysicsBindings(t *testing.T) {
	const src = `part crate
  box
video "Bindings"
scene test
  world game=island wind=8 gravity=12
    asset cloud-pilot
    asset signal-flag at=3,0,0 wind-response=0
    use crate at=6,0,0 role=solid surface=wood mass=4.5 wind-response=.5
`
	r := Script(src)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	// Browser JSON must distinguish omitted wind response from explicit zero.
	data, err := json.Marshal(r.Video.Scenes[0].World.Game)
	if err != nil {
		t.Fatal(err)
	}
	var g scene3d.GameConfig
	if err := json.Unmarshal(data, &g); err != nil {
		t.Fatal(err)
	}
	if g.Wind != 8 || g.Gravity != 12 || len(g.Entities) != 3 {
		t.Fatal(string(data))
	}
	if g.Entities[0].WindResponse != nil || g.Entities[1].WindResponse == nil || *g.Entities[1].WindResponse != 0 {
		t.Fatal(string(data))
	}
	crate := g.Entities[2]
	if crate.Material != "wood" || crate.Mass != 4.5 || crate.WindResponse == nil || *crate.WindResponse != .5 {
		t.Fatal(string(data))
	}
	for _, bad := range []string{"mass=-1", "mass=NaN", "surface=unknown", "wind-response=-.1", "wind-response=4.1"} {
		if r := Script(strings.Replace(src, "wind-response=0", bad, 1)); !r.Diags.HasErrors() {
			t.Errorf("accepted %s", bad)
		}
	}
}
