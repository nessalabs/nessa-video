package main

import (
	"encoding/json"
	"fmt"
	"image"
	"io"
	"math"
	"strings"

	"github.com/nessalabs/nessa-video/internal/app"
	"github.com/nessalabs/nessa-video/internal/render"
)

type summaryReport struct {
	*issueSummary
	FPS        int           `json:"fps"`
	Width      int           `json:"width"`
	Height     int           `json:"height"`
	First      int           `json:"first_frame"`
	Last       int           `json:"last_frame_inclusive"`
	Checked    int           `json:"frames_checked"`
	Guides     inspectGuides `json:"guides,omitempty"`
	Overlaps   bool          `json:"check_overlaps"`
	Focus      string        `json:"focus,omitempty"`
	Excluded   []string      `json:"excluded,omitempty"`
	WorstImage string        `json:"worst_image,omitempty"`
}

type summaryOptions struct {
	first, last int
	guides      inspectGuides
	overlaps    bool
	focus       string
	excluded    []string
	asJSON      bool
	sheet       string
	thumbWidth  int
}

func runInspectSummary(in *app.Inspector, raster render.Rasterizer, sample func(float64) (app.InspectionFrame, error), opts summaryOptions, out, errs io.Writer) int {
	screen := inspectScreen(in.Width, in.Height)
	report := summaryReport{issueSummary: newIssueSummary(in.FPS, in.Duration), First: opts.first, Last: opts.last,
		FPS: in.FPS, Width: in.Width, Height: in.Height, Checked: opts.last - opts.first + 1, Guides: opts.guides,
		Overlaps: opts.overlaps, Focus: opts.focus, Excluded: opts.excluded}
	matched := false
	for i := opts.first; i <= opts.last; i++ {
		f, err := sample(float64(i) / float64(in.FPS))
		if err != nil {
			fmt.Fprintln(errs, "reel inspect:", err)
			return 1
		}
		matched = matched || len(f.Objects) > 0
		composition := inspectComposition{Crops: inspectCrops(f.Objects, opts.guides, screen)}
		if opts.overlaps {
			composition.Overlaps = findInspectOverlaps(f.Objects, screen)
		}
		report.add(i, f, composition)
	}
	for i := range report.Ranges {
		r := &report.Ranges[i]
		r.Suggestion = suggestIssueFix(r.Peak, opts.guides, screen)
	}
	if worst := report.Worst; worst != nil && opts.sheet != "" {
		tile, err := in.ContactSheet(raster, worst.Frame, worst.Frame, 1, opts.thumbWidth, func(tile *image.RGBA, _ float64) error {
			opts.guides.DrawImage(tile)
			selected := []app.InspectionObject{worst.A}
			if worst.Overlap != nil {
				drawOverlapHatches(tile, inspectOverlaps{*worst.Overlap}, screen)
				selected = append(selected, worst.B)
			}
			drawInspectOutlines(tile, selected)
			return nil
		})
		if err == nil {
			err = writeSheetPNG(opts.sheet, tile)
		}
		if err != nil {
			fmt.Fprintln(errs, "reel inspect:", err)
			return 1
		}
		report.WorstImage = opts.sheet
	}
	if opts.asJSON {
		if err := json.NewEncoder(out).Encode(report); err != nil {
			fmt.Fprintln(errs, err)
			return 1
		}
	} else {
		report.writeText(out)
	}
	if !matched && opts.focus != "" {
		fmt.Fprintf(errs, "reel inspect: no scene object matches %q after exclusions in the selected frames\n", opts.focus)
		return 1
	}
	return 0
}

func (r summaryReport) writeText(out io.Writer) {
	fmt.Fprintf(out, "%dx%d  %d fps  f%d..%d  %d frames checked  %d with issues\n", r.Width, r.Height, r.FPS, r.First, r.Last, r.Checked, r.IssueFrames)
	var checks []string
	for _, g := range r.Guides {
		if len(g.Rectangles) > 0 {
			checks = append(checks, g.Name)
		}
	}
	if r.Overlaps {
		pairs := 0
		for _, span := range r.Ranges {
			if span.Peak.Overlap != nil {
				pairs++
			}
		}
		checks = append(checks, fmt.Sprintf("overlaps (%d ranges)", pairs))
	}
	fmt.Fprintln(out, "Checked:", strings.Join(checks, ", "))
	if len(r.Excluded) != 0 {
		fmt.Fprintln(out, "Excluded:", strings.Join(r.Excluded, ", "))
	}
	if r.Worst == nil {
		fmt.Fprintln(out, "No issue ranges. No worst frame.")
		return
	}
	fmt.Fprintf(out, "Worst: f%d at %.3fs  %s  %s\n", r.Worst.Frame, r.Worst.Time, r.Worst.Scene, peakDescription(*r.Worst))
	if r.WorstImage != "" {
		fmt.Fprintln(out, "Preview:", r.WorstImage)
	}
	fmt.Fprintln(out, "Issue ranges (end time exclusive)")
	for _, span := range r.Ranges {
		fmt.Fprintf(out, "  %.3f..%.3fs  %s  %s  peak f%d\n    %s\n", span.StartTime, span.EndTime, span.Scene, peakDescription(span.Peak), span.Peak.Frame, span.Suggestion)
	}
}

