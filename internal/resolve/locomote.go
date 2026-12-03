package resolve

import (
	"math"

	"github.com/nessalabs/nessa-video/scene3d"
)

func (p worldProps) locomote(placement *scene3d.Placement, refs localReferences) *scene3d.Placement {
	p.keys("via duration delay stride")
	p.uniqueProps()
	p.noChildren()
	path := refs.paths[refs.lookup(p, "via", "path")]
	duration, delay, ok := p.travelTiming("locomote")
	if path == nil || !ok {
		return nil
	}
	if _, ok := p.Prop("stride"); !ok {
		p.r.diags.Errorf(p.Pos, "give the distance per complete gait cycle", "locomote needs stride=")
		return nil
	}
	stride := p.number("stride", 0, 0, math.MaxFloat32)
	result, err := placement.WithLocomotion(path, duration, delay, stride)
	if err != nil {
		p.r.diags.Errorf(p.Pos, "check the path, stride and travel interval", "invalid locomotion: %v", err)
		return nil
	}
	return result
}
