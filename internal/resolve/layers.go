package resolve

import (
	"strconv"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

func (p *worldParts) stack(n *script.Node) partGeometry {
	q := worldProps{n, p.r}
	q.keys("at")
	q.uniqueProps()
	base := q.vec("at", scene3d.Vec{})
	if len(n.Children) == 0 {
		p.r.diags.Errorf(n.Pos, "indent box layers from bottom to top", "empty stack")
	}
	var g partGeometry
	for _, child := range n.Children {
		if child.Kind != "box" {
			p.r.diags.Errorf(child.Pos, "use a box with scale=width,height,depth", "stack expects box layers")
			continue
		}
		layer := worldProps{child, p.r}
		layer.propertyKeys("scale color surface texture inspect description " + materialKeys)
		objects := p.r.worldObject(child)
		if len(objects) != 1 {
			continue
		}
		o := objects[0]
		o.At = base
		o.At.Y += o.Scale.Y / 2
		base.Y += o.Scale.Y
		if _, err := scene3d.NewPlacement(o.At, scene3d.Vec{}, 1, ""); err != nil {
			q.bad("at", "stack exceeds coordinate range")
			return partGeometry{}
		}
		g.objects = append(g.objects, o)
		g.children = append(g.children, partGeometry{objects: objects}.node(child))
	}
	return g
}

// The origin is the bottom front edge. Steps ascend toward local -Z.
func (p *worldParts) stairs(n *script.Node) partGeometry {
	q := worldProps{n, p.r}
	q.keys("count at width height run color surface nosing texture inspect " + materialKeys)
	q.noChildren()
	q.uniqueProps()
	s, _ := q.Prop("count")
	count, err := strconv.Atoi(s)
	if err != nil || count < 1 {
		q.bad("count", "use a positive integer")
		return partGeometry{}
	}
	_, trim := q.Prop("nosing")
	copies := 1
	if trim {
		copies = 2
	}
	if !p.reserve(n, count, copies) {
		return partGeometry{}
	}
	base := q.vec("at", scene3d.Vec{})
	width := q.number("width", 1, .001, 1e6)
	rise := q.number("height", 1, .001, 1e6) / float64(count)
	run := q.number("run", 1, .001, 1e6) / float64(count)
	o := scene3d.NewObject(scene3d.Primitive("box"))
	o.SourceLine = n.Pos.Line
	o.Surface = q.surface()
	o.Color = q.color("color", o.Color)
	o.Texture = q.texture()
	q.applyMaterial(&o)
	o.Inspect, _ = q.Prop("inspect")
	edge := o
	edge.Color = q.color("nosing", o.Color)
	edge.Inspect = o.Inspect + "-nosing"
	edge.Scale = scene3d.Vec{X: width, Y: rise * .19, Z: run * .09}
	var g partGeometry
	for i := range count {
		depth := run * float64(count-i)
		o.Scale = scene3d.Vec{X: width, Y: rise, Z: depth}
		o.At = scene3d.Vec{X: base.X, Y: base.Y + rise*(float64(i)+.5), Z: base.Z - run*float64(i) - depth/2}
		g.objects = append(g.objects, o)
		if trim {
			edge.At = scene3d.Vec{X: base.X, Y: base.Y + rise*float64(i+1) - edge.Scale.Y/2, Z: base.Z - run*float64(i) + edge.Scale.Z/2}
			g.objects = append(g.objects, edge)
		}
	}
	return g
}
