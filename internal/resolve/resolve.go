// Package resolve translates parsed scripts into the composition model.
// It is the boundary between the script context and the composition domain:
// it decides which words are ids, kinds, steps or selectors, expands
// components and sequences, and reports everything that does not fit.
package resolve

import (
	"fmt"
	"image"
	"maps"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/diag"
	"github.com/nessalabs/nessa-video/internal/movie"
	"github.com/nessalabs/nessa-video/internal/script"
	"github.com/nessalabs/nessa-video/internal/selector"
	"github.com/nessalabs/nessa-video/internal/source"
	"github.com/nessalabs/nessa-video/internal/source/syntax"
	"github.com/nessalabs/nessa-video/internal/theme"
	"github.com/nessalabs/nessa-video/scene3d"
)

// Result is a resolved video and every problem found on the way.
type Result struct {
	Video *c.Video
	Diags diag.List
}

// Options configure resolution.
type Options struct {
	Session *Session
	// ReadFile reads component modules and assets relative to the entry script.
	// nil means files cannot be read, which is reported as an error.
	ReadFile  func(path string) ([]byte, error)
	ReadMovie func(path string, limit int64) ([]byte, error)
}

// Script resolves a .reel source that does not read files.
func Script(src string) Result { return ScriptWith(src, Options{}) }

// ScriptWith resolves a .reel source.
func ScriptWith(src string, opt Options) Result {
	r := &resolver{entry: newModule(nil), modules: map[string]*reelModule{}, opt: opt}
	nodes, pd := opt.Session.parse(src)
	r.diags = append(r.diags, pd...)
	r.resolveVariables(nodes)
	v := &c.Video{Width: 1920, Height: 1080, FPS: 30, Theme: theme.Default}

	var video *script.Node
	for _, n := range nodes {
		if n.Kind == "video" {
			if video != nil {
				r.diags.Errorf(n.Pos, "keep one video block after any imports", "second video block")
				continue
			}
			video = n
		}
	}
	if video == nil {
		r.diags.Warnf(diag.Pos{Line: 1, Col: 1}, `add video "Title" after any imports`, "no video block; using 1920x1080, 30 fps, hairline theme")
	} else {
		r.video(v, video)
	}

	r.orientation = "landscape"
	if v.Height > v.Width {
		r.orientation = "portrait"
	}
	themePos := diag.Pos{Line: 1, Col: 1}
	if video != nil {
		themePos = video.Pos
		for _, p := range video.Props {
			if p.Key == "theme" {
				themePos = p.Pos
			}
		}
		for _, ch := range video.Children {
			if ch.Kind == "theme" {
				themePos = ch.Pos
			}
		}
	}
	v.Tokens = map[string]string{}
	if !r.loadTheme(v.Theme, themePos, v.Tokens, nil) {
		r.loadTheme(theme.Default, themePos, v.Tokens, nil)
	}

	// Declarations and imports precede style and scene resolution even when the
	// author put their definitions below the scene that uses them.
	r.themeDefs = maps.Clone(r.entry.defs)
	r.collectModule(r.entry, nodes, nil)
	r.budgeted = hasBudget(nodes)
	r.checkModuleParts()
	for _, n := range nodes {
		switch n.Kind {
		case "video", "define", "sequence", "clip", "part", "import", "let":
		case "tokens":
			r.tokens(n, v.Tokens)
		case "style":
			r.style(n, c.LayerScriptRule)
		case "scene":
		default:
			r.diags.Errorf(n.Pos, hintFor(n.Kind, []string{"video", "tokens", "style", "define", "sequence", "clip", "part", "scene", "import", "let"}),
				"%q cannot be at the top level", n.Kind)
		}
	}
	v.Rules = r.rules

	var prev *c.Scene
	for _, n := range nodes {
		if n.Kind == "scene" {
			s := r.scene(n, prev)
			v.Scenes = append(v.Scenes, s)
			prev = s
		}
	}
	if len(v.Scenes) == 0 && video != nil {
		r.diags.Errorf(video.Pos, "add a block such as `scene intro`", "the script has no scenes")
	}

	r.applyBudgets()
	v.Style()
	for _, s := range v.Scenes {
		r.windowCode(s)
		r.validate(s)
	}
	return Result{Video: v, Diags: r.diags.Sorted()}
}

type def struct {
	name   string
	params []script.Prop
	body   []*script.Node
	pos    diag.Pos
	theme  bool
}

type seq struct {
	name     string
	params   []string
	defaults []script.Prop
	body     []*script.Node
}

type resolver struct {
	talkEmotion        string
	beveledBoxes       map[boxSpec]*scene3d.Mesh
	architectureLOD    map[*scene3d.Mesh]architectureDetail
	budgeted           bool
	budgets            []triangleBudget
	movies             map[string]*movie.Clip
	movieBytes         int
	albedos            map[string]*image.NRGBA
	generatedInstances int
	partObjects        map[partVariant]partGeometry
	models             map[string][]scene3d.ModelPart
	diags              diag.List
	entry              *reelModule
	modules            map[string]*reelModule
	themeDefs          map[string]*def
	rules              []*c.Rule
	depth              int
	inTheme            bool
	opt                Options
	orientation        string // "portrait" or "landscape"
}

func parseSizeToken(s string) (w, h int, ok bool) {
	switch s {
	case "portrait":
		return 1080, 1920, true
	case "landscape":
		return 1920, 1080, true
	case "square":
		return 1080, 1080, true
	}
	if m := sizeRe.FindStringSubmatch(s); m != nil {
		w, _ = strconv.Atoi(m[1])
		h, _ = strconv.Atoi(m[2])
		return w, h, true
	}
	return 0, 0, false
}

func (r *resolver) video(v *c.Video, n *script.Node) {
	if len(n.Args) > 0 {
		v.Title = n.Args[0].Text
	}
	sizePos := n.Pos
	for _, p := range n.Props {
		switch p.Key {
		case "theme":
			v.Theme = p.Value
		case "size":
			sizePos = p.Pos
			if w, h, ok := parseSizeToken(p.Value); ok {
				v.Width, v.Height = w, h
			} else {
				r.diags.Errorf(p.Pos, "e.g. size=1920x1080, size=portrait, size=landscape, or size=square", "bad size %q", p.Value)
			}
		case "fps":
			if fps, err := strconv.Atoi(p.Value); err == nil && fps > 0 && fps <= 120 {
				v.FPS = fps
			} else {
				r.diags.Errorf(p.Pos, "use 24, 30 or 60", "bad fps %q", p.Value)
			}
		case "voice":
			fields := strings.Fields(p.Value)
			vn := &script.Node{Pos: p.Pos, Kind: "voice"}
			for _, f := range fields {
				vn.Args = append(vn.Args, script.Arg{Pos: p.Pos, Text: f})
			}
			r.voice(v, vn)
		default:
			r.diags.Errorf(p.Pos, "video takes theme=, size=, fps= and voice=", "unknown video setting %q", p.Key)
		}
	}
	for _, ch := range n.Children {
		switch ch.Kind {
		case "theme":
			if len(ch.Args) > 0 {
				v.Theme = ch.Args[0].Text
			}
		case "size":
			sizePos = ch.Pos
			for _, a := range ch.Args {
				if w, h, ok := parseSizeToken(a.Text); ok {
					v.Width, v.Height = w, h
				} else if a.Text == "fps" {
					continue
				} else if fps, err := strconv.Atoi(a.Text); err == nil && fps > 0 && fps <= 120 {
					v.FPS = fps
				} else {
					r.diags.Errorf(a.Pos, "e.g. size 1920x1080, size portrait, or size square", "bad size %q", a.Text)
				}
			}
		case "voice":
			r.voice(v, ch)
		case "fps":
			if len(ch.Args) > 0 {
				if fps, err := strconv.Atoi(ch.Args[0].Text); err == nil && fps > 0 && fps <= 120 {
					v.FPS = fps
				} else {
					r.diags.Errorf(ch.Args[0].Pos, "use 24, 30 or 60", "bad fps %q", ch.Args[0].Text)
				}
			}
		default:
			r.diags.Errorf(ch.Pos, "video takes theme, size, fps and voice", "unknown video setting %q", ch.Kind)
		}
	}
	if v.Width%2 != 0 || v.Height%2 != 0 {
		r.diags.Errorf(sizePos, "use even numbers", "width and height must be even for H.264")
	}
}

