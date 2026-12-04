package scene3d

import (
	"fmt"
	"slices"

	poly2tri "github.com/ByteArena/poly2tri-go"
)

// Point2 is a coordinate in a shape's local cross-section, in metres.
type Point2 struct{ X, Y float64 }

type planarOutline struct {
	rings  [][]Point2 // outer ring counterclockwise, holes clockwise
	points []Point2   // rings concatenated in the same order
	faces  []face     // triangulated cap, facing local +Z
}

func turn2(a, b, c Point2) float64 {
	return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
}

func ringArea2(ring []Point2) float64 {
	var a float64
	for i := 1; i < len(ring)-1; i++ {
		a += turn2(ring[0], ring[i], ring[i+1])
	}
	return a
}

func crossing2(a, b, c, d Point2) (Point2, bool) {
	if max(a.X, b.X) < min(c.X, d.X) || max(c.X, d.X) < min(a.X, b.X) ||
		max(a.Y, b.Y) < min(c.Y, d.Y) || max(c.Y, d.Y) < min(a.Y, b.Y) {
		return Point2{}, false
	}
	u, v := turn2(a, b, c), turn2(a, b, d)
	p, q := turn2(c, d, a), turn2(c, d, b)
	if u*v > 0 || p*q > 0 {
		return Point2{}, false
	}
	if p == 0 && q == 0 {
		// For overlapping collinear segments any shared endpoint is a witness.
		within := func(a, b, p Point2) bool {
			return min(a.X, b.X) <= p.X && p.X <= max(a.X, b.X) && min(a.Y, b.Y) <= p.Y && p.Y <= max(a.Y, b.Y)
		}
		if within(c, d, a) {
			return a, true
		}
		if within(c, d, b) {
			return b, true
		}
		if within(a, b, c) {
			return c, true
		}
		return d, true
	}
	t := p / (p - q)
	return Point2{X: a.X + t*(b.X-a.X), Y: a.Y + t*(b.Y-a.Y)}, true
}

// Crossing tests run first, so this ray never starts on an edge.
func insideRing2(p Point2, ring []Point2) bool {
	inside := false
	for i, a := range ring {
		b := ring[(i+1)%len(ring)]
		if (a.Y > p.Y) != (b.Y > p.Y) && p.X < a.X+(p.Y-a.Y)*(b.X-a.X)/(b.Y-a.Y) {
			inside = !inside
		}
	}
	return inside
}

func ringName(i int) string {
	if i == 0 {
		return "outline"
	}
	return fmt.Sprintf("hole %d", i)
}

func prepareOutline(outer []Point2, holes [][]Point2) (*planarOutline, error) {
	p := &planarOutline{}
	rings := append([][]Point2{outer}, holes...)
	for i, ring := range rings {
		if len(ring) > 1 && ring[0] == ring[len(ring)-1] {
			ring = ring[:len(ring)-1]
		}
		rings[i] = ring // keep authored edge order for diagnostics, before normalizing winding
		if len(ring) < 3 {
			return nil, fmt.Errorf("%s needs at least three points", ringName(i))
		}
		// Bound the pairwise segment checks and triangulator recursion for agent-authored input.
		if len(ring) > 4096-len(p.points) {
			return nil, fmt.Errorf("outline and holes exceed 4096 points")
		}
		for j, v := range ring {
			if !representable(v.X) || !representable(v.Y) {
				return nil, fmt.Errorf("%s point %d needs finite coordinates", ringName(i), j+1)
			}
			last, next := ring[(j+len(ring)-1)%len(ring)], ring[(j+1)%len(ring)]
			if v == next || (turn2(last, v, next) == 0 && (last.X-v.X)*(next.X-v.X)+(last.Y-v.Y)*(next.Y-v.Y) > 0) {
				return nil, fmt.Errorf("%s doubles back at point %d", ringName(i), j+1)
			}
			for k := j + 2; k < len(ring); k++ {
				if k == len(ring)-1 && j == 0 {
					continue // adjacent closing edge
				}
				if hit, ok := crossing2(v, next, ring[k], ring[(k+1)%len(ring)]); ok {
					return nil, fmt.Errorf("%s crosses or touches itself at edges %d and %d, local XY (%.8g, %.8g)", ringName(i), j+1, k+1, hit.X, hit.Y)
				}
			}
			for h, other := range rings[:i] {
				for k, a := range other {
					if hit, ok := crossing2(v, next, a, other[(k+1)%len(other)]); ok {
						return nil, fmt.Errorf("%s crosses or touches %s: %s edge %d meets %s edge %d at local XY (%.8g, %.8g)", ringName(i), ringName(h), ringName(i), j+1, ringName(h), k+1, hit.X, hit.Y)
					}
				}
			}
		}
		for h, other := range p.rings {
			inside := insideRing2(ring[0], other)
			if h == 0 && !inside {
				return nil, fmt.Errorf("%s must lie inside the outline", ringName(i))
			}
			if h > 0 && (inside || insideRing2(other[0], ring)) {
				return nil, fmt.Errorf("%s and %s are nested", ringName(i), ringName(h))
			}
		}
		area := ringArea2(ring)
		if area == 0 {
			return nil, fmt.Errorf("%s has zero area", ringName(i))
		}
		ring = slices.Clone(ring)
		if (area > 0) != (i == 0) {
			slices.Reverse(ring)
		}
		p.points = append(p.points, ring...)
		p.rings = append(p.rings, ring)
	}
	faces, err := triangulateOutline(p)
	if err != nil {
		return nil, err
	}
	p.faces = faces
	return p, nil
}

