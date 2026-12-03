package resolve

import (
	"strings"
	"testing"
)

func TestForwardEdgeLandmarksComposeInAnAnimatedPart(t *testing.T) {
	const src = `video "Crossing"
part connector
  landmark pin at=.25,0,0
  sphere at=.25,0,0 scale=.12
part truss extent=2
  use connector snap=station pin=pin
  callout "Joint" target=mid
  landmark station between=mid,east fraction=.25
  landmark mid intersect=west,east and=south,north
  landmark north at=0,2,0
  landmark south at=0,-2,0
  landmark west along=rail knot=1
  landmark east along=rail fraction=1
  tube name=wall path=rail radius=.06 sides=12
  path rail
    point -1.5 0 0
    point {extent} 0 0
scene frame 3s
  world
    use truss at=1,0,0 mirror=x
      pose 0s rotate=0,0,0
      pose 2s rotate=0,20,30
    use truss extent=3 at=0,-.5,0 scale=.6`
	direct := strings.Replace(src, "intersect=west,east and=south,north", "at=0,0,0", 1)
	// A midpoint of two successive midpoints independently gives the quarter point.
	direct = strings.Replace(direct, "between=mid,east fraction=.25", "between=mid,half\n  landmark half between=mid,east", 1)
	sameReferenceFrames(t, referenceWorld(t, src), referenceWorld(t, direct), 0, .6, 1.7, 3)
}

func TestEdgeLandmarkReportsInvalidConstruction(t *testing.T) {
	const scene = `video "bad edges"
scene s
  world
    landmark a at=0,0,0
    landmark b at=2,0,0
    landmark c at=1,-1,.2
    landmark d at=1,1,.2
`
	for _, tc := range []struct{ body, want string }{
		{"landmark p between=a,q", "declare \"q\""},
		{"landmark p between=a,b fraction=1.5", "fraction"},
		{"landmark p between=a", "two local landmark names"},
		{"landmark p between=a,b,d", "two local landmark names"},
		{"landmark p intersect=a,b", "needs and="},
		{"landmark p intersect=a,b and=c,d", "skew"},
		{"landmark p intersect=a,a and=c,d", "distinct endpoints"},
		{"landmark p between=a,q\n    landmark q between=p,b", "cyclic landmark reference"},
		{"landmark p intersect=p,b and=c,d", "cyclic landmark reference"},
		{"landmark p between=a,b intersect=a,b and=c,d", "unknown landmark property"},
	} {
		res := Script(scene + "    " + tc.body)
		ok := false
		for _, diag := range res.Diags {
			ok = ok || diag.Pos.Line >= 7 && strings.Contains(diag.Msg+" "+diag.Hint, tc.want)
		}
		if !ok {
			t.Errorf("%q: got %v, want positioned %q", tc.body, res.Diags, tc.want)
		}
	}
}
