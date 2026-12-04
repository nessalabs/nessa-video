// Elliptical lofts join cross-sections along the local Z axis.
package scene3d

import (
	"fmt"
	"image/color"
	"math"
	"slices"
)

// LoftSection describes an axis-aligned ellipse in the XY plane at Z.
type LoftSection struct {
	Z, RadiusX, RadiusY float64
}

// SurfacePaint colors a band in local metres or degrees around the shape's axis.
// Later bands take precedence where ranges overlap.
type SurfacePaint struct {
	Axis     string
	From, To float64
	Color    color.RGBA
}

// LoftPaint supports angle and z ranges on a loft.
type LoftPaint = SurfacePaint

// NewLoft constructs a closed mesh with smooth sides, flat caps and one draw
// part per visible color. Extra rings and meridians put paint edges at the
// authored coordinates even when they fall between samples.
func NewLoft(sections []LoftSection, sides int, base color.RGBA, paints []LoftPaint) ([]ModelPart, error) {
	const maxCells = 1 << 18 // Four 64-byte vertices per quad before slice growth.
	if len(sections) < 2 || sides < 3 || sides > 1024 {
		return nil, fmt.Errorf("a loft needs at least two sections and 3–1024 sides")
	}
	if sides > maxCells/(len(sections)-1) {
		return nil, fmt.Errorf("loft surface exceeds %d quads", maxCells)
	}
	zs := make([]float64, len(sections))
	for i, s := range sections {
		if !representable(s.Z) || !representable(s.RadiusX) || !representable(s.RadiusY) || s.RadiusX <= 0 || s.RadiusY <= 0 {
			return nil, fmt.Errorf("section %d needs a finite Z and two positive radii", i+1)
		}
		if i > 0 && s.Z <= zs[i-1] {
			return nil, fmt.Errorf("section %d must follow the previous section in increasing Z", i+1)
		}
		zs[i] = s.Z
	}
	firstZ, lastZ := zs[0], zs[len(zs)-1]
	angles := make([]float64, sides+1)
	for i := range angles {
		angles[i] = 360 * float64(i) / float64(sides)
	}
	for i, p := range paints {
		if !representable(p.From) || !representable(p.To) || p.From >= p.To {
			return nil, fmt.Errorf("paint %d needs an increasing finite range", i+1)
		}
		switch p.Axis {
		case "angle":
			if p.From < 0 || p.To > 360 {
				return nil, fmt.Errorf("paint %d angle must lie between 0 and 360 degrees", i+1)
			}
			angles = append(angles, p.From, p.To)
		case "z":
			zs = append(zs, max(firstZ, min(lastZ, p.From)), max(firstZ, min(lastZ, p.To)))
		default:
			return nil, fmt.Errorf("paint %d needs an angle or z range", i+1)
		}
	}
	slices.Sort(angles)
	slices.Sort(zs)
	angles, zs = slices.Compact(angles), slices.Compact(zs)
	if len(angles)-1 > maxCells/(len(zs)-1) {
		return nil, fmt.Errorf("painted loft surface exceeds %d quads", maxCells)
	}

	// A painted ring inside a section span interpolates the original stations'
	// slopes. The extra ring does not introduce a crease in the shading.
	slopes := make([]LoftSection, len(sections))
	for i := range sections {
		a, b := sections[max(0, i-1)], sections[min(len(sections)-1, i+1)]
		slopes[i] = LoftSection{RadiusX: (b.RadiusX - a.RadiusX) / (b.Z - a.Z), RadiusY: (b.RadiusY - a.RadiusY) / (b.Z - a.Z)}
	}
	angularPaint := paintBands(angles, "angle", paints)
	axialPaint := paintBands(zs, "z", paints)
	rims := &meshRims{sections: make([]rimSection, len(sections)), angles: angles}
	for i, s := range sections {
		rims.sections[i] = rimSection{s.Z, s.RadiusX, s.RadiusY}
	}
	materials := map[color.RGBA]*Mesh{}
	var parts []ModelPart
	meshFor := func(c color.RGBA) *Mesh {
		if m := materials[c]; m != nil {
			return m
		}
		m := &Mesh{rims: rims}
		materials[c] = m
		parts = append(parts, ModelPart{Mesh: m, Color: c})
		return m
	}
	lower, upper := make([]Vertex, len(angles)), make([]Vertex, len(angles))
	span := 0
	for j, z := range zs {
		for z > sections[span+1].Z {
			span++
		}
		a, b := sections[span], sections[span+1]
		t := (z - a.Z) / (b.Z - a.Z)
		lerp := func(x, y float64) float64 { return (1-t)*x + t*y }
		rx, ry := lerp(a.RadiusX, b.RadiusX), lerp(a.RadiusY, b.RadiusY)
		dx := lerp(slopes[span].RadiusX, slopes[span+1].RadiusX)
		dy := lerp(slopes[span].RadiusY, slopes[span+1].RadiusY)
		for i, angle := range angles {
			s, c := math.Sincos(math.Mod(angle, 360) * radians)
			normal := Vec{ry * c, rx * s, -(ry*c*c*dx + rx*s*s*dy)}.unit()
			upper[i] = Vertex{Vec{rx * c, ry * s, z}, normal, angle / 360, (z - firstZ) / (lastZ - firstZ)}
		}
		if j == 0 || j == len(zs)-1 {
			loftCap(meshFor(base), upper[:len(upper)-1], j == 0, rx, ry)
		}
		if j > 0 {
			for i, paintID := range angularPaint {
				tint := base
				if id := max(paintID, axialPaint[j-1]); id != 0 {
					tint = paints[id-1].Color
				}
				m := meshFor(tint)
				k := len(m.vertices)
				m.vertices = append(m.vertices, lower[i], lower[i+1], upper[i+1], upper[i])
				m.tri(k, k+1, k+2)
				m.tri(k, k+2, k+3)
			}
		}
		upper, lower = lower, upper
	}
	return parts, nil
}

// Sweep each axis independently. Record the last applicable paint by index so
// crossing bands can choose the later color without scanning paints per face.
func paintBands(cuts []float64, axis string, paints []SurfacePaint) []int {
	ids := make([]int, len(cuts)-1)
	// Visiting in reverse lets us skip intervals already assigned a later paint.
	next := make([]int, len(cuts))
	for i := range next {
		next[i] = i
	}
	unpainted := func(i int) int {
		for next[i] != i {
			next[i] = next[next[i]]
			i = next[i]
		}
		return i
	}
	for i := len(paints) - 1; i >= 0; i-- {
		p := paints[i]
		if p.Axis != axis {
			continue
		}
		start, _ := slices.BinarySearch(cuts, p.From)
		end, _ := slices.BinarySearch(cuts, p.To)
		start, end = min(start, len(ids)), min(end, len(ids))
		for k := unpainted(start); k < end; k = next[k] {
			ids[k] = i + 1
			next[k] = unpainted(k + 1)
		}
	}
	return ids
}

func loftCap(m *Mesh, ring []Vertex, lower bool, rx, ry float64) {
	normal := Vec{Z: 1}
	if lower {
		normal.Z = -1
	}
	base := len(m.vertices)
	for _, v := range ring {
		v.Normal = normal
		v.U, v.V = .5+.5*v.Position.X/rx, .5+.5*v.Position.Y/ry
		m.vertices = append(m.vertices, v)
	}
	for i := 2; i < len(ring); i++ {
		a, b := base+i-1, base+i
		if lower {
			a, b = b, a
		}
		m.tri(base, a, b)
	}
}
