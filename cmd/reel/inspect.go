package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nessalabs/nessa-video/internal/app"
	"github.com/nessalabs/nessa-video/internal/render/canvas"
)

const guide3D = `Build and inspect a Reel 3D scene

  reel ref 3d                       Full syntax and runnable examples
  reel 3d help lighting             Aim the sun, color it and set sky fill
  reel ref web                      Browser preview, controls and file loading
  reel float --timeout 12s FILE     Play a narrated desktop overlay on macOS
  reel check --json FILE            Check imports, variables, parts and geometry
  reel inspect --at 1 FILE          See object bounds and a legend at one second
  reel inspect --from 0 --to 3 --every-frames 15 --bounds FILE
                                    Sample a range on the exported frame grid
  reel inspect --json --at 2 FILE   Read IDs and screen bounds as JSON
  reel inspect --at 4 --focus porthole --ascii=false FILE
                                    Count placed geometry and locate each instance
  reel inspect --at 4 --focus porthole --crop square --overlaps FILE
                                    Measure crop loss and pairwise box overlap
  reel inspect --summary --crop square --sheet worst.png FILE
                                    Scan every frame for issue ranges and fixes
  reel inspect --at 4 --focus 3d/inspection-port-1/porthole-1 FILE
                                    Inspect one instance by its full path
  reel inspect --focus rail --section end,knot:4 examples/swept-rail.reel
                                    Measure rail openings at its end and fourth path knot
  reel inspect --at 7 --exposure --focus silver-door examples/pashupatinath.reel
                                    Compare visible doorway pixels with the whole shot
  reel inspect --at 4 --guides golden,square --sheet guides.png FILE
                                    Check composition on the diagram and a draft
  reel inspect --sheet frames.png FILE
                                    See preview frames from the entire sequence
  reel still --scale 0.25 --at 1 -o draft.png FILE
                                    Quickly check lighting, materials and occlusion
  reel render -o film.mp4 FILE      Encode at the script's full resolution
  reel render --renderer cycles --samples 32 --audio score.wav -o studio.mp4 FILE
                                    Trace the 3D world in local Blender and add a soundtrack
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
round profiles with lathe/point, straight rows with repeat 6 step=.2,0,0,
and rings with radial. Inside a lathe use paint y=.4,.6 color=#267078 to tint
a height band directly on the mesh. Later paint rows win where bands overlap.
Read reel 3d help repeat for rows and rings. Use reel 3d help extrude for plates
with holes and reel 3d help sweep for a custom profile following a curved path.
Give wood and metal the same tint with named materials. See reel 3d help material.
Use world style=studio for native reflections on metal and varnished wood.
Use world style=daylight for outdoor scenes with a sun and broad sky fill.
Set sun-color, sky-color, sun-intensity and sky-intensity on the daylight world.
Nest point X Y Z rows inside tube for a one-off curve. See reel 3d help tube.
For a vessel, cable or rail, share one route between its surface and travelers:

  path route
    point -1 0 0
    point 0 0.6 0
    point 1 0 0
  tube name=wall path=route radius=.16 sides=24 opening=160
  landmark lip on=wall end=end angle=80
  callout "Outlet" target=lip offset=72,-42
  use bead as=pulse follow=route duration=3s scale=.14

These lines go inside a world or part. Import bead from "std:markers" at the top.
Use camera follow=pulse eye=0,1,4 target=0,0,0 fov=32 inside the world to
track the pulse. Set your own lens, orbit and angle for any component.
A fixed side view shows how far a subject travels. Follow the subject for a close-up.
On a 2D stage, camera follow=#parcel zoom=1.4 follows the current layout box.
For a joint, use pointer snap=mount pin=hole, then add rotation-only pose keys.
Import pointer from "std:instruments". Set tipY to change reach without scaling the pivot.
Use reel 3d help align for centers and aligned joints, or reel 3d help rim for
labels that follow a lathe or loft edge as its mesh resolution changes.
Use reel 3d help place for a moving handoff, or reel 3d help walk for a crowd.
Try examples/heart-references.reel and examples/village-place.reel.

For a browser preview, run make web in the repository and serve web/
over HTTP. Open the studio to orbit, cut, pick parts and edit the source.
`

