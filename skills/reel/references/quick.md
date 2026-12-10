# reel quick reference

Compact lookup for authoring, checking, inspecting, and rendering `.reel` scripts. Full docs: `reel skill 2d` | `3d` | `audio` | `web` | `craft` | `all`.

## Minimal script structure

```reel
# Optional top-of-file imports & file-local variables (before `video`)
import { partA, partB as alias } from "./parts/sub.reel"
let accent = #2362B8

# One-line or block video header; size=landscape|portrait|square (or WxH)
video "Title" theme=hairline size=landscape fps=30 voice=phonon

tokens                        # optional token overrides
  line-2 #D4D7DE
style                         # optional rules (`style portrait` for phone overrides)
  .hot  state=focus

scene intro "Short ==heading=="   # sticky scene heading + optional duration (`4s`)
  row gap=96 align=center
    box #client "Client" w=120 h=64 r=12
    service #api "API"
    db #db "DB"
  #client -> #api -> #db          # chained connectors
  say "Spoken line timed to this scene."
    focus #client                 # indented children run during the line
    on "scene" focus #api only    # sync to spoken phrase; `only` dims siblings
  send #client to=#api "GET /orders" reply="{good:200}"
    on arrive pulse #api          # hook on arrival or reply
    on reply rest                 # bare `rest` restores all elements

scene next
  clear keep=#api                 # omit `clear` to carry prior 2D layout & 3D world
  say "Second beat" speak="Now look at the database."
```

**Grammar:** `kind #id .class "text" key=value`; spaces only (no tabs); `# ` comments. Markup: `==emphasis==`, `{good:…}`, `{bad:…}`, `{warn:…}`, `{info:…}`.
**Macros & loops:** `define name param=default` (`{param}`, `{text}`, `repeat N` with `{i}`, one `slot`); `sequence name a b key=val`; `repeat N` also works directly inside scenes for elements and steps.

## Core verbs

| Verb | Signature & behaviour |
| --- | --- |
| `say` | `say ["Heading"] [speak="…"]` — top heading (inherits sticky `scene name "Heading"`) + TTS + captions; indented children run during line (`on "words" <step>`) |
| `show` / `leave` | `show SEL [from=#src]`, `leave SEL [to=#dst]` — reveal/exit element (`flow=live` siblings glide) |
| `focus` / `rest` | `focus SEL [only]` (`only` dims others), `rest [SEL]` (bare `rest` restores all) |
| `pulse` / `shake` | `pulse SEL`, `shake SEL` — brief halo-scale pop or horizontal error shake |
| `set` | `set SEL "val"\|+N\|-N [tone=] [outline=]` — cross-fades text, rolls `metric` counters smoothly, eases `chart` bars (`ROW=240`) or `plot` params (`a=1`) |
| `send` / `ping` | `send SEL [to=#dst] ["req"] [reply="200"\|drop] [carry=#el] [spend=#rl]` (indented `on arrive`/`on reply <step>`); `ping SEL [to=#dst]` |
| `zoom` / `camera` | `zoom [SEL \| reset \| #plot x=a..b y=c..d]` — unified viewport zoom or plot axis rescale; `camera zoom\|pan SEL \| reset` |
| `play` / `mark` | `play SEL [to=N\|t=V]` (timelines, sequences, git, plots, timers); `mark SEL lines=\|cells=\|row=\|span=` |
| `move` / `isolate` | `move SEL [to=#dst \| first \| last]`; `isolate SEL [aside=#a] [backdrop=dim\|hide]` … `return [SEL]` |
| `clear` / `wait` / `hold` | `clear [keep=SEL]` (scene start); `wait DUR` (pause); `hold DUR` (extend end) |

**Other verbs:** `dim`, `active`, `select`, `trace`, `fail`, `recover`, `type`, `walk`, `ptr`, `swap`, `sort`, `note`.
**Timing & easing:** `with STEP` or indented `with` block (parallel), `on="words"`, `at=2s`/`at=+0.5s`, `for=1.5s`, `ease=linear|in|out|in-out|spring`.
**Enter/exit modes:** `draw`, `fade`, `rise`, `pop`, `slide-left`, `slide-right`, `slide-up`, `slide-down`, `type`, `none`.

## Common elements & components

