package composition

import "sort"

// The catalog is the ubiquitous language of a script: every built-in kind,
// verb and property. `reel ref` prints it and `reel check` validates against it.
// Kinds defined by themes or `define` blocks are added at resolve time.

// Primitives are drawn directly.
var Primitives = []string{
	"box", "card", "circle", "decision", "store", "stack",
	"title", "p", "code", "label", "metric", "arrow", "meter", "badge", "timer",
	"status", "image", "movie",
}

// Layouts arrange their children.
var Layouts = []string{"row", "col", "grid", "table", "tree", "aside", "layer", "place"}

// Blocks are content with their own input format.
var Blocks = []string{"diff", "terminal", "array", "chart", "timeline", "mermaid", "math", "git", "plot"}

// Verbs are steps. They change what is on screen over time.
var Verbs = []string{
	"focus", "dim", "active", "select", "trace", "rest", // states
	"pulse", "shake", // attention
	"leave", "clear", // exits
	"fail", "recover", // the down state
	"isolate", "return", // sub-scenes
	"camera", "send", "ping", "move", "type", "play", "walk", "swap", "mark", "ptr", "show", "set",
	"sort",         // charts
	"note", "zoom", // plots and 2D camera
	"say", "sound", "wait", "hold",
}

// States an element can be in.
var States = []string{"rest", "focus", "dim", "active", "select", "trace", "down"}

// EnterModes and ExitModes share the same names.
var EnterModes = []string{"draw", "fade", "rise", "pop", "slide-left", "slide-right", "slide-up", "slide-down", "type", "none"}

// EaseModes lists the easing curves accepted by ease=.
var EaseModes = []string{"linear", "in", "out", "in-out", "spring"}

// Props lists every built-in property name.
var Props = []string{
	// layout
	"w", "h", "r", "gap", "align", "justify", "pad", "wrap", "cols", "span", "x", "y", "scale",
	// look and state
	"state", "font", "color", "tone", "size", "note", "label", "title", "route", "side", "opacity",
	// motion
	"enter", "exit", "stagger", "for", "at", "mark-start", "mark-end", "ease", "keep",
	// content
	"file", "loop", "path", "lines", "hunk", "focus", "lang", "items", "n", "data", "kind",
	"ptr", "cells", "unit", "dir", "rank", "order", "hidden", "fit", "flow", "sides", "len", "max", "aside", "backdrop", "keep", "from", "layout", "carry", "travel", "context", "speak", "model", "on", "to", "reveal",
	// system components: lanes, replies, spending, outlines, anchors
	"lanes", "reply", "spend", "outline", "anchor", "unit", "idle",
	"threshold", "cross", "row", // charts
	"square", "marks", // plots
}

// IsVerb reports whether k names a step.
func IsVerb(k string) bool { return contains(Verbs, k) }

// IsBuiltinKind reports whether k is a built-in element kind.
func IsBuiltinKind(k string) bool {
	return contains(Primitives, k) || contains(Layouts, k) || contains(Blocks, k) || k == "use"
}

// IsProp reports whether p is a built-in property.
func IsProp(p string) bool { return contains(Props, p) }

