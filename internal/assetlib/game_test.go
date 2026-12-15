package assetlib

import (
	"strings"
	"testing"
)

func TestStarterAssets(t *testing.T) {
	first := map[string]string{}
	for _, p := range starters {
		path, err := Path(p.name)
		if err != nil {
			t.Fatal(err)
		}
		if p.world == "" && DefaultRole(p.name, path) != p.role {
			t.Errorf("incorrect default for %s", p.name)
		}
		queries := strings.Fields(p.aliases)
		if first[p.role] == "" {
			queries = append(queries, p.role)
			first[p.role] = p.name
		}
		for _, q := range queries {
			got, err := GamePlacement(q)
			if err != nil || got != p.line() {
				t.Errorf("%q: %q %v", q, got, err)
			}
		}
	}
}
