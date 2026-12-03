package resolve

import (
	"fmt"
	"strings"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

// Landmarks are static in the declaring frame. Visit dependencies before
// caching the point, so forward declarations and long dependency chains work.
type landmarkGraph struct {
	refs   localReferences
	r      *resolver
	active map[*script.Node]bool
	done   map[*script.Node]bool
}

func (refs localReferences) resolveLandmarks(r *resolver, nodes []*script.Node) {
	if len(nodes) == 0 {
		return
	}
	g := landmarkGraph{refs, r, make(map[*script.Node]bool), make(map[*script.Node]bool)}
	for _, n := range nodes {
		g.point(n)
	}
}

func (g *landmarkGraph) point(n *script.Node) (scene3d.Vec, bool) {
	name := n.Args[0].Text
	if g.done[n] {
		v, ok := g.refs.landmarks[name]
		return v, ok
	}
	if g.active[n] {
		g.r.diags.Errorf(n.Pos, "use endpoints independent of this landmark", "cyclic landmark reference involving %q", name)
		return scene3d.Vec{}, false
	}
	g.active[n] = true
	p := worldProps{n, g.r}
	_, between := n.Prop("between")
	_, crossing := n.Prop("intersect")
	var point scene3d.Vec
	var ok bool
	if between || crossing {
		point, ok = g.derivedPoint(p, between)
	} else {
		point, ok = p.resolveLandmark(g.refs)
	}
	delete(g.active, n)
	g.done[n] = true
	if ok {
		g.refs.landmarks[name] = point
	}
	return point, ok
}

func (g *landmarkGraph) edge(p worldProps, key string) (scene3d.Segment, bool) {
	names, ok := p.Prop(key)
	if !ok {
		g.r.diags.Errorf(p.Pos, "give two comma-separated landmark names", "%s needs %s=", p.Kind, key)
		return scene3d.Segment{}, false
	}
	a, b, comma := strings.Cut(names, ",")
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	if !comma || !identifierRE.MatchString(a) || !identifierRE.MatchString(b) {
		p.bad(key, "give exactly two local landmark names, such as left,right")
		return scene3d.Segment{}, false
	}
	var points [2]scene3d.Vec
	for i, name := range [2]string{a, b} {
		target := g.refs.names[name]
		if target == nil || target.Kind != "landmark" {
			p.bad(key, fmt.Sprintf("declare %q as a landmark in this body", name))
			return scene3d.Segment{}, false
		}
		points[i], ok = g.point(target)
		if !ok {
			return scene3d.Segment{}, false
		}
	}
	return scene3d.Segment{Start: points[0], End: points[1]}, true
}

func (g *landmarkGraph) derivedPoint(p worldProps, between bool) (scene3d.Vec, bool) {
	p.uniqueProps()
	p.noChildren()
	var point scene3d.Vec
	var err error
	if between {
		p.propertyKeys("between fraction")
		edge, ok := g.edge(p, "between")
		if !ok {
			return scene3d.Vec{}, false
		}
		point, err = edge.Point(p.number("fraction", .5, 0, 1))
	} else {
		p.propertyKeys("intersect and")
		first, ok := g.edge(p, "intersect")
		if !ok {
			return scene3d.Vec{}, false
		}
		second, ok := g.edge(p, "and")
		if !ok {
			return scene3d.Vec{}, false
		}
		point, err = first.Intersection(second)
	}
	if err != nil {
		g.r.diags.Errorf(p.Pos, "check both edges in the component's 3D coordinate system", "cannot resolve landmark %q: %v", p.Args[0].Text, err)
		return scene3d.Vec{}, false
	}
	return point, true
}
