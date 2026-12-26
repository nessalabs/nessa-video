package resolve

import (
	"math"
	"sort"
	"strings"

	"github.com/nessalabs/nessa-video/internal/movement"
	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

// Compile motion groups to normal placement tracks. All children in a role
// share a key slice. Rendering and time-sampled exports need no new backend.
func (p *worldParts) motion(n *script.Node, scope map[string]*script.Node) partGeometry {
	q := worldProps{n, p.r}
	q.uniqueProps()
	fail := func(child *script.Node, msg string) {
		p.r.diags.Errorf(child.Pos, "indent a model under motion walk or motion jump", "%s", msg)
	}
	if len(n.Args) != 1 || n.With || n.Args[0].Quoted || len(n.Children) == 0 {
		fail(n, "motion needs a profile and children")
		return partGeometry{}
	}
	base, err := scene3d.NewPlacement(q.vec("at", scene3d.Vec{}), q.vec("rotate", scene3d.Vec{}), 1, "")
	if err != nil {
		fail(n, err.Error())
		return partGeometry{}
	}
	start := q.number("start", 0, 0, 1e5)
	name, scoped := humanProfile(n.Args[0].Text)
	if scoped && name == "talk" {
		q.propertyKeys("at rotate stature emotion")
		emotion := "neutral"
		if v, ok := q.Prop("emotion"); ok {
			if v != "neutral" && !movement.IsEmotion(v) {
				q.bad("emotion", "use neutral, joy, sadness, fear, anger, surprise or affection")
				return partGeometry{}
			}
			emotion = v
		}
		if p.r.talkEmotion != "" {
			fail(n, "only one human.talk speaker per scene")
			return partGeometry{}
		}
		p.r.talkEmotion = emotion
		shape := p.children(n, scope, nil)
		if !p.reserve(n, len(shape.objects), 1) {
			return partGeometry{}
		}
		return p.humanMotion(q, []movement.Action{{Name: "breathe", Params: map[string]float64{"duration": 4}}}, shape, 0, 0)
	}
	if name == "sequence" {
		return p.sequence(q, scope, start)
	}
	params, ok := p.motionParams(q, name, false, scoped)
	if !ok {
		return partGeometry{}
	}
	_, performance := humanDurations[name]
	_, sized := q.Prop("stature")
	_, styled := q.Prop("style")
	if scoped || performance || sized || (name == "run" && styled) {
		shape := p.children(n, scope, nil)
		if !p.reserve(n, len(shape.objects), 1) {
			return partGeometry{}
		}
		return p.humanMotion(q, []movement.Action{{Name: name, Params: params}}, shape, start, 0)
	}
	params["_start"] = start
	tracks := movement.Compile(name, params)
	frames := map[string]*scene3d.Placement{}
	pivots := map[string]scene3d.Vec{}
	frame := func(role string) *scene3d.Placement {
		role = strings.ReplaceAll(role, "-hand", "-arm")
		if tracks["left-shin"] == nil {
			role = strings.ReplaceAll(role, "-foot", "-leg")
		}
		if tracks[role] == nil {
			role = "body"
		}
		if frames[role] != nil {
			return frames[role]
		}
		raw := tracks[role]
		if !p.reserve(n, len(raw), 1) {
			return nil
		}
		keys := make([]scene3d.PoseKey, len(raw))
		for i, k := range raw {
			keys[i] = scene3d.PoseKey{Seconds: start + k.Time, At: av(k.X, k.Y, k.Z), Rotate: av(k.Pitch, k.Yaw, k.Roll), Hop: k.Hop, LocalRoll: name == "fly"}
			if v, ok := pivots[role]; ok {
				// Rotate about the mapped joint rather than the asset origin.
				si, co := math.Sincos(k.Pitch * math.Pi / 180)
				keys[i].At.Y += v.Y*(1-co) + v.Z*si
				keys[i].At.Z += v.Z*(1-co) - v.Y*si
			}
			if k.Smooth {
				keys[i].Ease = scene3d.EaseInOut
			}
		}
		pl, err := base.WithPoses(keys)
		if err != nil {
			fail(n, err.Error())
			return nil
		}
		frames[role] = pl
		return pl
	}
	body := *n
	body.Children = nil
	groups := [3]*script.Node{&body, nil, nil}
	// Explicit rotors replace any implicit local spin on the same role.
	rotors := map[string]*script.Node{}
	for _, c := range n.Children {
		if c.Kind == "rotor" {
			ctrl := worldProps{c, p.r}
			ctrl.propertyKeys("axis rpm pivot")
			ctrl.uniqueProps()
			ctrl.noChildren()
			if c.With || len(c.Args) != 1 || c.Args[0].Quoted || c.Args[0].Text == "" {
				fail(c, "rotor needs one named inspect role")
				return partGeometry{}
			}
			label := c.Args[0].Text
			if rotors[label] != nil {
				fail(c, "duplicate rotor "+label)
				return partGeometry{}
			}
			axis, _ := c.Prop("axis")
			if axis != "x" && axis != "y" && axis != "z" {
				fail(c, "rotor needs axis=x, y or z")
				return partGeometry{}
			}
			if _, ok := c.Prop("rpm"); !ok {
				fail(c, "rotor needs rpm, use 0 to disable spin")
				return partGeometry{}
			}
			rpm := ctrl.number("rpm", 0, -6000, 6000)
			pivot := scene3d.Vec{}
			if prev := tracks["local-"+label]; len(prev) > 0 {
				pivot = av(prev[0].X, prev[0].Y, prev[0].Z)
			}
			pivot = ctrl.vec("pivot", pivot)
			path := tracks["body"]
			tracks["local-"+label] = movement.Rotor([3]float64{pivot.X, pivot.Y, pivot.Z}, axis, rpm, path[len(path)-1].Time)
			rotors[label] = c
			continue
		}
		if c.Kind != "foot" {
			body.Children = append(body.Children, c)
			continue
		}
		if tracks["left-foot"] == nil || len(c.Args) != 1 || c.With || len(c.Props) != 0 || len(c.Children) == 0 || c.Args[0].Text != "left" && c.Args[0].Text != "right" {
			fail(c, "use foot left and foot right under motion walk")
			return partGeometry{}
		}
		role := 1
		if c.Args[0].Text == "right" {
			role = 2
		}
		if groups[role] != nil {
			fail(c, "duplicate foot group")
			return partGeometry{}
		}
		groups[role] = c
	}
	if (groups[1] == nil) != (groups[2] == nil) {
		fail(n, "supply both feet or neither")
		return partGeometry{}
	}
	var g partGeometry
	for role, group := range groups {
		if group == nil {
			continue
		}
		shape := p.children(group, scope, nil)
		if len(shape.objects) == 0 {
			fail(group, "motion group has no geometry")
			return partGeometry{}
		}
		if !p.reserve(n, len(shape.objects), 1) {
			return partGeometry{}
		}
		if role == 0 {
			if hasHumanoid(shape.objects) && (name == "walk" || name == "jog" || name == "run" || name == "jump") {
				if len(rotors) > 0 || groups[1] != nil {
					fail(n, "humanoid rigs use named bones instead of rotor or foot groups")
					return partGeometry{}
				}
				return p.humanMotion(q, []movement.Action{{Name: name, Params: params}}, shape, start, 0)
			}
			pivots, err = motionPivots(shape.objects)
			if err != nil {
				fail(group, err.Error())
				return partGeometry{}
			}
			if name == "run" || name == "jog" || name == "walk" {
				if err := bindGait(name, params, shape.objects, pivots, tracks, groups[1] != nil); err != nil {
					fail(group, err.Error())
					return partGeometry{}
				}
			}
		} else {
			// An explicit foot group follows its leg when available.
			leg := group.Args[0].Text + "-leg"
			if _, ok := pivots[leg]; !ok {
				lo, hi, _ := scene3d.InitialBounds(shape.objects)
				pivots[leg] = av(0, hi.Y, (lo.Z+hi.Z)*.5)
			}
		}
		var wheels map[int][]movement.Key
		if name == "drive" {
			wheels = driveAxles(shape.objects, params["duration"], params["speed"])
		}
		for i, o := range shape.objects {
			label := motionRole(o)
			if role > 0 {
				label = group.Args[0].Text + "-foot"
			}
			pl := frame(label)
			if pl == nil {
				return partGeometry{}
			}
			local := tracks["local-"+label]
			if local == nil && wheels[i] != nil {
				local = wheels[i]
			}
			if local != nil {
				delete(rotors, label)
				o, err = applyLocalJoint(o, local, start)
				if err != nil {
					fail(group, err.Error())
					return partGeometry{}
				}
			}
			obj, err := pl.Apply(o)
			if err != nil {
				fail(group, err.Error())
				return partGeometry{}
			}
			shape.objects[i] = obj
		}
		g.objects = append(g.objects, shape.objects...)
		g.children = append(g.children, shape.children...)
	}
	for label, c := range rotors {
		p.r.diags.Errorf(c.Pos, "attach inspect="+label+" to at least one part", "unknown rotor role %q", label)
	}
	return g
}

// A tyre, its spokes and its trim share one axle. Merge overlapping depth
// ranges within a role so trucks can have multiple rear axles. Wheel groups
// are in model coordinates, with +Z forward and the axle parallel to X.
func driveAxles(objects []scene3d.Object, duration, speed float64) map[int][]movement.Key {
	type part struct {
		id     int
		lo, hi scene3d.Vec
	}
	groups := map[string][]part{}
	for i, o := range objects {
		switch o.Inspect {
		case "wheel-front", "wheel-rear", "wheel-drum", "loader-front", "loader-rear":
			if lo, hi, ok := scene3d.InitialBounds([]scene3d.Object{o}); ok {
				groups[o.Inspect] = append(groups[o.Inspect], part{i, lo, hi})
			}
		}
	}
	result := map[int][]movement.Key{}
	for _, parts := range groups {
		sort.Slice(parts, func(i, j int) bool { return parts[i].lo.Z < parts[j].lo.Z })
		for len(parts) > 0 {
			lo, hi := parts[0].lo, parts[0].hi
			n := 1
			for n < len(parts) && parts[n].lo.Z < hi.Z {
				lo.Y = min(lo.Y, parts[n].lo.Y)
				hi.Y = max(hi.Y, parts[n].hi.Y)
				hi.Z = max(hi.Z, parts[n].hi.Z)
				n++
			}
			if radius := (hi.Y - lo.Y) * .5; radius > 1e-6 {
				a := movement.Key{Y: (hi.Y + lo.Y) * .5, Z: (hi.Z + lo.Z) * .5}
				b := a
				b.Time = duration
				b.Pitch = speed * duration / radius * 180 / math.Pi
				keys := []movement.Key{a, b}
				for _, p := range parts[:n] {
					result[p.id] = keys
				}
			}
			parts = parts[n:]
		}
	}
	return result
}

func (p *worldParts) motionParams(q worldProps, name string, inSequence, scoped bool) (map[string]float64, bool) {
	controls, ok := movement.Controls[name]
	duration, performance := humanDurations[name]
	if scoped && !performance {
		duration, performance = scopedDurations[name]
	}
	if performance {
		controls = []movement.Control{{Name: "duration", Default: duration, Min: .1, Max: 30}}
		if name == "stairs-up" || name == "stairs-down" {
			controls = append(controls,
				movement.Control{Name: "steps", Default: 4, Min: 1, Max: 24},
				movement.Control{Name: "rise", Default: .17, Min: .08, Max: .22},
				movement.Control{Name: "tread", Default: .30, Min: .28, Max: .38})
		}
	}
	humanoid := performance || name == "walk" || name == "jog" || name == "run" || name == "jump"
	if scoped && !humanoid {
		q.r.diags.Errorf(q.Pos, "use human.walk or another humanoid action", "unknown human motion %s", name)
		return nil, false
	}
	if inSequence && !humanoid {
		q.r.diags.Errorf(q.Pos, "use a humanoid action", "invalid sequence action %s", name)
		return nil, false
	}
	if !ok && !performance {
		q.r.diags.Errorf(q.Pos, "use a supported motion", "unknown motion profile %s", name)
		return nil, false
	}
	params := movement.Defaults(name)
	allowed := ""
	if !inSequence {
		allowed = "at rotate start"
	}
	_, sized := q.Prop("stature")
	style, styled := q.Prop("style")
	if name == "run" && styled {
		if style != "chase" {
			q.bad("style", "use style=chase on a humanoid run")
			return nil, false
		}
		allowed += " style glance"
		params = movement.ChaseDefaults()
		if _, ok := q.Prop("glance"); ok {
			params["glance"] = q.number("glance", 0, 0, 1e5)
		}
	}
	if !inSequence && sized && humanoid {
		allowed += " stature"
	}
	for _, c := range controls {
		allowed += " " + c.Name
		if c.Name == "cycles" || c.Name == "steps" {
			params[c.Name] = float64((&building{worldProps: q}).count(c.Name, int(c.Default), int(c.Min), int(c.Max)))
		} else {
			fallback := c.Default
			if value, ok := params[c.Name]; ok {
				fallback = value
			}
			switch c.Name {
			case "wind":
				fallback = p.wind
			case "gravity":
				fallback = p.gravity
			}
			params[c.Name] = q.number(c.Name, fallback, c.Min, c.Max)
		}
	}
	q.propertyKeys(allowed)
	return params, true
}
