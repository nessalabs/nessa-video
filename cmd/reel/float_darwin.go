//go:build darwin && cgo

package main

import (
	"os"
	"runtime"
)

func init() {
	// AppKit's event loop must run on the process's original main thread.
	if len(os.Args) > 1 && os.Args[1] == "float" {
		runtime.LockOSThread()
	}
}
