// Package canvas is the production Rasterizer adapter, built on the pure-Go
// github.com/tdewolff/canvas library.
package canvas

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"sync"

	"github.com/tdewolff/canvas"
	"github.com/tdewolff/canvas/renderers/rasterizer"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/math/f64"

	"github.com/nessalabs/nessa-video/assets"
	"github.com/nessalabs/nessa-video/internal/render"
	"github.com/nessalabs/nessa-video/scene3d"
)

// SetBackend selects the world renderer before rendering begins.
func (c *Canvas) SetBackend(name string) error {
	c.Close()
	switch name {
	case "cpu":
		return nil
	case "metal":
		m, err := scene3d.NewMetalRenderer()
		c.metal = m
		return err
	default:
		return fmt.Errorf("unknown backend %q (use cpu or metal)", name)
	}
}
func (c *Canvas) Close() {
	if c.metal != nil {
		c.metal.Close()
		c.metal = nil
	}
}

// Canvas composites vector overlays with CPU or Metal world images.
type Canvas struct {
	metal   *scene3d.MetalRenderer
	shapeMu sync.Mutex // the font shaper updates its glyph cache while measuring and shaping text
	worlds  sync.Pool  // renderer scratch is exclusive to the frame being drawn
	math    sync.Map   // tex -> mathResult
	fonts   map[string]*canvas.FontFamily
	paths   sync.Map // d -> *canvas.Path
}

const mmPerPt = 25.4 / 72

// New loads the embedded fonts.
func New() (*Canvas, error) {
	c := &Canvas{fonts: map[string]*canvas.FontFamily{}}
	for k, data := range map[string][]byte{
		"sans400": assets.Inter400,
		"sans500": assets.Inter500,
		"sans600": assets.Inter600,
		"mono":    assets.Mono400,
	} {
		f := canvas.NewFontFamily(k)
		if err := f.LoadFont(data, 0, canvas.FontRegular); err != nil {
			return nil, err
		}
		c.fonts[k] = f
	}
	return c, nil
}

// Measure returns the advance width of s in pixels at the given size.
// It implements layout.Measurer.
func (c *Canvas) Measure(s, font string, size float64) float64 {
	f, ok := c.fonts[font]
	if !ok {
		f = c.fonts["sans400"]
	}
	c.shapeMu.Lock()
	defer c.shapeMu.Unlock()
	return f.Face(size / mmPerPt).TextWidth(s)
}

func (c *Canvas) Name() string {
	if c.metal != nil {
		return "canvas (Metal 3D)"
	}
	return "canvas (pure Go)"
}

func (c *Canvas) path(d string) *canvas.Path {
	if v, ok := c.paths.Load(d); ok {
		return v.(*canvas.Path)
	}
	p, err := canvas.ParseSVGPath(d)
	if err != nil {
		panic(err)
	}
	// long paths are mostly curves traced anew each frame; caching them
	// would only hold every frame's copy in memory
	if len(d) < 4096 {
		c.paths.Store(d, p)
	}
	return p
}

func toMatrix(m render.Affine) canvas.Matrix {
	return canvas.Matrix{{m[0], m[2], m[4]}, {m[1], m[3], m[5]}}
}

func (c *Canvas) Rasterize(l *render.List, dst *image.RGBA) error {
	if l.World != nil {
		if c.metal != nil {
			if err := c.metal.Draw(dst, l.World, l.Seconds); err != nil {
				return err
			}
		} else {
			r, _ := c.worlds.Get().(*scene3d.Renderer)
			if r == nil {
				r = new(scene3d.Renderer)
			}
			err := r.Draw(dst, l.World, l.Seconds)
			c.worlds.Put(r)
			if err != nil {
				return err
			}
		}
		if len(l.Ops) == 0 {
			return nil
		}
	}

	ras := rasterizer.FromImage(dst, canvas.DPMM(1), canvas.LinearColorSpace{})
	defer ras.Close()
	ctx := canvas.NewContext(ras)
	ctx.SetCoordSystem(canvas.CartesianIV)

	if l.World == nil {
		ctx.SetFillColor(l.BG)
		ctx.SetStrokeColor(canvas.Transparent)
		ctx.DrawPath(0, 0, canvas.Rectangle(float64(l.W), float64(l.H)))
	}
	ctx.SetStrokeCapper(canvas.RoundCap)
	ctx.SetStrokeJoiner(canvas.RoundJoin)

	for i := range l.Ops {
		op := &l.Ops[i]
		if op.Clip != nil {
			c.drawClipped(dst, op)
			continue
		}
		c.drawOp(ctx, dst, op, op.M)
	}
	ctx.ResetView()
	return nil
}

