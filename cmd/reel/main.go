// Command reel turns .reel scripts into explainer videos.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image/png"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"

	"github.com/nessalabs/nessa-video/internal/app"
	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/encode"
	"github.com/nessalabs/nessa-video/internal/encode/aac"
	"github.com/nessalabs/nessa-video/internal/encode/x264"
	"github.com/nessalabs/nessa-video/internal/render/canvas"
	"github.com/nessalabs/nessa-video/internal/theme"
	"github.com/nessalabs/nessa-video/internal/voice"
	"github.com/nessalabs/nessa-video/internal/voice/elevenlabs"
	"github.com/nessalabs/nessa-video/internal/voice/phonon"
	skill "github.com/nessalabs/nessa-video/skills/reel"
)

// version is set at build time: make build VERSION=v0.1.0.
var version = "dev"

const usage = `reel turns .reel scripts into explainer videos (MP4).

3D tools:
  reel assets [--json | --source | --scene] [QUERY]   Search bundled models
  reel assets --game [QUERY ...]       Game placements by role, alias or name
  reel review [--text] [--watch] [--scene NAME] [-o DIR] FILE   Image sheets or text-only 3D plans
  reel check --surfaces [--json] FILE       Detect coincident box faces
  reel export --web -o walk.html FILE      Offline walk (add --serve for shared sessions)
  reel export-scene -o model.glb FILE       Export a static 3D pose
  reel export-scene -o instances.json FILE  Export shared geometry and transforms

Workflow for agents and people:
  1. Learn the script format:   reel skill          (compact quick reference; add 2d|3d|audio|video|web|craft|all)
                                reel ref            (every element, step signature and property)
  2. Write a .reel file. Start from the minimal script at the end of this help.
  3. Check it:                  reel check --layout FILE   exit 0 = ok, 1 = problems;
                                --layout checks overlaps/clipping without rendering PNGs.
                                Add --json for machine-readable output. Pass - for stdin.
  4. Inspect the layout:        reel inspect --at 1 FILE   text bounds at a frame
     Preview the image:         reel still --scale 0.25 -o DIR FILE
  5. Render it:                 reel render --draft -o draft.mp4 FILE
                                reel render -o OUT.mp4 FILE
  Fix what check reports and re-run until it passes before rendering.

Commands:
  google api set|status|unset
                Manage your own Google AI Studio key. Uses the official gemini-api login.
  google video --text PROMPT [--model MODEL] [--project PROJECT] [--dry-run]
                AI Studio Omni by default. Cloud Veo uses application default credentials. Live requests may incur charges.
  elevenlabs video (--text PROMPT | --file FILE.mp4) [--dry-run]
                Prepare a silent movie for offline playback. See reel ref video.
  elevenlabs login | elevenlabs prepare --text BRIEF [--dry-run] | elevenlabs prepare --file FILE.wav
                Prepare a local WAV. Only explicit generation may use credits.
  check [--json] [--timeline] [--layout] [--explain SELECTOR] FILE|-
                Parse and resolve a script; report problems with line numbers.
                --timeline lists step times and named moments; --layout checks each scene
                for overlaps and offscreen clipping; --explain '#id' shows where
                each property of an element came from.
  still [--scene NAME | --at SECONDS] [--scale FACTOR] [-o PATH] FILE|-
                Render how each scene looks once its steps have run, as PNG.
  render [--backend cpu|metal|metal-video] [-o OUT.mp4] [--draft] [--scale FACTOR] [--crf N] [--preset NAME] [--mute] FILE|-
                Render the whole video. --draft previews fast (scale=0.5,
                preset=ultrafast, crf=28). --mute skips narration and local sounds.
  worker        Render silent Metal movies from JSON lines on stdin (reel ref worker).
  float [--timeout 12s] [--mute] FILE
                Play a narrated 3D model over the macOS desktop. Esc dismisses it.
  skill [2d|3d|audio|video|web|craft|all]
                Print the compact quick reference, or a specific topic guide.
  skill install [DIR]
                Install the skill for an agent (default ~/.claude/skills/reel).
  ref           Print the built-in kinds, step signatures and properties.
  ref 3d        Show 3D parts, component imports, lofts, meshes and motion presets.
  ref audio     Set up local narration, time speech to a scene and export audio.
  ref worker    Use the persistent macOS Metal movie worker.
  ref web       Build and embed an interactive WebAssembly viewer in a chat host.
  3d --help     Quick guide to authoring, inspecting, previewing and exporting 3D.
  inspect [--at SEC | --from SEC --to SEC --every-frames N] [--summary] [--focus NAME|PATH]
          [--position] [--guides LIST] [--crop square|W:H] [--overlaps]
          [--bounds] [--ascii] [--json] FILE
                Locate objects, count a component's geometry and check framing.
  import [-o OUT.glb] FILE.blend
                Export visible meshes from a Blender project using installed Blender.
  themes        List the built-in theme packs (hairline, paper).
  theme export NAME [DIR]
                Copy a built-in pack to DIR (default themes/NAME) to edit it.
  version       Print the version.

System design: the hairline and paper themes have service, panel, compare,
steps, breaker, limiter and cache (with entry rows). Requests travel as
labelled cards on their own lane and answers come back on another:
send #client to=#svc "req 1" reply="200"; spend=#rl takes a limiter token;
set #cb "Open" tone=bad changes a state light; play #cb for=4s runs its
countdown; move #e first reorders a list. See examples/systems.reel and reel ref.

Narration: put "voice phonon" under the video line to narrate with the
built-in local voice (Micah; no account or network needed), or
"voice elevenlabs VOICE_ID" with ELEVENLABS_API_KEY set or in a .env file.

Data moves too: "set #chart /checkout=240" eases a bar and counts its label,
"sort #chart" slides bars into order, "play #tl" fills a timeline's spans
behind its playhead and "mark #tl span=orders" singles one out; a set on a
table cell cross-fades in place and a shown row slides in, highlighted.

Maths: a plot block draws curves from expressions and animates them:
  plot #p x=0..4pi y=-1..1 a=0          (ranges, then parameters)
    y = sin(x) + a*sin(3x)/3            (also: curve x=… y=… t=0..2pi,
    zeta(1/2 + i*t) t=0..30 marks=zeros  polar r = …, point (1, 0.8) "peak")
"play #p" traces the curves (to=t=14.13 stops part way), "set #p a=1" eases
a parameter, "note #p (0,0) \"first zero\"" pins an amber note, "zoom #p
x=-.5..0.5 y=-.5..0.5" rescales the axes toward a point ("zoom #p" goes back).
See examples/plot.reel.

Minimal script:
  video "What a cache does" voice=phonon

  scene hit "A ==cache hit=="
    row gap=40
      box #app "app"
      box #cache "cache"
    #app -> #cache
    say "The app asks the cache first."
      on "cache first" focus #cache only

More: https://github.com/nessalabs/nessa-video (docs/agents/README.md)
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "assets":
		os.Exit(assetsCommand(os.Args[2:], os.Stdout, os.Stderr))
	case "google":
		os.Exit(googleCommand(os.Args[2:]))
	case "elevenlabs":
		os.Exit(elevenLabsCommand(os.Args[2:]))
	case "export":
		os.Exit(exportWeb(os.Args[2:]))
	case "export-scene":
		os.Exit(exportScene(os.Args[2:]))
	case "check":
		os.Exit(check(os.Args[2:]))
	case "inspect":
		os.Exit(inspect(os.Args[2:], os.Stdout, os.Stderr))
	case "3d":
		os.Exit(threeDHelp(os.Args[2:], os.Stdout, os.Stderr))
	case "import":
		os.Exit(importCmd(os.Args[2:]))
	case "review":
		os.Exit(review(os.Args[2:]))
	case "still":
		os.Exit(still(os.Args[2:]))
	case "render":
		os.Exit(renderCmd(os.Args[2:]))
	case "worker":
		if len(os.Args) > 2 {
			if len(os.Args) == 3 && (os.Args[2] == "--help" || os.Args[2] == "-h") {
				fmt.Println("usage: reel worker < jobs.jsonl (see reel ref worker)")
				return
			}
			fmt.Fprintln(os.Stderr, "usage: reel worker < jobs.jsonl (see reel ref worker)")
			os.Exit(2)
		}
		if err := runWorker(); err != nil {
			fmt.Fprintln(os.Stderr, "reel worker:", err)
			os.Exit(1)
		}
	case "float":
		os.Exit(floatCmd(os.Args[2:], os.Stdout, os.Stderr))
	case "themes":
		for _, n := range theme.Names() {
			def := ""
			if n == theme.Default {
				def = " (default)"
			}
			fmt.Println(n + def)
		}
	case "theme":
		os.Exit(themeCmd(os.Args[2:]))
	case "ref":
		if len(os.Args) == 3 && (os.Args[2] == "3d" || os.Args[2] == "web" || os.Args[2] == "audio" || os.Args[2] == "video" || os.Args[2] == "worker") {
			b, err := skill.Files.ReadFile("references/" + os.Args[2] + ".md")
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			os.Stdout.Write(b)
		} else if len(os.Args) == 2 {
			ref()
		} else {
			fmt.Fprintln(os.Stderr, "usage: reel ref [3d|web|audio|video|worker]")
			os.Exit(2)
		}
	case "skill":
		os.Exit(skillCmd(os.Args[2:]))
	case "version", "--version", "-v":
		fmt.Println("reel " + version)
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "reel: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
}

func readScript(file string, stdin io.Reader) (src []byte, dir, label string, err error) {
	if file == "-" {
		src, err = io.ReadAll(stdin)
		return src, ".", "<stdin>", err
	}
	src, err = os.ReadFile(file)
	return src, filepath.Dir(file), file, err
}

func check(args []string) int {
	return checkTo(args, os.Stdin, os.Stdout, os.Stderr)
}

func checkTo(args []string, stdin io.Reader, out, errs io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(errs)
	asJSON := fs.Bool("json", false, "print JSON")
	explain := fs.String("explain", "", "show where each property of matching elements came from")
	surfaces := fs.Bool("surfaces", false, "check coincident, differently coloured box faces at scene start")
	timeline := fs.Bool("timeline", false, "list step times and named moments")
	layoutCheck := fs.Bool("layout", false, "check each scene for overlaps and offscreen clipping")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(errs, "usage: reel check [--json] [--timeline] [--layout] [--surfaces] [--explain SELECTOR] FILE|-")
		return 2
	}
	file := fs.Arg(0)
	src, dir, label, err := readScript(file, stdin)
	if err != nil {
		fmt.Fprintln(errs, "reel:", err)
		return 2
	}
	rep := app.CheckWith(string(src), dir, offlineVoice)

	if *surfaces && rep.OK {
		issues := rep.CheckSurfaces()
		if *asJSON {
			printJSON(issues)
		} else {
			for name, hits := range issues {
				fmt.Fprintf(os.Stderr, "%s: %d potential surface conflicts (max 10000). Use stack for adjoining layers.\n", name, len(hits))
				for _, h := range hits[:min(8, len(hits))] {
					fmt.Fprintf(os.Stderr, "  %d %q / %d %q on %s at %.4fm (%.4f m²)\n", h.A, h.LabelA, h.B, h.LabelB, h.Axis, h.Plane, h.Area)
				}
			}
			if len(issues) == 0 {
				fmt.Println("ok: no conflicting axis-aligned box colours at scene start")
			}
		}
		if len(issues) > 0 {
			return 1
		}
		return 0
	}
	if *explain != "" {
		ex, err := rep.Explain(*explain)
		if err != nil {
			fmt.Fprintln(errs, "reel:", err)
			return 1
		}
		if *asJSON {
			writeJSON(out, ex)
		} else {
			for _, e := range ex {
				fmt.Fprintf(out, "%s  (scene %s, defined at %s)\n", e.Element, e.Scene, e.Where)
				for _, p := range e.Props {
					detail := ""
					if p.Detail != "" {
						detail = ", " + p.Detail
					}
					fmt.Fprintf(out, "  %-8s %-10s %s at %s%s\n", p.Key, p.Value, p.From, p.Where, detail)
				}
			}
		}
		return 0
	}

	var layoutIssues []layoutIssue
	if *layoutCheck && rep.OK {
		layoutIssues, err = checkLayout(rep)
		if err != nil {
			fmt.Fprintln(errs, "reel:", err)
			return 1
		}
	}

	if *asJSON {
		if *layoutCheck {
			if layoutIssues == nil {
				layoutIssues = []layoutIssue{}
			}
			writeJSON(out, checkLayoutReport{CheckReport: rep, LayoutIssues: layoutIssues})
		} else {
			writeJSON(out, rep)
		}
	} else {
		if *timeline && rep.OK {
			fmt.Fprint(out, rep.FormatTimeline())
		}
		fmt.Fprint(out, rep.FormatText(label))
		if *layoutCheck && rep.OK {
			writeLayoutIssues(out, layoutIssues)
		}
	}
	if !rep.OK {
		return 1
	}
	return 0
}

func ref() {
	refTo(os.Stdout)
}

func refTo(out io.Writer) {
	sec := func(title string, items []string) {
		fmt.Fprintf(out, "%s\n  %s\n\n", title, strings.Join(items, " "))
	}
	fmt.Fprintln(out, "3D scenes can import reusable parts, build hulls from cross-sections, and animate meshes. Run reel ref 3d for syntax.")
	fmt.Fprintln(out, "Kinds and what they take (every element also takes state= enter= exit= ease= hidden= w= h=)")
	for _, group := range [][]string{c.Primitives, c.Layouts, c.Blocks} {
		for _, k := range group {
			fmt.Fprintf(out, "  %-9s %s\n", k, c.KindProps[k])
		}
	}
	fmt.Fprintln(out, "  laptop, phone, server, process, db, queue: theme components; run `reel theme export hairline` to see their parts")
	fmt.Fprintln(out, "  service \"API\" status= tone=, panel title= tone= w=, compare gap=, steps gap=: layout & service components")
	fmt.Fprintln(out, "  breaker \"Closed\" label= tone= limit=3, limiter tokens=6 unit=, cache count= size=3 (holds entry \"key\" value=): system components")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Steps")
	fmt.Fprintln(out, "  Core & Narration:")
	fmt.Fprintln(out, `    say ["heading"] [speak="…"]  (indented children run during line; on "words" <step>)`)
	fmt.Fprintln(out, `    wait DUR, hold DUR, clear [keep=SEL], with (inline or block), repeat N`)
	fmt.Fprintln(out, "  States & Attention:")
	fmt.Fprintln(out, `    focus SEL [only], dim SEL, rest [SEL], fail SEL, recover SEL, active/select/trace SEL`)
	fmt.Fprintln(out, `    show SEL [from=#src], leave SEL [to=#dst], pulse SEL, shake SEL`)
	fmt.Fprintln(out, "  Motion & Camera:")
	fmt.Fprintln(out, `    send SEL [to=#dst] ["req"] [reply="200"|drop] [carry=#el] [spend=#rl]  (indented: on arrive/reply <step>)`)
	fmt.Fprintln(out, `    ping SEL [to=#dst]`)
	fmt.Fprintln(out, `    move SEL [to=#dst | first | last], isolate SEL [aside=#a] [backdrop=dim|hide], return [SEL]`)
	fmt.Fprintln(out, `    zoom [SEL | reset | #plot x=.. y=..], camera zoom|pan SEL | reset`)
	fmt.Fprintln(out, "  Data & Plots:")
	fmt.Fprintln(out, `    set SEL "val"|+N|-N [tone=] [outline=] | set #chart ROW=val | set #plot param=val`)
	fmt.Fprintln(out, `    play SEL [to=N|t=V], walk SEL ID…, type SEL, mark SEL lines=|cells=|row=|span=, ptr SEL k=i, swap SEL i j, sort SEL [asc], note #p (x,y) "text"`)
	fmt.Fprintln(out)
	sec("States", c.States)
	sec("Enter and exit modes", c.EnterModes)
	sec("Ease modes", c.EaseModes)
	themes := make([]string, 0, len(theme.Names()))
	for _, n := range theme.Names() {
		if n == theme.Default {
			themes = append(themes, n+" (default)")
		} else {
			themes = append(themes, n)
		}
	}
	sec("Themes", themes)
	sec("Properties", c.Props)
	fmt.Fprintln(out, "Connectors\n  a -> b   a -| b   a ~> b   a ..> b   a <-> b   a -- b   (chains: a -> b -> c)")
}

