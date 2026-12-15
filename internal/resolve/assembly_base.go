package resolve

import (
	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

func (p *worldParts) assembly(ch *script.Node, _ map[string]*script.Node) (partGeometry, bool) {
	const base = "tiers tier-height setback stair-width steps guardians"
	var keys string
	var build func(*building)
	switch ch.Kind {
	case "pagoda":
		keys, build = base+" levels bays taper rise", (*building).pagoda
	case "plinth":
		keys, build = base+" depth", (*building).steppedBase
	case "townhouse", "palace":
		keys, build = "depth floors floor-height bays rise", (*building).hall
	default:
		return partGeometry{}, false
	}
	if _, ok := ch.Prop("palette"); !ok {
		copy := *ch
		copy.Props = append(ch.Props[:len(ch.Props):len(ch.Props)], script.Prop{Key: "palette", Value: "newar"})
		ch = &copy
	}
	return p.buildArchitecture(ch, keys, build)
}

// Draw each frontage in its own +Z frame. Rotate only the newly appended
// vertices so all four sides share one mesh per material.
func (b *building) frontage(side int, draw func()) {
	var start [roleCount]int
	for i := range b.batches {
		start[i] = len(b.batches[i].v)
	}
	draw()
	for i := range b.batches {
		verts := b.batches[i].v[start[i]:]
		for j := range verts {
			a := &verts[j].Position
			switch side {
			case 1:
				a.X, a.Z = a.Z, -a.X
			case 2:
				a.X, a.Z = -a.X, -a.Z
			case 3:
				a.X, a.Z = -a.Z, a.X
			}
		}
	}
}

func (b *building) steppedBase() {
	w := b.dim("width", 12)
	b.platform(w, b.dim("depth", w), 3)
}

// Each course is split around the stairwell. The flight ends exactly at
// the top landing, so no terrace face ever pokes through a tread.
func (b *building) platform(w, d float64, def int) (height, top float64) {
	minimum := 1
	if b.Kind == "pagoda" {
		minimum = 0
	}
	n := b.count("tiers", def, minimum, 16)
	size := min(w, d)
	h := b.dim("tier-height", size*.045)
	setback := b.number("setback", min(h*.86, size*.29/float64(max(n, 1))), 0, size*.35/float64(max(n, 1)))
	top = size - 2*float64(max(n-1, 0))*setback
	sw := b.number("stair-width", min(top*.5, size*.24), size*.05, top*.78)
	steps := b.count("steps", 4, 0, 10)
	guards := b.flag("guardians")
	if n == 0 {
		return 0, size
	}
	height = h * float64(n)
	landing := d/2 - float64(n)*setback
	for i := range n {
		inset := float64(i) * setback
		course := func(r archRole, y, t, lip float64) {
			half, front := w/2-inset-lip, d/2-inset-lip
			y += float64(i) * h
			if steps == 0 || front <= landing {
				b.box(r, 0, y, 0, 2*half, t, 2*front)
				return
			}
			b.box(r, 0, y, (landing-front)/2, 2*half, t, landing+front)
			for _, s := range []float64{-1, 1} {
				b.box(r, s*(half+sw/2)/2, y, (front+landing)/2, half-sw/2, t, front-landing)
			}
		}
		lip := min(.1*h, size*.008)
		if b.distant {
			course(wall, .43*h, .86*h, lip)
		} else {
			course(accent, .065*h, .13*h, lip*.38)
			course(wall, .45*h, .64*h, lip)
			course(accent, .815*h, .09*h, lip*.65)
		}
		course(stone, .93*h, .14*h, 0)
	}
	if steps == 0 {
		return height, top
	}
	start := d/2 + min(height*.3, size*.065)
	count := n * steps
	tread := (start - landing) / float64(count)
	for i := range count {
		y := height * float64(i+1) / float64(count)
		z := start - (float64(i)+.5)*tread
		capH := 0.
		if !b.distant {
			capH = .058 * h
			b.box(accent, 0, y-capH/2, z+.032*tread, sw, capH, tread*1.064)
		}
		b.box(stone, 0, (y-capH)/2, z, sw, y-capH, tread)
	}
	rail := min(sw*.123, h*.65)
	for _, s := range []float64{-1, 1} {
		x := s * (sw - rail) / 2
		// A solid stone stringer closes the sawtooth gap beside the flight.
		for _, slope := range []struct {
			r                archRole
			base, top, width float64
		}{{accent, -.75, 1.20, 1.19}, {stone, 1.20, 1.69, 1.45}} {
			point := func(side, rise, run float64) scene3d.Vec {
				return av(x+side*rail*slope.width/2, max(0., run*height+rise*rail), start+(landing-start)*run)
			}
			for _, side := range []float64{-1, 1} {
				b.quad(slope.r, point(side, slope.base, 0), point(side, slope.base, 1), point(side, slope.top, 1), point(side, slope.top, 0))
			}
			b.quad(slope.r, point(-1, slope.top, 0), point(1, slope.top, 0), point(1, slope.top, 1), point(-1, slope.top, 1))
		}
		// Seat both sloped beams in a capped newel, including the
		// exposed upper end where the flight meets the flat landing.
		for _, end := range []struct{ z, y float64 }{{start, 0}, {landing, height}} {
			b.box(stone, x, end.y+rail, end.z, rail*1.64, rail*2, rail*1.64)
			if !b.distant {
				b.box(accent, x, end.y+rail*1.85, end.z, rail*1.78, rail*.31, rail*1.78)
				b.box(stone, x, end.y+rail*2.13, end.z, rail*1.92, rail*.25, rail*1.92)
				b.round(stone, x, end.y+rail*2.255, end.z, rail*.74, rail*.38, rail*.43)
			}
		}
		// Divide long flights with a collared pier seated on the stringer.
		if !b.distant && count >= 10 && start-landing > 6*rail {
			mid := (start + landing) / 2
			b.box(stone, x, height/4+1.08*rail, mid, 1.7*rail, height/2+2.16*rail, 1.7*rail)
			b.box(accent, x, height/2+2.27*rail, mid, 1.91*rail, .22*rail, 1.91*rail)
			b.round(stone, x, height/2+2.38*rail, mid, 1.18*rail, .34*rail, .85*rail)
		}
		if guards {
			base := sw * .36
			b.box(accent, x, base*.08, start+base*.57, base, base*.16, base*1.22)
			b.box(stone, x, base*.26, start+base*.57, base*.89, base*.20, base*1.16)
			b.box(accent, x, base*.40, start+base*.57, base, base*.08, base*1.22)
			if !b.distant {
				// Front relief stays between the two projecting courses.
				for _, side := range []float64{-1, 1} {
					b.box(accent, x+side*base*.35, base*.26, start+base*1.15, base*.044, base*.18, base*.057)
				}
				b.beam(accent, av(x-base*.095, base*.26, start+1.16*base), av(x+base*.095, base*.26, start+1.16*base), base*.16)
			}
			b.guardian(x, base*.44, start+base*.57, sw*.34, sw*.51, sw*.41, false)
		}
	}
	return height, top
}
