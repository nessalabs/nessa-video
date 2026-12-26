package resolve

import (
	"fmt"
	"maps"

	"github.com/nessalabs/nessa-video/internal/movement"
	"github.com/nessalabs/nessa-video/scene3d"
)

// A shin opts the actor into knee articulation. Existing rigid rigs keep
// their shared leg/foot track and can still use the foot group shorthand.
func bindGait(name string, params map[string]float64, objects []scene3d.Object, pivots map[string]scene3d.Vec, tracks movement.Tracks, footGroups bool) error {
	_, left := pivots["left-shin"]
	_, right := pivots["right-shin"]
	if !left && !right {
		return nil
	}
	if footGroups {
		return fmt.Errorf("an articulated gait uses joint=left-foot and joint=right-foot instead of foot groups")
	}
	joints := map[string][3]float64{}
	for _, o := range objects {
		if j := o.Joint; j != nil && j.Pivot != nil {
			v := *j.Pivot
			joints[j.Role] = [3]float64{v.X, v.Y, v.Z}
		}
	}
	for _, role := range []string{"left-arm", "right-arm"} {
		v := pivots[role]
		joints[role] = [3]float64{v.X, v.Y, v.Z}
	}
	gait, err := movement.CompileGait(name, params, joints)
	if err != nil {
		return fmt.Errorf("%w (bind hip, knee and ankle on both sides with explicit pivot=)", err)
	}
	maps.Copy(tracks, gait)
	// Solved tracks already translate each joint to its target.
	for _, side := range []string{"left", "right"} {
		for _, segment := range []string{"-leg", "-shin", "-foot"} {
			delete(pivots, side+segment)
		}
	}
	return nil
}
