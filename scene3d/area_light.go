package scene3d

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
)

// AreaLight is a world-space rectangular emitter. Aim tracks the center of
// one placed component. Only limits direct illumination to selected descendants.
type AreaLight struct {
	Name                 string
	At                   Vec
	Color                color.RGBA
	Width, Height, Power float64
	Aim                  ComponentRange
	Only                 []ComponentRange
}

func (l *AreaLight) validate(n int) error {
	validRange := func(s ComponentRange) bool { return s.First >= 0 && s.Count > 0 && s.First <= n-s.Count }
	if l.Name == "" || !l.At.valid() || l.Color.A != 255 || !representable(l.Power) || l.Power < 0 || !representable(l.Width) || l.Width <= 0 || !representable(l.Height) || l.Height <= 0 || !validRange(l.Aim) {
		return fmt.Errorf("area light %q needs a name, finite position, opaque color, positive rectangle size, nonnegative power and valid aim component", l.Name)
	}
	for _, s := range l.Only {
		if !validRange(s) {
			return fmt.Errorf("area light %q has an invalid receiver range", l.Name)
		}
	}
	return nil
}

func (l *AreaLight) includes(i int) bool {
	return len(l.Only) == 0 || slices.ContainsFunc(l.Only, func(s ComponentRange) bool { return s.First <= i && i < s.First+s.Count })
}

// Transform each mesh's local bounds into world space. The half-extent of a
// rotated box on an axis is the sum of the absolute projected half-edges.
func (l *AreaLight) target(w *World, t float64, bounds *LayoutProjector) (Vec, error) {
	var total box3
	found := false
	for _, o := range w.Objects[l.Aim.First : l.Aim.First+l.Aim.Count] {
		if len(o.Mesh.faces) == 0 {
			continue
		}
		b := bounds.localBox(o.Mesh)
		at, axes := o.pose(t, w.Gravity)
		m := (casterPose{o.Mesh, at, o.Scale, axes}).transform()
		c := at.add(m.apply(b.max.add(b.min).mul(.5)))
		h := b.max.sub(b.min).mul(.5)
		x, y, z := m.x.mul(h.X), m.y.mul(h.Y), m.z.mul(h.Z)
		e := Vec{math.Abs(x.X) + math.Abs(y.X) + math.Abs(z.X), math.Abs(x.Y) + math.Abs(y.Y) + math.Abs(z.Y), math.Abs(x.Z) + math.Abs(y.Z) + math.Abs(z.Z)}
		box := box3{c.sub(e), c.add(e)}
		if found {
			total = mergeSurfaceBoxes(total, box)
		} else {
			total = box
			found = true
		}
	}
	if !found {
		return Vec{}, fmt.Errorf("area light %q aims at an empty mesh", l.Name)
	}
	return total.max.add(total.min).mul(.5), nil
}

type areaEmitter struct {
	points         [4]Vec
	normal, energy Vec
}

type areaSurface struct {
	view     *studioView
	eye      Vec // eye in studio coordinates
	lights   []areaEmitter
	transfer *colorTransfer
}

func (w *World) areaEmitters(t float64, studio *studioView, bounds *LayoutProjector) ([]areaEmitter, error) {
	if bounds.local == nil {
		bounds.local = make(map[*Mesh]box3)
	}
	emitters := make([]areaEmitter, len(w.AreaLights))
	for i, l := range w.AreaLights {
		target, err := l.target(w, t, bounds)
		if err != nil {
			return nil, err
		}
		forward := target.sub(l.At).unit()
		if forward == (Vec{}) {
			return nil, fmt.Errorf("area light %q coincides with its aim at %.3fs", l.Name, t)
		}
		// With -Z aimed forward, Blender's Y-up tracking keeps the long
		// vertical edge upright. Use X for a degenerate vertical aim.
		right := forward.cross(Vec{Y: 1}).unit()
		if right == (Vec{}) {
			right = Vec{X: 1}
		}
		up := right.cross(forward)
		e := &emitters[i]
		tr := daylightTransfer()
		e.normal = studio.local(forward)
		e.energy = Vec{tr.decode[l.Color.R], tr.decode[l.Color.G], tr.decode[l.Color.B]}.mul(l.Power / (4 * math.Pi * math.Pi))
		for j := range e.points {
			x, y := l.Width*.25, l.Height*.25
			if j&1 == 0 {
				x = -x
			}
			if j&2 == 0 {
				y = -y
			}
			e.points[j] = studio.local(l.At.add(right.mul(x)).add(up.mul(y)))
		}
	}
	return emitters, nil
}