func threeDHelp(args []string, out, errs io.Writer) int {
	if len(args) == 2 && (args[0] == "help" || args[0] == "--help") {
		if topic, ok := guide3DTopics[args[1]]; ok {
			fmt.Fprint(out, topic)
			return 0
		}
	}
	if len(args) > 1 || (len(args) == 1 && args[0] != "--help" && args[0] != "-h" && args[0] != "help") {
		fmt.Fprintln(errs, "usage: reel 3d --help | reel 3d help align|rim|place|walk|repeat|material|lighting|extrude|sweep|tube")
		return 2
	}
	fmt.Fprint(out, guide3D)
	return 0
}

const inspectUsage = `usage: reel inspect [--at SEC | --from SEC --to SEC --every-frames N] [--summary] [--ascii] [--width COLS] [--bounds] [--focus NAME|PATH] [--exclude ID] [--position] [--exposure] [--measure PIN,SEAT[,TIP,TOWARD]] [--clearance A,B] [--section STATIONS [--expect-openings COUNTxWIDTHxHEIGHT] [--expect-spacing I,J,METRES] [--tolerance METRES]] [--guides LIST] [--crop square|W:H] [--overlaps] [--json] [--sheet PATH.png] [--thumb-width PX] FILE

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

--focus selects placed 3D components by name, primitive inspect label, or exact
3d/... path. Read each match's geometry counts and child assembly paths. Copy
a child path to narrow the next query. Counts include occluded/offscreen parts.
For a 2D stage element use its camera reference (--focus '#parcel') or full 2d/... ID.
For ranges, a frame may have zero matches; the command fails if all frames miss.
--section uses --focus to select one swept or extruded mesh. It measures the
openings at the requested sections in profile axes, in placed metres.
Separate stations with commas. Use start or end, knot:N for a one-based
control point on a sweep, or middle on an extrusion. --at selects a video frame (default 0).
--expect-openings checks every listed station. 2x.270x.230 expects two openings
each .270 m wide and .230 m high. For differing sizes list groups separated by
commas in reported order. Use 0 to require a solid section. Width and height
each have an absolute tolerance in metres (default .000001). A mismatch prints
the measurements and exits 1. --expect-spacing I,J,METRES checks center distance
between two one-based opening indices; repeat it for more pairs. Openings are
ordered left-to-right, then bottom-to-top in profile axes. Use --json for
numeric values and pass/fail.
  reel inspect --focus rail --section end,knot:4 --expect-openings 2x.225x.230 examples/swept-rail.reel
--clearance A,B finds the shortest world-space distance between two mesh surfaces.
Use two disjoint components selected by unique names, inspect labels or full paths.
Zero means their surfaces touch or cross. A fully enclosed shell has a positive gap
when the boundaries are separate. The two witness points are XYZ in metres.
With --summary, inspect every output frame in the range and report the largest
gap, its earliest frame and the two points. Subframe motion is unsampled.
  reel inspect --summary --clearance 'Pulmonary artery cutaway,Right pulmonary artery' examples/heart-references.reel
--measure pin,seat measures the world-space gap in metres. Add tip,toward to
measure both directions in degrees. --summary reports their worst sampled frames.
--exposure renders the final native display at authored resolution. Add --focus
to compare each matching 3D placement with the whole frame, including the sky.
Counts use unannotated visible mesh pixel centers. Thin antialiased edges and
translucent trails can mix colors. Zero visible pixels has no exposure reading.
Dark is Rec.709 display luma below 20%, near-black below 2.5%, and clipped is
any display channel at or above 99%. These are display levels. Use --json or
sample with --from, --to and --every-frames.
--position adds screen aspect, axes, pixel boxes and centers (on with --focus).
--guides center,thirds,golden,square,safe,diagonals draws the selected guides on
the ASCII map and sheet, and lists guide locations in text or JSON. Square is
a centered 1:1 crop; safe uses 5% action and 10% title insets on each edge.
With --sheet, cyan corner marks locate the focused objects on the full frame.

--crop square (or a centered aspect ratio such as 9:16) measures the percentage
of each on-screen projected box kept and cut, and the pixels cut at each edge.
Inside boxes include their minimum clearance. --guides square,safe also reports
crop and safe-area measurements. Only positive-area on-screen boxes are measured.
--overlaps reports intersecting boxes in this selection, the intersection in
authored pixels, and the fraction of each box shared. It marks the intersection
with ! in ASCII and red hatching on a sheet. Touching edges and 3D parent/child
pairs are excluded. These measurements describe layout, including occluded items.

--summary scans every frame of the video (or selected time range) and returns
contiguous problem ranges, their peaks, repair suggestions and the worst frame.
It checks overlaps by default; add --crop square or another crop to check both.
Use --overlaps=false for crops alone. A range ends when a frame is clean for
that issue or the scene changes. End times are exclusive. Severity is the
percentage of a box cut or the larger percentage in an overlapping pair; the
earliest frame wins ties. --sheet saves only the worst frame and its guide.
--exclude ID skips an exact instance ID (and its 3D descendants); repeat as
needed, e.g. --exclude 3d/plane-1 for an intentionally overlapping ground plane.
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
	var spacings []spacingExpectation
	fs.Func("expect-spacing", "assert opening center distance I,J,METRES, repeatable", func(s string) error {
		pair, err := parseSpacingExpectation(s)
		if err == nil {
			spacings = append(spacings, pair)
		}
		return err
	})
	section := fs.String("section", "", "measure profile openings at comma-separated stations")
	expectOpenings := fs.String("expect-openings", "", "assert the count and dimensions of openings at each section")
	tolerance := fs.Float64("tolerance", 1e-6, "absolute opening dimension tolerance in metres")
	clearance := fs.String("clearance", "", "measure the distance between two triangle surfaces in metres")
	measure := fs.String("measure", "", "measure a pair of 3D contact points and optionally a direction pair")
	focus := fs.String("focus", "", "select a 2D #id or a 3D component name, inspect label, or instance path")
	position := fs.Bool("position", false, "include pixel bounds, centers and screen axes")
	exposure := fs.Bool("exposure", false, "measure native display luma and clipping for the frame and focused 3D placements")
	guideList := fs.String("guides", "", "comma-separated composition guides")
	crop := fs.String("crop", "", "measure a centered square or W:H crop")
	overlaps := fs.Bool("overlaps", false, "report pairwise intersections of projected component boxes")
	summary := fs.Bool("summary", false, "scan every frame and report issue ranges and fixes")
	var excluded []string
	fs.Func("exclude", "exclude an object ID, repeatable", func(s string) error {
		s = strings.TrimSpace(s)
		if s == "" {
			return errors.New("use an object ID from the inspect report")
		}
		excluded = append(excluded, s)
		return nil
	})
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
	*focus = strings.TrimSpace(*focus)
	var stations []string
	var expected []openingExpectation
	hasExpectations := seen["expect-openings"] || seen["expect-spacing"]
	if hasExpectations && !seen["section"] || seen["tolerance"] && !hasExpectations {
		fmt.Fprintln(errs, "reel inspect: --expect-openings and --expect-spacing need --section; --tolerance needs an expectation")
		return 2
	}
	if seen["section"] {
		if *focus == "" {
			fmt.Fprintln(errs, "reel inspect: --section needs --focus with a unique placed component or 3d/... path")
			return 2
		}
		for _, key := range []string{"measure", "clearance", "exposure", "summary", "from", "to", "every-frames", "guides", "crop", "sheet", "exclude", "overlaps", "ascii", "bounds", "width", "position", "thumb-width"} {
			if seen[key] {
				fmt.Fprintf(errs, "reel inspect: use --section with --focus, --at, --expect-openings, --expect-spacing, --tolerance or --json; remove --%s\n", key)
				return 2
			}
		}
		for _, station := range strings.Split(*section, ",") {
			station = strings.TrimSpace(station)
			if station == "" {
				fmt.Fprintln(errs, "reel inspect: --section needs stations such as end,knot:4")
				return 2
			}
			stations = append(stations, station)
		}
		if seen["expect-openings"] {
			var err error
			expected, err = parseOpeningExpectations(*expectOpenings)
			if err != nil {
				fmt.Fprintln(errs, "reel inspect:", err)
				return 2
			}
		}
		if !(*tolerance >= 0 && *tolerance < math.Inf(1)) {
			fmt.Fprintln(errs, "reel inspect: --tolerance must be finite and nonnegative, in metres")
			return 2
		}
	}
	if seen["focus"] && *focus == "" {
		fmt.Fprintln(errs, "reel inspect: --focus needs a 2D #id or a 3D component name, inspect label, or instance path")
		return 2
	}
	if *focus != "" && !seen["position"] {
		*position = true
	}
	rangeMode := seen["from"] || seen["to"] || seen["every-frames"] || (seen["sheet"] || *summary) && !seen["at"]
	if fs.NArg() != 1 || seen["at"] && rangeMode {
		fs.Usage()
		return 2
	}
	if *width < 12 || *width > 160 || seen["every-frames"] && *every < 1 {
		fmt.Fprintln(errs, "reel inspect: use 12–160 ASCII columns and a positive frame stride")
		return 2
	}
	if *summary {
		if seen["every-frames"] && *every != 1 {
			fmt.Fprintln(errs, "reel inspect: --summary needs a frame stride of 1 for exact issue ranges")
			return 2
		}
		if !seen["overlaps"] {
			*overlaps = true
		}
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
	screen := inspectScreen(in.Width, in.Height)
	guides, err := parseInspectGuides(*guideList, in.Width, in.Height)
	if err == nil && seen["crop"] {
		guides, err = guides.withCrop(*crop, in.Width, in.Height)
	}
	if err != nil {
		fmt.Fprintln(errs, "reel inspect:", err)
		return 2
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
	if seen["section"] {
		return runSection(in, first, *focus, stations, expected, spacings, *tolerance, *asJSON, out, errs)
	}
	if seen["clearance"] {
		for _, flag := range []string{"measure", "focus", "guides", "crop", "sheet", "exclude", "overlaps", "ascii", "bounds", "width", "position", "exposure"} {
			if seen[flag] {
				fmt.Fprintf(errs, "reel inspect: use --clearance with time options, --summary or --json; remove --%s\n", flag)
				return 2
			}
		}
		if *summary {
			stride = 1
		}
		return runClearance(in, *clearance, first, last, stride, *summary, *asJSON, out, errs)
	}
	if seen["measure"] {
		for _, flag := range []string{"exposure", "focus", "guides", "crop", "sheet", "exclude", "overlaps", "ascii", "bounds", "width", "position"} {
			if seen[flag] {
				fmt.Fprintf(errs, "reel inspect: --%s describes layout, use --measure with time options, --summary or --json\n", flag)
				return 2
			}
		}
		if *summary {
			stride = 1
		}
		return runMeasure(in, *measure, first, last, stride, *summary, *asJSON, out, errs)
	}
	if *exposure {
		for _, other := range []string{"guides", "crop", "sheet", "exclude", "overlaps", "ascii", "bounds", "width", "position", "summary"} {
			if seen[other] {
				fmt.Fprintf(errs, "reel inspect: --exposure works with --focus, time options and --json; remove --%s\n", other)
				return 2
			}
		}
		return runExposure(in, cv, *focus, first, last, stride, *asJSON, out, errs)
	}
	sample := func(seconds float64) (app.InspectionFrame, error) {
		f, err := in.AtComponent(seconds, *focus)
		if len(excluded) > 0 {
			f.Objects = slices.DeleteFunc(f.Objects, func(o app.InspectionObject) bool {
				for _, id := range excluded {
					if id == o.ID || o.Layer == "3d" && strings.HasPrefix(o.ID, id+"/") {
						return true
					}
				}
				return false
			})
		}
		return f, err
	}
	if *summary {
		if !*overlaps && !slices.ContainsFunc(guides, func(g inspectGuide) bool { return len(g.Rectangles) > 0 }) {
			fmt.Fprintln(errs, "reel inspect: --summary needs a crop rectangle or --overlaps")
			return 2
		}
		opts := summaryOptions{first: first, last: last, guides: guides, overlaps: *overlaps,
			focus: *focus, excluded: excluded, asJSON: *asJSON, sheet: *sheet, thumbWidth: *thumbWidth}
		return runInspectSummary(in, cv, sample, opts, out, errs)
	}
	var sheetImage *image.RGBA
	if seen["sheet"] {
		sheetImage, err = in.ContactSheet(cv, first, last, stride, *thumbWidth, inspectSheetOverlay(sample, screen, *focus, guides, *overlaps))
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
		fmt.Fprintf(out, `{"width":%d,"height":%d,"fps":%d,"duration":%g,"frame_count":%d,"bounds_unit":"percent"`, in.Width, in.Height, in.FPS, in.Duration, in.FrameCount)
		if *position {
			value, _ := json.Marshal(screen)
			fmt.Fprintf(out, `,"screen":%s`, value)
		}
		if len(guides) > 0 {
			value, _ := json.Marshal(guides)
			fmt.Fprintf(out, `,"guides":%s`, value)
		}
		fmt.Fprint(out, `,"frames":[`)
	} else {
		fmt.Fprintf(out, "%dx%d  %d fps  %d frames  %.3fs  | projected bounds, viewport %%\n", in.Width, in.Height, in.FPS, in.FrameCount, in.Duration)
		if *position {
			fmt.Fprintln(out, screen)
		}
		guides.WriteText(out)
	}
	matched := false
	for i := first; ; i += stride {
		frame, err := sample(float64(i) / float64(in.FPS))
		if err != nil {
			fmt.Fprintln(errs, "reel inspect:", err)
			return 1
		}
		matched = matched || len(frame.Objects) > 0
		composition := inspectComposition{Crops: inspectCrops(frame.Objects, guides, screen)}
		if *overlaps {
			composition.Overlaps = findInspectOverlaps(frame.Objects, screen)
		}
		var rows []string
		var legend []inspectMark
		if draw {
			if frame.Scene != sceneName {
				clear(symbols)
				sceneName, lastLegend = frame.Scene, ""
			}
			height := min(80, max(3, int(math.Round(float64(*width*in.Height)/float64(2*in.Width)))))
			rows, legend = inspectDiagram(frame, symbols, *width, height, guides, composition.Overlaps, screen)
		}
		if *asJSON {
			if i != first {
				fmt.Fprint(out, ",")
			}
			if err := writeInspectFrameJSON(enc, i, frame, rows, legend, screen, *position, composition); err != nil {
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
			if *bounds || *position || *focus != "" || !draw {
				writeInspectObjects(out, frame.Objects, screen, *bounds, *position)
				if *position {
					for _, tip := range frame.Callouts {
						fmt.Fprintf(out, "  callout %q  tip=(%.1f, %.1f) px\n", tip.Label, tip.X, tip.Y)
					}
				}
			}
			writeInspectCrops(out, composition.Crops)
			if *overlaps {
				composition.Overlaps.WriteText(out)
			}
			if *focus != "" && len(frame.Objects) == 0 {
				fmt.Fprintf(out, "  no matches for %q in this frame\n", *focus)
			}
		}
		if last-i < stride {
			break
		}
	}
	if *asJSON {
		fmt.Fprintln(out, "]}")
	}
	if *focus != "" && !matched {
		fmt.Fprintf(errs, "reel inspect: no scene object matches %q in the sampled frames; inspect without --focus to see top-level IDs\n", *focus)
		return 1
	}
	if sheetImage != nil {
		if err := writeSheetPNG(*sheet, sheetImage); err != nil {
			fmt.Fprintln(errs, "reel inspect:", err)
			return 1
		}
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
func inspectDiagram(frame app.InspectionFrame, symbols map[string]int, width, height int, guides inspectGuides, overlaps inspectOverlaps, screen screenInfo) ([]string, []inspectMark) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	grid := make([][]byte, height)
	for y := range grid {
		grid[y] = []byte(strings.Repeat(" ", width))
	}
	guides.DrawASCII(grid)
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
	markOverlapCells(grid, overlaps, screen)
	rows := make([]string, len(grid))
	for i, g := range grid {
		rows[i] = "|" + string(g) + "|"
	}
	return rows, legend
}
