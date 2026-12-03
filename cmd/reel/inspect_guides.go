package main

import (
	"fmt"
	"image/color"
	"image/draw"
	"io"
	"math"
	"strconv"
	"strings"
)

// Coordinates use the authored viewport in percent, independent of the size
// of the ASCII diagram or preview image. Rectangles include all four edges.
type inspectGuideRect struct {
	Name   string  `json:"name"`
	Left   float64 `json:"left"`
	Top    float64 `json:"top"`
	Right  float64 `json:"right"`
	Bottom float64 `json:"bottom"`
}

type inspectGuide struct {
	Name       string             `json:"name"`
	Mark       string             `json:"mark"`
	X          []float64          `json:"x,omitempty"`
	Y          []float64          `json:"y,omitempty"`
	Rectangles []inspectGuideRect `json:"rectangles,omitempty"`
	Diagonals  [][4]float64       `json:"segments,omitempty"` // x1, y1, x2, y2
	ink        color.RGBA
}

type inspectGuides []inspectGuide

// A crop uses the largest centered rectangle of the requested aspect ratio.
// Its single set of edges drives measurement, the diagram and the preview.
func centeredCrop(w, h, cropW, cropH int) inspectGuide {
	ratio := float64(cropW) / float64(cropH)
	width := min(float64(w), float64(h)*ratio)
	height := min(float64(h), float64(w)/ratio)
	x := 50 * (float64(w) - width) / float64(w)
	y := 50 * (float64(h) - height) / float64(h)
	aspect := aspectRatio(cropW, cropH)
	name := aspect
	if cropW == cropH {
		name = "square"
	}
	return inspectGuide{Name: name, Mark: "#", ink: color.RGBA{248, 132, 223, 255},
		Rectangles: []inspectGuideRect{{aspect, x, y, 100 - x, 100 - y}}}
}

func (guides inspectGuides) withCrop(spec string, w, h int) (inspectGuides, error) {
	spec = strings.TrimSpace(spec)
	cropW, cropH := 1, 1
	if spec != "square" {
		a, b, ok := strings.Cut(spec, ":")
		var errW, errH error
		cropW, errW = strconv.Atoi(a)
		cropH, errH = strconv.Atoi(b)
		if !ok || errW != nil || errH != nil || cropW < 1 || cropH < 1 {
			return nil, fmt.Errorf("--crop needs square or a positive integer aspect ratio such as 4:5")
		}
	}
	g := centeredCrop(w, h, cropW, cropH)
	rect := g.Rectangles[0]
	if rect.Left >= rect.Right || rect.Top >= rect.Bottom {
		return nil, fmt.Errorf("crop ratio %q has no representable area in this viewport", spec)
	}
	for _, existing := range guides {
		if existing.Name == g.Name {
			return guides, nil
		}
	}
	return append(guides, g), nil
}

func parseInspectGuides(spec string, w, h int) (inspectGuides, error) {
	if strings.TrimSpace(spec) == "" {
		return nil, nil
	}
	if w < 1 || h < 1 {
		return nil, fmt.Errorf("composition guides need a positive viewport size")
	}
	var guides inspectGuides
	seen := map[string]bool{}
	for _, field := range strings.Split(spec, ",") {
		name := strings.TrimSpace(field)
		if seen[name] {
			continue
		}
		seen[name] = true
		g := inspectGuide{Name: name}
		switch name {
		case "center":
			g.Mark, g.ink = "+", color.RGBA{255, 255, 255, 255}
			g.X = []float64{50}
			g.Y = g.X
		case "thirds":
			g.Mark, g.ink = ".", color.RGBA{103, 224, 255, 255}
			g.X = []float64{100.0 / 3, 200.0 / 3}
			g.Y = g.X
		case "golden":
			g.Mark, g.ink = ":", color.RGBA{255, 202, 92, 255}
			g.X = []float64{100 - 100/math.Phi, 100 / math.Phi}
			g.Y = g.X
		case "square":
			g = centeredCrop(w, h, 1, 1)
		case "safe":
			g.Mark, g.ink = "~", color.RGBA{144, 243, 157, 255}
			g.Rectangles = []inspectGuideRect{
				{"action", 5, 5, 95, 95}, {"title", 10, 10, 90, 90},
			}
		case "diagonals":
			g.Mark, g.ink = "/", color.RGBA{220, 198, 255, 255}
			g.Diagonals = [][4]float64{{0, 0, 100, 100}, {0, 100, 100, 0}}
		default:
			return nil, fmt.Errorf("unknown guide %q; choose center, thirds, golden, square, safe or diagonals", name)
		}
		guides = append(guides, g)
	}
	return guides, nil
}

