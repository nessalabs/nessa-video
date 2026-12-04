package scene3d

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// SectionMeasurement describes a cut through one placed solid at one station.
type SectionMeasurement struct {
	Component string             `json:"component"`
	Station   string             `json:"station"`
	Center    [3]float64         `json:"center_m"`
	Openings  []OpeningDimension `json:"openings"`
}

// OpeningDimension is the in-plane bounding rectangle of a void in metres.
// X follows the placed profile's X axis. Y is perpendicular to it toward +Y.
type OpeningDimension struct {
	Index  int        `json:"index"`
	Width  float64    `json:"width_m"`
	Height float64    `json:"height_m"`
	Center [3]float64 `json:"center_m"`
}

// Keep the section planes and one outer-wall witness, never the input dimensions.
// A bend can intersect its own cutting plane again farther along the route.
type solidSections struct {
	knots     []pathStation
	outer     Point2
	extrusion bool
}

func (s *solidSections) frame(station string) (pathStation, error) {
	switch station {
	case "start":
		return s.knots[0], nil
	case "end":
		return s.knots[len(s.knots)-1], nil
	case "middle":
		if s.extrusion {
			m := s.knots[0]
			m.center = pathLerp(m.center, s.knots[1].center, .5)
			return m, nil
		}
	}
	if !s.extrusion {
		if raw, ok := strings.CutPrefix(station, "knot:"); ok {
			i, err := strconv.Atoi(raw)
			if err == nil && i >= 1 && i <= len(s.knots) {
				return s.knots[i-1], nil
			}
		}
		return pathStation{}, fmt.Errorf("choose start, end or knot:1 through knot:%d for this sweep", len(s.knots))
	}
	return pathStation{}, fmt.Errorf("choose start, middle or end for an extrusion")
}

// SectionDimensions finds the inner boundaries of the emitted triangle mesh at
// an authored station, then measures them in the placed object's physical frame.
func (w *World) SectionDimensions(selector, station string, seconds float64) (SectionMeasurement, error) {
	if err := w.validate(); err != nil {
		return SectionMeasurement{}, err
	}
	if !representable(seconds) || seconds < 0 {
		return SectionMeasurement{}, fmt.Errorf("section measurement needs a finite, nonnegative time")
	}
	matches, err := w.SelectComponents(selector)
	if err != nil {
		return SectionMeasurement{}, err
	}
	if len(matches) != 1 {
		return SectionMeasurement{}, fmt.Errorf("%q matches %d placements; choose one using its 3d/... path", selector, len(matches))
	}
	group := matches[0]
	if group.Count != 1 {
		return SectionMeasurement{}, fmt.Errorf("%s has %d draw objects; focus a single sweep or extrusion", group.ID, group.Count)
	}
	o := &w.Objects[group.First]
	mesh := o.Mesh
	if mesh.sections == nil {
		return SectionMeasurement{}, fmt.Errorf("%s has no authored section stations; choose a sweep or extrusion", group.ID)
	}
	f, err := mesh.sections.frame(station)
	if err != nil {
		return SectionMeasurement{}, err
	}
	rings, err := mesh.sectionHoles(f)
	if err != nil {
		return SectionMeasurement{}, fmt.Errorf("%s at %s: %w", group.ID, station, err)
	}
	at, rot := o.pose(w.PoseTime(seconds), w.Gravity)
	transform := func(v Vec) Vec { return rot.apply(Vec{v.X * o.Scale.X, v.Y * o.Scale.Y, v.Z * o.Scale.Z}) }
	origin := at.add(transform(f.center))
	u, v := transform(f.front), transform(f.side)
	x := u.unit()
	y := u.cross(v).cross(u).unit()
	result := SectionMeasurement{Component: group.ID, Station: station, Center: filmXYZ(origin), Openings: []OpeningDimension{}}
	type opening struct {
		x, y float64
		dim  OpeningDimension
	}
	var ordered []opening
	for _, ring := range rings {
		dx, dy := math.Inf(1), math.Inf(1)
		ex, ey := -dx, -dy
		for _, p := range ring {
			d := u.mul(p.X).add(v.mul(p.Y))
			px, py := d.dot(x), d.dot(y)
			dx, dy, ex, ey = min(dx, px), min(dy, py), max(ex, px), max(ey, py)
		}
		mx, my := (dx+ex)/2, (dy+ey)/2
		center := origin.add(x.mul(mx)).add(y.mul(my))
		ordered = append(ordered, opening{mx, my, OpeningDimension{Width: ex - dx, Height: ey - dy, Center: filmXYZ(center)}})
	}
	slices.SortFunc(ordered, func(a, b opening) int {
		return cmp.Or(cmp.Compare(a.x, b.x), cmp.Compare(a.y, b.y), cmp.Compare(a.dim.Width, b.dim.Width), cmp.Compare(a.dim.Height, b.dim.Height))
	})
	for i, item := range ordered {
		item.dim.Index = i + 1
		result.Openings = append(result.Openings, item.dim)
	}
	return result, nil
}

