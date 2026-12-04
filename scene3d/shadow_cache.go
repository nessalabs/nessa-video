package scene3d

import "slices"

type casterPose struct {
	mesh      *Mesh
	at, scale Vec
	axes      basis
}

func (c casterPose) transform() basis {
	return basis{c.axes.x.mul(c.scale.X), c.axes.y.mul(c.scale.Y), c.axes.z.mul(c.scale.Z)}
}

type shadowProjection struct {
	center          Vec
	axes            basis
	scale, softness float64
}

// Seed the first frame with ordinary fixed geometry. A later call still
// verifies its transform and mesh, including after authoring edits.
func fixedCaster(o *Object) bool {
	if o.Spin != (Vec{}) || o.swing != nil || o.Bounce != 0 {
		return false
	}
	for p := o.placement; p != nil; p = p.inner {
		if len(p.keys) > 0 || p.oscillation != nil || p.follow != nil || p.receiver != nil {
			return false
		}
	}
	return true
}

// A frame starts with the depth contributed by unchanged geometry. Verify
// the actual mesh and transform before reuse: callers can mutate objects,
// seek the clock or replace a world between Draw calls.
type casterCache struct {
	projection shadowProjection
	last       []casterPose
	fixed      []bool
	depth      []float32
}

func (c *casterCache) prepare(s *shadowMap, poses []casterPose, objects []Object) []bool {
	proj := shadowProjection{s.center, s.axes, s.scale, s.softness}
	compatible := c.projection == proj && len(c.last) == len(poses)
	reuse := compatible && len(c.depth) > 0
	if reuse {
		for i, v := range poses {
			if c.fixed[i] && c.last[i] != v {
				reuse = false
				break
			}
		}
	}
	if reuse {
		c.copyMaps(s, true)
	} else {
		c.depth = c.depth[:0]
		c.fixed = slices.Grow(c.fixed[:0], len(poses))[:len(poses)]
		clear(c.fixed)
		static := false
		for i, v := range poses {
			if v.mesh == nil || compatible && c.last[i] != v || !compatible && !fixedCaster(&objects[i]) {
				continue
			}
			c.fixed[i], static = true, true
			m := v.transform()
			s.vertices = slices.Grow(s.vertices[:0], len(v.mesh.vertices))[:len(v.mesh.vertices)]
			for j, a := range v.mesh.vertices {
				s.vertices[j] = s.project(m.apply(a.Position).add(v.at))
			}
			s.castMesh(v.mesh.faces)
		}
		if static {
			n := 0
			if s.areaMix < 1 {
				n += shadowSize * shadowSize
			}
			if s.areaMix > 0 {
				n += areaSamples * areaSize * areaSize
			}
			c.depth = slices.Grow(c.depth, n)[:n]
			c.copyMaps(s, false)
		}
	}
	clear(c.last)
	c.last = append(c.last[:0], poses...)
	c.projection = proj
	return c.fixed
}

func (c *casterCache) copyMaps(s *shadowMap, restore bool) {
	rest := c.depth
	transfer := func(depth []float32) {
		if restore {
			copy(depth, rest)
		} else {
			copy(rest, depth)
		}
		rest = rest[len(depth):]
	}
	if s.areaMix < 1 {
		transfer(s.depth)
	}
	if s.areaMix > 0 {
		for i := range s.area.dirs {
			transfer(s.area.dirs[i].depth)
		}
	}
}
