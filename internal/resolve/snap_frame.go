package resolve

import "github.com/nessalabs/nessa-video/scene3d"

func (p worldProps) withSnap(placement *scene3d.Placement, refs localReferences, pins map[string]scene3d.Vec, hasPin, hasAim, hasToward bool) *scene3d.Placement {
	name, _ := p.Prop("snap")
	target, frame, err := refs.anchorFrame(name, nil)
	if err != nil {
		p.bad("snap", err.Error())
		return nil
	}
	childPoint := func(key string) (scene3d.Vec, bool) {
		name, _ := p.Prop(key)
		point, ok := pins[name]
		if !ok {
			p.bad(key, "choose a landmark declared directly in the part being placed")
		}
		return point, ok
	}
	var pin scene3d.Vec
	if hasPin {
		var ok bool
		if pin, ok = childPoint("pin"); !ok {
			return nil
		}
	}
	if hasAim != hasToward {
		p.r.diags.Errorf(p.Pos, "pair aim=childLandmark with toward=receiver.otherLandmark", "snap alignment needs both aim and toward")
		return nil
	}
	var align *scene3d.AxisAlignment
	if hasAim {
		aim, ok := childPoint("aim")
		if !ok {
			return nil
		}
		toward, _ := p.Prop("toward")
		point, owner, err := refs.anchorFrame(toward, nil)
		if err != nil {
			p.bad("toward", err.Error())
			return nil
		}
		if owner != frame {
			p.bad("toward", "choose a second landmark in the same rigid frame as snap")
			return nil
		}
		subtract := func(a, b scene3d.Vec) scene3d.Vec { return scene3d.Vec{X: a.X - b.X, Y: a.Y - b.Y, Z: a.Z - b.Z} }
		align = &scene3d.AxisAlignment{Child: subtract(aim, pin), Receiver: subtract(point.At, target.At)}
	}
	out, err := placement.SnapTo(*target, pin, align)
	if err != nil {
		p.r.diags.Errorf(p.Pos, "check the pin, target and direction", "cannot snap part: %v", err)
	}
	return out
}
