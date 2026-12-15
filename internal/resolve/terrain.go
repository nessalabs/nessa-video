package resolve

import (
	"fmt"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

type terrainPatch struct {
	center                  scene3d.Vec
	width, depth, relief    float64
	cells, seed, erosion    int
	branches                bool
	clearings               []meadow
	road                    []scene3d.Vec
	roadWidth, grade, lamps float64
	lake                    scene3d.Vec
	rx, rz                  float64
	view, aim               scene3d.Vec
	corridor                float64
	trees                   int
	spacing, treeHeight     float64
	grass                   color.RGBA
}
type meadow struct {
	at     scene3d.Vec
	radius float64
}

func (p *worldParts) terrain(ch *script.Node, scope map[string]*script.Node) partGeometry {
	q := building{worldProps: worldProps{ch, p.r}}
	q.keys("center width depth relief resolution seed grass inspect erosion")
	q.uniqueProps()
	t := terrainPatch{erosion: q.count("erosion", 0, 0, 32), center: q.vec("center", scene3d.Vec{}), width: q.dim("width", 100), depth: q.dim("depth", 100), relief: q.number("relief", 6, 0, 1e4), cells: q.count("resolution", 96, 8, 320), seed: q.count("seed", 1, 0, 1<<30), grass: q.color("grass", color.RGBA{93, 135, 59, 255})}
	inside := func(a scene3d.Vec) bool {
		return math.Abs(a.X-t.center.X) <= t.width/2 && math.Abs(a.Z-t.center.Z) <= t.depth/2
	}
	fail := func(n *script.Node, msg string) {
		p.r.diags.Errorf(n.Pos, "check terrain dimensions and child properties", "%s", msg)
	}
	seen := map[string]bool{}
	var sites []*script.Node
	for _, n := range ch.Children {
		b := building{worldProps: worldProps{n, p.r}}
		b.uniqueProps()
		if seen[n.Kind] && n.Kind != "clearing" {
			fail(n, "only one "+n.Kind+" per terrain")
			continue
		}
		seen[n.Kind] = true
		switch n.Kind {
		case "clearing":
			b.keys("at radius")
			a := b.vec("at", t.center)
			if !inside(a) || len(sites) >= 32 {
				fail(n, "use up to 32 clearing centres inside the terrain")
				continue
			}
			t.clearings = append(t.clearings, meadow{a, b.dim("radius", 6)})
			sites = append(sites, n)
		case "road":
			b.keys("width max-grade lamp-spacing")
			t.roadWidth = b.dim("width", 3)
			t.grade = b.number("max-grade", 25, .01, 1000)
			t.lamps = b.number("lamp-spacing", 0, 0, 1e5)
			t.road = b.modelPoints(3)
			if len(t.road) < 2 || len(t.road) > 64 {
				fail(n, "road needs 2 to 64 point X Y Z rows")
				continue
			}
			length := 0.
			for i, a := range t.road {
				if !inside(a) {
					fail(n, "road point outside terrain")
					break
				}
				if i == 0 {
					continue
				}
				prev := t.road[i-1]
				run := math.Hypot(a.X-prev.X, a.Z-prev.Z)
				if run < .001 {
					fail(n, "road points must be separated horizontally")
					break
				}
				length += run
				if slope := 100 * math.Abs(a.Y-prev.Y) / run; slope > t.grade+1e-6 {
					fail(n, fmt.Sprintf("road segment %d grade %.2f%% exceeds %.2f%%; lengthen the run or reduce the elevation change", i, slope, t.grade))
				}
			}
			if t.lamps > 0 && length/t.lamps > 512 {
				fail(n, "increase lamp-spacing to keep at most 512 pairs")
			}
		case "forest":
			b.keys("count height spacing branches")
			t.branches = b.count("branches", 0, 0, 1) == 1
			b.noChildren()
			t.trees = b.count("count", 200, 1, 5000)
			t.spacing = b.dim("spacing", 2)
			t.treeHeight = b.dim("height", 6)
		case "lake":
			b.keys("at width depth")
			b.noChildren()
			t.lake = b.vec("at", t.center)
			t.rx = b.dim("width", 16) / 2
			t.rz = b.dim("depth", 12) / 2
			if math.Abs(t.lake.X-t.center.X)+t.rx > t.width/2 || math.Abs(t.lake.Z-t.center.Z)+t.rz > t.depth/2 {
				fail(n, "lake extends outside terrain")
			}
		case "vista":
			b.keys("from to width")
			b.noChildren()
			t.view = b.vec("from", t.center)
			t.aim = b.vec("to", t.center)
			t.corridor = b.dim("width", 8)
			if !b.hasAny("from") || !b.hasAny("to") || math.Hypot(t.view.X-t.aim.X, t.view.Z-t.aim.Z) < .01 {
				fail(n, "vista needs horizontally distinct from and to coordinates")
			}
		default:
			fail(n, "expected clearing, road, forest, lake or vista")
		}
	}
	if p.r.diags.HasErrors() || !p.reserve(ch, (t.cells*t.cells+5)/6+t.trees*2+len(t.road)+1, 1) {
		return partGeometry{}
	}
	g, err := t.build(ch.Pos.Line)
	if err != nil {
		fail(ch, err.Error())
		return partGeometry{}
	}
	for i, n := range sites {
		if len(n.Children) == 0 {
			continue
		}
		site := p.children(n, scope, nil)
		move, err := scene3d.NewPlacement(t.clearings[i].at, scene3d.Vec{}, 1, "")
		if err != nil {
			fail(n, err.Error())
			continue
		}
		for _, o := range site.objects {
			obj, err := move.Apply(o)
			if err != nil {
				fail(n, err.Error())
				break
			}
			g.objects = append(g.objects, obj)
		}
	}
	return g
}

func ramp(v float64) float64            { v = min(1., max(0., v)); return v * v * (3 - 2*v) }
func mixHeight(a, b, u float64) float64 { return a + (b-a)*ramp(u) }
func segment(x, z float64, a, b scene3d.Vec) (distance, y float64) {
	dx, dz := b.X-a.X, b.Z-a.Z
	u := min(1., max(0., ((x-a.X)*dx+(z-a.Z)*dz)/(dx*dx+dz*dz)))
	return math.Hypot(x-a.X-u*dx, z-a.Z-u*dz), a.Y + (b.Y-a.Y)*u
}
func (t *terrainPatch) roadAt(x, z float64) (d, y float64) {
	d = math.Inf(1)
	for i := 1; i < len(t.road); i++ {
		delta, h := segment(x, z, t.road[i-1], t.road[i])
		if delta < d {
			d, y = delta, h
		}
	}
	return
}
func (t *terrainPatch) water(x, z float64) float64 {
	if t.rx == 0 {
		return math.Inf(1)
	}
	return math.Hypot((x-t.lake.X)/t.rx, (z-t.lake.Z)/t.rz)
}
func (t *terrainPatch) elevation(x, z float64) float64 {
	u, v := (x-t.center.X)/t.width, (z-t.center.Z)/t.depth
	edge := ramp((math.Hypot(u, v) - .255) * 4.8)
	a := float64(t.seed % 997)
	ridges := 0.
	for i := 0; i < 4; i++ {
		f := float64(int(1) << i)
		ridges += (1 - math.Abs(math.Sin(u*19*f+a)*math.Cos(v*16*f-a)+.33*math.Sin((u+v)*27*f))) / (f * math.Sqrt(f))
	}
	return t.center.Y + t.relief*((ridges-.88)*.13+edge*(.26+ridges*.68))
}
func (t *terrainPatch) shape(x, z, h float64) float64 {
	if t.corridor > 0 {
		d, y := segment(x, z, t.view, t.aim)
		h = mixHeight(math.Min(h, y-2), h, (d-t.corridor*.5)/18)
	}
	if t.rx > 0 {
		h = mixHeight(t.lake.Y-0.07, h, (t.water(x, z)-.95)/.84)
	}
	for _, c := range t.clearings {
		h = mixHeight(c.at.Y, h, (math.Hypot(x-c.at.X, z-c.at.Z)-c.radius)/max(2, c.radius*.46))
	}
	d, y := t.roadAt(x, z)
	cell := math.Hypot(t.width, t.depth) / float64(t.cells)
	return mixHeight(y, h, (d-t.roadWidth/2-cell)/max(2, cell*2))
}

// The forest and the road sample the same triangle diagonal as the visible land.
func (t *terrainPatch) build(line int) (partGeometry, error) {
	var g partGeometry
	var problem error
	rgb := func(c int) color.RGBA { return color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255} }
	put := func(m *scene3d.Mesh, c color.RGBA, label string, at, scale scene3d.Vec) {
		o := scene3d.NewObject(m)
		o.SourceLine = line
		o.Inspect = label
		o.Color = c
		o.At = at
		o.Scale = scale
		g.objects = append(g.objects, o)
	}
	batch := func(b *archBatch, c color.RGBA, label string) {
		if len(b.f) == 0 || problem != nil {
			return
		}
		var m *scene3d.Mesh
		m, problem = scene3d.NewMesh(b.v, b.f)
		if problem == nil {
			put(m, c, label, av(0, 0, 0), av(1, 1, 1))
		}
	}
	n := t.cells
	dx, dz := t.width/float64(n), t.depth/float64(n)
	x0, z0 := t.center.X-t.width/2, t.center.Z-t.depth/2
	grid := make([]scene3d.Vec, (n+1)*(n+1))
	for i := range grid {
		x, z := x0+dx*float64(i%(n+1)), z0+dz*float64(i/(n+1))
		grid[i] = av(x, t.elevation(x, z), z)
	}
	// Erode natural slopes first. Apply roads and flat lots last so these retain their grade.
	if t.erosion > 0 {
		erodeGrid(grid, n, dx, dz, t.erosion)
	}
	for i, a := range grid {
		grid[i].Y = t.shape(a.X, a.Z, a.Y)
	}
	sample := func(x, z float64) float64 {
		a, b := min(float64(n), max(0., (x-x0)/dx)), min(float64(n), max(0., (z-z0)/dz))
		i, j := min(n-1, int(a)), min(n-1, int(b))
		u, v := a-float64(i), b-float64(j)
		k := j*(n+1) + i
		if u >= v {
			return (1-u)*grid[k].Y + (u-v)*grid[k+1].Y + v*grid[k+n+2].Y
		}
		return (1-v)*grid[k].Y + (v-u)*grid[k+n+1].Y + u*grid[k+n+2].Y
	}
	var land building
	for j := range n {
		for i := range n {
			k := j*(n+1) + i
			a, b, c, d := grid[k], grid[k+n+1], grid[k+n+2], grid[k+1]
			role := tile
			avg := (a.Y + b.Y + c.Y + d.Y) / 4
			if avg > t.center.Y+.24*t.relief {
				role = timber
			}
			if avg > t.center.Y+.75*t.relief {
				role = stone
			}
			if t.erosion > 0 {
				slope := math.Hypot((a.Y-d.Y)/dx, (a.Y-b.Y)/dz)
				patch := math.Sin(a.X*.26+a.Z*.13) + math.Cos(a.Z*.37) + math.Sin(a.X*1.43-a.Z*.5)*.24
				switch {
				case role == stone && slope > 1.35+patch*.25:
					role = pane
				case role == timber && slope < .8+patch*.18:
					role = wall
				case role == tile && slope > 2.1+patch*.32:
					role = fascia
				case role == tile && patch > .62:
					role = shade
				case role == tile && patch < -.9:
					role = accent
				}
			}
			if t.water(a.X, a.Z) < 1.04 {
				role = trim
			}
			land.quad(role, a, b, c, d)
		}
	}
	if t.erosion > 0 {
		// Cluster weathered outcrops on steep slopes away from access corridors.
		rng := rand.New(rand.NewPCG(uint64(t.seed), 93))
		for range n * 4 {
			a := grid[rng.IntN(n)*(n+1)+rng.IntN(n)]
			if a.Y < t.center.Y+.21*t.relief || t.water(a.X, a.Z) < 1.1 {
				continue
			}
			if d, _ := t.roadAt(a.X, a.Z); d < 5+t.roadWidth/2 {
				continue
			}
			if t.corridor > 0 {
				if d, _ := segment(a.X, a.Z, t.view, t.aim); d < t.corridor/2+5 {
					continue
				}
			}
			skip := false
			for _, c := range t.clearings {
				if math.Hypot(a.X-c.at.X, a.Z-c.at.Z) < c.radius+5 {
					skip = true
				}
			}
			if skip {
				continue
			}
			scale := min(2., dx, dz) * (.55 + rng.Float64())
			for j := range 3 {
				x, z := a.X+float64(j)*scale*.45, a.Z+rng.Float64()*scale
				r := scale * (.8 - .17*float64(j))
				land.round(fascia, x, sample(x, z)-r*.52, z, r, r*.36, r*1.46)
			}
		}
	}
	for i, c := range []color.RGBA{t.grass, rgb(0x697383), rgb(0xeff6ff), rgb(0x997d5c), rgb(0x566c52), rgb(0xa6b2c3), rgb(0x636849), grassShade(t.grass, 1.065), grassShade(t.grass, .925)} {
		batch(&land.batches[i], c, "terrain")
	}
	if problem != nil {
		return g, problem
	}
	info := &scene3d.TerrainInfo{Width: t.roadWidth, Requested: t.trees}
	g.objects[0].Terrain = info
	if t.corridor > 0 {
		info.Vista = []scene3d.Vec{t.view, t.aim}
	}
	if t.rx > 0 {
		var lake building
		edge := func(i int) scene3d.Vec {
			a := float64(i%96) * math.Pi / 48
			return av(t.lake.X+t.rx*math.Sin(a), t.lake.Y, t.lake.Z+t.rz*math.Cos(a))
		}
		for i := range 96 {
			lake.quad(tile, t.lake, edge(i), edge(i+1), edge(i+1))
		}
		batch(&lake.batches[tile], rgb(0x2b9ea8), "lake")
	}
	var lane building
	var prevL, prevR scene3d.Vec
	next := t.lamps / 2
	for i := 1; i < len(t.road); i++ {
		a, b := t.road[i-1], t.road[i]
		vx, vz := b.X-a.X, b.Z-a.Z
		length := math.Hypot(vx, vz)
		nx, nz := -vz/length, vx/length
		info.Grade = max(info.Grade, 100*math.Abs(b.Y-a.Y)/length)
		steps := int(math.Ceil(length / max(.1, min(dx, dz)*.4)))
		if steps > 4096 || len(info.Route)+steps > 16384 {
			return g, fmt.Errorf("road too long for this grid aspect ratio")
		}
		for j := 0; j <= steps; j++ {
			if i > 1 && j == 0 {
				continue
			}
			u := float64(j) / float64(steps)
			x, z := a.X+u*vx, a.Z+u*vz
			if t.water(x, z) < 1 {
				return g, fmt.Errorf("road enters lake at %.2f, %.2f; move a waypoint", x, z)
			}
			info.Route = append(info.Route, av(x, sample(x, z)+.045, z))
			ex, ez := nx, nz
			if j == steps && i+1 < len(t.road) {
				c := t.road[i+1]
				d := math.Hypot(c.X-b.X, c.Z-b.Z)
				mx, mz := (b.Z-c.Z)/d, (c.X-b.X)/d
				den := 1 + mx*nx + mz*nz
				if den < .4 {
					return g, fmt.Errorf("road doubles back at point %d; widen the bend", i+1)
				}
				ex, ez = (nx+mx)/den, (nz+mz)/den
			}
			side := func(sign float64) scene3d.Vec {
				px, pz := x+sign*ex*t.roadWidth/2, z+sign*ez*t.roadWidth/2
				return av(px, sample(px, pz)+.045, pz)
			}
			l, r := side(-1), side(1)
			if i > 1 || j > 0 {
				lane.quad(tile, prevL, prevR, r, l)
			}
			prevL, prevR = l, r
		}
		if t.lamps > 0 {
			for ; next < info.Length+length; next += t.lamps {
				u := (next - info.Length) / length
				for _, s := range []float64{-1, 1} {
					x, z := a.X+u*vx+s*nx*(t.roadWidth/2+.24), a.Z+u*vz+s*nz*(t.roadWidth/2+.24)
					if d, _ := t.roadAt(x, z); d < t.roadWidth/2+.13 {
						continue
					}
					y := sample(x, z)
					lane.box(timber, x, y+.41, z, .09, .88, .09)
					lane.box(trim, x, y+.91, z, .22, .25, .22)
					lane.box(timber, x, y+1.06, z, .32, .06, .32)
					info.Lanterns++
				}
			}
		}
		info.Length += length
	}
	batch(&lane.batches[tile], rgb(0xbe956d), "road")
	batch(&lane.batches[timber], rgb(0x603925), "post")
	batch(&lane.batches[trim], rgb(0xffda82), "lantern")
	if t.trees == 0 {
		return g, problem
	}
	var tree building
	tree.round(timber, 0, 0, 0, .052, .023, .8)
	if t.branches {
		pineBoughs(&tree, t.seed)
	} else {
		for j := range 5 {
			h := .16 + float64(j)*.145
			tree.round(tile, 0, h, 0, .38-.056*float64(j), 0, .42-.04*float64(j))
		}
	}
	var meshes [2]*scene3d.Mesh
	for i := range meshes {
		b := tree.batches[i]
		m, err := scene3d.NewMesh(b.v, b.f)
		if err != nil {
			return g, err
		}
		meshes[i] = m
	}
	rng := rand.New(rand.NewPCG(uint64(t.seed), 89))
	buckets := map[[2]int][]scene3d.Vec{}
	for tries := 0; tries < t.trees*14 && info.Trees < t.trees; tries++ {
		x, z := x0+rng.Float64()*t.width, z0+rng.Float64()*t.depth
		h := t.treeHeight * (.57 + .72*rng.Float64())
		radius := .2 * h
		if d, _ := t.roadAt(x, z); d < t.roadWidth/2+radius+.34 {
			continue
		}
		if t.rx > 0 && t.water(x, z) < 1+radius/min(t.rx, t.rz) {
			continue
		}
		if t.corridor > 0 {
			if d, _ := segment(x, z, t.view, t.aim); d < t.corridor/2+radius {
				continue
			}
		}
		y := sample(x, z)
		if y > t.center.Y+t.relief*.37 {
			continue
		}
		ok := true
		for _, c := range t.clearings {
			if math.Hypot(x-c.at.X, z-c.at.Z) < radius+c.radius {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		k, l := int((x-x0)/t.spacing), int((z-z0)/t.spacing)
		for j := l - 1; j <= l+1 && ok; j++ {
			for i := k - 1; i <= k+1; i++ {
				for _, a := range buckets[[2]int{i, j}] {
					if math.Hypot(x-a.X, z-a.Z) < t.spacing {
						ok = false
						break
					}
				}
			}
		}
		if !ok {
			continue
		}
		at := av(x, y-.032, z)
		buckets[[2]int{k, l}] = append(buckets[[2]int{k, l}], at)
		tint := [...]int{0x244734, 0x355733, 0x44683d, 0x1e4433}
		put(meshes[0], rgb(tint[rng.IntN(len(tint))]), "pine", at, av(h, h, h))
		if t.branches {
			g.objects[len(g.objects)-1].Rotate.Y = math.Mod(x*157+z*99, 360)
		}
		put(meshes[1], rgb(0x55351d), "trunk", at, av(h, h, h))
		if t.branches {
			g.objects[len(g.objects)-1].Rotate.Y = g.objects[len(g.objects)-2].Rotate.Y
		}
		info.Trees++
	}
	return g, problem
}

func grassShade(c color.RGBA, k float64) color.RGBA {
	scale := func(v uint8) uint8 { return uint8(min(255., float64(v)*k)) }
	return color.RGBA{scale(c.R), scale(c.G), scale(c.B), 255}
}

// Thermal erosion transfers material across each edge once per iteration.
func erodeGrid(grid []scene3d.Vec, n int, dx, dz float64, passes int) {
	delta := make([]float64, len(grid))
	transfer := func(i, j int, run float64) {
		d := grid[i].Y - grid[j].Y
		amount := math.Copysign(.16*max(0, math.Abs(d)-.58*run), d)
		delta[i] -= amount
		delta[j] += amount
	}
	for range passes {
		clear(delta)
		for i := range grid {
			if i%(n+1) < n {
				transfer(i, i+1, dx)
			}
			if i+n+1 < len(grid) {
				transfer(i, i+n+1, dz)
			}
		}
		for i := range grid {
			grid[i].Y += delta[i]
		}
	}
}

// Tapered branch clusters around a common trunk, shared between all instances.
func pineBoughs(tree *building, seed int) {
	rng := rand.New(rand.NewPCG(uint64(seed), 23))
	for j := range 42 {
		u := float64(j) / 42
		theta := float64(j)*2.4 + rng.Float64()*.48
		x, z := math.Cos(theta), math.Sin(theta)
		y := .22 + u*.69
		length := (.18 - .14*u) * (.73 + .32*rng.Float64())
		pt := func(r, s, h float64) scene3d.Vec { return av(length*(x*r-z*s), y+h, length*(z*r+x*s)) }
		tip := pt(1, 0, -length*.35)
		root := pt(-.14, 0, .11)
		peak := pt(.55, 0, .055)
		l, r := pt(.47, .5, -.026), pt(.47, -.5, -.026)
		tree.quad(tile, root, l, peak, peak)
		tree.quad(tile, peak, l, tip, tip)
		tree.quad(tile, root, peak, r, r)
		tree.quad(tile, peak, tip, r, r)
		tree.quad(tile, root, r, tip, l)
		if j%3 == 0 {
			tree.quad(timber, pt(0, .055, 0), pt(0, -.055, 0), pt(.85, 0, -length*.39), pt(.02, 0, -.018))
		}
	}
	tree.round(tile, 0, .78, 0, .057, 0, .25)
}
