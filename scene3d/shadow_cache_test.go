package scene3d

import (
	"bytes"
	"testing"
)

func TestShadowCacheMatchesFreshRendererAfterEditsAndSeeks(t *testing.T) {
	w := NewWorld()
	w.Style = Studio
	w.Camera = Camera{Eye: Vec{2, 3, 4.5}, Target: Vec{Y: .25}, FOV: 38}
	w.ShadowSpan, w.ShadowSoftness = 4, .28
	floor := NewObject(Primitive("box"))
	floor.Scale, floor.At = Vec{8, .1, 8}, Vec{Y: -.05}
	block := NewObject(Primitive("box"))
	block.At = Vec{X: -.32, Y: .6}
	ball := NewObject(Primitive("sphere"))
	ball.Scale, ball.At, ball.Spin = Vec{.8, .45, .35}, Vec{X: .8, Y: .45}, Vec{Z: 43}
	w.Objects = []Object{floor, block, ball}
	reused := &Renderer{}
	compare := func(tag string, sec float64) {
		t.Helper()
		fresh := &Renderer{CutX: reused.CutX}
		want, got := studioFrame(t, fresh, w, sec), studioFrame(t, reused, w, sec)
		if !bytes.Equal(want.Pix, got.Pix) {
			t.Fatalf("%s: cached and fresh shadows differ", tag)
		}
	}
	compare("initial", 0)
	compare("warm", .5)
	if len(reused.staticShadows.depth) == 0 {
		t.Fatal("static caster layer never captured")
	}
	compare("scrub backwards", .25)
	w.Objects[1].At.Y += .21
	compare("move cached caster", .75)
	w.Objects[1].Mesh = Primitive("sphere")
	compare("replace cached mesh", .75)
	w.Objects[0].Scale = Vec{5, .12, 4.5}
	compare("rescale floor", .32)
	w.Light = Vec{.64, 1, -.3}
	w.Camera.Target.X = .6
	compare("relight and reframe", .21)
	w.ShadowSoftness = .01
	compare("blend hard and soft maps", 0)
	compare("warm blended maps", .5)
	cut := .4
	reused.CutX = &cut
	compare("cross section", .1)
	reused.CutX = nil
	w.ShadowSoftness = 0
	compare("point light", .26)
	compare("warm point light", .42)
	w.Objects = w.Objects[:2]
	compare("remove animated caster", 0)
}
