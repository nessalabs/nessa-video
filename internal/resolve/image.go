package resolve

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/movie"
	"github.com/nessalabs/nessa-video/internal/script"
)

// imageBlock resolves an `image` primitive by validating its properties and
// loading and decoding the PNG/JPEG asset referenced by `file=`.
func (r *resolver) imageBlock(e *c.Element, n *script.Node) {
	if v, ok := n.Prop("opacity"); ok {
		pos := n.Pos
		for _, p := range n.Props {
			if p.Key == "opacity" {
				pos = p.Pos
				break
			}
		}
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f > 1 {
			r.diags.Errorf(pos, "use a number from 0 to 1, e.g. opacity=0.8", "bad opacity %q", v)
		}
	}

	if n.Kind == "movie" {
		r.movieBlock(e, n)
		return
	}
	file, ok := n.Prop("file")
	if !ok || strings.TrimSpace(file) == "" {
		r.diags.Errorf(n.Pos, `e.g. image file="screenshot.png" w=640`, "image needs file=")
		return
	}
	filePos := n.Pos
	for _, p := range n.Props {
		if p.Key == "file" {
			filePos = p.Pos
			break
		}
	}
	if r.opt.ReadFile == nil {
		r.diags.Errorf(filePos, "provide a script directory so image files can be read", "image file %q cannot be read here", file)
		return
	}
	b, err := r.opt.ReadFile(r.assetPath(n, file))
	if err != nil {
		r.diags.Errorf(filePos, "paths are relative to the script", "cannot read image %s: %v", file, err)
		return
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		r.diags.Errorf(filePos, "supported formats: PNG and JPEG", "cannot decode image %s: %v", file, err)
		return
	}
	e.Image = img
}

func (r *resolver) movieBlock(e *c.Element, n *script.Node) {
	name, _ := n.Prop("file")
	path := r.assetPath(n, name)
	if !filepath.IsLocal(path) || filepath.Ext(path) != ".mjpeg" || r.opt.ReadFile == nil {
		r.diags.Errorf(n.Pos, "use reel elevenlabs video --file clip.mp4 to prepare a local movie", "expected project-relative movie file=PATH.mjpeg")
		return
	}
	if raw, ok := n.Prop("at"); ok {
		d, valid := r.duration(raw, n.Pos, true)
		if !valid {
			return
		}
		e.MovieStart = d.Seconds()
	}
	if raw, ok := n.Prop("loop"); ok {
		if !r.oneOf(raw, n.Pos, []string{"true", "false"}, "loop") {
			return
		}
		e.MovieLoop = raw == "true"
	}
	clip := r.movies[path]
	if clip == nil {
		var data []byte
		var err error
		if r.opt.ReadMovie != nil {
			data, err = r.opt.ReadMovie(path, int64(movie.MaxBytes-r.movieBytes))
		} else {
			data, err = r.opt.ReadFile(path)
		}
		if err != nil {
			r.diags.Errorf(n.Pos, "keep the prepared file beside the script", "cannot read movie %s: %v", name, err)
			return
		}
		if len(data) > movie.MaxBytes-r.movieBytes {
			r.diags.Errorf(n.Pos, "shorten the source clips", "movie assets exceed 96 MiB")
			return
		}
		clip, err = movie.Decode(data)
		if err != nil {
			r.diags.Errorf(n.Pos, "prepare the clip again", "cannot decode movie %s: %v", name, err)
			return
		}
		if r.movies == nil {
			r.movies = map[string]*movie.Clip{}
		}
		r.movies[path] = clip
		r.movieBytes += len(data)
	}
	e.Movie = clip
	e.Image = clip.First
}
