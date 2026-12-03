package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"

	"github.com/nessalabs/nessa-video/internal/app"
)

type inspectComposition struct {
	Crops    []inspectCrop   `json:"crops,omitzero"`
	Overlaps inspectOverlaps `json:"overlaps,omitzero"`
}

func writeInspectFrameJSON(enc *json.Encoder, index int, frame app.InspectionFrame, rows []string, legend []inspectMark, screen screenInfo, withPosition bool, composition inspectComposition) error {
	// A hundredth of a viewport percent is under one pixel even at 4K.
	// Trim floating-point tails so a range stays readable in agent context.
	type reportObject struct {
		app.InspectionObject
		Position *screenPosition `json:"position,omitempty"`
	}
	objects := make([]reportObject, len(frame.Objects))
	for j, obj := range frame.Objects {
		objects[j].InspectionObject = obj
		if withPosition {
			objects[j].Position = screen.position(obj)
		}
		b := &objects[j].Bounds
		b.X, b.Y = roundPercent(b.X), roundPercent(b.Y)
		b.W, b.H = roundPercent(b.W), roundPercent(b.H)
	}
	for j := range frame.Callouts {
		tip := &frame.Callouts[j]
		tip.X, tip.Y = math.Round(tip.X*10)/10, math.Round(tip.Y*10)/10
	}
	frame.Time = math.Round(frame.Time*1e6) / 1e6
	frame.SceneTime = math.Round(frame.SceneTime*1e6) / 1e6
	record := struct {
		Frame int `json:"frame"`
		app.InspectionFrame
		inspectComposition
		Objects []reportObject `json:"objects"`
		ASCII   []string       `json:"ascii,omitempty"`
		Legend  []inspectMark  `json:"legend,omitempty"`
	}{index, frame, composition, objects, rows, legend}
	return enc.Encode(record)
}

func writeInspectObjects(out io.Writer, objects []app.InspectionObject, screen screenInfo, withBounds, withPosition bool) {
	for _, object := range objects {
		label := object.Label
		if label != "" && label != object.Kind && label != object.ID {
			label = " " + strconv.Quote(label)
		} else {
			label = ""
		}
		fmt.Fprintf(out, "  %s%s  %s", object.ID, label, object.Visibility)
		if withBounds || !withPosition {
			fmt.Fprintf(out, "  x=%.1f y=%.1f w=%.1f h=%.1f", object.Bounds.X, object.Bounds.Y, object.Bounds.W, object.Bounds.H)
		}
		if withPosition {
			fmt.Fprintf(out, "  %s", screen.position(object))
		}
		fmt.Fprintln(out)
		if len(object.Contents) > 0 {
			fmt.Fprint(out, "    geometry:")
			for _, item := range object.Contents {
				label := strconv.Quote(item.Label)
				if item.Kind != item.Label {
					label += "(" + item.Kind + ")"
				}
				fmt.Fprintf(out, "  %s=%d", label, item.Count)
			}
			fmt.Fprintln(out)
		}
		for _, child := range object.Children {
			fmt.Fprintln(out, "    inside:", child.ID)
		}
	}
}
