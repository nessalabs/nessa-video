//go:build darwin && cgo

package scene3d

import (
	"encoding/binary"
	"hash/crc32"
	"image"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestMetalPacketShots(t *testing.T) {
	w := NewWorld()
	w.Style = Clay
	w.Camera.Orbit = 60
	w.Cadence = StopMotion
	box := NewObject(Primitive("box"))
	box.Scale = Vec{1, 2, 4}
	box.At.X = 1
	box.Surface = SurfaceGold
	placement, err := NewPlacement(Vec{X: 5}, Vec{}, 2, "x")
	if err != nil {
		t.Fatal(err)
	}
	placed, err := placement.Apply(box)
	if err != nil {
		t.Fatal(err)
	}
	w.Objects = []Object{placed, NewObject(Primitive("plane")), box}
	p := MetalPacket{Width: 640, Height: 360, FPS: 24}
	if err := p.AddShot(w, 3); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(p.Batches, []uint32{0, 36, 0, 2, 36, 6, 2, 1}) || len(p.Vertices) != 28*8 || len(p.Instances) != 3*instanceFloats || p.Indices[36] != 24 {
		t.Fatal("incorrect mesh grouping", p.Batches)
	}
	if !slices.Equal(p.Instances[:24], []float32{
		-2, 0, 0, 3, 0, 4, 0, 0, 0, 0, 8, 0,
		-.5, 0, 0, 0, 0, .25, 0, 0, 0, 0, .125, 0,
	}) || p.Instances[27] != float32(SurfaceGold) {
		t.Fatal("incorrect placement or normal transform", p.Instances[:28])
	}
	for i, u := range p.Frames {
		if u != metalUniforms(w, 640, 360, w.PoseTime(float64(i)/24)) {
			t.Fatalf("incorrect camera sample %d", i)
		}
	}
	clone := *box.Mesh
	clone.vertices = slices.Clone(clone.vertices)
	w.Objects[0].Mesh = &clone
	w.Camera.Eye.X = 3
	if err := p.AddShot(w, 1); err != nil {
		t.Fatal(err)
	}
	if len(p.Frames) != 4 || p.Frames[3] != metalUniforms(w, 640, 360, 0) || len(p.Indices) != 42 {
		t.Fatal("shot did not restart on shared geometry")
	}
	clone.vertices[0].Position.Y += 1
	if p.AddShot(w, 1) == nil {
		t.Fatal("accepted changed mesh")
	}
	w.Objects[0].Mesh = box.Mesh
	w.Objects[0].Spin.Y = 1
	if p.AddShot(w, 1) == nil {
		t.Fatal("accepted moving object")
	}
	w.Objects[0] = box
	if p.AddShot(w, 1) == nil || len(p.Frames) != 4 {
		t.Fatal("accepted changed placement")
	}
}

func TestLargeMetalPacketCache(t *testing.T) {
	p := MetalPacket{
		Width: 640, Height: 360, FPS: 30,
		Vertices:  make([]float32, 1<<18),
		Indices:   make([]uint32, (1<<18)+2),
		Instances: make([]float32, instanceFloats),
		Frames:    make([][96]float32, 1),
	}
	p.Instances[31] = -1
	p.Batches = []uint32{0, uint32(len(p.Indices)), 0, 1}
	p.Vertices[len(p.Vertices)-1] = 1
	p.Indices[len(p.Indices)-1] = 2
	path := filepath.Join(t.TempDir(), "large")
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	got, err := LoadMetalPacket(path)
	if err != nil || !reflect.DeepEqual(&p, got) {
		t.Fatalf("parallel packet round trip: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data[len(data)-5] ^= 1
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadMetalPacket(path); err == nil {
		t.Fatal("accepted corrupted frame data")
	}
}

func TestMetalPacketCache(t *testing.T) {
	w := NewWorld()
	w.Style = Clay
	w.Objects = []Object{NewObject(Primitive("box"))}
	p := MetalPacket{Width: 640, Height: 360, FPS: 30}
	if err := p.AddShot(w, 2); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "packet")
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	got, err := LoadMetalPacket(path)
	if err != nil {
		t.Fatal(err)
	}
	p.geometry = nil
	if !reflect.DeepEqual(&p, got) {
		t.Fatal("cache round-trip changed packet")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	reject := func(name string, b []byte) {
		t.Helper()
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadMetalPacket(path); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
	reject("truncation", data[:len(data)-1])
	corrupt := slices.Clone(data)
	corrupt[40] ^= 1
	reject("bad checksum", corrupt)
	// Recompute the checksum to exercise checks independent of data integrity.
	indices := 36 + len(p.Vertices)*4
	batches := indices + 4*(len(p.Indices)+len(p.Instances))
	for name, offset := range map[string]int{"length": 16, "vertex index": indices, "index count": batches + 4, "instance base": batches + 8, "instance count": batches + 12} {
		b := slices.Clone(data)
		binary.NativeEndian.PutUint32(b[offset:], ^uint32(0))
		binary.BigEndian.PutUint32(b[len(b)-4:], crc32.Checksum(b[:len(b)-4], packetCRC))
		reject(name, b)
	}
}

func TestMetalPacketTextures(t *testing.T) {
	w := NewWorld()
	w.Style = Clay
	o := NewObject(Primitive("plane"))
	w.Objects = []Object{o, o, o, o, o, o}
	w.Objects[1].Texture = Checker
	w.Objects[2].Texture = Stripes
	img := image.NewNRGBA(image.Rect(0, 0, 4, 2))
	w.Objects[3].BaseColorTexture = img
	w.Objects[4].BaseColorTexture = img
	w.Objects[5].BaseColorTexture = image.NewNRGBA(img.Rect)
	w.Objects[5].Material = &Material{Metallic: .25, Roughness: .75, Emission: .5, Repeat: [2]float64{2, 3}}
	w.Objects[5].WrapS, w.Objects[5].WrapT = WrapMirror, WrapClamp
	p := MetalPacket{Width: 640, Height: 360, FPS: 30}
	if err := p.AddShot(w, 1); err != nil {
		t.Fatal(err)
	}
	if len(p.Images) != 2 || p.Images[0] != img || p.Images[1] != w.Objects[5].BaseColorTexture {
		t.Fatal("image layers not shared by pointer")
	}
	for i, layer := range []float32{-1, -2, -3, 0, 0, 1} {
		if p.Instances[i*instanceFloats+31] != layer {
			t.Fatalf("incorrect texture layer %d", i)
		}
	}
	if !slices.Equal(p.Instances[28:36], []float32{-1, -1, 0, -1, 1, 1, 0, 0}) ||
		!slices.Equal(p.Instances[5*instanceFloats+28:5*instanceFloats+36], []float32{.25, .75, .5, 1, 2, 3, 2, 1}) {
		t.Fatal("incorrect material packing")
	}
	for i, v := range o.Mesh.vertices {
		if p.Vertices[i*8+6] != float32(v.U) || p.Vertices[i*8+7] != float32(v.V) {
			t.Fatal("incorrect UV packing")
		}
	}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := p.Save(filepath.Join(t.TempDir(), "images")); err == nil {
		t.Fatal("cached an image texture")
	}
	if err := p.AddShot(w, 1); err != nil {
		t.Fatal("identical image shot rejected", err)
	}
	w.Objects[5].Material.Metallic = .75
	if p.AddShot(w, 1) == nil {
		t.Fatal("accepted changed material")
	}
	for _, bad := range []float32{-4, -.5, 1.5, 2} {
		p.Instances[31] = bad
		if p.Validate() == nil {
			t.Fatalf("accepted invalid texture layer %v", bad)
		}
	}
	w.Objects = nil
	for range maxMetalImages + 1 {
		o.BaseColorTexture = image.NewNRGBA(img.Rect)
		w.Objects = append(w.Objects, o)
	}
	if new(MetalPacket).buildWorld(w) == nil {
		t.Fatal("accepted too many textures")
	}
}
