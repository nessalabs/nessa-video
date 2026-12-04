package resolve

import (
	"math"
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

func surfaceKind(kind string) bool {
	return kind == "mesh" || kind == "loft" || kind == "lathe" || kind == "extrude" || scene3d.Primitive(kind) != nil
}

var surfaceSelectors = [...]string{"bounds", "vertex", "edge", "triangle", "rim"}

func (p worldProps) hasSurfaceSelector() bool {
	for _, key := range surfaceSelectors {
		if _, found := p.Prop(key); found {
			return true
		}
	}
	return false
}

func (p worldProps) surfaceLandmark(shape *script.Node, surfaces []scene3d.Object) (scene3d.Vec, bool) {
	if len(surfaces) == 0 {
		return scene3d.Vec{}, false // Geometry reported the construction error.
	}
	var selector, raw string
	for _, key := range surfaceSelectors {
		if value, found := p.Prop(key); found {
			if selector != "" {
				p.bad(key, "choose one of bounds, vertex, edge, triangle or rim")
				return scene3d.Vec{}, false
			}
			selector, raw = key, value
		}
	}
	if selector == "" {
		p.r.diags.Errorf(p.Pos, "use bounds=center, vertex=1, edge=1,2 or triangle=1; use rim=top on a lathe", "landmark on a shape needs a surface position")
		return scene3d.Vec{}, false
	}
	if raw, ok := p.Prop("surface"); ok {
		i, err := strconv.Atoi(raw)
		if err != nil || i < 1 || i > len(surfaces) {
			p.bad("surface", "select a one-based material surface from 1 to "+strconv.Itoa(len(surfaces)))
			return scene3d.Vec{}, false
		}
		surfaces = surfaces[i-1 : i]
	} else if selector != "bounds" && selector != "rim" && len(surfaces) > 1 {
		p.r.diags.Errorf(p.Pos, "set surface=1 through "+strconv.Itoa(len(surfaces)), "%s landmarks need a surface index on a multi-surface shape", selector)
		return scene3d.Vec{}, false
	}
	var point scene3d.Vec
	var err error
	switch selector {
	case "rim":
		p.propertyKeys("on rim angle")
		row := 0
		for _, child := range shape.Children {
			if child.Kind != "point" && child.Kind != "section" {
				continue
			}
			row++
			if name, named := child.Prop("name"); named && name == raw {
				raw = "row:" + strconv.Itoa(row)
				break
			}
		}
		point, err = surfaces[0].RimPoint(raw, p.number("angle", 0, -math.MaxFloat32, math.MaxFloat32))
	case "bounds":
		p.propertyKeys("on surface bounds")
		uvw := scene3d.Vec{X: .5, Y: .5, Z: .5}
		if raw != "center" {
			uvw = p.vec("bounds", uvw)
		}
		point, err = scene3d.BoundsPoint(surfaces, uvw)
	case "vertex":
		p.propertyKeys("on surface vertex")
		i, _ := strconv.Atoi(raw)
		point, err = surfaces[0].VertexPoint(i)
	case "edge":
		p.propertyKeys("on surface edge fraction")
		x, y, _ := strings.Cut(raw, ",")
		a, _ := strconv.Atoi(x)
		b, _ := strconv.Atoi(y)
		point, err = surfaces[0].EdgePoint(a, b, p.number("fraction", .5, 0, 1))
	case "triangle":
		p.propertyKeys("on surface triangle weights")
		i, _ := strconv.Atoi(raw)
		w := p.vec("weights", scene3d.Vec{X: 1.0 / 3, Y: 1.0 / 3, Z: 1.0 / 3})
		point, err = surfaces[0].TrianglePoint(i, w)
	}
	if err != nil {
		p.bad(selector, err.Error())
		return scene3d.Vec{}, false
	}
	return point, true
}

func (p worldProps) rimCoordinates(count int, hint string, names map[string]bool) ([]float64, bool) {
	p.propertyKeys("name")
	p.uniqueProps()
	if name, ok := p.Prop("name"); ok {
		switch {
		case !identifierRE.MatchString(name), name == "top", name == "bottom", name == "start", name == "end":
			p.bad("name", "use an identifier distinct from top, bottom, start and end")
			return nil, false
		case names[name]:
			p.bad("name", "give each rim within this shape a unique name")
			return nil, false
		}
		names[name] = true
	}
	return p.positionalCoordinates(count, hint)
}