func (c *Canvas) drawOp(ctx *canvas.Context, target *image.RGBA, op *render.Op, m render.Affine) {
	switch op.Kind {
	case render.PathOp:
		ctx.SetView(toMatrix(m))
		p := c.path(op.D)
		if op.Draw < 1 && op.Stroke.A > 0 {
			L := p.Length()
			parts := p.SplitAt(L * op.Draw)
			if len(parts) == 0 {
				return
			}
			p = parts[0]
		}
		if op.Fill.A > 0 {
			ctx.SetFillColor(op.Fill)
		} else {
			ctx.SetFillColor(canvas.Transparent)
		}
		if op.Stroke.A > 0 {
			ctx.SetStrokeColor(op.Stroke)
			ctx.SetStrokeWidth(op.StrokeW)
		} else {
			ctx.SetStrokeColor(canvas.Transparent)
		}
		if len(op.Dash) > 0 {
			ctx.SetDashes(0, op.Dash...)
		} else {
			ctx.SetDashes(0)
		}
		ctx.DrawPath(0, 0, p)
	case render.TextOp:
		ctx.SetView(toMatrix(m))
		f, ok := c.fonts[op.Font]
		if !ok {
			f = c.fonts["sans400"]
		}
		align := canvas.Left
		switch op.Anchor {
		case render.Middle:
			align = canvas.Center
		case render.End:
			align = canvas.Right
		}
		c.shapeMu.Lock()
		face := f.Face(op.Size/mmPerPt, color.Color(op.Color))
		line := canvas.NewTextLine(face, op.Text, align)
		c.shapeMu.Unlock()
		ctx.DrawText(op.X, op.Y, line)
	case render.ImageOp:
		c.drawImage(target, op, m)
	}
}

func (c *Canvas) drawClipped(dst *image.RGBA, op *render.Op) {
	cx, cy, cw, ch := op.Clip[0], op.Clip[1], op.Clip[2], op.Clip[3]
	if cw <= 0 || ch <= 0 {
		return
	}
	if math.Abs(op.M[0]*op.M[3]-op.M[1]*op.M[2]) < 1e-12 {
		return
	}
	var bbox image.Rectangle
	fastIntRect := false
	if op.ClipR <= 0 {
		if r, ok := axisAlignedIntRect(op.M, cx, cy, cw, ch); ok {
			bbox = r.Intersect(dst.Bounds())
			fastIntRect = true
		}
	}
	if !fastIntRect {
		bbox = transformedBounds(op.M, cx, cy, cw, ch).Intersect(dst.Bounds())
	}
	if bbox.Empty() {
		return
	}

	scratch := image.NewRGBA(image.Rect(0, 0, bbox.Dx(), bbox.Dy()))
	mShift := render.Translate(-float64(bbox.Min.X), -float64(bbox.Min.Y)).Mul(op.M)

	if op.Kind == render.ImageOp {
		c.drawImage(scratch, op, mShift)
	} else {
		sras := rasterizer.FromImage(scratch, canvas.DPMM(1), canvas.LinearColorSpace{})
		sctx := canvas.NewContext(sras)
		sctx.SetCoordSystem(canvas.CartesianIV)
		sctx.SetStrokeCapper(canvas.RoundCap)
		sctx.SetStrokeJoiner(canvas.RoundJoin)
		c.drawOp(sctx, scratch, op, mShift)
		sras.Close()
	}

	if fastIntRect {
		draw.Draw(dst, bbox, scratch, image.Point{}, draw.Over)
		return
	}
	mask := rasterizeRectMask(bbox.Dx(), bbox.Dy(), mShift, cx, cy, cw, ch, op.ClipR, 255)
	draw.DrawMask(dst, bbox, scratch, image.Point{}, mask, image.Point{}, draw.Over)
}

