package resolve

import (
	"os"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestWorldExpressionsAndScopedConstruction(t *testing.T) {
	r := Script(partWorldHeader + `    material oak color=#9D6124 roughness=1/2 surface=timber
    part rack span:number=4 count:int=2 paint:color=#ffaa44
      box id=base scale={span},1,2 material=oak
      repeat count={count}
        box id=peg on=base offset=({index}-.5)*{span}/2,0,0 scale=.5,{i},.5 color={paint}
    anchor origin at=2,0,0
    use rack id=stand attach=origin span=1+3
    box id=cap on=stand clearance=1/4 scale=2,.5,2
    box under=stand
    box attach=stand.right
    box align=stand.top
`)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	o := r.Video.Scenes[0].World.Objects
	if len(o) != 7 || o[0].Material.Roughness != .5 || o[0].Surface != scene3d.SurfaceTimber || o[0].Color.R != 0x9D {
		t.Fatalf("material or repeat lost: %v", o)
	}
	for i, want := range []scene3d.Vec{{X: 0, Y: -1.5, Z: -1}, {X: .75, Y: -.5, Z: -.25}, {X: 2.75, Y: -.5, Z: -.25}, {X: 1, Y: 1.75, Z: -1}, {X: 1.5, Y: -2.5, Z: -.5}, {X: 4, Y: -.5, Z: -.5}, {X: 1.5, Y: .5, Z: -.5}} {
		lo, _, ok := scene3d.InitialBounds(o[i : i+1])
		if !ok || lo != want {
			t.Errorf("object %d: min %v, want %v", i, lo, want)
		}
	}
}

func TestWorldConstructionErrors(t *testing.T) {
	for _, body := range []string{
		"box scale=1/0", "box at=(1+2,1,0", "box at=0,2*1e308,0",
		"part rail steps:int=2\n      box\n    use rail steps=.5",
		"part rail tint:color=red\n      box",
		"part rail a:number=3 a:int=2\n      box",
		"repeat 1001\n      box", "repeat 1000\n      repeat 1000\n        box",
		"box id=x\n    anchor x", "box on=missing", "box id=x\n    box attach=x.typo",
		"box id=x\n    box under=x clearance=-1", "box id=x\n    sphere on=x under=x",
		"part thing\n      box id=internal\n    use thing\n    sphere on=internal",
		"box material=missing", "material oak roughness=2",
	} {
		r := Script(partWorldHeader + "    " + body + "\n")
		if !r.Diags.HasErrors() {
			t.Errorf("accepted %s", body)
		}
	}
}

func TestRepeatInsidePartPreservesTextAndScope(t *testing.T) {
	r := Script(partWorldHeader + `    part bead size:vec3=1,2,3 note:string=label
      repeat 2
        repeat 1
          box scale={size} at={index},0,0 material=brass description={note}
    use bead note="1/2"
`)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	o := r.Video.Scenes[0].World.Objects
	if len(o) != 2 || o[1].At.X != 0 || o[1].Scale.Y != 2 || o[1].Description != "1/2" || o[1].Material.Metallic != .85 {
		t.Fatal(o)
	}
}

func TestExpressionsReference(t *testing.T) {
	doc, err := os.ReadFile("../../skills/reel/references/expressions.md")
	if err != nil {
		t.Fatal(err)
	}
	_, example, found := strings.Cut(string(doc), "```reel\n")
	if !found {
		t.Fatal("missing example")
	}
	src, _, _ := strings.Cut(example, "```")
	r := Script(src)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	if count := len(r.Video.Scenes[0].World.Objects); count != 9 {
		t.Fatalf("got %d objects", count)
	}
}
