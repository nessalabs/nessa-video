package resolve

import (
	"image/color"
	"math"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

func (r *resolver) areaLight(w *scene3d.World, n *script.Node) {
	p := worldProps{n, r}
	p.noChildren()
	p.uniqueProps()
	p.propertyKeys("at aim width height power color only")
	name := p.partName()
	if name == "" {
		return
	}
	for _, l := range w.AreaLights {
		if l.Name == name {
			r.diags.Errorf(n.Pos, "give each area light a distinct name", "duplicate area light %q", name)
			return
		}
	}
	if _, set := n.Prop("at"); !set {
		r.diags.Errorf(n.Pos, "set at=x,y,z in world metres", "area light %q needs a position", name)
		return
	}
	aim, set := n.Prop("aim")
	if !set {
		r.diags.Errorf(n.Pos, "set aim= to an instance alias, inspect label or component path", "area light %q needs a target", name)
		return
	}
	target, err := w.SelectComponents(aim)
	if err != nil || len(target) != 1 {
		p.bad("aim", "choose exactly one component; disambiguate repeated parts with an alias or an exact 3d/... path")
		return
	}
	l := scene3d.AreaLight{Name: name, At: p.vec("at", scene3d.Vec{}), Aim: target[0], Color: p.color("color", color.RGBA{255, 255, 255, 255}), Width: p.number("width", 1, math.SmallestNonzeroFloat32, math.MaxFloat32), Height: p.number("height", 1, math.SmallestNonzeroFloat32, math.MaxFloat32), Power: p.number("power", 100, 0, math.MaxFloat32)}
	if only, set := n.Prop("only"); set {
		if only == "@aim" {
			l.Only = target
		} else {
			l.Only, err = w.SelectComponents(only)
			if err != nil || len(l.Only) == 0 {
				p.bad("only", "choose a receiver by alias, part name, inspect label, exact 3d/... path or @aim")
				return
			}
		}
	}
	w.AreaLights = append(w.AreaLights, l)
}
