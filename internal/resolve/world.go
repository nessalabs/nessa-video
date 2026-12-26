package resolve

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/internal/diag"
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

func (p worldProps) propPos(key string) diag.Pos {
	for i := len(p.Props) - 1; i >= 0; i-- {
		if p.Props[i].Key == key {
			return p.Props[i].Pos
		}
	}
	return p.Pos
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
	n = numericNode(n)
	w := scene3d.NewWorld()
	p := worldProps{n, r}
	p.keys("game hint seed moves speed jump drive glide impacts cues " + traversalKeys + " style motion bg gravity wind light shadows freeze triangles " + lightingKeys)
	p.uniqueProps()
	if p.hasAny(lightingKeys) {
		l := scene3d.DefaultLighting()
		l.SunColor = p.color("sun-color", l.SunColor)
		l.AmbientColor = p.color("ambient-color", l.AmbientColor)
		l.SunPower = p.number("sun-power", 1, 0, 1e6)
		l.AmbientPower = p.number("ambient-power", 1, 0, 1e6)
		l.Exposure = p.number("exposure", 1, .001, 1e6)
		w.Lighting = l
	}
	if _, ok := n.Prop("freeze"); ok {
		t := p.number("freeze", 0, 0, 1e9)
		w.FreezeAt = &t
	}
	w.Background = p.color("bg", w.Background)
	w.Gravity = p.number("gravity", w.Gravity, 0, 1e9)
	w.Wind = p.number("wind", w.Wind, 0, 16)
	w.Game = p.gameConfig(w.Gravity)
	if w.Game != nil {
		w.Game.Wind = w.Wind
	}
	w.ShadowSpan = p.number("shadows", 0, 0, 1e6)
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
	parts := r.worldParts(n, w)
	seenCamera := false
	seenCut := false
	hasComposition := false
	var abilities map[string]bool
	var follow *script.Node
	targets := map[string]int{}
	groupCounts := map[string]int{}
	for _, ch := range n.Children {
		if ch.Kind == "part" || ch.Kind == "material" {
			continue
		}
		if compositionPart(ch.Kind) {
			hasComposition = true
			continue
		}
		if ch.Kind == "ability" {
			if abilities == nil {
				abilities = make(map[string]bool)
			}
			worldProps{numericNode(ch), r}.ability(w.Game, abilities)
			continue
		}
		if ch.Kind == "point-light" || ch.Kind == "camera" {
			ch = numericNode(ch)
		}
		if ch.Kind == "point-light" {
			if w.Lighting == nil {
				w.Lighting = scene3d.DefaultLighting()
			}
			l := w.Lighting
			if len(l.Points) >= scene3d.MaxPointLights {
				r.diags.Errorf(ch.Pos, "reduce the number of lights", "world supports at most %d point lights", scene3d.MaxPointLights)
				continue
			}
			q := worldProps{ch, r}
			q.keys("at color power range")
			q.uniqueProps()
			q.noChildren()
			l.Points = append(l.Points, scene3d.PointLight{
				At:    q.vec("at", scene3d.Vec{}),
				Color: q.color("color", white),
				Power: q.number("power", 1, 0, 1e6),
				Range: q.number("range", 10, .001, 1e6),
			})
			continue
		}
		if ch.Kind == "cut" {
			if seenCut {
				r.diags.Errorf(ch.Pos, "keep one cut per world", "second 3D cut")
				continue
			}
			seenCut = true
			r.worldCut(ch, w)
			continue
		}
		if ch.Kind != "camera" {
			role := ""
			original := ch
			if w.Game != nil {
				ch, role = gameRole(ch)
				ch = stripPhysics(ch)
			}
			geometry := parts.inScope(ch, parts.visible)
			if len(geometry.objects) > 0 {
				node := geometry.node(ch)
				if id, ok := ch.Prop("id"); ok {
					index := len(w.Objects)
					for i, o := range geometry.objects {
						if o.Inspect == "torso" || o.Inspect == "body" {
							index += i
							break
						}
					}
					targets[id] = index
				}
				if w.Game != nil {
					r.gameEntity(w, original, role, node, geometry)
				}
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
		p.keys("eye target fov orbit follow")
		if _, ok := ch.Prop("follow"); ok {
			follow = ch
		}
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
		if len(ch.Children) > 0 && ch.Children[0].Kind == "key" {
			r.worldCameraKeys(ch, c)
			continue
		}
		prev := scene3d.CameraKey{Eye: c.Eye, Target: c.Target}
		for _, node := range ch.Children {
			key := worldProps{node, r}
			key.propertyKeys("eye target")
			key.uniqueProps()
			key.noChildren()
			if node.Kind != "pose" || len(node.Args) != 1 || node.With || len(node.Props) == 0 {
				r.diags.Errorf(node.Pos, "use pose 2s eye=1,2,3 target=0,1,0", "unexpected child of camera")
				continue
			}
			t, ok := r.duration(node.Args[0].Text, node.Args[0].Pos, false)
			if !ok {
				continue
			}
			next := scene3d.CameraKey{Seconds: t.Seconds(), Eye: key.vec("eye", prev.Eye), Target: key.vec("target", prev.Target)}
			if !scene3d.ValidCameraSegment(prev, next) {
				r.diags.Errorf(node.Pos, "increase time and keep eye separate from target", "invalid camera path")
				continue
			}
			w.CameraKeys = append(w.CameraKeys, next)
			prev = next
		}
	}
	if follow != nil {
		id, _ := follow.Prop("follow")
		index, exists := targets[id]
		if !exists {
			r.diags.Errorf(follow.Pos, "assign id to a top-level object or motion", "unknown camera follow target %q", id)
		} else {
			w.Follow = &scene3d.CameraFollow{Object: index, Center: parts.anchors[id].center()}
			if w.Game != nil {
				w.Game.Follow = id
			}
		}
	}
	if w.Game != nil {
		p.traversalRules(w.Game, hasComposition)
	}
	if !hasComposition || w.Game == nil || w.Game.Rules != "" {
		p.bad("hint", "set hint on an individual board or on a 3D world with game rules")
	}
	if w.Game != nil && w.Game.Rules == "compose" {
		w.Game.Parts = p.composition("")
	} else if hasComposition {
		if w.Game == nil || w.Game.Rules != "" || worldEvents(w.Game) == "" {
			r.diags.Errorf(n.Pos, "use game=island rules=compose or omit rules on island, meadow, sunset, city or arena", "this world does not support game composition")
		} else {
			w.Game.Hint, _ = p.Prop("hint")
			w.Game.Parts = p.composition(worldEvents(w.Game))
		}
	}
	if w.Game != nil {
		count := map[string]int{}
		for _, e := range w.Game.Entities {
			count[e.Role]++
			if w.Game.Environment == "city" {
				switch e.Role {
				case "officer", "resident", "clerk", "courier", "rival":
					if e.ID == "" {
						r.diags.Errorf(n.Pos, "add a stable id for memory", "city NPC needs id")
					}
				}
			}
		}
		if w.Game.Environment == "city" {
			if !hasComposition || count["parcel"]+count["delivery"] > 0 {
				if count["parcel"] != 1 || count["delivery"] != 1 {
					r.diags.Errorf(n.Pos, "assign role=parcel and role=delivery", "city requires one parcel and one delivery point")
				}
			}
		}
		if w.Game.Environment == "arena" && !hasComposition && count["target"] == 0 {
			r.diags.Errorf(n.Pos, "add asset prism-gem role=target", "an arena needs at least one target")
		}
		if hasComposition {
			p.checkWorldEvents(w.Game.Environment, count)
			p.checkAirMoves(w.Game)
		}
		if w.Game.Environment == "duel" && count["opponent"] != 1 {
			r.diags.Errorf(n.Pos, "assign role=opponent to a second hero", "a duel needs exactly one opponent, got %d", count["opponent"])
		}
		if w.Game.Rules != "" && len(w.Game.Entities) != 0 {
			r.diags.Errorf(n.Pos, "remove the 3D placements or omit rules", "board rules supply their own pieces")
		} else if w.Game.Rules == "" && count["player"] != 1 {
			r.diags.Errorf(n.Pos, "use one hero asset or assign role=player", "a game needs exactly one player, got %d", count["player"])
		}
		if len(w.Game.Parts) > 0 && !r.diags.HasErrors() {
			p.checkReach(w.Game)
			p.checkGrids(w.Game)
			if !r.diags.HasErrors() {
				p.checkShortcuts(w.Game)
			}
		}
	}
	if raw, ok := n.Prop("triangles"); ok {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 {
			p.bad("triangles", "use a positive whole number such as 120000")
		} else {
			r.budgets = append(r.budgets, triangleBudget{world: w, limit: limit, pos: n.Pos})
		}
	} else if w.Follow == nil {
		parts.simplifyArchitecture(w)
	}
	return w
}

func (r *resolver) worldCameraKeys(ch *script.Node, c *scene3d.Camera) {
	keys := make([]scene3d.CameraKey, 0, len(ch.Children))
	prevEye, prevTarget, prevFOV := c.Eye, c.Target, c.FOV
	valid := true
	for _, kch := range ch.Children {
		if kch.Kind != "key" {
			r.diags.Errorf(kch.Pos, "indent key entries, for example key 2s eye=3,1.5,5 fov=24", "unexpected child of camera: %s", kch.Kind)
			valid = false
			continue
		}
		kp := worldProps{kch, r}
		kp.noChildren()
		kp.propertyKeys("eye target fov ease")
		kp.uniqueProps()
		if len(kch.Args) != 1 || kch.With {
			r.diags.Errorf(kch.Pos, "use key 2s eye=3,1.5,5 target=0,0,0 fov=24 ease=in-out", "camera key needs a scene time")
			valid = false
			continue
		}
		t, ok := r.duration(kch.Args[0].Text, kch.Args[0].Pos, false)
		if !ok {
			valid = false
			continue
		}
		if len(keys) > 0 && t.Seconds() <= keys[len(keys)-1].Seconds {
			r.diags.Errorf(kch.Pos, "give each camera key a later scene time", "camera key times must increase")
			valid = false
			continue
		}
		eye := kp.vec("eye", prevEye)
		target := kp.vec("target", prevTarget)
		fov := kp.number("fov", prevFOV, 1, 175)
		ease := kp.ease()
		if eye == target {
			r.diags.Errorf(kch.Pos, "set eye and target to different points", "camera key has no view direction")
			valid = false
		}
		prevEye, prevTarget, prevFOV = eye, target, fov
		keys = append(keys, scene3d.CameraKey{
			Seconds: t.Seconds(),
			Eye:     eye,
			Target:  target,
			FOV:     fov,
			Ease:    ease,
		})
	}
	if valid && len(keys) > 0 {
		c.Keys = keys
	}
}

func (r *resolver) worldCut(ch *script.Node, w *scene3d.World) {
	p := worldProps{ch, r}
	p.uniqueProps()
	if len(ch.Children) > 0 {
		if len(ch.Args) > 0 || ch.With || len(ch.Props) > 0 {
			r.diags.Errorf(ch.Pos, "put x= and ease= on indented key lines, or remove the child keys", "cut with keys cannot also take inline properties")
		}
		keys := make([]scene3d.CutKey, 0, len(ch.Children))
		valid := true
		for _, kch := range ch.Children {
			if kch.Kind != "key" {
				r.diags.Errorf(kch.Pos, "indent key entries, for example key 2s x=0 ease=in-out", "unexpected child of cut: %s", kch.Kind)
				valid = false
				continue
			}
			kp := worldProps{kch, r}
			kp.noChildren()
			kp.propertyKeys("x ease")
			kp.uniqueProps()
			if len(kch.Args) != 1 || kch.With {
				r.diags.Errorf(kch.Pos, "use key 2s x=0 ease=in-out", "cut key needs a scene time and x=")
				valid = false
				continue
			}
			t, ok := r.duration(kch.Args[0].Text, kch.Args[0].Pos, false)
			if !ok {
				valid = false
				continue
			}
			if len(keys) > 0 && t.Seconds() <= keys[len(keys)-1].Seconds {
				r.diags.Errorf(kch.Pos, "give each cut key a later scene time", "cut key times must increase")
				valid = false
				continue
			}
			rawX, hasX := kch.Prop("x")
			if !hasX {
				r.diags.Errorf(kch.Pos, "use key 2s x=0 ease=in-out", "cut key needs x=")
				valid = false
				continue
			}
			x, ok := geometryNumber(rawX)
			if !ok {
				kp.bad("x", "use a finite number in metres")
				valid = false
				continue
			}
			ease := kp.ease()
			keys = append(keys, scene3d.CutKey{Seconds: t.Seconds(), X: x, Ease: ease})
		}
		if valid && len(keys) > 0 {
			w.CutTrack = keys
		}
		return
	}

	p.keys("x from to for at ease")
	rawX, hasX := ch.Prop("x")
	rawFrom, hasFrom := ch.Prop("from")
	rawTo, hasTo := ch.Prop("to")
	rawFor, hasFor := ch.Prop("for")
	rawAt, hasAt := ch.Prop("at")
	_, hasEase := ch.Prop("ease")
	hasSweep := hasFrom || hasTo || hasFor || hasAt || hasEase

	if hasX && hasSweep {
		r.diags.Errorf(ch.Pos, "use either cut x=0 or cut from=2 to=0 for=3s", "cut cannot mix x= with sweep properties")
		return
	}
	if hasX {
		x, ok := geometryNumber(rawX)
		if !ok {
			p.bad("x", "use a finite number in metres")
			return
		}
		w.CutX = &x
		return
	}
	if hasSweep {
		if !hasFrom || !hasTo || !hasFor {
			r.diags.Errorf(ch.Pos, "use cut from=2 to=0 for=3s [at=0s] [ease=in-out]", "cut sweep needs from=, to= and for=")
			return
		}
		valid := true
		from, ok := geometryNumber(rawFrom)
		if !ok {
			p.bad("from", "use a finite number in metres")
			valid = false
		}
		to, ok := geometryNumber(rawTo)
		if !ok {
			p.bad("to", "use a finite number in metres")
			valid = false
		}
		var atSec float64
		if hasAt {
			if atDur, ok := r.duration(rawAt, p.propPos("at"), false); !ok {
				valid = false
			} else {
				atSec = atDur.Seconds()
			}
		}
		forDur, ok := r.duration(rawFor, p.propPos("for"), false)
		if !ok {
			valid = false
		} else if forDur <= 0 {
			p.bad("for", "use a positive duration such as for=3s")
			valid = false
		}
		ease := p.ease()
		if valid {
			endSec := atSec + forDur.Seconds()
			if endSec <= atSec {
				p.bad("for", "use a positive duration such as for=3s")
				return
			}
			w.CutTrack = []scene3d.CutKey{
				{Seconds: atSec, X: from},
				{Seconds: endSec, X: to, Ease: ease},
			}
		}
		return
	}
	r.diags.Errorf(ch.Pos, "use cut x=0, cut from=2 to=0 for=3s, or indent key lines under cut", "cut needs x=, a sweep, or key children")
}

func (p worldProps) noChildren() {
	if len(p.Children) != 0 {
		p.r.diags.Errorf(p.Children[0].Pos, "place sibling objects at the same indentation", "unexpected child of %s", p.Kind)
	}
}

func (r *resolver) worldObject(ch *script.Node) []scene3d.Object {
	p := worldProps{ch, r}
	p.uniqueProps()
	if ch.Kind != "mesh" && ch.Kind != "loft" && ch.Kind != "lathe" && ch.Kind != "tube" {
		p.noChildren()
	}
	if ch.Kind == "pendulum" {
		p.keys("at length angle radius color texture release trail counter inspect description " + materialKeys)
		pivot := p.vec("at", scene3d.Vec{})
		length := p.number("length", 1, .001, 1e6)
		angle := p.number("angle", 12, -179, 179)
		radius := p.number("radius", .2, .001, 1e6)
		col := p.color("color", color.RGBA{247, 139, 71, 255})
		pair := scene3d.Pendulum(pivot, length, angle, radius, col, p.texture())
		p.applyMaterial(&pair[1])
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

	keys := "at scale rotate spin bounce color surface texture release trail inspect description " + materialKeys
	var parts []scene3d.ModelPart
	if ch.Kind == "mesh" {
		keys += " file"
		parts = r.modelParts(ch)
	} else if ch.Kind == "roof-panel" {
		keys += " width top run rise lift curve courses tiles variation seed"
		parts = p.roofPanel()
	} else if ch.Kind == "loft" {
		keys += " sides"
		parts = r.loftParts(ch)
	} else if ch.Kind == "lathe" {
		keys += " sides angle"
		parts = r.latheParts(ch)
	} else if ch.Kind == "tube" {
		keys += " radius sides"
		parts = r.tubeParts(ch)
	} else if ch.Kind == "arrow3d" {
		keys += " from to radius sides"
		parts = r.arrow3DParts(ch)
	} else if m := scene3d.Primitive(ch.Kind); m != nil {
		parts = []scene3d.ModelPart{{Mesh: m, Color: scene3d.NewObject(m).Color}}
	} else {
		r.diags.Errorf(ch.Pos, "use a primitive, mesh, loft, lathe, tube, arrow3d, pendulum, or a named part with use", "unknown 3D object %q", ch.Kind)
		return nil
	}
	return r.finishWorldObject(ch, keys, parts)
}

func (r *resolver) finishWorldObject(ch *script.Node, keys string, parts []scene3d.ModelPart) []scene3d.Object {
	p := worldProps{ch, r}
	p.keys(keys)
	if len(parts) == 0 {
		return nil
	}
	// Each primitive keeps its material. The authored transform and motion
	// act around the common model origin, including for a multi-part asset.
	o := scene3d.NewObject(parts[0].Mesh)
	o.SourceLine = ch.Pos.Line
	o.Inspect, _ = ch.Prop("inspect")
	o.Description, _ = ch.Prop("description")
	o.Release = p.number("release", 0, 0, 1e9)
	o.At, o.Scale, o.Rotate, o.Spin = p.vec("at", o.At), p.vec("scale", o.Scale), p.vec("rotate", o.Rotate), p.vec("spin", o.Spin)
	o.Bounce = p.number("bounce", 0, 0, 1e6)
	o.Trail = p.number("trail", 0, 0, 1e9)
	_, overrideColor := ch.Prop("color")
	col := o.Color
	if ch.Kind == "loft" || ch.Kind == "roof-panel" {
		overrideColor = false // geometry already applied per-surface paint
	} else if overrideColor {
		col = p.color("color", col)
	}
	_, overrideTexture := ch.Prop("texture")
	o.Surface = p.surface()
	o.Texture = p.texture()
	_, hasAlbedo := ch.Prop("albedo")
	if hasAlbedo {
		for _, part := range parts {
			if part.BaseColorTexture != nil {
				p.bad("albedo", "remove albedo to keep the imported texture")
				return nil
			}
		}
	}
	p.applyMaterial(&o)
	authored := o.Material
	openPBR := authored != nil && authored.OpenPBR
	_, explicitTint := p.Prop("base-color")
	_, explicitMetal := p.Prop("base-metalness")
	_, explicitRough := p.Prop("specular-roughness")
	tint := o.Color
	objects := make([]scene3d.Object, 0, len(parts))
	for _, part := range parts {
		o.Mesh, o.Color = part.Mesh, part.Color
		o.Material = authored
		if part.Material != nil {
			m := *part.Material
			if authored != nil {
				m.OpenPBR = openPBR
				if authored.Metallic >= 0 && (!openPBR || explicitMetal) {
					m.Metallic = authored.Metallic
				}
				if authored.Roughness >= 0 && (!openPBR || explicitRough) {
					m.Roughness = authored.Roughness
				}
				m.Repeat, m.Emission = authored.Repeat, authored.Emission
			}
			o.Material = &m
		}
		if overrideColor {
			o.Color = col
		}
		if hasAlbedo && !overrideColor && !openPBR {
			o.Color = white
		}
		if openPBR && (part.Material == nil || explicitTint) {
			o.Color = tint
		}
		if !overrideTexture && !hasAlbedo {
			o.BaseColorTexture, o.WrapS, o.WrapT = part.BaseColorTexture, part.WrapS, part.WrapT
			o.MinNearest, o.MagNearest = part.MinNearest, part.MagNearest
		}
		objects = append(objects, o)
		o.Trail = 0 // all parts share the same motion path
	}
	return objects
}

func (p worldProps) surface() scene3d.Surface {
	s, ok := p.Prop("surface")
	if !ok {
		return scene3d.SurfacePlain
	}
	for i, name := range [...]string{"plain", "brick", "timber", "stone", "tile", "gold", "plaster"} {
		if name == s {
			return scene3d.Surface(i)
		}
	}
	p.bad("surface", "use plain, brick, timber, stone, tile, gold or plaster")
	return scene3d.SurfacePlain
}