func peakDescription(p issuePeak) string {
	if c := p.Crop; c != nil {
		return fmt.Sprintf("%s crop cuts %g%% of %s", c.Guide, c.CutPct, c.ID)
	}
	o := p.Overlap
	return fmt.Sprintf("overlap %s (%g%%) / %s (%g%%)", o.A, o.APct, o.B, o.BPct)
}

// Guides use centered rectangles. At a fixed camera pose, projected offsets
// from the screen center scale inversely with tan(vertical FOV / 2).
func suggestIssueFix(p issuePeak, guides inspectGuides, screen screenInfo) string {
	if p.Overlap != nil {
		return overlapFix(p, screen)
	}
	for _, g := range guides {
		for _, rect := range g.Rectangles {
			if p.Crop.Guide != g.Name && p.Crop.Guide != g.Name+"/"+rect.Name {
				continue
			}
			b := p.A.Bounds
			if p.A.Layer == "3d" && p.CameraFOV > 0 {
				if p.A.Kind == "plane" {
					return "If this is an intentional background, exclude it with --exclude " + p.A.ID + "."
				}
				rx := max(50-b.X, b.X+b.W-50) / ((rect.Right - rect.Left) / 2)
				ry := max(50-b.Y, b.Y+b.H-50) / ((rect.Bottom - rect.Top) / 2)
				fov := 360 / math.Pi * math.Atan(math.Tan(p.CameraFOV*math.Pi/360)*max(rx, ry))
				if fov <= 175 && !p.Crop.ViewportClipped {
					return fmt.Sprintf("Try camera fov=%g or wider at the same pose, then rescan the shot.", math.Ceil(fov))
				}
				return "Pull the camera back or move the component toward the crop center, then rescan."
			}
			fit := min((rect.Right-rect.Left)/b.W, (rect.Bottom-rect.Top)/b.H)
			if fit < 1 {
				return fmt.Sprintf("Center the %s and reduce its projected size to at most %.1f%%. For text, shortening or wrapping also works.", p.A.Kind, math.Floor(fit*1000)/10)
			}
			dx := max(0, rect.Left-b.X) - max(0, b.X+b.W-rect.Right)
			dy := max(0, rect.Top-b.Y) - max(0, b.Y+b.H-rect.Bottom)
			return fmt.Sprintf("Move the box into the crop by dx=%+.1fpx, dy=%+.1fpx at this frame.", dx*float64(screen.Width)/100, dy*float64(screen.Height)/100)
		}
	}
	return "Recenter the component in the crop and recheck the range."
}

func overlapFix(p issuePeak, screen screenInfo) string {
	for _, obj := range []app.InspectionObject{p.A, p.B} {
		if obj.Layer == "3d" && obj.Kind == "plane" {
			return "If this is an intentional floor or backdrop, exclude it with --exclude " + obj.ID + "."
		}
	}
	a, b := p.A.Bounds, p.B.Bounds
	sx, sy := float64(screen.Width)/100, float64(screen.Height)/100
	type move struct {
		dir string
		px  float64
	}
	steps := []move{{"left", (a.X + a.W - b.X) * sx}, {"right", (b.X + b.W - a.X) * sx},
		{"up", (a.Y + a.H - b.Y) * sy}, {"down", (b.Y + b.H - a.Y) * sy}}
	best := steps[0]
	for _, s := range steps[1:] {
		if s.px < best.px {
			best = s
		}
	}
	return fmt.Sprintf("If separation is intended, move %s %s by at least %.0f screen px at the peak and recheck the crop.", p.A.ID, best.dir, math.Ceil(best.px))
}