func triangulateOutline(p *planarOutline) (faces []face, err error) {
	// poly2tri reports numerical degeneracies by panic. A poorly conditioned
	// sketch should produce a diagnostic at the source instead of exiting the CLI.
	defer func() {
		if cause := recover(); cause != nil {
			faces, err = nil, fmt.Errorf("could not triangulate outline: %v", cause)
		}
	}()
	lo, hi := p.points[0], p.points[0]
	for _, q := range p.rings[0] {
		lo.X, lo.Y = min(lo.X, q.X), min(lo.Y, q.Y)
		hi.X, hi.Y = max(hi.X, q.X), max(hi.Y, q.Y)
	}
	// The triangulator uses absolute tolerances. Normalize before it sees a
	// sketch so the same shape works in micrometres or metres.
	extent := max(hi.X-lo.X, hi.Y-lo.Y)
	ids := make(map[*poly2tri.Point]int, len(p.points))
	var ctx *poly2tri.SweepContext
	for i, ring := range p.rings {
		xy := make([]*poly2tri.Point, len(ring))
		for j, q := range ring {
			xy[j] = poly2tri.NewPoint((q.X-lo.X)/extent, (q.Y-lo.Y)/extent)
			ids[xy[j]] = len(ids)
		}
		if i == 0 {
			ctx = poly2tri.NewSweepContext(xy, false)
		} else {
			ctx.AddHole(xy)
		}
	}
	tris := ctx.Triangulate().GetTriangles()
	if len(tris) != len(p.points)+2*(len(p.rings)-1)-2 {
		return nil, fmt.Errorf("outline triangulation produced an incomplete cap")
	}
	for _, t := range tris {
		var f face
		for i := range f {
			id, ok := ids[t.GetPoint(i)]
			if !ok {
				return nil, fmt.Errorf("outline triangulation returned a point outside the contour")
			}
			f[i] = id
		}
		turn := turn2(p.points[f[0]], p.points[f[1]], p.points[f[2]])
		if turn == 0 {
			return nil, fmt.Errorf("outline triangulation returned a zero-area face")
		}
		if turn < 0 {
			f[1], f[2] = f[2], f[1]
		}
		faces = append(faces, f)
	}
	return faces, nil
}

// Extrude turns an XY outline and disjoint through-holes into a closed solid
// centered at local Z=0. Input winding is optional.
func Extrude(outer []Point2, holes [][]Point2, depth float64) (*Mesh, error) {
	if !representable(depth/2) || depth <= 0 || float32(depth/2) == 0 {
		return nil, fmt.Errorf("extrusion depth must be finite and positive")
	}
	p, err := prepareOutline(outer, holes)
	if err != nil {
		return nil, err
	}
	h := depth / 2
	stations := []pathStation{
		{center: Vec{Z: -h}, front: Vec{X: 1}, side: Vec{Y: 1}},
		{center: Vec{Z: h}, front: Vec{X: 1}, side: Vec{Y: 1}, distance: depth},
	}
	m, err := p.solid(stations)
	if err != nil {
		return nil, err
	}
	m.sections.knots = stations
	m.sections.extrusion = true
	return m, nil
}
