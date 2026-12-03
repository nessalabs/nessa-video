package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/internal/app"
	"github.com/nessalabs/nessa-video/internal/render/canvas"
)

const guide3D = `Build and inspect a Reel 3D scene

  reel ref 3d                       Full syntax and runnable examples
  reel ref web                      Browser preview, controls and file loading
  reel check --json FILE            Check imports, variables, parts and geometry
  reel inspect --at 1 FILE          See object bounds and a legend at one second
  reel inspect --from 0 --to 3 --every-frames 15 --bounds FILE
                                    Sample a range on the exported frame grid
  reel inspect --json --at 2 FILE   Read IDs and screen bounds as JSON
  reel inspect --sheet frames.png FILE
                                    See preview frames from the entire sequence
  reel still --scale 0.25 --at 1 -o draft.png FILE
                                    Quickly check lighting, materials and occlusion
  reel render -o film.mp4 FILE      Encode at the script's full resolution
  reel render --scale 2 -o film-2x.mp4 FILE
                                    Double both output dimensions
  reel import -o part.glb part.blend
                                    Convert a Blender mesh for use in a world

Start the file with imports, then declare file-local values and the video.
A part declares props with defaults. A use supplies values and a placement.

  import nereid from "./submersible/nereid.reel"
  let paint = #EF702A
  video "Nereid"
    size 1280x720 fps 30
  scene survey 4s
    world style=clay
      camera eye=5.5,3.35,5.2 target=0,1.39,-0.1 orbit=15
      use nereid hullColor=${paint} boltCount=6

Use {propName} inside a part. Create ellipses with loft/section,
round profiles with lathe/point, and repeated objects with radial.
For a browser preview, run make web in the repository and serve web/
over HTTP. Open the studio to orbit, cut, pick parts and edit the source.
`

func threeDHelp(args []string, out, errs io.Writer) int {
	if len(args) > 1 || (len(args) == 1 && args[0] != "--help" && args[0] != "-h" && args[0] != "help") {
		fmt.Fprintln(errs, "usage: reel 3d --help")
		return 2
	}
	fmt.Fprint(out, guide3D)
	return 0
}

const inspectUsage = `usage: reel inspect [--at SEC | --from SEC --to SEC --every-frames N] [--ascii] [--width COLS] [--bounds] [--json] [--sheet PATH.png] [--thumb-width PX] FILE

Times are seconds on the full video timeline. Each time selects the zero-based
output frame displayed then. At the end of the video, inspect the final frame.
A range starts on the frame displayed at --from (default 0) and steps through
--to (default end), inclusive. The default stride is one second of frames.
The default single sample is frame zero. --sheet alone samples the full video
at the default stride. A sheet contains actual preview frames in reading order,
with timestamps and frame indices. --thumb-width sets tile width (32–1024 px,
default 240). Choose a wider stride or smaller tiles for the 16-megapixel budget.

Text shows an ASCII bounding-box map by default. --bounds adds a table.
Use --ascii=false for the table alone. --width sets 12–160 columns (default 48).
--json returns detailed objects and bounds, and --json --ascii adds the map.
Bounds use percentages of the viewport, with (0,0) at the top left. Projected
boxes ignore occlusion. Use reel still to verify materials and pixel coverage.
`