// phononDefault is the voice `voice phonon` speaks with when it names
// none; release builds carry it, so it needs no download.
const phononDefault = "Micah"

// voice reads `voice ENGINE ID model=…`.
func (r *resolver) voice(v *c.Video, n *script.Node) {
	if len(n.Args) == 0 {
		r.diags.Errorf(n.Pos, "e.g. voice elevenlabs JBFqnCBsd6RMkjVDRZzb", "voice needs an engine")
		return
	}
	eng := n.Args[0].Text
	if !r.oneOf(eng, n.Args[0].Pos, []string{"elevenlabs", "phonon", "silent"}, "voice engine") {
		return
	}
	spec := &c.VoiceSpec{Engine: eng}
	if len(n.Args) > 1 {
		spec.ID = n.Args[1].Text
	}
	if eng == "elevenlabs" && spec.ID == "" {
		r.diags.Errorf(n.Pos, "find voice ids in the ElevenLabs voice library, e.g. voice elevenlabs JBFqnCBsd6RMkjVDRZzb", "elevenlabs needs a voice id")
		return
	}
	for _, p := range n.Props {
		switch p.Key {
		case "model":
			spec.Model = p.Value
		case "stability", "similarity", "style", "speed", "temperature":
			f, err := strconv.ParseFloat(p.Value, 64)
			lo, hi := 0.0, 1.0
			switch p.Key {
			case "speed":
				lo, hi = 0.7, 1.2
			case "temperature":
				hi = 2
			}
			if err != nil || f < lo || f > hi {
				r.diags.Errorf(p.Pos, fmt.Sprintf("a number from %g to %g", lo, hi), "bad %s %q", p.Key, p.Value)
				continue
			}
			if spec.Tune == nil {
				spec.Tune = map[string]float64{}
			}
			spec.Tune[p.Key] = f
		default:
			r.diags.Errorf(p.Pos, "voice takes model= stability= similarity= style= speed= temperature=", "unknown voice setting %q", p.Key)
		}
	}
	if eng == "phonon" && spec.ID == "" && spec.Model == "" {
		spec.ID = phononDefault
	}
	v.Voice = spec
}

var sizeRe = regexp.MustCompile(`^(\d{2,5})x(\d{2,5})$`)

// loadTheme loads a theme pack, and the packs it extends first, into the
// resolver: its tokens into tokens, its components and its style rules.
// name is a built-in pack or a folder holding theme.reel, relative to the
// script. It reports whether the pack was found.
func (r *resolver) loadTheme(name string, pos diag.Pos, tokens map[string]string, seen []string) bool {
	for _, s := range seen {
		if s == name {
			r.diags.Errorf(pos, "", "theme %q extends itself through %s", name, strings.Join(seen, " -> "))
			return false
		}
	}
	src, ok := theme.Builtin(name)
	if !ok {
		var tried []string
		for _, path := range themePaths(name) {
			tried = append(tried, path)
			if r.opt.ReadFile == nil {
				break
			}
			if b, err := r.opt.ReadFile(path); err == nil {
				src, ok = string(b), true
				break
			}
		}
		if !ok {
			hint := "built-in themes: " + strings.Join(theme.Names(), ", ")
			if r.opt.ReadFile != nil {
				hint += "; also looked for " + strings.Join(tried, " and ")
			}
			r.diags.Errorf(pos, hint, "unknown theme %q", name)
			return false
		}
	}
	nodes, d := script.Parse(src)
	file := "theme " + name
	script.SetFile(nodes, file)
	for _, x := range d {
		x.Pos.File = file
		r.diags = append(r.diags, x)
	}
	for _, n := range nodes { // the base pack comes first, so this one overrides it
		if n.Kind == "extends" {
			if len(n.Args) != 1 {
				r.diags.Errorf(n.Pos, "e.g. extends hairline", "extends needs one theme")
				continue
			}
			r.loadTheme(n.Args[0].Text, n.Pos, tokens, append(seen, name))
		}
	}
	r.inTheme = true
	for _, n := range nodes {
		switch n.Kind {
		case "tokens":
			r.tokens(n, tokens)
		case "define":
			r.define(r.entry, n, true)
		case "extends", "style":
		default:
			r.diags.Errorf(n.Pos, "a theme holds extends, tokens, style and define blocks", "%q cannot be in a theme", n.Kind)
		}
	}
	for _, n := range nodes {
		if n.Kind == "style" {
			r.style(n, c.LayerThemeDefault)
		}
	}
	r.inTheme = false
	return true
}

// themePaths lists where a theme named on disk may live, relative to the script.
func themePaths(name string) []string {
	name = strings.TrimSuffix(strings.TrimSuffix(name, "/"), "/theme.reel")
	if strings.ContainsAny(name, "/.") {
		return []string{name + "/theme.reel"}
	}
	return []string{"themes/" + name + "/theme.reel", name + "/theme.reel"}
}

var hexColor = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

// tokens reads `name value` lines into tokens, later blocks overriding earlier ones.
func (r *resolver) tokens(n *script.Node, tokens map[string]string) {
	for _, ch := range n.Children {
		if len(ch.Args) != 1 || len(ch.Props) > 0 {
			r.diags.Errorf(ch.Pos, "one token per line: `line-2 #D4D7DE`", "bad token line")
			continue
		}
		val := ch.Args[0].Text
		if strings.HasPrefix(val, "#") && !hexColor.MatchString(val) {
			r.diags.Errorf(ch.Args[0].Pos, "colours are written #rrggbb", "bad colour %q for %s", val, ch.Kind)
			continue
		}
		tokens[ch.Kind] = val
	}
}

func (r *resolver) style(n *script.Node, layer c.Layer) {
	// `style portrait` and `style landscape` apply only in that orientation,
	// like a CSS media query.
	if len(n.Args) > 0 {
		want := n.Args[0].Text
		if want != "portrait" && want != "landscape" || len(n.Args) > 1 {
			r.diags.Errorf(n.Pos, "use `style`, `style portrait` or `style landscape`", "unknown style condition %q", want)
			return
		}
		if want != r.orientation {
			for _, ch := range n.Children { // still check them, so mistakes show in either orientation
				r.styleRule(ch, layer, true)
			}
			return
		}
	}
	for _, ch := range n.Children {
		r.styleRule(ch, layer, false)
	}
}

// styleRule reads one `selector key=value` line. checkOnly validates without adding the rule.
func (r *resolver) styleRule(ch *script.Node, layer c.Layer, checkOnly bool) {
	parts := []string{ch.Kind}
	for _, a := range ch.Args {
		if a.Quoted {
			r.diags.Errorf(a.Pos, "style rules hold a selector and key=value pairs", "unexpected text in a style rule")
			return
		}
		parts = append(parts, a.Text)
	}
	src := strings.Join(parts, " ")
	sel, err := selector.ParseSelector(src)
	if err != nil {
		r.diags.Errorf(ch.Pos, "e.g. `process.hot state=focus`", "bad selector %q: %v", src, err)
		return
	}
	if len(ch.Props) == 0 {
		r.diags.Warnf(ch.Pos, "add key=value pairs after the selector", "style rule %q sets nothing", src)
	}
	r.checkSelectorKinds(sel, ch.Pos)
	rule := &c.Rule{Selector: sel, Layer: layer, Order: len(r.rules), Pos: ch.Pos}
	for _, p := range ch.Props {
		r.checkProp(p.Key, p.Pos, nil)
		r.checkValue(p.Key, p.Value, p.Pos)
		rule.Decls = append(rule.Decls, c.Decl{Key: p.Key, Value: p.Value, Pos: p.Pos})
	}
	if !checkOnly {
		r.rules = append(r.rules, rule)
	}
}

