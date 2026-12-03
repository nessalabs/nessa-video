package resolve

import (
	"strings"

	"github.com/nessalabs/nessa-video/internal/diag"
	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/scene3d"
)

// An action describes the motion of the use that invokes it. It binds values
// and references in the caller's frame, and motion names in its own module.
func (r *resolver) actionName(n *script.Node) string {
	if n.With || len(n.Args) == 0 || n.Args[0].Quoted || !identifierRE.MatchString(n.Args[0].Text) {
		r.diags.Errorf(n.Pos, "use action NAME required optional=default", "action needs an identifier")
		return ""
	}
	seen := map[string]bool{}
	parameter := func(name string, pos diag.Pos) {
		if !identifierRE.MatchString(name) {
			r.diags.Errorf(pos, "choose an identifier such as duration", "invalid action parameter %q", name)
		} else if seen[name] {
			r.diags.Errorf(pos, "declare each parameter once", "duplicate action parameter %q", name)
		}
		seen[name] = true
	}
	for _, a := range n.Args[1:] {
		if a.Quoted {
			r.diags.Errorf(a.Pos, "write required parameter names without quotes", "quoted action parameter")
		}
		parameter(a.Text, a.Pos)
	}
	for _, p := range n.Props {
		parameter(p.Key, p.Pos)
		if varRe.MatchString(p.Value) {
			r.diags.Errorf(p.Pos, "give a literal default or require the parameter", "action default cannot reference other parameters")
		}
	}
	if len(n.Children) == 0 {
		r.diags.Errorf(n.Pos, "indent a motion or a pose track", "empty action %q", n.Args[0].Text)
	}
	for _, child := range n.Children {
		if len(child.Children) != 0 || child.With {
			r.diags.Errorf(child.Pos, "use flat motion instructions in an action", "invalid action instruction %q", child.Kind)
		}
		switch child.Kind {
		case "pose":
		case "do", "transfer", "locomote", "oscillate":
			if len(n.Children) != 1 {
				r.diags.Errorf(child.Pos, "use a single driver or a series of pose keys", "mixed motions in action %q", n.Args[0].Text)
			}
		default:
			r.diags.Errorf(child.Pos, "use do, transfer, locomote, oscillate or pose under action", "unknown action instruction %q", child.Kind)
		}
	}
	return n.Args[0].Text
}

func (r *resolver) expandAction(call *script.Node) []*script.Node {
	invocation := call.Pos
	seen := map[*script.Node]bool{}
	for {
		p := worldProps{call, r}
		p.noChildren()
		p.uniqueProps()
		if call.With || len(call.Args) != 1 || call.Args[0].Quoted {
			r.diags.Errorf(call.Pos, "use do NAME key=value under a part instance", "do needs one action name")
			return nil
		}
		name := call.Args[0].Text
		def := r.scope(call.File).actions[name]
		if def == nil {
			r.diags.Errorf(call.Pos, "declare the action or import it at the top of this file", "unknown action %q", name)
			return nil
		}
		if seen[def] {
			r.diags.Errorf(call.Pos, "remove the circular do call", "cyclic action %q", name)
			return nil
		}
		seen[def] = true
		values := map[string]string{}
		positions := map[string]diag.Pos{}
		for _, a := range def.Args[1:] {
			value, ok := call.Prop(a.Text)
			if !ok {
				r.diags.Errorf(call.Pos, "supply "+a.Text+"= on do "+name, "missing action parameter %q", a.Text)
				return nil
			}
			values[a.Text] = value
		}
		for _, prop := range def.Props {
			values[prop.Key] = prop.Value
		}
		for _, arg := range call.Props {
			if _, known := values[arg.Key]; !known {
				p.bad(arg.Key, "action parameters: "+strings.Join(keys(values), ", "))
				return nil
			}
			values[arg.Key], positions[arg.Key] = arg.Value, arg.Pos
		}
		body := make([]*script.Node, len(def.Children))
		for i, child := range def.Children {
			n := subst(child, values, &r.diags, false)
			// Point errors in forwarded values back to their original use site.
			for j, prop := range child.Props {
				key := strings.TrimPrefix(strings.TrimSuffix(prop.Value, "}"), "{")
				if pos, found := positions[key]; found && prop.Value == "{"+key+"}" {
					n.Props[j].Pos = pos
				}
			}
			body[i] = n
			if n.Kind != "do" {
				n.Pos = invocation
			}
		}
		if len(body) != 1 || body[0].Kind != "do" {
			return body
		}
		call = body[0]
	}
}

func (p worldProps) withTransfer(placement *scene3d.Placement, refs localReferences, pins map[string]scene3d.Vec) *scene3d.Placement {
	p.keys("from to via duration delay pin")
	p.uniqueProps()
	p.noChildren()
	anchor := func(key string) *scene3d.Object {
		name, ok := p.Prop(key)
		if !ok {
			p.r.diags.Errorf(p.Pos, "use a landmark or a named instance such as cart.seat", "transfer needs %s=", key)
			return nil
		}
		target, err := refs.anchor(name, nil)
		if err != nil {
			p.bad(key, err.Error())
			return nil
		}
		return target
	}
	from, to := anchor("from"), anchor("to")
	if from == nil || to == nil {
		return nil
	}
	duration, delay, ok := p.travelTiming("transfer")
	if !ok {
		return nil
	}
	var pin scene3d.Vec
	if name, _ := p.Prop("pin"); name != "" {
		pin, ok = pins[name]
		if !ok {
			p.bad("pin", "choose a local landmark on the part being moved")
			return nil
		}
	}
	var result *scene3d.Placement
	var err error
	via, _ := p.Prop("via")
	if identifierRE.MatchString(via) {
		path := refs.paths[refs.lookup(p, "via", "path")]
		if path == nil {
			return nil
		}
		result, err = placement.WithTransfer(path, *from, *to, pin, duration, delay)
	} else {
		var bends []scene3d.Vec
		for _, tuple := range strings.Fields(via) {
			x, remaining, _ := strings.Cut(tuple, ",")
			y, z, _ := strings.Cut(remaining, ",")
			a, xOK := geometryNumber(x)
			b, yOK := geometryNumber(y)
			c, zOK := geometryNumber(z)
			if !xOK || !yOK || !zOK {
				p.bad("via", "use a local path name or one or more whitespace-separated X,Y,Z bends; quote multiple bends")
				return nil
			}
			bends = append(bends, scene3d.Vec{X: a, Y: b, Z: c})
		}
		result, err = placement.WithTransferVia(bends, *from, *to, pin, duration, delay)
	}
	if err != nil {
		p.r.diags.Errorf(p.Pos, "check the path, endpoints, travel time and instance transform", "invalid transfer: %v", err)
		return nil
	}
	return result
}
