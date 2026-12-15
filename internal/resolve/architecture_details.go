package resolve

import (
	"math"

	"github.com/nessalabs/nessa-video/scene3d"
)

func (b *building) terrace() {
	w, d, h := b.dim("width", 10), b.dim("depth", 6), b.dim("height", 1)
	n := b.count("steps", min(64, max(1, int(math.Ceil(h/.18)))), 0, 128)
	run := b.dim("run", h*1.7)
	sw := b.number("stair-width", .32*w, .001, w)
	b.box(stone, 0, .5*h, 0, w*.97, .76*h, d*.97)
	b.box(accent, 0, .06*h, 0, w, .12*h, d)
	b.box(stone, 0, .94*h, 0, w, .12*h, d)
	if !b.distant {
		b.box(accent, 0, .805*h, 0, w*.99, .05*h, d*.99)
		b.box(stone, 0, .16*h, 0, w*.985, .08*h, d*.985)
	}
	for i := range n {
		tread := run / float64(n)
		top := h * float64(n-i) / float64(n)
		b.box(stone, 0, top/2, d/2+(float64(i)+.5)*tread, sw, top, tread)
	}
}

func (b *building) round(r archRole, x, y, z, d0, d1, h float64) {
	n := 12
	if b.distant {
		n = 6
	}
	point := func(i int, d, dy float64) scene3d.Vec {
		s, c := math.Sincos(2 * math.Pi * float64(i%n) / float64(n))
		return av(x+s*d/2, y+dy, z+c*d/2)
	}
	for i := range n {
		a, c, f, g := point(i, d0, 0), point(i+1, d0, 0), point(i+1, d1, h), point(i, d1, h)
		b.quad(r, a, c, f, g)
		b.quad(r, c, a, av(x, y, z), av(x, y, z))
		if d1 > 0 {
			b.quad(r, g, f, av(x, y+h, z), av(x, y+h, z))
		}
	}
}

func (b *building) spire(x, y, z, w, h float64) {
	b.round(trim, x, y, z, w, w*.6, h*.35)
	if !b.distant {
		b.round(trim, x, y+.35*h, z, w*.6, w*.95, h*.16)
		b.round(trim, x, y+.51*h, z, w*.95, w*.45, h*.14)
		b.round(trim, x, y+.65*h, z, w*.45, 0, h*.35)
	} else {
		b.round(trim, x, y+.35*h, z, w*.7, 0, h*.65)
	}
}

func (b *building) ornament() { b.spire(0, 0, 0, b.dim("width", .4), b.dim("height", .8)) }

func (b *building) posts() {
	rail := b.Kind == "balustrade"
	defaultHeight := 3.
	if rail {
		defaultHeight = 1
	}
	w, h := b.dim("width", 8), b.dim("height", defaultHeight)
	n := b.count("bays", 5, 1, 128)
	span := w / float64(n)
	d := b.number("diameter", min(h*.105, span*.28), .0001, span*.6)
	for i := 0; i <= n; i++ {
		x := float64(i)*span - w/2
		if rail {
			b.box(stone, x, h*.45, 0, d, .9*h, d)
			b.spire(x, .9*h, 0, d*1.35, .1*h)
			if i < n && !b.distant {
				for j := 1; j <= 4; j++ {
					b.round(stone, x+span*float64(j)/5, .19*h, 0, .4*d, .4*d, .54*h)
				}
			}
			continue
		}
		b.box(stone, x, h*.04, 0, d*1.5, h*.08, d*1.5)
		b.round(timber, x, .08*h, 0, d, .9*d, .77*h)
		b.box(timber, x, h*.875, 0, d*1.7, h*.05, d*1.65)
		if !b.distant {
			b.round(stone, x, .08*h, 0, d*1.38, 1.16*d, .04*h)
			b.round(trim, x, .12*h, 0, d*1.06, d*1.06, h*.017)
			b.round(trim, x, .79*h, 0, d, d, h*.022)
			b.box(trim, x, .91*h, 0, span*.62, h*.02, d*1.2)
			b.box(timber, x, .93*h, 0, d*.83, h*.06, d*2.6)
		}
	}
	if rail {
		b.box(stone, 0, .79*h, 0, w, .12*h, d*1.24)
		b.box(accent, 0, .14*h, 0, w, .1*h, d*.9)
	} else {
		b.box(timber, 0, .95*h, 0, w+d*1.9, h*.1, d*1.04)
		b.box(trim, 0, .98*h, 0, w+2*d, h*.02, d*1.12)
	}
}

