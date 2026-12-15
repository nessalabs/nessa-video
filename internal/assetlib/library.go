// Package assetlib embeds the editable Reel models shipped with the CLI.
package assetlib

import (
	"embed"
	"fmt"
	"strings"
	"sync"

	"github.com/nessalabs/nessa-video/internal/script"
)

const Prefix = "reel:alpha/"

//go:embed models/*.reel
var files embed.FS

func Read(path string) ([]byte, error) {
	name, ok := strings.CutPrefix(path, Prefix)
	if !ok || strings.ContainsAny(name, "/\\") || !strings.HasSuffix(name, ".reel") {
		return nil, fmt.Errorf("invalid asset module %q", path)
	}
	return files.ReadFile("models/" + name)
}

// Model holds a standalone declaration and its module's import path.
type Model struct {
	Name, Pack, Tint, Source string
}

func (m Model) Import() string {
	return fmt.Sprintf("import %s from %q", m.Name, Prefix+m.Pack+".reel")
}

func Models() ([]Model, error) {
	entries, err := files.ReadDir("models")
	if err != nil {
		return nil, err
	}
	var out []Model
	for _, entry := range entries {
		data, err := Read(Prefix + entry.Name())
		if err != nil {
			return nil, err
		}
		nodes, ds := script.Parse(string(data))
		if ds.HasErrors() {
			return nil, fmt.Errorf("%s: %v", entry.Name(), ds)
		}
		lines := strings.Split(string(data), "\n")
		for i, n := range nodes {
			if n.Kind != "part" || len(n.Args) != 1 {
				return nil, fmt.Errorf("expected part at %s:%d", entry.Name(), n.Line)
			}
			end := len(lines)
			if i+1 < len(nodes) {
				end = nodes[i+1].Line - 1
			}
			tint, _ := n.Prop("tint:color")
			out = append(out, Model{Name: n.Args[0].Text, Pack: strings.TrimSuffix(entry.Name(), ".reel"), Tint: tint, Source: strings.TrimSpace(strings.Join(lines[n.Line-1:end], "\n")) + "\n"})
		}
	}
	return out, nil
}

// Lookup is built once per process. Geometry remains lazy and per variant.
var index = sync.OnceValues(func() (map[string]string, error) {
	ms, err := Models()
	if err != nil {
		return nil, err
	}
	result := map[string]string{}
	for _, m := range ms {
		if result[m.Name] != "" {
			return nil, fmt.Errorf("duplicate model %s", m.Name)
		}
		result[m.Name] = Prefix + m.Pack + ".reel"
	}
	return result, nil
})

func Path(name string) (string, error) {
	names, err := index()
	if err != nil {
		return "", err
	}
	if names[name] == "" {
		return "", unknownAsset(name, names)
	}
	return names[name], nil
}