- **Primitives:** `box`, `card "wraps" title="hdr" w=260`, `circle r=`, `decision`, `store`, `stack`, `title`, `p`, `label color= font= size=`, `metric "1024" label="kept" note="src"` (rolls numbers on `set`), `image file= w= h= r= opacity=`, `status "Closed" tone=good`, `meter "3" max=6 kind=slots|bar|dots r=4 unit="tokens"`, `badge "leader"`, `timer "TTL" idle=hide`, `arrow "lbl" dir=right|left|down|up len=40`.
- **Layouts:** `row`, `col`, `grid cols=N`, `aside layout=left|center|right`, `layer`, `place` (`x=` `y=`). Key props: `gap=`, `align=`, `justify=`, `pad=`, `w=`, `h=`, `flow=live`, `sides=all|top,bottom,left,right` + `r=12`, `anchor=true`.
- **Connectors:** `#a -> #b "lbl" [lanes=1|2]`, `-|`, `~>`, `..>`, `<->`, `--`. Chains (`#a -> #b -> #c`) and fan-outs (`#lb -> .server`).
- **Data & code blocks:**
  - `table` (`flow=live` default): `row` children OR compact pipe rows (`Name | Role`, `#rowID Val | #cellID Val`).
  - `code LANG [file=PATH lines=10..24 focus=12..15 context=3]` and `diff [file=PR.diff path=FILE hunk=1 focus=+12..+14]`.
  - `terminal` (`$ ` commands, animate via `type`); `array 1 3 4 ptr="lo=0 hi=2"`; `math "TeX"`.
  - `chart bar [horizontal]|line [unit=ms focus=ROW threshold="900 Cap" cross="At {x}"]` (indented CSV).
  - `timeline unit=ms|none`; `git`; `mermaid [reveal=steps]`; `plot x=0..4pi y=-1..1 [square=true a=0]`.
- **Theme packs (`hairline` dark default, `paper` light) & components:**
  - Systems & layout: `service "API" status="healthy" tone=good`, `panel title="Before" tone=none|bad|good w=340`, `compare gap=64`, `steps gap=14`, `breaker "Closed" limit=3`, `limiter tokens=6`, `cache size=3 count=0` + `entry "k" value="v"`, `balancer`.
  - Infra & collections: `laptop`, `phone`, `server units=3`, `process note=""`, `db`, `list` + `node`, `queue` + `cell`, `lifo` + `block`, `bucket` + `node`, `tree kind=binary` + `circle`.
- **3D (`world`):** carries across scenes unless `clear` or a new `world` replaces it. Primitives + `loft`, `lathe`, `mesh`, `tube` (`point x y z`), `arrow3d` (`from=` `to=`), `part`/`use` + `pose` (`at=` `rotate=` `scale=` `color=` `ease=` `hop=` `hidden=`, inheriting omitted fields) + `visible=A..B`, animated `camera` `key`s, and `cut` (`cut x=`, `cut from= to= for=`, or `cut` with `key`s). Run `reel skill 3d`.
- **Selectors:** `kind`, `#id`, `.class`, `#id/part`, `a b`, `a > b`, `[state=dim]`, `:first`, `:last`, `:nth(2)`, `:not(…)`, `a, b`.

## Pacing rules (5 essentials)

1. **≤8 word headings:** Set once on `scene name "Short ==heading=="` (or per `say`); put full spoken sentences in `say "…"` / `speak="…"`.
2. **≤45 spoken words/scene:** One idea per scene. Split scenes when `reel check` warns instead of speeding up.
3. **Sync motion to speech:** Put the first `say` early and indent `on "words" <step>` under it; group simultaneous beats in a `with` block.
4. **Continuity & density:** Carry one concrete example end-to-end; omit `clear` (or `clear keep=#id`) when evolving a diagram; keep ≤7 labelled elements visible at once.
5. **Colour for outcomes, real facts only:** Use `tone=bad|good|warn|info` only for outcomes; never invent metrics or outputs (`unit=none` for qualitative timelines).

## CLI commands

```sh
reel check --layout [--timeline|--json|--explain "#id"] video.reel  # pass - for stdin
reel inspect --at 1 --bounds video.reel
reel inspect --at 4 --focus porthole --crop square --overlaps video.reel
reel inspect --summary --crop square --sheet worst.png video.reel
reel still -o stills video.reel                                     # PNG per scene (- for stdin)
reel still --at 1.5 --scale 0.25 -o draft.png video.reel            # fast frame preview
reel render --draft -o draft.mp4 video.reel                         # fast low-res MP4 preview
reel render -o video.mp4 video.reel                                 # full MP4 (- for stdin -> out.mp4)
reel skill [2d|3d|audio|web|craft|all|install [DIR]]
reel themes && reel theme export paper ./themes/paper
```
