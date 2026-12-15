package resolve

import (
	"maps"
	"math"
	"slices"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

// A socket is declared by a part. A slot supplies a replacement in the
// caller's scope. Defaults always compile in the declaring module.
type slotBindings struct {
	custom bool
	caller *worldParts
	scope  map[string]*script.Node
	fills  map[string]map[int]*script.Node
}

func (p *worldParts) bindSlots(def, call *script.Node, scope map[string]*script.Node) *slotBindings {
	var slots *slotBindings
	for _, n := range def.Children {
		if n.Kind != "socket" {
			continue
		}
		if slots == nil {
			slots = &slotBindings{caller: p, scope: scope, fills: map[string]map[int]*script.Node{}}
		}
		name := (worldProps{n, p.r}).partName()
		if slots.fills[name] != nil {
			p.r.diags.Errorf(n.Pos, "give each socket a distinct name", "duplicate socket %q", name)
		}
		slots.fills[name] = map[int]*script.Node{}
	}
	if call == nil {
		return slots
	}
	for _, n := range call.Children {
		if n.Kind != "slot" {
			continue
		}
		q := building{worldProps: worldProps{n, p.r}}
		q.propertyKeys("row gap align")
		q.uniqueProps()
		name := q.partName()
		if slots == nil || slots.fills[name] == nil {
			p.r.diags.Errorf(n.Pos, "use a socket declared by the selected part", "unknown slot %q", name)
			continue
		}
		row := q.count("row", 1, 1, 1000)
		if slots.fills[name][row] != nil {
			p.r.diags.Errorf(n.Pos, "place the contents together under one slot", "duplicate slot %q row %d", name, row)
			continue
		}
		slots.fills[name][row] = n
		slots.custom = true
	}
	return slots
}

type slotSpace struct{ width, height, depth, diameter float64 }
type slotItem struct {
	bounds  anchorBounds
	node    scene3d.LayoutNode
	objects []scene3d.Object
}

// Pack adjacent initial bounds, allowing off-centre origins, rotated parts,
// nested placements and mixed primitives. Width and depth are local X and Z.
func (p *worldParts) packSlot(n *script.Node, scope map[string]*script.Node, space slotSpace, align string) partGeometry {
	q := worldProps{n, p.r}
	gap := q.number("gap", .02, 0, 1e6)
	if a, ok := n.Prop("align"); ok {
		align = a
	}
	if align != "left" && align != "center" && align != "right" {
		p.r.diags.Errorf(n.Pos, "choose left, center or right", "invalid slot alignment %q", align)
		return partGeometry{}
	}
	body := p.children(n, scope, nil)
	items := make([]slotItem, 0, len(body.children))
	width, height, depth := 0., 0., 0.
	start := 0
	for _, node := range body.children {
		end := start + node.ObjectCount
		objects := body.objects[start:end]
		start = end
		lo, hi, ok := scene3d.InitialBounds(objects)
		if !ok {
			continue
		}
		if len(items) > 0 {
			width += gap
		}
		width += hi.X - lo.X
		depth = max(depth, hi.Z-lo.Z)
		height = max(height, hi.Y-lo.Y)
		items = append(items, slotItem{anchorBounds{lo, hi}, node, objects})
	}
	if len(items) == 0 {
		return partGeometry{}
	}
	available := space.width
	if space.diameter > 0 {
		// A centred row inside a disk must fit its narrowest corner chord.
		available = math.Sqrt(max(0, space.diameter*space.diameter-depth*depth))
	}
	if width > available+1e-6 || height > space.height+1e-6 || depth > space.depth+1e-6 {
		p.r.diags.Errorf(n.Pos, "reduce the contents, scale, or gap, or enlarge the socket", "slot %q does not fit: need %.4g × %.4g × %.4g m (width × height × depth), available %.4g × %.4g × %.4g m", q.partName(), width, height, depth, available, space.height, space.depth)
		return partGeometry{}
	}
	x := -width / 2
	switch align {
	case "left":
		x = -available / 2
	case "right":
		x = available/2 - width
	}
	var g partGeometry
	for _, item := range items {
		b := item.bounds
		delta := scene3d.Vec{X: x - b.lo.X, Y: -b.lo.Y, Z: -b.center().Z}
		move, err := scene3d.NewPlacement(delta, scene3d.Vec{}, 1, "")
		if err != nil {
			p.r.diags.Errorf(n.Pos, "use smaller contents", "invalid slot position: %v", err)
			return partGeometry{}
		}
		g.objects = p.appendPlaced(g.objects, item.objects, move, n)
		g.children = append(g.children, item.node)
		x += b.hi.X - b.lo.X + gap
	}
	return g
}

func (p *worldParts) socket(n *script.Node, scope map[string]*script.Node) partGeometry {
	q := building{worldProps: worldProps{n, p.r}}
	q.propertyKeys("at rows pitch width height depth diameter gap justify")
	q.uniqueProps()
	name := q.partName()
	rows := q.count("rows", 1, 1, 1000)
	pitch := q.number("pitch", 0, .000001, 1e6)
	at := q.vec("at", scene3d.Vec{})
	if rows > 1 && pitch <= 0 {
		p.r.diags.Errorf(n.Pos, "give the vertical distance between surfaces", "repeated socket needs pitch")
		return partGeometry{}
	}
	space := slotSpace{height: q.number("height", 1e6, .000001, 1e6)}
	if rows > 1 {
		if !q.hasAny("height") {
			space.height = pitch
		}
		if space.height > pitch+1e-6 {
			p.r.diags.Errorf(n.Pos, "use a height at most the pitch", "overlapping socket rows")
		}
	}
	if q.hasAny("diameter") {
		if q.hasAny("width depth") {
			q.bad("diameter", "choose diameter or width and depth")
		}
		space.diameter = q.dim("diameter", 1)
		space.depth = space.diameter
	} else {
		if !q.hasAny("width") || !q.hasAny("depth") {
			p.r.diags.Errorf(n.Pos, "set width and depth or diameter", "missing socket dimensions")
		}
		space.width, space.depth = q.dim("width", 1), q.dim("depth", 1)
	}
	align := "center"
	if a, ok := n.Prop("justify"); ok {
		align = a
	}
	fills := p.slots.fills[name]
	for _, i := range slices.Sorted(maps.Keys(fills)) {
		fill := fills[i]
		if i > rows {
			p.r.diags.Errorf(fill.Pos, "choose an existing row, starting at 1", "slot %q row %d exceeds %d rows", name, i, rows)
		}
	}
	var result, defaults partGeometry
	ready := false
	for i := 1; i <= rows; i++ {
		var row partGeometry
		if fill := fills[i]; fill != nil {
			row = p.slots.caller.packSlot(fill, p.slots.scope, space, "center")
		} else {
			if !ready {
				defaults = p.packSlot(n, scope, space, align)
				ready = true
			}
			row = defaults
		}
		if len(row.objects) == 0 {
			continue
		}
		if !p.reserve(n, 1, len(row.objects)) {
			return partGeometry{}
		}
		pos := at
		pos.Y += float64(i-1) * pitch
		move, err := scene3d.NewPlacement(pos, scene3d.Vec{}, 1, "")
		if err != nil {
			p.r.diags.Errorf(n.Pos, "use a smaller position", "invalid socket position: %v", err)
			return partGeometry{}
		}
		result.objects = p.appendPlaced(result.objects, row.objects, move, n)
		result.children = append(result.children, row.children...)
	}
	return result
}
