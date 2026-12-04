package scene3d

import (
	"image/color"
	"math"
)

// The outdoor reflection is fixed in world space. Reuse the filtered map
// across orbiting camera frames and replace it when the sun direction changes.
type daylightEnvironment struct {
	sun Vec
	sky *studioMap
}

func (d *daylightEnvironment) view(v view) studioView {
	if d.sky == nil || d.sun != v.sun {
		d.sun = v.sun
		d.sky = environmentMap(func(ray Vec) studioLight {
			// A bright horizon, cool sky and darker ground in the reflected ray.
			horizon := 1 - math.Abs(ray.Y)
			room := .30 + .58*(.5+.5*ray.Y) + .14*horizon*horizon
			toward := max(0, ray.dot(v.sun))
			toward *= toward
			toward *= toward
			broad := toward * toward
			sun := broad * broad
			return studioLight{room: float32(room), strip: float32(sun * sun), coat: float32(.55 * broad)}
		})
	}
	return (studioView{right: Vec{X: 1}, up: Vec{Y: 1}, key: Vec{Z: 1}, env: d.sky}).atView(v)
}

func (p *palette) daylightColors(base color.RGBA) {
	for i := range p.imageMap.light {
		t := float64(i) / 127
		// Display-space base tints retain broad sky and ground bounce; the
		// warm direct contribution varies continuously with normal and sun.
		gain := .78 + .24*t
		l := imageLight{uint32(256*gain + .5), uint32(256 * (4 + 4*t)), uint32(256 * (5 + t)), uint32(256 * (9 - 5*t))}
		p.imageMap.light[i] = l
		for variant := range p.colors {
			shade := func(value uint8, offset uint32) uint8 {
				b := uint32(value)
				if variant == 1 {
					b = uint32(.48*float64(value) + .52*244)
				}
				return uint8(min(255, (b*l.gain+offset+128)>>8))
			}
			p.colors[variant][i] = color.RGBA{shade(base.R, l.r), shade(base.G, l.g), shade(base.B, l.b), 255}
		}
	}
}

func (f *fragmentShader) shadowLight(light, u, v float64) uint8 {
	if f.paint.daylight {
		// The shadow map only attenuates the sun. Diffuse sky remains
		// available under an eave and on surfaces facing away from it.
		direct := f.a.sun + u*(f.b.sun-f.a.sun) + v*(f.c.sun-f.a.sun)
		return uint8(min(255, max(0, direct*.44*255)))
	}
	return uint8(min(255, max(0, (light-.5)*6*255)))
}
