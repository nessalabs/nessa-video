package resolve

import (
	"reflect"
	"strings"
	"testing"
)

func TestSessionInvalidation(t *testing.T) {
	src := `video "T"
part rack
  box scale=1,2,1
scene A 1s
  world style=clay
    use rack
`
	s := &Session{}
	for _, code := range []string{src, src, strings.Replace(src, "box", "thing", 1), src, "\n" + src, strings.Replace(src, "box", "box albedo=missing.png", 1), src + "scene B 1s\n  world\n    use rack\n", strings.Replace(src, "scale=1", "at=bad scale=1", 1)} {
		r := ScriptWith(code, Options{Session: s})
		fresh := Script(code)
		if !reflect.DeepEqual(fresh.Diags, r.Diags) {
			t.Fatalf("%q diagnostics %v != %v", code, r.Diags, fresh.Diags)
		}
		if !r.Diags.HasErrors() && !reflect.DeepEqual(fresh.Video.Scenes[0].World, r.Video.Scenes[0].World) {
			t.Fatal("stale world", code)
		}
	}
}
