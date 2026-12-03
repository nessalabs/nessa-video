//go:build darwin && cgo

package floatview

/*
#cgo CFLAGS: -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework AVFoundation -framework CoreGraphics -framework QuartzCore
#include <stdlib.h>
#include "panel.h"
*/
import "C"

import (
	"errors"
	"image"
	"math"
	"runtime/cgo"
	"unsafe"
)

const Supported = true

type session struct {
	draw Draw
	err  error
}

// Run opens a floating window until Escape, window close, or the end of the
// timeline. Call from the main goroutine locked to the startup thread since init.
func Run(opt Options, draw Draw) error {
	if draw == nil || opt.FPS <= 0 || opt.Duration <= 0 || math.IsInf(opt.Duration, 0) || math.IsNaN(opt.Duration) || opt.Timeout < 0 {
		return errors.New("floating playback requires a renderer, a positive duration and FPS, and a nonnegative timeout")
	}
	title := C.CString(opt.Title)
	defer C.free(unsafe.Pointer(title))
	var audio unsafe.Pointer
	if len(opt.AudioWAV) > 0 {
		audio = C.reelFloatCopyAudio(unsafe.Pointer(&opt.AudioWAV[0]), C.size_t(len(opt.AudioWAV)))
	}
	s := session{draw: draw}
	h := cgo.NewHandle(&s)
	defer h.Delete()
	message := C.reelFloatRun(C.uintptr_t(h), title, audio, C.double(opt.Duration), C.int(min(opt.FPS, 60)), C.double(opt.Timeout.Seconds()))
	if message != nil {
		defer C.free(unsafe.Pointer(message))
		return errors.New(C.GoString(message))
	}
	return s.err
}

//export reelFloatFrame
func reelFloatFrame(h C.uintptr_t, buffer *C.uint8_t, width, height C.int, seconds, yaw, pitch, zoom C.double) C.int {
	s := cgo.Handle(h).Value().(*session)
	w, rows := int(width), int(height)
	dst := image.RGBA{Pix: unsafe.Slice((*byte)(unsafe.Pointer(buffer)), w*rows*4), Stride: w * 4, Rect: image.Rect(0, 0, w, rows)}
	s.err = s.draw(&dst, float64(seconds), float64(yaw), float64(pitch), float64(zoom))
	if s.err != nil {
		return 0
	}
	return 1
}
