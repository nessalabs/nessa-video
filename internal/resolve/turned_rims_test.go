package resolve

import (
	"strings"
	"testing"
)

func TestNamedRimInPlacedAnimatedPart(t *testing.T) {
	const src = `video "Cast"
part stud
  sphere scale=.15
part cast
  lathe name=body sides=8 angle=0,180 at=1,0,0 rotate=90,0,0 scale=2,3,.5
    point .7 -.1
    point .8 0
    paint y=-.03,.03 color=#AF8A55
    point 1 .1 name=lip
  landmark seat on=body rim=lip angle=90
  use stud snap=seat
part nested
  use cast as=m mirror=x scale=.6
scene assembly 2s
  world
    use nested as=n
      pose 0s rotate=0,0,0
      pose 2s rotate=0,26,0
    callout "Edge" target=n.m.seat`
	for _, variant := range []string{src, strings.Replace(src, "sides=8", "sides=24", 1), strings.Replace(src, "point .8 0", "point .77 -.03\n    point .8 0", 1)} {
		manual := strings.Replace(variant, "on=body rim=lip angle=90", "at=3,0,.3", 1)
		sameReferenceFrames(t, referenceWorld(t, variant), referenceWorld(t, manual), 0, .7, 1.8)
	}
	for _, row := range []struct{ from, to, reason string }{
		{"rim=lip", "rim=bad", "unknown rim"},
		{"rim=lip", "rim=row:10", "unknown rim"},
		{"rim=lip", "rim=lip vertex=1", "choose one"},
		{"angle=90", "angle=212", "retained rim"},
		{"angle=90", "angle=nan", "finite number"},
		{"point .8 0", "point .8 0 name=lip", "unique name"},
		{"name=lip", "name=top", "distinct from"},
		{"point 1 .1 name=lip", "point 0 .1 name=lip", "zero-radius"},
	} {
		d := Script(strings.Replace(src, row.from, row.to, 1)).Diags
		found := false
		for _, diag := range d {
			found = found || strings.Contains(diag.Msg+" "+diag.Hint, row.reason)
		}
		if !d.HasErrors() || !found {
			t.Errorf("wanted %q for %s, got %s", row.reason, row.to, d)
		}
	}
}

func TestLoftNamedRimUsesAuthoredStationAcrossPaintCuts(t *testing.T) {
	const src = `video "Fairing"
part witness
  sphere scale=.17
part fairing
  loft name=skin sides=8
    section -.5 .8 .6
    paint z=-.4,-.2 color=#224488
    section .1 1 .5 name=waist
    paint angle=0,23 color=#445533
    section .6 .9 .6
  landmark seat on=skin rim=waist angle=90
  use witness snap=seat
scene check 1s
  world
    use fairing as=right at=.2,.3,0 mirror=x
    callout "Waist" target=right.seat`
	w := referenceWorld(t, src)
	sameReferenceFrames(t, w, referenceWorld(t, strings.Replace(src, "on=skin rim=waist angle=90", "at=0,.5,.1", 1)), 0, .6)
	for _, invalid := range []string{"rim=top", "rim=waist surface=1", "rim=row:4", "rim=absent"} {
		if !Script(strings.Replace(src, "rim=waist", invalid, 1)).Diags.HasErrors() {
			t.Errorf("accepted %s", invalid)
		}
	}
}
