package theme_test

import (
	"slices"
	"testing"

	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/internal/theme"
)

func TestBuiltinThemesParseCleanly(t *testing.T) {
	want := []string{"hairline", "paper"}
	names := theme.Names()
	for _, w := range want {
		if !slices.Contains(names, w) {
			t.Fatalf("theme.Names() = %v, missing %q", names, w)
		}
		src, ok := theme.Builtin(w)
		if !ok || src == "" {
			t.Fatalf("theme.Builtin(%q) missing or empty", w)
		}
		nodes, diags := script.Parse(src)
		if len(diags) > 0 {
			t.Errorf("theme %q parsed with diagnostics: %v", w, diags)
		}
		if len(nodes) == 0 {
			t.Errorf("theme %q parsed to zero nodes", w)
		}
	}
	if theme.Default != "hairline" {
		t.Errorf("theme.Default = %q, want %q", theme.Default, "hairline")
	}
	if !slices.IsSorted(names) {
		t.Errorf("theme.Names() = %v is not sorted", names)
	}
}

func TestPaperExtendsHairline(t *testing.T) {
	src, ok := theme.Builtin("paper")
	if !ok {
		t.Fatal("paper theme not found")
	}
	nodes, diags := script.Parse(src)
	if len(diags) > 0 {
		t.Fatalf("paper parsed with diagnostics: %v", diags)
	}
	if len(nodes) == 0 {
		t.Fatal("paper parsed to zero nodes")
	}
	first := nodes[0]
	if first.Kind != "extends" || len(first.Args) != 1 || first.Args[0].Text != "hairline" {
		t.Fatalf("paper first node = %q %v, want `extends hairline`", first.Kind, first.Args)
	}

	var tokens *script.Node
	for _, n := range nodes {
		if n.Kind == "tokens" {
			tokens = n
			break
		}
	}
	if tokens == nil {
		t.Fatal("paper theme missing tokens block")
	}
	got := map[string]string{}
	for _, ch := range tokens.Children {
		if len(ch.Args) > 0 {
			got[ch.Kind] = ch.Args[0].Text
		}
	}
	for k, want := range map[string]string{
		"bg":        "#F7F5F0",
		"panel":     "#FFFFFF",
		"ink":       "#1C1E26",
		"hi":        "#11131A",
		"ink-2":     "#4A5060",
		"ink-3":     "#666D7E",
		"ink-dim":   "#9AA0AE",
		"title-ink": "#555B6B",
		"line-0":    "#D8D6CE",
		"line-1":    "#9DA2AE",
		"line-2":    "#1C1E26",
	} {
		if got[k] != want {
			t.Errorf("paper token %q = %q, want %q", k, got[k], want)
		}
	}
}

func TestHairlineDefinesReusableComponents(t *testing.T) {
	src, ok := theme.Builtin("hairline")
	if !ok {
		t.Fatal("hairline theme not found")
	}
	nodes, diags := script.Parse(src)
	if len(diags) > 0 {
		t.Fatalf("hairline parsed with diagnostics: %v", diags)
	}
	defs := map[string]*script.Node{}
	for _, n := range nodes {
		if n.Kind == "define" && len(n.Args) > 0 {
			defs[n.Args[0].Text] = n
		}
	}
	for _, name := range []string{"service", "panel", "compare", "steps"} {
		if defs[name] == nil {
			t.Errorf("hairline missing component definition %q", name)
		}
	}
}
