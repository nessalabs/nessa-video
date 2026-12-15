//go:build !darwin || !cgo

package scene3d

import (
	"errors"
	"image"
)

type MetalRenderer struct{}

var errNoMetal = errors.New("Metal requires macOS and a cgo-enabled build")

func NewMetalRenderer() (*MetalRenderer, error)                { return nil, errNoMetal }
func (*MetalRenderer) Close()                                  {}
func (*MetalRenderer) Draw(*image.RGBA, *World, float64) error { return errNoMetal }
