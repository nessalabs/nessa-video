package resolve

import (
	"fmt"
	"strings"

	"github.com/nessalabs/nessa-video/internal/movement"
	"github.com/nessalabs/nessa-video/scene3d"
)

var humanDurations = map[string]float64{
	"wave": 2.2, "punch": 1.45, "drink": 3, "breathe": 4,
	"point": 1.8, "listen": 2.6, "peek": 2.4, "high-five": 1.6,
	"push-door": 2.5, "open-door": 2.5, "open-cabinet": 2.5, "sit": 2, "eat": 3,
	"stairs-up": 3, "stairs-down": 3,
}

// New actions are scoped to the full skeleton. Existing unqualified profiles
// retain their original selection of rigid or articulated rigs.
var scopedDurations = map[string]float64{
	"joy": 2.5, "sadness": 2.5, "fear": 2.5, "anger": 2.5, "surprise": 2.5, "affection": 2.5,
	"vault": 1.6, "precision-jump": 1.6, "backflip": 1.65,
	"karate": 2.4, "taekwondo": 2.4, "shoot": 2, "archery": 3,
	"salsa": 6.4, "salsa-follow": 6.4, "embrace": 3.6, "slow-dance": 4.8,
}

func humanProfile(raw string) (string, bool) {
	return strings.CutPrefix(raw, "human.")
}

func hasHumanoid(objects []scene3d.Object) bool {
	for _, o := range objects {
		if o.Joint != nil {
			if _, ok := movement.HumanBone(o.Joint.Role); ok {
				return true
			}
		}
	}
	return false
}

func (p *worldParts) humanMotion(q worldProps, actions []movement.Action, shape partGeometry, start, blend float64) partGeometry {
	fail := func(err error) partGeometry {
		p.r.diags.Errorf(q.Pos, "bind a single standing humanoid under motion, for example asset mannequin", "%s", err)
		return partGeometry{}
	}
	if !hasHumanoid(shape.objects) {
		return fail(fmt.Errorf("%s requires a humanoid rig", q.Args[0].Text))
	}
	piv, err := motionPivots(shape.objects)
	if err != nil {
		return fail(err)
	}
	face := false
	talking := q.Args[0].Text == "human.talk"
	jaw := false
	for _, obj := range shape.objects {
		if obj.Joint != nil {
			jaw = jaw || obj.Joint.Role == "jaw"
			face = face || movement.IsFaceBone(obj.Joint.Role)
		}
	}
	if talking && !face && !jaw {
		return fail(fmt.Errorf("human.talk needs a jaw or face rig such as asset performer"))
	}
	joints := movement.RigBones(face)
	rest := map[string][3]float64{}
	var head []scene3d.Object
	for _, b := range joints {
		rest[b.Name] = b.Rest
		if v, ok := piv[b.Name]; ok {
			rest[b.Name] = [3]float64{v.X, v.Y, v.Z}
		}
	}
	for _, o := range shape.objects {
		if o.Joint == nil {
			continue
		}
		if _, ok := movement.HumanBone(o.Joint.Role); !ok {
			return fail(fmt.Errorf("mixed humanoid and rigid joint %s", o.Joint.Role))
		}
		if o.Joint.Role == "head" {
			head = append(head, o)
		}
	}
	scale := 1.
	if _, ok := q.Prop("stature"); ok {
		_, hi, valid := scene3d.InitialBounds(head)
		if !valid || hi.Y <= 0 {
			return fail(fmt.Errorf("stature requires head geometry above the floor"))
		}
		scale = q.number("stature", 1.8, .1, 10) / hi.Y
	}
	base, err := scene3d.NewPlacement(q.vec("at", scene3d.Vec{}), q.vec("rotate", scene3d.Vec{}), scale, "")
	if err != nil {
		return fail(err)
	}
	// A separate outer frame scales both bone offsets and animated translation.
	base, err = base.WithPoses([]scene3d.PoseKey{{}})
	if err != nil {
		return fail(err)
	}
	tracks, err := movement.Sequence(actions, rest, blend, instanceExpansionBudget-p.r.generatedInstances)
	if err != nil {
		return fail(err)
	}
	frames := map[string]*scene3d.Placement{}
	for _, b := range joints {
		raw := tracks[b.Name]
		if len(raw) == 0 {
			continue
		}
		if !p.reserve(q.Node, len(raw), 1) {
			return partGeometry{}
		}
		v := rest[b.Name]
		if !movement.SolvedLeg(b.Name) && b.Parent != "" {
			parent := rest[b.Parent]
			for j := range v {
				v[j] -= parent[j]
			}
		}
		keys := make([]scene3d.PoseKey, len(raw))
		for i, k := range raw {
			keys[i] = scene3d.PoseKey{Seconds: start + k.Time, At: av(k.X, k.Y, k.Z), Rotate: av(k.Pitch, k.Yaw, k.Roll)}
		}
		pl, err := scene3d.NewPlacement(av(v[0], v[1], v[2]), scene3d.Vec{}, 1, "")
		if err != nil {
			return fail(err)
		}
		if talking && movement.SpeechRole(b) {
			pl = pl.WithChannel(b.Name)
		}
		frames[b.Name], err = pl.WithPoses(keys)
		if err != nil {
			return fail(err)
		}
	}
	// Recenter each mesh once. Each link then advances from the parent pivot
	// to the child pivot. Leg solutions are already in model space.
	for i, o := range shape.objects {
		role := "hips"
		if o.Joint != nil {
			role = o.Joint.Role
		}
		v := rest[role]
		offset, err := scene3d.NewPlacement(av(-v[0], -v[1], -v[2]), scene3d.Vec{}, 1, "")
		if err != nil {
			return fail(err)
		}
		o, err = offset.Apply(o)
		if err != nil {
			return fail(err)
		}
		for role != "" {
			b, _ := movement.HumanBone(role)
			pl := frames[role]
			if pl == nil {
				return fail(fmt.Errorf("missing track for %s", role))
			}
			o, err = pl.Apply(o)
			if err != nil {
				return fail(err)
			}
			if movement.SolvedLeg(role) || b.Parent == "" {
				break
			}
			role = b.Parent
		}
		shape.objects[i], err = base.Apply(o)
		if err != nil {
			return fail(err)
		}
	}
	return shape
}