// skillCmd prints the skill (compact quick reference by default, or a specific
// topic), or with `install [DIR]` writes it where an agent loads skills from.
func skillCmd(args []string) int {
	return skillTo(args, os.Stdout, os.Stderr)
}

func skillTo(args []string, out, errs io.Writer) int {
	const skillUsage = "usage: reel skill [2d|3d|audio|video|web|craft|all|install [DIR]]"
	if len(args) == 0 {
		b, err := skill.Files.ReadFile("references/quick.md")
		if err != nil {
			fmt.Fprintln(errs, "reel:", err)
			return 1
		}
		out.Write(b)
		if len(b) > 0 && b[len(b)-1] != '\n' {
			fmt.Fprintln(out)
		}
		fmt.Fprintln(out, "\nMore topics: reel skill 2d | 3d | audio | video | web | craft | all")
		fmt.Fprintln(out, "Install for an agent: reel skill install [DIR]")
		return 0
	}
	if args[0] == "install" {
		if len(args) > 2 {
			fmt.Fprintln(errs, skillUsage)
			return 2
		}
		dir := ""
		if len(args) == 2 {
			dir = args[1]
		} else {
			home, err := os.UserHomeDir()
			if err != nil {
				fmt.Fprintln(errs, "reel:", err)
				return 1
			}
			dir = filepath.Join(home, ".claude", "skills", "reel")
		}
		err := fs.WalkDir(skill.Files, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := skill.Files.ReadFile(p)
			if err != nil {
				return err
			}
			dst := filepath.Join(dir, filepath.FromSlash(p))
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			return os.WriteFile(dst, b, 0o644)
		})
		if err != nil {
			fmt.Fprintln(errs, "reel:", err)
			return 1
		}
		fmt.Fprintln(out, "installed the reel skill in", dir)
		return 0
	}
	if len(args) != 1 {
		fmt.Fprintln(errs, skillUsage)
		return 2
	}
	switch args[0] {
	case "all":
		mainDoc, err := skill.Files.ReadFile("SKILL.md")
		if err != nil {
			fmt.Fprintln(errs, "reel:", err)
			return 1
		}
		out.Write(mainDoc)
		refs, _ := fs.Glob(skill.Files, "references/*.md")
		for _, r := range refs {
			b, err := skill.Files.ReadFile(r)
			if err != nil {
				fmt.Fprintln(errs, "reel:", err)
				return 1
			}
			fmt.Fprintf(out, "\n\n<!-- %s -->\n\n", r)
			out.Write(b)
		}
		return 0
	case "2d", "3d", "audio", "video", "web":
		name := args[0]
		if name == "2d" {
			name = "language"
		}
		b, err := skill.Files.ReadFile("references/" + name + ".md")
		if err != nil {
			fmt.Fprintln(errs, "reel:", err)
			return 1
		}
		out.Write(b)
		return 0
	case "craft":
		mainDoc, err := skill.Files.ReadFile("SKILL.md")
		if err != nil {
			fmt.Fprintln(errs, "reel:", err)
			return 1
		}
		expDoc, err := skill.Files.ReadFile("references/explaining.md")
		if err != nil {
			fmt.Fprintln(errs, "reel:", err)
			return 1
		}
		out.Write(mainDoc)
		fmt.Fprint(out, "\n\n<!-- references/explaining.md -->\n\n")
		out.Write(expDoc)
		return 0
	default:
		fmt.Fprintf(errs, "reel skill: unknown topic %q\n%s\n", args[0], skillUsage)
		return 2
	}
}

