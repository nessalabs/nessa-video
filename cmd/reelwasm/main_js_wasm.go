// Command reelwasm exposes Reel's resolver and 3D renderer to the browser.
package main

import (
	"fmt"
	"image"
	"math"
	"path"
	"syscall/js"

	"github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/motion"
	"github.com/nessalabs/nessa-video/internal/resolve"
	"github.com/nessalabs/nessa-video/scene3d"
)

type preview struct {
	video    *composition.Video
	renderer scene3d.Renderer
	canvas   *image.RGBA
	last     *scene3d.World
}

func main() {
	p := &preview{}
	p.renderer.EnablePicking = true
	js.Global().Set("reelPreview", map[string]any{
		"load":  js.FuncOf(p.load),
		"frame": js.FuncOf(p.frame),
		"pick":  js.FuncOf(p.pick),
	})
	select {}
}

// Lookups only touch the supplied file map. Normalize both sides so sibling
// imports and resources resolve the same way as in the native CLI.
func readFiles(entry string, files js.Value) ([]byte, resolve.Options, error) {
	table := make(map[string]js.Value)
	keys := js.Global().Get("Object").Call("keys", files)
	for i := 0; i < keys.Length(); i++ {
		name := keys.Index(i).String()
		clean := path.Clean(name)
		if _, exists := table[clean]; exists {
			return nil, resolve.Options{}, fmt.Errorf("more than one file has path %q", clean)
		}
		table[clean] = files.Get(name)
	}
	read := func(name string) ([]byte, error) {
		value, ok := table[name]
		if !ok {
			return nil, fmt.Errorf("file %q is missing", name)
		}
		if value.Type() == js.TypeString {
			return []byte(value.String()), nil
		}
		if value.Type() == js.TypeObject && value.InstanceOf(js.Global().Get("Uint8Array")) {
			data := make([]byte, value.Length())
			js.CopyBytesToGo(data, value)
			return data, nil
		}
		return nil, fmt.Errorf("file %q needs text or a Uint8Array", name)
	}
	source, err := read(path.Clean(entry))
	return source, resolve.Options{ReadFile: func(name string) ([]byte, error) {
		return read(resolvePath(entry, name))
	}}, err
}

func resolvePath(entry, name string) string {
	if path.IsAbs(name) {
		return path.Clean(name)
	}
	return path.Join(path.Dir(entry), name)
}

func (p *preview) load(_ js.Value, args []js.Value) any {
	entry := ""
	if len(args) > 0 && args[0].Type() == js.TypeString {
		entry = args[0].String()
	}
	report := map[string]any{"ok": false, "scenes": []any{}, "width": 0, "height": 0, "fps": 0}
	fail := func(message string) any {
		report["diagnostics"] = []any{map[string]any{"severity": "error", "message": message, "hint": "supply the entry .reel file and its dependencies", "file": entry, "line": 1, "col": 1}}
		return report
	}
	if len(args) != 2 || entry == "" || args[1].Type() != js.TypeObject || js.Global().Get("Array").Call("isArray", args[1]).Bool() {
		return fail("load expects an entry path and an object mapping paths to files")
	}
	src, opt, err := readFiles(entry, args[1])
	if err != nil {
		return fail(err.Error())
	}
	res := resolve.ScriptWith(string(src), opt)
	diagnostics := make([]any, 0, len(res.Diags))
	for _, d := range res.Diags {
		file := entry
		if d.Pos.File != "" {
			file = resolvePath(entry, d.Pos.File)
		}
		diagnostics = append(diagnostics, map[string]any{"severity": string(d.Severity), "message": d.Msg, "hint": d.Hint, "file": file, "line": d.Pos.Line, "col": d.Pos.Col})
	}
	report["diagnostics"] = diagnostics
	if res.Diags.HasErrors() {
		return report
	}
	v := res.Video
	plan := motion.New(v, motion.TimingsFrom(v.Tokens))
	scenes := make([]any, 0, len(v.Scenes))
	for index, sc := range v.Scenes {
		scenes = append(scenes, map[string]any{"index": index, "name": sc.Name, "duration": plan.Scenes[index].Dur, "hasWorld": sc.World != nil})
	}
	p.video, p.last = v, nil
	report["ok"], report["scenes"] = true, scenes
	report["title"], report["width"], report["height"], report["fps"] = v.Title, v.Width, v.Height, v.FPS
	return report
}

