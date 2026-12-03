// Count the Reel syntax written in a source corpus, before imports and actions expand.
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nessalabs/nessa-video/internal/script"
)

type site struct {
	file string
	line int
}

type form struct {
	scope, text string
}

type inventory map[form][]site

func (i inventory) visit(nodes []*script.Node, scope, file string) {
	for _, n := range nodes {
		name := n.Kind
		if name == "do" && len(n.Args) > 0 {
			name += " " + n.Args[0].Text
		}
		at := site{file, n.Pos.Line}
		f := form{scope, name}
		i[f] = append(i[f], at)
		for _, prop := range n.Props {
			f := form{scope, name + " " + prop.Key + "="}
			i[f] = append(i[f], at)
		}
		childScope := scope
		switch n.Kind {
		case "world", "scene", "part", "action", "define", "sequence", "tokens", "style", "video":
			childScope = n.Kind
		}
		i.visit(n.Children, childScope, file)
	}
}

func report(root, sites string) error {
	terms := inventory{}
	files := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".reel" {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		nodes, diags := script.Parse(string(src))
		if len(diags) > 0 {
			return fmt.Errorf("%s:%s", path, diags[0])
		}
		files++
		terms.visit(nodes, "file", path)
		return nil
	})
	if err != nil {
		return err
	}
	if files == 0 {
		return fmt.Errorf("no .reel files under %s", root)
	}
	fmt.Printf("# %s (%d files)\nscope\tform\tuses\tfiles\n", root, files)
	var forms []form
	for f := range terms {
		if sites == "" || f.text == sites {
			forms = append(forms, f)
		}
	}
	slices.SortFunc(forms, func(a, b form) int {
		if a.scope != b.scope {
			return strings.Compare(a.scope, b.scope)
		}
		return strings.Compare(a.text, b.text)
	})
	for _, f := range forms {
		locations := terms[f]
		distinct := map[string]bool{}
		for _, at := range locations {
			distinct[at.file] = true
		}
		fmt.Printf("%s\t%s\t%d\t%d\n", f.scope, f.text, len(locations), len(distinct))
		if sites != "" {
			for _, at := range locations {
				fmt.Printf("  %s:%d\n", at.file, at.line)
			}
		}
	}
	return nil
}

func main() {
	sites := flag.String("sites", "", "show source locations for an exact form, e.g. 'do place' or 'use snap='")
	flag.Parse()
	roots := flag.Args()
	if len(roots) == 0 {
		roots = []string{"examples", "internal/resolve/stdlib"}
	}
	for _, root := range roots {
		if err := report(root, *sites); err != nil {
			log.Fatal(err)
		}
	}
}