func (r *resolver) define(m *reelModule, n *script.Node, fromTheme bool) {
	if len(n.Args) == 0 || n.Args[0].Quoted {
		r.diags.Errorf(n.Pos, "e.g. `define queue items=3`", "define needs a name")
		return
	}
	name := n.Args[0].Text
	if c.IsBuiltinKind(name) || c.IsVerb(name) {
		r.diags.Errorf(n.Args[0].Pos, "pick another name", "%q is a built-in kind and cannot be redefined", name)
		return
	}
	if old, ok := m.defs[name]; ok && !old.theme {
		r.diags.Errorf(n.Pos, fmt.Sprintf("first defined at %s", old.pos), "%q is defined twice", name)
		return
	}
	m.defs[name] = &def{name: name, params: n.Props, body: n.Children, pos: n.Pos, theme: fromTheme}
}

func (r *resolver) sequence(m *reelModule, n *script.Node) {
	if len(n.Args) == 0 || n.Args[0].Quoted {
		r.diags.Errorf(n.Pos, "e.g. `sequence request from to text=\"GET\"`", "sequence needs a name")
		return
	}
	s := &seq{name: n.Args[0].Text, defaults: n.Props, body: n.Children}
	for _, a := range n.Args[1:] {
		s.params = append(s.params, a.Text)
	}
	m.seqs[s.name] = s
}

func (r *resolver) scene(n *script.Node, prev *c.Scene) *c.Scene {
	s := &c.Scene{Pos: n.Pos, Root: c.NewElement("scene", n.Pos)}
	if len(n.Args) == 0 || n.Args[0].Quoted {
		r.diags.Errorf(n.Pos, "e.g. `scene intro` or `scene intro 4s`", "scene needs a name")
	} else {
		s.Name = n.Args[0].Text
	}
	for _, a := range n.Args[1:] {
		if a.Quoted {
			s.Heading = a.Text
		} else if d, ok := r.duration(a.Text, a.Pos, false); ok {
			s.Duration = d
		}
	}

	// carry the previous scene unless it starts with clear
	cleared := false
	if prev != nil {
		var keep *selector.Selector
		if len(n.Children) > 0 && n.Children[0].Kind == "clear" {
			cleared = true
			if v, ok := n.Children[0].Prop("keep"); ok {
				keep = r.parseSel(v, n.Children[0].Pos)
			}
		}
		for _, ch := range prev.Root.Children {
			switch {
			case !cleared:
				s.Root.Append(ch.Clone())
			case keep != nil:
				// keep exactly what matched, lifted out of its container
				for _, m := range outermost(c.Select(ch, keep)) {
					s.Root.Append(m.Clone())
				}
			}
		}
	}

	for _, ch := range n.Children {
		r.sceneChild(s, ch, nil)
	}
	if !cleared && s.World == nil && prev != nil && prev.World != nil {
		s.World = prev.World
		s.TalkEmotion = prev.TalkEmotion
	}
	return s
}

// sceneChild handles one top-level line of a scene: a step, a connector,
// a part address, a repeat/with block, or an element.
func (r *resolver) sceneChild(s *c.Scene, n *script.Node, vars map[string]string) {
	orig := n
	if vars != nil {
		n = subst(n, vars, &r.diags, true)
	}
	switch {
	case n.Kind == "world":
		if s.World != nil {
			r.diags.Errorf(n.Pos, "keep one world per scene", "second world in scene %s", s.Name)
			return
		}
		r.talkEmotion = ""
		s.World = r.world(n)
		s.TalkEmotion = r.talkEmotion
	case n.Kind == "repeat":
		r.sceneRepeat(s, n, vars)
	case n.Kind == "with":
		// A bare `with` block runs its indented child steps concurrently with
		// each other starting at the current cursor `t` (as a new beat).
		// By contrast, single-line `with <step>` keeps its existing meaning of
		// running alongside the preceding step.
		r.withBlock(s, n, vars, false)
	case c.IsVerb(n.Kind):
		r.sceneVerb(s, n, vars)
	case r.scope(n.File).seqs[n.Kind] != nil:
		r.callSequence(s, r.scope(n.File).seqs[n.Kind], n)
	case strings.HasPrefix(n.Kind, "#") || strings.HasPrefix(n.Kind, "."):
		// address an existing element or part and add children to it
		sel := r.parseSel(n.Kind, n.Pos)
		if sel == nil {
			return
		}
		targets := c.Select(s.Root, sel)
		if len(targets) == 0 {
			r.diags.Errorf(n.Pos, r.idHint(s.Root, n.Kind), "%s matches nothing on screen", n.Kind)
			return
		}
		var scope *instance
		if vars != nil {
			scope = &instance{vars: vars}
		}
		for _, ch := range n.Children {
			r.element(targets[0], ch, scope)
		}
	default:
		var scope *instance
		if vars != nil {
			scope = &instance{vars: vars}
		}
		r.element(s.Root, orig, scope)
	}
}

// sceneVerb resolves one verb step and any allowed indented children
// (indented steps under `say`, or `on arrive`/`on reply` hooks under `send`).
func (r *resolver) sceneVerb(s *c.Scene, n *script.Node, vars map[string]string) {
	s.Steps = append(s.Steps, r.stepFor(s, n))
	if len(n.Children) == 0 {
		return
	}
	switch n.Kind {
	case "say":
		for _, ch := range n.Children {
			r.sayChild(s, ch, vars)
		}
	case "send", "ping":
		for _, ch := range n.Children {
			r.sendChild(s, ch, vars)
		}
	default:
		r.diags.Errorf(n.Children[0].Pos, "steps cannot have indented lines", "unexpected lines under %s", n.Kind)
	}
}

// sayChild resolves an indented child step under a `say` line.
// `on "phrase" <verb> ...` desugars to `<verb> ... on="phrase"`.
// Any child step without `on=` or `at=` is marked With=true so it runs alongside the `say` line.
func (r *resolver) sayChild(s *c.Scene, ch *script.Node, vars map[string]string) {
	if vars != nil {
		ch = subst(ch, vars, &r.diags, true)
	}
	switch {
	case ch.Kind == "repeat":
		count, ok := r.repeatCount(ch, vars)
		if !ok {
			return
		}
		for i := 1; i <= count; i++ {
			inner := cloneVars(vars, i)
			for _, sub := range ch.Children {
				r.sayChild(s, sub, inner)
			}
		}
	case ch.Kind == "with":
		r.withBlock(s, ch, vars, true)
	case ch.Kind == "on":
		if len(ch.Args) < 2 || !ch.Args[0].Quoted || ch.Args[1].Quoted {
			r.diags.Errorf(ch.Pos, `e.g. on "cache" focus #cache only`, "on needs a quoted phrase and a step")
			return
		}
		props := append([]script.Prop(nil), ch.Props...)
		props = append(props, script.Prop{Pos: ch.Args[0].Pos, Key: "on", Value: ch.Args[0].Text, Quoted: true})
		desugared := &script.Node{
			Pos:      ch.Args[1].Pos,
			Kind:     ch.Args[1].Text,
			With:     ch.With,
			Args:     ch.Args[2:],
			Props:    props,
			Children: ch.Children,
		}
		if c.IsVerb(desugared.Kind) {
			r.sceneVerb(s, desugared, vars)
		} else if q := r.scope(ch.File).seqs[desugared.Kind]; q != nil {
			before := len(s.Steps)
			r.callSequence(s, q, desugared)
			if len(s.Steps) > before {
				s.Steps[before].Decls = append(s.Steps[before].Decls, c.Decl{Key: "on", Value: ch.Args[0].Text, Pos: ch.Args[0].Pos})
			}
		} else {
			r.diags.Errorf(desugared.Pos, hintFor(desugared.Kind, c.Verbs), "unknown step %q after on %q", desugared.Kind, ch.Args[0].Text)
		}
	case c.IsVerb(ch.Kind):
		before := len(s.Steps)
		r.sceneVerb(s, ch, vars)
		if len(s.Steps) > before {
			st := &s.Steps[before]
			_, hasOn := st.Lookup("on")
			_, hasAt := st.Lookup("at")
			if !hasOn && !hasAt {
				st.With = true
			}
		}
	case r.scope(ch.File).seqs[ch.Kind] != nil:
		before := len(s.Steps)
		r.callSequence(s, r.scope(ch.File).seqs[ch.Kind], ch)
		if len(s.Steps) > before {
			st := &s.Steps[before]
			_, hasOn := st.Lookup("on")
			_, hasAt := st.Lookup("at")
			if !hasOn && !hasAt {
				st.With = true
			}
		}
	default:
		r.diags.Errorf(ch.Pos, `indent a step under say, e.g. on "word" focus #x or focus #x`, "unexpected %q under say", ch.Kind)
	}
}

