package resolve

import (
	"strings"
	"testing"
)

func TestSweepResolvesPathAndSurfaceReferencesInParameterizedPart(t *testing.T) {
	const src = `video "Sweep"
part channel size=.24
  landmark top on=skin bounds=.5,1,.5
  sweep name=skin path=rail up=0,1,0 color=#557799
    outline -1,-.2 1,-.2 1,.2 -1,.2 scale={size},1
    hole circle radius=.05
  path rail
    point 0 0 0
    point 0 0 1
    point 1 0 2
scene test 1s
  world
    use channel as=rail size=.36
`
	r := Script(src)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	w := r.Video.Scenes[0].World
	if len(w.Objects) != 1 || w.Objects[0].Color.R != 0x55 {
		t.Fatal("expected one painted draw object")
	}
	if _, err := w.LookupAnchor("rail.top"); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ from, to, want string }{
		{"path=rail", "path=missing", "path="},
		{"up=0,1,0", "up=0,0,0", "nonzero"},
		{"up=0,1,0", "up=0,0,1", "parallel"},
		{"radius=.05", "at=10,0 radius=.05", "inside"},
	} {
		bad := Script(strings.Replace(src, tt.from, tt.to, 1))
		found := false
		for _, d := range bad.Diags {
			if strings.Contains(d.Error(), tt.want) {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing %s in %v", tt.want, bad.Diags)
		}
	}
}
