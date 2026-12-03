package scene3d

import (
	"image"
	"image/color"
	"testing"
)

func TestImportedTextureWrapAndFilter(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.SetNRGBA(0, 0, color.NRGBA{R: 250, A: 255})
	img.SetNRGBA(1, 0, color.NRGBA{B: 250, A: 255})
	img.SetNRGBA(0, 1, color.NRGBA{G: 250, A: 255})
	img.SetNRGBA(1, 1, color.NRGBA{R: 250, B: 250, A: 255})
	m := imageMap{img: img, tint: color.RGBA{255, 255, 255, 255}}
	m.setLight(0, 1)
	for _, tc := range []struct {
		wrap    TextureWrap
		u, v    float64
		channel byte
	}{{WrapClamp, -1, .25, 'r'}, {WrapMirror, 1.25, .25, 'b'}, {WrapRepeat, 1.25, .25, 'r'}, {WrapRepeat, .25, .75, 'g'}} {
		m.s = tc.wrap
		col := m.sample(tc.u, tc.v, 0, true)
		if (tc.channel == 'r' && col.R < 200) || (tc.channel == 'b' && col.B < 200) || (tc.channel == 'g' && col.G < 200) {
			t.Fatal(tc, col)
		}
	}
	filtered := m.sample(.5, .25, 0, false)
	sharp := m.sample(.5, .25, 0, true)
	if filtered.R < 90 || filtered.B < 90 || sharp.R > 50 || sharp.B < 200 {
		t.Fatal(filtered, sharp)
	}
	if m.minifying(0, 0, 1, [2]float64{.1, 0}, [2]float64{0, .1}, [2]float64{}) || !m.minifying(0, 0, 1, [2]float64{2, 0}, [2]float64{0, 1}, [2]float64{}) {
		t.Fatal("wrong filter selection for projected texel size")
	}
}
