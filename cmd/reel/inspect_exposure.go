package main

import (
	"encoding/json"
	"fmt"
	"image"
	"io"
	"strings"

	"github.com/nessalabs/nessa-video/internal/app"
	"github.com/nessalabs/nessa-video/internal/render/canvas"
	"github.com/nessalabs/nessa-video/scene3d"
)

// Keep sums in Rec.709 coefficient units until reduction. This uses the final
// 8-bit display values, including source colors at the limit of the display.
type displayCounts struct {
	pixels, dark, nearBlack, clipped int
	sum                              int64
}

func (c *displayCounts) add(luma int, clipped bool) {
	c.pixels++
	c.sum += int64(luma)
	if luma < 510000 {
		c.dark++
	} // 20% of 255 * 10000
	if luma < 63750 {
		c.nearBlack++
	} // 2.5%
	if clipped {
		c.clipped++
	}
}

func (c *displayCounts) include(o displayCounts) {
	c.pixels += o.pixels
	c.dark += o.dark
	c.nearBlack += o.nearBlack
	c.clipped += o.clipped
	c.sum += o.sum
}

type displayLevels struct {
	Mean      float64 `json:"mean_luma"`
	Dark      float64 `json:"dark_fraction"`
	NearBlack float64 `json:"near_black_fraction"`
	Clipped   float64 `json:"clipped_fraction"`
}

type exposureReading struct {
	ID     string         `json:"id"`
	Pixels int            `json:"visible_pixels"`
	Levels *displayLevels `json:"levels"`
}

func (c displayCounts) reading(id string) exposureReading {
	row := exposureReading{ID: id, Pixels: c.pixels}
	if c.pixels > 0 {
		n := float64(c.pixels)
		row.Levels = &displayLevels{float64(c.sum) / (2550000 * n), float64(c.dark) / n, float64(c.nearBlack) / n, float64(c.clipped) / n}
	}
	return row
}

func measureDisplay(dst, mask *image.RGBA, picker *scene3d.Renderer, groups []scene3d.ComponentRange, objectCount int) (exposureReading, []exposureReading) {
	var all displayCounts
	var counts []displayCounts
	if len(groups) > 0 {
		counts = make([]displayCounts, objectCount)
	}
	for y := 0; y < dst.Rect.Dy(); y++ {
		for x := 0; x < dst.Rect.Dx(); x++ {
			k := y*dst.Stride + x*4
			p := dst.Pix[k : k+3]
			luma := 2126*int(p[0]) + 7152*int(p[1]) + 722*int(p[2])
			clipped := max(p[0], p[1], p[2]) >= 253
			all.add(luma, clipped)
			if len(counts) > 0 && (mask == nil || mask.Pix[y*mask.Stride+x*4+3] == 0) {
				if id, ok := picker.ObjectAt(x, y); ok {
					counts[id].add(luma, clipped)
				}
			}
		}
	}
	rows := make([]exposureReading, 0, len(groups))
	for _, g := range groups {
		var total displayCounts
		for _, c := range counts[g.First : g.First+g.Count] {
			total.include(c)
		}
		rows = append(rows, total.reading(g.ID))
	}
	return all.reading("frame"), rows
}

type exposureSample struct {
	Frame      int               `json:"frame"`
	Seconds    float64           `json:"seconds"`
	Scene      string            `json:"scene"`
	Display    exposureReading   `json:"display"`
	Components []exposureReading `json:"components,omitempty"`
}

func (r exposureReading) print(w io.Writer, frame *displayLevels) {
	fmt.Fprintf(w, "  %s  %d px", r.ID, r.Pixels)
	if r.Levels == nil {
		fmt.Fprintln(w, "  no visible samples")
		return
	}
	s := r.Levels
	fmt.Fprintf(w, "  mean %.1f%%  dark %.1f%%  near-black %.1f%%  clipped %.1f%%", 100*s.Mean, 100*s.Dark, 100*s.NearBlack, 100*s.Clipped)
	if frame != nil {
		fmt.Fprintf(w, "  dark share vs frame %+.1f pp", 100*(s.Dark-frame.Dark))
	}
	fmt.Fprintln(w)
}

func runExposure(in *app.Inspector, cv *canvas.Canvas, focus string, first, last, stride int, asJSON bool, out, errs io.Writer) int {
	if strings.HasPrefix(focus, "2d/") || strings.HasPrefix(focus, "#") {
		fmt.Fprintln(errs, "reel inspect: per-component exposure needs a 3D placement name or path")
		return 2
	}
	picker := &scene3d.Renderer{EnablePicking: focus != ""}
	img := image.NewRGBA(image.Rect(0, 0, in.Width, in.Height))
	var samples []exposureSample
	matched := false
	for frame := first; frame <= last; frame += stride {
		seconds := float64(frame) / float64(in.FPS)
		list, scene := in.DisplayFrame(seconds)
		var groups []scene3d.ComponentRange
		var mask *image.RGBA
		var err error
		objectCount := 0
		if focus != "" && list.World != nil {
			objectCount = len(list.World.Objects)
			groups, err = list.World.SelectComponents(focus)
		}
		if err == nil {
			if len(groups) > 0 {
				matched = true
				mask, err = cv.RasterizePicked(list, img, picker)
			} else {
				err = cv.Rasterize(list, img)
			}
		}
		if err != nil {
			fmt.Fprintf(errs, "reel inspect: frame %d: %v\n", frame, err)
			return 1
		}
		display, components := measureDisplay(img, mask, picker, groups, objectCount)
		row := exposureSample{frame, seconds, scene, display, components}
		if asJSON {
			samples = append(samples, row)
		} else {
			fmt.Fprintf(out, "f%d %.3fs  %s  native %dx%d\n", frame, seconds, scene, in.Width, in.Height)
			display.print(out, nil)
			for _, r := range components {
				r.print(out, display.Levels)
			}
			if focus != "" && len(groups) == 0 {
				fmt.Fprintf(out, "  no matches for %q\n", focus)
			}
		}
		if last-frame < stride {
			break
		}
	}
	if asJSON {
		report := struct {
			Width  int              `json:"width"`
			Height int              `json:"height"`
			Frames []exposureSample `json:"frames"`
		}{in.Width, in.Height, samples}
		if err := json.NewEncoder(out).Encode(report); err != nil {
			fmt.Fprintln(errs, err)
			return 1
		}
	}
	if focus != "" && !matched {
		fmt.Fprintf(errs, "reel inspect: no scene object matched %q in the sampled frames\n", focus)
		return 1
	}
	return 0
}