func (c *Canvas) drawImage(target *image.RGBA, op *render.Op, m render.Affine) {
	if op.Img == nil || op.W <= 0 || op.H <= 0 || op.Opacity <= 0 {
		return
	}
	sr := op.Img.Bounds()
	if sr.Empty() {
		return
	}
	opacity := op.Opacity
	if opacity > 1 {
		opacity = 1
	}

	kx := op.W / float64(sr.Dx())
	ky := op.H / float64(sr.Dy())
	srcToLocal := render.Affine{
		kx, 0,
		0, ky,
		op.X - kx*float64(sr.Min.X), op.Y - ky*float64(sr.Min.Y),
	}
	s2d := m.Mul(srcToLocal)
	if math.Abs(s2d[0]*s2d[3]-s2d[1]*s2d[2]) < 1e-12 {
		return
	}

	var opts *xdraw.Options
	if op.R > 0 {
		alpha := uint8(math.Round(opacity * 255))
		if alpha == 0 {
			return
		}
		bbox := transformedBounds(m, op.X, op.Y, op.W, op.H).Intersect(target.Bounds())
		if bbox.Empty() {
			return
		}
		mShift := render.Translate(-float64(bbox.Min.X), -float64(bbox.Min.Y)).Mul(m)
		mask := rasterizeRectMask(bbox.Dx(), bbox.Dy(), mShift, op.X, op.Y, op.W, op.H, op.R, alpha)
		opts = &xdraw.Options{
			DstMask:  mask,
			DstMaskP: image.Pt(-bbox.Min.X, -bbox.Min.Y),
		}
	} else if opacity < 1 {
		a16 := uint16(math.Round(opacity * 0xffff))
		if a16 == 0 {
			return
		}
		opts = &xdraw.Options{
			DstMask: image.NewUniform(color.Alpha16{A: a16}),
		}
	}

	if s2d[1] == 0 && s2d[2] == 0 && s2d[0] > 0 && s2d[3] > 0 {
		x0 := s2d[0]*float64(sr.Min.X) + s2d[4]
		y0 := s2d[3]*float64(sr.Min.Y) + s2d[5]
		x1 := s2d[0]*float64(sr.Max.X) + s2d[4]
		y1 := s2d[3]*float64(sr.Max.Y) + s2d[5]
		if nearInt(x0) && nearInt(y0) && nearInt(x1) && nearInt(y1) {
			dr := image.Rect(int(math.Round(x0)), int(math.Round(y0)), int(math.Round(x1)), int(math.Round(y1)))
			if !dr.Empty() && dr.Dx() <= target.Bounds().Dx()*2 && dr.Dy() <= target.Bounds().Dy()*2 {
				xdraw.CatmullRom.Scale(target, dr, op.Img, sr, xdraw.Over, opts)
				return
			}
		}
	}

	aff3 := f64.Aff3{
		s2d[0], s2d[2], s2d[4],
		s2d[1], s2d[3], s2d[5],
	}
	xdraw.CatmullRom.Transform(target, aff3, op.Img, sr, xdraw.Over, opts)
}

