//go:build darwin && cgo

package scene3d

/*
#cgo LDFLAGS: -framework AVFoundation -framework VideoToolbox -framework CoreMedia -framework CoreVideo
#include <stdlib.h>
#include "reelmetal.h"
*/
import "C"
import (
	"fmt"
	"unsafe"
)

// MovieWorker serializes exports on a single Metal renderer and video encoder.
// Call Close after the final export.
type MovieWorker struct {
	renderer *MetalRenderer
}

func NewMovieWorker() (*MovieWorker, error) {
	r, err := NewMetalRenderer()
	if err != nil {
		return nil, err
	}
	return &MovieWorker{renderer: r}, nil
}

func (w *MovieWorker) Close() {
	if w != nil && w.renderer != nil {
		w.renderer.Close()
	}
}

// WriteMovie writes a fresh file. Packet data is borrowed only until return.
func (w *MovieWorker) WriteMovie(p *MetalPacket, path string) error {
	if w == nil || w.renderer == nil {
		return fmt.Errorf("Metal movie worker unavailable")
	}
	r := w.renderer
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ctx == nil {
		return fmt.Errorf("Metal movie worker closed")
	}
	if err := p.Validate(); err != nil {
		return err
	}
	if err := r.upload(p); err != nil {
		return err
	}
	var e metalError
	name := C.CString(path)
	defer C.free(unsafe.Pointer(name))
	if C.rm_begin(r.ctx, name, C.int(p.Width), C.int(p.Height), C.int(p.FPS), &e[0], C.int(len(e))) == 0 {
		return e.err()
	}
	return r.submitMovie(p)
}

// WriteMovie renders every camera sample into encoder-owned Metal surfaces.
// The destination must be a new file. A native context owns all outstanding
// GPU submissions and releases them on every exit path.
func (p *MetalPacket) WriteMovie(path string) error {
	if err := p.Validate(); err != nil {
		return err
	}
	var e metalError
	cap := C.int(len(e))
	name, src := C.CString(path), C.CString(metalSource)
	defer C.free(unsafe.Pointer(name))
	defer C.free(unsafe.Pointer(src))
	ctx := C.rm_create_movie(src, name, C.int(p.Width), C.int(p.Height), C.int(p.FPS), &e[0], cap)
	if ctx == nil {
		return e.err()
	}
	r := &MetalRenderer{ctx: ctx}
	defer r.Close()
	if err := r.upload(p); err != nil {
		return err
	}
	return r.submitMovie(p)
}

func (r *MetalRenderer) submitMovie(p *MetalPacket) error {
	var e metalError
	cap := C.int(len(e))
	for i := range p.Frames {
		u := &p.Frames[i]
		if C.rm_submit(r.ctx, (*C.float)(unsafe.Pointer(&u[0])), &e[0], cap) == 0 {
			return fmt.Errorf("frame %d: %w", i, e.err())
		}
	}
	if C.rm_end(r.ctx, &e[0], cap) == 0 {
		return e.err()
	}
	return nil
}
