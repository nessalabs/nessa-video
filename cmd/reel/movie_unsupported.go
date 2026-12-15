//go:build !darwin || !cgo

package main

import "fmt"

func renderMovie([]byte, string, string, bool) error {
	return fmt.Errorf("metal-video requires macOS with cgo")
}

func runWorker() error {
	return fmt.Errorf("requires macOS with cgo")
}
