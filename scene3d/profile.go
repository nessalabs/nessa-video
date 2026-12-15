package scene3d

import (
	"fmt"
	"math"
	"slices"
)

// TriangleCount returns the number of indexed triangles in this mesh.
func (m *Mesh) TriangleCount() int { return len(m.faces) }

// ProfileSection is a simple polygon in the XY plane at Z. Omit the closing
// point and use corresponding corners in the same order across sections.
type ProfileSection struct {
	Z      float64
	Points []Vec
}

func turn(a, b, c Vec) float64 { return b.sub(a).cross(c.sub(a)).Z }

func crosses(a, b, c, d Vec) bool {
	if max(a.X, b.X) < min(c.X, d.X) || max(c.X, d.X) < min(a.X, b.X) || max(a.Y, b.Y) < min(c.Y, d.Y) || max(c.Y, d.Y) < min(a.Y, b.Y) {
		return false
	}
	return turn(a, b, c)*turn(a, b, d) <= 0 && turn(c, d, a)*turn(c, d, b) <= 0
}

// Normalize winding before both ear clipping and offsetting the bevel.
func polygon(points []Vec) ([]Vec, bool, error) {
	n := len(points)
	if n < 3 || n > 256 {
		return nil, false, fmt.Errorf("profile needs 3–256 corners")
	}
	area := 0.
	for i, a := range points {
		b := points[(i+1)%n]
		if !a.valid() || a.Z != 0 || turn(a, b, points[(i+2)%n]) == 0 {
			return nil, false, fmt.Errorf("profile needs finite XY corners without repeated or collinear edges")
		}
		area += turn(points[0], a, b)
		for j := i + 2; j < n; j++ {
			if i == 0 && j == n-1 {
				continue
			}
			if crosses(a, b, points[j], points[(j+1)%n]) {
				return nil, false, fmt.Errorf("profile edges intersect")
			}
		}
	}
	if area < 0 {
		points = slices.Clone(points)
		slices.Reverse(points[1:])
	}
	return points, area < 0, nil
}

// Clip convex ears with no other live corner inside. The bounded polygon
// size keeps even deliberately troublesome concave inputs small.
func capFaces(p []Vec) ([]face, error) {
	live := make([]int, len(p))
	for i := range live {
		live[i] = i
	}
	var faces []face
	for len(live) > 2 {
		cut := -1
		for i, b := range live {
			a, c := live[(i+len(live)-1)%len(live)], live[(i+1)%len(live)]
			if turn(p[a], p[b], p[c]) <= 0 {
				continue
			}
			empty := true
			for _, k := range live {
				if k != a && k != b && k != c && turn(p[a], p[b], p[k]) >= 0 && turn(p[b], p[c], p[k]) >= 0 && turn(p[c], p[a], p[k]) >= 0 {
					empty = false
					break
				}
			}
			if empty {
				cut = i
				faces = append(faces, face{a, b, c})
				break
			}
		}
		if cut < 0 {
			return nil, fmt.Errorf("degenerate profile cap")
		}
		live = slices.Delete(live, cut, cut+1)
	}
	return faces, nil
}

type profileRing struct {
	center   Vec
	frame    basis
	points   []Vec
	distance float64
}

func (r profileRing) at(i int) Vec { return r.center.add(r.frame.apply(r.points[i%len(r.points)])) }

func joinProfiles(rings []profileRing, round bool) (*Mesh, error) {
	n := len(rings[0].points)
	last := rings[len(rings)-1]
	var m Mesh
	m.vertices = make([]Vertex, 0, 2*n+4*n*(len(rings)-1))
	m.faces = make([]face, 0, 2*(n-2)+2*n*(len(rings)-1))
	for end, r := range []profileRing{rings[0], last} {
		faces, err := capFaces(r.points)
		if err != nil {
			return nil, err
		}
		lo, hi := r.points[0], r.points[0]
		for _, p := range r.points {
			lo.X = min(lo.X, p.X)
			lo.Y = min(lo.Y, p.Y)
			hi.X = max(hi.X, p.X)
			hi.Y = max(hi.Y, p.Y)
		}
		base := len(m.vertices)
		for i, p := range r.points {
			m.vertices = append(m.vertices, Vertex{r.at(i), r.frame.z.mul(float64(2*end - 1)), (p.X - lo.X) / (hi.X - lo.X), (p.Y - lo.Y) / (hi.Y - lo.Y)})
		}
		for _, f := range faces {
			if end == 0 {
				f[1], f[2] = f[2], f[1]
			}
			m.tri(base+f[0], base+f[1], base+f[2])
		}
	}
	// Split hard edges and the perimeter seam. Round tubes use the transported
	// radial normal at both copies of each corner.
	for j, a := range rings[:len(rings)-1] {
		b := rings[j+1]
		for i := range n {
			base := len(m.vertices)
			for _, r := range []profileRing{a, b} {
				for k := i; k <= i+1; k++ {
					v := Vertex{Position: r.at(k), U: float64(k) / float64(n), V: r.distance / last.distance}
					if round {
						v.Normal = r.frame.apply(r.points[k%n]).unit()
					}
					m.vertices = append(m.vertices, v)
				}
			}
			m.tri(base, base+1, base+2)
			m.tri(base+2, base+1, base+3)
		}
	}
	for _, f := range m.faces {
		a, b, c := m.vertices[f[0]], m.vertices[f[1]], m.vertices[f[2]]
		if b.Position.sub(a.Position).cross(c.Position.sub(a.Position)) == (Vec{}) {
			return nil, fmt.Errorf("collapsed profile surface")
		}
	}
	return NewMesh(m.vertices, m.faces)
}

