package resolve

import (
	"fmt"
	"strings"

	"github.com/nessalabs/nessa-video/internal/movement"
	"github.com/nessalabs/nessa-video/scene3d"
)

func limbRole(role string) bool {
	switch role {
	case "left-arm", "right-arm", "left-hand", "right-hand", "left-leg", "right-leg", "left-shin", "right-shin", "left-foot", "right-foot":
		return true
	}
	return false
}

func motionRole(o scene3d.Object) string {
	if o.Joint != nil {
		return o.Joint.Role
	}
	return strings.TrimSpace(o.Inspect)
}

func (p worldProps) bindJoint(objects []scene3d.Object, placement *scene3d.Placement) bool {
	role, declared := p.Prop("joint")
	_, explicit := p.Prop("pivot")
	if !declared {
		if explicit {
			p.bad("pivot", "declare a joint on the same placement")
		}
		return !explicit
	}
	if _, human := movement.HumanBone(role); !human && !limbRole(role) {
		p.bad("joint", "use a humanoid bone such as leftUpperArm or a rigid limb such as left-arm")
		return false
	}
	joint := &scene3d.Joint{Role: role}
	if explicit {
		pivot := p.vec("pivot", scene3d.Vec{})
		joint.Pivot = &pivot
		var err error
		joint, err = placement.PlaceJoint(joint)
		if err != nil {
			p.bad("pivot", err.Error())
			return false
		}
	}
	for i := range objects {
		if objects[i].Joint != nil {
			p.bad("joint", "bind a limb once, on the enclosing placement or on its children")
			return false
		}
		objects[i].Joint = joint
	}
	return true
}

// Explicit pivots are in the motion's local space by this point. Legacy
// inspection labels use the combined bounds of all matching surfaces.
func motionPivots(objects []scene3d.Object) (map[string]scene3d.Vec, error) {
	pivots := make(map[string]scene3d.Vec)
	for _, o := range objects {
		j := o.Joint
		if j == nil || j.Pivot == nil {
			continue
		}
		if old, ok := pivots[j.Role]; ok && old != *j.Pivot {
			return nil, fmt.Errorf("conflicting pivots for joint %s", j.Role)
		}
		pivots[j.Role] = *j.Pivot
	}
	// A rigid hand or shoe follows its parent track. Its authored pivot
	// can supply the shared pivot when the arm or leg has none.
	for _, side := range []string{"left", "right"} {
		for _, pair := range [][2]string{{"-arm", "-hand"}, {"-leg", "-foot"}} {
			parent := side + pair[0]
			if _, ok := pivots[parent]; !ok {
				if v, ok := pivots[side+pair[1]]; ok {
					pivots[parent] = v
				}
			}
		}
	}
	type bounds struct{ lo, hi scene3d.Vec }
	implicit := make(map[string]bounds)
	for _, o := range objects {
		role := motionRole(o)
		// Legacy inspection labels never opted a rig into knee articulation.
		if o.Joint == nil && (role == "left-shin" || role == "right-shin") {
			continue
		}
		if _, ok := pivots[role]; ok || !limbRole(role) {
			continue
		}
		lo, hi, ok := scene3d.InitialBounds([]scene3d.Object{o})
		if !ok {
			continue
		}
		if prev, exists := implicit[role]; exists {
			lo = av(min(lo.X, prev.lo.X), min(lo.Y, prev.lo.Y), min(lo.Z, prev.lo.Z))
			hi = av(max(hi.X, prev.hi.X), max(hi.Y, prev.hi.Y), max(hi.Z, prev.hi.Z))
		}
		implicit[role] = bounds{lo, hi}
	}
	for role, b := range implicit {
		pivots[role] = av((b.lo.X+b.hi.X)*.5, b.hi.Y-.1*(b.hi.Y-b.lo.Y), (b.lo.Z+b.hi.Z)*.5)
	}
	return pivots, nil
}
