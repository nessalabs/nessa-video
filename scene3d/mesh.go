package scene3d

import (
	"fmt"
	"math"
	"slices"
	"sync"
)

// Vertex stores local coordinates, a shading normal and surface texture coordinates.
type Vertex struct {
	Position, Normal Vec
	U, V             float64
}
type face = [3]int

// Mesh is immutable, so instances and parallel frame workers share its geometry.
type Mesh struct {
	vertices []Vertex
	faces    []face
	radius   float64 // conservative origin-centred culling bound, zero when unavailable
}

// NewMesh copies indexed triangles for reuse by any number of objects.
// For vertices with no normal, it averages incident face normals,
// weighted by area. Duplicate a vertex to create a hard edge or UV seam.
func NewMesh(vertices []Vertex, triangles [][3]int) (*Mesh, error) {
	if len(vertices) == 0 || len(triangles) == 0 {
		return nil, fmt.Errorf("a mesh needs vertices and triangles")
	}
	m := &Mesh{vertices: slices.Clone(vertices), faces: slices.Clone(triangles)}
	for i, v := range vertices {
		for _, x := range [...]float64{v.Position.X, v.Position.Y, v.Position.Z, v.Normal.X, v.Normal.Y, v.Normal.Z, v.U, v.V} {
			if math.IsNaN(x) || math.Abs(x) > math.MaxFloat32 {
				return nil, fmt.Errorf("vertex %d has an invalid coordinate", i)
			}
		}
	}
	for i, f := range triangles {
		for _, j := range f {
			if j < 0 || j >= len(vertices) {
				return nil, fmt.Errorf("triangle %d references missing vertex %d", i, j)
			}
		}
		a, b, c := vertices[f[0]].Position, vertices[f[1]].Position, vertices[f[2]].Position
		n := b.sub(a).cross(c.sub(a))
		for _, j := range f {
			if vertices[j].Normal == (Vec{}) {
				m.vertices[j].Normal = m.vertices[j].Normal.add(n)
			}
		}
	}
	for i := range m.vertices {
		m.vertices[i].Normal = m.vertices[i].Normal.unit()
	}
	m.measureRadius()
	return m, nil
}

func (m *Mesh) tri(a, b, c int) { m.faces = append(m.faces, face{a, b, c}) }

// grid samples a parametric patch. Duplicated seam vertices keep texture
// coordinates continuous within each triangle.
func (m *Mesh) grid(cols, rows int, sample func(u, v float64) Vertex) {
	base := len(m.vertices)
	for j := 0; j <= rows; j++ {
		for i := 0; i <= cols; i++ {
			m.vertices = append(m.vertices, sample(float64(i)/float64(cols), float64(j)/float64(rows)))
			if i == cols || j == rows {
				continue
			}
			a := base + j*(cols+1) + i
			m.tri(a, a+cols+1, a+1)
			m.tri(a+1, a+cols+1, a+cols+2)
		}
	}
}

var primitives = sync.OnceValue(func() map[string]*Mesh {
	shapes := map[string]*Mesh{}
	for _, name := range []string{"box", "plane", "sphere", "cylinder", "cone", "ring"} {
		m := new(Mesh)
		switch name {
		case "box", "plane":
			faces := []basis{{Vec{1, 0, 0}, Vec{0, 0, -1}, Vec{0, 1, 0}}}
			if name == "box" {
				faces = append(faces, basis{Vec{1, 0, 0}, Vec{0, 1, 0}, Vec{0, 0, 1}}, basis{Vec{-1, 0, 0}, Vec{0, 1, 0}, Vec{0, 0, -1}},
					basis{Vec{0, 0, -1}, Vec{0, 1, 0}, Vec{1, 0, 0}}, basis{Vec{0, 0, 1}, Vec{0, 1, 0}, Vec{-1, 0, 0}},
					basis{Vec{1, 0, 0}, Vec{0, 0, 1}, Vec{0, -1, 0}})
			}
			for _, f := range faces {
				m.grid(1, 1, func(u, v float64) Vertex {
					p := f.x.mul(u - .5).add(f.y.mul(v - .5))
					if name == "box" {
						p = p.add(f.z.mul(.5))
					}
					return Vertex{p, f.z, u, v}
				})
			}
		case "sphere":
			m.sphere(40, 24)
		case "ring":
			m.grid(48, 12, func(u, v float64) Vertex {
				s, c := math.Sincos(2 * math.Pi * u)
				sv, cv := math.Sincos(2 * math.Pi * v)
				n := Vec{c * cv, sv, s * cv}
				return Vertex{Vec{.39 * c, 0, .39 * s}.add(n.mul(.11)), n, u, v}
			})
		case "cylinder", "cone":
			m.grid(40, 1, func(u, v float64) Vertex {
				s, c := math.Sincos(2 * math.Pi * u)
				r, ny := .5, 0.0
				if name == "cone" {
					r, ny = .5*(1-v), .5
				}
				return Vertex{Vec{r * c, v - .5, r * s}, Vec{c, ny, s}.unit(), u, v}
			})
			for _, sign := range []float64{-1, 1} {
				if sign == 1 && name == "cone" {
					continue
				}
				m.grid(40, 1, func(u, v float64) Vertex {
					s, c := math.Sincos(2 * math.Pi * u)
					return Vertex{Vec{v * c * .5, sign * .5, v * s * .5}, Vec{0, sign, 0}, .5 + .5*v*c, .5 + .5*v*s}
				})
			}
		}
		m.measureRadius()
		shapes[name] = m
	}
	return shapes
})

// Primitive returns a shared unit mesh, or nil for an unknown name.
// Rings and planes lie in XZ. Cylinders and cones point up.
func Primitive(name string) *Mesh { return primitives()[name] }

func (m *Mesh) measureRadius() {
	var sq float64
	for _, v := range m.vertices {
		sq = max(sq, v.Position.dot(v.Position))
	}
	m.radius = math.Sqrt(sq) * (1 + 1e-9)
}

func (m *Mesh) sphere(cols, rows int) {
	m.grid(cols, rows, func(u, v float64) Vertex {
		s, c := math.Sincos(2 * math.Pi * u)
		sy, r := math.Sincos(math.Pi * (v - .5))
		n := Vec{r * c, sy, r * s}
		return Vertex{n.mul(.5), n, u, v}
	})

}

var lowSphere = sync.OnceValue(func() *Mesh {
	m := new(Mesh)
	m.sphere(12, 8)
	m.measureRadius()
	return m
})

// CoarsePrimitive returns a shared budget alternative with matching axes,
// UV orientation and silhouette extents. Other meshes have no fallback.
func (o *Object) CoarsePrimitive() *Mesh {
	if o.Mesh == Primitive("sphere") {
		return lowSphere()
	}
	return nil
}
