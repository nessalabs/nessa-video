package resolve

import (
	"math/rand/v2"
	"strconv"
)

// Generate one continuous frontage. All random choices precede the detail
// branches so that rooflines and openings agree across levels.
func (b *building) streetscape() {
	width, depth := b.dim("width", 30), b.dim("depth", 5)
	n, floors := b.count("count", 6, 1, 64), b.count("floors", 3, 1, 12)
	if n*floors > 384 {
		b.bad("count", "limit count times floors to 384")
		return
	}
	var seed uint64
	if s, ok := b.Prop("seed"); ok {
		v, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			b.bad("seed", "use an unsigned integer")
		}
		seed = v
	}
	rng := rand.New(rand.NewPCG(seed, 92))
	// Perturb internal boundaries only. The two ends stay exactly at ±width/2.
	pitch := width / float64(n)
	left := -width / 2
	for i := range n {
		right := width / 2
		if i+1 < n {
			right = -width/2 + pitch*(float64(i+1)+.27*(rng.Float64()-.5))
		}
		x, w := (left+right)/2, right-left
		left = right
		bayCount := 2 + rng.IntN(3)
		door := rng.IntN(bayCount)
		floorH := pitch * (.39 + .30*rng.Float64())
		h := floorH * float64(floors)
		z := depth * (.34 + .16*rng.Float64())
		t := min(floorH, w, depth) * .035
		rise := min(depth, pitch) * (.14 + .24*rng.Float64())
		roofColor := tile
		if rng.IntN(3) == 0 {
			roofColor = shade
		}
		masonry := wall
		variation := (uint64(i)*17 + seed*13 + uint64(door)) % 11
		if variation < 3 {
			masonry = stone
		}
		if variation == 5 {
			masonry = accent
		}
		b.box(masonry, x, h/2, 0, w, h, 2*z)
		for _, sign := range []float64{-1, 1} {
			edge := x + sign*w/2
			b.quad(masonry, av(edge, h, sign*z), av(edge, h, -sign*z), av(edge, h+rise, 0), av(edge, h+rise, 0))
			a, c := x-sign*w/2, x+sign*w/2
			front := sign * (z + 2*t)
			b.quad(roofColor, av(a, h, front), av(c, h, front), av(c, h+rise, 0), av(a, h+rise, 0))
			b.quad(fascia, av(a, h-t, front), av(c, h-t, front), av(c, h, front), av(a, h, front))
			if !b.distant {
				b.quad(timber, av(c, h-t, front), av(a, h-t, front), av(a, h+rise-t, 0), av(c, h+rise-t, 0))
				b.box(timber, edge-sign*t, h/2, z, 1.7*t, h, 2*t)
			}
		}
		b.box(timber, x, h+rise, 0, w, t, 1.8*t)
		// A short setback loft breaks the skyline without changing the lot.
		if variation == 3 || variation == 7 {
			b.box(masonry, x, h+rise*.87, 0, w*.49, rise*1.1, z*.94)
			b.box(roofColor, x, h+rise*1.42, 0, w*.6, t, z*1.12)
			for _, side := range []float64{-1, 1} {
				u := x + side*w*.106
				b.quad(pane, av(u-.058*w, h+rise*.88, z*.48), av(u+.058*w, h+rise*.88, z*.48), av(u+.058*w, h+rise*1.26, z*.48), av(u-.058*w, h+rise*1.26, z*.48))
			}
		}
		bay := w / float64(bayCount)
		for j := range floors {
			base := float64(j) * floorH
			if b.distant && j > 0 && variation%2 == 0 {
				b.quad(timber, av(x-w/2, base, z+4*t), av(x+w/2, base, z+4*t), av(x+w/2, base+2*t, z), av(x-w/2, base+2*t, z))
			}
			if !b.distant {
				b.box(fascia, x, base+t, z, w, 2*t, 2*t)
				if j > 0 && variation%3 == 1 {
					b.box(timber, x, base+.035*floorH, z+3*t, w*.92, t, 6*t)
					b.box(timber, x, base+.246*floorH, z+5.5*t, w*.92, t, t)
					for bar := 0; bar <= bayCount*2; bar++ {
						u := x + w*.45*(float64(bar)/float64(bayCount)-1)
						b.box(timber, u, base+.14*floorH, z+5.5*t, .65*t, .204*floorH, .65*t)
					}
				}
				if j > 0 && (i+j)%3 == 0 {
					b.box(timber, x, base, z+2*t, w, 1.9*t, 6*t)
					b.quad(roofColor, av(x-w/2, base, z+5*t), av(x+w/2, base, z+5*t), av(x+w/2, base+2.9*t, z), av(x-w/2, base+2.9*t, z))
				}
			}
			for k := range bayCount {
				center := x + (float64(k)+.5)*bay - w/2
				a, c := center-.29*bay, center+.29*bay
				bottom, top := base+.26*floorH, base+.8*floorH
				entry := j == 0 && k == door
				if entry {
					bottom = 0
				}
				b.quad(pane, av(a, bottom, z+.3*t), av(c, bottom, z+.3*t), av(c, top, z+.3*t), av(a, top, z+.3*t))
				if b.distant {
					if !entry && variation%3 != 0 {
						b.quad(timber, av(center-.45*t, bottom, z+.4*t), av(center+.45*t, bottom, z+.4*t), av(center+.45*t, top, z+.4*t), av(center-.45*t, top, z+.4*t))
					}
					continue
				}
				for _, u := range []float64{a, c} {
					b.box(timber, u, (bottom+top)/2, z+.6*t, t, top-bottom, 1.2*t)
				}
				b.box(timber, center, top, z+t, c-a+2*t, t, 2*t)
				if !entry {
					b.box(timber, center, (top+bottom)/2, z+.7*t, .48*t, top-bottom, t*.7)
					b.box(timber, center, top-.18*floorH, z+t, c-a, t*.5, t*.65)
					b.box(timber, center, bottom, z+t, c-a+2*t, t, 2.5*t)
				}
			}
		}
	}
}
