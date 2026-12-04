package resolve

import (
	"fmt"
	"strings"
	"testing"
)

func TestInlineTubeSharesPathGeometryAndRim(t *testing.T) {
	const prefix = `video "Sleeve"
part elbow bend=.25
  landmark lip on=wall knot=2 angle=180
  callout "Rim" target=lip offset=24,-30
`
	const tube = "  tube name=wall radius=.13 sides=12 opening=160"
	const points = "    point -.8 -.2 0\n    point 0 {bend} .1\n    point .8 .3 0\n"
	const scene = `scene revolve 1s
  world style=studio
    camera eye=0,1,4 orbit=9
    use elbow bend=.42
    use elbow at=1.2,0,0 rotate=0,15,0
`
	named := referenceWorld(t, prefix+"  path bore\n"+points+tube+" path=bore\n"+scene)
	inline := referenceWorld(t, prefix+tube+"\n"+points+scene)
	sameReferenceFrames(t, named, inline, 0, .25, .75)
	for _, test := range []struct{ source, want string }{
		{"  path bore\n" + points + tube + " path=bore\n" + points, "two path sources"},
		{tube + "\n", "tube needs a path"},
		{tube + "\n    point 0 0 0\n", "invalid path"},
		{tube + "\n    point x 0 0\n", "invalid point coordinate"},
		{tube + "\n    sphere\n", "unknown path row"},
	} {
		r := Script(prefix + test.source + scene)
		if !r.Diags.HasErrors() || !strings.Contains(fmt.Sprint(r.Diags), test.want) {
			t.Errorf("expected %q: %v", test.want, r.Diags)
		}
	}
}
