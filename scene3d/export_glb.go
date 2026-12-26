package scene3d

import (
	"fmt"
	"io"
	"math"
	"strings"

	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"
)

// ExportGLB bakes a solid-colour pose into one vertex-coloured mesh per
// assembly. Keep pivots near each assembly for editing in a DCC.
func (w *World) ExportGLB(dst io.Writer, seconds float64) error {
	if err := w.CheckLegacyMaterials("GLB export"); err != nil {
		return err
	}
	if seconds < 0 || !representable(seconds) {
		return fmt.Errorf("invalid scene time")
	}
	t := w.PoseTime(seconds)
	doc := gltf.NewDocument()
	doc.Asset.Generator = "Reel"
	metal := 0.
	doc.Materials = []*gltf.Material{{Name: "Reel vertex colours", DoubleSided: true, PBRMetallicRoughness: &gltf.PBRMetallicRoughness{MetallicFactor: &metal}}}
	groups := w.Layout
	if len(groups) == 1 && groups[0].Kind == "part" && len(groups[0].Children) > 0 {
		groups = groups[0].Children
	}
	if len(groups) == 0 {
		groups = []LayoutNode{{Label: "World", ObjectCount: len(w.Objects)}}
	}
	// Preserve joint labels inside repeat, grid and radial assemblies. Only
	// contiguous geometry with the same binding can share a baked transform.
	var parts []LayoutNode
	start := 0
	for _, g := range groups {
		if g.ObjectCount < 0 || g.ObjectCount > len(w.Objects)-start {
			return fmt.Errorf("invalid layout counts")
		}
		end := start + g.ObjectCount
		// Only generated copies obscure the bindings of their children.
		// A named assembly keeps its authored pivot and name even when its
		// constituent meshes carry their own inspection labels.
		switch g.Kind {
		case "repeat", "grid", "radial", "pattern":
		default:
			parts = append(parts, g)
			start = end
			continue
		}
		for start < end {
			label := w.Objects[start].Inspect
			next := start + 1
			for next < end && w.Objects[next].Inspect == label && !strings.HasPrefix(label, "wheel-") {
				next++
			}
			if label == "" {
				label = g.Label
			}
			parts = append(parts, LayoutNode{Label: label, ObjectCount: next - start})
			start = next
		}
	}
	start = 0
	for _, group := range parts {
		end := start + group.ObjectCount
		if end < start || end > len(w.Objects) {
			return fmt.Errorf("invalid layout counts")
		}
		nv, ni := 0, 0
		for i := start; i < end; i++ {
			m := w.Objects[i].Mesh
			nv += len(m.vertices)
			ni += 3 * len(m.faces)
		}
		pos := make([][3]float32, 0, nv)
		norm := make([][3]float32, 0, nv)
		col := make([][4]uint16, 0, nv)
		indices := make([]uint32, 0, ni)
		lo := Vec{math.Inf(1), math.Inf(1), math.Inf(1)}
		hi := lo.mul(-1)
		for _, o := range w.Objects[start:end] {
			if o.hidden(t) {
				continue
			}
			if o.BaseColorTexture != nil || o.Texture != Solid {
				return fmt.Errorf("GLB snapshot requires solid colours, see %s", group.Label)
			}
			p, b := o.pose(t, w.Gravity)
			s := o.Scale
			base := uint32(len(pos))
			rgb := [4]uint16{linear16[o.Color.R], linear16[o.Color.G], linear16[o.Color.B], 65535}
			for _, v := range o.Mesh.vertices {
				a := v.Position
				n := v.Normal
				q := p.add(b.apply(Vec{a.X * s.X, a.Y * s.Y, a.Z * s.Z}))
				n = b.apply(Vec{n.X / s.X, n.Y / s.Y, n.Z / s.Z}).unit()
				if !q.valid() {
					return fmt.Errorf("invalid GLB position")
				}
				lo = Vec{min(lo.X, q.X), min(lo.Y, q.Y), min(lo.Z, q.Z)}
				hi = Vec{max(hi.X, q.X), max(hi.Y, q.Y), max(hi.Z, q.Z)}
				pos = append(pos, [3]float32{float32(q.X), float32(q.Y), float32(q.Z)})
				norm = append(norm, [3]float32{float32(n.X), float32(n.Y), float32(n.Z)})
				col = append(col, rgb)
			}
			flip := b.x.cross(b.y).dot(b.z) < 0
			for _, f := range o.Mesh.faces {
				if flip {
					f[1], f[2] = f[2], f[1]
				}
				indices = append(indices, base+uint32(f[0]), base+uint32(f[1]), base+uint32(f[2]))
			}
		}
		start = end
		if len(pos) == 0 {
			continue
		}
		pivot := [3]float64{(lo.X + hi.X) / 2, lo.Y, (lo.Z + hi.Z) / 2}
		for i := range pos {
			for j := range 3 {
				pos[i][j] -= float32(pivot[j])
			}
		}
		attrs := gltf.PrimitiveAttributes{"POSITION": modeler.WritePosition(doc, pos), "NORMAL": modeler.WriteNormal(doc, norm), "COLOR_0": modeler.WriteColor(doc, col)}
		prim := &gltf.Primitive{Attributes: attrs, Indices: gltf.Index(modeler.WriteIndices(doc, indices)), Material: gltf.Index(0), Mode: gltf.PrimitiveTriangles}
		doc.Scenes[0].Nodes = append(doc.Scenes[0].Nodes, len(doc.Nodes))
		doc.Nodes = append(doc.Nodes, &gltf.Node{Name: group.Label, Translation: pivot, Mesh: gltf.Index(len(doc.Meshes))})
		doc.Meshes = append(doc.Meshes, &gltf.Mesh{Name: group.Label, Primitives: []*gltf.Primitive{prim}})
	}
	if start != len(w.Objects) || len(doc.Nodes) == 0 {
		return fmt.Errorf("incomplete or empty scene")
	}
	enc := gltf.NewEncoder(dst)
	enc.AsBinary = true
	return enc.Encode(doc)
}

// Normalized 16-bit linear channels preserve 8-bit sRGB even in dark tones.
// Four channels keep glTF vertex attributes aligned to 4-byte boundaries.
var linear16 = func() (lut [256]uint16) {
	for i := range lut {
		x := float64(i) / 255
		if x <= .04045 {
			x /= 12.92
		} else {
			x = math.Pow((x+.055)/1.055, 2.4)
		}
		lut[i] = uint16(math.Round(x * 65535))
	}
	return
}()