func printJSON(v any) {
	writeJSON(os.Stdout, v)
}

func writeJSON(out io.Writer, v any) {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

func still(args []string) int {
	fs := flag.NewFlagSet("still", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	backend := fs.String("backend", "cpu", "3D backend: cpu or metal")
	scale := fs.Float64("scale", 1, "output resolution multiplier, e.g. 0.25 for a draft or 2 for double size")
	scene := fs.String("scene", "", "render only this scene")
	at := fs.Float64("at", -1, "render the frame at this many seconds into the video instead")
	out := fs.String("o", ".", "output directory, or a .png file with --scene")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: reel still [--backend cpu|metal] [--at SEC | --scene NAME] [--scale FACTOR] [-o PATH] FILE|-")
		return 2
	}
	file := fs.Arg(0)
	src, dir, label, err := readScript(file, os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "reel:", err)
		return 2
	}
	cv, err := canvas.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "reel:", err)
		return 1
	}
	if err := cv.SetBackend(*backend); err != nil {
		fmt.Fprintln(os.Stderr, "reel:", err)
		return 1
	}
	defer cv.Close()
	defaultStem := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	if file == "-" {
		defaultStem = "stdin"
	}
	sa := app.Stills{Scale: scale, Raster: cv, Measure: cv, Dir: dir, Voice: offlineVoice}
	if *at >= 0 {
		img, rep, err := sa.RenderAt(string(src), *at)
		if err != nil {
			if !rep.OK {
				fmt.Fprint(os.Stderr, rep.FormatText(label))
			}
			fmt.Fprintln(os.Stderr, "reel:", err)
			return 1
		}
		path := *out
		if !strings.HasSuffix(strings.ToLower(path), ".png") {
			os.MkdirAll(path, 0o755)
			path = filepath.Join(path, fmt.Sprintf("%s-at-%.2fs.png", defaultStem, *at))
		}
		f, err := os.Create(path)
		if err == nil {
			err = png.Encode(f, img)
			f.Close()
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "reel:", err)
			return 1
		}
		fmt.Println(path)
		return 0
	}
	stills, rep, err := sa.Render(string(src), *scene)
	if err != nil {
		if !rep.OK {
			fmt.Fprint(os.Stderr, rep.FormatText(label))
		}
		fmt.Fprintln(os.Stderr, "reel:", err)
		return 1
	}
	stem := defaultStem
	outDir := *out
	asFile := strings.HasSuffix(strings.ToLower(*out), ".png")
	if asFile {
		// -o a.png writes a.png for one scene, or a-1-intro.png and so on beside it
		outDir = filepath.Dir(*out)
		stem = strings.TrimSuffix(filepath.Base(*out), filepath.Ext(*out))
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "reel:", err)
		return 1
	}
	for _, st := range stills {
		path := filepath.Join(outDir, fmt.Sprintf("%s-%d-%s.png", stem, st.Index, st.Scene))
		if asFile && len(stills) == 1 {
			path = *out
		}
		f, err := os.Create(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "reel:", err)
			return 1
		}
		if err := png.Encode(f, st.Image); err != nil {
			f.Close()
			fmt.Fprintln(os.Stderr, "reel:", err)
			return 1
		}
		f.Close()
		fmt.Println(path)
	}
	return 0
}

