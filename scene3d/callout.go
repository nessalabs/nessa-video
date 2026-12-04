package scene3d

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/nessalabs/nessa-video/assets"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Callout places a screen-space leader on a three-dimensional landmark.
// Anchor is an undrawn local point with the same placement chain as its part.
// Offsets are logical pixels at a frame height of 1080, with +Y down.
type Callout struct {
	Text             string
	Anchor           Object
	OffsetX, OffsetY float64
}

// CalloutTip is measured in frame pixels from the upper-left corner.
type CalloutTip struct {
	Label string  `json:"label"`
	X     float64 `json:"x_px"`
	Y     float64 `json:"y_px"`
}

// DrawCallouts composites the world's labels and leaders onto an existing frame
// using its native camera and pose clock. It leaves other pixels untouched.
func (r *Renderer) DrawCallouts(dst *image.RGBA, w *World, seconds float64) error {
	if err := r.checkDraw(dst, w, seconds); err != nil {
		return err
	}
	if len(w.Callouts) == 0 || dst.Bounds().Empty() {
		return nil
	}
	t := w.PoseTime(seconds)
	v := w.view(dst.Bounds().Dx(), dst.Bounds().Dy(), t)
	return r.drawCallouts(dst, w, v, t)
}

func (r *Renderer) drawCallouts(dst *image.RGBA, w *World, v view, t float64) error {
	b := dst.Bounds()
	for _, label := range w.Callouts {
		x, y, ok := label.project(v, t, w.Gravity, b.Dx(), b.Dy(), r.CutX)
		if ok {
			if err := r.labels.draw(dst, label, x, y); err != nil {
				return err
			}
		}
	}
	return nil
}

// CalloutTips returns on-screen annotation targets using the same pose and
// projection as Draw. Callouts are overlays and do not participate in picking.
func (w *World) CalloutTips(width, height int, seconds float64) []CalloutTip {
	if len(w.Callouts) == 0 {
		return nil
	}
	t := w.PoseTime(seconds)
	camera := w.view(width, height, t)
	var tips []CalloutTip
	for _, c := range w.Callouts {
		x, y, ok := c.project(camera, t, w.Gravity, width, height, nil)
		if ok {
			tips = append(tips, CalloutTip{c.Text, x, y})
		}
	}
	return tips
}

func (c Callout) project(v view, t, gravity float64, width, height int, cut *float64) (float64, float64, bool) {
	at, _ := c.Anchor.pose(t, gravity)
	point := v.cameraPoint(at)
	if point.Z < near || cut != nil && at.X > *cut {
		return 0, 0, false
	}
	s := v.project(cameraVertex{p: point})
	return s.x, s.y, s.x >= 0 && s.y >= 0 && s.x < float64(width) && s.y < float64(height)
}

// calloutPainter keeps the font face local to its renderer because font.Face
// holds mutable glyph scratch. The parsed typeface is shared across workers.
type calloutPainter struct {
	size float64
	face font.Face
}

var calloutFont = sync.OnceValues(func() (*opentype.Font, error) { return opentype.Parse(assets.Inter600) })
var labelInk = color.RGBA{45, 48, 61, 255}
var labelPaper = color.RGBA{255, 251, 244, 255}

func (p *calloutPainter) draw(dst *image.RGBA, c Callout, x, y float64) error {
	bounds := dst.Bounds()
	scale := float64(bounds.Dy()) / 1080
	size := max(1, 26*scale)
	if p.size != size {
		tf, err := calloutFont()
		if err != nil {
			return fmt.Errorf("read callout font: %w", err)
		}
		face, err := opentype.NewFace(tf, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
		if err != nil {
			return err
		}
		if p.face != nil {
			p.face.Close()
		}
		p.size, p.face = size, face
	}
	tx := x + c.OffsetX*scale
	width := float64(font.MeasureString(p.face, c.Text))/64 + 28*scale
	if c.OffsetX < 0 {
		tx -= width
	}
	// Keep the text inside the frame when the camera approaches an edge.
	left := max(0., min(float64(bounds.Dx())-width, tx))
	radius := min(23*scale, width/2)
	cy := max(radius, min(float64(bounds.Dy())-radius, y+c.OffsetY*scale))
	joint := max(left+radius, min(left+width-radius, x))
	// All geometry uses pixel centers, including the leader's projected tip.
	inkStroke(dst, x, y, joint, cy, 2.6*scale, labelPaper)
	inkStroke(dst, x, y, joint, cy, 1.3*scale, labelInk)
	inkStroke(dst, left+radius, cy, left+width-radius, cy, radius, labelInk)
	inkStroke(dst, x, y, x, y, 5.6*scale, labelPaper)
	inkStroke(dst, x, y, x, y, 3.1*scale, labelInk)
	m := p.face.Metrics()
	baseline := cy + float64(m.Ascent-m.Descent)/128
	ox, oy := float64(bounds.Min.X), float64(bounds.Min.Y)
	d := font.Drawer{Dst: dst, Src: image.NewUniform(labelPaper), Face: p.face,
		Dot: fixed.Point26_6{X: fixed.Int26_6(math.Round((ox + left + 14*scale) * 64)), Y: fixed.Int26_6(math.Round((oy + baseline) * 64))}}
	d.DrawString(c.Text)
	return nil
}

// inkStroke draws an antialiased capsule in viewport coordinates, and composites
// over premultiplied RGBA so callouts also work on a transparent floating window.
func inkStroke(dst *image.RGBA, x, y, toX, toY, radius float64, col color.RGBA) {
	b := dst.Bounds()
	loX, loY := int(max(0, math.Floor(min(x, toX)-radius-1))), int(max(0, math.Floor(min(y, toY)-radius-1)))
	hiX, hiY := int(min(float64(b.Dx()), math.Ceil(max(x, toX)+radius+1))), int(min(float64(b.Dy()), math.Ceil(max(y, toY)+radius+1)))
	dx, dy := toX-x, toY-y
	length := dx*dx + dy*dy
	for j := loY; j < hiY; j++ {
		for i := loX; i < hiX; i++ {
			px, py := float64(i)+.5-x, float64(j)+.5-y
			t := 0.
			if length > 0 {
				t = max(0, min(1, (px*dx+py*dy)/length))
			}
			coverage := max(0, min(1, radius+.5-math.Hypot(px-t*dx, py-t*dy)))
			if coverage == 0 {
				continue
			}
			a := uint32(coverage*255 + .5)
			k := j*dst.Stride + i*4
			for ch, v := range [4]uint8{col.R, col.G, col.B, 255} {
				dst.Pix[k+ch] = uint8((a*uint32(v) + (255-a)*uint32(dst.Pix[k+ch]) + 127) / 255)
			}
		}
	}
}
