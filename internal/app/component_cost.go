package app

import (
	"fmt"
	"image"
	"slices"
	"time"

	"github.com/nessalabs/nessa-video/internal/render"
	"github.com/nessalabs/nessa-video/scene3d"
)

// GeometryCost partitions draw objects at the deepest authored level. A repeated
// placement contributes triangles each time, even when it shares a mesh.
type GeometryCost struct {
	Triangles       int             `json:"triangles"`
	UniqueTriangles int             `json:"unique_mesh_triangles"`
	Objects         int             `json:"objects"`
	Components      []ComponentCost `json:"components"`
	FrameMS         float64         `json:"frame_ms,omitempty"`
}
type ComponentCost struct {
	Line       int     `json:"line"`
	Name       string  `json:"name"`
	Objects    int     `json:"objects"`
	Triangles  int     `json:"triangles"`
	IsolatedMS float64 `json:"isolated_ms,omitempty"`
	indices    []int
}

func geometryCost(w *scene3d.World, profile bool) GeometryCost {
	c := GeometryCost{Objects: len(w.Objects)}
	type location struct {
		line int
		name string
	}
	rows := map[location]int{}
	meshes := map[*scene3d.Mesh]bool{}
	add := func(i int, name string, line int) {
		o := &w.Objects[i]
		if line == 0 {
			line = o.SourceLine
		}
		key := location{line, name}
		k, ok := rows[key]
		if !ok {
			k = len(c.Components)
			rows[key] = k
			c.Components = append(c.Components, ComponentCost{Name: name, Line: line})
		}
		r := &c.Components[k]
		n := o.TriangleCount()
		c.Triangles += n
		if !meshes[o.Mesh] {
			c.UniqueTriangles += n
			meshes[o.Mesh] = true
		}
		r.Objects++
		r.Triangles += n
		if profile {
			r.indices = append(r.indices, i)
		}
	}
	i := 0
	var visit func([]scene3d.LayoutNode, int)
	visit = func(nodes []scene3d.LayoutNode, end int) {
		for _, n := range nodes {
			limit := min(i+n.ObjectCount, end)
			if len(n.Children) > 0 {
				visit(n.Children, limit)
			}
			for i < limit {
				add(i, n.Name, n.SourceLine)
				i++
			}
		}
	}
	visit(w.Layout, len(w.Objects))
	for i < len(w.Objects) {
		add(i, "mesh", 0)
		i++
	}
	slices.SortStableFunc(c.Components, func(a, b ComponentCost) int { return b.Triangles - a.Triangles })
	return c
}

// Profile isolated draws rather than attributing screen-space effects to a
// mesh. The samples include frame overhead and must not be added together.
func (c *GeometryCost) profile(r render.Rasterizer, l *render.List) error {
	dst := image.NewRGBA(image.Rect(0, 0, l.W, l.H))
	run := func(w *scene3d.World) (float64, error) {
		frame := *l
		frame.World = w
		var samples [3]time.Duration
		for i := -1; i < len(samples); i++ {
			start := time.Now()
			if err := r.Rasterize(&frame, dst); err != nil {
				return 0, err
			}
			if i >= 0 {
				samples[i] = time.Since(start)
			}
		}
		slices.Sort(samples[:])
		return float64(samples[1]) / 1e6, nil
	}
	var err error
	if c.FrameMS, err = run(l.World); err != nil {
		return err
	}
	for i := range c.Components {
		row := &c.Components[i]
		if i < 5 {
			w := *l.World
			w.Layout = nil
			w.Objects = make([]scene3d.Object, 0, len(row.indices))
			for _, j := range row.indices {
				w.Objects = append(w.Objects, l.World.Objects[j])
			}
			if row.IsolatedMS, err = run(&w); err != nil {
				return fmt.Errorf("profile %s: %w", row.Name, err)
			}
		}
		row.indices = nil
	}
	return nil
}
