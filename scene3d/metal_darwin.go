//go:build darwin && cgo

package scene3d

/*
#cgo LDFLAGS: -framework Metal -framework Foundation
#include <stdlib.h>
#include "reelmetal.h"
*/
import "C"

import (
	_ "embed"
	"fmt"
	"golang.org/x/image/draw"
	"image"
	"image/color"
	"sync"
	"unsafe"
)

//go:embed shaders/reel.metal
var metalSource string

// MetalRenderer caches immutable worlds across concurrent camera frames.
// Call Close after the last frame. Do not mutate a submitted World.
type MetalRenderer struct {
	mu      sync.Mutex
	ctx     unsafe.Pointer
	current *World
	shared  map[*World]bool
}
type metalError [2048]C.char

func (e *metalError) err() error { return fmt.Errorf("Metal: %s", C.GoString(&e[0])) }

func NewMetalRenderer() (*MetalRenderer, error) {
	src := C.CString(metalSource)
	defer C.free(unsafe.Pointer(src))
	var e metalError
	ctx := C.rm_create(src, &e[0], C.int(len(e)))
	if ctx == nil {
		return nil, e.err()
	}
	return &MetalRenderer{ctx: ctx, shared: make(map[*World]bool)}, nil
}

func (r *MetalRenderer) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ctx != nil {
		C.rm_destroy(r.ctx)
		r.ctx = nil
	}
	r.current = nil
	clear(r.shared)
}

// Store rows strided to match Metal's column-major float4x4.
func metalUniforms(w *World, width, height int, t float64) (u [96]float32) {
	v := w.view(width, height, t)
	row := func(i int, a Vec, b float64) {
		u[i], u[i+4], u[i+8], u[i+12] = float32(a.X), float32(a.Y), float32(a.Z), float32(b)
	}
	x, y := v.right.mul(v.focal/v.cx), v.up.mul(v.focal/v.cy)
	row(0, x, -x.dot(v.eye))
	row(1, y, -y.dot(v.eye))
	// Infinite far plane, depth in [0,1].
	row(2, v.forward, -v.forward.dot(v.eye)-near)
	row(3, v.forward, -v.forward.dot(v.eye))
	if span := w.ShadowSpan; span > 0 {
		a := v.sun.cross(Vec{Y: 1}).unit()
		if a.dot(a) < .5 {
			a = Vec{X: 1}
		}
		b := v.sun.cross(a)
		center := w.Camera.Target
		for i, axis := range []Vec{a.mul(2 / span), b.mul(2 / span), v.sun.mul(-.5 / span)} {
			row(16+i, axis, -axis.dot(center))
		}
		u[30] += .5
		u[31] = 1
	}
	for i, a := range []Vec{v.eye, v.sun} {
		j := 32 + i*4
		u[j], u[j+1], u[j+2] = float32(a.X), float32(a.Y), float32(a.Z)
	}
	bg := w.Background
	u[40], u[41], u[42] = float32(bg.R)/255, float32(bg.G)/255, float32(bg.B)/255
	u[44], u[45], u[46], u[47] = float32(w.ShadowSpan), float32(v.cy/v.focal), float32(v.cx/v.cy), float32(v.forward.Y)
	l := w.Lighting
	if l == nil {
		l = DefaultLighting()
	}
	light := func(j int, c color.RGBA, power float64) {
		u[j], u[j+1], u[j+2], u[j+3] = float32(c.R)/255, float32(c.G)/255, float32(c.B)/255, float32(power)
	}
	light(48, l.SunColor, l.SunPower)
	light(52, l.AmbientColor, l.AmbientPower)
	u[56], u[57] = float32(l.Exposure), float32(len(l.Points))
	for i, pt := range l.Points {
		j := 64 + 8*i
		u[j], u[j+1], u[j+2], u[j+3] = float32(pt.At.X), float32(pt.At.Y), float32(pt.At.Z), float32(pt.Range)
		light(j+4, pt.Color, pt.Power)
	}
	return
}