// sendChild resolves an `on arrive <step>` or `on reply <step>` hook under a `send` step.
func (r *resolver) sendChild(s *c.Scene, ch *script.Node, vars map[string]string) {
	if vars != nil {
		ch = subst(ch, vars, &r.diags, true)
	}
	if ch.Kind != "on" || len(ch.Args) < 2 || ch.Args[0].Quoted || (ch.Args[0].Text != "arrive" && ch.Args[0].Text != "reply") || ch.Args[1].Quoted {
		r.diags.Errorf(ch.Pos, "use `on arrive <step>` or `on reply <step>` under send", "unexpected %q under send", ch.Kind)
		return
	}
	hook := ch.Args[0].Text
	desugared := &script.Node{
		Pos:      ch.Args[1].Pos,
		Kind:     ch.Args[1].Text,
		Args:     ch.Args[2:],
		Props:    ch.Props,
		Children: ch.Children,
	}
	before := len(s.Steps)
	if c.IsVerb(desugared.Kind) {
		r.sceneVerb(s, desugared, vars)
	} else if q := r.scope(ch.File).seqs[desugared.Kind]; q != nil {
		r.callSequence(s, q, desugared)
	} else {
		r.diags.Errorf(desugared.Pos, hintFor(desugared.Kind, c.Verbs), "unknown step %q after on %s", desugared.Kind, hook)
		return
	}
	for i := before; i < len(s.Steps); i++ {
		if s.Steps[i].Hook == "" {
			s.Steps[i].Hook = hook
		}
	}
}

// withBlock runs all indented children concurrently with each other.
// When inSay is false (scene top level), the first emitted step starts at the
// current cursor `t` and subsequent steps start with it (With=true).
// When inSay is true (inside a `say` block), every emitted step starts with the `say` line.
func (r *resolver) withBlock(s *c.Scene, n *script.Node, vars map[string]string, inSay bool) {
	blockStart := len(s.Steps)
	for _, ch := range n.Children {
		before := len(s.Steps)
		if inSay {
			r.sayChild(s, ch, vars)
		} else {
			r.sceneChild(s, ch, vars)
		}
		for i := before; i < len(s.Steps); i++ {
			if s.Steps[i].Hook != "" {
				continue
			}
			_, hasOn := s.Steps[i].Lookup("on")
			_, hasAt := s.Steps[i].Lookup("at")
			if hasOn || hasAt {
				continue
			}
			if inSay || i > blockStart {
				s.Steps[i].With = true
			}
		}
	}
}

// sceneRepeat expands `repeat N` inside a scene body, supporting both elements
// and steps with `{i}` substituted from 1 to N.
func (r *resolver) sceneRepeat(s *c.Scene, n *script.Node, vars map[string]string) {
	count, ok := r.repeatCount(n, vars)
	if !ok {
		return
	}
	for i := 1; i <= count; i++ {
		inner := cloneVars(vars, i)
		for _, ch := range n.Children {
			r.sceneChild(s, ch, inner)
		}
	}
}

func (r *resolver) repeatCount(n *script.Node, vars map[string]string) (int, bool) {
	if len(n.Args) != 1 {
		r.diags.Errorf(n.Pos, "e.g. `repeat items` or `repeat 3`", "repeat needs a count")
		return 0, false
	}
	src := n.Args[0].Text
	if vars != nil {
		if v, ok := vars[src]; ok {
			src = v
		}
	}
	count, err := strconv.Atoi(src)
	if err != nil || count < 0 || count > 1000 {
		r.diags.Errorf(n.Args[0].Pos, "use a number from 0 to 1000", "bad repeat count %q", src)
		return 0, false
	}
	return count, true
}

func cloneVars(base map[string]string, i int) map[string]string {
	out := map[string]string{"i": strconv.Itoa(i)}
	for k, v := range base {
		out[k] = v
	}
	return out
}

// joinGroups rejoins a selector group that spaces split, so that
// `focus #a, #b` targets both elements.
func joinGroups(args []script.Arg) []script.Arg {
	var out []script.Arg
	for _, a := range args {
		if n := len(out); n > 0 && !a.Quoted && !out[n-1].Quoted && strings.HasSuffix(out[n-1].Text, ",") {
			out[n-1].Text += " " + a.Text
			continue
		}
		out = append(out, a)
	}
	return out
}

func (r *resolver) callSequence(s *c.Scene, q *seq, n *script.Node) {
	vars := map[string]string{}
	for _, p := range q.defaults {
		vars[p.Key] = p.Value
	}
	unquoted := 0
	for _, a := range n.Args {
		if unquoted < len(q.params) {
			vars[q.params[unquoted]] = a.Text
			unquoted++
		}
	}
	if unquoted < len(q.params) {
		r.diags.Errorf(n.Pos, fmt.Sprintf("%s takes %s", q.name, strings.Join(q.params, " ")), "missing argument %q", q.params[unquoted])
		return
	}
	for _, p := range n.Props {
		vars[p.Key] = p.Value
	}
	r.depth++
	defer func() { r.depth-- }()
	if r.depth > 32 {
		r.diags.Errorf(n.Pos, "a sequence probably calls itself", "sequences nested too deeply")
		return
	}
	for _, b := range q.body {
		r.sceneChild(s, b, vars)
	}
}

var relNumRe = regexp.MustCompile(`^[+-]\d+(?:\.\d+)?$`)

func (r *resolver) step(n *script.Node) c.Step { return r.stepFor(nil, n) }

