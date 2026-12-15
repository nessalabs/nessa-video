package scene3d

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"
)

type gltfTransform struct {
	axes   basis
	origin Vec
}

func identityTransform() gltfTransform {
	return gltfTransform{axes: basis{Vec{X: 1}, Vec{Y: 1}, Vec{Z: 1}}}
}
func (t gltfTransform) point(p Vec) Vec { return t.axes.apply(p).add(t.origin) }
func (t gltfTransform) compose(child gltfTransform) gltfTransform {
	m := t.axes
	return gltfTransform{basis{m.apply(child.axes.x), m.apply(child.axes.y), m.apply(child.axes.z)}, t.point(child.origin)}
}
func nodeTransform(n *gltf.Node) (gltfTransform, error) {
	m := n.Matrix
	if m != gltf.DefaultMatrix {
		if m[3] != 0 || m[7] != 0 || m[11] != 0 || m[15] != 1 {
			return gltfTransform{}, fmt.Errorf("node matrix must be affine")
		}
		return gltfTransform{basis{Vec{m[0], m[1], m[2]}, Vec{m[4], m[5], m[6]}, Vec{m[8], m[9], m[10]}}, Vec{m[12], m[13], m[14]}}, nil
	}
	q := Vec{n.Rotation[0], n.Rotation[1], n.Rotation[2]}
	w := n.Rotation[3]
	if math.Abs(q.dot(q)+w*w-1) > 1e-4 {
		return gltfTransform{}, fmt.Errorf("node rotation must be a unit quaternion")
	}
	rotate := func(p Vec) Vec { v := q.cross(p).mul(2); return p.add(v.mul(w)).add(q.cross(v)) }
	return gltfTransform{basis{rotate(Vec{X: n.Scale[0]}), rotate(Vec{Y: n.Scale[1]}), rotate(Vec{Z: n.Scale[2]})}, Vec{n.Translation[0], n.Translation[1], n.Translation[2]}}, nil
}

func (l *gltfLoader) accessor(index int) (*gltf.Accessor, error) {
	a, err := gltfItem(l.doc.Accessors, index, "accessor")
	if err != nil {
		return nil, err
	}
	if a.Count <= 0 {
		return nil, fmt.Errorf("accessor %d needs a positive count", index)
	}
	size := gltf.SizeOfElement(a.ComponentType, a.Type)
	if size == 0 {
		return nil, fmt.Errorf("accessor %d has an invalid element type", index)
	}
	if a.BufferView != nil {
		_, err := l.accessorRange(*a.BufferView, a.ByteOffset, a.Count, size, false)
		if err != nil {
			return nil, fmt.Errorf("accessor %d: %w", index, err)
		}
	} else {
		if a.ByteOffset != 0 {
			return nil, fmt.Errorf("accessor %d has an offset without a buffer view", index)
		}
		// With flat shading, one strip index can expand to three 64-byte
		// vertices and three face indices. Charge implicit elements for that
		// representation so a tiny zero-filled accessor cannot exhaust memory.
		const maxImplicitGeometry = 128 << 20
		const estimatedBytes = 3 * (64 + 8)
		if a.Count > (maxImplicitGeometry-l.implicitBytes)/estimatedBytes {
			return nil, fmt.Errorf("accessor %d exceeds the 128 MiB implicit geometry expansion budget", index)
		}
		l.implicitBytes += a.Count * estimatedBytes
	}
	if a.Sparse != nil {
		if err := l.validateSparse(a.Sparse, a.Count, size); err != nil {
			return nil, fmt.Errorf("accessor %d sparse data: %w", index, err)
		}
	}
	return a, nil
}

// The modeler creates its typed result slices before checking the source data.
// Check byte ranges with division to avoid overflow from count times stride.
func (l *gltfLoader) accessorRange(view, offset, count, size int, sparse bool) ([]byte, error) {
	bv, err := gltfItem(l.doc.BufferViews, view, "buffer view")
	if err != nil {
		return nil, err
	}
	data, err := modeler.ReadBufferView(l.doc, bv)
	if err != nil {
		return nil, err
	}
	stride := bv.ByteStride
	if stride == 0 {
		stride = size
	} else if sparse || stride < size || stride > 252 || stride%4 != 0 {
		return nil, fmt.Errorf("invalid byte stride %d", stride)
	}
	if offset < 0 || offset > len(data) || size > len(data)-offset || count-1 > (len(data)-offset-size)/stride {
		return nil, fmt.Errorf("accessor exceeds its buffer view")
	}
	return data[offset : offset+(count-1)*stride+size], nil
}

func (l *gltfLoader) validateSparse(s *gltf.Sparse, count, size int) error {
	if s.Count < 1 || s.Count > count {
		return fmt.Errorf("sparse count %d outside accessor count %d", s.Count, count)
	}
	switch s.Indices.ComponentType {
	case gltf.ComponentUbyte, gltf.ComponentUshort, gltf.ComponentUint:
	default:
		return fmt.Errorf("sparse indices must be unsigned integers")
	}
	width := s.Indices.ComponentType.ByteSize()
	indices, err := l.accessorRange(s.Indices.BufferView, s.Indices.ByteOffset, s.Count, width, true)
	if err != nil {
		return err
	}
	if _, err := l.accessorRange(s.Values.BufferView, s.Values.ByteOffset, s.Count, size, true); err != nil {
		return err
	}
	var previous uint32
	for i := 0; i < s.Count; i++ {
		var n uint32
		switch width {
		case 1:
			n = uint32(indices[0])
		case 2:
			n = uint32(binary.LittleEndian.Uint16(indices))
		case 4:
			n = binary.LittleEndian.Uint32(indices)
		}
		if uint64(n) >= uint64(count) || i > 0 && n <= previous {
			return fmt.Errorf("sparse indices must be in range and strictly increasing")
		}
		previous, indices = n, indices[width:]
	}
	return nil
}

