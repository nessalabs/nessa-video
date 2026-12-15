package scene3d

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
	"testing"
)

// Hand-written data makes the expected glTF coordinate, byte and colour
// conventions independent from the library used to decode them.
func texturedModel(t *testing.T) (string, []byte) {
	t.Helper()
	var bin bytes.Buffer
	// Interleave positions and UVs. UVs start eight bytes before the next position.
	for _, v := range [][5]float32{{0, 0, 0, 0, 0}, {1, 0, 0, 1, 0}, {0, 1, 0, 0, 1}} {
		if err := binary.Write(&bin, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	bin.Write([]byte{0, 1, 2, 0})
	im := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	im.SetNRGBA(0, 0, color.NRGBA{14, 158, 233, 255})
	if err := png.Encode(&bin, im); err != nil {
		t.Fatal(err)
	}
	js := fmt.Sprintf(`{
		"asset":{"version":"2.0"},"scene":1,"scenes":[{},{"nodes":[0]}],
		"nodes":[{"matrix":[1,0,0,0,0,1,0,0,0,0,1,0,3,0,0,1],"children":[1]},
			{"mesh":0,"translation":[0,2,1],"scale":[-2,1,1],"rotation":[0,0,0.7071067811865476,0.7071067811865476]}],
		"meshes":[{"primitives":[{"attributes":{"POSITION":0,"TEXCOORD_1":1},"indices":2,"material":0},{"attributes":{"POSITION":0},"material":1}]}],
		"buffers":[{"byteLength":%d}],
		"bufferViews":[{"buffer":0,"byteLength":60,"byteStride":20},{"buffer":0,"byteOffset":60,"byteLength":3},{"buffer":0,"byteOffset":64,"byteLength":%d}],
		"accessors":[{"bufferView":0,"componentType":5126,"count":3,"type":"VEC3"},
			{"bufferView":0,"byteOffset":12,"componentType":5126,"count":3,"type":"VEC2"},
			{"bufferView":1,"componentType":5121,"count":3,"type":"SCALAR"}],
		"materials":[{"pbrMetallicRoughness":{"baseColorFactor":[1,0.5,0,0.4],"baseColorTexture":{"index":0,"extensions":{"KHR_texture_transform":{"texCoord":1,"offset":[0.1,0.2],"scale":[0.5,0.8]}}}}},{}],
		"textures":[{"source":0,"sampler":0}],"images":[{"bufferView":2,"mimeType":"image/png"}],"samplers":[{"wrapS":33071,"wrapT":33648}]
	}`, bin.Len(), bin.Len()-64)
	return js, bin.Bytes()
}

func testGLB(js string, bin []byte) []byte {
	var src bytes.Buffer
	src.WriteString("glTF")
	write := func(x int) { _ = binary.Write(&src, binary.LittleEndian, uint32(x)) }
	js += strings.Repeat(" ", (4-len(js)%4)%4)
	pad := (4 - len(bin)%4) % 4
	write(2)
	write(28 + len(js) + len(bin) + pad)
	write(len(js))
	src.WriteString("JSON")
	src.WriteString(js)
	write(len(bin) + pad)
	src.WriteString("BIN\x00")
	src.Write(bin)
	src.Write(make([]byte, pad))
	return src.Bytes()
}
func TestImportGLTFAndGLB(t *testing.T) {
	js, bin := texturedModel(t)
	withURI := func(uri string) string { return strings.Replace(js, `"buffers":[{`, `"buffers":[{"uri":"`+uri+`",`, 1) }
	for _, test := range []struct {
		name string
		src  []byte
		read func(string) ([]byte, error)
	}{
		{"glb", testGLB(js, bin), nil},
		{"embedded", []byte(withURI("data:application/octet-stream;base64," + base64.StdEncoding.EncodeToString(bin))), nil},
		{"external", []byte(withURI("../some%20part/model.bin")), func(s string) ([]byte, error) {
			if s != "../some part/model.bin" {
				t.Errorf("resource path %q", s)
			}
			return bin, nil
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			parts, err := ReadGLTF(bytes.NewReader(test.src), test.read)
			if err != nil {
				t.Fatal(err)
			}
			if len(parts) != 2 || parts[1].Color != (color.RGBA{255, 255, 255, 255}) {
				t.Fatalf("primitive materials %+v", parts)
			}
			p := parts[0]
			if p.Color != (color.RGBA{255, 188, 0, 255}) || p.WrapS != WrapClamp || p.WrapT != WrapMirror {
				t.Fatalf("material %+v", p)
			}
			if p.BaseColorTexture.NRGBAAt(0, 0) != (color.NRGBA{14, 158, 233, 255}) {
				t.Fatal("embedded texture lost its colour")
			}
			// Mirroring reverses triangle order, preserving the original front normal.
			vs := p.Mesh.vertices
			for i, want := range []Vec{{3, 2, 1}, {2, 2, 1}, {3, 0, 1}} {
				if delta := vs[i].Position.sub(want); delta.dot(delta) > 1e-12 || vs[i].Normal.Z < .999999 {
					t.Fatalf("corner %d: %+v", i, vs[i])
				}
			}
			if math.Abs(vs[2].U-.6) > 1e-9 || math.Abs(vs[1].V-1) > 1e-9 {
				t.Fatalf("transformed UVs: %+v", vs)
			}
		})
	}
}
func TestGLTFRejectsBrokenReferencesAndUnsupportedFeatures(t *testing.T) {
	js, bin := texturedModel(t)
	for _, tc := range []struct{ from, to, want string }{
		{`"children":[1]`, `"children":[0]`, "hierarchy"},
		{`"source":0`, `"source":88`, "image index"},
		{`"POSITION":0`, `"POSITION":99`, "accessor index"},
		{`"count":3`, `"count":99999999999`, "exceeds its buffer"},
		{`"scene":1`, `"extensionsRequired":["KHR_draco_mesh_compression"],"scene":1`, "required glTF extension"},
		{`"pbrMetallicRoughness"`, `"alphaMode":"BLEND","pbrMetallicRoughness"`, "alpha mode"},
	} {
		ch := strings.Replace(js, tc.from, tc.to, 1)
		if _, err := ReadGLTF(bytes.NewReader(testGLB(ch, bin)), nil); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v", tc.want, err)
		}
	}
	damaged := testGLB(js, bin)
	if _, err := ReadGLTF(bytes.NewReader(damaged[:len(damaged)-1]), nil); err == nil {
		t.Fatal("truncated GLB passed")
	}
	for _, uri := range []string{"https://example.com/asset", "//example.com/asset", "/absolute/model.bin", "file:///model.bin"} {
		if _, err := gltfResource(uri, func(string) ([]byte, error) { t.Fatal("unexpected file read"); return nil, nil }); err == nil {
			t.Errorf("unexpectedly loaded %q", uri)
		}
	}
}

func TestGLTFSamplerFilters(t *testing.T) {
	js, bin := texturedModel(t)
	for _, tc := range []struct {
		min, mag               int
		minNearest, magNearest bool
	}{
		{0, 0, false, false},
		{9728, 9728, true, true},
		{9729, 9729, false, false},
		{9984, 9729, true, false},
		{9985, 9728, false, true},
		{9986, 9729, true, false},
		{9987, 9729, false, false},
	} {
		s := js
		if tc.min != 0 {
			s = strings.Replace(s, `"wrapS":33071`, fmt.Sprintf(`"wrapS":33071,"minFilter":%d,"magFilter":%d`, tc.min, tc.mag), 1)
		}
		parts, err := ReadGLTF(bytes.NewReader(testGLB(s, bin)), nil)
		if err != nil {
			t.Fatal(err)
		}
		if parts[0].MinNearest != tc.minNearest || parts[0].MagNearest != tc.magNearest {
			t.Errorf("min %d mag %d: got nearest filters %v and %v", tc.min, tc.mag, parts[0].MinNearest, parts[0].MagNearest)
		}
	}
}

func TestGLTFSparseAndImplicitAccessors(t *testing.T) {
	var bin bytes.Buffer
	bin.Write([]byte{1, 2, 0, 0})
	if err := binary.Write(&bin, binary.LittleEndian, [6]float32{1, 0, 0, 0, 1, 0}); err != nil {
		t.Fatal(err)
	}
	const sparse = `,"sparse":{"count":2,"indices":{"bufferView":0,"componentType":5121},"values":{"bufferView":1}}`
	const js = `{"asset":{"version":"2.0"},"scenes":[{"nodes":[0]}],"nodes":[{"mesh":0}],
		"meshes":[{"primitives":[{"attributes":{"POSITION":0}}]}],"buffers":[{"byteLength":28}],
		"bufferViews":[{"buffer":0,"byteLength":2},{"buffer":0,"byteOffset":4,"byteLength":24}],
		"accessors":[{"componentType":5126,"count":3,"type":"VEC3"` + sparse + `}]}`
	for _, withSparse := range []bool{true, false} {
		s := js
		want := []Vec{{}, {X: 1}, {Y: 1}}
		if !withSparse {
			s = strings.Replace(s, sparse, "", 1)
			want = []Vec{{}, {}, {}}
		}
		parts, err := ReadGLTF(bytes.NewReader(testGLB(s, bin.Bytes())), nil)
		if err != nil {
			t.Fatal(err)
		}
		for i, v := range want {
			if got := parts[0].Mesh.vertices[i].Position; got != v {
				t.Errorf("sparse %v: corner %d = %v, want %v", withSparse, i, got, v)
			}
		}
	}
	for _, tc := range []struct{ from, to, want string }{
		{`"count":3`, `"count":9223372036854775807`, "expansion budget"},
		{`"count":2`, `"count":4`, "sparse count"},
		{`"count":2`, `"count":0`, "sparse count"},
		{`"buffer":0,"byteLength":2`, `"buffer":0,"byteLength":1`, "exceeds its buffer"},
		{`"buffer":0,"byteLength":2`, `"buffer":0,"byteLength":2,"byteStride":4`, "byte stride"},
		{`"byteOffset":4`, `"byteOffset":9223372036854775807`, "short buffer"},
		{`"values":{"bufferView":1`, `"values":{"bufferView":1,"byteOffset":-1`, "exceeds its buffer"},
		{`{"buffer":0,"byteOffset":4,"byteLength":24}`, "null", "buffer view"},
		{`"values":{"bufferView":1`, `"values":{"bufferView":3`, "buffer view"},
		{`"componentType":5121`, `"componentType":5126`, "unsigned"},
		{`"type":"VEC3"`, `"type":"VEC3","byteOffset":4`, "without a buffer view"},
	} {
		s := strings.Replace(js, tc.from, tc.to, 1)
		if _, err := ReadGLTF(bytes.NewReader(testGLB(s, bin.Bytes())), nil); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want error containing %q", tc.to, err, tc.want)
		}
	}
	for _, second := range []byte{1, 3} {
		b := bytes.Clone(bin.Bytes())
		b[1] = second
		if _, err := ReadGLTF(bytes.NewReader(testGLB(js, b)), nil); err == nil || !strings.Contains(err.Error(), "strictly increasing") {
			t.Errorf("sparse indices [1, %d]: %v", second, err)
		}
	}
}

