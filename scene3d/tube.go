package scene3d

import (
	"fmt"
	"math"
)

func vecDist(a, b Vec) float64 {
	d := b.sub(a)
	return math.Sqrt(d.dot(d))
}

func lerpVec(a, b Vec, t float64) Vec {
	return a.add(b.sub(a).mul(t))
}

// orthoBasis builds a right-handed orthonormal frame (n, b, t) from unit tangent t.
func orthoBasis(t Vec) (n, b Vec) {
	ref := Vec{Y: 1}
	if math.Abs(t.dot(ref)) > 0.9 {
		ref = Vec{X: 1}
	}
	n = ref.sub(t.mul(ref.dot(t))).unit()
	b = t.cross(n).unit()
	return n, b
}

// transportNormal parallel-transports normal prevN from tangent prevT to nextT
// using minimal rotation (Bishop frame) so curved tubes do not twist.
func transportNormal(prevT, prevN, nextT Vec) Vec {
	axis := prevT.cross(nextT)
	sinA := math.Sqrt(axis.dot(axis))
	cosA := min(1, max(-1, prevT.dot(nextT)))
	n := prevN
	if sinA > 1e-12 {
		k := axis.mul(1 / sinA)
		n = prevN.mul(cosA).add(k.cross(prevN).mul(sinA)).add(k.mul(k.dot(prevN) * (1 - cosA)))
	}
	n = n.sub(nextT.mul(n.dot(nextT))).unit()
	if n.dot(n) < 0.5 {
		n, _ = orthoBasis(nextT)
	}
	return n
}

// catmullRomCentripetal evaluates the centripetal (alpha=0.5) Catmull-Rom
// spline between p1 (u=0) and p2 (u=1).
func catmullRomCentripetal(p0, p1, p2, p3 Vec, u float64) Vec {
	const eps = 1e-6
	t0 := 0.0
	t1 := t0 + math.Sqrt(max(eps, vecDist(p0, p1)))
	t2 := t1 + math.Sqrt(max(eps, vecDist(p1, p2)))
	t3 := t2 + math.Sqrt(max(eps, vecDist(p2, p3)))
	t := t1 + u*(t2-t1)
	a1 := lerpVec(p0, p1, (t-t0)/(t1-t0))
	a2 := lerpVec(p1, p2, (t-t1)/(t2-t1))
	a3 := lerpVec(p2, p3, (t-t2)/(t3-t2))
	b1 := lerpVec(a1, a2, (t-t0)/(t2-t0))
	b2 := lerpVec(a2, a3, (t-t1)/(t3-t1))
	return lerpVec(b1, b2, (t-t1)/(t2-t1))
}

func appendDiskCap(vertices *[]Vertex, faces *[][3]int, center, n, b, capNormal Vec, radius float64, sides int, flip bool) {
	centerIdx := len(*vertices)
	*vertices = append(*vertices, Vertex{Position: center, Normal: capNormal, U: 0.5, V: 0.5})
	ringStart := len(*vertices)
	for i := range sides {
		s, c := math.Sincos(2 * math.Pi * float64(i) / float64(sides))
		rad := n.mul(c).add(b.mul(s))
		*vertices = append(*vertices, Vertex{
			Position: center.add(rad.mul(radius)),
			Normal:   capNormal,
			U:        0.5 + 0.5*c,
			V:        0.5 + 0.5*s,
		})
	}
	for i := range sides {
		i0 := ringStart + i
		i1 := ringStart + (i+1)%sides
		if flip {
			*faces = append(*faces, [3]int{centerIdx, i1, i0})
		} else {
			*faces = append(*faces, [3]int{centerIdx, i0, i1})
		}
	}
}

