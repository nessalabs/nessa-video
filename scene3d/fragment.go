package scene3d

import (
	"image/color"
	"math"
)

// These gradients are constant across a projected triangle. Both a center
// sample and a covered subsample use the same material and surface normal.
type fragmentShader struct {
	paint       *palette
	a, b, c     *sample
	du, dv, dq  [2]float64
	dnB, dnC    Vec
	ux, vx      float64
	mixedFilter bool
}

func (f *fragmentShader) shade(x, y, x1 int, u, v, q, light float64, span *exposureSpan) color.RGBA {
	paint, a, b, c := f.paint, f.a, f.b, f.c
	du, dv, dq := f.du, f.dv, f.dq
	level := int(min(127, max(0, light*127)))
	if paint.plain {
		col := paint.colors[0][level]
		if paint.rig != nil {
			return f.expose(col, x, y, x1, u, v, q, span)
		}
		return col
	}
	dnB, dnC, mixedFilter := f.dnB, f.dnC, f.mixedFilter
	variant := 0
	if paint.texture != Solid {
		tv := (a.v + u*(b.v-a.v) + v*(c.v-a.v)) / q
		cell := int(math.Floor(tv * 6))
		if paint.texture == Checker {
			tu := (a.u + u*(b.u-a.u) + v*(c.u-a.u)) / q
			cell += int(math.Floor(tu * 8))
		}
		variant = cell & 1
	}
	col := paint.colors[variant][level]
	if paint.imageMap.img != nil {
		tu := (a.u + u*(b.u-a.u) + v*(c.u-a.u)) / q
		tv := (a.v + u*(b.v-a.v) + v*(c.v-a.v)) / q
		tex := &paint.imageMap
		nearest := tex.magNearest
		if mixedFilter && tex.minifying(tu, tv, q, du, dv, dq) {
			nearest = tex.minNearest
		}
		col = tex.sample(tu, tv, level, nearest)
	}
	if paint.grain != nil {
		if paint.finish == "stone" {
			col = paint.stoneColor(col, x, y, 1/q, dq[0], dq[1])
		} else {
			col = paint.studioGrainColor(col, x, y, 1/q, dq[0], dq[1])
		}
	} else if paint.finish == "wood" {
		z := 1 / q
		col = woodColor(col, paint.along.at(x, y, z), paint.across.at(x, y, z))
	}
	if paint.customDaylight {
		return col
	}
	if paint.rig != nil {
		col = f.expose(col, x, y, x1, u, v, q, span)
	}
	if s := paint.studio; s != nil {
		n := a.studioNormal.add(dnB.mul(u)).add(dnC.mul(v))
		eye := s.ray(x, y)
		switch {
		case paint.brush != nil:
			n, lobe := paint.brush.sample(n, eye, x, y, 1/q, dq)
			if paint.metalRig != nil {
				col = paint.metalRig.metalReflection(col, n, eye, q, &lobe)
			} else {
				col = studioMetal(col, s.env.sample(n, eye))
			}
		case paint.metalRig != nil:
			col = paint.metalRig.metal(col, n, eye, q)
		case isMetalFinish(paint.finish):
			col = studioMetal(col, s.env.sample(n, eye))
		default:
			col = studioWood(col, s.env.sample(n, eye))
		}
	} else if isMetalFinish(paint.finish) {
		gloss := (a.gloss + u*(b.gloss-a.gloss) + v*(c.gloss-a.gloss)) / q
		col = metalColor(col, gloss)
	}
	return col
}

func (f *fragmentShader) expose(c color.RGBA, x, y, x1 int, u, v, q float64, span *exposureSpan) color.RGBA {
	rig := f.paint.rig
	if x >= span.end {
		span.reset(rig, x, y, x1, u, v, f.ux, f.vx, q, f.a, f.b, f.c, f.dnB, f.dnC)
	}
	return span.color(rig, c, x)
}
