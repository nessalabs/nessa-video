package resolve

import (
	"math"

	"github.com/nessalabs/nessa-video/scene3d"
)

// Adjacent faces share the same normalized hip curve, including the lift
// falloff. The short faces terminate at the ends of the ridge.
func (b *building) roof() {
	w, d := b.dim("width", 10), b.dim("depth", 6)
	rise := b.dim("rise", d*.3)
	ridge := b.number("ridge", max(0., w-d*.8), 0, w*.99)
	lift := b.number("lift", rise*.24, 0, 1e6)
	curve := b.number("curve", 1.6, .1, 8)
	h := b.dim("thickness", min(w, d)*.028)
	cols, rows := b.count("tiles", 32, 4, 128), b.count("courses", 9, 1, 48)
	if rows*cols > 2048 {
		b.bad("tiles", "limit tiles times courses to 2048")
		return
	}
	rafters, finials := true, true
	if _, ok := b.Prop("rafters"); ok {
		rafters = b.flag("rafters")
	}
	if _, ok := b.Prop("finials"); ok {
		finials = b.flag("finials")
	}
	if b.distant {
		cols, rows = min(cols, 8), min(rows, 3)
		rafters = false
	}
	for face := range 4 {
		side := face%2 == 1
		sample := func(u, t, dy float64) scene3d.Vec {
			x, z := u*(w+(ridge-w)*t)/2, d*(1-t)/2
			if side {
				x, z = (w+(ridge-w)*t)/2, -u*d*(1-t)/2
			}
			if face >= 2 {
				x, z = -x, -z
			}
			y := rise*math.Pow(max(0., t), curve) + lift*math.Pow(u, 6)*(1-t) + dy
			return av(x, y, z)
		}
		for i := range cols {
			u, v := 2*float64(i)/float64(cols)-1, 2*float64(i+1)/float64(cols)-1
			b.quad(fascia, sample(u, 0, -h), sample(v, 0, -h), sample(v, 0, 0), sample(u, 0, 0))
			b.quad(trim, sample(u, -.001, -.3*h), sample(v, -.001, -.3*h), sample(v, -.001, -.1*h), sample(u, -.001, -.1*h))
			for j := range rows {
				t, s := float64(j)/float64(rows), float64(j+1)/float64(rows)
				r := tile
				if (i*17+j*11+i*j)%7 < 2 {
					r = shade
				}
				b.quad(r, sample(u, t, 0), sample(v, t, 0), sample(v, s, 0), sample(u, s, 0))
				b.quad(timber, sample(v, t, -h), sample(u, t, -h), sample(u, s, -h), sample(v, s, -h))
				if i == 0 {
					b.beam(trim, sample(-1, t, .12*h), sample(-1, s, .12*h), h*.73)
				}
				if !b.distant && i > 0 && (!side || s < 1) {
					b.beam(tile, sample(u, t, 0), sample(u, s, 0), min(h*.2, min(d, w)/float64(cols)*.18))
					if rafters && i%2 == 0 && t < .45 {
						b.beam(timber, sample(u, t, -h), sample(u, s, -h), h*.5)
					}
				}
			}
		}
	}
	if ridge > 0 {
		b.box(tile, 0, rise+.31*h, 0, ridge+h, h, 1.3*h)
		b.box(trim, 0, rise+.86*h, 0, ridge+h, .14*h, 1.35*h)
	}
	if finials {
		for _, x := range []float64{-ridge / 2, ridge / 2} {
			b.spire(x, rise, 0, 1.65*h, 3.1*h)
			if ridge == 0 {
				break
			}
		}
	}
}

// A diamond section swept in the horizontal normal plane. Consecutive
// segments of a straight run share rings even when their slope changes.
func (b *building) beam(r archRole, a, c scene3d.Vec, width float64) {
	dx, dz := c.X-a.X, c.Z-a.Z
	k := width * .5 / math.Hypot(dx, dz)
	ring := func(p scene3d.Vec) [4]scene3d.Vec {
		return [4]scene3d.Vec{av(p.X, p.Y+width*.5, p.Z), av(p.X-dz*k, p.Y, p.Z+dx*k), av(p.X, p.Y-width*.5, p.Z), av(p.X+dz*k, p.Y, p.Z-dx*k)}
	}
	v, w := ring(a), ring(c)
	for i := range 4 {
		j := (i + 1) % 4
		b.quad(r, v[i], v[j], w[j], w[i])
	}
	b.quad(r, v[3], v[2], v[1], v[0])
	b.quad(r, w[0], w[1], w[2], w[3])
}
