package resolve

import (
	"math"

	"github.com/nessalabs/nessa-video/scene3d"
)

// The tile ribs are folds in a shared roof profile. This keeps the roof
// inexpensive even for multi-tier stacks seen from below.
func (b *building) canopy(w, d, y, rise float64) {
	ridge := max(0., w-d)
	t := min(w, d) * .019
	cols, rows := 40, 5
	if b.distant {
		cols, rows = 6, 2
	}
	for face := range 4 {
		b.frontage(face, func() {
			point := func(i, j int, offset float64) scene3d.Vec {
				u, v := 2*float64(i)/float64(cols)-1, float64(j)/float64(rows)
				half := (w*(1-v) + ridge*v) / 2
				x, z := u*half, d*(1-v)/2
				if face%2 == 1 {
					x, z = z*u, half
				}
				lift := .128 * rise * math.Pow(u, 6) * (1 - v)
				return av(x, y+rise*math.Pow(v, 1.35)+lift+offset, z)
			}
			for i := range cols {
				band := func(r archRole, lo, hi float64) {
					b.quad(r, point(i, 0, lo), point(i+1, 0, lo), point(i+1, 0, hi), point(i, 0, hi))
				}
				band(fascia, -.91*t, -.17*t)
				band(trim, -t, -.91*t)
				band(trim, -.17*t, 0)
				band(timber, -1.22*t, -t)
				for j := range rows {
					r := tile
					if (i/2+j*3)%5 == 0 {
						r = shade
					}
					rib := func(i, j int) scene3d.Vec {
						if j == rows {
							return point(i, j, 0)
						}
						return point(i, j, float64(i%2)*.14*t*math.Sin(math.Pi*float64(j)/float64(rows)))
					}
					b.quad(r, rib(i, j), rib(i+1, j), rib(i+1, j+1), rib(i, j+1))
					b.quad(timber, point(i+1, j, -t), point(i, j, -t), point(i, j+1, -t), point(i+1, j+1, -t))
					if i == 0 {
						b.beam(trim, point(0, j, .03*t), point(0, j+1, .03*t), .59*t)
					}
					if !b.distant && i%2 == 0 && j < 2 {
						b.beam(carvedWood, point(i, j, -t), point(i, j+1, -t), .56*t)
					}
				}
			}
			if !b.distant {
				a := point(0, 0, 0)
				b.spire(a.X, a.Y, a.Z, .63*t, 1.32*t)
				b.round(trim, a.X, a.Y-2*t, a.Z, .56*t, .1*t, t)
				// Pendants hang clear of the corner where the hip ridge ends.
				if w == d {
					for _, i := range []int{cols / 6, cols * 5 / 6} {
						e := point(i, 0, -t)
						b.box(carvedWood, e.X, e.Y-.49*t, e.Z, .13*t, 1.02*t, .13*t)
						b.round(trim, e.X, e.Y-1.48*t, e.Z, .78*t, .24*t, .52*t)
					}
				}
			}
		})
	}
	if ridge > 0 {
		b.box(tile, 0, y+rise, 0, ridge+t, t, t)
	}
}

func (b *building) pagoda() {
	w := b.dim("width", 14)
	y, deck := b.platform(w, w, 4)
	levels := b.count("levels", 3, 1, 6)
	bays := b.count("bays", 7, 2, 12)
	taper := b.number("taper", .76, .55, .95)
	span := deck * .82
	// A narrow top terrace needs a deeper overhang to shelter the stairs.
	roof := span * (1.52 + .65*(1-deck/w))
	rise := b.dim("rise", roof*.235)
	h := span * .46
	for k := range levels {
		core := span
		if k == 0 {
			core *= .72
		}
		b.box(wall, 0, y+h/2, 0, core, h, core)
		for face := range 4 {
			b.frontage(face, func() {
				n := 3
				if k > 0 {
					n = max(1, bays/2-k+1)
				}
				b.bayWindows(core, y, core/2, h, n, k == 0)
				b.gallery(span, y, span/2, h, (roof-span)/2, max(2, bays-k), k == 0)
			})
		}
		y += h
		b.canopy(roof, roof, y, rise)
		if k == levels-1 {
			b.round(trim, 0, y+rise*.94, 0, roof*.115, roof*.056, roof*.105)
			b.spire(0, y+rise*.94+roof*.105, 0, roof*.081, roof*.154)
		}
		h = rise * 1.20
		rise *= .87
		roof *= taper
		span = roof * .54
	}
}

func (b *building) bayWindows(w, y, z, h float64, n int, entry bool) {
	pitch := w / float64(n)
	for j := range n {
		x := (float64(j)+.5)*pitch - w/2
		base, height := .23*h, .48*h
		if entry && j == n/2 {
			base, height = 0, .72*h
		}
		ww := min(.7*pitch, h*.75)
		if b.distant {
			b.quad(pane, av(x-ww/2, y+base, z+.001*h), av(x+ww/2, y+base, z+.001*h), av(x+ww/2, y+base+height, z+.001*h), av(x-ww/2, y+base+height, z+.001*h))
			b.box(carvedWood, x, y+base+height, z, ww*1.16, h*.07, h*.11)
		} else {
			b.diamondWindow(x, y+base, z+h*.042, ww, height, h*.08, 5, 5)
			// Project a carved pediment over each recessed opening.
			apex := av(x, y+base+height+.095*h, z+h*.074)
			for _, s := range []float64{-1, 1} {
				b.beam(carvedWood, av(x+s*.56*ww, y+base+height, z+h*.074), apex, .044*h)
			}
		}
	}
}

