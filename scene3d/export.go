package scene3d

import (
	"encoding/json"
	"fmt"
	"io"
)

// ExportInstances writes one static, opaque vertex-normal snapshot with RGB tints.
func (w *World) ExportInstances(dst io.Writer, seconds float64) error {
	if err := w.CheckLegacyMaterials("instance export"); err != nil {
		return err
	}
	if seconds < 0 || !representable(seconds) {
		return fmt.Errorf("invalid scene time")
	}
	t := w.PoseTime(seconds)
	type shape struct {
		P, N   []float64
		I      [][3]int
		T      [][15]float64
		Labels []string
		IDs    []int
	}
	all := map[*Mesh]*shape{}
	list := []*shape{}
	for i := range w.Objects {
		o := &w.Objects[i]
		m := o.Mesh
		if o.hidden(t) {
			continue
		}
		g := all[m]
		if g == nil {
			g = &shape{I: m.faces}
			all[m] = g
			list = append(list, g)
			for _, a := range m.vertices {
				p, n := a.Position, a.Normal
				g.P = append(g.P, p.X, p.Y, p.Z)
				g.N = append(g.N, n.X, n.Y, n.Z)
			}
		}
		p, b := o.pose(t, w.Gravity)
		x, y, z := b.x.mul(o.Scale.X), b.y.mul(o.Scale.Y), b.z.mul(o.Scale.Z)
		g.IDs = append(g.IDs, i)
		g.Labels = append(g.Labels, o.Inspect)
		g.T = append(g.T, [15]float64{x.X, x.Y, x.Z, y.X, y.Y, y.Z, z.X, z.Y, z.Z, p.X, p.Y, p.Z, float64(o.Color.R), float64(o.Color.G), float64(o.Color.B)})
	}
	return json.NewEncoder(dst).Encode(list)
}
