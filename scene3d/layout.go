package scene3d

import (
	"fmt"
	"math"
)

// LayoutGroup identifies one authored object or assembly in a world.
// All draw objects belonging to that assembly refer to the same group.
type LayoutGroup struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Label string `json:"label"`
}

// ProjectedGroup is the visible portion of a group's projected bounds, in
// viewport pixels measured from the top left. Visibility is "in-frame",
// "partial", or "offscreen". Bounds reporting does not test occlusion.
type ProjectedGroup struct {
	LayoutGroup
	X, Y, W, H float64
	Visibility string
	Contents   []InstanceCount // leaf placements, grouped when a component was requested
	Children   []LayoutGroup   // immediate child assemblies available to inspect
}

// LayoutProjector caches immutable mesh bounds for repeated timeline samples.
// It projects only the eight corners of each local box and clips edges at the
// camera's near plane. It does not allocate an image or rasterize triangles.
type LayoutProjector struct {
	local map[*Mesh]box3
}

type box3 struct{ min, max Vec }

func (p *LayoutProjector) localBox(mesh *Mesh) box3 {
	if b, ok := p.local[mesh]; ok {
		return b
	}
	point := mesh.vertices[mesh.faces[0][0]].Position
	b := box3{point, point}
	// Ignore unused vertices from authoring tools. Only referenced positions
	// can contribute pixels, however far from the origin the mesh was modeled.
	for _, f := range mesh.faces {
		for _, idx := range f {
			q := mesh.vertices[idx].Position
			b.min = Vec{min(b.min.X, q.X), min(b.min.Y, q.Y), min(b.min.Z, q.Z)}
			b.max = Vec{max(b.max.X, q.X), max(b.max.Y, q.Y), max(b.max.Z, q.Z)}
		}
	}
	p.local[mesh] = b
	return b
}

type box2 struct{ left, top, right, bottom float64 }

func emptyBox2() box2 { return box2{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)} }
func (b *box2) include(x, y float64) {
	b.left = min(b.left, x)
	b.right = max(b.right, x)
	b.top = min(b.top, y)
	b.bottom = max(b.bottom, y)
}
func (b box2) hasArea() bool { return b.right > b.left && b.bottom > b.top }

type projectedBounds struct {
	bounds  box2
	clipped bool
}

func (p *LayoutProjector) view(w *World, width, height int, seconds float64) (view, float64, error) {
	if width <= 0 || height <= 0 || !representable(seconds) || seconds < 0 {
		return view{}, 0, fmt.Errorf("projection needs a positive viewport and a finite nonnegative time")
	}
	if err := w.validate(); err != nil {
		return view{}, 0, err
	}
	if p.local == nil {
		p.local = make(map[*Mesh]box3)
	}
	t := w.PoseTime(seconds)
	return w.view(width, height, t), t, nil
}

func (p *LayoutProjector) include(g *projectedBounds, o *Object, camera view, t, gravity float64, width, height int) {
	if len(o.Mesh.faces) == 0 || o.hidden(t) {
		return
	}
	projected, nearClipped := p.localBox(o.Mesh).project(o, camera, t, gravity)
	g.clipped = g.clipped || nearClipped || projected.left < 0 || projected.top < 0 || projected.right > float64(width) || projected.bottom > float64(height)
	clipped := box2{max(0, projected.left), max(0, projected.top), min(float64(width), projected.right), min(float64(height), projected.bottom)}
	if clipped.hasArea() {
		g.bounds.include(clipped.left, clipped.top)
		g.bounds.include(clipped.right, clipped.bottom)
	}
}

func (g projectedBounds) row(meta LayoutGroup) ProjectedGroup {
	row := ProjectedGroup{LayoutGroup: meta, Visibility: "offscreen"}
	if b := g.bounds; b.hasArea() {
		row.X, row.Y, row.W, row.H = b.left, b.top, b.right-b.left, b.bottom-b.top
		row.Visibility = "in-frame"
		if g.clipped {
			row.Visibility = "partial"
		}
	}
	return row
}

// Project samples the same scene pose and camera as Draw. Each renderable
// without an authored LayoutGroup is reported as an individual mesh.
func (p *LayoutProjector) Project(w *World, width, height int, seconds float64) ([]ProjectedGroup, error) {
	camera, t, err := p.view(w, width, height, seconds)
	if err != nil {
		return nil, err
	}
	type group struct {
		meta LayoutGroup
		projectedBounds
	}
	var groups []group
	indices := map[*LayoutGroup]int{}
	for i := range w.Objects {
		o := &w.Objects[i]
		index, exists := indices[o.LayoutGroup]
		if !exists || o.LayoutGroup == nil {
			index = len(groups)
			var meta LayoutGroup
			if o.LayoutGroup != nil {
				indices[o.LayoutGroup] = index
				meta = *o.LayoutGroup
			} else {
				meta = LayoutGroup{fmt.Sprintf("3d/mesh-%d", i+1), "mesh", o.Inspect}
				if meta.Label == "" {
					meta.Label = "mesh"
				}
			}
			groups = append(groups, group{meta: meta, projectedBounds: projectedBounds{bounds: emptyBox2()}})
		}
		p.include(&groups[index].projectedBounds, o, camera, t, w.Gravity, width, height)
	}
	out := make([]ProjectedGroup, 0, len(groups))
	for _, g := range groups {
		out = append(out, g.row(g.meta))
	}
	return out, nil
}

func (box box3) project(o *Object, camera view, t, gravity float64) (box2, bool) {
	at, rot := o.pose(t, gravity)
	scale := o.scaleAt(t)
	transform := basis{rot.x.mul(scale.X), rot.y.mul(scale.Y), rot.z.mul(scale.Z)}
	var corners [8]Vec
	result := emptyBox2()
	nearClipped := false
	include := func(pt Vec) {
		s := camera.project(cameraVertex{p: pt})
		result.include(s.x, s.y)
	}
	for i := range corners {
		p := box.min
		if i&1 != 0 {
			p.X = box.max.X
		}
		if i&2 != 0 {
			p.Y = box.max.Y
		}
		if i&4 != 0 {
			p.Z = box.max.Z
		}
		p = camera.cameraPoint(transform.apply(p).add(at))
		corners[i] = p
		if p.Z >= near {
			include(p)
		} else {
			nearClipped = true
		}
		// A set bit connects this corner to an earlier neighbor on that axis.
		for axis := 1; axis <= 4; axis <<= 1 {
			if i&axis == 0 {
				continue
			}
			q := corners[i^axis]
			if (q.Z < near) == (p.Z < near) {
				continue
			}
			hit := q.add(p.sub(q).mul((near - q.Z) / (p.Z - q.Z)))
			hit.Z = near
			include(hit)
		}
	}
	return result, nearClipped
}