// sectionPoint stores signed distance and planar coordinates in the local cut.
type sectionPoint struct {
	p Point2
	d float64
}
type sectionEdge [2]Point2

func sectionOrdered(a, b Point2) bool { return a.X < b.X || (a.X == b.X && a.Y < b.Y) }
func sectionSegment(a, b Point2) sectionEdge {
	if sectionOrdered(b, a) {
		return sectionEdge{b, a}
	}
	return sectionEdge{a, b}
}
func (m *Mesh) sectionHoles(s pathStation) ([][]Point2, error) {
	normal := s.front.cross(s.side)
	point := func(v Vec) sectionPoint {
		delta := v.sub(s.center)
		h := delta.dot(normal)
		// Roundoff in the dot product and subtraction depends on the local
		// coordinates. A fixed world tolerance would erase small bores.
		scale := math.Abs(normal.X)*(math.Abs(v.X)+math.Abs(s.center.X)) + math.Abs(normal.Y)*(math.Abs(v.Y)+math.Abs(s.center.Y)) + math.Abs(normal.Z)*(math.Abs(v.Z)+math.Abs(s.center.Z))
		if math.Abs(h) <= scale*4e-15 {
			h = 0
		}
		return sectionPoint{Point2{delta.dot(s.front), delta.dot(s.side)}, h}
	}
	vertices := make([]sectionPoint, len(m.vertices))
	for i, v := range m.vertices {
		vertices[i] = point(v.Position)
	}
	edges := map[sectionEdge]bool{}
	var caps [][3]Point2
	for _, face := range m.faces {
		t := [3]sectionPoint{vertices[face[0]], vertices[face[1]], vertices[face[2]]}
		if t[0].d == 0 && t[1].d == 0 && t[2].d == 0 {
			caps = append(caps, [3]Point2{t[0].p, t[1].p, t[2].p})
			continue
		}
		var hits [3]Point2
		n := 0
		for i, a := range t {
			b := t[(i+1)%3]
			if a.d == 0 {
				hits[n] = a.p
				n++
				continue
			}
			if (a.d < 0 && b.d > 0) || (a.d > 0 && b.d < 0) {
				// Shared edges can be stored in reverse order. Intersect both
				// triangles identically so a real shared edge welds exactly.
				if a.d > b.d {
					a, b = b, a
				}
				t := a.d / (a.d - b.d)
				hits[n] = Point2{a.p.X + (b.p.X-a.p.X)*t, a.p.Y + (b.p.Y-a.p.Y)*t}
				n++
			}
		}
		if n == 2 && hits[0] != hits[1] {
			edges[sectionSegment(hits[0], hits[1])] = true
		}
	}
	rings, err := sectionRings(edges)
	if err != nil {
		return nil, err
	}
	witness := point(s.profilePoint(m.sections.outer)).p
	outer := -1
	// At an interpolated station the witness can land between facet vertices.
	for i, r := range rings {
		for j, a := range r {
			b := r[(j+1)%len(r)]
			if pointOnSectionEdge(witness, a, b) {
				outer = i
				break
			}
		}
		if outer >= 0 {
			break
		}
	}
	if outer < 0 {
		return nil, fmt.Errorf("cut did not produce a closed exterior at the station")
	}
	var interior [][]Point2
	for i, ring := range rings {
		if i != outer && insideRing2(ring[0], rings[outer]) {
			interior = append(interior, ring)
		}
	}
	var holes [][]Point2
	for i, r := range interior {
		// Odd nesting depth is air, even is solid. Every candidate is
		// already enclosed by the exterior of the selected station.
		depth := 1
		for j, enclosing := range interior {
			if j != i && insideRing2(r[0], enclosing) {
				depth++
			}
		}
		if depth%2 == 0 {
			continue
		}
		open, err := sectionIsOpen(r, caps)
		if err != nil {
			return nil, err
		}
		if open {
			holes = append(holes, r)
		}
	}
	return holes, nil
}

