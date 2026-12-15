package resolve

import (
	"fmt"
	"image/color"
	"math"
	"strconv"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

type archRole int

const (
	tile archRole = iota
	timber
	stone
	trim
	wall
	pane
	fascia
	shade
	accent
	carvedWood
	mortar
	roleCount
)

var archSurfaces = [roleCount]scene3d.Surface{scene3d.SurfaceTile, scene3d.SurfaceTimber, scene3d.SurfaceStone, scene3d.SurfaceGold, scene3d.SurfacePlaster, scene3d.SurfacePlain, scene3d.SurfaceTimber, scene3d.SurfaceTile, scene3d.SurfaceStone, scene3d.SurfaceTimber, scene3d.SurfaceStone}
var archPalettes = map[string][7]uint32{
	"newar":     {0xad5735, 0x552e23, 0xafa18f, 0xe4b455, 0xab5039, 0x2c1a18, 0xc23f2b},
	"vermilion": {0x374c51, 0xa33d29, 0xc4b9a7, 0xe8b555, 0xe9d6b3, 0x382c30, 0xa33d29},
	"jade":      {0x226560, 0x603225, 0xb8b8a9, 0xe0ae59, 0xf2e5cf, 0x20353a, 0x603225},
	"ochre":     {0xb34e30, 0x643428, 0xd8b68a, 0xf2ca82, 0xf4ddae, 0x422827, 0x643428},
	"slate":     {0x445364, 0x433935, 0x999997, 0xac9570, 0xe1dfd5, 0x263443, 0x433935},
}

type archBatch struct {
	v []scene3d.Vertex
	f [][3]int
}
type building struct {
	worldProps
	distant bool
	batches [roleCount]archBatch
}

func (p *worldParts) architecture(ch *script.Node, _ map[string]*script.Node) (partGeometry, bool) {
	var keys string
	var build func(*building)
	switch ch.Kind {
	case "hip-roof":
		keys, build = "depth rise ridge lift curve tiles courses thickness rafters finials", (*building).roof
	case "terrace":
		keys, build = "depth height steps run stair-width", (*building).terrace
	case "colonnade", "balustrade":
		keys, build = "height bays diameter", (*building).posts
	case "facade", "window", "lattice":
		keys, build = "height bays cols rows", (*building).openings
	case "streetscape":
		keys, build = "count floors depth seed", (*building).streetscape
	case "pavement", "street":
		keys, build = "depth cols rows", (*building).paving
	case "ornament":
		keys, build = "height", (*building).ornament
	default:
		return partGeometry{}, false
	}
	return p.buildArchitecture(ch, keys, build)
}

func (p *worldParts) buildArchitecture(ch *script.Node, keys string, build func(*building)) (partGeometry, bool) {
	q := worldProps{ch, p.r}
	q.keys(keys + " width at rotate scale inspect description palette tile timber stone trim wall pane fascia detail")
	q.uniqueProps()
	q.noChildren()
	pal := archPalettes["vermilion"]
	if name, ok := ch.Prop("palette"); ok {
		if v, found := archPalettes[name]; found {
			pal = v
		} else {
			q.bad("palette", "use newar, vermilion, jade, ochre or slate")
		}
	}
	var colors [roleCount]color.RGBA
	for i, key := range []string{"tile", "timber", "stone", "trim", "wall", "pane", "fascia"} {
		c := pal[i]
		colors[i] = q.color(key, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
	}
	darken := func(c color.RGBA) color.RGBA {
		return color.RGBA{uint8(float64(c.R) * .87), uint8(float64(c.G) * .87), uint8(float64(c.B) * .87), 255}
	}
	colors[shade], colors[accent] = darken(colors[tile]), darken(colors[stone])
	// Highlight exposed cuts independently of the darker structural beams.
	if ch.Kind == "pagoda" || ch.Kind == "plinth" {
		colors[accent] = darken(darken(colors[accent]))
	}
	wood := colors[timber]
	// Newly cut bevels catch the warmer colour of the surrounding finish.
	lift := func(v, gilt uint8) uint8 { return uint8(min(255, int(v)*3/2+int(gilt)/4+16)) }
	gilt := colors[trim]
	colors[carvedWood] = color.RGBA{lift(wood.R, gilt.R), lift(wood.G, gilt.G), lift(wood.B, gilt.B), 255}
	if ch.Kind == "pavement" || ch.Kind == "street" {
		// Keep weathering subtle on large fields of stone.
		c := colors[stone]
		colors[mortar] = darken(darken(darken(darken(c))))
		colors[accent] = color.RGBA{uint8(float64(c.R) * .93), uint8(float64(c.G) * .915), uint8(float64(c.B) * .89), 255}
	}
	detail, _ := ch.Prop("detail")
	if detail != "" && detail != "auto" && detail != "low" && detail != "high" {
		q.bad("detail", "use high, low or auto")
	}
	full := building{worldProps: q, distant: detail == "low"}
	build(&full)
	var coarse building
	adaptive := detail == "auto" || (detail == "" && p.r.budgeted)
	if adaptive && !p.r.diags.HasErrors() {
		coarse = building{worldProps: q, distant: true}
		build(&coarse)
		if p.r.architectureLOD == nil {
			p.r.architectureLOD = map[*scene3d.Mesh]architectureDetail{}
		}
	}
	// Charge one placement per box equivalent, including custom surfaces.
	faces := 0
	for i := range full.batches {
		faces += len(full.batches[i].f) + len(coarse.batches[i].f)
	}
	if !p.reserve(ch, (faces+11)/12, 1) {
		return partGeometry{}, true
	}
	o := scene3d.NewObject(nil)
	o.At, o.Rotate, o.Scale = q.vec("at", o.At), q.vec("rotate", o.Rotate), q.vec("scale", o.Scale)
	o.SourceLine = ch.Pos.Line
	o.Inspect, _ = ch.Prop("inspect")
	o.Description, _ = ch.Prop("description")
	var g partGeometry
	for i, b := range full.batches {
		if len(b.f) == 0 {
			continue
		}
		m, err := scene3d.NewMesh(b.v, b.f)
		if err != nil {
			p.r.diags.Errorf(ch.Pos, "check dimensions", "%v", err)
			return partGeometry{}, true
		}
		if low := coarse.batches[i]; len(low.f) > 0 && (p.r.budgeted || len(low.f) < len(b.f)) {
			l, err := scene3d.NewMesh(low.v, low.f)
			if err != nil {
				p.r.diags.Errorf(ch.Pos, "check dimensions", "%v", err)
				return partGeometry{}, true
			}
			p.r.architectureLOD[m] = architectureDetail{low: l, first: len(g.objects) == 0, auto: detail == "auto"}
		}
		if p.r.budgeted && adaptive && p.r.architectureLOD != nil && p.r.architectureLOD[m].low == nil {
			// Keep a high-only material intact without changing layout indices.
			p.r.architectureLOD[m] = architectureDetail{low: m, first: len(g.objects) == 0}
		}
		o.Mesh, o.Color, o.Surface = m, colors[i], archSurfaces[i]
		if i == int(wall) && pal == archPalettes["newar"] {
			o.Surface = scene3d.SurfaceBrick
		}
		g.objects = append(g.objects, o)
	}
	return g, true
}

// Choose once after all nested placements. The eye path fits in the box
// of its keys. Keeping the full mesh anywhere near that box avoids popping.
func (p *worldParts) simplifyArchitecture(w *scene3d.World) {
	if len(p.r.architectureLOD) == 0 || w.Camera.Orbit != 0 {
		return
	}
	lo, hi := w.Camera.Eye, w.Camera.Eye
	for _, k := range w.CameraKeys {
		lo = av(min(lo.X, k.Eye.X), min(lo.Y, k.Eye.Y), min(lo.Z, k.Eye.Z))
		hi = av(max(hi.X, k.Eye.X), max(hi.Y, k.Eye.Y), max(hi.Z, k.Eye.Z))
	}
	focal := 1 / math.Tan(w.Camera.FOV*math.Pi/360)
	for i := range w.Objects {
		o := &w.Objects[i]
		d := p.r.architectureLOD[o.Mesh]
		if !d.auto || d.low.TriangleCount() >= o.TriangleCount() {
			continue
		}
		a, r, ok := o.StaticBounds()
		if !ok {
			continue
		}
		x, y, z := max(0., lo.X-a.X, a.X-hi.X), max(0., lo.Y-a.Y, a.Y-hi.Y), max(0., lo.Z-a.Z, a.Z-hi.Z)
		if math.Sqrt(x*x+y*y+z*z) > r*(1+10*focal) {
			o.Mesh = d.low
		}
	}
}
func (b *building) count(key string, def, low, high int) int {
	if raw, ok := b.Prop(key); ok {
		n, e := strconv.Atoi(raw)
		if e == nil && n >= low && n <= high {
			return n
		}
		hint := fmt.Sprintf("use a whole number from %d to %d", low, high)
		if b.Kind == "pavement" && n > high {
			hint += ", or repeat smaller pavement patches with grid, setting step and row to the patch dimensions"
		}
		b.bad(key, hint)
	}
	return def
}
func (b *building) dim(key string, def float64) float64 { return b.number(key, def, .001, 1e6) }
func av(x, y, z float64) scene3d.Vec                    { return scene3d.Vec{X: x, Y: y, Z: z} }
func (b *building) quad(r archRole, a, c, d, e scene3d.Vec) {
	g := &b.batches[r]
	i := len(g.v)
	g.v = append(g.v, scene3d.Vertex{Position: a}, scene3d.Vertex{Position: c, U: 1}, scene3d.Vertex{Position: d, U: 1, V: 1}, scene3d.Vertex{Position: e, V: 1})
	if c != d {
		g.f = append(g.f, [3]int{i, i + 1, i + 2})
	}
	if d != e {
		g.f = append(g.f, [3]int{i, i + 2, i + 3})
	}
}
func (b *building) box(r archRole, x, y, z, w, h, d float64) {
	x0, x1, y0, y1, z0, z1 := x-w/2, x+w/2, y-h/2, y+h/2, z-d/2, z+d/2
	a, c, e, f := av(x0, y0, z1), av(x1, y0, z1), av(x1, y1, z1), av(x0, y1, z1)
	g, i, j, k := av(x0, y0, z0), av(x1, y0, z0), av(x1, y1, z0), av(x0, y1, z0)
	b.quad(r, a, c, e, f)
	b.quad(r, i, g, k, j)
	b.quad(r, g, a, f, k)
	b.quad(r, c, i, j, e)
	b.quad(r, f, e, j, k)
	b.quad(r, g, i, c, a)
}
