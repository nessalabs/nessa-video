package scene3d

import (
	"image/color"
	"math"
	"testing"
)

func TestLocalMetalReflectionUsesSurfacePosition(t *testing.T) {
	// Travel with a polished sphere. Its normals and viewing angles stay the
	// same. Only a light with a position can move its highlight in this shot.
	w := NewWorld()
	w.Style, w.Light = Studio, Vec{-.4, 1, .65}
	w.Camera = Camera{Eye: Vec{Z: 2}, FOV: 42}
	sphere := NewObject(Primitive("sphere"))
	sphere.Color, sphere.Finish = color.RGBA{170, 180, 190, 255}, "metal"
	origin, err := NewPlacement(Vec{}, Vec{}, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	travel, err := origin.WithPoses([]PoseKey{{}, {Seconds: 1, At: Vec{X: 6}}})
	if err != nil {
		t.Fatal(err)
	}
	moving, err := travel.Apply(sphere)
	if err != nil {
		t.Fatal(err)
	}
	w.Objects, w.CameraAnchor = []Object{moving}, &moving
	r := &Renderer{TransparentBackground: true}
	for _, strength := range []float64{0, 1} {
		w.StudioFalloff = strength
		first, last := studioFrame(t, r, w, 0), studioFrame(t, r, w, 1)
		count, maxChange := 0, 0
		for i := 0; i < len(first.Pix); i += 4 {
			if first.Pix[i+3] == 0 || last.Pix[i+3] == 0 {
				continue
			}
			d := int(first.Pix[i+1]) - int(last.Pix[i+1])
			maxChange = max(maxChange, d, -d)
			if d > 12 || d < -12 {
				count++
			}
		}
		if strength == 0 && count != 0 {
			t.Fatalf("distant lighting changed at %d surface pixels on translation", count)
		}
		if strength == 1 && (count < 50 || maxChange < 25) {
			t.Fatalf("local reflection did not move across the sphere: %d changed pixels, peak change %d", count, maxChange)
		}
	}
}

func TestMetalReflectsEachStudioPanel(t *testing.T) {
	w := NewWorld()
	w.Light = Vec{-.4, 1, .65}
	v := w.view(160, 120, 0)
	s := newStudioView(v)
	rig := s.rig(v, w.Camera, 1)
	// At the subject centre the half vector between eye and lamp is the
	// mirror normal that reflects the lamp's centre toward the viewer.
	eye := rig.eye.unit()
	q := rig.invRadius / math.Sqrt(rig.eye.dot(rig.eye))
	unlit := rig
	for i := range unlit.lights {
		unlit.lights[i].radiance = Vec{}
	}
	gray := color.RGBA{135, 135, 135, 255}
	for i, light := range rig.lights {
		one := unlit
		one.lights[i].radiance = light.radiance
		n := eye.add(light.at.unit()).unit()
		lit, dark := one.metal(gray, n, eye, q), unlit.metal(gray, n, eye, q)
		if int(lit.G)-int(dark.G) < 20 {
			t.Errorf("studio light %d gave a weak on-axis reflection: %v with light, %v without", i, lit, dark)
		}
	}
}
