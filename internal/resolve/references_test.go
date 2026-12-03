package resolve

import (
	"bytes"
	"image"
	"math"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func referenceWorld(t *testing.T, src string) *scene3d.World {
	t.Helper()
	result := Script(src)
	if result.Diags.HasErrors() {
		t.Fatalf("script: %v", result.Diags)
	}
	return result.Video.Scenes[0].World
}

func sameReferenceFrames(t *testing.T, got, want *scene3d.World, times ...float64) {
	t.Helper()
	var draw scene3d.Renderer
	for _, at := range times {
		a, b := image.NewRGBA(image.Rect(0, 0, 320, 240)), image.NewRGBA(image.Rect(0, 0, 320, 240))
		if err := draw.Draw(a, got, at); err != nil {
			t.Fatal(err)
		}
		if err := draw.Draw(b, want, at); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(a.Pix, b.Pix) {
			t.Fatalf("frames differ at %.3fs", at)
		}
	}
}

func TestNamedPathAndRimInRepeatedAnimatedParts(t *testing.T) {
	src := `video "references"
part cell
  sphere scale=.12 color=#CC3322
part elbow length=1
  callout "Outlet" target=lip offset=45,-30
  use cell follow=travel duration=1s delay=500ms
  landmark lip on=wall end=end angle=180
  tube name=wall path=travel radius=.25 sides=8 opening=180
  path travel
    point 0 0 0
    point {length} 0 0
scene test 3s
  world
    camera eye=0,0,8 target=0,0,0 orbit=12
    use elbow length=1 at=-1,.5,0
      pose 0s rotate=0,0,0
      pose 2s rotate=0,0,45
    radial count=2 axis=z at=0,-.8,0
      use elbow length=.5 at=.15,0,0`
	got := referenceWorld(t, src)
	if len(got.Objects) != 6 || len(got.Callouts) != 3 {
		t.Fatalf("objects/callouts %d/%d", len(got.Objects), len(got.Callouts))
	}
	// For a straight +X path with seam +Z, halfway round the end ring is -Z.
	// Compare an independently authored landmark and ordinary pose keys over
	// two length variants, a radial repeat and a moving enclosing placement.
	manual := strings.Replace(src, "landmark lip on=wall end=end angle=180", "landmark lip at={length},0,-.25", 1)
	manual = strings.Replace(manual, "use cell follow=travel duration=1s delay=500ms", "use cell\n    pose 500ms at=0,0,0\n    pose 1.5s at={length},0,0", 1)
	sameReferenceFrames(t, got, referenceWorld(t, manual), 0, .5, .75, 1.25, 1.5, 2)
}

func TestSnapUsesChildVariantPinAndCallerLandmark(t *testing.T) {
	src := `video "snapped pin"
part sensor offset=.25
  landmark pin at={offset},0,0
  box at={offset},0,0 scale=.1,.3,.2
  callout "Socket" target=pin offset=80,-40
part module
  use sensor offset=.5 snap=socket pin=pin at=.25,0,0 scale=2 rotate=0,0,90 mirror=x
  landmark socket at=.25,.25,0
scene test
  world
    use module at=-.75,0,0 rotate=0,0,-20
      pose 0s at=0,0,0
      pose 1s at=.2,0,0
    use module at=.75,0,0 rotate=0,0,30`
	got := referenceWorld(t, src)
	// Child pin (.5,0,0) scales, reflects and rotates to (0,-1,0).
	// Translation (.5,1.25,0) places it at socket + the authored X offset.
	manual := strings.Replace(src, "snap=socket pin=pin at=.25,0,0", "at=.5,1.25,0", 1)
	sameReferenceFrames(t, got, referenceWorld(t, manual), 0, .5, 1)
}

func TestReferenceNamesAreScopedAndValidated(t *testing.T) {
	const path = "    path travel\n      point 0 0 0\n      point 1 0 0\n"
	const part = "    part marker\n      sphere\n"
	tests := []struct{ body, problem string }{
		{path + "    landmark travel at=0,0,0\n", "duplicate reference"},
		{path + "    tube path=typo\n", "invalid path="},
		{path + "    landmark tip on=travel\n", "invalid on="},
		{"    landmark pin at=0,0,0 on=bad\n", "unknown landmark property"},
		{"    part p\n      landmark secret at=0,0,0\n    callout \"Test\" target=secret\n", "invalid target="},
		{path + "    tube name=v path=travel opening=180\n    landmark tip on=v angle=0\n", "invalid landmark"},
		{path + part + "    use marker follow=travel\n", "needs duration"},
		{path + part + "    use marker follow=travel duration=0s\n", "invalid path follower"},
		{path + "    part marker duration=1s\n      sphere\n    use marker follow=travel duration=2s\n", "invalid duration="},
		{path + part + "    use marker follow=travel duration=1s\n      pose 1s at=0,0,0\n", "cannot also have pose"},
		{part + "    landmark pin at=0,0,0\n    use marker snap=pin pin=missing\n", "invalid pin="},
		{path + part + "    landmark pin at=0,0,0\n    use marker snap=pin follow=travel duration=1s\n", "cannot be combined"},
		{part + "    landmark pin at=0,0,0\n    use marker snap=pin\n      pose 0s at=.1,0,0\n", "cannot snap part"},
		{part + "    landmark pin at=0,0,0\n    callout \"Test\" target=pin offset=one,2\n", "invalid offset="},
	}
	for _, tt := range tests {
		t.Run(tt.problem, func(t *testing.T) {
			result := Script(partWorldHeader + tt.body)
			for _, d := range result.Diags {
				if strings.Contains(d.Msg, tt.problem) && d.Pos.Line >= 4 && d.Hint != "" {
					return
				}
			}
			t.Fatalf("wanted positioned %q, got %v", tt.problem, result.Diags)
		})
	}
}

func TestLegacyPartPropsWinOverPlacementModifiers(t *testing.T) {
	const src = `video "existing prop names"
part dot follow=1 duration=2s delay=2s snap=3 pin=4
  sphere at={follow},{snap},{pin}
scene s
  world
    use dot follow=2 duration=7s delay=3s snap=1 pin=0`
	w := referenceWorld(t, src)
	if len(w.Objects) != 1 || w.Objects[0].At != (scene3d.Vec{X: 2, Y: 1}) {
		t.Fatalf("props lost: %+v", w.Objects)
	}
}

func TestRotatingSnappedPinStaysOnTarget(t *testing.T) {
	src := `video "Dial"
part pointer
  landmark hole at=-.5,0,0
  callout "Pivot" target=hole
part mount
  landmark axle at=.75,.25,0
  use pointer snap=axle pin=hole scale=2 mirror=x
    pose 0s rotate=0,0,0
    pose 1s rotate=0,0,120
scene dial
  world
    use mount rotate=0,0,30`
	got := referenceWorld(t, src)
	want := referenceWorld(t, `video "Fixed expected pivot"
part mount
  landmark axle at=.75,.25,0
  callout "Pivot" target=axle
scene dial
  world
    use mount rotate=0,0,30`)
	if len(got.Callouts) != 1 {
		t.Fatal("missing pivot callout")
	}
	sameReferenceFrames(t, got, want, 0, .125, .25, .5, .75, 1)
}

func TestCameraBindsNestedMovingReference(t *testing.T) {
	const src = `video "tracked lens"
part carrier
  box at=.25,0,0 color=#664488
  landmark tip at=.25,0,0
part rig
  use carrier as=car at=.25,.5,0
    pose 0s at=0,0,0
    pose 2s at=1,0,0
scene s 2s
  world
    camera follow=FOLLOW eye=0,0,5 target=0,0,0
    use rig as=machine rotate=0,0,90 at=1,0,0
    landmark fixed at=-.25,.125,0
    sphere at=-.9,.15,0 color=#883344 scale=.25`
	tests := []struct {
		name   string
		target func(float64) scene3d.Vec
	}{
		{"machine.car.tip", func(t float64) scene3d.Vec { return scene3d.Vec{X: .5, Y: .5 + t/2} }},
		{"machine.car", func(t float64) scene3d.Vec { return scene3d.Vec{X: .5, Y: .25 + t/2} }},
		{"machine", func(float64) scene3d.Vec { return scene3d.Vec{X: 1} }},
		{"fixed", func(float64) scene3d.Vec { return scene3d.Vec{X: -.25, Y: .125} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := referenceWorld(t, strings.Replace(src, "FOLLOW", tt.name, 1))
			if w.CameraAnchor == nil {
				t.Fatal("camera lost selected instance")
			}
			for _, at := range []float64{0, .25, .875, 1.5, 2} {
				want := *w
				want.CameraAnchor = nil
				target := tt.target(at)
				want.Camera.Target = target
				want.Camera.Eye = scene3d.Vec{X: target.X, Y: target.Y, Z: target.Z + 5}
				sameReferenceFrames(t, w, &want, at)
			}
		})
	}
}

func TestCameraReferenceErrorsAndPrivateInstances(t *testing.T) {
	const names = "    part marker\n      sphere\n      landmark tip at=0,0,0\n    part assembly\n      use marker as=child\n"
	tests := []struct{ body, problem string }{
		{"    use marker as=x\n    use marker as=x\n", "duplicate reference"},
		{"    use marker as=x\n    landmark x at=0,0,0\n", "duplicate reference"},
		{"    use marker as=bad.name\n", "invalid as="},
		{"    use assembly\n    camera follow=child.tip\n", "unknown instance or landmark"},
		{"    radial count=2\n      use marker as=x\n    camera follow=x\n", "unknown instance or landmark"},
		{"    use assembly as=m\n    camera follow=m.child.missing\n", "unknown instance or landmark"},
	}
	for _, tt := range tests {
		ds := Script(partWorldHeader + names + tt.body).Diags
		found := false
		for _, d := range ds {
			found = found || strings.Contains(d.Msg+d.Hint, tt.problem) && d.Pos.Line >= 4
		}
		if !found {
			t.Errorf("expected %q for %s, got %v", tt.problem, tt.body, ds)
		}
	}
}

func TestProjectedLabelAndCameraCanShareAnExportedMovingLandmark(t *testing.T) {
	got := referenceWorld(t, `video "track"
part tracer
  landmark tip at=.13,0,0
  sphere scale=.2
part leads
  path wire
    point -1 0 0
    point 0 .7 -.2
    point 1 0 .3
  landmark dock along=wire fraction=1
  use tracer snap=dock
  use tracer as=pulse follow=wire duration=2s
scene example
  world
    callout "Signal" target=rig.pulse.tip
    camera follow=rig.pulse.tip eye=1,.3,5 fov=31 orbit=15
    use leads as=rig rotate=5,10,20 scale=1.3`)
	for _, at := range []float64{0, 1.7, .8, 2} {
		tips := got.CalloutTips(800, 540, at)
		if len(tips) != 1 || math.Hypot(tips[0].X-400, tips[0].Y-270) > 1e-8 {
			t.Fatalf("projected landmark at %.2f: %+v", at, tips)
		}
	}
}
