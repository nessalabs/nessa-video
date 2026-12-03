package scene3d

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
)

// Three.js emits triangle indices separately from position, normal and UV
// attributes. The compact form omits the data wrapper and typed-array headers.
type threeGeometryData struct {
	Attributes         map[string]json.RawMessage
	Index              json.RawMessage
	MorphAttributes    map[string]json.RawMessage
	InterleavedBuffers map[string]json.RawMessage
}

type threeNumber float64

func (n *threeNumber) UnmarshalJSON(b []byte) error {
	// encoding/json accepts null in a []float64 and silently turns it into zero.
	v, err := strconv.ParseFloat(string(b), 64)
	if err != nil {
		return fmt.Errorf("expected a number, got %s", b)
	}
	*n = threeNumber(v)
	return nil
}

var threeIntegerTypes = map[string][2]float64{
	"Int8Array": {-128, 127}, "Uint8Array": {0, 255}, "Uint8ClampedArray": {0, 255},
	"Int16Array": {-32768, 32767}, "Uint16Array": {0, 65535},
	"Int32Array": {-2147483648, 2147483647}, "Uint32Array": {0, 4294967295},
}

func threeAttribute(raw json.RawMessage, name string, width int) ([]threeNumber, error) {
	var a struct {
		Array                                                                []threeNumber
		ItemSize                                                             *int
		Type                                                                 string
		Normalized, IsInterleavedBufferAttribute, IsInstancedBufferAttribute bool
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil, fmt.Errorf("missing %s attribute", name)
	}
	var err error
	if raw[0] == '[' {
		err = json.Unmarshal(raw, &a.Array)
	} else {
		err = json.Unmarshal(raw, &a)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if a.IsInterleavedBufferAttribute || a.IsInstancedBufferAttribute {
		return nil, fmt.Errorf("%s: export a plain, non-interleaved BufferAttribute", name)
	}
	if a.ItemSize != nil && *a.ItemSize != width || len(a.Array) == 0 || len(a.Array)%width != 0 {
		return nil, fmt.Errorf("%s needs a non-empty array of %d-component items", name, width)
	}
	if name == "index" && (a.Normalized || a.Type != "" && a.Type != "Uint8Array" && a.Type != "Uint16Array" && a.Type != "Uint32Array") {
		return nil, fmt.Errorf("index needs unsigned, unnormalized integers")
	}
	limits, isInteger := threeIntegerTypes[a.Type]
	if !isInteger && a.Type != "" && a.Type != "Float32Array" && a.Type != "Float64Array" {
		return nil, fmt.Errorf("%s has unsupported typed array %q", name, a.Type)
	}
	if isInteger {
		for i, n := range a.Array {
			x := float64(n)
			if x != math.Trunc(x) || x < limits[0] || x > limits[1] {
				return nil, fmt.Errorf("%s value %g is outside %s", name, x, a.Type)
			}
			if a.Normalized {
				a.Array[i] = threeNumber(max(-1, x/limits[1]))
			}
		}
	} else if a.Normalized {
		return nil, fmt.Errorf("%s: normalized values require an integer typed array", name)
	}
	return a.Array, nil
}

// ReadThreeGeometry reads the JSON from THREE.BufferGeometry.toJSON() for
// static triangle meshes. It also accepts {"attributes":{"position":[...]}}
// with optional normal, uv and index arrays. The Reel object supplies material.
func ReadThreeGeometry(r io.Reader) (*Mesh, error) {
	var geometry struct {
		threeGeometryData
		Type                      string
		IsInstancedBufferGeometry bool
		Data                      *threeGeometryData
	}
	dec := json.NewDecoder(r)
	if err := dec.Decode(&geometry); err != nil {
		return nil, fmt.Errorf("Three.js geometry: %w", err)
	}
	if err := dec.Decode(new(json.RawMessage)); err != io.EOF {
		return nil, fmt.Errorf("expected one Three.js geometry document")
	}
	if geometry.IsInstancedBufferGeometry || geometry.Type == "InstancedBufferGeometry" {
		return nil, fmt.Errorf("export individual, non-instanced triangle geometry")
	}
	data := geometry.Data
	if data == nil {
		data = &geometry.threeGeometryData
	}
	if len(data.Attributes) == 0 {
		return nil, fmt.Errorf("expected BufferGeometry attributes; export a mesh's geometry with new THREE.BufferGeometry().copy(geometry).toJSON()")
	}
	if len(data.MorphAttributes) > 0 || data.Attributes["skinIndex"] != nil || data.Attributes["skinWeight"] != nil {
		return nil, fmt.Errorf("bake morph targets and skinning into static triangle positions before export")
	}
	if len(data.InterleavedBuffers) > 0 {
		return nil, fmt.Errorf("export non-interleaved position, normal and uv attributes")
	}
	position, err := threeAttribute(data.Attributes["position"], "position", 3)
	if err != nil {
		return nil, err
	}
	vertices := make([]Vertex, len(position)/3)
	for i := range vertices {
		x, y, z := float64(position[i*3]), float64(position[i*3+1]), float64(position[i*3+2])
		vertices[i] = Vertex{Position: Vec{x, y, z}, U: x, V: y}
	}
	for _, attr := range []struct {
		name  string
		width int
	}{{"normal", 3}, {"uv", 2}} {
		if raw, ok := data.Attributes[attr.name]; ok {
			values, err := threeAttribute(raw, attr.name, attr.width)
			if err != nil {
				return nil, err
			}
			if len(values)/attr.width != len(vertices) {
				return nil, fmt.Errorf("%s count must match position count", attr.name)
			}
			for i := range vertices {
				j := attr.width * i
				x, y := float64(values[j]), float64(values[j+1])
				if attr.name == "uv" {
					vertices[i].U, vertices[i].V = x, y
				} else {
					vertices[i].Normal = Vec{x, y, float64(values[j+2])}
				}
			}
		}
	}
	count := len(vertices)
	var indices []threeNumber
	if data.Index != nil {
		indices, err = threeAttribute(data.Index, "index", 1)
		if err != nil {
			return nil, err
		}
		count = len(indices)
	}
	if count%3 != 0 {
		return nil, fmt.Errorf("triangle geometry needs a multiple of three vertices or indices, got %d", count)
	}
	faces := make([][3]int, count/3)
	for i := range count {
		id := i
		if indices != nil {
			n := float64(indices[i])
			if n != math.Trunc(n) || n < 0 || n >= float64(len(vertices)) {
				return nil, fmt.Errorf("index[%d] references invalid vertex %g", i, n)
			}
			id = int(n)
		}
		faces[i/3][i%3] = id
	}
	return NewMesh(vertices, faces)
}
