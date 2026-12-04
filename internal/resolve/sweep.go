package resolve

import "github.com/nessalabs/nessa-video/scene3d"

func (p worldProps) resolveSweep(refs localReferences) []scene3d.Object {
	p.keys("name path up material color texture inspect description")
	p.uniqueProps()
	path := refs.paths[refs.lookup(p, "path", "path")]
	if path == nil {
		return nil
	}
	outer, holes, ok := p.outlineRows()
	if !ok {
		return nil
	}
	up := p.vec("up", scene3d.Vec{})
	if _, set := p.Prop("up"); set && up == (scene3d.Vec{}) {
		p.bad("up", "give a nonzero direction across the start of the path")
		return nil
	}
	m, err := path.Sweep(outer, holes, up)
	if err != nil {
		p.r.diags.Errorf(p.Pos, "check the profile rings and starting up direction", "invalid sweep: %v", err)
		return nil
	}
	return []scene3d.Object{p.pathObject(m)}
}