func (b *building) openings() {
	facade := b.Kind == "facade"
	defaultW, defaultH, defaultBays := 1.5, 2., 1
	if facade {
		defaultW, defaultH, defaultBays = 8, 3, 5
	}
	w, h := b.dim("width", defaultW), b.dim("height", defaultH)
	n := b.count("bays", defaultBays, 1, 64)
	cols, rows := b.count("cols", 5, 1, 32), b.count("rows", 4, 1, 32)
	if b.distant {
		cols, rows = min(2, cols), min(2, rows)
	}
	pitch := w / float64(n)
	t := min(pitch, h) * .04
	width, height, y := pitch-2*t, h-2*t, (h+t)/2
	if facade {
		b.box(wall, 0, h/2, -2*t, w, h, 4*t)
		b.box(timber, 0, .06*h, t, w, .12*h, t*2)
		b.box(timber, 0, .95*h, t, w, .1*h, t*2)
		for i := 0; i <= n; i++ {
			b.box(timber, float64(i)*pitch-w/2, h/2, 0, t*2.4, h, t*6)
		}
		width, height, y = .78*pitch, .63*h, .53*h
	}
	for i := range n {
		x := (float64(i)+.5)*pitch - w/2
		if b.Kind != "lattice" {
			b.box(pane, x, y, t*.5, width, height, t)
		}
		for j := 0; j <= cols; j++ {
			a := t * .45
			if j == 0 || j == cols {
				a = t
			}
			b.box(timber, x+width*(float64(j)/float64(cols)-.5), y, 1.5*t, a, height, t)
		}
		for j := 0; j <= rows; j++ {
			a := t * .45
			if j == 0 || j == rows {
				a = t
			}
			b.box(timber, x, y+height*(float64(j)/float64(rows)-.5), 2*t, width+t, a, t*.8)
		}
		b.box(trim, x, y-height/2-t, 1.7*t, width+2*t, t, 2*t)
	}
}

func (b *building) paving() {
	w, d := b.dim("width", 8), b.dim("depth", 12)
	cols, rows := b.count("cols", 10, 1, 64), b.count("rows", 16, 1, 64)
	if b.distant {
		cols, rows = min(cols, 3), min(rows, 4)
	}
	dx, dz := w/float64(cols), d/float64(rows)
	h := min(w, d) * .009
	// A shallow mortar bed and staggered top faces avoid per-slab hidden
	// sides, deep cracks and the long uninterrupted grid of square joints.
	gap := min(dx, dz) * .012
	bed := min(h*.45, gap*.8)
	b.box(mortar, 0, -(h+bed)/2, 0, w, h-bed, d)
	for j := range rows {
		z0 := float64(j)*dz - d/2 + gap
		z1 := z0 + dz - 2*gap
		shift := float64(j%2) * .5
		for i := 0; i < cols+j%2; i++ {
			x := (float64(i)-shift)*dx - w/2
			x0, x1 := max(-w/2, x)+gap, min(w/2, x+dx)-gap
			r := stone
			if (i*31+j*19+i*j*7)%23 < 5 {
				r = accent
			}
			b.quad(r, av(x0, 0, z0), av(x0, 0, z1), av(x1, 0, z1), av(x1, 0, z0))
		}
	}
	if b.Kind == "street" {
		for _, x := range []float64{-w * .525, w * .525} {
			b.box(stone, x, .5*h, 0, .05*w, 3*h, d)
		}
	}
}
