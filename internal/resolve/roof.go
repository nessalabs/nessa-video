package resolve

import (
	"image/color"
	"math"
	"math/rand/v2"
	"strconv"

	"github.com/nessalabs/nessa-video/scene3d"
)

// A roof panel starts at the eave centre, rises along -Z and tapers to
// the ridge. Shared sample rows avoid evaluating the curve for every tile.
func (p worldProps) roofPanel() []scene3d.ModelPart {
	width := p.number("width", 4, .001, 1e6)
	top := p.number("top", width, .001, 1e6)
	run := p.number("run", 2, .001, 1e6)
	rise := p.number("rise", 1, 0, 1e6)
	lift := p.number("lift", 0, 0, 1e6)
	curve := p.number("curve", 1, .1, 8)
	count := func(key string, def int) int {
		raw, ok := p.Prop(key)
		if !ok {
			return def
		}
		n, e := strconv.Atoi(raw)
		if e != nil || n < 1 || n > 1024 {
			p.bad(key, "use a whole number from 1 to 1024")
			return def
		}
		return n
	}
	rows, cols := count("courses", 8), count("tiles", 16)
	if rows*cols > 1<<18 {
		p.bad("tiles", "limit a panel to 262144 tiles")
		return nil
	}
	seed := uint64(0)
	if raw, ok := p.Prop("seed"); ok {
		var e error
		seed, e = strconv.ParseUint(raw, 10, 64)
		if e != nil {
			p.bad("seed", "use an unsigned integer")
		}
	}
	rng := rand.New(rand.NewPCG(seed, 1))
	variation := p.number("variation", 0, 0, 1)
	base := p.color("color", color.RGBA{128, 78, 57, 255})
	type batch struct {
		v []scene3d.Vertex
		f [][3]int
	}
	var groups [7]batch
	prev, next := make([]scene3d.Vertex, cols+1), make([]scene3d.Vertex, cols+1)
	for j := 0; j <= rows; j++ {
		t := float64(j) / float64(rows)
		half := (width + (top-width)*t) / 2
		h := rise * math.Pow(t, curve)
		for i := range next {
			u := float64(i) / float64(cols)
			x := 2*u - 1
			x2 := x * x
			x4 := x2 * x2
			next[i] = scene3d.Vertex{Position: scene3d.Vec{X: x * half, Y: h + lift*x4*x4*(1-t), Z: -run * t}, U: u, V: t}
		}
		if j > 0 {
			for i := range cols {
				k := 3
				if variation > 0 {
					k = rng.IntN(len(groups))
				}
				g := &groups[k]
				a := len(g.v)
				g.v = append(g.v, prev[i], prev[i+1], next[i+1], next[i])
				g.f = append(g.f, [3]int{a, a + 1, a + 2}, [3]int{a, a + 2, a + 3})
			}
		}
		prev, next = next, prev
	}
	var parts []scene3d.ModelPart
	for k, g := range groups {
		if len(g.v) == 0 {
			continue
		}
		m, err := scene3d.NewMesh(g.v, g.f)
		if err != nil {
			p.bad("width", err.Error())
			return nil
		}
		f := 1 + variation*float64(k-3)/3
		tint := func(c uint8) uint8 { return uint8(min(255., float64(c)*f+.5)) }
		parts = append(parts, scene3d.ModelPart{Mesh: m, Color: color.RGBA{tint(base.R), tint(base.G), tint(base.B), 255}})
	}
	return parts
}
