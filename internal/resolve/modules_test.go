package resolve

import (
	"fmt"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/internal/diag"
)

func moduleFiles(files map[string]string, calls map[string]int) Options {
	return Options{ReadFile: func(path string) ([]byte, error) {
		if calls != nil {
			calls[path]++
		}
		if src, ok := files[path]; ok {
			return []byte(src), nil
		}
		return nil, fmt.Errorf("no such file %q", path)
	}}
}

func TestModulePartsKeepTheirDeclarationsAndAssetDirectories(t *testing.T) {
	src := `# Imports can be separated by comments and blank lines.
import cabin from "./a/cabin.reel"

# Both modules use their own helper.
import port from "./b/port.reel"
video "voyage"
scene orbit
  world
    use boat
    use cabin
    use port
part boat
  use cabin`
	files := map[string]string{
		"a/cabin.reel":     "import {lens as glass} from \"../shared/lens.reel\"\npart cabin\n  use helper\n  use glass\npart helper\n  mesh file=piece.obj",
		"b/port.reel":      "import lens from \"../shared/./lens.reel\"\npart port\n  use helper\n  use lens\npart helper\n  mesh file=piece.obj",
		"shared/lens.reel": "part lens\n  sphere color=#ABCDEF",
		"a/piece.obj":      "v 0 0 0\nv 1 0 0\nv 0 1 0\nf 1 2 3",
		"b/piece.obj":      "v 0 0 0\nv 2 0 0\nv 0 2 0\nf 1 2 3",
	}
	calls := map[string]int{}
	res := ScriptWith(src, moduleFiles(files, calls))
	if res.Diags.HasErrors() {
		t.Fatal(res.Diags)
	}
	objects := res.Video.Scenes[0].World.Objects
	if len(objects) != 6 || objects[0].Mesh != objects[2].Mesh || objects[0].Mesh == objects[4].Mesh || objects[1].Color.R != 0xAB {
		t.Fatalf("expected a reused cabin mesh, separate port mesh and painted lenses, got %v objects", len(objects))
	}
	for path := range files {
		if calls[path] != 1 {
			t.Errorf("%s read %d times", path, calls[path])
		}
	}
}

func TestModuleNamed2DComponentsAndSequences(t *testing.T) {
	src := `import { statuschip as readoutChip, pause as waitBriefly } from "./ui/elements.reel"
video "lesson"
define helper
  label "entry helper"
scene demo
  readoutChip #one
  waitBriefly`
	files := map[string]string{
		"ui/elements.reel": `define statuschip
  helper
define helper
  code file=statuschip.go
sequence pause
  wait 1s`,
		"ui/statuschip.go": "package instruments",
	}
	r := ScriptWith(src, moduleFiles(files, nil))
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	s := r.Video.Scenes[0]
	el := s.Root.Children[0].Children[0].Children[0]
	if el.Code == nil || el.Kind() != "code" || len(s.Steps) != 1 || s.Steps[0].Verb != "wait" {
		t.Fatalf("component or sequence expanded incorrectly, got %s and %v", el.Kind(), s.Steps)
	}
}

func TestModuleDiagnostics(t *testing.T) {
	cases := []struct {
		name, imports, scene string
		files                map[string]string
		message, file        string
		line                 int
	}{
		{"reader", "import x from \"m.reel\"", "world", nil, "cannot be read here", "", 1},
		{"malformed", "import \"m.reel\"", "world", nil, "invalid component import", "", 1},
		{"missingExport", "import x from \"m.reel\"", "world", map[string]string{"m.reel": "part y\n  box"}, "does not declare", "", 1},
		{"missingFile", "import x from \"m.reel\"", "world", map[string]string{}, "cannot read module", "", 1},
		{"cycle", "import x from \"a.reel\"", "world", map[string]string{"a.reel": "import y from \"dir/b.reel\"\npart x\n  use y", "dir/b.reel": "import x from \"../a.reel\"\npart y\n  use x"}, "import cycle", "dir/b.reel", 1},
		{"noModuleSideEffects", "import x from \"m.reel\"", "world", map[string]string{"m.reel": "part x\n  box\nscene side"}, "unexpected \"scene\"", "m.reel", 3},
		{"duplicate", "import x from \"m.reel\"\npart x\n  sphere", "world", map[string]string{"m.reel": "part x\n  box"}, "defined twice", "", 2},
		{"lexical", "import x from \"m.reel\"\npart helper\n  sphere", "world\n    use x", map[string]string{"m.reel": "part x\n  use helper"}, "unknown part", "m.reel", 2},
		{"private", "import x from \"m.reel\"", "world\n    use y", map[string]string{"m.reel": "part x\n  box\npart y\n  sphere"}, "unknown part", "", 5},
		{"badImportBody", "import x from \"m.reel\"", "world\n    use x", map[string]string{"m.reel": "part x\n  box scale=bad"}, "invalid scale", "m.reel", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var opt Options
			if tc.files != nil {
				opt = moduleFiles(tc.files, nil)
			}
			res := ScriptWith(tc.imports+"\nvideo \"t\"\nscene s\n  "+tc.scene, opt)
			for _, d := range res.Diags {
				if d.Severity == diag.Error && strings.Contains(d.Msg, tc.message) && d.Pos.File == tc.file && d.Pos.Line == tc.line {
					return
				}
			}
			t.Fatalf("missing %q at %s:%d: %v", tc.message, tc.file, tc.line, res.Diags)
		})
	}
}

