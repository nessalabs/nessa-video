package scene3d

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// ReadOBJ reads positions, optional normals and UVs, and polygon faces.
// Triangulate concave faces in the authoring tool. Materials come from Reel.
func ReadOBJ(r io.Reader) (*Mesh, error) {
	var pos, norm, uv []Vec
	m := new(Mesh)
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 4096), 4<<20)
	for line := 1; sc.Scan(); line++ {
		raw, _, _ := strings.Cut(sc.Text(), "#")
		fields := strings.Fields(raw)
		if len(fields) == 0 {
			continue
		}
		args := fields[1:]
		switch fields[0] {
		case "v", "vn", "vt":
			n := 3
			if fields[0] == "vt" {
				n = 2
			}
			var p [3]float64
			if len(args) < n {
				return nil, fmt.Errorf("OBJ line %d: %s needs %d coordinates", line, fields[0], n)
			}
			for i := 0; i < n; i++ {
				v, err := strconv.ParseFloat(args[i], 32)
				if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
					return nil, fmt.Errorf("OBJ line %d: invalid coordinate %q", line, args[i])
				}
				p[i] = v
			}
			vec := Vec{p[0], p[1], p[2]}
			switch fields[0] {
			case "v":
				pos = append(pos, vec)
			case "vn":
				norm = append(norm, vec.unit())
			case "vt":
				uv = append(uv, vec)
			}
		case "f":
			if len(args) < 3 {
				return nil, fmt.Errorf("OBJ line %d: a face needs three vertices", line)
			}
			faceStart := len(m.vertices)
			for _, arg := range args {
				parts := strings.Split(arg, "/")
				if len(parts) > 3 {
					return nil, fmt.Errorf("OBJ line %d: invalid face reference %q", line, arg)
				}
				p, ok := objRef(pos, parts[0])
				if !ok {
					return nil, fmt.Errorf("OBJ line %d: invalid position in %q", line, arg)
				}
				v := Vertex{Position: p, U: p.X, V: p.Y}
				if len(parts) > 1 && parts[1] != "" {
					t, ok := objRef(uv, parts[1])
					if !ok {
						return nil, fmt.Errorf("OBJ line %d: invalid UV in %q", line, arg)
					}
					v.U, v.V = t.X, t.Y
				}
				if len(parts) > 2 && parts[2] != "" {
					v.Normal, ok = objRef(norm, parts[2])
					if !ok {
						return nil, fmt.Errorf("OBJ line %d: invalid normal in %q", line, arg)
					}
				}
				m.vertices = append(m.vertices, v)
			}
			polygon := m.vertices[faceStart:]
			var normal Vec
			for i := 2; i < len(polygon); i++ {
				normal = normal.add(polygon[i-1].Position.sub(polygon[0].Position).cross(polygon[i].Position.sub(polygon[0].Position)))
				m.tri(faceStart, faceStart+i-1, faceStart+i)
			}
			normal = normal.unit()
			for j := range polygon {
				if polygon[j].Normal == (Vec{}) {
					polygon[j].Normal = normal
				}
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(m.faces) == 0 {
		return nil, fmt.Errorf("OBJ has no faces")
	}
	return m, nil
}

func objRef(data []Vec, s string) (Vec, bool) {
	n, err := strconv.Atoi(s)
	if err != nil || n == 0 {
		return Vec{}, false
	}
	if n < 0 {
		n += len(data)
	} else {
		n--
	}
	if n < 0 || n >= len(data) {
		return Vec{}, false
	}
	return data[n], true
}