func (guides inspectGuides) WriteText(out io.Writer) {
	coords := func(values ...float64) string {
		s := make([]string, len(values))
		for i, v := range values {
			s[i] = strconv.FormatFloat(roundPercent(v), 'f', -1, 64)
		}
		return strings.Join(s, ",")
	}
	for _, g := range guides {
		fmt.Fprintf(out, "  guide %s (%s, #%02X%02X%02X)  viewport %%", g.Name, g.Mark, g.ink.R, g.ink.G, g.ink.B)
		if len(g.X) > 0 {
			fmt.Fprintf(out, "  x=%s  y=%s", coords(g.X...), coords(g.Y...))
		}
		for _, r := range g.Rectangles {
			fmt.Fprintf(out, "  %s=(%s)..(%s)", r.Name, coords(r.Left, r.Top), coords(r.Right, r.Bottom))
		}
		for _, s := range g.Diagonals {
			fmt.Fprintf(out, "  (%s)..(%s)", coords(s[0], s[1]), coords(s[2], s[3]))
		}
		fmt.Fprintln(out)
	}
}

// Both previews sample the same segments. Flooring matches inspectDiagram's
// object placement; the far viewport edge belongs to the last visible cell.
func (g inspectGuide) rasterize(w, h int, plot func(x, y, step int)) {
	if w <= 0 || h <= 0 {
		return
	}
	cell := func(percent float64, size int) int {
		return min(size-1, int(math.Floor(percent*float64(size)/100)))
	}
	line := func(left, top, right, bottom float64) {
		x, y := cell(left, w), cell(top, h)
		dx, dy := cell(right, w)-x, cell(bottom, h)-y
		length := max(dx, -dx, dy, -dy)
		plot(x, y, 0)
		for i := 1; i <= length; i++ {
			t := float64(i) / float64(length)
			plot(x+int(math.Round(t*float64(dx))), y+int(math.Round(t*float64(dy))), i)
		}
	}
	for _, x := range g.X {
		line(x, 0, x, 100)
	}
	for _, y := range g.Y {
		line(0, y, 100, y)
	}
	for _, r := range g.Rectangles {
		line(r.Left, r.Top, r.Right, r.Top)
		line(r.Left, r.Bottom, r.Right, r.Bottom)
		line(r.Left, r.Top, r.Left, r.Bottom)
		line(r.Right, r.Top, r.Right, r.Bottom)
	}
	for _, s := range g.Diagonals {
		line(s[0], s[1], s[2], s[3])
	}
}

// Draw guides on the empty diagram before object boxes and labels.
func (guides inspectGuides) DrawASCII(grid [][]byte) {
	if len(grid) == 0 {
		return
	}
	for _, g := range guides {
		g.rasterize(len(grid[0]), len(grid), func(x, y, _ int) {
			grid[y][x] = g.Mark[0]
		})
	}
}

func (guides inspectGuides) DrawImage(img draw.Image) {
	b := img.Bounds()
	for _, g := range guides {
		g.rasterize(b.Dx(), b.Dy(), func(x, y, step int) {
			// Dark and light segments keep the guide visible over both highlights and shadows.
			ink := g.ink
			if step%8 >= 6 {
				ink = color.RGBA{39, 44, 50, 255}
			}
			img.Set(x+b.Min.X, y+b.Min.Y, ink)
		})
	}
}
