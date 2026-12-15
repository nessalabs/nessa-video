package scene3d

import (
	"bytes"
	"image/color"
	"testing"
)

func TestGLBPaletteRoundTrip(t *testing.T) {
	w := NewWorld()
	for i, c := range []color.RGBA{{3, 58, 255, 255}, {228, 90, 5, 255}} {
		o := NewObject(Primitive("box"))
		o.At.X = float64(i) * 2
		o.Color = c
		w.Objects = append(w.Objects, o)
	}
	var buf bytes.Buffer
	if err := w.ExportGLB(&buf, 0); err != nil {
		t.Fatal(err)
	}
	p, err := ReadGLTF(&buf, nil)
	if err != nil || len(p) != 2 {
		t.Fatal(len(p), err)
	}
	for i, m := range p {
		if m.Color != w.Objects[i].Color || len(m.Mesh.faces) != 12 {
			t.Fatalf("lost colour or faces: %+v", m)
		}
	}
}
