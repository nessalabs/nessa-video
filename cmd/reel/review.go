package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/nessalabs/nessa-video/internal/app"
	"github.com/nessalabs/nessa-video/internal/diag"
	"github.com/nessalabs/nessa-video/internal/render/canvas"
	"github.com/nessalabs/nessa-video/internal/resolve"
)

//go:embed review.html
var reviewHTML []byte

type reviewShot struct {
	Tree  string         `json:"tree"`
	Name  string         `json:"name"`
	At    float64        `json:"at"`
	Image string         `json:"image"`
	Audit app.WorldAudit `json:"audit"`
}
type reviewData struct {
	Sheets      []string     `json:"sheets,omitempty"`
	Revision    string       `json:"revision"`
	Error       string       `json:"error,omitempty"`
	Diagnostics diag.List    `json:"diagnostics"`
	Shots       []reviewShot `json:"shots"`
}

func writeReview(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".review-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	e := f.Close()
	if err != nil {
		return err
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}

func review(args []string) int {
	fs := flag.NewFlagSet("review", flag.ContinueOnError)
	dir := fs.String("o", "review", "output directory")
	only := fs.String("scene", "", "only update this shot")
	structure := fs.Bool("structure", false, "ASCII and diagnostics without rendering")
	fs.BoolVar(structure, "text", false, "show the assembly tree and ASCII plan without rendering")
	depth := fs.Int("depth", 2, "assembly tree depth (1 to 8)")
	ref := fs.String("reference", "", "PNG/JPEG to compare with shot midpoints")
	profile := fs.Bool("profile", false, "time full frame and five heaviest components in isolation")
	world := fs.Bool("world", false, "probe terrain routes and sightlines against visible geometry")
	geometry := fs.Bool("geometry", false, "audit support, intersections, materials and image contrast")
	temporal := fs.Bool("temporal", false, "compare midpoint neighbors and show start, midpoint and last frame")
	watch := fs.Bool("watch", false, "recheck the entry script on save")
	scale := fs.Float64("scale", .5, "preview scale")
	backend := fs.String("backend", "cpu", "cpu or metal")
	if fs.Parse(args) != nil || fs.NArg() != 1 || *depth < 1 || *depth > 8 || *structure && (*ref != "" || *temporal || *profile) {
		fmt.Fprintln(os.Stderr, "usage: reel review [-profile] [-world] [-geometry] [-reference FILE] [-temporal] [-text | -structure] [-depth N] [-watch] [-scene NAME] [-backend metal] [-o DIR] FILE")
		return 2
	}
	file := fs.Arg(0)
	fail := func(err error) int { fmt.Fprintln(os.Stderr, "reel:", err); return 1 }
	if err := os.MkdirAll(*dir, 0755); err != nil {
		return fail(err)
	}
	opt := app.ReviewOptions{World: *world, Profile: *profile, Geometry: *geometry, Temporal: *temporal}
	var session *resolve.Session
	if *watch {
		opt.Cache = &app.ReviewCache{}
		session = &opt.Cache.Session
	}
	if *ref != "" {
		f, err := os.Open(*ref)
		if err != nil {
			return fail(err)
		}
		cfg, _, err := image.DecodeConfig(f)
		if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 32000000/cfg.Height {
			f.Close()
			return fail(fmt.Errorf("expected a valid PNG or JPEG reference up to 32 megapixels"))
		}
		if _, err = f.Seek(0, 0); err == nil {
			opt.Reference, _, err = image.Decode(f)
		}
		f.Close()
		if err != nil {
			return fail(err)
		}
	}
	st := app.Stills{Scale: scale, Dir: filepath.Dir(file)}
	if !*structure {
		cv, err := canvas.New()
		if err != nil {
			return fail(err)
		}
		if err = cv.SetBackend(*backend); err != nil {
			return fail(err)
		}
		defer cv.Close()
		st.Raster = cv
		st.Measure = cv
	}
	path := func(s string) string { return filepath.Join(*dir, s) }
	html := bytes.ReplaceAll(reviewHTML, []byte("/*WATCH*/false"), []byte(fmt.Sprint(*watch)))
	if err := writeReview(path("index.html"), html); err != nil {
		return fail(err)
	}
	var last []reviewShot
	var lastSheets []string
	var changed time.Time
	var size int64
	for {
		info, err := os.Stat(file)
		if *watch && !changed.IsZero() && (err != nil || changed == info.ModTime() && size == info.Size()) {
			time.Sleep(30 * time.Millisecond)
			continue
		}
		if err != nil {
			return fail(err)
		}
		if *watch && !changed.IsZero() {
			// Debounce truncate/write saves before reading the next revision.
			time.Sleep(18 * time.Millisecond)
			stable, e := os.Stat(file)
			if e != nil || !stable.ModTime().Equal(info.ModTime()) || stable.Size() != info.Size() {
				continue
			}
		}
		changed, size = info.ModTime(), info.Size()
		start := time.Now()
		src, err := os.ReadFile(file)
		if err != nil {
			return fail(err)
		}
		rep := app.CheckSession(string(src), st.Dir, offlineVoice, session)
		data := reviewData{Revision: fmt.Sprint(start.UnixNano()), Diagnostics: rep.Diags}
		previews := map[string][]byte{}
		var sheet reviewSheet
		var timelines []string
		err = st.ReviewWith(rep, *only, *depth, opt, func(s app.Still, t float64, a app.WorldAudit, tree string) error {
			if s.Image == nil {
				data.Shots = append(data.Shots, reviewShot{tree, s.Scene, t, "", a})
				return nil
			}
			name := fmt.Sprintf("shot-%03d.png", s.Index)
			var buf bytes.Buffer
			enc := png.Encoder{CompressionLevel: png.BestSpeed}
			if err := enc.Encode(&buf, s.Image); err != nil {
				return err
			}
			previews[name] = buf.Bytes()
			if a.Feedback != nil && a.Feedback.Timeline != nil {
				var strip bytes.Buffer
				if err := enc.Encode(&strip, a.Feedback.Timeline); err != nil {
					return err
				}
				timeline := fmt.Sprintf("timeline-%03d.png", s.Index)
				previews[timeline] = strip.Bytes()
				timelines = append(timelines, timeline)
			}
			data.Shots = append(data.Shots, reviewShot{tree, s.Scene, t, name, a})
			if opt.Reference != nil {
				sheet.add(opt.Reference)
			}
			sheet.add(s.Image)
			if sheet.n == 4 {
				return sheet.flush(&data, previews)
			}
			return nil
		})
		if err == nil {
			err = sheet.flush(&data, previews)
			data.Sheets = append(data.Sheets, timelines...)
		}
		if err != nil {
			data.Error = err.Error()
			data.Shots = last
			data.Sheets = lastSheets
			fmt.Fprint(os.Stderr, rep.FormatText(file))
			fmt.Fprintln(os.Stderr, err)
		} else {
			for name, b := range previews {
				if err := writeReview(path(name), b); err != nil {
					return fail(err)
				}
			}
			if opt.Cache != nil {
				fmt.Printf("Parsed %d blocks · reused %d parts and %d shots\n", session.Parsed, session.Reused, opt.Cache.Reused)
			}
			last = data.Shots
			lastSheets = data.Sheets
			for _, name := range data.Sheets {
				fmt.Println(path(name))
			}
			seen := map[string]bool{}
			for _, s := range last {
				suffix := ""
				if s.Audit.MoreConflicts {
					suffix = "+"
				}
				fmt.Printf("%s @ %.3fs  %s  warnings %d · conflicts %d%s\n", s.Name, s.At, s.Image, len(s.Audit.Warnings), len(s.Audit.Conflicts), suffix)
				for _, land := range s.Audit.Terrain {
					fmt.Printf("  %.1f m plan length · %.1f%% peak design grade · %d/%d trees · %d lamps\n", land.Length, land.Grade, land.Trees, land.Requested, land.Lanterns)
				}
				cost := s.Audit.Cost
				fmt.Printf("  %d triangles · %d unique mesh triangles · %d objects", cost.Triangles, cost.UniqueTriangles, cost.Objects)
				if *profile {
					fmt.Printf(" · %.3f ms/frame", cost.FrameMS)
				}
				fmt.Println()
				if *world || *profile || *geometry || *structure {
					for _, row := range cost.Components[:min(5, len(cost.Components))] {
						fmt.Printf("  L%d %s ×%d objects · %d triangles (%.1f%%)", row.Line, row.Name, row.Objects, row.Triangles, 100*float64(row.Triangles)/float64(max(cost.Triangles, 1)))
						if *profile {
							fmt.Printf(" · %.3f ms isolated", row.IsolatedMS)
						}
						fmt.Println()
					}
				}
				if *structure {
					fmt.Println(s.Tree)
					fmt.Println(s.Audit.Plan)
				}
				for _, msg := range s.Audit.Warnings {
					if !seen[msg] {
						fmt.Println(" ", msg)
						seen[msg] = true
					}
				}
			}
		}
		b, e := json.MarshalIndent(data, "", "  ")
		if e != nil {
			return fail(e)
		}
		if e = writeReview(path("review.json"), b); e != nil {
			return fail(e)
		}
		if e = writeReview(path("review.js"), append([]byte("update("), append(b, ')')...)); e != nil {
			return fail(e)
		}
		fmt.Printf("%s · %s\n", path("index.html"), time.Since(start).Round(time.Millisecond))
		if !*watch {
			if err != nil {
				return 1
			}
			return 0
		}
	}
}
