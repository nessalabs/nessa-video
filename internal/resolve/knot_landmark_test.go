package resolve

import (
	"strings"
	"testing"
)

// The same authored joint remains seated while the other spans change length.
// Both the center and the point on the back wall have independent coordinates.
func TestKnotLandmarksKeepInteriorJointOnMesh(t *testing.T) {
	const source = `video "joint"
part socket
  landmark mount at=.2,0,0
  sphere at=.2,0,0 scale=.12
part elbow bend=1
  path bore
    point -2 0 0
    point 0 .5 0
    point {bend} 1.6 0
  tube name=pipe path=bore radius=.25 sides=20 opening=140
  landmark center along=bore knot=2
  landmark seat on=pipe knot=2 angle=180
  use socket snap=seat pin=mount
  callout "Center" target=center
  callout "Seat" target=seat
scene joints
  world
    use elbow
    use elbow bend=3.1 at=0,-2,0 rotate=8,4,15 mirror=x`
	manual := strings.Replace(source, "along=bore knot=2", "at=0,.5,0", 1)
	manual = strings.Replace(manual, "on=pipe knot=2 angle=180", "at=0,.5,-.25", 1)
	sameReferenceFrames(t, referenceWorld(t, source), referenceWorld(t, manual), 0, .5)
}

func TestMalformedKnotLandmarkIsRejected(t *testing.T) {
	const scene = `video "invalid joint"
scene test
  world
    path bore
      point 0 0 0
      point 1 1 0
    tube name=pipe path=bore
    landmark joint `
	for _, spec := range []string{"along=bore knot=0", "along=bore knot=3", "along=bore knot=1.7",
		"along=bore knot=1 fraction=.5", "on=pipe knot=0", "on=pipe knot=3", "on=pipe knot=1 end=end"} {
		if !Script(scene + spec).Diags.HasErrors() {
			t.Errorf("accepted %s", spec)
		}
	}
}
