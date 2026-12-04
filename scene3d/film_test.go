package scene3d

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
)

func TestFilmExportsSharedMeshAndMatchedPoses(t *testing.T) {
	w := NewWorld()
	freeze := .26
	w.FreezeAt, w.Cadence, w.Camera.Orbit = &freeze, StopMotion, 20
	panel := NewObject(Primitive("box"))
	panel.At, panel.Scale = Vec{X: 1}, Vec{1, 2, .5}
	panel.MaterialName, panel.MaterialFile, panel.Finish = "cabinet", "palette.reel", "wood"
	panel.Color = color.RGBA{56, 109, 153, 255}
	place, err := NewPlacement(Vec{X: 3}, Vec{}, 2, "x")
	if err != nil {
		t.Fatal(err)
	}
	place, err = place.WithPoses([]PoseKey{{}, {Seconds: 1, At: Vec{Y: 1}, Rotate: Vec{Z: 90}}})
	if err != nil {
		t.Fatal(err)
	}
	moving, err := place.Apply(panel)
	if err != nil {
		t.Fatal(err)
	}
	w.Objects = []Object{panel, moving}
	w.CameraAnchor = &w.Objects[1]
	w.Layout = []LayoutNode{{Name: "case", ObjectCount: 2, Children: []LayoutNode{
		{Name: "panel", ObjectCount: 1}, {Name: "panel", ObjectCount: 1},
	}}}

	times := []float64{.01, .05, .24, .26, .52}
	f, err := w.Film("shot", 1280, 720, 24, times)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Meshes) != 1 || f.FrameCount != len(times) || len(f.Objects) != 2 || f.Background != "EFEAD3" {
		t.Fatalf("incorrect scene or mesh counts, frames=%d meshes=%d objects=%d background=%s", f.FrameCount, len(f.Meshes), len(f.Objects), f.Background)
	}
	a, b := f.Objects[0], f.Objects[1]
	if a.Mesh != b.Mesh || len(a.Poses) != 1 || len(b.Poses) != len(times) || b.Scale != [3]float64{2, 4, 1} {
		t.Fatal("instances lost sharing, static compression, or enclosing scale")
	}
	if b.Path != "3d/case-1/panel-2" || b.MaterialFile != "palette.reel" || b.MaterialName != "cabinet" || b.Finish != "wood" || b.Color != "386D99" {
		t.Fatalf("lost path or material on %s: %s/%s %s %s", b.Path, b.MaterialFile, b.MaterialName, b.Finish, b.Color)
	}
	expectedTimes := []float64{0, 0, 1.0 / 6, .25, .25}
	for i, sec := range expectedTimes {
		at, rotation := moving.pose(sec, w.Gravity)
		expected := FilmPose{filmXYZ(at), filmXYZ(rotation.x), filmXYZ(rotation.y), filmXYZ(rotation.z)}
		v := w.view(1280, 720, sec)
		if b.Poses[i] != expected || f.Camera[i].Eye != filmXYZ(v.eye) || f.Camera[i].Forward != filmXYZ(v.forward) {
			t.Fatalf("frame %d differs from native moving object or follow/orbit camera", i)
		}
	}
	if b.Poses[0][0] != [3]float64{1, 0, 0} || b.Poses[0][1] != [3]float64{-1, 0, 0} {
		t.Fatal("mirrored basis or translated origin changed")
	}
	m, src := f.Meshes[0], panel.Mesh
	for i, v := range src.vertices {
		if m.Positions[i] != filmXYZ(v.Position) || m.Normals[i] != filmXYZ(v.Normal) || m.UVs[i] != [2]float64{v.U, v.V} {
			t.Fatalf("lost vertex attributes at %d", i)
		}
	}
	face := src.faces[0]
	m.Triangles[0][0]++
	if src.faces[0] != face {
		t.Fatal("snapshot mutates source mesh")
	}
}

func TestFilmValidatesSamplesAndUnsupportedSurfaces(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(*World)
		want  string
	}{
		{"image", func(w *World) { w.Objects[0].BaseColorTexture = image.NewNRGBA(image.Rect(0, 0, 1, 1)) }, "image texture"},
		{"checker", func(w *World) { w.Objects[0].Texture = Checker }, "procedural texture"},
		{"trail", func(w *World) { w.Objects[0].Trail = .4 }, "motion trail"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := NewWorld()
			w.Objects = []Object{NewObject(Primitive("box"))}
			tc.setup(w)
			if _, err := w.Film("shot", 80, 60, 24, []float64{0}); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %s diagnostic, got %v", tc.want, err)
			}
		})
	}
	for _, times := range [][]float64{nil, {-1}, {0, math.NaN()}, {math.Inf(1)}} {
		if _, err := NewWorld().Film("shot", 32, 32, 24, times); err == nil {
			t.Errorf("accepted invalid frame times %v", times)
		}
	}
}

func TestExternalFilmCalloutsMatchNative(t *testing.T) {
	w := NewWorld()
	w.Camera.Orbit, w.Cadence = 15, StopMotion
	anchor := NewObject(Primitive("sphere"))
	anchor.At = Vec{X: .3, Y: .4}
	w.CameraAnchor = &anchor
	w.Objects = []Object{anchor}
	w.Callouts = []Callout{{Text: "Reed", Anchor: anchor, OffsetX: 95, OffsetY: -58}}
	at := .32
	if _, err := w.Film("reed", 320, 240, 24, []float64{at}); err != nil {
		t.Fatal(err)
	}

	for _, cut := range []*float64{nil, new(float64)} {
		r := &Renderer{CutX: cut}
		expect := image.NewRGBA(image.Rect(0, 0, 320, 240))
		if err := r.Draw(expect, w, at); err != nil {
			t.Fatal(err)
		}
		externalFrame := image.NewRGBA(expect.Bounds())
		geometry := *w
		geometry.Callouts = nil
		if err := r.Draw(externalFrame, &geometry, at); err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(externalFrame.Pix, expect.Pix) != (cut != nil) {
			t.Fatal("invalid test fixture; expected a visible label only on the uncut frame")
		}
		if err := r.DrawCallouts(externalFrame, w, at); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(externalFrame.Pix, expect.Pix) {
			t.Fatalf("native and composited callouts differ at %v for cut %v", at, cut)
		}
	}
}
