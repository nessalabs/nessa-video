package resolve

import (
	"bytes"
	"encoding/json"
	"math"
	"testing"
)

func TestRotorMotion(t *testing.T) {
	const head = "video \"Rig\"\nscene shot 3s\n  world\n    motion drive speed=1 duration=2\n      box at=2,0,0 inspect=fan\n      "
	r := Script(head + "rotor fan axis=z rpm=60 pivot=1,0,0\n")
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	var buf bytes.Buffer
	if err := r.Video.Scenes[0].World.ExportInstances(&buf, .25); err != nil {
		t.Fatal(err)
	}
	var shapes []struct{ T [][15]float64 }
	if err := json.Unmarshal(buf.Bytes(), &shapes); err != nil {
		t.Fatal(err)
	}
	v := shapes[0].T[0]
	if math.Abs(v[9]-1)+math.Abs(v[10]-1)+math.Abs(v[11]-.25) > 1e-6 {
		t.Fatalf("unexpected blade center %v", v)
	}
	for _, line := range []string{"rotor fan axis=y", "rotor fan axis=a rpm=40", "rotor fan axis=x rpm=NaN", "rotor fan axis=x rpm=7000", "rotor fan axis=x rpm=100 pivot=1,0", "rotor missing axis=x rpm=80", "rotor fan axis=x rpm=0\n      rotor fan axis=y rpm=20"} {
		if !Script(head + line + "\n").Diags.HasErrors() {
			t.Errorf("accepted %s", line)
		}
	}
}
func TestRotorOverride(t *testing.T) {
	r := Script("video \"Rotor\"\nscene shot 2s\n  world\n    motion fly rotor=.5\n      rotor propeller axis=z rpm=0\n      asset prop-plane\n")
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
}
