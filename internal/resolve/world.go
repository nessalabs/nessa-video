package resolve

import (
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
	p.propertyKeys(allowed)
}

func (p worldProps) propertyKeys(allowed string) {
	for _, prop := range p.Props {
		if !strings.Contains(" "+allowed+" ", " "+prop.Key+" ") {
			p.r.diags.Errorf(prop.Pos, "supported properties: "+allowed, "unknown %s property %q", p.Kind, prop.Key)
		}
	}
}

func (p worldProps) number(key string, def, min, max float64) float64 {
	if s, ok := p.Prop(key); ok {
		v, err := strconv.ParseFloat(s, 64)
		if err == nil && v >= min && v <= max && (v == 0 || float32(v) != 0) {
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
	return p.vecPrecision(key, def, 32)
}

func (p worldProps) vecPrecision(key string, def scene3d.Vec, bits int) scene3d.Vec {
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
			x, err := strconv.ParseFloat(strings.TrimSpace(part), bits)
			if err != nil || math.IsNaN(x) || math.Abs(x) > math.MaxFloat32 || key == "scale" && x <= 0 {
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

func (p worldProps) daylightLighting(style scene3d.Style) *scene3d.DaylightLighting {
	for _, prop := range p.Props {
		switch prop.Key {
		case "sun-color", "sky-color", "sun-intensity", "sky-intensity":
			if style != scene3d.Daylight {
				p.bad(prop.Key, "set world style=daylight to control the sun and sky")
				return nil
			}
			return &scene3d.DaylightLighting{
				SunColor:     p.color("sun-color", color.RGBA{}),
				SkyColor:     p.color("sky-color", color.RGBA{}),
				SunIntensity: p.number("sun-intensity", 1, 0, scene3d.MaxDaylightIntensity),
				SkyIntensity: p.number("sky-intensity", 1, 0, scene3d.MaxDaylightIntensity),
			}
		}
	}
	return nil
}

func (r *resolver) world(n *script.Node) *scene3d.World {
	w := scene3d.NewWorld()
	p := worldProps{n, r}
	p.keys("style motion bg backdrop gravity light shadows shadow-softness studio-falloff sun-color sky-color sun-intensity sky-intensity freeze")
	if _, ok := n.Prop("freeze"); ok {
		t := p.number("freeze", 0, 0, 1e9)
		w.FreezeAt = &t
	}
	w.Background = p.color("bg", w.Background)
	if path, ok := n.Prop("backdrop"); ok {
		w.Backdrop = p.backdrop(path)
	}
	w.Gravity = p.number("gravity", w.Gravity, 0, 1e9)
	w.ShadowSpan = p.number("shadows", 0, 0, 1e6)
	w.ShadowSoftness = p.number("shadow-softness", 0, 0, math.MaxFloat32)
	w.StudioFalloff = p.number("studio-falloff", 0, 0, 1)
	w.Light = p.vec("light", w.Light)
	if w.Light == (scene3d.Vec{}) {
		p.bad("light", "give the sun a nonzero direction")
	}
	if style, ok := n.Prop("style"); ok {
		switch style {
		case "cartoon":
		case "clay":
			w.Style = scene3d.Clay
		case "studio":
			w.Style = scene3d.Studio
		case "daylight":
			w.Style = scene3d.Daylight
		default:
			p.bad("style", "use cartoon, clay, studio or daylight")
		}
	}
	w.DaylightLighting = p.daylightLighting(w.Style)
	if motion, ok := n.Prop("motion"); ok {
		switch motion {
		case "smooth":
		case "stop-motion":
			w.Cadence = scene3d.StopMotion
		default:
			p.bad("motion", "use smooth or stop-motion")
		}
	}
	parts := r.worldParts(n)
	body := parts.siblings(n.Children, parts.visible)
	refs := body.refs
	var cameraNode *script.Node
	var instances map[string]namedInstance
	groupCounts := map[string]int{}
	for _, ch := range n.Children {
		if ch.Kind == "part" || ch.Kind == "area-light" {
			continue
		}
		if ch.Kind != "camera" {
			geometry := body.geometry(ch)
			refs.collectInstances(r, ch, &instances, geometry.instances)
			w.Callouts = append(w.Callouts, geometry.callouts...)
			if len(geometry.objects) > 0 {
				node := geometry.node(ch)
				groupCounts[node.Name]++
				group := node.Group("3d", groupCounts[node.Name])
				for j := range geometry.objects {
					geometry.objects[j].LayoutGroup = &group
				}
				w.Objects = append(w.Objects, geometry.objects...)
				w.Layout = append(w.Layout, node)
			}
			continue
		}
		p := worldProps{ch, r}
		p.noChildren()
		p.keys("eye target fov orbit follow")
		p.uniqueProps()
		if cameraNode != nil {
			r.diags.Errorf(ch.Pos, "keep one camera per world", "second 3D camera")
			continue
		}
		cameraNode = ch
		c := &w.Camera
		c.Eye, c.Target = p.vec("eye", c.Eye), p.vec("target", c.Target)
		if c.Eye == c.Target {
			r.diags.Errorf(ch.Pos, "set eye and target to different points", "camera has no view direction")
		}
		c.FOV = p.number("fov", c.FOV, 1, 175)
		c.Orbit = p.number("orbit", 0, -36000, 36000)
	}
	for _, ch := range n.Children {
		if ch.Kind == "area-light" {
			r.areaLight(w, ch)
		}
	}
	if cameraNode != nil {
		if target, ok := cameraNode.Prop("follow"); ok {
			anchor, err := refs.anchor(target, instances)
			if err != nil {
				(worldProps{cameraNode, r}).bad("follow", err.Error())
			} else {
				w.CameraAnchor = anchor
			}
		}
	}
	w.Callouts = append(w.Callouts, r.callouts(n.Children, refs, instances)...)
	// Retain just the reference graph. Inspection must not keep the resolver,
	// the input file loader or intermediate mesh caches alive with each world.
	points := localReferences{landmarks: refs.landmarks}
	w.LookupAnchor = func(name string) (*scene3d.Object, error) { return points.anchor(name, instances) }
	return w
}

func (p worldProps) noChildren() {
	if len(p.Children) != 0 {
		p.r.diags.Errorf(p.Children[0].Pos, "place sibling objects at the same indentation", "unexpected child of %s", p.Kind)
	}
}

func (r *resolver) worldObject(ch *script.Node) []scene3d.Object {
	p := worldProps{ch, r}
	if ch.Kind != "mesh" && ch.Kind != "loft" && ch.Kind != "lathe" && ch.Kind != "extrude" {
		p.noChildren()
	}
	if ch.Kind == "pendulum" {
		p.keys("at length angle radius material color texture release trail counter inspect description")
		pivot := p.vec("at", scene3d.Vec{})
		length := p.number("length", 1, .001, 1e6)
		angle := p.number("angle", 12, -179, 179)
		radius := p.number("radius", .2, .001, 1e6)
		surface, _ := p.surface(color.RGBA{247, 139, 71, 255})
		pair := scene3d.Pendulum(pivot, length, angle, radius, surface.tint, p.texture())
		surface.bind(&pair[1])
		pair[1].Trail = p.number("trail", 0, 0, 1e9)
		if label, ok := ch.Prop("counter"); ok {
			label = strings.TrimSpace(label)
			if label == "" {
				p.bad("counter", `give the counter a name, for example counter="Orange"`)
			} else {
				pair[1].Counter = label
			}
		}
		release := p.number("release", 0, 0, 1e9)
		for i := range pair {
			pair[i].Release = release
			pair[i].Inspect, _ = ch.Prop("inspect")
			pair[i].Description, _ = ch.Prop("description")
		}
		return pair
	}

	keys := "name at scale rotate spin bounce material color texture release trail inspect description"
	surface, overrideColor := p.surface(scene3d.NewObject(nil).Color)
	var parts []scene3d.ModelPart
	if ch.Kind == "mesh" {
		keys += " file"
		parts = r.modelParts(ch)
	} else if ch.Kind == "extrude" {
		keys += " depth"
		parts = r.extrudeParts(ch, surface.tint)
	} else if ch.Kind == "loft" {
		keys += " sides"
		parts = r.loftParts(ch, surface.tint)
		overrideColor = false // loftParts applies the base tint before painting individual surfaces.
	} else if ch.Kind == "lathe" {
		keys += " sides angle"
		parts = r.latheParts(ch, surface.tint)
		overrideColor = false
	} else if m := scene3d.Primitive(ch.Kind); m != nil {
		parts = []scene3d.ModelPart{{Mesh: m, Color: scene3d.NewObject(m).Color}}
	} else {
		r.diags.Errorf(ch.Pos, "use a primitive, mesh, loft, lathe, extrude, pendulum, or a named part with use", "unknown 3D object %q", ch.Kind)
		return nil
	}
	p.keys(keys)
	if len(parts) == 0 {
		return nil
	}
	// Each primitive keeps its material. The authored transform and motion
	// act around the common model origin, including for a multi-part asset.
	o := scene3d.NewObject(parts[0].Mesh)
	o.Inspect, _ = ch.Prop("inspect")
	o.Description, _ = ch.Prop("description")
	o.Release = p.number("release", 0, 0, 1e9)
	o.At, o.Scale, o.Rotate, o.Spin = p.vec("at", o.At), p.vec("scale", o.Scale), p.vec("rotate", o.Rotate), p.vec("spin", o.Spin)
	o.Bounce = p.number("bounce", 0, 0, 1e6)
	o.Trail = p.number("trail", 0, 0, 1e9)
	surface.bind(&o)
	_, overrideTexture := ch.Prop("texture")
	o.Texture = p.texture()
	objects := make([]scene3d.Object, 0, len(parts))
	for _, part := range parts {
		o.Mesh, o.Color = part.Mesh, part.Color
		if overrideColor {
			o.Color = surface.tint
		}
		if !overrideTexture {
			o.BaseColorTexture, o.WrapS, o.WrapT = part.BaseColorTexture, part.WrapS, part.WrapT
			o.MinNearest, o.MagNearest = part.MinNearest, part.MagNearest
		}
		objects = append(objects, o)
		o.Trail = 0 // all parts share the same motion path
	}
	return objects
}
