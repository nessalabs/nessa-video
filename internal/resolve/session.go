package resolve

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"

	"github.com/nessalabs/nessa-video/internal/diag"
	"github.com/nessalabs/nessa-video/internal/script"
)

// Session is owned by one sequential editor. Cache keys include line numbers
// to keep diagnostics and source links valid when declarations move.
type Session struct {
	blocks         map[int]sourceBlock
	scenes         map[string][32]byte
	parts          map[string][32]byte
	compiled       map[string]savedPart
	next           map[string]savedPart
	Parsed, Reused int
}
type sourceBlock struct {
	text string
	root *script.Node
}
type savedPart struct {
	digest     [32]byte
	geometry   partGeometry
	placements int
}

func cloneBlock(n *script.Node) *script.Node {
	copy := *n
	copy.Args = slices.Clone(n.Args)
	copy.Props = slices.Clone(n.Props)
	copy.Raw = slices.Clone(n.Raw)
	copy.Children = make([]*script.Node, len(n.Children))
	for i, c := range n.Children {
		copy.Children[i] = cloneBlock(c)
	}
	return &copy
}

func (s *Session) parse(src string) ([]*script.Node, diag.List) {
	if s == nil {
		return script.Parse(src)
	}
	s.Parsed, s.Reused = 0, 0
	s.scenes = nil
	s.parts = nil
	s.compiled = s.next
	s.next = map[string]savedPart{}
	// The complete parser remains authoritative for mixed scripts, external
	// dependencies, indented roots and malformed blocks.
	fallback := func() ([]*script.Node, diag.List) { s.blocks = nil; return script.Parse(src) }
	src = strings.ReplaceAll(src, "\r\n", "\n")
	lines := strings.Split(src, "\n")
	var starts []int
	for i, l := range lines {
		if l == "" || l[0] == ' ' || strings.HasPrefix(l, "# ") || l == "#" {
			continue
		}
		if !strings.HasPrefix(l, "video ") && !strings.HasPrefix(l, "part ") && !strings.HasPrefix(l, "let ") && !strings.HasPrefix(l, "scene ") {
			return fallback()
		}
		starts = append(starts, i)
	}
	if len(starts) == 0 {
		return fallback()
	}
	for _, prefix := range lines[:starts[0]] {
		trim := strings.TrimSpace(prefix)
		if trim != "" && trim != "#" && !strings.HasPrefix(trim, "# ") {
			return fallback()
		}
	}
	blocks := map[int]sourceBlock{}
	roots := make([]*script.Node, 0, len(starts))
	declarations := map[string]sourceBlock{}
	var shared strings.Builder
	for j, start := range starts {
		end := len(lines)
		if j+1 < len(starts) {
			end = starts[j+1]
		}
		text := strings.Join(lines[start:end], "\n")
		if strings.Contains(text, "albedo=") || strings.Contains(text, "file=") || strings.Contains(text, "detail=auto") {
			return fallback()
		}
		block := s.blocks[start]
		if block.text != text || block.root == nil {
			nodes, d := script.ParseAt(text, start+1)
			if len(d) > 0 || len(nodes) != 1 {
				return fallback()
			}
			block = sourceBlock{text, nodes[0]}
			s.Parsed++
		}
		n := block.root
		blocks[start] = block
		roots = append(roots, cloneBlock(n))
		if n.Kind == "video" || n.Kind == "let" {
			shared.WriteString(text)
			shared.WriteByte(0)
			continue
		}
		if len(n.Args) != 1 && n.Kind == "part" || len(n.Args) == 0 {
			return fallback()
		}
		if n.Kind == "scene" && (len(n.Children) != 1 || n.Children[0].Kind != "world") {
			return fallback()
		}
		key := n.Kind + " " + n.Args[0].Text
		if _, ok := declarations[key]; ok {
			return fallback()
		}
		declarations[key] = block
	}
	s.blocks = blocks
	global := sha256.Sum256([]byte(shared.String()))
	// Include all transitively used parts, even when only a nested definition
	// changes. Dynamic names conservatively invalidate incremental resolution.
	deps := map[string][]string{}
	for name, b := range declarations {
		var visit func(*script.Node) bool
		visit = func(n *script.Node) bool {
			for _, prop := range n.Props {
				if prop.Key == "triangles" || prop.Key == "file" || prop.Key == "albedo" || (prop.Key == "detail" && prop.Value != "high" && prop.Value != "low") {
					return false
				}
			}
			if n.Kind == "use" {
				if len(n.Args) != 1 || !identifierRE.MatchString(n.Args[0].Text) {
					return false
				}
				deps[name] = append(deps[name], "part "+n.Args[0].Text)
			}
			for _, ch := range n.Children {
				if !visit(ch) {
					return false
				}
			}
			return true
		}
		if !visit(b.root) {
			return roots, nil
		}
	}
	digests := map[string][32]byte{}
	active := map[string]bool{}
	var fingerprint func(string) ([32]byte, bool)
	fingerprint = func(name string) ([32]byte, bool) {
		if digest, ok := digests[name]; ok {
			return digest, true
		}
		b, ok := declarations[name]
		if !ok || active[name] {
			return [32]byte{}, false
		}
		active[name] = true
		h := sha256.New()
		h.Write(global[:])
		fmt.Fprintf(h, "%d:%s", b.root.Line, b.text)
		for _, dep := range deps[name] {
			k, ok := fingerprint(dep)
			if !ok {
				return [32]byte{}, false
			}
			h.Write(k[:])
		}
		delete(active, name)
		digest := [32]byte(h.Sum(nil))
		digests[name] = digest
		return digest, true
	}
	for key := range declarations {
		if _, ok := fingerprint(key); !ok {
			return roots, nil
		}
	}
	s.scenes = map[string][32]byte{}
	s.parts = map[string][32]byte{}
	for key, digest := range digests {
		if strings.HasPrefix(key, "scene ") {
			s.scenes[key[6:]] = digest
		} else if len(deps[key]) == 0 {
			s.parts[key[5:]] = digest
		}
	}
	return roots, nil
}

func (s *Session) SceneKey(name string) ([32]byte, bool) {
	if s == nil {
		return [32]byte{}, false
	}
	k, ok := s.scenes[name]
	return k, ok
}

// Leaf parts have no nested expansion charges. Reapply their exact budget
// to the new resolution. Never reuse diagnostics, imports or local variants.
func (p *worldParts) sessionPart(key partVariant) (partGeometry, bool, func(partGeometry)) {
	s := p.r.opt.Session
	if s == nil || p.local[key.decl] || len(key.decl.Args) != 1 || key.decl.File != "" {
		return partGeometry{}, false, nil
	}
	name := key.decl.Args[0].Text
	digest, ok := s.parts[name]
	if !ok {
		return partGeometry{}, false, nil
	}
	id := name + "\x00" + key.values
	if prev, ok := s.compiled[id]; ok && prev.digest == digest && prev.placements <= instanceExpansionBudget-p.r.generatedInstances {
		p.r.generatedInstances += prev.placements
		s.next[id] = prev
		s.Reused++
		return prev.geometry, true, nil
	}
	before, count := p.r.generatedInstances, len(p.r.diags)
	return partGeometry{}, false, func(g partGeometry) {
		if len(p.r.diags) == count && len(g.objects) > 0 {
			s.next[id] = savedPart{digest, g, p.r.generatedInstances - before}
		}
	}
}
