package scene3d

import (
	"bytes"
	"image"
	"strings"
	"testing"
)

func TestExplicitOpenPBRBackendGuard(t *testing.T) {
	w := NewWorld()
	o := NewObject(Primitive("box"))
	w.Objects = []Object{o, o}
	m := DefaultMaterial()
	m.Metallic, m.Roughness = 0, .3
	w.Objects[1].Material = m
	var out bytes.Buffer
	frame := image.NewRGBA(image.Rect(0, 0, 32, 32))
	r := new(Renderer)
	for _, check := range []func() error{
		func() error { return r.Draw(frame, w, 0) },
		func() error { return w.ExportGLB(&out, 0) },
		func() error { return w.ExportInstances(&out, 0) },
	} {
		m.OpenPBR = false
		if err := check(); err != nil {
			t.Fatal(err)
		}
		m.OpenPBR = true
		out.Reset()
		if err := check(); err == nil || !strings.Contains(err.Error(), "OpenPBR on object 1") || out.Len() != 0 {
			t.Fatalf("expected explicit profile rejection before export, got %v and %d bytes", err, out.Len())
		}
	}
	if err := w.validate(); err != nil {
		t.Fatal(err)
	}
	for _, params := range [][3]float64{{-1, .3, 0}, {0, -1, 0}, {0, .3, 1}} {
		m.Metallic, m.Roughness, m.Emission = params[0], params[1], params[2]
		if err := w.validate(); err == nil {
			t.Errorf("accepted invalid profile %v", params)
		}
	}
}