func inspect(args []string, out, errs io.Writer) int {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	fs.SetOutput(errs)
	at := fs.Float64("at", 0, "single time in seconds")
	from := fs.Float64("from", 0, "range start in seconds")
	to := fs.Float64("to", 0, "range end in seconds")
	every := fs.Int("every-frames", 0, "range stride in frames")
	asJSON := fs.Bool("json", false, "machine-readable bounds")
	asASCII := fs.Bool("ascii", true, "draw a bounding-box diagram")
	bounds := fs.Bool("bounds", false, "print numeric bounds")
	width := fs.Int("width", 48, "ASCII columns")
	sheet := fs.String("sheet", "", "write a PNG contact sheet of sampled frames")
	thumbWidth := fs.Int("thumb-width", 240, "preview frame width in the contact sheet")
	fs.Usage = func() { fmt.Fprint(errs, inspectUsage) }
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	seen := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { seen[f.Name] = true })
	rangeMode := seen["from"] || seen["to"] || seen["every-frames"] || seen["sheet"] && !seen["at"]
	if fs.NArg() != 1 || seen["at"] && rangeMode {
		fs.Usage()
		return 2
	}
	if *width < 12 || *width > 160 || seen["every-frames"] && *every < 1 {
		fmt.Fprintln(errs, "reel inspect: use 12–160 ASCII columns and a positive frame stride")
		return 2
	}
	file := fs.Arg(0)
	if seen["thumb-width"] && (!seen["sheet"] || *thumbWidth < 32 || *thumbWidth > 1024) {
		fmt.Fprintln(errs, "reel inspect: --thumb-width needs --sheet and a width of 32–1024 pixels")
		return 2
	}
	if seen["sheet"] {
		if err := checkSheetPath(file, *sheet); err != nil {
			fmt.Fprintln(errs, "reel inspect:", err)
			return 2
		}
	}
	src, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintln(errs, "reel inspect:", err)
		return 1
	}
	rep := app.CheckWith(string(src), filepath.Dir(file), offlineVoice)
	if !rep.OK {
		if *asJSON {
			_ = json.NewEncoder(out).Encode(rep)
		} else {
			fmt.Fprint(errs, rep.FormatText(file))
		}
		return 1
	}
	cv, err := canvas.New()
	if err != nil {
		fmt.Fprintln(errs, "reel inspect:", err)
		return 1
	}
	in, err := app.NewInspector(rep, cv)
	if err != nil {
		fmt.Fprintln(errs, "reel inspect:", err)
		return 1
	}
	start, end := *at, *at
	if rangeMode {
		start, end = *from, in.Duration
		if seen["to"] {
			end = *to
		}
	}
	if !(start >= 0 && end >= start && end <= in.Duration) {
		fmt.Fprintf(errs, "reel inspect: times must be in increasing order within 0..%gs\n", in.Duration)
		return 2
	}
	stride := in.FPS
	if seen["every-frames"] {
		stride = *every
	}
	frameAt := func(t float64) int {
		return min(in.FrameCount-1, int(math.Floor(t*float64(in.FPS)+1e-9)))
	}
	first, last := frameAt(start), frameAt(end)
	if seen["sheet"] {
		img, err := in.ContactSheet(cv, first, last, stride, *thumbWidth)
		if err == nil {
			err = writeSheetPNG(*sheet, img)
		}
		if err != nil {
			fmt.Fprintln(errs, "reel inspect:", err)
			return 1
		}
	}
	draw := *asASCII && (!*asJSON || seen["ascii"])
	symbols := make(map[string]int)
	var sceneName, lastLegend string
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	if *asJSON {
		fmt.Fprintf(out, `{"width":%d,"height":%d,"fps":%d,"duration":%g,"frame_count":%d,"bounds_unit":"percent","frames":[`, in.Width, in.Height, in.FPS, in.Duration, in.FrameCount)
	} else {
		fmt.Fprintf(out, "%dx%d  %d fps  %d frames  %.3fs  | projected bounds, viewport %%\n", in.Width, in.Height, in.FPS, in.FrameCount, in.Duration)
	}
	for i := first; ; i += stride {
		frame, err := in.At(float64(i) / float64(in.FPS))
		if err != nil {
			fmt.Fprintln(errs, "reel inspect:", err)
			return 1
		}
		var rows []string
		var legend []inspectMark
		if draw {
			if frame.Scene != sceneName {
				clear(symbols)
				sceneName, lastLegend = frame.Scene, ""
			}
			height := min(80, max(3, int(math.Round(float64(*width*in.Height)/float64(2*in.Width)))))
			rows, legend = inspectDiagram(frame, symbols, *width, height)
		}
		if *asJSON {
			if i != first {
				fmt.Fprint(out, ",")
			}
			// A hundredth of a viewport percent is under one pixel even at 4K.
			// Trim floating-point tails so a range stays readable in agent context.
			for j := range frame.Objects {
				b := &frame.Objects[j].Bounds
				b.X, b.Y = roundPercent(b.X), roundPercent(b.Y)
				b.W, b.H = roundPercent(b.W), roundPercent(b.H)
			}
			frame.Time = math.Round(frame.Time*1e6) / 1e6
			frame.SceneTime = math.Round(frame.SceneTime*1e6) / 1e6
			record := struct {
				Frame int `json:"frame"`
				app.InspectionFrame
				ASCII  []string      `json:"ascii,omitempty"`
				Legend []inspectMark `json:"legend,omitempty"`
			}{i, frame, rows, legend}
			if err := enc.Encode(record); err != nil {
				fmt.Fprintln(errs, err)
				return 1
			}
		} else {
			fmt.Fprintf(out, "\nf%d  %.3fs  %s  +%.3fs\n", i, frame.Time, frame.Scene, frame.SceneTime)
			for _, row := range rows {
				fmt.Fprintln(out, row)
			}
			if len(legend) != 0 {
				counts := map[string]int{}
				for _, mark := range legend {
					counts[mark.Label]++
				}
				items := make([]string, len(legend))
				for j, mark := range legend {
					label := mark.Label
					if counts[label] > 1 {
						label = mark.ID
					}
					items[j] = mark.Mark + "=" + label
				}
				text := strings.Join(items, "  ")
				if text != lastLegend {
					fmt.Fprintln(out, text)
					lastLegend = text
				}
			}
			if *bounds || !draw {
				for _, object := range frame.Objects {
					label := object.Label
					if label != "" && label != object.Kind && label != object.ID {
						label = " " + strconv.Quote(label)
					} else {
						label = ""
					}
					fmt.Fprintf(out, "  %s%s  %s  x=%.1f y=%.1f w=%.1f h=%.1f\n",
						object.ID, label, object.Visibility, object.Bounds.X, object.Bounds.Y, object.Bounds.W, object.Bounds.H)
				}
			}
		}
		if last-i < stride {
			break
		}
	}
	if *asJSON {
		fmt.Fprintln(out, "]}")
	}
	return 0
}