func TestGLTFMaterialMaps(t *testing.T) {
	js, bin := texturedModel(t)
	a, b := strings.Index(js, `"materials":`), strings.Index(js, `"textures":`)
	js = js[:a] + `"materials":[{"pbrMetallicRoughness":{"metallicFactor":0.3,"roughnessFactor":0.4,"metallicRoughnessTexture":{"index":0,"texCoord":1}},"normalTexture":{"index":0,"texCoord":1,"scale":0.7},"occlusionTexture":{"index":0,"texCoord":1,"strength":0.8}},{}],` + js[b:]
	parts, err := ReadGLTF(bytes.NewReader(testGLB(js, bin)), nil)
	if err != nil {
		t.Fatal(err)
	}
	m := parts[0].Material
	if m == nil || m.Metallic != .3 || m.Roughness != .4 || m.NormalScale != .7 || m.OcclusionStrength != .8 ||
		m.NormalMap.Image == nil || m.NormalMap != m.MetallicRoughnessMap || m.NormalMap != m.OcclusionMap || m.NormalMap.WrapS != WrapClamp || m.NormalMap.WrapT != WrapMirror {
		t.Fatalf("incorrect glTF material %+v", m)
	}
	for _, bad := range []string{strings.Replace(js, `"texCoord":1`, `"texCoord":0`, 1), strings.Replace(js, `"strength":0.8`, `"strength":2`, 1), strings.Replace(js, `"metallicFactor":0.3`, `"metallicFactor":-1`, 1)} {
		if _, err := ReadGLTF(bytes.NewReader(testGLB(bad, bin)), nil); err == nil {
			t.Fatal("accepted invalid map", bad)
		}
	}
}
