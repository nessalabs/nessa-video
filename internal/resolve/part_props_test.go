package resolve

import (
	"bytes"
	"encoding/binary"
	"image/color"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestPartPropsForwardAcrossModulesAndCacheByEffectiveValues(t *testing.T) {
	src := `import { sub as vessel, sub as boat } from "./kit/sub.reel"
video "Sub variants"
scene compare
  world
    part alternate paint=#167894 count=3
      use boat hullColor={paint} boltCount={count}
    use vessel at=-2,0,0
    use alternate at=2,0,0
scene repeat
  world
    use vessel boltCount=3 hullColor=#167894
    use boat boltCount=8 hullColor=#EF702A`
	files := map[string]string{
		"kit/sub.reel": `import port from "./port.reel"
part sub hullColor=#EF702A boltCount=8
  loft color={hullColor}
    section -1 1 1
    section 1 1 1
  use port at=1,0,0 bolts={boltCount}
  use port at=-1,0,0 mirror=x bolts={boltCount}`,
		"kit/port.reel": `part port bolts=8
  radial count={bolts} axis=x
    cylinder at=0,0.4,0`,
	}
	res := ScriptWith(src, moduleFiles(files, nil))
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	orange := color.RGBA{0xEF, 0x70, 0x2A, 255}
	teal := color.RGBA{0x16, 0x78, 0x94, 255}
	first, second := res.Video.Scenes[0].World.Objects, res.Video.Scenes[1].World.Objects
	orangeSize, tealSize := 1+2*8, 1+2*3
	if len(first) != orangeSize+tealSize || len(second) != len(first) {
		t.Fatalf("object counts %d / %d, want one hull plus two sets of each configured bolt count", len(first), len(second))
	}
	check := func(group []scene3d.Object, hullColor color.RGBA) {
		t.Helper()
		if group[0].Color != hullColor {
			t.Fatalf("got hull color %v, want %v", group[0].Color, hullColor)
		}
		for _, bolt := range group[1:] {
			if bolt.Mesh != scene3d.Primitive("cylinder") {
				t.Fatal("expected a bolt in the porthole assembly")
			}
		}
	}
	check(first[:orangeSize], orange)
	check(first[orangeSize:], teal)
	check(second[:tealSize], teal)
	check(second[tealSize:], orange)
	if first[0].Mesh != second[tealSize].Mesh || first[orangeSize].Mesh != second[0].Mesh {
		t.Fatal("explicit defaults, aliases and forwarded props should reuse equivalent compiled lofts across worlds")
	}
}

func TestPartPropsLeaveInlineGeometryVerbatim(t *testing.T) {
	// The literal buffer filename deliberately matches the name of a declared
	// prop. Only the enclosing Reel color token should be interpolated.
	model := `{"asset":{"version":"2.0"},"scene":0,"scenes":[{"nodes":[0]}],"nodes":[{"mesh":0}],
"meshes":[{"primitives":[{"attributes":{"POSITION":0}}]}],
"buffers":[{"uri":"{paint}.bin","byteLength":36}],"bufferViews":[{"buffer":0,"byteLength":36}],
"accessors":[{"bufferView":0,"componentType":5126,"count":3,"type":"VEC3"}]}`
	var positions bytes.Buffer
	if err := binary.Write(&positions, binary.LittleEndian, [9]float32{0, 0, 0, 1, 0, 0, 0, 1, 0}); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"parts/mesh.reel":   "part patch paint=#AABBCC\n  mesh color={paint}\n    " + "```gltf\n" + model + "\n    ```",
		"parts/{paint}.bin": positions.String(),
	}
	src := "import patch from \"parts/mesh.reel\"\nvideo \"literal\"\nscene s\n  world\n    use patch paint=#234567"
	res := ScriptWith(src, moduleFiles(files, nil))
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	objects := res.Video.Scenes[0].World.Objects
	if len(objects) != 1 || objects[0].Color != (color.RGBA{0x23, 0x45, 0x67, 255}) {
		t.Fatal("the raw mesh or its configured paint was lost")
	}
}

func TestPartPropsDiagnoseMisspelledCallProperty(t *testing.T) {
	src := "import port from \"port.reel\"\nvideo \"test\"\nscene s\n  world\n    use port blotCount=6"
	files := map[string]string{"port.reel": "part port boltCount=8\n  radial count={boltCount}\n    sphere"}
	res := ScriptWith(src, moduleFiles(files, nil))
	for _, d := range res.Diags {
		if d.Pos.File == "" && d.Pos.Line == 5 && strings.Contains(d.Msg, "blotCount") && strings.Contains(d.Hint, "boltCount") {
			return
		}
	}
	t.Fatalf("missing call-site error naming the unknown and accepted properties: %v", res.Diags)
}

func TestPartPropsRejectAmbiguousBindings(t *testing.T) {
	tests := []struct {
		name string
		body string
		line int
	}{
		{"placement name", "    part lamp at=0,0,0\n      sphere\n", 4},
		{"duplicate declaration", "    part lamp bulbs=2 bulbs=3\n      sphere\n", 4},
		{"duplicate override", "    part lamp bulbs=2\n      sphere\n    use lamp bulbs=3 bulbs=4\n", 6},
		{"unknown reference in child argument", "    part hull radius=1\n      loft\n        section 0 {typo} 1\n        section 1 1 1\n", 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := Script(partWorldHeader + tt.body)
			for _, d := range res.Diags {
				if d.Pos.Line == tt.line && d.Hint != "" {
					return
				}
			}
			t.Fatalf("expected binding diagnostic at line %d: %v", tt.line, res.Diags)
		})
	}
}
