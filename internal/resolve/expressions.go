package resolve

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/internal/script"
)

// Parse only decimal arithmetic. The existing field readers remain responsible
// for units, ranges and diagnostics when a component does not evaluate.
var decimal = regexp.MustCompile(`^(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?`)

type expression struct{ rest string }

func (e *expression) take(set string) byte {
	e.rest = strings.TrimSpace(e.rest)
	if len(e.rest) == 0 || !strings.ContainsRune(set, rune(e.rest[0])) {
		return 0
	}
	c := e.rest[0]
	e.rest = e.rest[1:]
	return c
}

func (e *expression) eval(level, depth int) float64 {
	if depth > 64 {
		return math.NaN()
	}
	if level == 2 {
		sign := e.take("+-")
		var v float64
		if e.take("(") != 0 {
			v = e.eval(0, depth+1)
			if e.take(")") == 0 {
				return math.NaN()
			}
		} else {
			s := decimal.FindString(e.rest)
			if s == "" {
				return math.NaN()
			}
			e.rest = e.rest[len(s):]
			v, _ = strconv.ParseFloat(s, 64)
		}
		if sign == '-' {
			return -v
		}
		return v
	}
	ops := [2]string{"+-", "*/"}[level]
	v := e.eval(level+1, depth)
	for {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return math.NaN()
		}
		op := e.take(ops)
		if op == 0 {
			return v
		}
		rhs := e.eval(level+1, depth)
		if math.IsInf(rhs, 0) {
			return math.NaN()
		}
		switch op {
		case '+':
			v += rhs
		case '-':
			v -= rhs
		case '*':
			v *= rhs
		case '/':
			v /= rhs
		}
	}
}

func arithmetic(raw string) string {
	if !strings.ContainsAny(raw, "+-*/()") {
		return raw
	}
	parts := strings.Split(raw, ",")
	for i, s := range parts {
		if _, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
			continue
		}
		e := expression{s}
		v := e.eval(0, 0)
		if e.rest != "" || math.IsNaN(v) || math.IsInf(v, 0) {
			return raw
		}
		parts[i] = strconv.FormatFloat(v, 'f', -1, 64)
	}
	return strings.Join(parts, ",")
}

func numericNode(n *script.Node) *script.Node {
	if n.Kind == "fence" {
		return n
	}
	cp := *n
	cp.Props = slices.Clone(n.Props)
	for j, p := range cp.Props {
		// Defer part arguments until the declaration supplies their type.
		if n.Kind == "use" && !strings.Contains(" at rotate scale offset clearance pivot ", " "+p.Key+" ") {
			continue
		}
		switch p.Key {
		case "file", "albedo", "description", "inspect", "counter":
			continue
		}
		cp.Props[j].Value = arithmetic(p.Value)
	}
	switch n.Kind {
	case "point", "section", "repeat", "ring", "vertex":
		cp.Args = slices.Clone(n.Args)
		for j, a := range cp.Args {
			cp.Args[j].Text = arithmetic(a.Text)
		}
	}
	// Object builders read their own control points and pose keys directly.
	// Group bodies are evaluated later in their own parameter environment.
	switch n.Kind {
	case "world", "motion", "foot", "grid", "radial", "repeat", "part", "scatter":
	default:
		cp.Children = slices.Clone(n.Children)
		for j, c := range cp.Children {
			if (n.Kind == "along" || n.Kind == "pattern") && c.Kind != "point" {
				continue
			}
			cp.Children[j] = numericNode(c)
		}
	}
	return &cp
}

func validParameter(typ, value string) bool {
	switch typ {
	case "number":
		v, err := strconv.ParseFloat(value, 64)
		return err == nil && !math.IsNaN(v) && !math.IsInf(v, 0)
	case "int":
		_, err := strconv.Atoi(value)
		return err == nil
	case "color":
		_, err := strconv.ParseUint(strings.TrimPrefix(value, "#"), 16, 24)
		return len(value) == 7 && value[0] == '#' && err == nil
	case "vec3":
		xyz := strings.Split(value, ",")
		return len(xyz) == 3 && validParameter("number", strings.TrimSpace(xyz[0])) && validParameter("number", strings.TrimSpace(xyz[1])) && validParameter("number", strings.TrimSpace(xyz[2]))
	case "bool":
		return value == "true" || value == "false"
	case "", "string":
		return true
	}
	return false
}

func (p *worldParts) repeat(n *script.Node, scope map[string]*script.Node) partGeometry {
	q := worldProps{n, p.r}
	q.propertyKeys("count")
	q.uniqueProps()
	raw, has := n.Prop("count")
	if !has && len(n.Args) == 1 {
		raw = n.Args[0].Text
	}
	count, err := strconv.Atoi(raw)
	if err != nil || count < 0 || count > 1000 || len(n.Children) == 0 || n.With || len(n.Args) > 1 || (has && len(n.Args) > 0) {
		p.r.diags.Errorf(n.Pos, "indent objects under repeat count=3, with a count from 0 to 1000", "invalid 3D repeat")
		return partGeometry{}
	}
	// Charge the iteration before expanding its body, including empty loops.
	if !p.reserve(n, count, len(n.Children)) {
		return partGeometry{}
	}
	var result partGeometry
	for i := range count {
		body := p.children(n, scope, map[string]string{"index": strconv.Itoa(i), "i": strconv.Itoa(i + 1)})
		result.objects = append(result.objects, body.objects...)
		result.children = append(result.children, body.children...)
		if len(body.objects) == 0 && p.r.diags.HasErrors() {
			break
		}
	}
	return result
}
