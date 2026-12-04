package scene3d

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"sort"
)

// Unpainted returns the authored topology for stable vertex, edge and face landmarks.
func (m *Mesh) Unpainted() *Mesh {
	if m.original != nil {
		return m.original
	}
	return m
}

// PaintHeight cuts existing triangles at local Y intervals without moving their
// surfaces. Later paints win and a horizontal face uses the tint at its height.
// Position, UV and smooth-normal attributes are interpolated on the original edges.
func (m *Mesh) PaintHeight(base color.RGBA, paints []SurfacePaint) ([]ModelPart, error) {
	if m == nil || len(m.faces) == 0 {
		return nil, fmt.Errorf("height paint needs a triangulated surface")
	}
	one := func(c color.RGBA) []ModelPart { return []ModelPart{{Mesh: m, Color: c}} }
	if len(paints) == 0 {
		return one(base), nil
	}
	cuts := []float64{math.Inf(-1), math.Inf(1)}
	for i, p := range paints {
		if p.Axis != "y" || !representable(p.From) || !representable(p.To) || p.From >= p.To {
			return nil, fmt.Errorf("paint %d needs an increasing finite y range", i+1)
		}
		cuts = append(cuts, p.From, p.To)
	}
	slices.Sort(cuts)
	cuts = slices.Compact(cuts)
	ids := paintBands(cuts, "y", paints)
	colors := make([]color.RGBA, 0, len(ids))
	// Only cut the mesh where the resulting tint changes.
	edges := cuts[:0]
	for i, id := range ids {
		c := base
		if id > 0 {
			c = paints[id-1].Color
		}
		if len(colors) == 0 || c != colors[len(colors)-1] {
			edges = append(edges, cuts[i])
			colors = append(colors, c)
		}
	}
	edges = append(edges, math.Inf(1))
	stripAt := func(y float64) int {
		return sort.Search(len(colors), func(i int) bool { return y < edges[i+1] })
	}
	low, high := math.Inf(1), math.Inf(-1)
	for _, v := range m.vertices {
		low, high = min(low, v.Position.Y), max(high, v.Position.Y)
	}
	if first, last := stripAt(low), stripAt(high); first == last {
		return one(colors[first]), nil
	}
	type batch struct {
		mesh    *Mesh
		indices map[Vertex]int
	}
	byColor := make(map[color.RGBA]batch)
	var parts []ModelPart
	vertices, triangles := 0, 0
	for _, f := range m.faces {
		tri := [3]Vertex{m.vertices[f[0]], m.vertices[f[1]], m.vertices[f[2]]}
		lo := min(tri[0].Position.Y, tri[1].Position.Y, tri[2].Position.Y)
		hi := max(tri[0].Position.Y, tri[1].Position.Y, tri[2].Position.Y)
		for i := stripAt(lo); i < len(colors) && (edges[i] < hi || hi == lo && edges[i] <= hi); i++ {
			var a, b [6]Vertex
			poly := tri[:]
			if lo < edges[i] {
				poly = clipHeight(poly, edges[i], true, a[:0])
			}
			if hi > edges[i+1] {
				poly = clipHeight(poly, edges[i+1], false, b[:0])
			}
			triangles += len(poly) - 2
			if triangles > 2<<20 {
				return nil, fmt.Errorf("painted surface exceeds 2097152 triangles")
			}
			c := colors[i]
			part, exists := byColor[c]
			if !exists {
				part = batch{&Mesh{original: m.Unpainted()}, make(map[Vertex]int)}
				parts = append(parts, ModelPart{Mesh: part.mesh, Color: c})
				byColor[c] = part
			}
			var indices [6]int
			for j, v := range poly {
				k, found := part.indices[v]
				if !found {
					if vertices >= 1<<20 {
						return nil, fmt.Errorf("painted surface exceeds 1048576 vertices")
					}
					vertices++
					k = len(part.mesh.vertices)
					part.indices[v] = k
					part.mesh.vertices = append(part.mesh.vertices, v)
				}
				indices[j] = k
			}
			for j := 2; j < len(poly); j++ {
				part.mesh.tri(indices[0], indices[j-1], indices[j])
			}
		}
	}
	return parts, nil
}

func clipHeight(poly []Vertex, y float64, above bool, dst []Vertex) []Vertex {
	prev := poly[len(poly)-1]
	for _, v := range poly {
		lo, hi := prev, v
		if lo.Position.Y > hi.Position.Y {
			lo, hi = hi, lo
		}
		// Canonical endpoint order gives adjacent triangles identical cut vertices.
		if lo.Position.Y < y && y < hi.Position.Y {
			t := (y - lo.Position.Y) / (hi.Position.Y - lo.Position.Y)
			at := lo.Position.add(hi.Position.sub(lo.Position).mul(t))
			at.Y = y
			dst = append(dst, Vertex{at, lo.Normal.add(hi.Normal.sub(lo.Normal).mul(t)), lo.U + t*(hi.U-lo.U), lo.V + t*(hi.V-lo.V)})
		}
		if (v.Position.Y > y) == above || v.Position.Y == y {
			dst = append(dst, v)
		}
		prev = v
	}
	return dst
}
