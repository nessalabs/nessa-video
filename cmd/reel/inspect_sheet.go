package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

func checkSheetPath(src, path string) error {
	if !strings.EqualFold(filepath.Ext(path), ".png") {
		return fmt.Errorf("--sheet needs a PNG output path")
	}
	// An input script may have any extension, so protect even a .png-named
	// script (including hard links) from being replaced by its own preview.
	if dest, err := os.Stat(path); err == nil {
		in, err := os.Stat(src)
		if err != nil {
			return err
		}
		if os.SameFile(in, dest) {
			return fmt.Errorf("--sheet output must differ from the input script")
		}
	}
	return nil
}

func writeSheetPNG(path string, img image.Image) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".reel-sheet-*.png")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := png.Encode(tmp, img); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