func (b *building) gallery(w, y, z, h, over float64, n int, posts bool) {
	pitch := w / float64(n)
	a := min(h*.081, pitch*.23)
	b.box(timber, 0, y+.9*h, z, w+a, .12*h, a*1.6)
	b.box(carvedWood, 0, y+.844*h, z, w+2*a, .033*h, a*1.83)
	for i := range n {
		x := float64(i)*pitch - w/2
		if posts {
			b.box(timber, x, y+.43*h, z, a, .86*h, a)
			b.box(stone, x, y+.05*h, z, a*1.48, h*.1, a*1.48)
			if !b.distant {
				b.box(timber, x, y+.114*h, z, a*1.62, h*.028, a*1.62)
			}
			b.box(carvedWood, x, y+.8*h, z, a*1.81, h*.076, a*1.81)
			if !b.distant {
				// A recessed post panel framed by two projecting stiles.
				for _, side := range []float64{-1, 1} {
					b.box(carvedWood, x+side*.36*a, y+.42*h, z+.5*a, .17*a, .55*h, .12*a)
				}
				b.box(carvedWood, x, y+.42*h, z+.5*a, .12*a, .55*h, .15*a)
				// Diamond boss on the recessed face of each post.
				b.quad(trim, av(x-.34*a, y+.42*h, z+.59*a), av(x, y+.42*h-.42*a, z+.59*a), av(x+.34*a, y+.42*h, z+.59*a), av(x, y+.42*h+.42*a, z+.59*a))
				b.box(trim, x, y+.147*h, z, a*1.38, h*.038, a*1.38)
				b.box(carvedWood, x, y+.72*h, z, a*1.38, h*.055, a*1.38)
				b.box(trim, x, y+.76*h, z, a*1.48, h*.03, a*1.48)
				b.beam(carvedWood, av(x, y+.65*h, z), av(x+.39*pitch, y+.87*h, z), a*.86)
				b.beam(carvedWood, av(x+pitch, y+.65*h, z), av(x+.61*pitch, y+.87*h, z), a*.86)
			}
		}
		if !b.distant {
			b.carvedBracket(x, y+.47*h, z+.44*over, a*1.55, .55*h, .95*over)
			b.box(timber, x+pitch/2, y+.935*h, z+a, a*.81, .1*h, a*2.1)
			// Span from the gallery beam out to the rafters. Exposed
			// shafts and broad ferrules keep their profile in deep shade.
			b.beam(carvedWood, av(x+pitch*.5, y+.61*h, z), av(x+pitch*.5, y+.985*h, z+.84*over), a*.74)
			b.box(trim, x+pitch*.5, y+.86*h, z+.56*over, .83*a, .042*h, .91*a)
			b.box(carvedWood, x, y+.94*h, z+.61*over, pitch*.43, .07*h, a*1.6)
			// Protect the bracket end with a broad gilt cap. Keep the
			// profile readable even where the finer inlays fall below a pixel.
			b.box(trim, x, y+.944*h, z+.61*over+.82*a, .64*a, .043*h, .11*a)
			b.box(timber, x, y+.86*h, z+.27*over, pitch*.34, .066*h, a*1.4)
		} else {
			b.beam(timber, av(x, y+.63*h, z), av(x, y+.99*h, z+over*.8), a)
		}
	}
}

func (b *building) hall() {
	palace := b.Kind == "palace"
	width, bays := 8., 3
	if palace {
		width, bays = 24, 9
	}
	w := b.dim("width", width)
	d := b.dim("depth", min(7, w*.8))
	floors := b.count("floors", 3, 1, 6)
	n := b.count("bays", bays, 1, 16)
	h := b.dim("floor-height", 3)
	rise := b.dim("rise", min(w, d)*.28)
	over := min(h, w, d) * .36
	total := h * float64(floors)
	b.box(wall, 0, total/2, 0, w, total, d)
	b.box(stone, 0, h*.056, 0, w+.12*h, h*.112, d+.12*h)
	for face := range 4 {
		b.frontage(face, func() {
			width, z, count := w, d/2, n
			if face%2 == 1 {
				width, z, count = d, w/2, max(1, min(6, int(math.Round(d/w*float64(n)))))
			}
			for floor := range floors {
				y := float64(floor) * h
				b.box(timber, 0, y+.94*h, z, width+.05*h, .095*h, .12*h)
				b.bayWindows(width, y, z, h, count, floor == 0 && face%2 == 0)
				if palace && floor == floors-1 {
					b.box(timber, 0, y, z+.18*over, width+.4*over, .1*h, .53*over)
					b.gallery(width, y, z+.33*over, h, .67*over, count, true)
				}
			}
		})
	}
	b.canopy(w+2*over, d+2*over, total, rise)
	if palace && floors > 1 {
		b.canopy(w+over, d+over, total-h, .57*rise)
	}
}
