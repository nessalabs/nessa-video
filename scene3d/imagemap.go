package scene3d

import (
	"image"
	"image/color"
	"math"
	"sync"
)

// An imported image is immutable while frames are in flight. glTF's origin
// is at its upper left. Only base colour participates in Reel's light styles.
type imageMap struct {
	minNearest, magNearest bool
	img                    *image.NRGBA
	s, t                   TextureWrap
	tint                   color.RGBA
	light                  [128]imageLight
}
type imageLight struct{ gain, r, g, b uint32 }

func (m *imageMap) setLight(i int, t float64) {
	offset := func(shadow, highlight float64) uint32 { return uint32(256*(.40*shadow*(1-t)+.07*highlight*t) + .5) }
	m.light[i] = imageLight{uint32(256*(.60*(1-t)+.93*t) + .5), offset(41, 255), offset(39, 244), offset(78, 211)}
}

// Linear-space multiplication preserves the colour intent of glTF tint factors.
// A lookup avoids a transfer function evaluation for every channel of every pixel.
var multiplySRGB = sync.OnceValue(func() *[256][256]uint8 {
	var linear [256]float64
	for i := range linear {
		linear[i] = srgbToLinear(float64(i) / 255)
	}
	tab := new([256][256]uint8)
	for i, a := range linear {
		for j, b := range linear {
			tab[i][j] = linearToByte(a * b)
		}
	}
	return tab
})

func srgbToLinear(v float64) float64 {
	if v <= .04045 {
		return v / 12.92
	}
	return math.Pow((v+.055)/1.055, 2.4)
}

func linearToByte(v float64) uint8 {
	if v <= .0031308 {
		v *= 12.92
	} else {
		v = 1.055*math.Pow(v, 1/2.4) - .055
	}
	return uint8(math.Round(v * 255))
}

func texelAxis(x float64, size int, wrap TextureWrap) (i, j int, f uint32) {
	switch wrap {
	case WrapRepeat:
		x -= math.Floor(x)
	case WrapMirror:
		x = math.Mod(x, 2)
		if x < 0 {
			x += 2
		}
		if x > 1 {
			x = 2 - x
		}
	default:
		x = min(1, max(0, x))
	}
	p := x*float64(size) - .5
	i = int(math.Floor(p))
	f = uint32((p - float64(i)) * 256)
	j = i + 1
	if wrap == WrapRepeat {
		if i < 0 {
			i = size - 1
		}
		if j >= size {
			j = 0
		}
	} else {
		i = max(0, min(i, size-1))
		j = max(0, min(j, size-1))
	}
	return
}

// The normalized UV derivatives determine whether an output pixel spans
// more than one source texel. The quotient rule accounts for perspective.
func (m *imageMap) minifying(u, v, q float64, du, dv, dq [2]float64) bool {
	for axis := range 2 {
		x := (du[axis] - u*dq[axis]) * float64(m.img.Rect.Dx())
		y := (dv[axis] - v*dq[axis]) * float64(m.img.Rect.Dy())
		if x*x+y*y > q*q {
			return true
		}
	}
	return false
}

func (m *imageMap) sample(u, v float64, level int, nearest bool) color.RGBA {
	return m.sampleLight(u, v, m.light[level], nearest)
}

func (m *imageMap) sampleLight(u, v float64, l imageLight, nearest bool) color.RGBA {
	img := m.img
	x0, x1, fx := texelAxis(u, img.Rect.Dx(), m.s)
	y0, y1, fy := texelAxis(v, img.Rect.Dy(), m.t)
	if nearest {
		if fx >= 128 {
			x0 = x1
		}
		if fy >= 128 {
			y0 = y1
		}
	}
	top, bottom := y0*img.Stride, y1*img.Stride
	a, b, c, d := top+4*x0, top+4*x1, bottom+4*x0, bottom+4*x1
	filter := func(ch int, tint uint8) uint32 {
		value := img.Pix[a+ch]
		if !nearest {
			row0 := (256-fx)*uint32(img.Pix[a+ch]) + fx*uint32(img.Pix[b+ch])
			row1 := (256-fx)*uint32(img.Pix[c+ch]) + fx*uint32(img.Pix[d+ch])
			value = uint8(((256-fy)*row0 + fy*row1 + 32768) >> 16)
		}
		if tint != 255 {
			value = multiplySRGB()[value][tint]
		}
		return uint32(value)
	}
	return color.RGBA{uint8(min(255, (filter(0, m.tint.R)*l.gain+l.r+128)>>8)), uint8(min(255, (filter(1, m.tint.G)*l.gain+l.g+128)>>8)), uint8(min(255, (filter(2, m.tint.B)*l.gain+l.b+128)>>8)), 255}
}
