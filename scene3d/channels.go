package scene3d

import "slices"

// WithChannel identifies a local track whose timing is known only after
// the timeline is planned. The ordinary keys remain the unbound fallback.
func (p *Placement) WithChannel(name string) *Placement {
	q := *p
	q.channel = name
	return &q
}

// WithPoseTracks binds shared, validated keys once per channel. Path copying
// preserves the source world when a second plan uses different timings.
func (w *World) WithPoseTracks(tracks map[string][]PoseKey) (*World, error) {
	channels := map[string][]PoseKey{}
	for name, keys := range tracks {
		p, err := (&Placement{}).WithPoses(keys)
		if err != nil {
			return nil, err
		}
		channels[name] = p.keys
	}
	var bind func(*Placement) *Placement
	bind = func(p *Placement) *Placement {
		if p == nil {
			return nil
		}
		inner := bind(p.inner)
		keys, ok := channels[p.channel]
		if !ok && p.inner == inner {
			return p
		}
		q := *p
		q.inner = inner
		if ok {
			q.keys = keys
		}
		return &q
	}
	result := *w
	result.Objects = slices.Clone(w.Objects)
	for i, o := range result.Objects {
		result.Objects[i].placement = bind(o.placement)
	}
	return &result, nil
}
