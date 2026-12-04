package resolve

import (
	"image/color"
	"strings"
	"testing"
)

func TestLathePaintKeepsNamedFinishAndLandmarks(t *testing.T) {
	const src = `material brass finish=metal color=#BB8844
video "Turned metal"
scene s
  world
    lathe name=body sides=8 angle=0,90 material=brass
      point 1 0
      point 2 1
      point 1 2
      paint y=.3,.8 color=#267080
    landmark rim on=body vertex=4
    landmark pin on=body surface=1 triangle=5
    callout "Rim" target=rim
    callout "Pin" target=pin`
	painted := referenceWorld(t, src)
	plain := referenceWorld(t, strings.Replace(src, "      paint y=.3,.8 color=#267080\n", "", 1))
	if len(painted.Callouts) != 2 || len(painted.Objects) != 2 || len(plain.Objects) != 1 {
		t.Fatal("missing surfaces or landmarks")
	}
	for i, c := range painted.Callouts {
		if c.Anchor.At != plain.Callouts[i].Anchor.At {
			t.Fatalf("%s landmark moved", c.Text)
		}
	}
	film, err := painted.Film("paint", 256, 144, 24, []float64{0})
	if err != nil {
		t.Fatal(err)
	}
	if film.Objects[0].Path != film.Objects[1].Path {
		t.Fatal("paint changed the component path used by picking and inspection")
	}
	tints := map[color.RGBA]bool{}
	for _, o := range painted.Objects {
		if o.Finish != "metal" || o.MaterialName != "brass" {
			t.Fatalf("lost named finish on painted shape")
		}
		tints[o.Color] = true
	}
	if !tints[color.RGBA{0x26, 0x70, 0x80, 255}] || !tints[color.RGBA{0xBB, 0x88, 0x44, 255}] {
		t.Fatalf("unexpected tints: %v", tints)
	}
	for _, row := range []string{"paint y=2,1 color=#BB8844", "paint y=0,1", "paint z=0,1 color=#ffffff", "paint y=0,1 material=brass"} {
		bad := Script(strings.Replace(src, "paint y=.3,.8 color=#267080", row, 1))
		if !bad.Diags.HasErrors() {
			t.Errorf("accepted %q", row)
		}
	}
}
