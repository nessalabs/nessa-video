package scene3d

import (
	"image/color"
	"math"
	"testing"
)

func TestLoftKeepsCrossSectionsCapsAndOrderedPaint(t *testing.T) {
	base := color.RGBA{R: 201, A: 255}
	keel := color.RGBA{B: 127, A: 255}
	trim := color.RGBA{G: 219, A: 255}
	sections := []LoftSection{{-1, 1, .5}, {0, 2, 1}, {1, 1, .5}}
	paints := []LoftPaint{
		{Axis: "z", From: -3, To: -2, Color: trim}, // Fully outside the model.
		{Axis: "angle", From: 20, To: 160, Color: keel},
		{Axis: "z", From: -.25, To: .25, Color: trim},
	}
	parts, err := NewLoft(sections, 4, base, paints)
	if err != nil || len(parts) != 3 {
		t.Fatalf("parts = %d, error = %v", len(parts), err)
	}
	var sideTriangles, capTriangles int
	for _, p := range parts {
		for _, face := range p.Mesh.faces {
			a, b, c := p.Mesh.vertices[face[0]], p.Mesh.vertices[face[1]], p.Mesh.vertices[face[2]]
			triangleNormal := b.Position.sub(a.Position).cross(c.Position.sub(a.Position))
			if triangleNormal.dot(a.Normal) <= 0 {
				t.Fatalf("inward winding on face at %+v", a)
			}
			if a.Position.Z == b.Position.Z && b.Position.Z == c.Position.Z {
				capTriangles++
				if p.Color != base || math.Abs(a.Normal.Z) != 1 {
					t.Fatalf("expected flat base-color cap, got %+v in %v", a, p.Color)
				}
				continue
			}
			mid := a.Position.add(b.Position).add(c.Position).mul(1. / 3)
			rx := 2 - math.Abs(mid.Z)
			angle := math.Atan2(mid.Y/(rx*.5), mid.X/rx) / radians
			if angle < 0 {
				angle += 360
			}
			want := base
			if angle > 20 && angle < 160 {
				want = keel
			}
			if math.Abs(mid.Z) < .25 {
				want = trim
			}
			if want != p.Color {
				t.Fatalf("face at z=%g angle=%g got %v want %v", mid.Z, angle, p.Color, want)
			}
			for _, v := range []Vertex{a, b, c} {
				rx := 2 - math.Abs(v.Position.Z)
				c, s := v.Position.X/rx, v.Position.Y/(rx*.5)
				if math.Abs(c*c+s*s-1) > 1e-10 || math.Abs(v.Normal.dot(v.Normal)-1) > 1e-10 {
					t.Fatalf("invalid ellipse or normal on %+v", v)
				}
				if v.Position.Z == 0 && v.Normal.Z != 0 {
					t.Errorf("widest station has incorrect tangent %+v", v.Normal)
				}
			}
			sideTriangles++
		}
	}
	if sideTriangles != 2*6*4 || capTriangles != 2*(6-2) {
		t.Fatalf("got %d side triangles and %d cap triangles", sideTriangles, capTriangles)
	}
}

func TestLoftRejectsInvalidOrOversizedSurfaces(t *testing.T) {
	valid := []LoftSection{{0, 1, 1}, {1, 1, 1}}
	for _, tc := range []struct {
		sections []LoftSection
		sides    int
		paints   []LoftPaint
	}{
		{nil, 8, nil}, {valid, 2, nil}, {valid, 1 << 30, nil},
		{[]LoftSection{{1, 1, 1}, {1, 1, 1}}, 4, nil},
		{[]LoftSection{{0, 1, 1}, {1, 0, 1}}, 4, nil},
		{valid, 4, []LoftPaint{{Axis: "angle", From: 1, To: 361}}},
		{valid, 4, []LoftPaint{{Axis: "x", From: 1, To: 2}}},
		{valid, 4, []LoftPaint{{Axis: "z", From: 2, To: 1}}},
		{valid, 4, []LoftPaint{{Axis: "z", From: 0, To: math.Inf(1)}}},
	} {
		if _, err := NewLoft(tc.sections, tc.sides, color.RGBA{}, tc.paints); err == nil {
			t.Errorf("accepted %#v", tc)
		}
	}
}