// Stored separately from the sun shadow and daylight pass so an existing
// shadow can never extinguish an unrelated local emitter.
type areaRGB [3]uint16

func (f *fragmentShader) areaResponse(x, y int, u, v, q float64, base color.RGBA) areaRGB {
	s := f.paint.area
	if s == nil {
		return areaRGB{}
	}
	p := s.eye.sub(s.view.ray(x, y).mul(1 / q))
	n := f.a.studioNormal.add(f.dnB.mul(u)).add(f.dnC.mul(v)).unit()
	var radiance Vec
	for _, e := range s.lights {
		var weight float64
		for _, point := range e.points {
			d := point.sub(p)
			dist2 := d.dot(d)
			if dist2 > 1e-12 {
				weight += max(0, n.dot(d)) * max(0, -e.normal.dot(d)) / (dist2 * dist2)
			}
		}
		radiance = radiance.add(e.energy.mul(weight))
	}
	if !f.paint.customDaylight {
		base = f.paint.imageMap.tint
		a, b, c := f.a, f.b, f.c
		tu := (a.u + u*(b.u-a.u) + v*(c.u-a.u)) / q
		tv := (a.v + u*(b.v-a.v) + v*(c.v-a.v)) / q
		if m := &f.paint.imageMap; m.img != nil {
			nearest := m.magNearest
			if f.mixedFilter && m.minifying(tu, tv, q, f.du, f.dv, f.dq) {
				nearest = m.minNearest
			}
			base = m.sampleLight(tu, tv, imageLight{gain: 256}, nearest)
		} else if f.paint.texture != Solid {
			cell := int(math.Floor(tv * 6))
			if f.paint.texture == Checker {
				cell += int(math.Floor(tu * 8))
			}
			if cell&1 != 0 {
				accent := func(v uint8) uint8 { return uint8(.48*float64(v) + .52*244) }
				base = color.RGBA{accent(base.R), accent(base.G), accent(base.B), 255}
			}
		}
	}
	encode := func(ch uint8, energy float64) uint16 { return uint16(min(1., s.transfer.decode[ch]*energy)*4096 + .5) }
	return areaRGB{encode(base.R, radiance.X), encode(base.G, radiance.Y), encode(base.B, radiance.Z)}
}

func (a areaRGB) add(col color.RGBA, tr *colorTransfer) color.RGBA {
	ch := func(v uint8, plus uint16) uint8 {
		if plus == 0 {
			return v
		}
		return tr.encode[min(4096, int(tr.decode[v]*4096+.5)+int(plus))]
	}
	return color.RGBA{ch(col.R, a[0]), ch(col.G, a[1]), ch(col.B, a[2]), col.A}
}

func resolveArea(dst *image.RGBA, samples []areaRGB) {
	tr := daylightTransfer()
	w := dst.Bounds().Dx()
	for i, a := range samples {
		if a == (areaRGB{}) {
			continue
		}
		k := (i/w)*dst.Stride + (i%w)*4
		p := dst.Pix[k : k+4]
		c := a.add(color.RGBA{p[0], p[1], p[2], p[3]}, tr)
		p[0], p[1], p[2] = c.R, c.G, c.B
	}
}