type renderFlags struct {
	file    string
	out     string
	scale   float64
	crf     float64
	preset  string
	mute    bool
	draft   bool
	backend string
	cache   bool
}

func parseRenderFlags(args []string, errs io.Writer) (renderFlags, int) {
	fs := flag.NewFlagSet("render", flag.ContinueOnError)
	fs.SetOutput(errs)
	backend := fs.String("backend", "cpu", "3D backend: cpu, metal or metal-video")
	cache := fs.Bool("cache", true, "reuse compiled scene packets for metal-video")
	scale := fs.Float64("scale", 1, "output resolution multiplier, e.g. 0.25 for a draft or 2 for double size")
	out := fs.String("o", "", "output file (default: the script name with .mp4, or out.mp4 for stdin)")
	crf := fs.Float64("crf", 18, "quality: lower is better and larger, 14 to 28 is useful")
	preset := fs.String("preset", "veryfast", "x264 speed preset: ultrafast to slow")
	mute := fs.Bool("mute", false, "skip narration and local sounds")
	draft := fs.Bool("draft", false, "fast preview render (defaults to scale=0.5, preset=ultrafast, crf=28)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return renderFlags{}, -1
		}
		return renderFlags{}, 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(errs, "usage: reel render [--draft] [--backend cpu|metal|metal-video] [--scale FACTOR] [-o OUT.mp4] [--crf N] [--preset NAME] [--mute] FILE|-")
		return renderFlags{}, 2
	}
	seen := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { seen[f.Name] = true })
	if *draft {
		if !seen["scale"] {
			*scale = 0.5
		}
		if !seen["preset"] {
			*preset = "ultrafast"
		}
		if !seen["crf"] {
			*crf = 28
		}
	}
	file := fs.Arg(0)
	outPath := *out
	if outPath == "" {
		if file == "-" {
			outPath = "out.mp4"
		} else {
			outPath = strings.TrimSuffix(file, filepath.Ext(file)) + ".mp4"
		}
	}
	if *backend == "metal-video" {
		for _, name := range []string{"preset", "crf", "scale", "draft"} {
			if seen[name] {
				fmt.Fprintf(errs, "reel: --%s is unavailable for metal-video\n", name)
				return renderFlags{}, 2
			}
		}
	}
	return renderFlags{
		backend: *backend, cache: *cache,
		file:   file,
		out:    outPath,
		scale:  *scale,
		crf:    *crf,
		preset: *preset,
		mute:   *mute,
		draft:  *draft,
	}, 0
}

