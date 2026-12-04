package resolve

import (
	"image/color"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestNamedMaterialsFollowImportsAndPartVariants(t *testing.T) {
	src := `import plate from "./kit/plate.reel"
import { walnut as cabinet, fastener } from "./palette.reel"
video "Music box"
scene assembly
  world
    use plate
    use plate coating=bolt
    use plate coating=veneer
    box material=cabinet color=#113355
    sphere material=fastener`
	files := map[string]string{
		"kit/plate.reel": `import { walnut as veneer, fastener as bolt } from "../palette.reel"
part plate coating=veneer
  mesh file=plate.obj material={coating}`,
		"kit/plate.obj": "v 0 0 0\nv 1 0 0\nv 0 1 0\nf 1 2 3",
	}
	brass, teal, blue := color.RGBA{0x80, 0x52, 0x39, 255}, color.RGBA{0x25, 0x71, 0x70, 255}, color.RGBA{0x11, 0x33, 0x55, 255}
	for _, tc := range []struct {
		cabinet string
		tint    color.RGBA
	}{{"#805239", brass}, {"#257170", teal}} {
		files["palette.reel"] = "material walnut finish=wood color=" + tc.cabinet + "\nmaterial fastener finish=metal color=#805239"
		calls := map[string]int{}
		res := ScriptWith(src, moduleFiles(files, calls))
		if res.Diags.HasErrors() {
			t.Fatal(res.Diags)
		}
		o := res.Video.Scenes[0].World.Objects
		if len(o) != 5 {
			t.Fatalf("got %d objects, want 5", len(o))
		}
		assertMaterial(t, o[0], "walnut", "wood", tc.tint)
		assertMaterial(t, o[1], "fastener", "metal", brass)
		assertMaterial(t, o[2], "walnut", "wood", tc.tint)
		assertMaterial(t, o[3], "walnut", "wood", blue)
		assertMaterial(t, o[4], "fastener", "metal", brass)
		if calls["palette.reel"] != 1 || calls["kit/plate.obj"] != 1 || o[0].Mesh != o[1].Mesh || o[0].Mesh != o[2].Mesh {
			t.Fatal("a material override should reuse the shared palette and geometry")
		}
	}
}

func assertMaterial(t *testing.T, o scene3d.Object, name, finish string, tint color.RGBA) {
	t.Helper()
	if o.MaterialName != name || o.Finish != finish || o.Color != tint {
		t.Fatalf("surface = %q %q %v, want %q %q %v", o.MaterialName, o.Finish, o.Color, name, finish, tint)
	}
}

func TestMaterialOnProceduralGeometry(t *testing.T) {
	src := `material casing color=#257170 finish=wood
material lining color=#AB1234
video "Surfaces"
scene cutaway
  world
    loft material=casing
      section -1 1 .5
      section 1 1 .5
      paint z=-.4,.4 color=#123456
    lathe material=lining
      point .5 0
      point .5 1
    path pipe
      point 0 0 0
      point 1 0 0
    tube path=pipe material=casing color=#123456
    pendulum material=casing
    mesh material=lining
      FENCEobj
        v 0 0 0
        v 1 0 0
        v 0 1 0
        f 1 2 3
      FENCE`
	res := Script(strings.ReplaceAll(src, "FENCE", "```"))
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	o := res.Video.Scenes[0].World.Objects
	if len(o) != 7 {
		t.Fatalf("got %d objects, want 7", len(o))
	}
	teal, red, blue := color.RGBA{0x25, 0x71, 0x70, 255}, color.RGBA{0xAB, 0x12, 0x34, 255}, color.RGBA{0x12, 0x34, 0x56, 255}
	assertMaterial(t, o[0], "casing", "wood", teal)
	assertMaterial(t, o[1], "casing", "wood", blue)
	assertMaterial(t, o[2], "lining", "", red)
	assertMaterial(t, o[3], "casing", "wood", blue)
	if o[4].MaterialName != "" || o[4].Finish != "" {
		t.Fatal("the pendulum rod inherited the bob's material")
	}
	assertMaterial(t, o[5], "casing", "wood", teal)
	assertMaterial(t, o[6], "lining", "", red)
}

func TestBrushedMetalFinishOnLathe(t *testing.T) {
	const src = `material brass finish=brushed-metal color=#D4A653
video "Machined brass"
scene drum
  world style=studio
    lathe material=brass
      point .4 -.8
      point .4 .8`
	res := Script(src)
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	w := res.Video.Scenes[0].World
	assertMaterial(t, w.Objects[0], "brass", "brushed-metal", color.RGBA{212, 166, 83, 255})
	film, err := w.Film("drum", 160, 120, 24, []float64{0})
	if err != nil || len(film.Objects) != 1 || film.Objects[0].Finish != "brushed-metal" {
		t.Fatalf("brushed-metal did not reach the offline renderer: %v", err)
	}
}

func TestNamedMaterialDiagnostics(t *testing.T) {
	const header = "video \"t\"\nscene s\n  world\n"
	for _, tc := range []struct {
		code, message string
	}{
		{"material oak finish=wood\n" + header, "needs a color"},
		{"material oak color=bad\n" + header, "invalid color="},
		{"material oak color=#112233 finish=liquid\n" + header, "invalid finish="},
		{"material oak color=#112233 metallic=1\n" + header, "unknown material property"},
		{"material oak color=#112233 color=#334455\n" + header, "duplicate material property"},
		{"material oak color=#112233\n  box\n" + header, "unexpected child of material"},
		{"material 5oak color=#112233\n" + header, "single unquoted name"},
		{"material oak color=#112233\npart oak\n  box\n" + header, "defined twice"},
		{header + "    box material=oak", "unknown material"},
	} {
		t.Run(tc.message, func(t *testing.T) {
			res := Script(tc.code)
			for _, d := range res.Diags {
				if strings.Contains(d.Msg, tc.message) {
					return
				}
			}
			t.Fatalf("missing %q: %v", tc.message, res.Diags)
		})
	}
}

func TestMaterialPropLooksUpInDeclaringFile(t *testing.T) {
	src := `import panel from "./kit.reel"
material private color=#123456
video "Scope"
scene assembly
  world
    use panel coating=private`
	files := map[string]string{"kit.reel": `material neutral color=#223344
part panel coating=neutral
  box material={coating}`}
	res := ScriptWith(src, moduleFiles(files, nil))
	for _, d := range res.Diags {
		if d.Pos.File == "kit.reel" && d.Pos.Line == 3 && strings.Contains(d.Msg, "unknown material \"private\"") {
			return
		}
	}
	t.Fatalf("a calling file's private material leaked into an imported part: %v", res.Diags)
}

func TestNamedMaterialOnImportedGLTF(t *testing.T) {
	const model = `{
	  "asset":{"version":"2.0"},"scenes":[{"nodes":[0]}],"nodes":[{"mesh":0}],
	  "meshes":[{"primitives":[{"attributes":{"POSITION":0},"material":0},{"attributes":{"POSITION":0},"material":1}]}],
	  "materials":[{"pbrMetallicRoughness":{"baseColorFactor":[1,0,0,1]}},{"pbrMetallicRoughness":{"baseColorFactor":[0,0,1,1]}}],
	  "buffers":[{"byteLength":36,"uri":"data:application/octet-stream;base64,AAAAAAAAAAAAAAAAAACAPwAAAAAAAAAAAAAAAAAAgD8AAAAA"}],
	  "bufferViews":[{"buffer":0,"byteLength":36}],"accessors":[{"bufferView":0,"componentType":5126,"count":3,"type":"VEC3"}]
	}`
	const src = `material fastener finish=metal color=#805239
video "Model"
scene comparison
  world
    mesh file=two.gltf material=fastener
    mesh file=two.gltf`
	res := ScriptWith(src, moduleFiles(map[string]string{"two.gltf": model}, nil))
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	o := res.Video.Scenes[0].World.Objects
	if len(o) != 4 {
		t.Fatalf("got %d mesh partitions, want 4", len(o))
	}
	brass := color.RGBA{0x80, 0x52, 0x39, 255}
	assertMaterial(t, o[0], "fastener", "metal", brass)
	assertMaterial(t, o[1], "fastener", "metal", brass)
	assertMaterial(t, o[2], "", "", color.RGBA{R: 255, A: 255})
	assertMaterial(t, o[3], "", "", color.RGBA{B: 255, A: 255})
}

func TestMaterialAliasesRetainDistinctDeclaringFiles(t *testing.T) {
	src := `import { paint as cabinet } from "./kit/a/palette.reel"
import { paint as hardware } from "./kit/b/palette.reel"
material paint finish=metal color=#123456
video "Scopes"
scene compare
  world
    box material=cabinet
    sphere material=hardware
    cylinder material=paint`
	files := map[string]string{
		"kit/a/palette.reel": "material paint color=#805239 finish=wood",
		"kit/b/palette.reel": "material paint color=#805239 finish=metal",
	}
	res := ScriptWith(src, moduleFiles(files, nil))
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	o := res.Video.Scenes[0].World.Objects
	if len(o) != 3 {
		t.Fatalf("got %d objects, want 3", len(o))
	}
	brass := color.RGBA{0x80, 0x52, 0x39, 255}
	assertMaterial(t, o[0], "paint", "wood", brass)
	assertMaterial(t, o[1], "paint", "metal", brass)
	assertMaterial(t, o[2], "paint", "metal", color.RGBA{0x12, 0x34, 0x56, 255})
	for i, want := range []string{"kit/a/palette.reel", "kit/b/palette.reel", ""} {
		if o[i].MaterialFile != want {
			t.Errorf("object %d declared in %q, want %q", i, o[i].MaterialFile, want)
		}
	}
}

func TestAbsoluteMaterialImportsHavePortableIdentifiers(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a", "palette.reel"), filepath.Join(dir, "b", "palette.reel")
	r := resolver{opt: Options{EntryDir: dir}}
	if file := r.materialFile(a); file != "a/palette.reel" {
		t.Errorf("with entry dir: got %q, want a/palette.reel", file)
	}
	r.opt.EntryDir = ""
	fa, fb := r.materialFile(a), r.materialFile(b)
	if fa == fb || strings.Contains(fa, dir) || strings.Contains(fb, dir) || fa != r.materialFile(a) {
		t.Errorf("without entry dir: identifiers must be distinct, stable and portable: %q, %q", fa, fb)
	}
}

func TestStandardMaterialPaletteWithoutFileAccess(t *testing.T) {
	res := Script(`import { sandstone as rock, brass, oak } from "std:materials"
video "Surfaces"
scene samples
  world style=studio
    box material=rock color=#80786D
    sphere material=brass
    cylinder material=oak`)
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	objects := res.Video.Scenes[0].World.Objects
	assertMaterial(t, objects[0], "sandstone", "stone", color.RGBA{0x80, 0x78, 0x6D, 255})
	assertMaterial(t, objects[1], "brass", "brushed-metal", color.RGBA{0xD4, 0xA6, 0x53, 255})
	assertMaterial(t, objects[2], "oak", "wood", color.RGBA{0x96, 0x72, 0x4D, 255})
	if objects[0].MaterialFile != "std:materials" {
		t.Error(objects[0].MaterialFile)
	}
}
