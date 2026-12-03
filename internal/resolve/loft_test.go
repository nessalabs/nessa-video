package resolve

import (
	"image/color"
	"testing"
)

func TestScriptLoftPreservesPaintAndInstanceTransform(t *testing.T) {
	result := Script("video \"loft\"\nscene s\n  world\n    loft at=1,2,3 spin=0,30,0 sides=8 color=#123456\n      section -1 1 .5\n      section 1 1 .5\n      paint z=-.4,.4 color=#456789\n")
	if len(result.Diags) > 0 {
		t.Fatal(result.Diags)
	}
	objects := result.Video.Scenes[0].World.Objects
	if len(objects) != 2 {
		t.Fatalf("got %d materials", len(objects))
	}
	if objects[0].Color != (color.RGBA{0x12, 0x34, 0x56, 255}) || objects[1].Color != (color.RGBA{0x45, 0x67, 0x89, 255}) {
		t.Fatalf("colors = %v, %v", objects[0].Color, objects[1].Color)
	}
	for _, o := range objects {
		if o.At.X != 1 || o.At.Y != 2 || o.At.Z != 3 || o.Spin.Y != 30 {
			t.Fatalf("lost transform: %+v", o)
		}
	}
}

func TestScriptLoftDiagnosesBadRows(t *testing.T) {
	for _, tc := range []struct {
		row  string
		line int
	}{
		{"section 0 1", 6}, {"section 0 1 .5", 6}, {"section 1 -2 .5", 6}, {"section 1 NaN .5", 6},
		{"paint z=1,-1 color=#123456", 6}, {"paint angle=0,361 color=#123456", 6}, {"paint z=-1,1", 6},
		{"paint z=-1,1 angle=0,360 color=#123456", 6}, {"sideways 3", 6}, {"section 1 2 3\n        extra 2", 6},
	} {
		res := Script("video \"x\"\nscene s\n  world\n    loft\n      section 0 1 1\n      " + tc.row + "\n")
		if len(res.Diags) == 0 || res.Diags[0].Pos.Line != tc.line {
			t.Errorf("row %q: %v", tc.row, res.Diags)
		}
	}
}