func renderCmd(args []string) int {
	opts, code := parseRenderFlags(args, os.Stderr)
	if code == -1 {
		return 0
	}
	if code != 0 {
		return code
	}
	src, dir, label, err := readScript(opts.file, os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "reel:", err)
		return 2
	}
	if opts.file == "-" {
		loadDotEnv(dotEnvPaths(".")...)
	} else {
		loadDotEnv(dotEnvPaths(opts.file)...)
	}
	if opts.backend == "metal-video" {
		if err := renderMovie(src, opts.file, opts.out, opts.cache); err != nil {
			fmt.Fprintln(os.Stderr, "reel:", err)
			return 1
		}
		return 0
	}
	cv, err := canvas.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "reel:", err)
		return 1
	}
	if err := cv.SetBackend(opts.backend); err != nil {
		fmt.Fprintln(os.Stderr, "reel:", err)
		return 1
	}
	defer cv.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	f, err := os.CreateTemp(filepath.Dir(opts.out), "."+filepath.Base(opts.out)+"-*.partial")
	if err != nil {
		fmt.Fprintln(os.Stderr, "reel:", err)
		return 1
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	scale := opts.scale
	vs := app.Videos{
		Scale:  &scale,
		Raster: cv, Measure: cv, CRF: opts.crf, Preset: opts.preset, Dir: dir,
		NewEncoder:  func(w io.Writer, o encode.Options) (encode.Encoder, error) { return x264.New(w, o) },
		Mute:        opts.mute,
		EncodeAudio: aac.Encode,
		Log:         func(m string) { fmt.Fprintln(os.Stderr, m) },
		NewVoice:    narrationVoice,
	}
	last := -1
	stats, rep, err := vs.RenderContext(ctx, string(src), f, func(done, total int) {
		if pct := done * 100 / total; pct/10 != last/10 && isTerminal() {
			last = pct
			fmt.Fprintf(os.Stderr, "\rrendering %3d%%", pct)
		}
	})
	if isTerminal() {
		fmt.Fprint(os.Stderr, "\r")
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		if !rep.OK {
			fmt.Fprint(os.Stderr, rep.FormatText(label))
		}
		fmt.Fprintln(os.Stderr, "reel:", err)
		return 1
	}
	if err := os.Rename(tmp, opts.out); err != nil {
		fmt.Fprintln(os.Stderr, "reel:", err)
		return 1
	}
	spoken := ""
	if stats.Spoken > 0 {
		spoken = fmt.Sprintf(", %d narrated lines", stats.Spoken)
	}
	fmt.Printf("%s: %d frames, %.1fs of video%s in %.2fs (%.1fx real time)\n",
		opts.out, stats.Frames, stats.Duration.Seconds(), spoken, stats.Took.Seconds(), stats.Duration.Seconds()/stats.Took.Seconds())
	return 0
}

