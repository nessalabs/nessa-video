package app

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/internal/render/canvas"
)

func TestGeometryFenceAndFileProduceTheSameVisibleModel(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "models"), 0700); err != nil {
		t.Fatal(err)
	}
	var data bytes.Buffer
	for _, f := range []float32{-1, -1, 0, 1, -1, 0, 0, 1, 0} {
		binary.Write(&data, binary.LittleEndian, math.Float32bits(f))
	}
	gltf := func(uri string) string {
		if uri != "" {
			uri = fmt.Sprintf(`,"uri":%q`, uri)
		}
		return fmt.Sprintf(`{"asset":{"version":"2.0"},"scenes":[{"nodes":[0]}],"nodes":[{"mesh":0}],"meshes":[{"primitives":[{"attributes":{"POSITION":0}}]}],"buffers":[{"byteLength":36%s}],"bufferViews":[{"buffer":0,"byteLength":36}],"accessors":[{"bufferView":0,"componentType":5126,"count":3,"type":"VEC3"}]}`, uri)
	}
	var glb bytes.Buffer
	js := gltf("")
	js += strings.Repeat(" ", (4-len(js)%4)%4)
	binLen := data.Len()
	glb.WriteString("glTF")
	for _, n := range []uint32{2, uint32(12 + 8 + len(js) + 8 + binLen), uint32(len(js))} {
		binary.Write(&glb, binary.LittleEndian, n)
	}
	glb.WriteString("JSON")
	glb.WriteString(js)
	binary.Write(&glb, binary.LittleEndian, uint32(binLen))
	glb.WriteString("BIN\x00")
	glb.Write(data.Bytes())
	cv, err := canvas.New()
	if err != nil {
		t.Fatal(err)
	}
	app := Stills{Dir: dir, Raster: cv, Measure: cv}
	frame := func(t *testing.T, src string) []byte {
		t.Helper()
		img, rep, err := app.RenderAt("video \"mesh\"\n  size 160x120\nscene test 1s\n  world\n    camera eye=0,0,4\n    "+src, 0)
		if err != nil {
			t.Fatal(rep.Diags, err)
		}
		if img.RGBAAt(80, 60) == img.RGBAAt(0, 0) {
			t.Fatal("mesh absent from frame")
		}
		return img.Pix
	}
	write := func(t *testing.T, name string, b []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(t, "models/data.bin", data.Bytes())
	write(t, "script-relative.bin", data.Bytes())
	fence := strings.Repeat("`", 3)
	for _, tc := range []struct {
		name, tag, inline string
		file              []byte
	}{
		{"part.gltf", "gltf", gltf("script-relative.bin"), []byte(gltf("data.bin"))},
		{"part.glb", "glb", base64.StdEncoding.EncodeToString(glb.Bytes()), glb.Bytes()},
		{"part.obj", "obj", "v -1 -1 0\nv 1 -1 0\nv 0 1 0\nf 1 2 3", nil},
		{"part.json", "three", `{"attributes":{"position":[-1,-1,0,1,-1,0,0,1,0]}}`, nil},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			if tc.file == nil {
				tc.file = []byte(tc.inline)
			}
			write(t, "models/"+tc.name, tc.file)
			file := frame(t, "mesh file=models/"+tc.name+" color=#09AD67")
			block := frame(t, "mesh color=#09AD67\n      "+fence+tc.tag+"\n        "+strings.ReplaceAll(tc.inline, "\n", "\n        ")+"\n      "+fence)
			if !bytes.Equal(file, block) {
				t.Fatal("identical model rendered differently from file and fence")
			}
		})
	}
}

func TestMeshReportsInvalidSourceAtTheFence(t *testing.T) {
	fence := strings.Repeat("`", 3)
	for _, bad := range []string{"mesh file=x.obj\n      " + fence + "obj\nv 0 0 0\n      " + fence, "mesh\n      " + fence + "glb\n        !!!\n      " + fence, "mesh\n      " + fence + "gltf\n        {}\n      " + fence, "mesh\n      " + fence + "python\n      " + fence} {
		rep := Check("video \"t\"\nscene s\n  world\n    " + bad)
		if rep.OK || len(rep.Diags) == 0 || rep.Diags[0].Pos.Line != 5 || rep.Diags[0].Hint == "" {
			t.Fatal(bad, rep.Diags)
		}
	}
}