func sameMetalGeometry(a, b *World) bool {
	if a == nil || len(a.Objects) != len(b.Objects) {
		return false
	}
	for i := range a.Objects {
		p, q := &a.Objects[i], &b.Objects[i]
		if p.Mesh != q.Mesh || p.Color != q.Color || p.Surface != q.Surface || p.Scale != q.Scale || p.Texture != q.Texture || p.WrapS != q.WrapS || p.WrapT != q.WrapT ||
			p.BaseColorTexture != q.BaseColorTexture || (p.Material == nil) != (q.Material == nil) || p.Material != nil && *p.Material != *q.Material {
			return false
		}
		x, m := p.pose(0, 0)
		y, n := q.pose(0, 0)
		if x != y || m != n {
			return false
		}
	}
	return true
}

func (r *MetalRenderer) prepare(w *World) error {
	if r.shared[w] {
		return nil
	}
	if err := validateMetalWorld(w); err != nil {
		return err
	}
	if sameMetalGeometry(r.current, w) {
		if len(r.shared) >= 8 {
			clear(r.shared)
		}
		r.shared[w] = true
		return nil
	}
	var packet MetalPacket
	if err := packet.buildWorld(w); err != nil {
		return err
	}
	clear(r.shared)
	r.current = nil
	if err := r.upload(&packet); err != nil {
		return err
	}
	r.current = w
	clear(r.shared)
	r.shared[w] = true
	return nil
}

func (r *MetalRenderer) Draw(dst *image.RGBA, w *World, seconds float64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ctx == nil {
		return fmt.Errorf("Metal renderer closed")
	}
	if dst == nil || !representable(seconds) || seconds < 0 {
		return fmt.Errorf("Metal requires RGBA output and finite nonnegative time")
	}
	if err := r.prepare(w); err != nil {
		return err
	}
	width, height := dst.Rect.Dx(), dst.Rect.Dy()
	if width == 0 || height == 0 {
		return nil
	}
	if width > 16384 || height > 16384 || dst.Stride < 4*width || dst.Stride > 1<<31-1 || len(dst.Pix) < (height-1)*dst.Stride+4*width {
		return fmt.Errorf("invalid Metal image dimensions or stride")
	}
	u := metalUniforms(w, width, height, w.PoseTime(seconds))
	var e metalError
	if C.rm_draw(r.ctx, (*C.float)(unsafe.Pointer(&u[0])), (*C.uchar)(unsafe.Pointer(&dst.Pix[0])), C.int(width), C.int(height), C.int(dst.Stride), &e[0], C.int(len(e))) == 0 {
		return e.err()
	}
	return nil
}

// Metal array slices have the same dimensions. Resample only at upload,
// bounding the working set to 128 MiB before generating native mipmaps.
func (r *MetalRenderer) upload(p *MetalPacket) error {
	var e metalError
	cap := C.int(len(e))
	if C.rm_instances(r.ctx, (*C.float)(unsafe.Pointer(&p.Vertices[0])), C.int(len(p.Vertices)/8),
		(*C.uint)(unsafe.Pointer(&p.Indices[0])), C.int(len(p.Indices)),
		(*C.float)(unsafe.Pointer(&p.Instances[0])), C.int(p.InstanceCount()),
		(*C.uint)(unsafe.Pointer(&p.Batches[0])), C.int(len(p.Batches)/4), &e[0], cap) == 0 {
		return e.err()
	}
	n := len(p.Images)
	if n == 0 {
		return nil
	}
	w, h := 1, 1
	for _, im := range p.Images {
		w = max(w, im.Bounds().Dx())
		h = max(h, im.Bounds().Dy())
	}
	w, h = min(w, 4096), min(h, 4096)
	for w*h*n > 32<<20 {
		w = max(1, w/2)
		h = max(1, h/2)
	}
	pixels := image.NewNRGBA(image.Rect(0, 0, w, h*n))
	for i, im := range p.Images {
		draw.BiLinear.Scale(pixels, image.Rect(0, i*h, w, (i+1)*h), im, im.Bounds(), draw.Src, nil)
	}
	if C.rm_images(r.ctx, (*C.uchar)(unsafe.Pointer(&pixels.Pix[0])), C.int(w), C.int(h), C.int(n), &e[0], cap) == 0 {
		return e.err()
	}
	return nil
}