func narrationVoice(spec *c.VoiceSpec) (voice.Voice, error) {
	switch spec.Engine {
	case "elevenlabs":
		el, err := elevenlabs.New(spec.ID, spec.Model, spec.Tune)
		if err != nil {
			return nil, err
		}
		return voice.Cached{Voice: el, Dir: voice.CacheDir()}, nil
	case "phonon":
		return localVoice(spec), nil
	case "silent":
		return voice.Silent{}, nil
	}
	return nil, fmt.Errorf("unknown voice engine %q", spec.Engine)
}

func isTerminal() bool {
	fi, err := os.Stderr.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func themeCmd(args []string) int {
	if len(args) < 2 || args[0] != "export" || len(args) > 3 {
		fmt.Fprintln(os.Stderr, "usage: reel theme export NAME [DIR]")
		return 2
	}
	name := args[1]
	src, ok := theme.Builtin(name)
	if !ok {
		fmt.Fprintf(os.Stderr, "reel: no built-in theme %q; built-in: %s\n", name, strings.Join(theme.Names(), ", "))
		return 1
	}
	dir := filepath.Join("themes", name)
	if len(args) == 3 {
		dir = args[2]
	}
	path := filepath.Join(dir, "theme.reel")
	if _, err := os.Stat(path); err == nil {
		fmt.Fprintf(os.Stderr, "reel: %s already exists; remove it or pick another folder\n", path)
		return 1
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "reel:", err)
		return 1
	}
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "reel:", err)
		return 1
	}
	fmt.Printf("%s\nuse it with `theme %s` in a script's video block\n", path, filepath.ToSlash(dir))
	return 0
}

