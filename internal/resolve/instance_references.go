package resolve

import (
	"fmt"
	"strings"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

// Keep only explicitly named instances. Descendants are shared between equal
// part variants. Cameras and annotations resolve only their selected chains at compile time.
type namedInstance struct {
	frame    *scene3d.Placement
	pins     map[string]scene3d.Vec
	children map[string]namedInstance
}

func (refs localReferences) collectInstances(r *resolver, n *script.Node, dst *map[string]namedInstance, src map[string]namedInstance) {
	for name, instance := range src {
		if _, duplicate := (*dst)[name]; duplicate || refs.names[name] != nil {
			r.diags.Errorf(n.Pos, "choose a unique reference and instance name in this body", "duplicate reference %q", name)
			continue
		}
		if *dst == nil {
			*dst = make(map[string]namedInstance)
		}
		(*dst)[name] = instance
	}
}

func (refs localReferences) anchor(selector string, instances map[string]namedInstance) (*scene3d.Object, error) {
	anchor, _, err := refs.anchorFrame(selector, instances)
	return anchor, err
}

// owner is the qualified instance whose local axes contain the anchor point.
func (refs localReferences) anchorFrame(selector string, instances map[string]namedInstance) (*scene3d.Object, string, error) {
	owner := selector
	parts := strings.Split(selector, ".")
	if len(parts) == 1 {
		if point, ok := refs.landmarks[parts[0]]; ok {
			anchor := scene3d.NewObject(nil)
			anchor.At = point
			return &anchor, "", nil
		}
	}
	anchor := scene3d.NewObject(nil)
	var frames []*scene3d.Placement
	for i, part := range parts {
		instance, ok := instances[part]
		if !ok && i == 0 && refs.instance != nil {
			instance, ok = refs.instance(part)
		}
		if !ok {
			return nil, "", fmt.Errorf("unknown instance or landmark %q in %q; name a use with as= or declare a landmark", part, selector)
		}
		frames = append(frames, instance.frame)
		if i == len(parts)-2 {
			if pin, ok := instance.pins[parts[i+1]]; ok {
				anchor.At = pin
				owner = strings.Join(parts[:i+1], ".")
				break
			}
		}
		instances = instance.children
	}
	for i := len(frames) - 1; i >= 0; i-- {
		placed, err := frames[i].Apply(anchor)
		if err != nil {
			return nil, "", err
		}
		anchor = placed
	}
	return &anchor, owner, nil
}

// A transfer can depend on a later sibling. Resolve named placements on demand,
// then emit their geometry exactly once in the original drawing order.
type siblingParts struct {
	parts *worldParts
	scope map[string]*script.Node
	refs  localReferences
	named map[string]*siblingPart
}

type siblingPart struct {
	node     *script.Node
	active   bool
	geometry *partGeometry
}

func (p *worldParts) siblings(children []*script.Node, scope map[string]*script.Node) *siblingParts {
	s := &siblingParts{parts: p, scope: scope, refs: p.r.localReferences(children)}
	for _, n := range children {
		if n.Kind != "use" || len(n.Args) != 1 {
			continue
		}
		alias, ok := n.Prop("as")
		def := scope[n.Args[0].Text]
		if !ok || def == nil || s.named[alias] != nil {
			continue
		}
		if _, legacy := def.Prop("as"); legacy {
			continue
		}
		if s.named == nil {
			s.named = map[string]*siblingPart{}
		}
		s.named[alias] = &siblingPart{node: n}
	}
	if s.named != nil {
		s.refs.instance = s.instance
	}
	return s
}

func (s *siblingParts) instance(name string) (namedInstance, bool) {
	entry := s.named[name]
	if entry == nil {
		return namedInstance{}, false
	}
	instance, ok := s.geometry(entry.node).instances[name]
	return instance, ok
}

func (s *siblingParts) geometry(n *script.Node) partGeometry {
	alias, _ := n.Prop("as")
	entry := s.named[alias]
	if entry == nil || entry.node != n {
		return s.parts.inScope(n, s.scope, s.refs)
	}
	if entry.active {
		s.parts.r.diags.Errorf(n.Pos, "choose an anchor independent of the moving item", "cyclic placement reference involving %q", alias)
		return partGeometry{}
	}
	if entry.geometry == nil {
		entry.active = true
		g := s.parts.inScope(n, s.scope, s.refs)
		entry.active = false
		entry.geometry = &g
	}
	return *entry.geometry
}
