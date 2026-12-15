package resolve

import (
	"strings"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

type anchorBounds struct{ lo, hi scene3d.Vec }

func (b anchorBounds) center() scene3d.Vec {
	return scene3d.Vec{X: (b.lo.X + b.hi.X) / 2, Y: (b.lo.Y + b.hi.Y) / 2, Z: (b.lo.Z + b.hi.Z) / 2}
}

func (p *worldParts) register(n *script.Node, name string, b anchorBounds) {
	if !identifierRE.MatchString(name) {
		p.r.diags.Errorf(n.Pos, "use an identifier such as shelf", "invalid anchor %q", name)
	} else if _, ok := p.anchors[name]; ok {
		p.r.diags.Errorf(n.Pos, "give each anchor a distinct name in this scope", "duplicate anchor %q", name)
	} else {
		p.anchors[name] = b
	}
}

func (p *worldParts) declareAnchor(n *script.Node) {
	q := worldProps{n, p.r}
	q.propertyKeys("at")
	q.uniqueProps()
	q.noChildren()
	at := q.vec("at", scene3d.Vec{})
	if name := q.partName(); name != "" {
		p.register(n, name, anchorBounds{at, at})
	}
}

func (p *worldParts) declareMaterial(n *script.Node) {
	q := worldProps{n, p.r}
	q.propertyKeys("color texture surface " + materialKeys)
	q.uniqueProps()
	q.noChildren()
	name := q.partName()
	if name == "" {
		return
	}
	if p.materials[name] != nil {
		p.r.diags.Errorf(n.Pos, "choose a unique material name", "duplicate material %q", name)
		return
	}
	q.color("color", white)
	q.texture()
	q.surface()
	q.applyMaterial(&scene3d.Object{})
	p.materials[name] = n
}

// Explicit declarations take precedence over these built-in finishes.
var materialPresets = map[string][]script.Prop{
	"brass":     {{Key: "color", Value: "#D5A854"}, {Key: "metallic", Value: ".85"}, {Key: "roughness", Value: ".3"}},
	"porcelain": {{Key: "color", Value: "#F4F0E7"}, {Key: "roughness", Value: ".18"}},
	"walnut":    {{Key: "color", Value: "#855336"}, {Key: "surface", Value: "timber"}, {Key: "roughness", Value: ".65"}},
}

// A use may have user-defined parameters with these names in older scripts.
// Keep the declared parameter binding in that case.
func (p *worldParts) position(n *script.Node, scope map[string]*script.Node) partGeometry {
	q := worldProps{n, p.r}
	if !q.hasAny("id on under attach align clearance offset material") {
		return p.geometry(n, scope)
	}
	var def *script.Node
	if n.Kind == "use" && len(n.Args) == 1 {
		def = scope[n.Args[0].Text]
	}
	cp := *n
	cp.Props = nil
	var mode, ref, id string
	var material []script.Prop
	seen := map[string]bool{}
	for _, prop := range n.Props {
		key := prop.Key
		if def != nil {
			for _, param := range def.Props {
				if k, _, _ := strings.Cut(param.Key, ":"); k == key {
					key = ""
					break
				}
			}
		}
		if n.Kind == "along" && key == "align" {
			key = ""
		}
		switch key {
		case "id":
			id = prop.Value
		case "on", "under", "attach", "align":
			if mode != "" {
				q.bad(key, "choose one placement reference")
				return partGeometry{}
			}
			mode, ref = key, prop.Value
		case "clearance", "offset":
		case "material":
			if decl := p.materials[prop.Value]; decl != nil {
				material = decl.Props
			} else if defaults, ok := materialPresets[prop.Value]; ok {
				material = defaults
			} else {
				q.bad(key, "declare this material in the enclosing world or part")
				return partGeometry{}
			}
		default:
			cp.Props = append(cp.Props, prop)
			continue
		}
		if seen[key] {
			q.bad(key, "give each placement property once")
			return partGeometry{}
		}
		seen[key] = true
	}
	if material != nil {
		for _, prop := range material {
			if _, ok := cp.Prop(prop.Key); !ok {
				cp.Props = append(cp.Props, prop)
			}
		}
	}
	if mode == "" && (seen["clearance"] || seen["offset"]) {
		p.r.diags.Errorf(n.Pos, "use on, under, attach or align", "relative placement needs a target")
		return partGeometry{}
	}
	g := p.geometry(&cp, scope)
	if len(g.objects) == 0 || (mode == "" && !seen["id"]) {
		return g
	}
	lo, hi, ok := scene3d.InitialBounds(g.objects)
	if !ok {
		return g
	}
	if mode != "" {
		name, side, explicit := strings.Cut(ref, ".")
		target, ok := p.anchors[name]
		if !ok {
			q.bad(mode, "reference a previously defined anchor or object id in this scope")
			return partGeometry{}
		}
		if !explicit {
			side = "center"
			if mode == "on" {
				side = "top"
			}
			if mode == "under" {
				side = "bottom"
			}
		}
		gap := q.number("clearance", 0, 0, 1e6)
		a, b := target.center(), (anchorBounds{lo, hi}).center()
		align := mode == "align"
		switch side {
		case "top":
			a.Y, b.Y = target.hi.Y+gap, lo.Y
			if align {
				b.Y = hi.Y
			}
		case "bottom":
			a.Y, b.Y = target.lo.Y-gap, hi.Y
			if align {
				b.Y = lo.Y
			}
		case "left":
			a.X, b.X = target.lo.X-gap, hi.X
			if align {
				b.X = lo.X
			}
		case "right":
			a.X, b.X = target.hi.X+gap, lo.X
			if align {
				b.X = hi.X
			}
		case "front":
			a.Z, b.Z = target.hi.Z+gap, lo.Z
			if align {
				b.Z = hi.Z
			}
		case "back":
			a.Z, b.Z = target.lo.Z-gap, hi.Z
			if align {
				b.Z = lo.Z
			}
		case "center":
			if gap != 0 {
				q.bad("clearance", "select a face for clearance")
			}
		default:
			q.bad(mode, "use center, top, bottom, left, right, front or back")
			return partGeometry{}
		}
		offset := q.vec("offset", scene3d.Vec{})
		delta := scene3d.Vec{X: a.X - b.X + offset.X, Y: a.Y - b.Y + offset.Y, Z: a.Z - b.Z + offset.Z}
		frame, err := scene3d.NewPlacement(delta, scene3d.Vec{}, 1, "")
		if err != nil {
			q.bad(mode, err.Error())
			return partGeometry{}
		}
		g.objects = p.appendPlaced(nil, g.objects, frame, n)
		if len(g.objects) == 0 {
			return g
		}
		lo = scene3d.Vec{X: lo.X + delta.X, Y: lo.Y + delta.Y, Z: lo.Z + delta.Z}
		hi = scene3d.Vec{X: hi.X + delta.X, Y: hi.Y + delta.Y, Z: hi.Z + delta.Z}
	}
	if seen["id"] {
		p.register(n, id, anchorBounds{lo, hi})
	}
	return g
}