func (r *resolver) stepFor(s *c.Scene, n *script.Node) c.Step {
	if n.Kind == "sound" {
		return r.sound(n)
	}
	st := c.Step{Verb: n.Kind, With: n.With, Pos: n.Pos}
	args := joinGroups(n.Args)
	for _, p := range n.Props {
		st.Decls = append(st.Decls, c.Decl{Key: p.Key, Value: p.Value, Pos: p.Pos})
		// ptr takes pointer names as keys, and set on a chart row labels
		if n.Kind != "ptr" && (n.Kind != "set" || c.IsProp(p.Key)) {
			r.checkProp(p.Key, p.Pos, nil)
		}
		switch p.Key {
		case "for", "stagger":
			r.duration(p.Value, p.Pos, false)
		case "at":
			if n.Kind == "note" && strings.HasPrefix(p.Value, "(") {
				break // note #p at=(0,0): a place on the plot, not a time
			}
			if !strings.HasPrefix(p.Value, "@") {
				r.duration(p.Value, p.Pos, true)
			}
		case "exit":
			r.oneOf(p.Value, p.Pos, c.EnterModes, "exit mode")
		case "ease":
			r.oneOf(p.Value, p.Pos, c.EaseModes, "ease mode")
		}
	}
	targetAt := 0
	switch n.Kind {
	case "say":
		var textPos diag.Pos
		for _, a := range args {
			if a.Quoted {
				st.Text = a.Text
				textPos = a.Pos
			} else {
				st.Args = append(st.Args, a.Text)
			}
		}
		if _, hasSpeak := st.Lookup("speak"); !hasSpeak && s != nil && s.Heading != "" && st.Text != "" {
			// Sticky scene heading: display s.Heading and speak the quoted say text.
			st.Decls = append(st.Decls, c.Decl{Key: "speak", Value: st.Text, Pos: textPos})
			st.Text = s.Heading
		}
		if st.Text == "" {
			// say speak="…" with no caption shows the spoken words as the caption
			if v, ok := st.Lookup("speak"); ok {
				st.Text = v
				kept := st.Decls[:0]
				for _, d := range st.Decls {
					if d.Key != "speak" {
						kept = append(kept, d)
					}
				}
				st.Decls = kept
			} else {
				r.diags.Errorf(n.Pos, `e.g. say "The request travels to the server"`, "say needs quoted text")
			}
		}
		return st
	case "set":
		var target *script.Arg
		hasText := false
		for i := range args {
			if args[i].Quoted {
				st.Text = args[i].Text
				hasText = true
			} else if target == nil {
				target = &args[i]
			} else if !hasText && relNumRe.MatchString(args[i].Text) {
				st.Text = args[i].Text
				hasText = true
			}
		}
		_, tone := n.Prop("tone")
		_, outline := n.Prop("outline")
		if target != nil && !hasText && (tone || outline) {
			st.NoText = true // set #b outline=bad changes only a colour
		} else if target == nil || !hasText && len(c.DataDecls(st.Decls)) == 0 {
			r.diags.Errorf(n.Pos, `e.g. set #count "4", set #count +1, set #s "Open" tone=bad, or set #chart /checkout=240`, "set needs an element and its new quoted text")
			return st
		}
		st.Target = r.parseSel(target.Text, target.Pos)
		return st
	case "wait", "hold":
		if len(args) != 1 {
			r.diags.Errorf(n.Pos, "e.g. `wait 0.5s`", "%s needs one duration", n.Kind)
			return st
		}
		r.duration(args[0].Text, args[0].Pos, false)
		st.Args = []string{args[0].Text}
		return st
	case "clear":
		return st
	case "rest":
		if len(args) == 0 {
			return st // bare `rest` resets every non-rest element in the scene
		}
	case "zoom":
		if len(args) == 0 {
			return st // bare `zoom` resets the 2D camera
		}
		if len(args) == 1 && !args[0].Quoted && args[0].Text == "reset" {
			st.Args = []string{"reset"}
			return st
		}
	case "ptr":
		if len(args) == 0 || len(n.Props) == 0 {
			r.diags.Errorf(n.Pos, "e.g. `ptr #a lo=2 hi=5`", "ptr needs an array and pointer positions")
			return st
		}
		st.Target = r.parseSel(args[0].Text, args[0].Pos)
		st.Decls = nil
		for _, p := range n.Props {
			if _, err := strconv.Atoi(p.Value); err != nil && !c.TimingProp(p.Key) {
				r.diags.Errorf(p.Pos, "positions are 0-based numbers", "bad position %s=%s", p.Key, p.Value)
			}
			st.Decls = append(st.Decls, c.Decl{Key: p.Key, Value: p.Value, Pos: p.Pos})
		}
		return st
	case "swap":
		if len(args) != 3 {
			r.diags.Errorf(n.Pos, "e.g. `swap #a 1 4`", "swap needs an array and two positions")
			return st
		}
		for _, a := range args[1:] {
			if _, err := strconv.Atoi(a.Text); err != nil {
				r.diags.Errorf(a.Pos, "positions are 0-based numbers", "bad position %q", a.Text)
			}
		}
	case "walk":
		if len(args) < 2 {
			r.diags.Errorf(n.Pos, "e.g. `walk #flow C G H`", "walk needs a diagram and node ids")
			return st
		}
	case "sort":
		for _, a := range args[1:] {
			r.oneOf(a.Text, a.Pos, []string{"desc", "asc"}, "sort order")
		}
	case "mark":
		_, row := n.Prop("row")
		_, span := n.Prop("span")
		if row || span {
			break
		}
		if v, ok := n.Prop("cells"); ok {
			if _, err := source.ParseCells(v); err != nil {
				r.diags.Errorf(n.Pos, "e.g. mark #a cells=2..4 (0-based)", "bad cells %q: %v", v, err)
			}
		} else if v, ok := n.Prop("lines"); ok {
			if _, err := source.ParseSelection(v); err != nil {
				r.diags.Errorf(n.Pos, "e.g. mark #diff lines=+12..+14", "bad lines %q: %v", v, err)
			}
		} else {
			r.diags.Errorf(n.Pos, "e.g. mark #diff lines=+12..+14, mark #a cells=2..4, mark #chart row=/checkout or mark #tl span=orders", "mark needs lines=, cells=, row= or span=")
		}
	case "camera":
		if len(args) == 0 {
			r.diags.Errorf(n.Pos, "camera zoom #x, camera pan #x or camera reset", "camera needs an action")
			return st
		}
		act := args[0].Text
		r.oneOf(act, args[0].Pos, []string{"zoom", "pan", "reset"}, "camera action")
		st.Args = []string{act}
		if act == "reset" {
			return st
		}
		targetAt = 1
	}
	if len(args) <= targetAt {
		r.diags.Errorf(n.Pos, fmt.Sprintf("e.g. `%s #api`", n.Kind), "%s needs a target", n.Kind)
		return st
	}
	st.Target = r.parseSel(args[targetAt].Text, args[targetAt].Pos)
	for _, a := range args[targetAt+1:] {
		if a.Quoted {
			st.Text = a.Text
		} else {
			st.Args = append(st.Args, a.Text)
		}
	}
	return st
}

// element builds an element from n under parent. Inside a component body,
// owner is the instance and `#name` names a part rather than a global id.
func (r *resolver) element(parent *c.Element, n *script.Node, inst *instance) {
	if inst != nil {
		n = subst(n, inst.vars, &r.diags, true)
	}
	if n.Kind == "edge" {
		r.edge(parent, n, inst)
		return
	}
	if c.IsVerb(n.Kind) {
		r.diags.Errorf(n.Pos, "move it to the top level of the scene", "step %q inside an element", n.Kind)
		return
	}
	switch n.Kind {
	case "slot":
		if inst != nil && inst.el != nil {
			if inst.slot != nil {
				inst.slot(parent)
			}
			return
		}
	case "repeat":
		r.repeat(parent, n, inst)
		return
	}
	if d := r.scope(n.File).defs[n.Kind]; d != nil {
		r.instantiate(parent, d, n, inst)
		return
	}
	if !c.IsBuiltinKind(n.Kind) {
		r.diags.Errorf(n.Pos, hintFor(n.Kind, r.scope(n.File).kindNames()), "unknown kind %q", n.Kind)
		return
	}
	e := r.base(n, inst)
	switch n.Kind {
	case "code", "diff":
		r.codeBlock(e, n)
	case "image", "movie":
		r.imageBlock(e, n)
	case "array", "chart", "timeline", "mermaid", "math", "git", "plot":
		r.block(e, n)
	case "table":
		if len(n.Raw) > 0 {
			e.Body = nil
			r.pipeTable(e, n, inst)
		}
	}
	parent.Append(e)
	for _, ch := range n.Children {
		r.element(e, ch, inst)
	}
}

// pipeTable expands compact pipe rows (`A | B | C`) under a table into `row`
// elements with `label` cells for the first row (header) and `p` cells for
// subsequent rows. Supports optional leading `#rowId` before the first cell
// and optional `#cellId` at the start of any cell.
func (r *resolver) pipeTable(tbl *c.Element, n *script.Node, inst *instance) {
	isPart := inst != nil && inst.el != nil
	assignID := func(el *c.Element, name string) {
		if isPart {
			el.SetPart(name)
			el.SetOwner(inst.el)
		} else {
			el.SetID(name)
		}
	}
	extractID := func(s string) (string, string) {
		s = strings.TrimSpace(s)
		if !strings.HasPrefix(s, "#") || len(s) < 2 {
			return "", s
		}
		tok, rest, _ := strings.Cut(s, " ")
		name := tok[1:]
		if !validName(name) {
			return "", s
		}
		return name, strings.TrimSpace(rest)
	}
	rowIdx := 0
	for i, raw := range n.Raw {
		line := strings.TrimSpace(raw)
		if line == "" || line == "#" || strings.HasPrefix(line, "# ") {
			continue
		}
		if inst != nil && inst.vars != nil {
			line = varRe.ReplaceAllStringFunc(line, func(m string) string {
				if v, ok := inst.vars[m[1:len(m)-1]]; ok {
					return v
				}
				return m
			})
		}
		if strings.HasPrefix(line, "|") {
			line = strings.TrimPrefix(line, "|")
		}
		if strings.HasSuffix(line, "|") {
			line = strings.TrimSuffix(line, "|")
		}
		parts := strings.Split(line, "|")
		rowPos := diag.Pos{File: n.Pos.File, Line: n.Pos.Line + i + 1, Col: n.Pos.Col + 2}
		rowEl := c.NewElement("row", rowPos)
		if isPart {
			rowEl.SetOwner(inst.el)
		}
		if len(parts) > 0 {
			if rowID, rest := extractID(parts[0]); rowID != "" {
				assignID(rowEl, rowID)
				if rest == "" && len(parts) > 1 {
					parts = parts[1:]
				} else {
					parts[0] = rest
				}
			}
		}
		cellKind := "p"
		if rowIdx == 0 {
			cellKind = "label"
		}
		for _, rawCell := range parts {
			cellEl := c.NewElement(cellKind, rowPos)
			if isPart {
				cellEl.SetOwner(inst.el)
			}
			cellID, text := extractID(rawCell)
			if cellID != "" {
				assignID(cellEl, cellID)
			}
			cellEl.Text = text
			rowEl.Append(cellEl)
		}
		tbl.Append(rowEl)
		rowIdx++
	}
}

