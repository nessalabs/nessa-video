package resolve

import (
	"strings"

	"github.com/nessalabs/nessa-video/internal/diag"
	"github.com/nessalabs/nessa-video/internal/script"
)

// Each parsed file owns a fresh environment. Resolve its values before the
// video, parts and 2D components read them, keeping every node in source order.
func (r *resolver) resolveVariables(nodes []*script.Node) {
	env := fileVariables{values: make(map[string]*fileVariable), diags: &r.diags}
	var names []string
	for _, n := range nodes {
		if n.Kind != "let" {
			continue
		}
		name, value, ok := variableDeclaration(n)
		if !ok {
			r.diags.Errorf(n.Pos, `use let name = value; quote values containing spaces`, "invalid let declaration")
			continue
		}
		if env.values[name] != nil {
			r.diags.Errorf(n.Pos, "choose a different variable name in this file", "duplicate variable %q", name)
			continue
		}
		env.values[name] = &fileVariable{value: value}
		names = append(names, name)
	}
	for _, name := range names {
		env.resolve(name, env.values[name].value.Pos)
	}
	for _, n := range nodes {
		switch n.Kind {
		case "let", "import": // declarations and module paths are handled separately
		default:
			env.apply(n)
		}
	}
}

func variableDeclaration(n *script.Node) (string, script.Arg, bool) {
	if !n.With && len(n.Children) == 0 {
		if len(n.Args) == 3 && len(n.Props) == 0 {
			name, equal := n.Args[0], n.Args[1]
			if !name.Quoted && !equal.Quoted && equal.Text == "=" && identifierRE.MatchString(name.Text) {
				return name.Text, n.Args[2], true
			}
		}
		if len(n.Args) == 0 && len(n.Props) == 1 {
			p := n.Props[0]
			if identifierRE.MatchString(p.Key) && (p.Value != "" || p.Quoted) {
				return p.Key, script.Arg{Pos: p.Pos, Text: p.Value, Quoted: p.Quoted}, true
			}
		}
	}
	return "", script.Arg{}, false
}

type fileVariable struct {
	value    script.Arg
	visiting bool
	resolved bool
}

type fileVariables struct {
	values   map[string]*fileVariable
	diags    *diag.List
	inserted int
}

func (env *fileVariables) resolve(name string, pos diag.Pos) string {
	v := env.values[name]
	if v == nil {
		env.diags.Errorf(pos, "declare the variable with let in this file", "unknown variable %q", name)
		return ""
	}
	if v.visiting {
		env.diags.Errorf(pos, "remove the circular reference between variables", "variable cycle involving %q", name)
		return ""
	}
	if !v.resolved {
		v.visiting = true
		v.value.Text = env.expand(v.value.Text, v.value.Pos)
		v.visiting = false
		v.resolved = true
	}
	return v.value.Text
}

// Only inspect the parsed line's arguments and properties. In particular, raw
// code and mesh payloads can contain ${...} verbatim, even in their JSON URIs.
func (env *fileVariables) apply(n *script.Node) {
	if n.Kind == "let" {
		env.diags.Errorf(n.Pos, "move the declaration to file scope after the imports", "let must be at the top level")
		return
	}
	for i, a := range n.Args {
		n.Args[i].Text = env.expand(a.Text, a.Pos)
	}
	for i, p := range n.Props {
		n.Props[i].Value = env.expand(p.Value, p.Pos)
	}
	for _, ch := range n.Children {
		env.apply(ch)
	}
}

func (env *fileVariables) expand(text string, pos diag.Pos) string {
	prefix, rest, found := strings.Cut(text, "${")
	if !found {
		return text
	}
	var out strings.Builder
	for found {
		out.WriteString(prefix)
		name, tail, closed := strings.Cut(rest, "}")
		if !closed || !identifierRE.MatchString(name) {
			env.diags.Errorf(pos, "use a variable reference such as ${hullColor}", "invalid variable reference")
			return ""
		}
		value := env.resolve(name, pos)
		// Repeated concatenation of a previous variable can grow exponentially.
		// Charge inserted bytes, leaving literal source and raw blocks uncapped.
		const expansionBudget = 32 << 20
		if len(value) > expansionBudget-env.inserted {
			env.diags.Errorf(pos, "reduce repeated variable substitutions", "variable expansion exceeds %d bytes in one file", expansionBudget)
			return ""
		}
		env.inserted += len(value)
		out.WriteString(value)
		prefix, rest, found = strings.Cut(tail, "${")
	}
	out.WriteString(prefix)
	return out.String()
}
