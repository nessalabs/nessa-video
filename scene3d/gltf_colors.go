package scene3d

import (
	"fmt"
	"github.com/qmuntal/gltf/modeler"
	"image/color"
	"math"
)

// Preserve the per-face palettes produced by ExportGLB without inflating
// every vertex in the renderer. One compact indexed mesh per used colour.
// Gradients are represented by their linear-light triangle average.
func (l *gltfLoader) palette(part ModelPart, attr int, count int, original []face) ([]ModelPart, error) {
	a, err := l.accessor(attr)
	if err != nil {
		return nil, err
	}
	if a.Count != count {
		return nil, fmt.Errorf("COLOR_0 and POSITION counts differ")
	}
	cols, err := modeler.ReadColor64(l.doc, a, nil)
	if err != nil {
		return nil, err
	}
	type chunk struct {
		m    Mesh
		tint color.RGBA
	}
	var groups []chunk
	ids := make(map[[3]uint32]int)
	convert := func(sum uint32, factor uint8) uint8 {
		v := float64(sum) * float64(linear16[factor]) / (3 * 65535 * 65535)
		if v <= .0031308 {
			v *= 12.92
		} else {
			v = 1.055*math.Pow(v, 1/2.4) - .055
		}
		return uint8(math.Round(255 * v))
	}
	// A vertex normally belongs to just one palette entry. Duplicate it
	// at colour boundaries without allocating a map per colour.
	type slot struct{ group, index int }
	remap := make([]slot, len(part.Mesh.vertices))
	for i, f := range original {
		var key [3]uint32
		for k := range key {
			key[k] = uint32(cols[f[0]][k]) + uint32(cols[f[1]][k]) + uint32(cols[f[2]][k])
		}
		id, ok := ids[key]
		if !ok {
			if len(groups) >= 4096 {
				return nil, fmt.Errorf("more than 4096 face colours in one primitive, bake gradients to a texture")
			}
			id = len(groups)
			ids[key] = id
			c := part.Color
			groups = append(groups, chunk{tint: color.RGBA{convert(key[0], c.R), convert(key[1], c.G), convert(key[2], c.B), 255}})
		}
		m := &groups[id].m
		nf := part.Mesh.faces[i]
		for k, j := range nf {
			if remap[j].group != id+1 {
				remap[j] = slot{id + 1, len(m.vertices)}
				m.vertices = append(m.vertices, part.Mesh.vertices[j])
			}
			nf[k] = remap[j].index
		}
		m.faces = append(m.faces, nf)
	}
	result := make([]ModelPart, len(groups))
	for i := range groups {
		g := &groups[i]
		g.m.measureRadius()
		result[i] = part
		result[i].Color = g.tint
		result[i].Mesh = &g.m
	}
	return result, nil
}