// Tube constructs a closed, end-capped circular tube of the given radius along
// a 3D path. Two points produce a straight cylinder; three or more points are
// smoothly interpolated with a centripetal Catmull-Rom spline using
// parallel-transport frames to avoid twist.
func Tube(points []Vec, radius float64, sides int) (*Mesh, error) {
	const maxVertices = 1 << 20
	if len(points) < 2 {
		return nil, fmt.Errorf("tube needs at least two points")
	}
	if sides < 3 || sides > 1024 {
		return nil, fmt.Errorf("tube needs 3–1024 sides")
	}
	if !representable(radius) || radius <= 0 {
		return nil, fmt.Errorf("tube needs a positive finite radius")
	}
	for i, p := range points {
		if !p.valid() {
			return nil, fmt.Errorf("tube point %d has invalid coordinates", i)
		}
		if i > 0 && p == points[i-1] {
			return nil, fmt.Errorf("adjacent tube points must be distinct")
		}
	}

	subdivs := 8
	if len(points) == 2 {
		subdivs = 1
	} else {
		maxStations := maxVertices/(sides+1) - 2
		if maxStations < len(points) {
			return nil, fmt.Errorf("tube exceeds %d sampled vertices", maxVertices)
		}
		for subdivs > 1 && subdivs*(len(points)-1)+1 > maxStations {
			subdivs--
		}
	}

	spine := make([]Vec, 0, subdivs*(len(points)-1)+1)
	spine = append(spine, points[0])
	if len(points) == 2 {
		spine = append(spine, points[1])
	} else {
		for seg := range len(points) - 1 {
			p1, p2 := points[seg], points[seg+1]
			p0 := p1.add(p1.sub(p2))
			if seg > 0 {
				p0 = points[seg-1]
			}
			p3 := p2.add(p2.sub(p1))
			if seg+2 < len(points) {
				p3 = points[seg+2]
			}
			for step := 1; step <= subdivs; step++ {
				pt := p2
				if step < subdivs {
					pt = catmullRomCentripetal(p0, p1, p2, p3, float64(step)/float64(subdivs))
				}
				if vecDist(pt, spine[len(spine)-1]) > 1e-12 {
					spine = append(spine, pt)
				}
			}
		}
	}
	if len(spine) < 2 {
		return nil, fmt.Errorf("tube path has zero length")
	}

	stations := len(spine)
	cumLen := make([]float64, stations)
	for i := 1; i < stations; i++ {
		cumLen[i] = cumLen[i-1] + vecDist(spine[i-1], spine[i])
	}
	totalLen := cumLen[stations-1]
	if !(totalLen > 0) || !representable(totalLen) {
		return nil, fmt.Errorf("tube path has invalid length")
	}

	tangents := make([]Vec, stations)
	tangents[0] = spine[1].sub(spine[0]).unit()
	tangents[stations-1] = spine[stations-1].sub(spine[stations-2]).unit()
	for i := 1; i < stations-1; i++ {
		prev := spine[i].sub(spine[i-1]).unit()
		next := spine[i+1].sub(spine[i]).unit()
		t := prev.add(next).unit()
		if t.dot(t) < 0.5 {
			t = next
		}
		tangents[i] = t
	}

	normals := make([]Vec, stations)
	binormals := make([]Vec, stations)
	normals[0], binormals[0] = orthoBasis(tangents[0])
	for i := 1; i < stations; i++ {
		normals[i] = transportNormal(tangents[i-1], normals[i-1], tangents[i])
		binormals[i] = tangents[i].cross(normals[i]).unit()
	}

	ringStride := sides + 1
	vertices := make([]Vertex, 0, stations*ringStride+2*(sides+1))
	faces := make([][3]int, 0, (stations-1)*sides*2+2*sides)

	for j := range stations {
		v := cumLen[j] / totalLen
		n, b := normals[j], binormals[j]
		for i := 0; i <= sides; i++ {
			u := float64(i) / float64(sides)
			s, c := math.Sincos(2 * math.Pi * u)
			rad := n.mul(c).add(b.mul(s)).unit()
			vertices = append(vertices, Vertex{
				Position: spine[j].add(rad.mul(radius)),
				Normal:   rad,
				U:        u,
				V:        v,
			})
		}
	}
	for j := range stations - 1 {
		for i := range sides {
			a := j*ringStride + i
			b := a + 1
			c := a + ringStride
			d := c + 1
			faces = append(faces, [3]int{a, b, c}, [3]int{b, d, c})
		}
	}

	// Start and end flat caps with hard-edge normals.
	appendDiskCap(&vertices, &faces, spine[0], normals[0], binormals[0], tangents[0].mul(-1), radius, sides, true)
	appendDiskCap(&vertices, &faces, spine[stations-1], normals[stations-1], binormals[stations-1], tangents[stations-1], radius, sides, false)

	return NewMesh(vertices, faces)
}