// AllKinds returns built-in kinds and verbs, for suggestions.
func AllKinds() []string {
	out := append(append(append(append([]string{}, Primitives...), Layouts...), Blocks...), Verbs...)
	sort.Strings(out)
	return out
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// KindProps lists the properties that mean something for each kind, beyond
// the ones every element takes (state, enter, exit, hidden, w, h). It is
// what `reel ref` prints.
var KindProps = map[string]string{
	"box":      `"text" r= (corner radius) tone=bad|good|warn|info outline= (tones only the outline; set #b outline=bad changes it smoothly)`,
	"card":     `"text that wraps" title="header" w= (wrap width) tone=`,
	"circle":   `"text" r=`,
	"decision": `"text"`,
	"store":    `"text"`,
	"stack":    `"text"`,
	"title":    `"text with ==emphasis=="`,
	"p":        `"text" (wraps)`,
	"label":    `"text" color= font= size=`,
	"meter":    `"3" max=5 kind=slots|bar|dots len= (bar length) r= (dot radius) unit="tokens" (a count under it: 3 of 5 tokens) tone=; set #m "4" fills or empties it smoothly, refilled dots grow back`,
	"status":   `"Closed" tone=good|bad|warn|info; a dot and a label. set #s "Open" tone=bad changes both smoothly; play #s for=4s shows a small countdown ring beside the label`,
	"movie":    `file=PATH.mjpeg w= h= r= opacity= at=TIME loop=true|false (silent, 24 fps)`,
	"image":    `file=PATH w= h= r= (corner radius) opacity= (0..1); scales preserving aspect ratio if only w= or h= is given`,
	"badge":    `"leader" tone=; a small tag pinned to the top right corner of the element it is written inside`,
	"timer":    `"TTL" r=16 tone= idle=hide (seen only while it runs); a ring that empties while play #t for=5s runs, full again at each play`,
	"arrow":    `"text above it" dir=right|left|down|up len=40`,
	"metric":   `"1024" label="what it counts" note="where it comes from" size= tone=bad|good|warn|info`,
	"code":     `LANG, indented lines or file= lines=; focus= context= (lines kept around focus)`,
	"diff":     `indented git diff or file= path= hunk=; focus=+12..+14 context=`,
	"terminal": `indented lines; "$ " starts a command`,
	"array":    `values... ptr="lo=0 hi=7"`,
	"chart":    `bar [horizontal]|line, indented CSV with a header row; unit=ms (after value labels) focus=ROW (accent one row at rest) threshold="900 Capacity" (a dashed line; a ring marks where a line crosses it) cross="Over at {x} min"; set #c ROW=240 eases a bar and counts its label, sort #c [asc] reorders bars, mark #c row=ROW moves the accent`,
	"timeline": `unit=, indented lanes: label | 0-18 text | *18-22 strong; play fills spans behind the playhead; mark #tl span=NAME note="…" singles a span out in amber with a readout under the axis`,
	"mermaid":  `reveal=steps (start empty; walk and show add parts), indented flowchart LR|TD or sequenceDiagram (participant, ->>, -->>, -x, Note, alt/else/opt/loop/par/end, autonumber)`,
	"math":     `"TeX" size=`,
	"plot":     `x=0..4pi y=-1..1 (ranges take pi, e and fractions) square=true (equal units) NAME=VALUE (a parameter, e.g. a=0); indented curves: y = EXPR, curve x=EXPR y=EXPR t=0..2pi, polar r = EXPR theta=0..2pi, a complex EXPR of t drawn as (Re, Im) with t=0..30, each with marks=zeros; point (1, 0.8) "label". play traces the curves (to=t=14.13 stops part way), set #p a=1 eases a parameter, note #p (0,0) "text" pins an amber note, zoom #p x=a..b y=c..d rescales the axes (zoom #p goes back)`,
	"row":      `gap= align= justify= pad= dir= fit= flow=live (children not shown yet or gone take no room; the rest glide) sides=left,right,bottom (draw those edges; sides=all r=12 a rounded frame) anchor=true (connectors to the component holding it end here)`,
	"col":      `gap= align= justify= pad= dir= fit= flow=live sides= anchor=true`,
	"grid":     `cols= gap= flow=live`,
	"aside":    `layout=left|center|right gap= align=; a column shown only while an isolate step names it (aside=#id): beside the isolated element, or below it with layout=center`,
	"git":      `indented commands: commit [id], branch NAME, checkout NAME, merge NAME [ff], rebase NAME (Mermaid gitGraph lines work too); play #g reveals them one by one, play #g to=3 up to the third`,
	"tree":     `kind=binary gap= rank= (level height); each child is a node, a node's children its children in the tree; nodes never move when one is shown; side=right puts a lone child of a binary node on the right`,
	"table":    `flow=live (default); each child is a row, its children the cells; columns line up and rules part the rows`,
	"layer":    `(children stacked)`,
	"place":    `children take x= y=`,
}

// TimingProp reports whether a step property sets when the step runs
// rather than what it does.
func TimingProp(k string) bool {
	return k == "at" || k == "for" || k == "on" || k == "ease" || k == "mark-start" || k == "mark-end"
}
