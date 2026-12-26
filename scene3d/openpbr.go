package scene3d

import (
	"image/color"
	"math"
)

func OpenPBRDefaults() (*Material, color.RGBA) {
	m := DefaultMaterial()
	m.OpenPBR = true
	m.Metallic, m.Roughness = 0, .3
	return m, EncodeLinearRGB(.8, .8, .8)
}

func EncodeLinearRGB(r, g, b float64) color.RGBA {
	encode := func(v float64) uint8 {
		if v <= .0031308 {
			return uint8(math.Round(255 * 12.92 * v))
		}
		return uint8(math.Round(255 * (1.055*math.Pow(v, 1/2.4) - .055)))
	}
	return color.RGBA{R: encode(r), G: encode(g), B: encode(b), A: 255}
}
