package resolve

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

func (q worldProps) modelPoints(dim int) []scene3d.Vec {
	var points []scene3d.Vec
	hint := "use point X Y"
	if dim == 3 {
		hint += " Z"
	}
	for _, c := range q.Children {
		if c.Kind != "point" {
			q.r.diags.Errorf(c.Pos, hint, "unexpected %s in %s", c.Kind, q.Kind)
			continue
		}
		v, ok := (worldProps{c, q.r}).coordinates(dim, hint)
		if !ok {
			continue
		}
		p := scene3d.Vec{X: v[0], Y: v[1]}
		if dim == 3 {
			p.Z = v[2]
		}
		points = append(points, p)
	}
	return points
}

func (q worldProps) modelSweep() (*scene3d.Mesh, error) {
	var profile, path []scene3d.Vec
	if q.Kind == "beam" {
		q.noChildren()
		if !q.hasAny("from") || !q.hasAny("to") {
			return nil, fmt.Errorf("beam requires from and to")
		}
		path = []scene3d.Vec{q.vec("from", scene3d.Vec{}), q.vec("to", scene3d.Vec{})}
	} else {
		points := *q.Node
		points.Children = nil
		for _, c := range q.Children {
			if c.Kind == "profile" {
				if profile != nil {
					return nil, fmt.Errorf("give one sweep profile")
				}
				child := worldProps{c, q.r}
				child.keys("")
				profile = child.modelPoints(2)
				if len(profile) < 3 {
					return nil, fmt.Errorf("profile needs three or more corners")
				}
			} else {
				points.Children = append(points.Children, c)
			}
		}
		path = (worldProps{&points, q.r}).modelPoints(3)
	}
	if q.hasAny("width height") {
		if profile != nil {
			return nil, fmt.Errorf("choose a profile or rectangular dimensions")
		}
		x := q.number("width", .1, .000001, 1e6) / 2
		y := q.number("height", 2*x, .000001, 1e6) / 2
		profile = []scene3d.Vec{{X: -x, Y: -y}, {X: x, Y: -y}, {X: x, Y: y}, {X: -x, Y: y}}
	}
	if profile != nil && q.hasAny("radius sides") {
		return nil, fmt.Errorf("radius and sides are only for round cross sections")
	}
	return scene3d.Sweep(path, profile, q.number("radius", .05, .000001, 1e6), q.sides())
}

func (p *worldParts) modelGeometry(ch *script.Node, scope map[string]*script.Node) (partGeometry, bool) {
	q := worldProps{ch, p.r}
	var mesh *scene3d.Mesh
	var err error
	keys := "at scale rotate spin bounce color surface texture release trail inspect description " + materialKeys
	switch ch.Kind {
	case "along", "scatter", "pattern":
		return p.distribute(q, scope), true
	case "box", "beveled-box":
		if ch.Kind == "box" && !q.hasAny("bevel") {
			return partGeometry{}, false
		}
		keys += " size bevel segments detail"
		q.noChildren()
		mesh, err = p.roundedBox(q)
	case "extrude":
		keys += " depth bevel twist taper steps"
		points := q.modelPoints(2)
		depth := q.number("depth", 1, .000001, 1e6)
		bevel := q.number("bevel", 0, 0, 1e6)
		if !q.hasAny("twist taper steps") {
			mesh, err = scene3d.Extrude(points, depth, bevel)
		} else if bevel != 0 {
			err = fmt.Errorf("use bevel on straight extrusions only")
		} else {
			twist := q.number("twist", 0, -36000, 36000)
			steps := max(1, int(math.Ceil(math.Abs(twist)/15)))
			if raw, ok := q.Prop("steps"); ok {
				steps, _ = strconv.Atoi(raw)
			}
			mesh, err = scene3d.ModifiedExtrude(points, depth, twist, q.number("taper", 1, .000001, 1e6), steps)
		}
	case "beam", "sweep":
		keys += " width height radius sides"
		if ch.Kind == "beam" {
			keys += " from to"
		}
		mesh, err = q.modelSweep()
	case "profile-loft":
		var sections []scene3d.ProfileSection
		for _, c := range ch.Children {
			row := *c
			row.Children = nil
			if row.Kind != "section" {
				p.r.diags.Errorf(c.Pos, "use section Z with indented point X Y rows", "unexpected profile-loft row %q", row.Kind)
				continue
			}
			v, ok := (worldProps{&row, p.r}).coordinates(1, "use section Z")
			if ok {
				sections = append(sections, scene3d.ProfileSection{Z: v[0], Points: (worldProps{c, p.r}).modelPoints(2)})
			}
		}
		mesh, err = scene3d.ProfileLoft(sections)
	default:
		return partGeometry{}, false
	}
	q.uniqueProps()
	if err != nil {
		p.r.diags.Errorf(ch.Pos, "check dimensions and profile or path points", "invalid %s: %v", ch.Kind, err)
		return partGeometry{}, true
	}
	// Charge each generated mesh once in box equivalents. A repeat may
	// construct distinct meshes, whereas placed parts share their geometry.
	if mesh == nil || (ch.Kind != "box" && ch.Kind != "beveled-box" && !p.reserve(ch, (mesh.TriangleCount()+11)/12, 1)) {
		return partGeometry{}, true
	}
	parts := []scene3d.ModelPart{{Mesh: mesh, Color: scene3d.NewObject(mesh).Color}}
	return partGeometry{objects: p.r.finishWorldObject(ch, keys, parts)}, true
}

