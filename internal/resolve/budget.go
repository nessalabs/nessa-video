package resolve

import (
	"math"
	"slices"
	"sort"

	"github.com/nessalabs/nessa-video/internal/diag"
	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

// Shared parts compile before the first camera or world is resolved.
func hasBudget(nodes []*script.Node) bool {
	for _, n := range nodes {
		if n.Kind == "world" {
			if _, ok := n.Prop("triangles"); ok {
				return true
			}
		}
		if hasBudget(n.Children) {
			return true
		}
	}
	return false
}

type architectureDetail struct {
	low         *scene3d.Mesh
	first, auto bool
}

type triangleBudget struct {
	world *scene3d.World
	limit int
	pos   diag.Pos
}

type reduction struct {
	start, end, saving int
	center             scene3d.Vec
	radius             float64
}

// Keep every material of a placement together. Changing tile tessellation
// independently of shaded tiles or fascia would open seams in a roof.
func (r *resolver) reductions(w *scene3d.World) (int, []reduction) {
	var total int
	var choices []reduction
	for i := 0; i < len(w.Objects); {
		o := &w.Objects[i]
		if low := o.CoarsePrimitive(); low != nil {
			if r.architectureLOD == nil {
				r.architectureLOD = make(map[*scene3d.Mesh]architectureDetail)
			}
			r.architectureLOD[o.Mesh] = architectureDetail{low: low, first: true}
		}
		if !r.architectureLOD[o.Mesh].first {
			total += o.TriangleCount()
			i++
			continue
		}
		c := reduction{start: i}
		static := true
		for ; i < len(w.Objects); i++ {
			o := &w.Objects[i]
			d := r.architectureLOD[o.Mesh]
			if d.low == nil || i > c.start && d.first {
				break
			}
			center, radius, ok := o.StaticBounds()
			static = static && ok
			c.center, c.radius = center, max(c.radius, radius)
			total += o.TriangleCount()
			c.saving += o.TriangleCount() - d.low.TriangleCount()
		}
		c.end = i
		if static && c.saving > 0 {
			choices = append(choices, c)
		}
	}
	return total, choices
}

// All shots with the same cost, placement bounds and alternatives share a
// single decision. This also covers independently rebuilt local meshes.
func (r *resolver) applyBudgets() {
	type group struct {
		total   int
		choices []reduction
		shots   []triangleBudget
	}
	var groups []group
	for _, b := range r.budgets {
		total, choices := r.reductions(b.world)
		if total <= b.limit {
			continue
		}
		i := slices.IndexFunc(groups, func(g group) bool {
			return g.total == total && g.shots[0].limit == b.limit && slices.Equal(g.choices, choices)
		})
		if i < 0 {
			i = len(groups)
			groups = append(groups, group{total: total, choices: choices})
		}
		groups[i].shots = append(groups[i].shots, b)
	}
	for _, g := range groups {
		type ranked struct {
			reduction
			size float64
		}
		order := make([]ranked, len(g.choices))
		for i, c := range g.choices {
			order[i].reduction = c
			for _, b := range g.shots {
				order[i].size = max(order[i].size, c.screenSize(b.world))
			}
		}
		sort.SliceStable(order, func(i, j int) bool { return order[i].size < order[j].size })
		for _, c := range order {
			if g.total <= g.shots[0].limit {
				break
			}
			for _, b := range g.shots {
				for i := c.start; i < c.end; i++ {
					o := &b.world.Objects[i]
					o.Mesh = r.architectureLOD[o.Mesh].low
				}
			}
			g.total -= c.saving
		}
		for _, b := range g.shots {
			if g.total > b.limit {
				r.diags.Warnf(b.pos, "reduce repeats, remove detail=high or raise triangles to the minimum", "world triangles=%d cannot be met; minimum is %d triangles after simplification", b.limit, g.total)
			}
		}
	}
}

// Use the closest approach over each linear eye segment, including interior
// points. For an orbit, bound each sweep by a cylinder enclosing both keys.
func (c reduction) screenSize(w *scene3d.World) float64 {
	eye, target := w.Camera.Eye, w.Camera.Target
	distance := math.Inf(1)
	for i := 0; i <= len(w.CameraKeys); i++ {
		next, focus := eye, target
		if i < len(w.CameraKeys) {
			next, focus = w.CameraKeys[i].Eye, w.CameraKeys[i].Target
		}
		x, y, z := c.center.X-eye.X, c.center.Y-eye.Y, c.center.Z-eye.Z
		dx, dy, dz := next.X-eye.X, next.Y-eye.Y, next.Z-eye.Z
		if w.Camera.Orbit != 0 {
			rad := max(math.Hypot(eye.X-target.X, eye.Z-target.Z), math.Hypot(next.X-focus.X, next.Z-focus.Z))
			gap := func(p, a, b float64) float64 {
				return max(0., min(a, b)-p, p-max(a, b))
			}
			x = gap(c.center.X, target.X, focus.X)
			y = gap(c.center.Y, eye.Y, next.Y)
			z = gap(c.center.Z, target.Z, focus.Z)
			horizontal := max(0., math.Hypot(x, z)-rad)
			if eye == next && target == focus {
				horizontal = math.Abs(math.Hypot(x, z) - rad)
			}
			distance = min(distance, math.Hypot(horizontal, y))
		} else {
			if d := dx*dx + dy*dy + dz*dz; d > 0 {
				u := max(0., min(1., (x*dx+y*dy+z*dz)/d))
				x, y, z = x-u*dx, y-u*dy, z-u*dz
			}
			distance = min(distance, math.Sqrt(x*x+y*y+z*z))
		}
		eye, target = next, focus
	}
	return c.radius / (max(1e-9, distance) * math.Tan(w.Camera.FOV*math.Pi/360))
}
