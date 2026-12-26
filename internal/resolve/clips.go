package resolve

import (
	"strconv"
	"strings"
	"time"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

const clipIntervals = 64

func (p worldProps) placementKeys() []scene3d.PoseKey {
	var clip *script.Node
	writers := 0
	for _, child := range p.Children {
		if child.Kind != "slot" {
			writers++
		}
		if child.Kind == "clip" {
			clip = child
		}
	}
	if clip == nil {
		if p.conflictsWithVisibility(p.Node) {
			return nil
		}
		return p.poseKeys()
	}
	if writers != 1 {
		p.r.diags.Errorf(clip.Pos, "choose a single clip or pose keys", "conflicting placement tracks")
		return nil
	}
	q := worldProps{clip, p.r}
	q.noChildren()
	q.uniqueProps()
	name := q.partName()
	def := p.r.scope(clip.File).clips[name]
	if def == nil {
		p.r.diags.Errorf(clip.Pos, "declare a top-level clip or import one", "unknown clip %q", name)
		return nil
	}
	if p.conflictsWithVisibility(def) {
		return nil
	}
	return p.r.clipKeys(def, clip)
}

func (p worldProps) conflictsWithVisibility(def *script.Node) bool {
	if _, ok := p.Prop("visible"); !ok {
		return false
	}
	for _, child := range def.Children {
		if _, ok := child.Prop("hidden"); ok {
			p.r.diags.Errorf(child.Pos, "use either visible= on use or hidden= on pose keys, not both", "visible= conflicts with pose hidden=")
			return true
		}
	}
	return false
}

func (r *resolver) clipKeys(def, call *script.Node) []scene3d.PoseKey {
	duration := time.Second
	allowed := "for"
	for _, arg := range def.Props {
		key, _, _ := strings.Cut(arg.Key, ":")
		if key == "t" || key == "for" {
			r.diags.Errorf(arg.Pos, "choose another parameter name", "reserved clip parameter %q", key)
			return nil
		}
		allowed += " " + key
	}
	if call != nil {
		q := worldProps{call, r}
		q.propertyKeys(allowed)
		raw, ok := call.Prop("for")
		var err error
		duration, err = time.ParseDuration(raw)
		if !ok || err != nil || duration <= 0 {
			r.diags.Errorf(q.propPos("for"), "use for=1s or for=500ms", "clip needs a positive duration")
			return nil
		}
	}
	vars := r.componentParams(def, call, nil)
	if vars == nil || len(def.Children) == 0 {
		return nil
	}
	curve := len(def.Children) == 1 && def.Children[0].Kind == "curve"
	count := len(def.Children)
	if curve {
		count = clipIntervals + 1
		q := worldProps{def.Children[0], r}
		q.keys("at rotate scale")
		q.noChildren()
		q.uniqueProps()
	}
	if !r.reserveExpansion(def, count, 1) {
		return nil
	}
	keys := make([]scene3d.PoseKey, 0, count)
	before := len(r.diags)
	for i := range count {
		t := float64(i) / clipIntervals
		var pose *script.Node
		if curve {
			vars["t"] = strconv.FormatFloat(t, 'f', -1, 64)
			pose = subst(def.Children[0], vars, &r.diags, false)
			pose.Kind = "pose"
		} else {
			child := def.Children[i]
			if child.Kind != "pose" || len(child.Args) != 1 {
				r.diags.Errorf(child.Pos, "use pose 0 through pose 1 or a single curve", "invalid clip body: clips cannot call other clips")
				return nil
			}
			pose = subst(child, vars, &r.diags, false)
			var err error
			t, err = strconv.ParseFloat(arithmetic(pose.Args[0].Text), 64)
			if err != nil || !(t >= 0 && t <= 1) || i == 0 && t != 0 || i == count-1 && t != 1 {
				r.diags.Errorf(child.Pos, "start at 0 and finish at 1", "invalid normalized clip time %q", pose.Args[0].Text)
				return nil
			}
		}
		keys = (worldProps{numericNode(pose), r}).appendPose(keys, t*duration.Seconds())
		if len(r.diags) != before {
			return nil
		}
	}
	return keys
}