func rasterizeRectMask(w, h int, m render.Affine, x, y, rw, rh, r float64, alpha uint8) *image.RGBA {
	mask := image.NewRGBA(image.Rect(0, 0, w, h))
	mras := rasterizer.FromImage(mask, canvas.DPMM(1), canvas.LinearColorSpace{})
	mctx := canvas.NewContext(mras)
	mctx.SetCoordSystem(canvas.CartesianIV)
	mctx.SetView(toMatrix(m))
	mctx.SetFillColor(color.NRGBA{R: 255, G: 255, B: 255, A: alpha})
	mctx.SetStrokeColor(canvas.Transparent)
	var p *canvas.Path
	if r > 0 {
		p = canvas.RoundedRectangle(rw, rh, r)
	} else {
		p = canvas.Rectangle(rw, rh)
	}
	mctx.DrawPath(x, y, p)
	mras.Close()
	return mask
}

func transformedBounds(m render.Affine, x, y, w, h float64) image.Rectangle {
	pts := [4][2]float64{
		{x, y},
		{x + w, y},
		{x, y + h},
		{x + w, y + h},
	}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, p := range pts {
		tx := m[0]*p[0] + m[2]*p[1] + m[4]
		ty := m[1]*p[0] + m[3]*p[1] + m[5]
		if tx < minX {
			minX = tx
		}
		if tx > maxX {
			maxX = tx
		}
		if ty < minY {
			minY = ty
		}
		if ty > maxY {
			maxY = ty
		}
	}
	return image.Rect(
		int(math.Floor(minX)),
		int(math.Floor(minY)),
		int(math.Ceil(maxX)),
		int(math.Ceil(maxY)),
	)
}

func axisAlignedIntRect(m render.Affine, x, y, w, h float64) (image.Rectangle, bool) {
	if math.Abs(m[1]) > 1e-9 || math.Abs(m[2]) > 1e-9 {
		return image.Rectangle{}, false
	}
	x0 := m[0]*x + m[4]
	x1 := m[0]*(x+w) + m[4]
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	y0 := m[3]*y + m[5]
	y1 := m[3]*(y+h) + m[5]
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	if !nearInt(x0) || !nearInt(y0) || !nearInt(x1) || !nearInt(y1) {
		return image.Rectangle{}, false
	}
	return image.Rect(
		int(math.Round(x0)),
		int(math.Round(y0)),
		int(math.Round(x1)),
		int(math.Round(y1)),
	), true
}

func nearInt(v float64) bool {
	return math.Abs(v-math.Round(v)) < 1e-6
}

type mathResult struct {
	d          string
	w, h, base float64
	err        error
}

// Typeset lays out a TeX formula with the built-in TeX engine and returns
// its outline as SVG path data in a box with the top-left corner at 0,0,
// sized so that 1em equals size. It implements layout.Typesetter.
func (c *Canvas) Typeset(tex string, size float64) (string, float64, float64, error) {
	key := fmt.Sprintf("%g|%s", size, tex)
	v, ok := c.math.Load(key)
	if !ok {
		var res mathResult
		func() {
			defer func() {
				if r := recover(); r != nil {
					res.err = fmt.Errorf("TeX failed: %v", r)
				}
			}()
			p, err := canvas.ParseLaTeX("$" + texCompat(tex) + "$")
			if err != nil {
				res.err = err
				return
			}
			k := size / (10 * mmPerPt) // the engine sets text at 10pt, in millimetres
			b := p.Bounds()
			p = p.TransformFunc(func(x, y float64) (float64, float64) { return (x - b.X0) * k, (b.Y1 - y) * k })
			res.d, res.w, res.h = p.ToSVG(), (b.X1-b.X0)*k, (b.Y1-b.Y0)*k
		}()
		v, _ = c.math.LoadOrStore(key, res)
	}
	r := v.(mathResult)
	if r.err != nil {
		return "", 0, 0, r.err
	}
	return r.d, r.w, r.h, nil
}

// texCompat maps common LaTeX commands to plain TeX ones the engine knows.
// Operators such as \log are plain TeX already and keep their spacing.
func texCompat(s string) string {
	return strings.NewReplacer(
		`\mathrm{`, `{\rm `, `\text{`, `{\rm `, `\mathbf{`, `{\bf `, `\mathit{`, `{\it `,
	).Replace(s)
}