// codeBlock reads a code or diff block from its body or a file.
func (r *resolver) codeBlock(e *c.Element, n *script.Node) {
	file, _ := n.Prop("file")
	lang, _ := n.Prop("lang")
	pathFilter, _ := n.Prop("path")
	if len(e.Args) > 0 {
		if n.Kind == "code" && lang == "" {
			lang = e.Args[0]
		} else if n.Kind == "diff" && pathFilter == "" {
			pathFilter = e.Args[0]
		}
	}
	text := strings.Join(n.Raw, "\n")
	if file != "" {
		if len(n.Raw) > 0 {
			r.diags.Errorf(n.Pos, "use either file= or indented lines", "%s has both a file and inline lines", n.Kind)
		}
		if r.opt.ReadFile == nil {
			r.diags.Errorf(n.Pos, "inline the lines instead", "files cannot be read here")
			return
		}
		b, err := r.opt.ReadFile(r.assetPath(n, file))
		if err != nil {
			r.diags.Errorf(n.Pos, "paths are relative to the script", "cannot read %s: %v", file, err)
			return
		}
		text = string(b)
	}
	if strings.TrimSpace(text) == "" {
		r.diags.Errorf(n.Pos, fmt.Sprintf("indent the %s under the line, or use file=", n.Kind), "%s is empty", n.Kind)
		return
	}
	cb := &c.CodeBlock{Path: file}
	if n.Kind == "diff" {
		cb.Diff = true
		files, err := source.ParseUnified(text)
		if err != nil {
			r.diags.Errorf(n.Pos, "paste `git diff` output or point file= at a .diff", "cannot read the diff: %v", err)
			return
		}
		fd := files[0]
		if pathFilter != "" {
			found := false
			var paths []string
			for _, f := range files {
				paths = append(paths, f.Path)
				if f.Path == pathFilter || strings.HasSuffix(f.Path, "/"+pathFilter) {
					fd, found = f, true
					break
				}
			}
			if !found {
				r.diags.Errorf(n.Pos, "files in the diff: "+strings.Join(paths, ", "), "the diff has no file %q", pathFilter)
				return
			}
		} else if len(files) > 1 {
			r.diags.Warnf(n.Pos, "add path= to pick one", "the diff changes %d files; showing %s", len(files), fd.Path)
		}
		hunk := 1
		if v, ok := n.Prop("hunk"); ok {
			h, err := strconv.Atoi(v)
			if err != nil || h < 1 || h > len(fd.Hunks) {
				r.diags.Errorf(n.Pos, fmt.Sprintf("%s has %d hunks", fd.Path, len(fd.Hunks)), "bad hunk %q", v)
				return
			}
			hunk = h
		}
		if len(fd.Hunks) == 0 {
			r.diags.Errorf(n.Pos, "", "%s has no changed lines", fd.Path)
			return
		}
		cb.Path, cb.Header, cb.Lines = fd.Path, fd.Hunks[hunk-1].Header, fd.Hunks[hunk-1].Lines
		for _, l := range cb.Lines {
			switch l.Kind {
			case source.Added:
				cb.Added++
			case source.Removed:
				cb.Removed++
			}
		}
	} else {
		from, to := 1, 0
		if v, ok := n.Prop("lines"); ok {
			sel, err := source.ParseSelection(v)
			if err != nil || len(sel) != 1 || sel[0].Side != 0 {
				r.diags.Errorf(n.Pos, "e.g. lines=11..15", "bad lines %q", v)
			} else {
				from, to = sel[0].From, sel[0].To
			}
		}
		cb.Lines = source.FileLines(text, from, to)
		if len(cb.Lines) == 0 {
			r.diags.Errorf(n.Pos, "", "lines %d..%d are outside the file", from, to)
			return
		}
	}
	cb.Lang = syntax.Lexer(lang, cb.Path)
	if lang != "" && cb.Lang == "" {
		r.diags.Warnf(n.Pos, "e.g. go, python, typescript, rust", "unknown language %q; showing plain text", lang)
	}
	if v, ok := n.Prop("focus"); ok {
		sel, err := source.ParseSelection(v)
		if err != nil {
			r.diags.Errorf(n.Pos, "e.g. focus=12..14 or focus=+12..+14 for added lines", "bad focus %q: %v", v, err)
		} else {
			cb.Focus = sel
			if !anyLine(cb.Lines, sel) {
				r.diags.Warnf(n.Pos, "line numbers are the file's own numbers, shown in the gutter of `reel still`", "focus %q matches no shown line", v)
			} else if missing := missingLines(cb.Lines, sel); missing != "" {
				r.diags.Warnf(n.Pos, "line numbers are the file's own numbers, shown in the gutter of `reel still`", "focus %q includes %s, which this block does not show", v, missing)
			}
		}
	}
	e.Code = cb
}

// missingLines names line numbers a selection asks for that no shown line has.
func missingLines(lines []source.Line, sel source.Selection) string {
	var miss []string
	for _, rg := range sel {
		for n := rg.From; n <= rg.To; n++ {
			found := false
			for _, l := range lines {
				if source.Selection([]source.Range{{Side: rg.Side, From: n, To: n}}).Has(l) {
					found = true
					break
				}
			}
			if !found {
				side := ""
				if rg.Side != 0 {
					side = string(rg.Side)
				}
				miss = append(miss, side+strconv.Itoa(n))
			}
		}
	}
	switch len(miss) {
	case 0:
		return ""
	case 1:
		return "line " + miss[0]
	}
	return fmt.Sprintf("lines %s to %s (%d lines)", miss[0], miss[len(miss)-1], len(miss))
}

func anyLine(lines []source.Line, sel source.Selection) bool {
	for _, l := range lines {
		if sel.Has(l) {
			return true
		}
	}
	return false
}

// base creates an element with id, classes, text, args and inline props.
func (r *resolver) base(n *script.Node, inst *instance) *c.Element {
	e := c.NewElement(n.Kind, n.Pos)
	isPart := inst != nil && inst.el != nil
	for _, a := range n.Args {
		switch {
		case a.Quoted:
			if e.Text != "" {
				r.diags.Errorf(a.Pos, "an element takes one quoted text", "second text on one line")
			}
			e.Text = a.Text
		case strings.HasPrefix(a.Text, "#") && len(a.Text) > 1:
			name := a.Text[1:]
			if !validName(name) {
				r.diags.Errorf(a.Pos, "use letters, digits, - and _", "bad id %q", a.Text)
				continue
			}
			if isPart {
				e.SetPart(name)
				e.SetOwner(inst.el)
			} else if e.ID() != "" {
				r.diags.Errorf(a.Pos, "an element has one id; use .class for groups", "second id on one line")
			} else {
				e.SetID(name)
			}
		case strings.HasPrefix(a.Text, ".") && len(a.Text) > 1:
			e.AddClass(a.Text[1:])
		default:
			e.Args = append(e.Args, a.Text)
		}
	}
	if isPart && e.PartName() == "" {
		e.SetOwner(inst.el)
	}
	if len(n.Raw) > 0 {
		e.Body = n.Raw
	}
	for _, p := range n.Props {
		if n.Kind == "plot" && (!c.IsProp(p.Key) || p.Key == "x" || p.Key == "y") {
			continue // ranges and parameters; the plot block reads them
		}
		r.checkProp(p.Key, p.Pos, nil)
		r.checkValue(p.Key, p.Value, p.Pos)
		e.Inline = append(e.Inline, c.Decl{Key: p.Key, Value: p.Value, Pos: p.Pos})
	}
	return e
}

