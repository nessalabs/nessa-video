package main

import (
	"strings"
	"syscall/js"
	"testing"
)

// Run inside the wasm runtime. This exercises the JS value conversions as well
// as source-relative module loading, depth picking and last-good edit behavior.
func TestPreviewLoadsPicksAndCutsImportedGeometry(t *testing.T) {
	p := &preview{}
	p.renderer.EnablePicking = true
	const entry = "lesson/main.reel"
	module := "part probe\n  box color=#EF702A inspect=\"Housing\" description=\"Outside surface\""
	files := map[string]any{
		entry:                     "import probe from \"./parts/probe.reel\"\nvideo \"Orbit\"\nscene view 2s\n  world style=clay\n    camera eye=0,0,5 target=0,0,0\n    use probe",
		"lesson/parts/probe.reel": module,
	}
	load := func() js.Value {
		return js.ValueOf(p.load(js.Undefined(), []js.Value{js.ValueOf(entry), js.ValueOf(files)}))
	}
	if !load().Get("ok").Bool() {
		t.Fatal("failed to load module relative to entry")
	}
	args := []js.Value{js.ValueOf(0), js.ValueOf(128), js.ValueOf(72)}
	frame := js.ValueOf(p.frame(js.Undefined(), args))
	if !frame.InstanceOf(js.Global().Get("Uint8ClampedArray")) || frame.Length() != 128*72*4 {
		t.Fatal("expected RGBA pixels")
	}
	pick := func() js.Value {
		return js.ValueOf(p.pick(js.Undefined(), []js.Value{js.ValueOf(64), js.ValueOf(36)}))
	}
	if selected := pick(); selected.Get("label").String() != "Housing" || selected.Get("description").String() != "Outside surface" {
		t.Fatal("picked another surface")
	}
	files["lesson/parts/probe.reel"] = "part probe\n  box profile=openpbr"
	rejected := load()
	if rejected.Get("ok").Bool() || !strings.Contains(rejected.Get("diagnostics").Index(0).Get("message").String(), "OpenPBR") || pick().Get("label").String() != "Housing" {
		t.Fatal("an unsupported material must preserve the last good preview")
	}
	files["lesson/parts/probe.reel"] = module + " invalidProperty=1"
	bad := load()
	if bad.Get("ok").Bool() || bad.Get("diagnostics").Index(0).Get("file").String() != "lesson/parts/probe.reel" || pick().Get("label").String() != "Housing" {
		t.Fatal("an invalid edit must diagnose its module and keep the last good preview")
	}
	args = append(args, js.ValueOf(0), js.ValueOf(0), js.ValueOf(0), js.ValueOf(1), js.ValueOf(-1))
	p.frame(js.Undefined(), args)
	if !pick().IsNull() {
		t.Fatal("cut-away object still picked")
	}
}
