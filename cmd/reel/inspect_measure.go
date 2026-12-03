package main

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/nessalabs/nessa-video/internal/app"
	"github.com/nessalabs/nessa-video/scene3d"
)

type measuredFrame struct {
	Frame   int     `json:"frame"`
	Seconds float64 `json:"seconds"`
	scene3d.ReferenceMeasurement
}

func runMeasure(in *app.Inspector, raw string, first, last, stride int, summary, asJSON bool, out, errs io.Writer) int {
	names := strings.Split(raw, ",")
	for i := range names {
		names[i] = strings.TrimSpace(names[i])
	}
	if len(names) != 2 && len(names) != 4 || slices.Contains(names, "") {
		fmt.Fprintln(errs, "reel inspect: use --measure child.pin,receiver.seat[,child.tip,receiver.toward]")
		return 2
	}
	var cached *scene3d.World
	var anchors []*scene3d.Object
	report := struct {
		Points     []string        `json:"points"`
		Checked    int             `json:"checked"`
		WorstGap   measuredFrame   `json:"worst_gap"`
		WorstAngle *measuredFrame  `json:"worst_angle,omitempty"`
		Frames     []measuredFrame `json:"frames,omitempty"`
	}{Points: names}
	for frame := first; frame <= last; frame += stride {
		seconds := float64(frame) / float64(in.FPS)
		w, t := in.WorldAt(seconds)
		if w == nil || w.LookupAnchor == nil {
			fmt.Fprintf(errs, "reel inspect: frame %d has no 3D reference frame\n", frame)
			return 1
		}
		if w != cached {
			anchors = nil
			for _, name := range names {
				p, err := w.LookupAnchor(name)
				if err != nil {
					fmt.Fprintf(errs, "reel inspect: frame %d: %v\n", frame, err)
					return 1
				}
				anchors = append(anchors, p)
			}
			cached = w
		}
		sample, err := w.Measure(anchors, t)
		if err != nil {
			fmt.Fprintf(errs, "reel inspect: frame %d: %v\n", frame, err)
			return 1
		}
		row := measuredFrame{frame, seconds, sample}
		if report.Checked == 0 || row.Gap > report.WorstGap.Gap {
			report.WorstGap = row
		}
		if row.Angle != nil && (report.WorstAngle == nil || *row.Angle > *report.WorstAngle.Angle) {
			report.WorstAngle = &row
		}
		report.Checked++
		if !summary {
			if asJSON {
				report.Frames = append(report.Frames, row)
			} else {
				fmt.Fprintf(out, "f%d %.3fs  gap %.6g m", frame, seconds, row.Gap)
				if row.Angle != nil {
					fmt.Fprintf(out, "  angle %.6g deg", *row.Angle)
				}
				fmt.Fprintln(out)
			}
		}
		if last-frame < stride {
			break
		}
	}
	if asJSON {
		if err := json.NewEncoder(out).Encode(report); err != nil {
			fmt.Fprintln(errs, err)
			return 1
		}
	} else if summary {
		fmt.Fprintf(out, "%d frames  max gap %.6g m (f%d)", report.Checked, report.WorstGap.Gap, report.WorstGap.Frame)
		if report.WorstAngle != nil {
			fmt.Fprintf(out, "  max angle %.6g deg (f%d)", *report.WorstAngle.Angle, report.WorstAngle.Frame)
		}
		fmt.Fprintln(out)
	}
	return 0
}
