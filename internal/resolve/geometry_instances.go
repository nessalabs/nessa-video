package resolve

import (
	"fmt"
	"strconv"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

// The simplifier indexes alternatives by mesh identity. Keep adaptive
// meshes distinct from pinned meshes even when their samples coincide.
type boxSpec struct {
	size     scene3d.Vec
	bevel    float64
	segments int
	detail   string
}

func (p *worldParts) roundedBox(q worldProps) (*scene3d.Mesh, error) {
	spec := boxSpec{
		size:     q.vec("size", scene3d.Vec{X: 1, Y: 1, Z: 1}),
		bevel:    q.number("bevel", .05, 0, 1e6),
		segments: 4,
	}
	if raw, ok := q.Prop("segments"); ok {
		spec.segments, _ = strconv.Atoi(raw)
		if spec.segments < 1 || spec.segments > 32 {
			return nil, fmt.Errorf("segments must be an integer from 1 to 32")
		}
	}
	detail, specified := q.Prop("detail")
	switch {
	case !specified:
		if p.r.budgeted {
			spec.detail = "budget"
		}
	case detail == "low":
		spec.segments = 1
	case detail == "auto":
		spec.detail = "auto"
	case detail != "high":
		return nil, fmt.Errorf("detail must be low, high or auto")
	}
	if spec.segments == 1 {
		spec.detail = ""
	}
	return p.boxMesh(q.Node, spec)
}

func (p *worldParts) boxMesh(n *script.Node, spec boxSpec) (*scene3d.Mesh, error) {
	r := p.r
	if mesh := r.beveledBoxes[spec]; mesh != nil {
		return mesh, nil
	}
	// Six square grids with two triangles per cell cost one box per cell.
	side := 2*spec.segments + 1
	if !p.reserve(n, side*side, 1) {
		return nil, nil
	}
	mesh, err := scene3d.BeveledBox(spec.size, spec.bevel, spec.segments)
	if err != nil {
		return nil, err
	}
	if spec.detail != "" {
		lowSpec := spec
		lowSpec.segments, lowSpec.detail = 1, ""
		low, err := p.boxMesh(n, lowSpec)
		if err != nil || low == nil {
			return nil, err
		}
		if r.architectureLOD == nil {
			r.architectureLOD = map[*scene3d.Mesh]architectureDetail{}
		}
		r.architectureLOD[mesh] = architectureDetail{low: low, first: true, auto: spec.detail == "auto"}
	}
	if r.beveledBoxes == nil {
		r.beveledBoxes = map[boxSpec]*scene3d.Mesh{}
	}
	r.beveledBoxes[spec] = mesh
	return mesh, nil
}

func (q worldProps) patternFrames(rows []*script.Node) ([]*scene3d.Placement, error) {
	frames := make([]*scene3d.Placement, len(rows))
	for i, row := range rows {
		point := worldProps{row, q.r}
		point.propertyKeys("rotate scale mirror")
		point.uniqueProps()
		coords := *row
		coords.Props = nil
		v, ok := (worldProps{&coords, q.r}).coordinates(3, "use point X Y Z")
		if !ok {
			return nil, fmt.Errorf("invalid pattern point %d", i+1)
		}
		mirror, given := row.Prop("mirror")
		if given && mirror == "" {
			point.bad("mirror", "use x, y or z")
		}
		frame, err := scene3d.NewPlacement(scene3d.Vec{X: v[0], Y: v[1], Z: v[2]}, point.vec("rotate", scene3d.Vec{}), point.number("scale", 1, .000001, 1e6), mirror)
		if err != nil {
			return nil, fmt.Errorf("point %d: %w", i+1, err)
		}
		frames[i] = frame
	}
	return frames, nil
}
