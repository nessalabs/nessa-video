package app

import (
	"fmt"
	"math"
)

// Scale the output before layout and rasterization so a draft only pays for
// the pixels it writes. The stage lays out in aspect-relative design units.
func (r *CheckReport) setOutputScale(scale *float64) error {
	if scale == nil || *scale == 1 {
		return nil
	}
	if math.IsNaN(*scale) || math.IsInf(*scale, 0) || *scale <= 0 {
		return fmt.Errorf("--scale needs a finite positive factor")
	}
	v := r.video
	// Even dimensions are required by the video's 4:2:0 chroma planes. Use
	// the same rounding for stills so the two outputs have matching bounds.
	w := 2 * math.Round(float64(v.Width)**scale/2)
	h := 2 * math.Round(float64(v.Height)**scale/2)
	if w < 2 || h < 2 || w*h > 64*1024*1024 {
		return fmt.Errorf("--scale %g gives %.0f×%.0f pixels; choose dimensions of at least 2 pixels and at most 64 megapixels", *scale, w, h)
	}
	v.Width, v.Height = int(w), int(h)
	r.Size = fmt.Sprintf("%dx%d", v.Width, v.Height)
	return nil
}
