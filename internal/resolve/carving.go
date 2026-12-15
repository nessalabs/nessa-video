package resolve

import (
	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

func (p *worldParts) carving(ch *script.Node, _ map[string]*script.Node) (partGeometry, bool) {
	keys := "height depth"
	switch ch.Kind {
	case "diamond-window":
		keys += " cols rows"
	case "carved-bracket", "gilded-animal", "stone-guardian":
	default:
		return partGeometry{}, false
	}
	return p.buildArchitecture(ch, keys, func(b *building) {
		switch ch.Kind {
		case "diamond-window":
			b.diamondWindow(0, 0, 0, b.dim("width", 1.5), b.dim("height", 2), b.dim("depth", .24), b.count("cols", 6, 1, 32), b.count("rows", 8, 1, 32))
		case "carved-bracket":
			b.carvedBracket(0, 0, 0, b.dim("width", 1), b.dim("height", 1), b.dim("depth", 1))
		default:
			b.guardian(0, 0, 0, b.dim("width", .8), b.dim("height", 1.5), b.dim("depth", 1.2), ch.Kind == "gilded-animal")
		}
	})
}

// A diagonal strut fans into two forks and a projecting central corbel.
func (b *building) carvedBracket(x, y, z, w, h, d float64) {
	pt := func(a, c, e float64) scene3d.Vec { return av(x+a*w, y+c*h, z+e*d) }
	t := min(w, h, d)
	b.box(timber, x, y+.09*h, z-.36*d, .28*w, .18*h, .28*d)
	b.beam(carvedWood, pt(0, .13, -.37), pt(0, .87, .39), .26*t)
	b.box(timber, x, y+.95*h, z+.35*d, w, .1*h, .3*d)
	b.box(trim, x, y+.16*h, z-.35*d, .32*w, .033*h, .29*d)
	for _, s := range []float64{-1, 1} {
		b.beam(carvedWood, pt(0, .43, -.07), pt(s*.39, .92, .34), .105*t)
		if b.distant {
			continue
		}
		b.box(carvedWood, x+s*.39*w, y+.87*h, z+.34*d, .19*w, .1*h, .24*d)
		b.box(carvedWood, x+s*.39*w, y+.835*h, z+.34*d, .2*w, .03*h, .25*d)
		b.beam(timber, pt(s*.15, .62, .09), pt(s*.13, .92, .32), .064*t)
		b.beam(timber, pt(s*.31, .82, .25), pt(s*.43, .73, .22), .072*t)
		b.beam(carvedWood, pt(s*.43, .73, .22), pt(s*.46, .78, .23), .05*t)
	}
	if !b.distant {
		b.box(carvedWood, x, y+.42*h, z-.06*d, .29*w, .105*h, .25*d)
		b.box(trim, x, y+.43*h, z-.055*d, .35*w, .056*h, .24*d)
		// The strut has a diamond section. Follow both underside faces
		// with a broad raised fillet instead of burying a narrow second beam.
		edge := func(u, side float64) scene3d.Vec {
			v := pt(0, .13+.74*u, -.37+.76*u)
			v.X += side * .058 * t
			v.Y -= (.14 - .058*side*side) * t
			return v
		}
		for _, s := range []float64{-1, 1} {
			b.quad(timber, edge(.18, 0), edge(.18, s), edge(.94, s), edge(.94, 0))
		}
	}
}

func (b *building) diamondWindow(x, y, z, w, h, d float64, cols, rows int) {
	b.box(pane, x, y+.5*h, z-.36*d, .86*w, .84*h, .28*d)
	for _, s := range []float64{-1, 1} {
		b.box(timber, x+s*.42*w, y+.5*h, z, .105*w, .8*h, .72*d)
		b.box(timber, x, y+(.5+s*.45)*h, z, w, .1*h, .98*d)
		b.box(trim, x, y+(.5+s*.42)*h, z+.49*d, .96*w, .023*h, .02*d)
		if !b.distant {
			b.box(timber, x+s*.356*w, y+.5*h, z+.04*d, .034*w, .8*h, .43*d)
			b.box(timber, x, y+(.5+s*.377)*h, z+.03*d, .74*w, .046*h, .54*d)
			b.box(carvedWood, x+s*.42*w, y+.5*h, z+.37*d, .041*w, .8*h, .043*d)
		}
	}
	// Clip lines v = u + k in cell coordinates. A whole diagonal costs
	// one quad regardless of the number of joints along its length.
	if b.distant {
		cols = min(cols, 3)
		rows = min(rows, 4)
	}
	dx, dy := .74*w/float64(cols), .8*h/float64(rows)
	half := .118 * min(dx, dy)
	for _, s := range []float64{-1, 1} {
		point := func(u, k int, offset float64) scene3d.Vec {
			return av(x+s*(float64(u)*dx-.37*w), y+.1*h+float64(u+k)*dy+offset, z+s*.04*d)
		}
		for k := 1 - cols; k < rows; k++ {
			a, c := max(0, -k), min(cols, rows-k)
			if s < 0 {
				a, c = c, a
			}
			b.quad(carvedWood, point(a, k, -half), point(c, k, -half), point(c, k, half), point(a, k, half))
		}
	}
}