// checkValue validates values that have a fixed vocabulary.
func (r *resolver) checkValue(key, val string, pos diag.Pos) {
	switch key {
	case "enter", "exit":
		r.oneOf(val, pos, c.EnterModes, key+" mode")
	case "ease":
		r.oneOf(val, pos, c.EaseModes, "ease mode")
	case "state":
		r.oneOf(val, pos, c.States, "state")
	case "flow":
		r.oneOf(val, pos, []string{"live", "fixed"}, "flow")
	case "tone", "outline":
		r.oneOf(val, pos, []string{"bad", "good", "warn", "info", "red", "green", "amber", "yellow", "blue", "none"}, "tone")
	case "lanes":
		r.oneOf(val, pos, []string{"1", "2"}, "lane count")
	case "dir":
		r.oneOf(val, pos, []string{"row", "col", "LR", "RL", "TD", "TB", "right", "left", "down", "up"}, "direction")
	case "sides":
		for _, side := range strings.Split(val, ",") {
			if !r.oneOf(strings.TrimSpace(side), pos, []string{"top", "right", "bottom", "left", "all"}, "side") {
				break
			}
		}
	case "hidden", "fit":
		r.oneOf(val, pos, []string{"true", "false"}, key+" value")
	case "for", "stagger":
		r.duration(val, pos, false)
	}
}

// checkSelectorKinds warns when a selector names a kind that does not exist,
// since such a rule silently applies to nothing.
func (r *resolver) checkSelectorKinds(sel *selector.Selector, pos diag.Pos) {
	known := map[string]bool{"edge": true, "scene": true}
	for _, k := range r.scope(pos.File).kindNames() {
		known[k] = true
	}
	var walk func(*selector.Selector)
	walk = func(s *selector.Selector) {
		for _, cx := range s.Group {
			for _, p := range cx.Parts {
				if p.Kind != "" && p.Kind != "*" && !known[p.Kind] {
					r.diags.Warnf(pos, hintFor(p.Kind, r.scope(pos.File).kindNames()), "style rule names unknown kind %q, so it applies to nothing", p.Kind)
				}
				for _, ps := range p.Pseudos {
					if ps.Not != nil {
						walk(ps.Not)
					}
				}
			}
		}
	}
	walk(sel)
}

func validName(s string) bool {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if !(b == '-' || b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
			return false
		}
	}
	return s != ""
}

func (r *resolver) edge(parent *c.Element, n *script.Node, inst *instance) {
	type seg struct {
		from script.Arg
		op   string
		to   *script.Arg
	}
	var segs []seg
	idx := 0
	for idx+1 < len(n.Args) && !n.Args[idx+1].Quoted && script.IsEdgeOp(n.Args[idx+1].Text) {
		op := n.Args[idx+1].Text
		if idx+2 >= len(n.Args) || n.Args[idx+2].Quoted || script.IsEdgeOp(n.Args[idx+2].Text) {
			if len(segs) == 0 {
				segs = append(segs, seg{from: n.Args[idx], op: op})
			}
			idx += 2
			break
		}
		to := n.Args[idx+2]
		segs = append(segs, seg{from: n.Args[idx], op: op, to: &to})
		idx += 2
	}
	var tail []script.Arg
	if idx+1 < len(n.Args) {
		tail = n.Args[idx+1:]
	}
	var label string
	var classes []string
	for _, a := range tail {
		if a.Quoted {
			label = a.Text
		} else if strings.HasPrefix(a.Text, ".") {
			classes = append(classes, a.Text[1:])
		} else {
			r.diags.Errorf(a.Pos, `connector lines take a quoted label and key=value pairs`, "unexpected %q", a.Text)
		}
	}
	var decls []c.Decl
	for _, p := range n.Props {
		r.checkProp(p.Key, p.Pos, nil)
		r.checkValue(p.Key, p.Value, p.Pos)
		decls = append(decls, c.Decl{Key: p.Key, Value: p.Value, Pos: p.Pos})
	}
	isPart := inst != nil && inst.el != nil
	for _, sg := range segs {
		e := c.NewElement("edge", n.Pos)
		if isPart {
			e.SetOwner(inst.el)
		}
		edge := &c.Edge{Op: sg.op}
		edge.From = r.edgeSel(sg.from, inst)
		if sg.to != nil {
			edge.To = r.edgeSel(*sg.to, inst)
		}
		e.Text = label
		for _, cl := range classes {
			e.AddClass(cl)
		}
		e.Inline = append(e.Inline, decls...)
		e.Edge = edge
		parent.Append(e)
	}
}

// edgeSel parses a connector end. Inside a component, `#x` means a part of
// the instance, so it is rewritten to an owner-relative selector at validation.
func (r *resolver) edgeSel(a script.Arg, inst *instance) *selector.Selector {
	sel := r.parseSel(a.Text, a.Pos)
	if sel == nil || inst == nil || inst.el == nil {
		return sel
	}
	for gi := range sel.Group {
		p := &sel.Group[gi].Parts[0]
		if p.ID != "" {
			p.Part, p.ID = p.ID, ""
		}
	}
	return sel
}

type instance struct {
	el   *c.Element
	vars map[string]string
	slot func(parent *c.Element)
}

func (r *resolver) instantiate(parent *c.Element, d *def, call *script.Node, outer *instance) {
	r.depth++
	defer func() { r.depth-- }()
	if r.depth > 32 {
		r.diags.Errorf(call.Pos, "a component probably uses itself", "components nested too deeply")
		return
	}
	params := map[string]bool{}
	vars := map[string]string{}
	for _, p := range d.params {
		params[p.Key] = true
		vars[p.Key] = p.Value
	}
	// separate parameter values from ordinary inline props
	ordinary := *call
	ordinary.Props = nil
	for _, p := range call.Props {
		if params[p.Key] {
			vars[p.Key] = p.Value
		} else {
			ordinary.Props = append(ordinary.Props, p)
		}
	}
	ordinary.Children = nil
	el := r.base(&ordinary, outer)
	el.SetOwner(nil)
	if outer != nil && outer.el != nil && el.PartName() != "" {
		el.SetOwner(outer.el)
	}
	vars["text"] = el.Text
	parent.Append(el)

	inst := &instance{el: el, vars: vars}
	callerChildren := call.Children
	inst.slot = func(p *c.Element) {
		for _, ch := range callerChildren {
			r.element(p, ch, outer)
		}
	}
	for _, b := range d.body {
		r.element(el, b, inst)
	}
	if len(callerChildren) > 0 && !hasSlot(d.body) {
		r.diags.Errorf(callerChildren[0].Pos, fmt.Sprintf("%s has no slot for children", d.name), "unexpected lines under %s", d.name)
	}
}

func hasSlot(ns []*script.Node) bool {
	for _, n := range ns {
		if n.Kind == "slot" || hasSlot(n.Children) {
			return true
		}
	}
	return false
}

func (r *resolver) repeat(parent *c.Element, n *script.Node, inst *instance) {
	var baseVars map[string]string
	var el *c.Element
	var slot func(*c.Element)
	if inst != nil {
		baseVars, el, slot = inst.vars, inst.el, inst.slot
	}
	count, ok := r.repeatCount(n, baseVars)
	if !ok {
		return
	}
	for i := 1; i <= count; i++ {
		inner := &instance{el: el, vars: cloneVars(baseVars, i), slot: slot}
		for _, ch := range n.Children {
			r.element(parent, ch, inner)
		}
	}
}

