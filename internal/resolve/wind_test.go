package resolve

import (
	"bytes"
	"github.com/nessalabs/nessa-video/scene3d"
	"testing"
)

func TestWindInheritance(t *testing.T) {
	r := Script("part banner\n  motion flutter\n    asset signal-flag\nvideo \"Wind\"\nscene calm\n  world wind=0\n    use banner\nscene breeze\n  world wind=8\n    use banner\nscene local\n  world wind=8\n    motion flutter wind=0\n      asset signal-flag\n")
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	calm, breeze, local := r.Video.Scenes[0].World, r.Video.Scenes[1].World, r.Video.Scenes[2].World
	sample := func(w *scene3d.World, time float64) []byte {
		var b bytes.Buffer
		if err := w.ExportGLB(&b, time); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	if calm.Wind != 0 || breeze.Wind != 8 || bytes.Equal(sample(breeze, 0), sample(breeze, .21)) {
		t.Fatal("wind inheritance failed")
	}
	for _, w := range []*scene3d.World{calm, local} {
		if !bytes.Equal(sample(w, 0), sample(w, .21)) {
			t.Fatal("calm flag moved")
		}
	}
}
