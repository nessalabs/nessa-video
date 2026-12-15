package resolve

import (
	"math/rand/v2"
	"strconv"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

// grid is a linear array when rows is omitted. Offsets are in the parent's axes.
func (p *worldParts) grid(ch *script.Node, scope map[string]*script.Node) partGeometry {
	q := worldProps{ch, p.r}
	q.keys("cols rows at step row stagger seed variation")
	q.uniqueProps()
	count := func(key string) int {
		raw, ok := q.Prop(key)
		if !ok {
			return 1
		}
		n, e := strconv.Atoi(raw)
		if e != nil || n < 1 || n > instanceExpansionBudget {
			q.bad(key, "use a positive integer within the expansion budget")
			return 1
		}
		return n
	}
	cols, rows := count("cols"), count("rows")
	if len(ch.Children) == 0 || cols > instanceExpansionBudget/rows {
		p.r.diags.Errorf(ch.Pos, "indent geometry and reduce the number of copies", "empty or oversized grid")
		return partGeometry{}
	}
	at := q.vec("at", scene3d.Vec{})
	step := q.vec("step", scene3d.Vec{X: 1})
	row := q.vec("row", scene3d.Vec{Z: 1})
	stagger := q.vec("stagger", scene3d.Vec{})
	var seed uint64
	if raw, ok := q.Prop("seed"); ok {
		var err error
		seed, err = strconv.ParseUint(raw, 10, 64)
		if err != nil {
			q.bad("seed", "use an unsigned integer")
		}
	}
	rng := rand.New(rand.NewPCG(seed, 1))
	variation := q.number("variation", 0, 0, 1)
	body := p.children(ch, scope, nil)
	if !p.reserve(ch, rows*cols, len(body.objects)) {
		return partGeometry{}
	}
	g := partGeometry{objects: make([]scene3d.Object, 0, rows*cols*len(body.objects))}
	for j := range rows {
		for i := range cols {
			offset := func(a, b, c, d float64) float64 { return a + float64(i)*b + float64(j)*c + float64(j%2)*d }
			pos := scene3d.Vec{X: offset(at.X, step.X, row.X, stagger.X), Y: offset(at.Y, step.Y, row.Y, stagger.Y), Z: offset(at.Z, step.Z, row.Z, stagger.Z)}
			frame, err := scene3d.NewPlacement(pos, scene3d.Vec{}, 1, "")
			if err != nil {
				q.bad("step", "grid positions must be finite")
				return partGeometry{}
			}
			start := len(g.objects)
			g.objects = p.appendPlaced(g.objects, body.objects, frame, ch)
			if g.objects == nil {
				return partGeometry{}
			}
			if variation > 0 {
				f := 1 + variation*(2*rng.Float64()-1)
				tint := func(v uint8) uint8 { return uint8(min(255., float64(v)*f+.5)) }
				for k := start; k < len(g.objects); k++ {
					c := &g.objects[k].Color
					c.R, c.G, c.B = tint(c.R), tint(c.G), tint(c.B)
				}
			}
			g.children = append(g.children, body.children...)
		}
	}
	return g
}
