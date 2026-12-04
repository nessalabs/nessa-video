package resolve

import (
	"embed"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/script"
)

//go:embed stdlib/*.reel
var standardModules embed.FS

// Each file has its own namespace. A binding points back to the original
// declaration, so expanding a component sees its dependencies and source file.
type reelModule struct {
	names     map[string]*script.Node
	materials map[string]namedMaterial
	parts     map[string]*script.Node
	actions   map[string]*script.Node
	defs      map[string]*def
	seqs      map[string]*seq
}

func newModule(themes map[string]*def) *reelModule {
	m := &reelModule{
		names:     map[string]*script.Node{},
		parts:     map[string]*script.Node{},
		actions:   map[string]*script.Node{},
		materials: map[string]namedMaterial{},
		defs:      map[string]*def{},
		seqs:      map[string]*seq{},
	}
	maps.Copy(m.defs, themes)
	return m
}

func (r *resolver) scope(file string) *reelModule {
	if m := r.modules[file]; m != nil {
		return m
	}
	return r.entry
}

func (r *resolver) partScope(n *script.Node) map[string]*script.Node {
	return r.scope(n.File).parts
}

// Theme positions are descriptive labels. Only imported scripts introduce a
// new asset directory. The read callback continues to own all filesystem I/O.
func (r *resolver) assetPath(n *script.Node, path string) string {
	if r.modules[n.File] != nil && !filepath.IsAbs(path) {
		return filepath.Join(filepath.Dir(n.File), path)
	}
	return filepath.Clean(path)
}

func (r *resolver) collectModule(m *reelModule, nodes []*script.Node, chain []string) {
	seenDeclaration := false
	for _, n := range nodes {
		if n.Kind == "import" {
			if seenDeclaration {
				r.diags.Errorf(n.Pos, "move this import to the top of its file", "imports must precede all other declarations")
			} else {
				r.importComponent(m, n, chain)
			}
			continue
		}
		seenDeclaration = true
		switch n.Kind {
		case "let": // already evaluated within its own file
		case "material":
			mat := (worldProps{n, r}).declaredMaterial()
			if mat.name != "" && r.bind(m, mat.name, n) {
				m.materials[mat.name] = mat
			}
		case "part":
			props := worldProps{n, r}
			name := props.declaredPartName()
			if name != "" && r.bind(m, name, n) {
				m.parts[name] = n
			}
		case "action":
			if name := r.actionName(n); name != "" && r.bind(m, name, n) {
				m.actions[name] = n
			}
		case "define", "sequence":
			if len(n.Args) > 0 && !n.Args[0].Quoted && !r.bind(m, n.Args[0].Text, n) {
				continue
			}
			if n.Kind == "define" {
				r.define(m, n, false)
			} else {
				r.sequence(m, n)
			}
		default:
			if len(chain) > 0 {
				r.diags.Errorf(n.Pos, "put scenes in the entry script and reusable materials, parts, actions, definitions and sequences in modules", "unexpected %q in component module", n.Kind)
			}
		}
	}
}

func (r *resolver) bind(m *reelModule, name string, decl *script.Node) bool {
	if earlier := m.names[name]; earlier != nil {
		r.diags.Errorf(decl.Pos, fmt.Sprintf("the first binding is at %s", earlier.Pos), "component %q is defined twice", name)
		return false
	}
	m.names[name] = decl
	return true
}

type importName struct {
	exported, local string
}

// The line grammar keeps punctuation in bare words. Normalize just the
// named-import list so both "{a, b}" and "{ a as local, b }" work.
func importNames(args []script.Arg) ([]importName, bool) {
	if len(args) == 1 && !args[0].Quoted && identifierRE.MatchString(args[0].Text) {
		return []importName{{args[0].Text, args[0].Text}}, true
	}
	var words []string
	for _, arg := range args {
		if arg.Quoted {
			return nil, false
		}
		words = append(words, arg.Text)
	}
	list, ok := strings.CutPrefix(strings.Join(words, " "), "{")
	if !ok {
		return nil, false
	}
	list, ok = strings.CutSuffix(list, "}")
	if !ok {
		return nil, false
	}
	var names []importName
	for item := range strings.SplitSeq(list, ",") {
		fields := strings.Fields(item)
		if len(fields) != 1 && (len(fields) != 3 || fields[1] != "as") {
			return nil, false
		}
		name := importName{fields[0], fields[len(fields)-1]}
		if !identifierRE.MatchString(name.exported) || !identifierRE.MatchString(name.local) {
			return nil, false
		}
		names = append(names, name)
	}
	return names, true
}