// dotEnvPaths lists .env files in the script's folder and its parents, then
// the current folder and its parents, nearest first.
func dotEnvPaths(file string) []string {
	var out []string
	seen := map[string]bool{}
	for _, start := range []string{filepath.Dir(file), "."} {
		dir, err := filepath.Abs(start)
		if err != nil {
			continue
		}
		for {
			p := filepath.Join(dir, ".env")
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return out
}

// loadDotEnv reads KEY=VALUE lines from the first files that exist and sets
// variables that are not already set, so API keys can live in a local,
// git-ignored .env file instead of the shell.
func loadDotEnv(paths ...string) {
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			k, v, ok := strings.Cut(strings.TrimPrefix(line, "export "), "=")
			if !ok {
				continue
			}
			k, v = strings.TrimSpace(k), strings.Trim(strings.TrimSpace(v), `"'`)
			if _, set := os.LookupEnv(k); !set {
				os.Setenv(k, v)
			}
		}
	}
}

// offlineVoice answers narration from the cache only, never the network, so
// check and still can use the lengths a previous render spoke.
func offlineVoice(spec *c.VoiceSpec) voice.Voice {
	switch spec.Engine {
	case "elevenlabs":
		return voice.Cached{Voice: voice.Offline{K: elevenlabs.KeyFor(spec.ID, spec.Model, spec.Tune)}, Dir: voice.CacheDir()}
	case "phonon":
		return voice.Cached{Voice: voice.Offline{K: phonon.KeyFor(spec.Model, spec.ID, spec.Tune)}, Dir: voice.CacheDir()}
	case "silent":
		return voice.Silent{}
	}
	return nil
}

