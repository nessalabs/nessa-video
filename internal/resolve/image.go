package resolve

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"strconv"
	"strings"

	c "github.com/nessalabs/nessa-video/internal/composition"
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
