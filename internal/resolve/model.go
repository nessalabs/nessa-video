package resolve

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

// A mesh takes one file or one tagged fence. Both use the same decoder, so
// material handling and diagnostics stay the same when a lesson is shared.
func (r *resolver) modelParts(n *script.Node) []scene3d.ModelPart {
	path, hasFile := n.Prop("file")
	if len(n.Children) > 0 {
		block := n.Children[0]
		if hasFile || len(n.Children) != 1 || block.Kind != "fence" {
			r.diags.Errorf(block.Pos, "use either file= or one gltf, glb, three or obj code block", "mesh needs exactly one geometry source")
			return nil
		}
		kind := strings.ToLower(block.Lang)
		data := []byte(strings.Join(block.Raw, "\n"))
		if kind == "glb" {
			// GLB is a binary container. A text script carries its base64 bytes.
			decoded, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(string(data)), ""))
			if err != nil {
				r.diags.Errorf(block.Pos, "base64-encode the GLB bytes or use a gltf fence for JSON", "invalid glb block: %v", err)
				return nil
			}
			data = decoded
		}
		read := r.opt.ReadFile
		if read != nil {
			read = func(name string) ([]byte, error) { return r.opt.ReadFile(r.assetPath(n, name)) }
		}
		parts, err := decodeModel(kind, data, read)
		if err != nil {
			r.diags.Errorf(block.Pos, "check the geometry in this code block", "invalid %s block: %v", kind, err)
		}
		return parts
	}
	if !hasFile || path == "" {
		r.diags.Errorf(n.Pos, "use mesh file=model.glb or indent a tagged geometry block", "mesh needs a geometry source")
		return nil
	}
	path = r.assetPath(n, path)
	if parts := r.models[path]; parts != nil {
		return parts
	}
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".blend" {
		r.diags.Errorf(n.Pos, `run reel import -o model.glb "your file.blend", then use mesh file=model.glb`, "a Blender project must be exported to glTF first")
		return nil
	}
	if r.opt.ReadFile == nil {
		r.diags.Errorf(n.Pos, "use a self-contained geometry block or provide a script directory", "mesh files cannot be read here")
		return nil
	}
	data, err := r.opt.ReadFile(path)
	if err != nil {
		r.diags.Errorf(n.Pos, "paths are relative to the script", "cannot load %s: %v", path, err)
		return nil
	}
	kind := "obj" // earlier Reel versions accepted an OBJ under any file extension
	switch ext {
	case ".glb", ".gltf":
		kind = ext[1:]
	case ".json":
		kind = "three"
	}
	resources := func(name string) ([]byte, error) { return r.opt.ReadFile(filepath.Join(filepath.Dir(path), name)) }
	parts, err := decodeModel(kind, data, resources)
	if err != nil {
		r.diags.Errorf(n.Pos, "check the model and its referenced resources", "cannot load %s: %v", path, err)
		return nil
	}
	if r.models == nil {
		r.models = map[string][]scene3d.ModelPart{}
	}
	r.models[path] = parts
	return parts
}

func decodeModel(kind string, data []byte, readResource func(string) ([]byte, error)) ([]scene3d.ModelPart, error) {
	switch kind {
	case "gltf", "glb":
		isBinary := bytes.HasPrefix(data, []byte("glTF"))
		if (kind == "glb") != isBinary {
			return nil, fmt.Errorf("expected %s data", kind)
		}
		return scene3d.ReadGLTF(bytes.NewReader(data), readResource)
	case "obj", "three":
		var m *scene3d.Mesh
		var err error
		if kind == "three" {
			m, err = scene3d.ReadThreeGeometry(bytes.NewReader(data))
		} else {
			m, err = scene3d.ReadOBJ(bytes.NewReader(data))
		}
		if err != nil {
			return nil, err
		}
		return []scene3d.ModelPart{{Mesh: m, Color: scene3d.NewObject(m).Color}}, nil
	default:
		return nil, fmt.Errorf("supported geometry tags are gltf, glb, three and obj")
	}
}
