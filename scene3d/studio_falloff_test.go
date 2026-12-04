package scene3d

import (
	"image"
	"image/color"
	"testing"
)

func TestStudioFalloffOnWhiteTableDuringCameraMove(t *testing.T) {
	w := NewWorld()
	w.Style, w.Light = Studio, Vec{Y: 1}
	w.Camera = Camera{Eye: Vec{1, 4, 8}, FOV: 52, Orbit: 45}
	anchor := NewObject(nil)
	origin, _ := NewPlacement(Vec{}, Vec{}, 1, "")
	track, err := origin.WithPoses([]PoseKey{{}, {Seconds: .5, At: Vec{Z: 3}}})
	if err != nil {
		t.Fatal(err)
	}
	anchor, err = track.Apply(anchor)
	if err != nil {
		t.Fatal(err)
	}
	w.CameraAnchor = &anchor
	floor := NewObject(Primitive("plane"))
	floor.Scale, floor.Color = Vec{100, 1, 100}, color.RGBA{255, 255, 255, 255}
	w.Objects = []Object{floor}
	r := Renderer{EnablePicking: true}
	const width, height = 480, 320
	tableRed := func(t0 float64) (int, int) {
		t.Helper()
		img := image.NewRGBA(image.Rect(0, 0, width, height))
		if err := r.Draw(img, w, t0); err != nil {
			t.Fatal(err)
		}
		v := w.view(width, height, t0)
		sample := func(p Vec) int {
			t.Helper()
			pt := v.project(cameraVertex{p: v.cameraPoint(p)})
			x, y := int(pt.x), int(pt.y)
			if idx, ok := r.ObjectAt(x, y); !ok || idx != 0 {
				t.Fatalf("table point %v invisible at %.2fs", p, t0)
			}
			return int(img.RGBAAt(x, y).R)
		}
		return sample(Vec{X: 1, Z: -5}), sample(Vec{X: -6, Z: -36})
	}
	near, far := tableRed(0)
	if near != 255 || far != near {
		t.Fatalf("unlit control not uniformly white: near %d, far %d", near, far)
	}
	w.StudioFalloff = 1
	near, far = tableRed(0)
	if far+50 >= near {
		t.Fatalf("white tabletop lost its falloff: near %d, far %d", near, far)
	}
	w.Objects[0].Color = color.RGBA{125, 125, 125, 255}
	near, far = tableRed(0)
	orbitNear, orbitFar := tableRed(.5)
	t.Logf("world points near %d→%d, far %d→%d", near, orbitNear, far, orbitFar)
	// Reproject the same tabletop points as the camera tracks forward and orbits. A
	// small difference is expected because raster samples lie at pixel centers.
	if max(near-orbitNear, orbitNear-near) > 4 || max(far-orbitFar, orbitFar-far) > 4 {
		t.Fatalf("camera moved the light: near %d→%d, far %d→%d", near, orbitNear, far, orbitFar)
	}
}
