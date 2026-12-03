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
	parts := strings.Split(selector, ".")
	if len(parts) == 1 {
		if point, ok := refs.landmarks[parts[0]]; ok {
			anchor := scene3d.NewObject(nil)
			anchor.At = point
			return &anchor, nil
		}
	}
	anchor := scene3d.NewObject(nil)
	var frames []*scene3d.Placement
	for i, part := range parts {
		instance, ok := instances[part]
		if !ok {
			return nil, fmt.Errorf("unknown instance or landmark %q in %q; name a use with as= or declare a landmark", part, selector)
		}
		frames = append(frames, instance.frame)
		if i == len(parts)-2 {
			if pin, ok := instance.pins[parts[i+1]]; ok {
				anchor.At = pin
				break
			}
		}
		instances = instance.children
	}
	for i := len(frames) - 1; i >= 0; i-- {
		placed, err := frames[i].Apply(anchor)
		if err != nil {
			return nil, err
		}
		anchor = placed
	}
	return &anchor, nil
}