func pointOnSectionEdge(p, a, b Point2) bool {
	dx, dy := b.X-a.X, b.Y-a.Y
	l := math.Hypot(dx, dy)
	tol := 8e-14 * max(l, math.Abs(p.X), math.Abs(p.Y), math.Abs(a.X), math.Abs(a.Y))
	return math.Abs(turn2(a, b, p)) <= tol*l && p.X >= min(a.X, b.X)-tol && p.X <= max(a.X, b.X)+tol && p.Y >= min(a.Y, b.Y)-tol && p.Y <= max(a.Y, b.Y)+tol
}

func sectionRings(edges map[sectionEdge]bool) ([][]Point2, error) {
	adj := map[Point2][]Point2{}
	for e := range edges {
		a, b := e[0], e[1]
		adj[a] = append(adj[a], b)
		adj[b] = append(adj[b], a)
	}
	var rings [][]Point2
	seen := map[Point2]bool{}
	for start := range adj {
		if seen[start] {
			continue
		}
		var r []Point2
		p, prev := start, start
		for !seen[p] {
			seen[p] = true
			r = append(r, p)
			next := adj[p]
			if len(next) != 2 {
				return nil, fmt.Errorf("section has an open or branching boundary at (%.7g, %.7g)", p.X, p.Y)
			}
			q := next[0]
			if q == prev {
				q = next[1]
			}
			prev, p = p, q
		}
		if p != start || len(r) < 3 {
			return nil, fmt.Errorf("section boundary is not a closed loop")
		}
		rings = append(rings, r)
	}
	return rings, nil
}

// Subtract coplanar caps and barriers. Clip the candidate opening against
// each solid face so even an off-center partial obstruction is detected.
func sectionIsOpen(r []Point2, caps [][3]Point2) (bool, error) {
	if len(caps) == 0 {
		return true, nil
	}
	lo, hi := r[0], r[0]
	for _, p := range r[1:] {
		lo.X, lo.Y = min(lo.X, p.X), min(lo.Y, p.Y)
		hi.X, hi.Y = max(hi.X, p.X), max(hi.Y, p.Y)
	}
	area := math.Abs(ringArea2(r))
	var covered float64
	for _, tri := range caps {
		a, b, c := tri[0], tri[1], tri[2]
		if max(a.X, b.X, c.X) <= lo.X || min(a.X, b.X, c.X) >= hi.X || max(a.Y, b.Y, c.Y) <= lo.Y || min(a.Y, b.Y, c.Y) >= hi.Y {
			continue
		}
		if turn2(tri[0], tri[1], tri[2]) == 0 {
			continue
		}
		if turn2(tri[0], tri[1], tri[2]) < 0 {
			tri[1], tri[2] = tri[2], tri[1]
		}
		poly := r
		for i, a := range tri {
			if len(poly) == 0 {
				break
			}
			b := tri[(i+1)%3]
			var clipped []Point2
			prev := poly[len(poly)-1]
			dp := turn2(a, b, prev)
			for _, cur := range poly {
				dc := turn2(a, b, cur)
				if (dp < 0) != (dc < 0) {
					u := dp / (dp - dc)
					clipped = append(clipped, Point2{prev.X + (cur.X-prev.X)*u, prev.Y + (cur.Y-prev.Y)*u})
				}
				if dc >= 0 {
					clipped = append(clipped, cur)
				}
				prev, dp = cur, dc
			}
			poly = clipped
		}
		if len(poly) >= 3 {
			covered += math.Abs(ringArea2(poly))
		}
	}
	if covered <= area*1e-10 {
		return true, nil
	}
	if covered >= area*(1-1e-10) {
		return false, nil
	}
	return false, fmt.Errorf("coplanar faces partly obstruct a channel (%.4g%% of its area)", 100*covered/area)
}
