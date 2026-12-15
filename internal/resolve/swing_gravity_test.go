package resolve

import (
	"bytes"
	"testing"
)

func TestSwingInheritedGravity(t *testing.T) {
	r := Script(`part rider
  motion swing
    box
video "Swing"
scene earth
  world
    use rider
scene moon
  world gravity=1.62
    use rider
scene zero
  world gravity=0
    use rider
scene override
  world gravity=0
    motion swing gravity=1.62
      box
`)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	sample := func(scene int, time float64) []byte {
		var b bytes.Buffer
		if err := r.Video.Scenes[scene].World.ExportInstances(&b, time); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	if bytes.Equal(sample(0, .55), sample(1, .55)) {
		t.Fatal("cached part ignored scene gravity")
	}
	if !bytes.Equal(sample(2, 0), sample(2, 2)) {
		t.Fatal("rider moved in zero gravity")
	}
	if !bytes.Equal(sample(1, .55), sample(3, .55)) {
		t.Fatal("explicit gravity did not override inherited zero")
	}
}