func (p *worldParts) distribute(q worldProps, scope map[string]*script.Node) partGeometry {
	q.uniqueProps()
	q.keys(map[string]string{"along": "count align", "scatter": "count at size seed yaw variation", "pattern": ""}[q.Kind])
	rows, body := *q.Node, *q.Node
	rows.Children, body.Children = nil, nil
	for _, c := range q.Children {
		if c.Kind == "point" && q.Kind != "scatter" {
			rows.Children = append(rows.Children, c)
		} else {
			body.Children = append(body.Children, c)
		}
	}
	count := len(rows.Children)
	if q.Kind != "pattern" {
		s, _ := q.Prop("count")
		count, _ = strconv.Atoi(s)
	}
	if count < 1 || count > instanceExpansionBudget || len(body.Children) == 0 {
		p.r.diags.Errorf(q.Pos, "indent geometry and supply a positive count or pattern points", "empty or oversized %s", q.Kind)
		return partGeometry{}
	}
	children := p.children(&body, scope, nil)
	if !p.reserve(q.Node, count, len(children.objects)) {
		return partGeometry{}
	}
	frames, err := q.modelFrames(&rows, count)
	if err != nil {
		p.r.diags.Errorf(q.Pos, "check path, dimensions and placement values", "invalid %s: %v", q.Kind, err)
		return partGeometry{}
	}
	g := partGeometry{objects: make([]scene3d.Object, 0, count*len(children.objects))}
	for _, f := range frames {
		g.objects = p.appendPlaced(g.objects, children.objects, f, q.Node)
		if g.objects == nil {
			return partGeometry{}
		}
		g.children = append(g.children, children.children...)
	}
	return g
}

func (q worldProps) modelFrames(rows *script.Node, count int) ([]*scene3d.Placement, error) {
	if q.Kind == "along" {
		return scene3d.AlongPath((worldProps{rows, q.r}).modelPoints(3), count, q.flag("align"))
	}
	if q.Kind == "pattern" {
		return q.patternFrames(rows.Children)
	}
	at := q.vec("at", scene3d.Vec{})
	size := q.vec("size", scene3d.Vec{X: 1, Z: 1})
	if min(size.X, size.Y, size.Z) < 0 || size == (scene3d.Vec{}) {
		return nil, fmt.Errorf("scatter needs nonnegative extents with at least one positive size")
	}
	var seed uint64
	if s, ok := q.Prop("seed"); ok {
		var err error
		seed, err = strconv.ParseUint(s, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("seed must be an unsigned integer")
		}
	}
	rng := rand.New(rand.NewPCG(seed, 2))
	draw := func() float64 { return 2*rng.Float64() - 1 }
	yaw := q.number("yaw", 0, 0, 360)
	variation := q.number("variation", 0, 0, .999)
	frames := make([]*scene3d.Placement, count)
	for i := range frames {
		pos := scene3d.Vec{X: at.X + draw()*size.X/2, Y: at.Y + draw()*size.Y/2, Z: at.Z + draw()*size.Z/2}
		f, err := scene3d.NewPlacement(pos, scene3d.Vec{Y: yaw * draw()}, 1+variation*draw(), "")
		if err != nil {
			return nil, err
		}
		frames[i] = f
	}
	return frames, nil
}