// ProfileLoft joins corresponding polygon corners along increasing local Z.
func ProfileLoft(sections []ProfileSection) (*Mesh, error) {
	if len(sections) < 2 || len(sections) > 4096 {
		return nil, fmt.Errorf("profile-loft needs 2–4096 sections")
	}
	n := len(sections[0].Points)
	if n > (1<<16)/len(sections) {
		return nil, fmt.Errorf("too many sampled profile corners")
	}
	rings := make([]profileRing, len(sections))
	var reversed bool
	for i, s := range sections {
		if len(s.Points) != n || !representable(s.Z) || i > 0 && s.Z <= sections[i-1].Z {
			return nil, fmt.Errorf("sections need equal corner counts and increasing finite Z")
		}
		points, rev, err := polygon(s.Points)
		if err != nil {
			return nil, err
		}
		if i > 0 && rev != reversed {
			return nil, fmt.Errorf("sections must share winding")
		}
		reversed = rev
		rings[i] = profileRing{Vec{Z: s.Z}, rotation(Vec{}), points, s.Z - sections[0].Z}
	}
	return joinProfiles(rings, false)
}

// Extrude centers a polygon about Z=0. Bevel is the perpendicular inset
// of both end caps and the axial length of their 45 degree chamfers.
func Extrude(points []Vec, depth, bevel float64) (*Mesh, error) {
	if !representable(depth) || !representable(bevel) || bevel < 0 || depth <= 2*bevel {
		return nil, fmt.Errorf("depth must exceed twice the nonnegative bevel")
	}
	p, _, err := polygon(points)
	if err != nil {
		return nil, err
	}
	h := depth / 2
	if bevel == 0 {
		return ProfileLoft([]ProfileSection{{-h, p}, {h, p}})
	}
	inset := make([]Vec, len(p))
	for i, b := range p {
		a, c := p[(i+len(p)-1)%len(p)], p[(i+1)%len(p)]
		u, v := b.sub(a).unit(), c.sub(b).unit()
		offset := Vec{Z: 1}.cross(u.add(v)).mul(bevel / (1 + u.dot(v)))
		inset[i] = b.add(offset)
	}
	for i, a := range inset {
		j := (i + 1) % len(p)
		if inset[j].sub(a).dot(p[j].sub(p[i])) <= 0 {
			return nil, fmt.Errorf("bevel collapses profile edge")
		}
	}
	return ProfileLoft([]ProfileSection{{-h, inset}, {-h + bevel, p}, {h - bevel, p}, {h, inset}})
}

// BeveledBox rounds all twelve edges by projecting six sampled faces
// onto an inset box dilated by a sphere of the requested radius.
func BeveledBox(size Vec, bevel float64, segments int) (*Mesh, error) {
	if !size.valid() || !representable(bevel) || bevel <= 0 || 2*bevel >= min(size.X, size.Y, size.Z) || segments < 1 || segments > 32 {
		return nil, fmt.Errorf("box needs 1–32 segments and a positive bevel below half its shortest side")
	}
	inner := size.mul(.5).sub(Vec{bevel, bevel, bevel})
	var m Mesh
	axes := [3]Vec{{X: 1}, {Y: 1}, {Z: 1}}
	count := 2*segments + 1
	for i, z := range axes {
		for _, sign := range []float64{-1, 1} {
			x, y := axes[(i+1)%3], axes[(i+2)%3].mul(-sign)
			zAxis := z.mul(sign)
			sample := func(t float64, axis Vec) (float64, float64) {
				k := int(math.Round(t * float64(count)))
				s := 1.
				if k <= segments {
					k = count - k
					s = -1
				}
				return s * inner.dot(axis), s * float64(k-segments-1) / float64(segments)
			}
			m.grid(count, count, func(u, v float64) Vertex {
				a, b := sample(u, axes[(i+1)%3])
				c, d := sample(v, axes[(i+2)%3])
				normal := zAxis.add(x.mul(b)).add(y.mul(d)).unit()
				pos := zAxis.mul(inner.dot(z)).add(x.mul(a)).add(y.mul(c)).add(normal.mul(bevel))
				return Vertex{pos, normal, .5 + pos.dot(x)/size.dot(axes[(i+1)%3]), .5 + pos.dot(y)/size.dot(axes[(i+2)%3])}
			})
		}
	}
	return NewMesh(m.vertices, m.faces)
}
