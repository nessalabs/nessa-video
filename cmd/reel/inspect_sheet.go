package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/nessalabs/nessa-video/internal/app"
)

func inspectSheetOverlay(in *app.Inspector, focus string, guides inspectGuides, overlaps bool) func(*image.RGBA, float64) error {
	if len(guides) == 0 && focus == "" && !overlaps {
		return nil
	}
	return func(tile *image.RGBA, seconds float64) error {
		guides.DrawImage(tile)
		if focus == "" && !overlaps {
			return nil
		}
		frame, err := in.AtComponent(seconds, focus)
		if err != nil {
			return err
		}
		if overlaps {
			screen := inspectScreen(in.Width, in.Height)
			drawOverlapHatches(tile, findInspectOverlaps(frame.Objects, screen), screen)
		}
		if focus != "" {
			drawInspectOutlines(tile, frame.Objects)
		}
		return nil
	}
}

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
