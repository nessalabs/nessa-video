// glTF import prepares static, opaque triangle meshes in shared model space.
// Reel then animates all parts using the transforms on the model instance.
package scene3d

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"io"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/qmuntal/gltf"
)

// TextureWrap describes how a glTF sampler handles a coordinate outside [0,1].
type TextureWrap uint8

const (
	WrapRepeat TextureWrap = iota
	WrapClamp
	WrapMirror
)

// ModelPart is one glTF primitive with its node transforms baked into its mesh.
// Color is the material's base colour factor encoded in sRGB. Texture rows
// start at v=0 at the top of the image.
type ModelPart struct {
	Material               *Material
	Mesh                   *Mesh
	Color                  color.RGBA
	BaseColorTexture       *image.NRGBA
	WrapS, WrapT           TextureWrap
	MinNearest, MagNearest bool // within-level minification and magnification filters
}

// ReadGLTF accepts glTF 2.0 JSON or GLB and imports its default scene (or the
// first scene). readResource receives decoded paths relative to the model,
// including ../ components. Embedded buffers and textures need no callback.
// Accessors without a base buffer view share a 128 MiB expansion budget.
func ReadGLTF(r io.Reader, readResource func(string) ([]byte, error)) ([]ModelPart, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	js, bin, err := gltfChunks(data)
	if err != nil {
		return nil, err
	}
	var doc gltf.Document
	if err := json.Unmarshal(js, &doc); err != nil {
		return nil, fmt.Errorf("glTF JSON: %w", err)
	}
	if doc.Asset.Version != "2.0" || doc.Asset.MinVersion != "" && doc.Asset.MinVersion != "2.0" {
		return nil, fmt.Errorf("expected a glTF 2.0 asset, found version %q (minimum %q)", doc.Asset.Version, doc.Asset.MinVersion)
	}
	for _, ext := range doc.ExtensionsRequired {
		if ext != "KHR_texture_transform" {
			return nil, fmt.Errorf("required glTF extension %q is unsupported", ext)
		}
	}
	for i, b := range doc.Buffers {
		if b == nil || b.ByteLength <= 0 {
			return nil, fmt.Errorf("invalid glTF buffer %d", i)
		}
		if i == 0 && b.URI == "" && bin != nil {
			if len(bin)-b.ByteLength > 3 {
				return nil, fmt.Errorf("glTF BIN chunk exceeds buffer %d length", i)
			}
			b.Data = bin
		} else {
			b.Data, err = gltfResource(b.URI, readResource)
			if err != nil {
				return nil, fmt.Errorf("glTF buffer %d: %w", i, err)
			}
		}
		if len(b.Data) < b.ByteLength {
			return nil, fmt.Errorf("glTF buffer %d: expected %d bytes, got %d", i, b.ByteLength, len(b.Data))
		}
		b.Data = b.Data[:b.ByteLength]
	}
	l := gltfLoader{doc: &doc, read: readResource, images: make(map[int]*image.NRGBA), visited: make([]bool, len(doc.Nodes))}
	selected := 0
	if doc.Scene != nil {
		selected = *doc.Scene
	}
	scene, err := gltfItem(doc.Scenes, selected, "scene")
	if err != nil {
		return nil, err
	}
	for _, idx := range scene.Nodes {
		if err := l.node(idx, identityTransform()); err != nil {
			return nil, err
		}
	}
	if len(l.parts) == 0 {
		return nil, fmt.Errorf("glTF scene %d has no triangle meshes", selected)
	}
	return l.parts, nil
}

// Checking actual chunk sizes before decoding keeps JSON padding and unknown
// extension chunks independent of field order and reader buffering.
func gltfChunks(src []byte) (js, bin []byte, err error) {
	if len(src) < 4 || string(src[:4]) != "glTF" {
		return src, nil, nil
	}
	if len(src) < 12 || binary.LittleEndian.Uint32(src[4:]) != 2 || uint64(binary.LittleEndian.Uint32(src[8:])) != uint64(len(src)) {
		return nil, nil, fmt.Errorf("invalid GLB 2.0 header or length")
	}
	for i, body := 0, src[12:]; len(body) > 0; i++ {
		if len(body) < 8 {
			return nil, nil, fmt.Errorf("truncated GLB chunk header")
		}
		n := uint64(binary.LittleEndian.Uint32(body))
		kind := string(body[4:8])
		body = body[8:]
		if n%4 != 0 || n > uint64(len(body)) {
			return nil, nil, fmt.Errorf("invalid GLB chunk length")
		}
		chunk := body[:n]
		switch {
		case i == 0 && kind == "JSON":
			js = chunk
		case i == 0 || kind == "JSON":
			return nil, nil, fmt.Errorf("expected exactly one initial GLB JSON chunk")
		case kind == "BIN\x00":
			if i != 1 {
				return nil, nil, fmt.Errorf("unexpected GLB BIN chunk")
			}
			bin = chunk
		}
		body = body[n:]
	}
	if len(js) == 0 {
		return nil, nil, fmt.Errorf("missing GLB JSON chunk")
	}
	return js, bin, nil
}

func gltfResource(uri string, read func(string) ([]byte, error)) ([]byte, error) {
	if strings.HasPrefix(uri, "data:") {
		header, payload, ok := strings.Cut(uri, ",")
		if !ok || !strings.HasSuffix(header, ";base64") {
			return nil, fmt.Errorf("expected a base64 data URI")
		}
		return base64.StdEncoding.DecodeString(payload)
	}
	u, err := url.Parse(uri)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "" || u.Host != "" || strings.HasPrefix(u.Path, "/") || strings.ContainsAny(u.Path, "\\\x00") || filepath.IsAbs(u.Path) || u.Path == "" || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("expected a local, model-relative resource path, got %q", uri)
	}
	if read == nil {
		return nil, fmt.Errorf("resource %q requires a file reader", u.Path)
	}
	return read(filepath.FromSlash(u.Path))
}

func gltfItem[T any](items []*T, index int, kind string) (*T, error) {
	if index < 0 || index >= len(items) || items[index] == nil {
		return nil, fmt.Errorf("invalid glTF %s index %d", kind, index)
	}
	return items[index], nil
}

type gltfLoader struct {
	doc           *gltf.Document
	read          func(string) ([]byte, error)
	images        map[int]*image.NRGBA
	visited       []bool
	parts         []ModelPart
	implicitBytes int
}

func (l *gltfLoader) node(idx int, parent gltfTransform) error {
	n, err := gltfItem(l.doc.Nodes, idx, "node")
	if err != nil {
		return err
	}
	if l.visited[idx] {
		return fmt.Errorf("glTF node %d occurs more than once in the scene hierarchy", idx)
	}
	l.visited[idx] = true
	if n.Skin != nil {
		return fmt.Errorf("glTF node %d uses skinning, export a static mesh", idx)
	}
	local, err := nodeTransform(n)
	if err != nil {
		return fmt.Errorf("glTF node %d: %w", idx, err)
	}
	world := parent.compose(local)
	if n.Mesh != nil {
		m, err := gltfItem(l.doc.Meshes, *n.Mesh, "mesh")
		if err != nil {
			return err
		}
		for i, p := range m.Primitives {
			part, err := l.primitive(p, world)
			if err != nil {
				return fmt.Errorf("glTF node %d mesh %d primitive %d: %w", idx, *n.Mesh, i, err)
			}
			l.parts = append(l.parts, part...)
		}
	}
	for _, child := range n.Children {
		if err := l.node(child, world); err != nil {
			return err
		}
	}
	return nil
}
