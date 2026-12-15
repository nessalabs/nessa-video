package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"strings"

	"github.com/nessalabs/nessa-video/internal/assetlib"
	"github.com/nessalabs/nessa-video/internal/resolve"
	"github.com/nessalabs/nessa-video/scene3d"
)

type modelInfo struct {
	Name       string     `json:"name"`
	Pack       string     `json:"pack"`
	Tint       string     `json:"tint"`
	Import     string     `json:"import"`
	Use        string     `json:"use"`
	Dimensions [3]float64 `json:"size_m"`
	Triangles  int        `json:"triangles"`
}

func describeModel(m assetlib.Model) (modelInfo, string, error) {
	scene := m.Import() + "\nvideo \"" + m.Name + "\"\n  size 640x640 fps 24\nscene preview 2s\n  world style=clay shadows=48 bg=#E9EDF1 light=.5,1,.65\n    use " + m.Name + "\n"
	r := resolve.Script(scene)
	if r.Diags.HasErrors() {
		return modelInfo{}, "", fmt.Errorf("%s: %v", m.Name, r.Diags)
	}
	objects := r.Video.Scenes[0].World.Objects
	lo, hi, ok := scene3d.InitialBounds(objects)
	if !ok {
		return modelInfo{}, "", fmt.Errorf("empty asset %s", m.Name)
	}
	info := modelInfo{Name: m.Name, Pack: m.Pack, Import: m.Import(), Use: "use " + m.Name, Tint: m.Tint, Dimensions: [3]float64{hi.X - lo.X, hi.Y - lo.Y, hi.Z - lo.Z}}
	for _, o := range objects {
		info.Triangles += o.Mesh.TriangleCount()
	}
	for i, x := range info.Dimensions {
		info.Dimensions[i] = math.Round(x*10000) / 10000
	}
	x, y, z := (lo.X+hi.X)/2, (lo.Y+hi.Y)/2, (lo.Z+hi.Z)/2
	w, h, d := info.Dimensions[0], info.Dimensions[1], info.Dimensions[2]
	span := max(.83*w+.56*d, .91*h+.24*w+.35*d)
	eye := span * 2.04
	scene += fmt.Sprintf("    camera eye=%.6f,%.6f,%.6f target=%.6f,%.6f,%.6f fov=34\n", x+eye*.509, y+eye*.414, z+eye*.756, x, y, z)
	return info, scene, nil
}
func assetsCommand(args []string, out, stderr io.Writer) int {
	fs := flag.NewFlagSet("assets", flag.ContinueOnError)
	fs.SetOutput(stderr)
	game := fs.Bool("game", false, "emit one game placement per role, alias or model name")
	jsonOut := fs.Bool("json", false, "include dimensions in metres, triangles and snippets")
	source := fs.Bool("source", false, "emit matching editable part declarations")
	scene := fs.Bool("scene", false, "emit a framed example for one exact name")
	parseErr := fs.Parse(args)
	modes := 0
	for _, enabled := range []bool{*game, *jsonOut, *source, *scene} {
		if enabled {
			modes++
		}
	}
	if parseErr != nil || modes > 1 || (!*game && fs.NArg() > 1) {
		fmt.Fprintln(stderr, "usage: reel assets [--json | --source | --scene] [QUERY]\n       reel assets --game [QUERY ...]")
		return 2
	}
	if *game {
		queries := fs.Args()
		if len(queries) == 0 {
			queries = []string{"player", "car", "star", "finish", "parcel", "delivery"}
		}
		status := 0
		seen := map[string]bool{}
		for _, q := range queries {
			line, err := assetlib.GamePlacement(q)
			if err != nil {
				fmt.Fprintln(stderr, err)
				status = 1
				continue
			}
			if !seen[line] {
				fmt.Fprintln(out, "    "+line)
				seen[line] = true
			}
		}
		return status
	}
	models, err := assetlib.Models()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	query := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(fs.Arg(0)), " ", "-"))
	exact := false
	for _, m := range models {
		if m.Name == query {
			exact = true
		}
	}
	var result []modelInfo
	found := false
	for _, m := range models {
		if m.Name != query && (*scene || exact || (!strings.Contains(m.Name, query) && m.Pack != query)) {
			continue
		}
		found = true
		switch {
		case *source:
			fmt.Fprintln(out, m.Source)
		case *scene || *jsonOut:
			info, s, err := describeModel(m)
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			if *scene {
				fmt.Fprint(out, s)
				return 0
			}
			result = append(result, info)
		default:
			fmt.Fprintln(out, m.Import())
		}
	}
	if *jsonOut {
		if result == nil {
			result = []modelInfo{}
		}
		if err := json.NewEncoder(out).Encode(result); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	if !found {
		fmt.Fprintln(stderr, "no matching model, run reel assets for names")
		return 1
	}
	return 0
}