func TestModuleImportListValidation(t *testing.T) {
	files := moduleFiles(map[string]string{"parts.reel": "part lamp\n  sphere\npart lens\n  box"}, nil)
	for _, list := range []string{"{}", "{lamp,}", "{,lamp}", "{lamp lens}", "{lamp as}", "{lamp as x y}", "{lamp} x", "{lamp,,lens}", "{lamp as lens,lens}", "{lamp, missing}"} {
		t.Run(list, func(t *testing.T) {
			result := ScriptWith("import "+list+" from \"parts.reel\"\nvideo \"v\"\nscene s\n  world", files)
			if !result.Diags.HasErrors() {
				t.Fatalf("accepted invalid or conflicting import list %q", list)
			}
		})
	}
}

func TestLateImportPointsToDeclaringFile(t *testing.T) {
	const afterVideo = "video \"voyage\"\nimport bolt from \"late.reel\"\nscene s\n  world"
	const afterVariable = "let bolts = 6\nimport bolt from \"late.reel\"\nvideo \"voyage\"\nscene s\n  world"
	const afterPart = "part hull\n  sphere\nimport bolt from \"late.reel\""
	for _, tc := range []struct {
		name, src, file string
		line            int
	}{
		{"entry", afterVideo, "", 2},
		{"entryVariable", afterVariable, "", 2},
		{"module", "import hull from \"hull.reel\"\nvideo \"voyage\"\nscene s\n  world\n    use hull", "hull.reel", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := map[string]int{}
			r := ScriptWith(tc.src, moduleFiles(map[string]string{"hull.reel": afterPart, "late.reel": "part bolt\n  box"}, calls))
			if calls["late.reel"] != 0 {
				t.Fatal("read a module for a misplaced import")
			}
			for _, d := range r.Diags {
				if d.Severity == diag.Error && d.Pos.File == tc.file && d.Pos.Line == tc.line && strings.Contains(d.Msg, "imports must precede") {
					return
				}
			}
			t.Fatalf("missing misplaced-import diagnostic at %s:%d: %v", tc.file, tc.line, r.Diags)
		})
	}
}

func TestEmbeddedStandardComponentsComposeInImportedFiles(t *testing.T) {
	src := `import gauge from "./components/gauge.reel"
video "dial"
scene s
  world
    use gauge as=unit
    camera follow=unit.needle.tip eye=0,0,4`
	calls := map[string]int{}
	r := ScriptWith(src, moduleFiles(map[string]string{"components/gauge.reel": `import pointer from "std:instruments"
part gauge
  landmark mount at=.5,.1,0
  use pointer as=needle snap=mount pin=hole scale=2
    pose 0s rotate=0,0,-30
    pose 2s rotate=0,0,70`}, calls))
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	if len(calls) != 1 || calls["components/gauge.reel"] != 1 || len(r.Video.Scenes[0].World.Objects) != 3 || r.Video.Scenes[0].World.CameraAnchor == nil {
		t.Fatalf("standard import, named pin or nested camera target failed: %v", calls)
	}
	bad := Script("import typo from \"std:missing\"\nvideo \"t\"\nscene one")
	if !bad.Diags.HasErrors() {
		t.Fatal("unknown standard module accepted")
	}
}
