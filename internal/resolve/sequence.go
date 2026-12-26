package resolve

import (
	"github.com/nessalabs/nessa-video/internal/movement"
	"github.com/nessalabs/nessa-video/internal/script"
)

func (p *worldParts) sequence(q worldProps, scope map[string]*script.Node, start float64) partGeometry {
	q.propertyKeys("at rotate start stature blend")
	blend := q.number("blend", .32, .01, 1)
	body := *q.Node
	body.Children = nil
	var actions []movement.Action
	for _, child := range q.Children {
		if child.Kind != "motion" {
			body.Children = append(body.Children, child)
			continue
		}
		if len(child.Args) != 1 || child.Args[0].Quoted || child.With || len(child.Children) > 0 {
			q.r.diags.Errorf(child.Pos, "put the rig directly under motion sequence", "expected one motion name with controls and no children")
			return partGeometry{}
		}
		a := worldProps{child, p.r}
		a.uniqueProps()
		name, scoped := humanProfile(child.Args[0].Text)
		params, ok := p.motionParams(a, name, true, scoped)
		if !ok {
			return partGeometry{}
		}
		actions = append(actions, movement.Action{Name: name, Params: params})
	}
	if len(actions) < 2 || len(actions) > movement.MaxActions {
		q.r.diags.Errorf(q.Pos, "add motion lines alongside the rig", "motion sequence requires 2 to %d actions", movement.MaxActions)
		return partGeometry{}
	}
	shape := p.children(&body, scope, nil)
	if !p.reserve(q.Node, len(shape.objects), 1) {
		return partGeometry{}
	}
	return p.humanMotion(q, actions, shape, start, blend)
}