var varRe = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_-]*)\}`)

// subst returns a copy of n with {name} replaced in args and prop values.
// Children are substituted when they are expanded, so a repeat can add {i}.
func subst(n *script.Node, vars map[string]string, diags *diag.List, deferRepeatIndex bool) *script.Node {
	cp := *n
	rep := func(s string, pos diag.Pos) string {
		return varRe.ReplaceAllStringFunc(s, func(m string) string {
			k := m[1 : len(m)-1]
			if v, ok := vars[k]; ok {
				return v
			}
			if deferRepeatIndex && k == "i" { // filled in by an enclosing repeat
				return m
			}
			diags.Errorf(pos, "parameters: "+strings.Join(keys(vars), ", "), "unknown parameter {%s}", k)
			return m
		})
	}
	cp.Args = make([]script.Arg, len(n.Args))
	for i, a := range n.Args {
		a.Text = rep(a.Text, a.Pos)
		cp.Args[i] = a
	}
	cp.Props = make([]script.Prop, len(n.Props))
	for i, p := range n.Props {
		p.Value = rep(p.Value, p.Pos)
		cp.Props[i] = p
	}
	if strings.Contains(cp.Kind, "{") {
		cp.Kind = rep(cp.Kind, n.Pos)
	}
	return &cp
}

func keys(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (r *resolver) parseSel(src string, pos diag.Pos) *selector.Selector {
	sel, err := selector.ParseSelector(src)
	if err != nil {
		r.diags.Errorf(pos, "e.g. #api, .hot, process:first or #api/unit1", "bad selector %q: %v", src, err)
		return nil
	}
	return sel
}

func (r *resolver) checkProp(key string, pos diag.Pos, extra map[string]bool) {
	if c.IsProp(key) || extra[key] {
		return
	}
	r.diags.Warnf(pos, hintFor(key, c.Props), "unknown property %q", key)
}

func (r *resolver) duration(s string, pos diag.Pos, relative bool) (time.Duration, bool) {
	if relative {
		s = strings.TrimPrefix(s, "+")
	}
	d, err := time.ParseDuration(s)
	if err != nil || d < 0 {
		r.diags.Errorf(pos, "e.g. 1.5s or 300ms", "bad duration %q", s)
		return 0, false
	}
	return d, true
}

func (r *resolver) oneOf(v string, pos diag.Pos, allowed []string, what string) bool {
	for _, a := range allowed {
		if a == v {
			return true
		}
	}
	r.diags.Errorf(pos, "use one of: "+strings.Join(allowed, ", "), "unknown %s %q", what, v)
	return false
}

func (m *reelModule) kindNames() []string {
	out := c.AllKinds()
	for k := range m.defs {
		out = append(out, k)
	}
	for k := range m.seqs {
		out = append(out, k)
	}
	return out
}

func hintFor(word string, candidates []string) string {
	if s := diag.Closest(word, candidates); s != "" {
		return fmt.Sprintf("did you mean %q?", s)
	}
	return ""
}

// idHint suggests the nearest id or part on screen for a selector that matched nothing.
func (r *resolver) idHint(root *c.Element, src string) string {
	var names []string
	root.Walk(func(e *c.Element) {
		if e.ID() != "" {
			names = append(names, "#"+e.ID())
		}
		if o := e.OwnerElement(); o != nil && e.PartName() != "" && o.ID() != "" {
			names = append(names, "#"+o.ID()+"/"+e.PartName())
		}
	})
	names = uniq(names)
	if s := diag.Closest(src, names); s != "" {
		return fmt.Sprintf("did you mean %s?", s)
	}
	if len(names) == 0 {
		return "nothing on screen has an id yet"
	}
	if len(names) > 6 {
		names = names[:6]
	}
	return "on screen: " + strings.Join(names, ", ")
}

// validate checks a styled scene: ids, targets, connector ends and values.
// windowCode folds long code and diff blocks down to the lines around
// their focus and every line a mark step in the scene points at, so they
// stay readable instead of being scaled down. `lines` or `context=` control it.
func (r *resolver) windowCode(s *c.Scene) {
	keep := map[*c.CodeBlock]source.Selection{}
	s.Root.Walk(func(e *c.Element) {
		if e.Code != nil && e.Code.Focus != nil {
			keep[e.Code] = append(keep[e.Code], e.Code.Focus...)
		}
	})
	for _, st := range s.Steps {
		v, ok := st.Lookup("lines")
		if st.Verb != "mark" || !ok || st.Target == nil {
			continue
		}
		sel, err := source.ParseSelection(v)
		if err != nil {
			continue
		}
		for _, e := range c.Select(s.Root, st.Target) {
			if e.Code != nil {
				keep[e.Code] = append(keep[e.Code], sel...)
			}
		}
	}
	s.Root.Walk(func(e *c.Element) {
		if e.Code == nil || e.Code.Windowed || e.Carried {
			return
		}
		context := 3
		if v, ok := e.Computed["context"]; ok {
			if n, err := strconv.Atoi(v.Value); err == nil && n >= 0 {
				context = n
			}
		}
		lines := source.Window(e.Code.Lines, keep[e.Code], context, 16)
		for context > 0 && len(lines) > 18 { // many marks: keep fewer lines around each
			context--
			lines = source.Window(e.Code.Lines, keep[e.Code], context, 16)
		}
		e.Code.Lines = lines
		e.Code.Windowed = true
	})
}

func (r *resolver) validate(s *c.Scene) {
	r.checkOn(s)
	r.checkMoments(s)
	fanEdges(s)
	seen := map[string]*c.Element{}
	s.Root.Walk(func(e *c.Element) {
		if id := e.ID(); id != "" {
			if old, dup := seen[id]; dup {
				hint := fmt.Sprintf("first used at %s", old.Pos)
				if old.Pos.Line < s.Pos.Line {
					hint = "it is still on screen from an earlier scene; start this scene with `clear` or pick a new id"
				}
				r.diags.Errorf(e.Pos, hint, "id #%s is used twice in scene %s", id, s.Name)
			} else {
				seen[id] = e
			}
		}
		if e.Edge != nil {
			for _, end := range []*selector.Selector{e.Edge.From, e.Edge.To} {
				if end == nil {
					continue
				}
				scope := s.Root
				if o := e.OwnerElement(); o != nil {
					scope = o
				}
				if len(c.Select(scope, end)) == 0 {
					r.diags.Errorf(e.Pos, r.idHint(s.Root, end.Src), "connector end %s matches nothing", end.Src)
				}
			}
		}
	})
	for _, st := range s.Steps {
		if st.Target != nil && len(c.Select(s.Root, st.Target)) == 0 {
			r.diags.Errorf(st.Pos, r.idHint(s.Root, st.Target.Src), "%s target %s matches nothing in scene %s", st.Verb, st.Target.Src, s.Name)
		}
	}
	r.checkData(s)
	r.checkPlots(s)
}

func uniq(xs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

// checkOn makes sure every on= names words the last say line before it says.
func (r *resolver) checkOn(s *c.Scene) {
	var said []string
	have := false
	for _, st := range s.Steps {
		if st.Verb == "say" {
			said, have = c.SpokenWords(st.Spoken()), true
			continue
		}
		phrase, ok := st.Lookup("on")
		if !ok {
			continue
		}
		switch {
		case !have:
			r.diags.Errorf(st.Pos, "put the step after the say line that names it", "on=%q has no say line before it", phrase)
		case c.FindWords(said, phrase) < 0:
			r.diags.Errorf(st.Pos, fmt.Sprintf("the line says: %s", strings.Join(said, " ")), "the narration before this step never says %q", phrase)
		}
	}
}

// outermost drops elements nested inside another element of the list.
func outermost(els []*c.Element) []*c.Element {
	in := map[*c.Element]bool{}
	for _, e := range els {
		in[e] = true
	}
	var out []*c.Element
	for _, e := range els {
		nested := false
		for p := e.ParentElement(); p != nil; p = p.ParentElement() {
			if in[p] {
				nested = true
				break
			}
		}
		if !nested {
			out = append(out, e)
		}
	}
	return out
}

func hasQuoted(args []script.Arg) bool {
	for _, a := range args {
		if a.Quoted {
			return true
		}
	}
	return false
}

// fanEdges turns a connector whose ends match several elements into one
// connector per pair, so `#lb -> .server` reaches every server, including
// ones a later step shows.
func fanEdges(s *c.Scene) {
	var edges []*c.Element
	s.Root.Walk(func(e *c.Element) {
		if e.Edge != nil && e.Edge.FromEl == nil && e.Edge.ToEl == nil {
			edges = append(edges, e)
		}
	})
	for _, e := range edges {
		scope := s.Root
		if o := e.OwnerElement(); o != nil {
			scope = o
		}
		from, to := e.Edge.Ends(scope)
		if len(from) < 2 && len(to) < 2 || len(from) == 0 || len(to) == 0 {
			continue
		}
		for i, f := range from {
			for j, t := range to {
				if f == t {
					continue
				}
				if i == 0 && j == 0 {
					e.Edge.FromEl, e.Edge.ToEl = f, t
					continue
				}
				e.Fan(f, t)
			}
		}
	}
}