func roundPercent(n float64) float64 { return math.Round(n*100) / 100 }

type inspectMark struct {
	Mark  string `json:"mark"`
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Use viewport boxes, with large ones underneath the details they contain.
// Room coordinates and depth cannot be inferred from this ASCII projection.
func inspectDiagram(frame app.InspectionFrame, symbols map[string]int, width, height int) ([]string, []inspectMark) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	grid := make([][]byte, height)
	for y := range grid {
		grid[y] = []byte(strings.Repeat(" ", width))
	}
	type box struct {
		left, top, right, bottom int
		mark                     byte
	}
	var boxes []box
	var legend []inspectMark
	overflow := 0
	for _, o := range frame.Objects {
		if o.Visibility != "in-frame" && o.Visibility != "partial" {
			continue
		}
		key := o.Layer + "\x00" + o.ID
		n, found := symbols[key]
		if !found {
			n = len(symbols)
			symbols[key] = n
		}
		mark := byte('*')
		if n < len(alphabet) {
			mark = alphabet[n]
			label := o.Label
			if label == "" {
				label = o.ID
			}
			legend = append(legend, inspectMark{string(mark), o.ID, label})
		} else {
			overflow++
		}
		b := o.Bounds
		col := func(n float64) int { return min(width-1, max(0, int(math.Floor(n*float64(width)/100)))) }
		row := func(n float64) int { return min(height-1, max(0, int(math.Floor(n*float64(height)/100)))) }
		boxes = append(boxes, box{col(b.X), row(b.Y), col(b.X + b.W), row(b.Y + b.H), mark})
	}
	if overflow > 0 {
		legend = append(legend, inspectMark{"*", "", fmt.Sprintf("%d more", overflow)})
	}
	area := func(b box) int { return (b.right - b.left + 1) * (b.bottom - b.top + 1) }
	slices.SortStableFunc(boxes, func(a, b box) int { return area(b) - area(a) })
	for _, b := range boxes {
		for x := b.left; x <= b.right; x++ {
			grid[b.top][x] = '-'
			grid[b.bottom][x] = '-'
		}
		for y := b.top; y <= b.bottom; y++ {
			grid[y][b.left] = '|'
			grid[y][b.right] = '|'
		}
		grid[b.top][b.left], grid[b.bottom][b.right] = b.mark, b.mark
	}
	rows := make([]string, len(grid))
	for i, g := range grid {
		rows[i] = "|" + string(g) + "|"
	}
	return rows, legend
}