// Arrow3D constructs a closed 3D vector arrow pointing from from to to, with a
// cylindrical shaft of radius and a conical head of radius 2.2*radius whose
// length is clamped to min(3.5*radius, 0.4*length).
func Arrow3D(from, to Vec, radius float64, sides int) (*Mesh, error) {
	if !from.valid() || !to.valid() || from == to {
		return nil, fmt.Errorf("arrow needs distinct finite endpoints")
	}
	if !representable(radius) || radius <= 0 {
		return nil, fmt.Errorf("arrow needs a positive finite radius")
	}
	if sides < 3 || sides > 1024 {
		return nil, fmt.Errorf("arrow needs 3–1024 sides")
	}
	dir := to.sub(from)
	length := math.Sqrt(dir.dot(dir))
	if !(length > 0) || !representable(length) {
		return nil, fmt.Errorf("arrow needs a finite positive length")
	}

	t := dir.mul(1 / length)
	n, b := orthoBasis(t)
	headRadius := 2.2 * radius
	headLen := min(3.5*radius, 0.4*length)
	shaftLen := length - headLen
	neck := from.add(t.mul(shaftLen))
	vNeck := shaftLen / length

	ringStride := sides + 1
	vertices := make([]Vertex, 0, (sides+1)*7)
	faces := make([][3]int, 0, sides*6)

	// 1. Tail cap at from.
	appendDiskCap(&vertices, &faces, from, n, b, t.mul(-1), radius, sides, true)

	// 2. Cylindrical shaft from from to neck.
	shaftBase := len(vertices)
	for ring, center := range [2]Vec{from, neck} {
		v := 0.0
		if ring == 1 {
			v = vNeck
		}
		for i := 0; i <= sides; i++ {
			u := float64(i) / float64(sides)
			s, c := math.Sincos(2 * math.Pi * u)
			rad := n.mul(c).add(b.mul(s)).unit()
			vertices = append(vertices, Vertex{
				Position: center.add(rad.mul(radius)),
				Normal:   rad,
				U:        u,
				V:        v,
			})
		}
	}
	for i := range sides {
		a := shaftBase + i
		bIdx := a + 1
		c := a + ringStride
		d := c + 1
		faces = append(faces, [3]int{a, bIdx, c}, [3]int{bIdx, d, c})
	}

	// 3. Flat annular collar at the base of the cone facing -t.
	collarBase := len(vertices)
	backNormal := t.mul(-1)
	for _, r := range [2]float64{radius, headRadius} {
		for i := 0; i <= sides; i++ {
			u := float64(i) / float64(sides)
			s, c := math.Sincos(2 * math.Pi * u)
			rad := n.mul(c).add(b.mul(s))
			vertices = append(vertices, Vertex{
				Position: neck.add(rad.mul(r)),
				Normal:   backNormal,
				U:        u,
				V:        vNeck,
			})
		}
	}
	for i := range sides {
		in0 := collarBase + i
		in1 := in0 + 1
		out0 := in0 + ringStride
		out1 := out0 + 1
		faces = append(faces, [3]int{in0, in1, out0}, [3]int{in1, out1, out0})
	}

	// 4. Conical head from neck to to.
	coneBase := len(vertices)
	for i := 0; i <= sides; i++ {
		u := float64(i) / float64(sides)
		s, c := math.Sincos(2 * math.Pi * u)
		rad := n.mul(c).add(b.mul(s)).unit()
		coneNormal := rad.mul(headLen).add(t.mul(headRadius)).unit()
		vertices = append(vertices, Vertex{
			Position: neck.add(rad.mul(headRadius)),
			Normal:   coneNormal,
			U:        u,
			V:        vNeck,
		})
	}
	tipBase := len(vertices)
	for i := range sides {
		u := (float64(i) + 0.5) / float64(sides)
		s, c := math.Sincos(2 * math.Pi * u)
		rad := n.mul(c).add(b.mul(s)).unit()
		coneNormal := rad.mul(headLen).add(t.mul(headRadius)).unit()
		vertices = append(vertices, Vertex{
			Position: to,
			Normal:   coneNormal,
			U:        u,
			V:        1,
		})
	}
	for i := range sides {
		faces = append(faces, [3]int{coneBase + i, coneBase + i + 1, tipBase + i})
	}

	return NewMesh(vertices, faces)
}
