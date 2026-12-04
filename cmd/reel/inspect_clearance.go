package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/nessalabs/nessa-video/internal/app"
	"github.com/nessalabs/nessa-video/scene3d"
)

type clearanceFrame struct {
	Frame   int     `json:"frame"`
	Seconds float64 `json:"seconds"`
	scene3d.SurfaceClearance
}

func (row clearanceFrame) write(out io.Writer) {
	fmt.Fprintf(out, "f%d %.3fs  gap %.7g m  A=(%.7g, %.7g, %.7g) B=(%.7g, %.7g, %.7g) m\n", row.Frame, row.Seconds, row.Gap, row.PointA[0], row.PointA[1], row.PointA[2], row.PointB[0], row.PointB[1], row.PointB[2])
}

func runClearance(in *app.Inspector, raw string, first, last, stride int, summary, asJSON bool, out, errs io.Writer) int {
	a, b, ok := strings.Cut(raw, ",")
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	if !ok || a == "" || b == "" || strings.Contains(b, ",") {
		fmt.Fprintln(errs, "reel inspect: use --clearance 'component A,component B'")
		return 2
	}
	report := struct {
		Components [2]string        `json:"components"`
		Checked    int              `json:"checked"`
		Stride     int              `json:"every_frames"`
		Worst      clearanceFrame   `json:"worst_gap"`
		Frames     []clearanceFrame `json:"frames,omitempty"`
	}{Components: [2]string{a, b}, Stride: stride}
	var world *scene3d.World
	var query *scene3d.ClearanceQuery
	for frame := first; ; frame += stride {
		seconds := float64(frame) / float64(in.FPS)
		w, t := in.WorldAt(seconds)
		if w == nil {
			fmt.Fprintf(errs, "reel inspect: frame %d has no 3D world\n", frame)
			return 1
		}
		if w != world {
			var err error
			query, err = w.NewClearanceQuery(a, b)
			if err != nil {
				fmt.Fprintf(errs, "reel inspect: frame %d: %v\n", frame, err)
				return 1
			}
			world = w
		}
		m, err := query.At(t)
		if err != nil {
			fmt.Fprintf(errs, "reel inspect: frame %d: %v\n", frame, err)
			return 1
		}
		row := clearanceFrame{frame, seconds, m}
		// Keep the earliest frame when symmetric mesh poses differ only by
		// relative floating-point roundoff. Any positive gap still beats zero.
		if report.Checked == 0 || row.Gap > report.Worst.Gap*(1+8*0x1p-52) {
			report.Worst = row
		}
		report.Checked++
		if !summary {
			if asJSON {
				report.Frames = append(report.Frames, row)
			} else {
				row.write(out)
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
		fmt.Fprintf(out, "%d frames  worst ", report.Checked)
		report.Worst.write(out)
	}
	return 0
}
