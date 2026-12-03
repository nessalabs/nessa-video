package resolve

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

// worldProps reports mistakes at the exact property used by the agent.
type worldProps struct {
	*script.Node
	r *resolver
}

func (p worldProps) keys(allowed string) {
	if len(p.Args) > 0 || p.With {
		p.r.diags.Errorf(p.Pos, "use named properties", "unexpected argument on %s", p.Kind)
	}
	for _, prop := range p.Props {
		if !strings.Contains(" "+allowed+" ", " "+prop.Key+" ") {
			p.r.diags.Errorf(prop.Pos, "supported properties: "+allowed, "unknown %s property %q", p.Kind, prop.Key)
		}
	}
}

func (p worldProps) number(key string, def, min, max float64) float64 {
	if s, ok := p.Prop(key); ok {
		v, err := strconv.ParseFloat(s, 64)
		if err == nil && v >= min && v <= max {
			return v
		}
		p.bad(key, fmt.Sprintf("use a finite number from %g to %g", min, max))
	}
	return def
}
func (p worldProps) bad(key, hint string) {
	for i := len(p.Props) - 1; i >= 0; i-- {
		v := p.Props[i]
		if v.Key == key {
			p.r.diags.Errorf(v.Pos, hint, "invalid %s=%q on %s", key, v.Value, p.Kind)
			return
		}
	}
}

func (p worldProps) vec(key string, def scene3d.Vec) scene3d.Vec {
	s, ok := p.Prop(key)
	if !ok {
		return def
	}
	parts := strings.Split(s, ",")
	if len(parts) == 1 && key == "scale" {
		parts = []string{s, s, s}
	}
	if len(parts) == 3 {
		var v [3]float64
		for i, part := range parts {
			x, err := strconv.ParseFloat(strings.TrimSpace(part), 32)
			if err != nil || math.IsNaN(x) || math.IsInf(x, 0) || key == "scale" && x <= 0 {
				p.bad(key, "use three finite coordinates, with positive sizes for scale")
				return def
			}
			v[i] = x
		}
		return scene3d.Vec{X: v[0], Y: v[1], Z: v[2]}
	}
	p.bad(key, "use x,y,z with commas")
	return def
}

func (p worldProps) color(key string, def color.RGBA) color.RGBA {
	s, ok := p.Prop(key)
	if !ok {
		return def
	}
	n, err := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	if len(s) != 7 || s[0] != '#' || err != nil {
		p.bad(key, "use a six-digit colour such as #FF8844")
		return def
	}
	return color.RGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255}
}

func (p worldProps) texture() scene3d.Texture {
	s, _ := p.Prop("texture")
	switch s {
	case "", "solid":
		return scene3d.Solid
	case "stripes":
		return scene3d.Stripes
	case "checker":
		return scene3d.Checker
	}
	p.bad("texture", "use solid, stripes or checker")
	return scene3d.Solid
}

func (r *resolver) world(n *script.Node) *scene3d.World {
	w := scene3d.NewWorld()
	p := worldProps{n, r}
	p.keys("style motion bg gravity light shadows")
	w.Background = p.color("bg", w.Background)
	w.Gravity = p.number("gravity", w.Gravity, 0, 1e9)
	w.ShadowSpan = p.number("shadows", 0, 0, 1e6)
	if w.ShadowSpan != 0 && float32(w.ShadowSpan) == 0 {
		p.bad("shadows", "use zero to disable shadows or a positive map width in metres")
	}
	w.Light = p.vec("light", w.Light)
	if w.Light == (scene3d.Vec{}) {
		p.bad("light", "give the sun a nonzero direction")
	}
	if style, ok := n.Prop("style"); ok {
		switch style {
		case "cartoon":
		case "clay":
			w.Style = scene3d.Clay
		default:
			p.bad("style", "use cartoon or clay")
		}
	}
	if motion, ok := n.Prop("motion"); ok {
		switch motion {
		case "smooth":
		case "stop-motion":
			w.Cadence = scene3d.StopMotion
		default:
			p.bad("motion", "use smooth or stop-motion")
		}
	}
	seenCamera := false
	for _, ch := range n.Children {
		p := worldProps{ch, r}
		if len(ch.Children) > 0 {
			r.diags.Errorf(ch.Children[0].Pos, "put each object directly inside world", "unexpected child of %s", ch.Kind)
		}
		switch ch.Kind {
		case "camera":
			p.keys("eye target fov orbit")
			if seenCamera {
				r.diags.Errorf(ch.Pos, "keep one camera per world", "second 3D camera")
				continue
			}
			seenCamera = true
			c := &w.Camera
			c.Eye, c.Target = p.vec("eye", c.Eye), p.vec("target", c.Target)
			if c.Eye == c.Target {
				r.diags.Errorf(ch.Pos, "set eye and target to different points", "camera has no view direction")
			}
			c.FOV = p.number("fov", c.FOV, 1, 175)
			c.Orbit = p.number("orbit", 0, -36000, 36000)
		case "pendulum":
			p.keys("at length angle radius color texture release")
			pivot := p.vec("at", scene3d.Vec{})
			length := p.number("length", 1, .001, 1e6)
			angle := p.number("angle", 12, -179, 179)
			radius := p.number("radius", .2, .001, 1e6)
			col := p.color("color", color.RGBA{247, 139, 71, 255})
			pair := scene3d.Pendulum(pivot, length, angle, radius, col, p.texture())
			release := p.number("release", 0, 0, 1e9)
			for i := range pair {
				pair[i].Release = release
			}
			w.Objects = append(w.Objects, pair...)
		default:
			m := scene3d.Primitive(ch.Kind)
			keys := "at scale rotate spin bounce color texture release"
			if ch.Kind == "mesh" {
				keys += " file"
				m = r.worldMesh(ch)
			} else if m == nil {
				r.diags.Errorf(ch.Pos, "use box, sphere, cylinder, cone, ring, plane, mesh, pendulum or camera", "unknown 3D object %q", ch.Kind)
				continue
			}
			p.keys(keys)
			o := scene3d.NewObject(m)
			o.Release = p.number("release", 0, 0, 1e9)
			o.At, o.Scale, o.Rotate, o.Spin = p.vec("at", o.At), p.vec("scale", o.Scale), p.vec("rotate", o.Rotate), p.vec("spin", o.Spin)
			o.Color, o.Texture, o.Bounce = p.color("color", o.Color), p.texture(), p.number("bounce", 0, 0, 1e6)
			w.Objects = append(w.Objects, o)
		}
	}
	return w
}

func (r *resolver) worldMesh(n *script.Node) *scene3d.Mesh {
	path, ok := n.Prop("file")
	if !ok || path == "" {
		r.diags.Errorf(n.Pos, "use mesh file=model.obj", "mesh needs a file")
		return nil
	}
	if m := r.meshes[path]; m != nil {
		return m
	}
	if r.opt.ReadFile == nil {
		r.diags.Errorf(n.Pos, "use a built-in shape or provide a script directory", "mesh files cannot be read here")
		return nil
	}
	data, err := r.opt.ReadFile(path)
	var m *scene3d.Mesh
	if err == nil {
		m, err = scene3d.ReadOBJ(bytes.NewReader(data))
	}
	if err != nil {
		r.diags.Errorf(n.Pos, "use a readable Wavefront OBJ with polygon faces", "cannot load %s: %v", path, err)
		return nil
	}
	if r.meshes == nil {
		r.meshes = map[string]*scene3d.Mesh{}
	}
	r.meshes[path] = m
	return m
}
