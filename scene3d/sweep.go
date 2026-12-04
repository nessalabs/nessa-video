package scene3d

import (
	"fmt"
	"math"
)

// Sweep carries a solid cross-section along the same parallel-transport frames
// as the path's followers. up selects the profile's initial +Y direction.
// The zero vector uses world +Y, or +Z when the path starts vertically.
func (p *Path) Sweep(outer []Point2, holes [][]Point2, up Vec) (*Mesh, error) {
	if p == nil || len(p.stations) < 2 {
		return nil, fmt.Errorf("a sweep needs a path")
	}
	start := p.stations[0]
	tangent := start.front.cross(start.side)
	if up == (Vec{}) {
		up = Vec{Y: 1}
		if math.Abs(tangent.Y) > .9999 {
			up = Vec{Z: 1}
		}
	}
	if !up.valid() {
		return nil, fmt.Errorf("up must be finite")
	}
	axis := up.unit().cross(tangent)
	if axis.dot(axis) < 1.e-12 {
		return nil, fmt.Errorf("up is parallel to the starting path tangent")
	}
	profile, err := prepareOutline(outer, holes)
	if err != nil {
		return nil, err
	}
	if len(p.stations) > (1<<20)/(2*len(profile.points))-1 {
		return nil, fmt.Errorf("sweep exceeds 1048576 sampled vertices")
	}
	axis = axis.unit()
	c, s := axis.dot(start.front), axis.dot(start.side)
	stations := make([]pathStation, len(p.stations))
	for i, v := range p.stations {
		stations[i] = pathStation{center: v.center, distance: v.distance,
			front: v.front.mul(c).add(v.side.mul(s)), side: v.side.mul(c).sub(v.front.mul(s))}
	}
	m, err := profile.solid(stations)
	if err != nil {
		return nil, err
	}
	for i := 0; i < len(stations); i += pathSubdivisions {
		m.sections.knots = append(m.sections.knots, stations[i])
	}
	return m, nil
}

func (s pathStation) profilePoint(p Point2) Vec {
	return s.center.add(s.front.mul(p.X)).add(s.side.mul(p.Y))
}

// solid emits one wall per edge, so nearby stations share a normal along the
// curve and corners retain a crease. UVs measure metres along each ring and path.
func (p *planarOutline) solid(stations []pathStation) (*Mesh, error) {
	m := &Mesh{sections: &solidSections{outer: p.rings[0][0]}}
	last := len(stations) - 1
	for _, row := range []int{last, 0} {
		s := stations[row]
		normal := s.front.cross(s.side)
		if row == 0 {
			normal = normal.mul(-1)
		}
		for _, v := range p.points {
			m.vertices = append(m.vertices, Vertex{s.profilePoint(v), normal, v.X, v.Y})
		}
	}
	n := len(p.points)
	for _, f := range p.faces {
		m.tri(f[0], f[1], f[2])
		m.tri(n+f[2], n+f[1], n+f[0])
	}
	for _, ring := range p.rings {
		distance := 0.
		for i, a := range ring {
			b := ring[(i+1)%len(ring)]
			dx, dy := b.X-a.X, b.Y-a.Y
			next := distance + math.Hypot(dx, dy)
			for row, s := range stations {
				k := len(m.vertices)
				normal := s.front.mul(dy).sub(s.side.mul(dx)).unit()
				left, right := s.profilePoint(a), s.profilePoint(b)
				if !left.valid() || !right.valid() {
					return nil, fmt.Errorf("profile exceeds renderable coordinates at station %d", row+1)
				}
				m.vertices = append(m.vertices, Vertex{left, normal, distance, s.distance}, Vertex{right, normal, next, s.distance})
				if row > 0 {
					m.tri(k-2, k-1, k+1)
					m.tri(k-2, k+1, k)
				}
			}
			distance = next
		}
	}
	return m, nil
}
