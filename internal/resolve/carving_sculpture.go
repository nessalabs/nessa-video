package resolve

import (
	"math"

	"github.com/nessalabs/nessa-video/scene3d"
)

// Each section specifies a horizontal ellipse in the statue's local box.
// Shift successive centres to form the neck, haunches and swept horns.
type carvingSection struct{ x, y, z, rx, rz float64 }

func (b *building) guardian(x, y, z, w, h, d float64, gilded bool) {
	body, relief := stone, accent
	if gilded {
		body, relief = trim, trim
	}
	sides := 8
	if b.distant {
		sides = 4
	}
	point := func(a, c, e float64) scene3d.Vec { return av(x+a*w, y+c*h, z+e*d) }
	sculpt := func(r archRole, rings ...carvingSection) {
		ring := func(v carvingSection, i int) scene3d.Vec {
			s, c := math.Sincos(2 * math.Pi * float64(i%sides) / float64(sides))
			return point(v.x+s*v.rx, v.y, v.z+c*v.rz)
		}
		for j := 1; j < len(rings); j++ {
			a, c := rings[j-1], rings[j]
			for i := range sides {
				p, q, u, v := ring(a, i), ring(a, i+1), ring(c, i+1), ring(c, i)
				if a.rx == 0 {
					b.quad(r, p, u, v, v)
				} else {
					b.quad(r, p, q, u, v)
				}
			}
		}
	}
	b.box(relief, x, y+.035*h, z, w, .07*h, d)
	if !b.distant {
		b.box(body, x, y+.09*h, z, .91*w, .04*h, .91*d)
	}
	if gilded {
		sculpt(body, carvingSection{0, .315, -.08, 0, 0}, carvingSection{0, .44, -.08, .26, .35}, carvingSection{0, .55, -.08, .22, .32}, carvingSection{0, .6, -.08, 0, 0})
		sculpt(body, carvingSection{0, .375, .17, 0, 0}, carvingSection{0, .43, .17, .21, .14}, carvingSection{0, .68, .22, .125, .09}, carvingSection{0, .8, .25, .13, .1})
	} else {
		sculpt(body, carvingSection{0, .06, -.1, .37, .32}, carvingSection{0, .28, -.13, .42, .34}, carvingSection{0, .54, .04, .33, .26}, carvingSection{0, .72, .13, .27, .17})
		sculpt(relief, carvingSection{0, .43, .08, 0, 0}, carvingSection{0, .67, .12, .47, .28}, carvingSection{0, .91, .1, .34, .2}, carvingSection{0, .96, .1, 0, 0})
	}
	size := 1.
	if gilded {
		size = .57
	}
	sculpt(body, carvingSection{0, .77 - .15*size, .26, 0, 0}, carvingSection{0, .77, .26, .34 * size, .17 * size}, carvingSection{0, .77 + .12*size, .22, .28 * size, .13 * size}, carvingSection{0, .77 + .17*size, .21, 0, 0})
	sculpt(body, carvingSection{0, .74 - .1*size, .35, 0, 0}, carvingSection{0, .74, .38, .21 * size, .12}, carvingSection{0, .74 + .06*size, .36, 0, 0})
	for _, s := range []float64{-1, 1} {
		if gilded {
			for _, j := range []float64{-.29, .16} {
				sculpt(body, carvingSection{s * .16, .065, j + .035, .059, .044}, carvingSection{s * .16, .25, j - .02, .038, .03}, carvingSection{s * .14, .47, j, .11, .09}, carvingSection{s * .12, .56, j, 0, 0})
			}
			sculpt(body, carvingSection{s * .075, .82, .23, .048, .034}, carvingSection{s * .19, .925, .16, .028, .02}, carvingSection{s * .14, 1, .11, 0, 0})
		} else {
			sculpt(body, carvingSection{s * .25, .065, .29, .155, .15}, carvingSection{s * .25, .19, .25, .095, .095}, carvingSection{s * .24, .53, .17, .12, .11}, carvingSection{s * .21, .6, .13, 0, 0})
			sculpt(body, carvingSection{s * .22, .84, .13, .11, .09}, carvingSection{s * .33, 1, .105, 0, 0})
		}
		if b.distant {
			continue
		}
		sculpt(relief, carvingSection{s * .15 * size, .79, .26 + .13*size, 0, 0}, carvingSection{s * .15 * size, .81, .26 + .13*size, .085 * size, .045 * size}, carvingSection{s * .19 * size, .84, .26 + .1*size, 0, 0})
		if !gilded {
			for i := range 3 {
				u := float64(i)
				sculpt(relief, carvingSection{s * (.29 + .035*u), .41 + .09*u, .2, 0, 0}, carvingSection{s * (.33 + .03*u), .58 + .09*u, .22, .102, .097}, carvingSection{s * .3, .68 + .09*u, .18, 0, 0})
			}
		}
	}
	if gilded {
		sculpt(body, carvingSection{0, .5, -.31, .06, .05}, carvingSection{0, .63, -.45, .037, .03}, carvingSection{0, .75, -.41, 0, 0})
	}
}
