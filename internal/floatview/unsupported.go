//go:build !darwin || !cgo

package floatview

import "errors"

const Supported = false

func Run(Options, Draw) error {
	return errors.New("floating windows require the macOS build of reel with cgo enabled")
}
