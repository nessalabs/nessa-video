package resolve

import (
	"image/color"
	"strings"
	"testing"

	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/diag"
)

func TestVariablesRespectModuleScopeAndPropForwarding(t *testing.T) {
	src := `import { sub as left } from "./orange.reel"
import { sub as right } from "./blue.reel"
let title = "Compare ${model}"
let count = 5
let paint = #FFFFFF
let resolution = 320x180
video "${title}"
  size ${resolution} fps 24
scene compare
  world
    use left
    use right boltCount=${count}
    sphere color=${paint}
  label #caption "${model} takes ${count} bolts"
let model = "Nereid 07"`
	module := `let count = 2
part sub hullColor=${paint} boltCount=${count}
  use lamp paint={hullColor} count={boltCount}
part lamp paint=#000000 count=1
  radial count={count}
    sphere color={paint}
let paint = `
	files := map[string]string{"orange.reel": module + "#EF702A", "blue.reel": module + "#167894"}
	res := ScriptWith(src, moduleFiles(files, nil))
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	scene := res.Video.Scenes[0]
	if res.Video.Width != 320 || res.Video.Height != 180 || res.Video.FPS != 24 {
		t.Fatalf("video arguments resolved to %dx%d at %d fps", res.Video.Width, res.Video.Height, res.Video.FPS)
	}
	caption := c.Select(scene.Root, mustSel(t, "#caption"))
	if res.Video.Title != "Compare Nereid 07" || len(caption) != 1 || caption[0].Text != "Nereid 07 takes 5 bolts" {
		t.Fatalf("interpolated title or caption incorrect: %q, %+v", res.Video.Title, caption)
	}
	objects := scene.World.Objects
	if len(objects) != 2+5+1 {
		t.Fatalf("module and entry counts expanded to %d objects", len(objects))
	}
	for i, o := range objects {
		want := color.RGBA{0x16, 0x78, 0x94, 255}
		if i < 2 {
			want = color.RGBA{0xEF, 0x70, 0x2A, 255}
		}
		if i == len(objects)-1 {
			want = color.RGBA{255, 255, 255, 255}
		}
		if o.Color != want {
			t.Fatalf("object %d used %v, want %v", i, o.Color, want)
		}
	}
}

func TestVariablesLeaveRawSourceAndGeometryLiteral(t *testing.T) {
	src := `let setting = "override"
video "Raw input"
scene s
  code #sample
    show("${setting}", "${unknown}")
  world
    mesh
` + "      ```obj\n" + `        # ${unknown}
        v 0 0 0
        v 1 0 0
        v 0 1 0
        f 1 2 3
` + "      ```\n"
	res := Script(src)
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	scene := res.Video.Scenes[0]
	line := c.Select(scene.Root, mustSel(t, "#sample"))[0].Code.Lines[0].Text
	if line != `show("${setting}", "${unknown}")` || len(scene.World.Objects) != 1 {
		t.Fatalf("raw code or geometry changed: %q", line)
	}
}

func TestVariablesDiagnoseInvalidBindings(t *testing.T) {
	tests := []struct{ name, src, needle string }{
		{"unknown", "video \"${absent}\"\nscene s", "absent"},
		{"cycle", "let first = ${second}\nlet second = ${first}\nvideo \"${first}\"\nscene s", "cycl"},
		{"duplicate", "let tint = red\nlet tint = blue\nvideo \"${tint}\"\nscene s", "tint"},
		{"nested", "video \"test\"\nscene s\n  let tint = red", "let"},
		{"import after variable", "let color = red\nimport light from \"parts.reel\"\nvideo \"test\"\nscene s", "import"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := ScriptWith(tc.src, moduleFiles(map[string]string{"parts.reel": "part light\n  box"}, nil))
			for _, d := range res.Diags {
				if d.Severity == diag.Error && d.Hint != "" && strings.Contains(strings.ToLower(d.Msg), tc.needle) {
					return
				}
			}
			t.Fatalf("missing %s error: %v", tc.needle, res.Diags)
		})
	}
}