func (l *gltfLoader) primitive(p *gltf.Primitive, t gltfTransform) ([]ModelPart, error) {
	var zero []ModelPart
	if p == nil {
		return zero, fmt.Errorf("missing primitive")
	}
	if len(p.Targets) != 0 {
		return zero, fmt.Errorf("morph targets are unsupported, export a static mesh")
	}
	posIdx, ok := p.Attributes[gltf.POSITION]
	if !ok {
		return zero, fmt.Errorf("the primitive needs POSITION")
	}
	a, err := l.accessor(posIdx)
	if err != nil {
		return zero, err
	}
	pos, err := modeler.ReadPosition(l.doc, a, nil)
	if err != nil {
		return zero, err
	}
	vs := make([]Vertex, len(pos))
	for i, v := range pos {
		vs[i].Position = t.point(Vec{float64(v[0]), float64(v[1]), float64(v[2])})
	}
	// Cofactor columns transform normals under arbitrary parent shear. The
	// determinant sign also changes the winding of mirrored instances.
	b := t.axes
	cofactor := basis{b.y.cross(b.z), b.z.cross(b.x), b.x.cross(b.y)}
	det := b.x.dot(cofactor.x)
	idx, hasNormals := p.Attributes[gltf.NORMAL]
	if hasNormals {
		a, err = l.accessor(idx)
		if err != nil {
			return zero, err
		}
		if a.Count != len(vs) {
			return zero, fmt.Errorf("NORMAL and POSITION counts differ")
		}
		ns, err := modeler.ReadNormal(l.doc, a, nil)
		if err != nil {
			return zero, err
		}
		for i, n := range ns {
			v := cofactor.apply(Vec{float64(n[0]), float64(n[1]), float64(n[2])})
			if det < 0 {
				v = v.mul(-1)
			}
			vs[i].Normal = v.unit()
		}
	}
	part, tex, err := l.material(p.Material)
	if err != nil {
		return zero, err
	}
	uvName := fmt.Sprintf("TEXCOORD_%d", tex.set)
	if idx, ok := p.Attributes[uvName]; ok {
		a, err = l.accessor(idx)
		if err != nil {
			return zero, err
		}
		if a.Count != len(vs) {
			return zero, fmt.Errorf("%s and POSITION counts differ", uvName)
		}
		uv, err := modeler.ReadTextureCoord(l.doc, a, nil)
		if err != nil {
			return zero, err
		}
		for i, v := range uv {
			vs[i].U, vs[i].V = tex.apply(v)
		}
	} else if part.BaseColorTexture != nil || part.Material != nil && (part.Material.MetallicRoughnessMap.Image != nil || part.Material.NormalMap.Image != nil || part.Material.OcclusionMap.Image != nil) {
		return zero, fmt.Errorf("material requires missing %s", uvName)
	}
	var indices []uint32
	if p.Indices != nil {
		a, err = l.accessor(*p.Indices)
		if err != nil {
			return zero, err
		}
		indices, err = modeler.ReadIndices(l.doc, a, nil)
		if err != nil {
			return zero, err
		}
	} else {
		indices = make([]uint32, len(vs))
		for i := range indices {
			indices[i] = uint32(i)
		}
	}
	for _, id := range indices {
		if uint64(id) >= uint64(len(vs)) {
			return zero, fmt.Errorf("triangle references missing vertex %d", id)
		}
	}
	faces, err := gltfTriangles(p.Mode, indices)
	if err != nil {
		return zero, err
	}
	if det < 0 {
		for i := range faces {
			faces[i][1], faces[i][2] = faces[i][2], faces[i][1]
		}
	}
	colour, hasColour := p.Attributes["COLOR_0"]
	original := faces
	if !hasNormals {
		if hasColour {
			original = append([]face(nil), faces...)
		}
		// glTF specifies flat shading when NORMAL is absent. Give each face
		// its own corners before NewMesh computes the missing normals.
		flat := make([]Vertex, 0, len(faces)*3)
		for i, f := range faces {
			j := len(flat)
			flat = append(flat, vs[f[0]], vs[f[1]], vs[f[2]])
			faces[i] = face{j, j + 1, j + 2}
		}
		vs = flat
	}
	part.Mesh, err = NewMesh(vs, faces)
	if err != nil {
		return nil, err
	}
	if hasColour {
		return l.palette(part, colour, len(pos), original)
	}
	return []ModelPart{part}, nil
}

func gltfTriangles(mode gltf.PrimitiveMode, indices []uint32) ([]face, error) {
	n := len(indices)
	if n < 3 {
		return nil, fmt.Errorf("the primitive needs at least three vertices")
	}
	var tris []face
	switch mode {
	case gltf.PrimitiveTriangles:
		if n%3 != 0 {
			return nil, fmt.Errorf("triangle index count must be divisible by three")
		}
		tris = make([]face, 0, n/3)
		for i := 0; i < n; i += 3 {
			tris = append(tris, face{int(indices[i]), int(indices[i+1]), int(indices[i+2])})
		}
	case gltf.PrimitiveTriangleStrip, gltf.PrimitiveTriangleFan:
		tris = make([]face, 0, n-2)
		for i := 2; i < n; i++ {
			a, b := i-2, i-1
			if mode == gltf.PrimitiveTriangleFan {
				a = 0
			} else if i%2 != 0 {
				a, b = b, a
			}
			tris = append(tris, face{int(indices[a]), int(indices[b]), int(indices[i])})
		}
	default:
		return nil, fmt.Errorf("expected triangles, found %s", mode)
	}
	return tris, nil
}
