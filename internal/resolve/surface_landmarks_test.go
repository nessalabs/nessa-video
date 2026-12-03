package resolve

import (
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestMeshLandmarksMatchExplicitPointsInNestedShot(t *testing.T) {
	const src = `video "Indexed"
part board
  landmark midpoint on=plate edge=2,3 fraction=.25
  landmark front on=plate bounds=1,.5,1
  landmark corner on=plate vertex=3
  landmark face on=plate triangle=1 weights=.25,.25,.5
  mesh name=plate at=1,2,3 rotate=0,0,90 scale=2,3,.5
    FENCEobj
    v 0 0 0
    v 2 0 0
    v 0 2 0
    f 1 2 3
    FENCE
part station
  use board as=fixture scale=.25 mirror=x
scene survey 2s
  world
    use station as=rig
      pose 0s rotate=0,0,0
      pose 2s rotate=0,30,0
    camera follow=rig.fixture.midpoint eye=.35,.3,6.5 orbit=10
    callout "Edge" target=rig.fixture.midpoint
    callout "Bounds" target=rig.fixture.front
    callout "Vertex" target=rig.fixture.corner
    callout "Face" target=rig.fixture.face`
	indexed := strings.ReplaceAll(src, "FENCE", "```")
	literal := strings.NewReplacer(
		"on=plate edge=2,3 fraction=.25", "at=-.5,5,3",
		"on=plate bounds=1,.5,1", "at=-2,6,3",
		"on=plate vertex=3", "at=-5,2,3",
		"on=plate triangle=1 weights=.25,.25,.5", "at=-2,3,3",
	).Replace(indexed)
	got := referenceWorld(t, indexed)
	if len(got.Objects) != 1 || len(got.Callouts) != 4 {
		t.Fatalf("expected one shared mesh and four targets: %d, %d", len(got.Objects), len(got.Callouts))
	}
	sameReferenceFrames(t, got, referenceWorld(t, literal), 0, .71, 1.83, 2)
}

func TestBoundsOfMultiMaterialLoftAndNamedPrimitive(t *testing.T) {
	const src = `video "Painted housing"
part housing
  loft name=case sides=8 at=.25,.25,.5
    section -1 1 .5
    section 1 1 .5
    paint angle=0,180 color=#FFE010
  box name=key scale=.2,.3,.4 at=.2,.1,.4
  landmark overall on=case bounds=0,1,.5
  landmark center on=key bounds=center
  landmark surfaceFace on=case surface=2 triangle=1
  callout "Extent" target=overall
  callout "Key" target=center
scene s
  world
    use housing`
	w := referenceWorld(t, src)
	if len(w.Objects) != 3 {
		t.Fatalf("expected two painted surfaces and one box, got %d objects", len(w.Objects))
	}
	manual := strings.NewReplacer("on=case bounds=0,1,.5", "at=-.75,.75,.5", "on=key bounds=center", "at=.2,.1,.4").Replace(src)
	sameReferenceFrames(t, w, referenceWorld(t, manual), 0)
	for _, s := range []struct{ find, replacement, message string }{
		{"surface=2 triangle=1", "triangle=1", "surface index"},
		{"surface=2 triangle=1", "surface=8 vertex=1", "invalid surface="},
		{"surface=2 triangle=1", "surface=2 edge=1,3 fraction=1.2", "invalid fraction="},
		{"surface=2 triangle=1", "surface=2 vertex=0", "invalid vertex="},
		{"on=key bounds=center", "on=key edge=1,7", "invalid edge="},
		{"on=key bounds=center", "on=key bounds=center vertex=1", "invalid vertex="},
		{"on=key bounds=center", "on=key bounds=0,1,1.2", "invalid bounds="},
		{"box name=key", "box name=key spin=0,8,0", "static surface"},
		{"box name=key", "box name=case", "duplicate reference"},
	} {
		r := Script(strings.Replace(src, s.find, s.replacement, 1))
		if !r.Diags.HasErrors() {
			t.Fatalf("accepted %s", s.replacement)
		}
		found := false
		for _, d := range r.Diags {
			found = found || strings.Contains(d.Msg+" "+d.Hint, s.message)
		}
		if !found {
			t.Fatalf("wanted %q, got %s", s.message, r.Diags)
		}
	}
}

func TestNamedPrimitiveAndTubeReuseRenderedMesh(t *testing.T) {
	r := referenceWorld(t, `video "Machine"
scene s
  world
    box name=frame
    path axis
      point -1 0 0
      point 1 0 0
    tube name=rod path=axis radius=.2 sides=16
    landmark end on=rod end=end angle=180
    landmark firstEdge on=rod edge=1,2
    landmark rodTip on=rod bounds=1,.5,.5
    landmark face on=frame triangle=2
    camera follow=firstEdge`)
	if len(r.Objects) != 2 || r.Objects[0].Mesh != scene3d.Primitive("box") || r.CameraAnchor == nil {
		t.Fatal("lost or duplicated reference geometry")
	}
}

func TestNamedGLTFResolvesSurfaceIndicesAfterNodeTransforms(t *testing.T) {
	// Both glTF nodes draw the unit XY triangle. The second node is shifted
	// three units before the Reel-level scale, rotation and translation.
	const gltf = `{"asset":{"version":"2.0"},"scenes":[{"nodes":[0,1]}],"nodes":[{"mesh":0},{"mesh":0,"translation":[3,0,0]}],"meshes":[{"primitives":[{"attributes":{"POSITION":0}}]}],"buffers":[{"byteLength":36,"uri":"data:application/octet-stream;base64,AAAAAAAAAAAAAAAAAACAPwAAAAAAAAAAAAAAAAAAgD8AAAAA"}],"bufferViews":[{"buffer":0,"byteLength":36}],"accessors":[{"bufferView":0,"componentType":5126,"count":3,"type":"VEC3"}]}`
	const src = `video "Mesh anchors"
scene s
  world
    mesh name=shelf file=fixture.gltf scale=2,3,1 rotate=0,0,90 at=.5,.4,0
    landmark inner on=shelf surface=2 triangle=1 weights=.25,.5,.25
    landmark center on=shelf bounds=center
    callout "Socket" target=inner
    callout "Extent" target=center
    camera eye=0,5,12 target=0,5,0`
	files := moduleFiles(map[string]string{"fixture.gltf": gltf}, nil)
	result := ScriptWith(src, files)
	if result.Diags.HasErrors() {
		t.Fatal(result.Diags)
	}
	direct := strings.NewReplacer("on=shelf surface=2 triangle=1 weights=.25,.5,.25", "at=-.25,7.4,0", "on=shelf bounds=center", "at=-1,4.4,0").Replace(src)
	expected := ScriptWith(direct, files)
	if expected.Diags.HasErrors() {
		t.Fatal(expected.Diags)
	}
	sameReferenceFrames(t, result.Video.Scenes[0].World, expected.Video.Scenes[0].World, 0)
}