func number(args []js.Value, i int, fallback float64) float64 {
	if i >= len(args) || args[i].IsUndefined() {
		return fallback
	}
	if args[i].Type() != js.TypeNumber {
		return math.NaN()
	}
	return args[i].Float()
}

func finite(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) }

// Move a copy of the authored camera. The world's own orbit and animation clock
// are still sampled by the production renderer, including freeze/stop-motion.
func orbit(c scene3d.Camera, yaw, pitch, zoom float64) scene3d.Camera {
	if yaw == 0 && pitch == 0 && zoom == 1 {
		return c
	}
	x, y, z := c.Eye.X-c.Target.X, c.Eye.Y-c.Target.Y, c.Eye.Z-c.Target.Z
	horizontal := math.Hypot(x, z)
	radius := math.Hypot(horizontal, y) / zoom
	const deg = math.Pi / 180
	azimuth := math.Atan2(x, z) + math.Mod(yaw, 360)*deg
	elevation := math.Atan2(y, horizontal)
	if pitch != 0 {
		elevation = min(89.9*deg, max(-89.9*deg, elevation+pitch*deg))
	}
	horizontal = radius * math.Cos(elevation)
	c.Eye = scene3d.Vec{X: c.Target.X + horizontal*math.Sin(azimuth), Y: c.Target.Y + radius*math.Sin(elevation), Z: c.Target.Z + horizontal*math.Cos(azimuth)}
	return c
}

func (p *preview) frame(_ js.Value, args []js.Value) any {
	fail := func(text string) any { return map[string]any{"error": text} }
	index := number(args, 0, math.NaN())
	if p.video == nil || !finite(index) || index < 0 || index != math.Trunc(index) || index >= float64(len(p.video.Scenes)) {
		return fail("load a scene and pass its index")
	}
	world := p.video.Scenes[int(index)].World
	if world == nil {
		return fail("this scene has no 3D world")
	}
	w, h := number(args, 1, 0), number(args, 2, 0)
	// A four-megapixel frame with depth, shadow and picking buffers needs tens
	// of MiB. Check in float64 before any wasm32 integer conversion/allocation.
	if !(w >= 1 && h >= 1 && w <= 4096 && h <= 4096 && w*h <= 4<<20 && w == math.Trunc(w) && h == math.Trunc(h)) {
		return fail("frame dimensions must be positive integers up to 4096 per side and four megapixels total")
	}
	t, yaw, pitch, zoom := number(args, 3, 0), number(args, 4, 0), number(args, 5, 0), number(args, 6, 1)
	if !finite(t) || t < 0 || !finite(yaw) || !finite(pitch) || !finite(zoom) || zoom <= 0 {
		return fail("use finite camera angles, a nonnegative time and a positive zoom")
	}
	p.renderer.CutX = nil
	if len(args) > 7 && !args[7].IsNull() && !args[7].IsUndefined() {
		cut := number(args, 7, math.NaN())
		if !finite(cut) {
			return fail("cut must be a finite X position or null")
		}
		p.renderer.CutX = &cut
	}
	view := *world
	view.Camera = orbit(world.Camera, yaw, pitch, zoom)
	bounds := image.Rect(0, 0, int(w), int(h))
	if p.canvas == nil || bounds != p.canvas.Bounds() {
		p.canvas = image.NewRGBA(bounds)
	}
	p.last = nil
	if err := p.renderer.Draw(p.canvas, &view, t); err != nil {
		return fail(err.Error())
	}
	p.last = world
	pixels := js.Global().Get("Uint8ClampedArray").New(len(p.canvas.Pix))
	js.CopyBytesToJS(pixels, p.canvas.Pix)
	return pixels
}

func (p *preview) pick(_ js.Value, args []js.Value) any {
	x, y := number(args, 0, -1), number(args, 1, -1)
	if p.last == nil || !(x >= 0 && y >= 0 && x < float64(p.canvas.Rect.Dx()) && y < float64(p.canvas.Rect.Dy())) {
		return nil
	}
	index, ok := p.renderer.ObjectAt(int(x), int(y))
	if !ok || index < 0 || index >= len(p.last.Objects) || p.last.Objects[index].Inspect == "" {
		return nil
	}
	obj := p.last.Objects[index]
	return map[string]any{"label": obj.Inspect, "description": obj.Description}
}
