package scene3d

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
)

// Match the contact sheet's 64 MiB budget for one decoded 8-bit RGBA image.
const maxBackdropPixels = 16 * 1024 * 1024

// DecodeBackdrop preflights the dimensions before allocating pixels. Select
// the format explicitly so native and WASM accept the same panorama assets.
func DecodeBackdrop(data []byte) (*image.NRGBA, error) {
	config, decode := jpeg.DecodeConfig, jpeg.Decode
	switch {
	case bytes.HasPrefix(data, []byte("\xff\xd8")):
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		config, decode = png.DecodeConfig, png.Decode
	default:
		return nil, fmt.Errorf("unsupported backdrop format, expected JPEG or PNG")
	}
	size, err := config(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("invalid backdrop header: %w", err)
	}
	if size.Width < 1 || size.Height < 1 || size.Width > maxBackdropPixels/size.Height {
		return nil, fmt.Errorf("backdrop dimensions %dx%d must be positive and fit within %d pixels", size.Width, size.Height, maxBackdropPixels)
	}
	im, err := decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return textureNRGBA(im), nil
}

func textureNRGBA(im image.Image) *image.NRGBA {
	if n, ok := im.(*image.NRGBA); ok {
		return n
	}
	n := image.NewNRGBA(im.Bounds())
	draw.Draw(n, n.Bounds(), im, im.Bounds().Min, draw.Src)
	return n
}

// CompositePanorama places the world's panorama behind a premultiplied frame.
// Native and offline film use the same display-space projection and animation
// clock. The panorama contributes neither irradiance nor specular reflections.
func (w *World) CompositePanorama(dst *image.RGBA, seconds float64) {
	if w.Backdrop == nil || dst.Rect.Empty() {
		return
	}
	w.compositePanorama(dst, w.view(dst.Rect.Dx(), dst.Rect.Dy(), w.PoseTime(seconds)))
}

type panoramaRow struct {
	img        *image.NRGBA
	bg         color.RGBA
	row        []byte
	origin, dx Vec
}

func (r panoramaRow) uv(x int) (u, v float64) {
	ray := r.origin.add(r.dx.mul(float64(x)))
	u = .5 + math.Atan2(ray.X, -ray.Z)/(2*math.Pi)
	v = .5 - math.Atan2(ray.Y, math.Hypot(ray.X, ray.Z))/math.Pi
	return u, v
}

func (w *World) compositePanorama(dst *image.RGBA, v view) {
	width, height := dst.Rect.Dx(), dst.Rect.Dy()
	dx, dy := v.right.mul(1/v.focal), v.up.mul(-1/v.focal)
	origin := v.forward.add(dx.mul(.5 - v.cx)).add(dy.mul(.5 - v.cy))
	r := panoramaRow{img: w.Backdrop, bg: w.Background, dx: dx}
	for y := range height {
		r.row = dst.Pix[y*dst.Stride : y*dst.Stride+4*width]
		r.origin = origin.add(dy.mul(float64(y)))
		for x := 0; x < width; {
			if r.row[4*x+3] == 255 {
				x++
				continue
			}
			start := x
			for x < width && r.row[4*x+3] != 255 {
				x++
			}
			for start < x {
				end := min(x, start+16) - 1
				u0, v0 := r.uv(start)
				u1, v1 := r.uv(end)
				r.span(start, end, u0, v0, u1, v1)
				start = end + 1
			}
		}
	}
}

// Across a small screen interval the projected coordinates are nearly linear.
// Check the midpoint in texels and subdivide near vertical rays or wide lenses.
// Longitude differences take the short arc so the +Z seam wraps continuously.
func (r panoramaRow) span(lo, hi int, u0, v0, u1, v1 float64) {
	gap := hi - lo
	du := u1 - u0
	du -= math.Round(du)
	if gap > 1 {
		mid := (lo + hi) / 2
		um, vm := r.uv(mid)
		f := float64(mid-lo) / float64(gap)
		errU := um - u0 - f*du
		errU -= math.Round(errU)
		if math.Abs(errU)*float64(r.img.Rect.Dx()) > .125 || math.Abs(vm-v0-f*(v1-v0))*float64(r.img.Rect.Dy()) > .125 {
			r.span(lo, mid, u0, v0, um, vm)
			ur, vr := r.uv(mid + 1)
			r.span(mid+1, hi, ur, vr, u1, v1)
			return
		}
	}
	w, h := float64(r.img.Rect.Dx()), float64(r.img.Rect.Dy())
	tx, ty := u0*w-.5, v0*h-.5
	step := float64(max(1, gap))
	dx, dy := du*w/step, (v1-v0)*h/step
	for x := lo; x <= hi; x++ {
		r.sample(r.row[4*x:4*x+4], tx, ty)
		tx, ty = tx+dx, ty+dy
	}
}

func (r panoramaRow) sample(p []byte, x, y float64) {
	im := r.img
	w, h := im.Rect.Dx(), im.Rect.Dy()
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := int((x-float64(x0))*256), int((y-float64(y0))*256)
	x0 = (x0 + w) % w
	x1 := (x0 + 1) % w
	top, bottom := max(0, min(h-1, y0))*im.Stride, max(0, min(h-1, y0+1))*im.Stride
	a, b, c, d := im.Pix[top+x0*4:], im.Pix[top+x1*4:], im.Pix[bottom+x0*4:], im.Pix[bottom+x1*4:]
	remaining := 255 - int(p[3])
	for ch, bg := range [3]uint8{r.bg.R, r.bg.G, r.bg.B} {
		av, bv, cv, dv := int(a[ch]), int(b[ch]), int(c[ch]), int(d[ch])
		if a[3]&b[3]&c[3]&d[3] != 255 {
			over := func(value int, alpha byte) int { return (value*int(alpha) + int(bg)*(255-int(alpha)) + 127) / 255 }
			av, bv, cv, dv = over(av, a[3]), over(bv, b[3]), over(cv, c[3]), over(dv, d[3])
		}
		value := ((256-fy)*((256-fx)*av+fx*bv) + fy*((256-fx)*cv+fx*dv) + 32768) >> 16
		p[ch] = uint8(min(255, int(p[ch])+(remaining*value+127)/255))
	}
	p[3] = 255
}