// localVoice loads the Phonon model, fetching the pinned checkpoint and the
// voice into the cache first unless model= names a folder of its own. The
// model loads only when a line is not in the voice cache.
func localVoice(spec *c.VoiceSpec) voice.Cached {
	key := phonon.KeyFor(spec.Model, spec.ID, spec.Tune)
	return voice.Cached{Voice: &lazyPhonon{spec: spec, key: key}, Dir: voice.CacheDir()}
}

// lazyPhonon loads the model on the first line that needs speaking.
type lazyPhonon struct {
	spec *c.VoiceSpec
	key  string
	once sync.Once
	v    *phonon.Voice
	err  error
}

func (l *lazyPhonon) Key() string { return l.key }

func (l *lazyPhonon) Speak(ctx context.Context, text string) (voice.Spoken, error) {
	if !phonon.Available {
		return voice.Spoken{}, phonon.ErrNotBuilt
	}
	l.once.Do(func() {
		dir, name := l.spec.Model, l.spec.ID
		if dir == "" {
			dir = phonon.DefaultDir()
			f := phonon.Fetcher{Log: func(m string) { fmt.Fprintln(os.Stderr, m) }}
			if name, l.err = f.Ensure(ctx, dir, name); l.err != nil {
				return
			}
		}
		if name == "" {
			name = "default"
		}
		l.v, l.err = phonon.New(dir, name, l.spec.Tune, l.key)
	})
	if l.err != nil {
		return voice.Spoken{}, l.err
	}
	return l.v.Speak(ctx, text)
}