func (r *resolver) importComponent(m *reelModule, n *script.Node, chain []string) {
	args := n.Args
	last := len(args) - 1
	if n.With || len(args) < 3 || len(n.Props) != 0 || len(n.Children) != 0 || args[last-1].Quoted ||
		args[last-1].Text != "from" || !args[last].Quoted {
		r.diags.Errorf(n.Pos, `use import porthole from "./parts/porthole.reel"`, "invalid component import")
		return
	}
	names, ok := importNames(args[:last-1])
	if !ok {
		r.diags.Errorf(n.Pos, `give one name or a list such as { porthole as viewport, lamp }`, "invalid component import list")
		return
	}
	path := args[last].Text
	if strings.Contains(path, "${") {
		r.diags.Errorf(args[last].Pos, "write a literal module path", "imports cannot reference variables")
		return
	}
	if name, builtin := strings.CutPrefix(path, "std:"); builtin {
		if !identifierRE.MatchString(name) {
			r.diags.Errorf(args[last].Pos, "use a built-in module such as std:markers", "invalid standard module %q", path)
			return
		}
	} else if filepath.Ext(path) != ".reel" || strings.Contains(path, "://") {
		r.diags.Errorf(args[last].Pos, `use a local .reel file path, such as "./parts.reel"`, "invalid module path %q", path)
		return
	} else {
		path = r.assetPath(n, path)
	}
	other := r.readModule(n, path, chain)
	if other == nil {
		return
	}
	for _, name := range names {
		decl := other.names[name.exported]
		if decl == nil || decl.Kind == "import" {
			r.diags.Errorf(n.Pos, "name a top-level material, part, action, define or sequence declared in that file", "%s does not declare %q", path, name.exported)
			continue
		}
		if (decl.Kind == "define" || decl.Kind == "sequence") && (c.IsBuiltinKind(name.local) || c.IsVerb(name.local) || name.local == "world") {
			r.diags.Errorf(n.Pos, "choose a distinct local name with as", "%q is a built-in kind and cannot be rebound", name.local)
			continue
		}
		if !r.bind(m, name.local, n) {
			continue
		}
		switch decl.Kind {
		case "material":
			m.materials[name.local] = other.materials[name.exported]
		case "part":
			m.parts[name.local] = other.parts[name.exported]
		case "action":
			m.actions[name.local] = other.actions[name.exported]
		case "define":
			m.defs[name.local] = other.defs[name.exported]
		case "sequence":
			m.seqs[name.local] = other.seqs[name.exported]
		}
	}
}

func (r *resolver) readModule(n *script.Node, path string, chain []string) *reelModule {
	if slices.Contains(chain, path) {
		r.diags.Errorf(n.Pos, "remove the circular import", "import cycle: %s", strings.Join(append(slices.Clone(chain), path), " -> "))
		return nil
	}
	if m, seen := r.modules[path]; seen {
		return m
	}
	var data []byte
	var err error
	if name, builtin := strings.CutPrefix(path, "std:"); builtin && filepath.Ext(path) == "" {
		data, err = standardModules.ReadFile("stdlib/" + name + ".reel")
		if err != nil {
			r.diags.Errorf(n.Pos, "built-in modules: std:markers, std:instruments, std:actions, std:people, std:materials", "unknown standard module %q", path)
			return nil
		}
	} else if r.opt.ReadFile == nil {
		r.diags.Errorf(n.Pos, "provide a script directory or declare the component in this script", "module %q cannot be read here", path)
		return nil
	} else {
		data, err = r.opt.ReadFile(path)
	}
	if err != nil {
		r.diags.Errorf(n.Pos, "module paths are relative to the file containing the import", "cannot read module %q: %v", path, err)
		return nil
	}
	nodes, diags := script.Parse(string(data))
	script.SetFile(nodes, path)
	for _, d := range diags {
		d.Pos.File = path
		r.diags = append(r.diags, d)
	}
	r.resolveVariables(nodes)
	m := newModule(r.themeDefs)
	r.modules[path] = m
	r.collectModule(m, nodes, append(chain, path))
	return m
}
