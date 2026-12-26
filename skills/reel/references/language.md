# reel language reference

## Shape of a script

```text
# One-line header (all properties optional) or indented block:
video "PR 482 · one refresh per key" theme=paper size=landscape fps=30 voice=phonon

# Equivalent indented form:
video "PR 482 · one refresh per key"
  size 1920x1080  fps 30          # or size portrait | landscape | square
  theme hairline                  # hairline (dark default), paper (light), or ./themes/brand
  voice phonon                    # local TTS (Micah unless named); or: voice elevenlabs VOICE_ID

tokens                            # optional: override theme tokens
  line-2 #D4D7DE

style                             # optional: selector then key=value
  .hot  state=focus

define queue items=3 label=""     # optional: your own component
  col gap=8
    repeat items
      box #slot w=120 h=32
    label #label "{label}"

sequence request from to text="GET"   # optional: reusable steps
  {from} -> {to} "{text}"
  send {from}
  focus {to}

scene problem "One refresh per ==key=="   # sticky scene heading + optional length (`4s`)
  ...elements and steps...
```

Every line is `kind #id .class "text" key=value`. Indented lines belong to
the line above. `# ` starts a comment. In quoted text, `\"` is a quote and
`\n` a new line; on `math` lines backslashes are left for TeX.

`size` accepts `WxH` or the shorthands `landscape` (`1920x1080`), `portrait`
(`1080x1920`), and `square` (`1080x1080`), both inline (`size=portrait`) and
indented (`size portrait`).

A `scene` line can carry a sticky heading (`scene intro "How Caching Works" 4s`
or `scene intro 4s "How Caching Works"`). While active, bare `say "spoken line"`
uses the scene heading on screen and speaks the quoted line, while
`say "Other" speak="…"` overrides it for that beat.

`repeat N` works both inside `define` and directly inside scenes (around
elements or steps), binding `{i}` to `1..N`.

## Import components from another file

Begin each file with its imports, before `video`, `part` or any other declaration. Comments and blank lines can appear among the imports. A module exposes its top-level 3D `part` and `clip`, 2D `define` and `sequence` declarations. Each path is relative to the importing file. A component can use its file's own helpers and imports, and its asset paths are relative to its file. Keep the video and scenes in the entry script.

```text
import porthole from "./parts/porthole.reel"
import { observation-dome, searchlight as lamp } from "./parts/bow.reel"
```

Instantiate a 3D component with `use lamp` inside a world or part. A 2D component or sequence is called by its imported name.

## Reuse values in one file

Declare a file variable with `let name = value` after the imports. Use a single token for a number or color, or quotes for a string containing spaces. Refer to the value with `${name}` in arguments and property values. Values are local to their declaring file, and a part reads its own props with `{name}`. Here the scene passes two file variables to one instance of the imported sub.

```text
import nereid from "./submersible/nereid.reel"

let surveyTeal = #277A87
let portBolts = 6

video "Survey sub"
scene dive 5s
  world style=clay
    camera eye=4,2,5 target=0,1.4,0
    use nereid hullColor=${surveyTeal} boltCount=${portBolts}
```

Use literal names and paths in imports. Variable references can point to another `let` in the same file, including one declared later. Code blocks and geometry fences retain their literal text.

## Elements

| Kind | Notes |
| --- | --- |
| `box`, `card`, `circle`, `decision`, `store`, `stack` | shapes; text inside with `"…"`. A `card` wraps its text (about 250 wide, or `w=`) and takes `title="file.rs"` for a header above a rule |
| `title`, `p`, `label` | text; `title "a ==b=="` brightens b |
| `metric "1024" label="records kept" note="GRANT_LOG_RETAINED, share_grants.rs"` | a big number with a caption and where it comes from; `focus` underlines it; `set #m "$2,000"` or `set #m +250` rolls numeric counters smoothly in place without a fade dip |
| `image file="shot.png" w=640 h=360 r=8 opacity=0.9` | embeds a PNG or JPEG relative to the script; preserves aspect ratio if only `w=` or `h=` is given |
| `row`, `col`, `grid cols=N`, `layer`, `place` | layout: `gap`, `align`, `justify`, `pad`, `w`, `h`, `x`, `y`; `flow=live` gives room only to children on screen, so `show`/`leave` inside it make the rest glide; `sides=left,right,bottom` (or `all`) draws those edges, e.g. an open bin |
| `table` | `flow=live` default. Either write explicit `row` children (`label` for header, `p` for cells) or use compact pipe syntax: first indented line is the header (`Name \| Role \| Status`), following lines are data rows with optional leading `#rowID` and per-cell `#cellID` (`#ada Ada Lovelace \| Admin \| #s Active`). `show`/`leave` a row slides it with a soft highlight, `set` updates a cell in place, `focus` highlights a row |
| `tree kind=binary` | each child is a node (`circle "50"`), a node's children its children; nodes never move when one is shown later, so `show #n90` grows the tree in place. In a binary tree a lone child goes left unless it has `side=right`. Lines from parent to child draw in with each node |
| `meter "2" max=5` | load or fill as slots (`kind=bar` for a bar, `kind=dots r=5` for round tokens that grow back as they refill, `unit="tokens"` for a count under it); `set #m "4"` or `set #m +1` / `-1` fills or empties it smoothly |
| `badge "leader"` | a small tag pinned to the top right of the element it is written inside |
| `timer "TTL"` | a ring that empties while `play #t for=5s` runs, full again at each play; `idle=hide` shows it only while it runs |
| `status "Closed" tone=good` | a toned dot and a label; `set #s "Open" tone=bad` changes both smoothly, `play #s for=4s` shows a small countdown ring beside the label |
| `aside #why layout=left` | a column shown only during an `isolate` step that names it; `layout=left` puts the isolated element left and the aside right, `center` puts the aside below, `right` mirrors left |
| `laptop`, `phone`, `server`, `process`, `db` | theme components; parts like `#api/unit1`, `#api/procs` |
| `service "API" status="healthy" tone=good`, `panel title="Before" tone=none w=340`, `compare gap=64`, `steps gap=14` | built-in layout & service components (`hairline` & `paper`): `service` shows a framed service with an embedded status light (`#svc/name`, `#svc/status`); `panel` wraps any children in a titled framed box; `compare` puts two `panel`s side-by-side; `steps` is a live vertical reveal list |
| `breaker "Closed"`, `limiter tokens=6`, `cache count=3`, `entry "user:3" value="Ada"` | system components: a breaker with its state above and failure dots (`#cb/fails`) below; a limiter with token dots (`#rl/tokens`) and a count; a cache list holding `entry` rows, newest first, with `#c/count`. Connectors meet their framed part (`anchor=true`); `sides=all r=12` draws such a rounded frame on any row or col |
| `list`, `node`, `queue`, `cell`, `lifo`, `block`, `bucket`, `balancer` | collections: put items inside (`node "3"`, `cell "A"`, servers in a `balancer`); `show` adds an item where it is written, `leave` removes it, the rest glide. `lifo` is a stack: an open bin that fills from the bottom, holding `block "x"`s, top item first. Show a hash map as a `table` (key, bucket, value), or as `bucket "0"` rows holding `node`s for its chains |
| `arrow "label" dir=right len=40` | a short arrow on its own, `dir=left|down|up` |
| `a -> b "label"` | connector; also `-|`, `~>`, `..>` (dashed), `<->`, `--`. Supports chains (`#a -> #b -> #c`, mixing operators like `#a -> #b ..> #c .hot`) and multi-target fan-out (`#lb -> .server`) |
| `code LANG` | indented lines or `file=PATH lines=11..15`; `focus=3..4` |
| `diff` | indented `git diff` or `file=PR.diff path=FILE hunk=N`; `focus=+12..+14` (new) or `-12` (old) |

Line numbers in `focus=` and `mark lines=` are the file's own numbers, the ones
`reel still` shows in the gutter. A long block is folded to the lines around
its focus and every line a `mark` in the scene names (`context=3` lines either
side by default), so it stays readable; folded runs show as "N lines".
`reel check` warns when a focus names lines the block does not show.

| Kind | Notes |
| --- | --- |
| `terminal` | indented lines; `$ ` starts a command |
| `array 1 3 4` | `ptr="lo=0 hi=2"` (0-based) |
| `chart bar` / `chart line` | indented CSV: header row, then `label, v1, v2`. `chart bar horizontal` runs bars left to right with labels on the left. `unit=ms` follows each value label; bars are grey, `focus=ROW` draws one row in the accent. A line chart draws in left to right with a dot at each line's tip; `threshold="900 Capacity 900 rps"` draws a dashed line, and a ring marks where a line first crosses it, labelled by `cross="Over capacity at {x} min"` (`{x}` is the place on the x axis). Quoted text is a caption on the right |
| `timeline unit=ms` | indented lanes: `label | 0-18 wait | *18-22 done` (`*` = bright). With a `play` step the outlines draw first and each span fills in as the playhead, which shows the time, passes |
| `mermaid` | indented `flowchart LR`/`TD` (nodes become parts `#flow/ID`) or `sequenceDiagram` with `participant … as …`, `->>`, `-->>` (reply), `-x`, `Note over A: …`, `alt`/`else`/`opt`/`loop`/`par` … `end`, `autonumber` |
| `math "TeX"` | formula |
| `plot x=0..4pi y=-1..1` | curves from expressions, one per indented line: `y = sin(x) * exp(-x/4)`, `curve x=sin(3t) y=sin(2t) t=0..2pi`, `polar r = 1 + cos(theta)` (`theta=0..2pi` by default), or a complex expression of a parameter drawn as (Re, Im), `zeta(1/2 + i*t) t=0..30`; `point (1, 0.8) "peak"` is a labelled dot. Ranges take `pi`, `e` and fractions (`-1/2..4pi`); `square=true` gives both axes the same unit; other `name=value` pairs on the line are parameters (`a=0`) curves can use. Expressions: `+ - * / ^`, implicit products (`2x`, `3t`, `2pi`), `sin cos tan asin acos atan exp log ln sqrt abs floor min max re im arg conj gamma zeta`, constants `pi e i`, all in complex numbers. `marks=zeros` rings the origin (or, for `y =`, the x axis) each time the trace passes it. Curves break at asymptotes and stay inside the axes |
| `git` | indented commands, one per line: `commit a1`, `branch feature` (or `switch -c feature`), `checkout main`, `merge feature` (`merge feature ff` fast-forwards), `rebase main`; Mermaid `gitGraph` lines work too. Each branch gets its own lane and colour; `play #g` runs the commands one by one, `play #g to=4` up to the fourth |

Elements stay on screen into the next scene unless the scene starts with
`clear` (or `clear keep=#id`). Ids must be unique within what is on screen.

`reel ref` lists every kind with the properties it takes.

## Steps

Steps run one after another after the scene's elements have entered.

| Step | Does |
| --- | --- |
| `focus SEL [only]`, `dim`, `active`, `select`, `trace`, `rest [SEL]` | change state; `focus #x only` focuses `#x` while dimming other visible elements; bare `rest` restores every element to `rest` |
| `pulse SEL` / `shake SEL` | attention steps: `pulse` briefly scales an element with an expanding halo ring; `shake` gives a damped horizontal error shake |
| `leave SELECTOR` | play its exit |
| `show SELECTOR` | draw it in now instead of when the scene opens; with `on="words"`, as it is named |
| `say ["heading"] [speak="…"]` | top heading (or sticky scene heading) + TTS + subtitles. Steps indented under `say` run concurrently during the line; write `on "phrase" <step>` to sync a child step to spoken words |
| `zoom [SEL \| reset \| #plot x=.. y=..]`, `camera zoom SEL`, `camera reset` | unified viewport zoom (`zoom #a`, `zoom reset`, or bare `zoom`) and plot axis zoom (`zoom #p x=.. y=..`, `zoom #p` resets plot axes) |
| `send SELECTOR` | dot along the connector starting there; `send #lb to=#s2` picks the one ending at `#s2`. Add `reply` for a dot that comes back after a moment, or `drop` for one that turns red and falls where it arrives. `send #a "req 1" reply="{good:200}"` sends a card that turns into the reply at the far end; a connector a reply travels draws two lanes, requests above and replies below (`lanes=1|2` on the connector to choose). `send #a to=#db …` passes through every element between; `spend=#rl` takes a token from a meter or limiter. Indent `on arrive <step>` and `on reply <step>` under `send` to trigger reactions right as the request lands or returns |
| `ping #lb to=#s2` | a health check: a small dot that turns green as it arrives, or red if the target is down |
| `fail SELECTOR` / `recover SELECTOR` | put an element in the down state (red tint, red text; connectors to it turn red and dashed) and back; colours change smoothly |
| `isolate SELECTOR aside=#why backdrop=dim` | lift one element out of the scene: it grows and moves to the spotlight while the rest dims (`backdrop=hide` hides it); a dashed outline marks where it was, and the aside comes in beside it. Steps that follow can show things in the aside. A plot instead moves its own box into the spotlight and takes the room there, keeping its text size and view |
| `return SELECTOR` | end the isolation: the aside leaves (each part with its own `exit=`; `keep=true` parts stay; `order=together` or `order=cut`), and the element glides back |
| `move SELECTOR to=#y` | any element travels to `#y`'s place and stays; `move #x to=#z` continues from there, `move #x` goes home. `move #e first` (or `last`) moves a child to the front of its list among those on screen; the rest glide |
| `send … carry=#req` | any element rides the connector instead of the dot (and comes back with `reply`); give it `travel=true` so it takes no room and is seen only while it rides |
| `show SELECTOR from=#src` | the element flies out of `#src` as it appears (a value copied out of a tree into a list); it flies back on `return`. `leave #x to=#y` flies to `#y` as it goes |
| `set SELECTOR "text" \| +N \| -N` | change an element's text in place (a counter, a value), cross-fading; relative deltas (`set #m +1`, `set #m -1`, `set #k "+250"`) add/subtract numerically; `metric` counters roll smoothly in place. `tone=` and `outline=` change colours smoothly (`set #cb "Open" tone=bad`, `set #b outline=good`); on a component a tone goes to the parts toned like its first toned part; a table cell cross-fades in place without moving its column |
| `set #chart ROW=240` | ease a chart row's bar (or point) to a new value while its label counts with steady digits; the row takes the accent. `ROW=1,2` sets every series |
| `sort #chart` / `sort #chart asc` | slide a chart's bars into order by their last series, largest first unless `asc` |
| `type SELECTOR` | type out a terminal, code or text block |
| `mark SELECTOR lines=…` / `cells=…` | move a code or array focus; `lines=+12..+14,+20` takes several ranges |
| `mark #chart row=ROW` / `mark #tl span=NAME note="…"` | move a chart's accent to one row; single out a timeline span (by its label or its lane's): the rest dims, the span turns amber with its length beside it, and a readout line (`note=`, or its length against the whole) appears under the axis |
| `ptr #a lo=2` / `swap #a 0 3` | move pointers, swap cells |
| `play #p` / `play #p to=t=14.13` | trace a plot's curves with a dot at the tip (4 s for the whole trace, or the rest of a line being said); `to=` names a curve's parameter (`to=x=2`) and stops there, and the next `play #p` carries on |
| `set #p a=1 for=2.5s` | ease a plot parameter; the curves morph and a readout `a = 0.62` counts at the top right |
| `note #p (0,0) "first zero"` | an amber ring and label pinned to a place on a plot (`at=(0,0)` works too), clear of the tick numbers on a backing |
| `walk #flow A B C` | light diagram nodes in order; on a `mermaid #flow reveal=steps`, bring them in one by one as well |
| `play #tl` | sweep a timeline playhead, or reveal a sequence diagram's rows; after a `say`, it unfolds over the rest of that line. `play #seq to=2 on="…"` reveals up to the second row, so each message appears as it is told |
| `wait 1s`, `hold 2s` | pause; extend the end |

Timing & blocks: indent steps under `say` or `send`, or group simultaneous steps in a `with` block:

```reel
scene flow "Two ==checks=="
  say "First the cache, then the database answers."
    on "cache" focus #cache only
    on "database" focus #db only
  with
    focus #db
    pulse #db
  send #client to=#db "GET" reply="{good:200}"
    on arrive pulse #db
    on reply rest
```

The words come from the voice's own timings, or are estimated from their
place in the line when there is no voice. `reel check` reports a phrase the
line never says. Inline `with <step>` also runs alongside the previous step;
`at=2s` or `at=+0.5s` sets its start, `for=1.5s` its length,
`ease=linear|in|out|in-out|spring` its easing curve, and `scene name 6s` the
scene's length. Otherwise everything is automatic.

### Sound effects and ambience

Put a PCM WAV file beside the script and add `sound "click.wav"` to play it
once at scene start. A sound never advances the visual clock. Place it at a
scene time (`at=350ms`), follow an earlier named moment, or attach it to
`on arrive` under a send. Imported sequences resolve paths relative to their
own file. Keep files inside the entry script's project directory.

```reel
scene route 3s
  box #client "Client"
  box #api "API"
  #client -> #api
  sound "room.wav" loop=true gain=0.15 fade-in=100ms fade-out=200ms
  send #client mark-end=arrival
  sound "click.wav" at=@arrival gain=0.7
```

Gain is linear from 0 to 4 (default 1). Clips stop at the cut unless
`across=true` lets them continue into later scenes. Use `loop=true` to
repeat and `for=2s` to cap playback. The end of the video always wins.
A zero duration for a sound in `check --timeline` means no explicit cap.
See [audio](audio.md) for export limits.

### Named moments

Name a step boundary when another action should follow it through edits. See `examples/arrival.reel`.

```reel
  send #web to=#api mark-start=departure mark-end=arrival
  pulse #api at=@arrival
  focus #api at=@arrival+100ms
```

For a spoken cue, put `on "ready" pulse #api mark-start=signal` under a
`say` containing “ready”. This names the aligned action, including any
highlight lead. A send with a reply ends after the return trip. To mark
the outbound arrival, put `on arrive pulse #api mark-start=arrival` under it.

Define each name once per scene before referring to it. Start with a letter
or underscore and continue with ASCII letters, digits or underscores. Pass
distinct names into repeated sequence calls. Ties follow expanded script
order. A reference may add or subtract a duration, as in
`at=@arrival-100ms`. Use one timing source per step. Moments and referenced
starts must fall within the scene, strictly before its cut.

`reel check --timeline` and `reel check --json` report the source position,
video seconds and zero-based frame displayed at that instant, as in
`inspect --at` (floor seconds × fps, clamped to the last frame). For an
instant between frames, the next sample first shows the reaction.
Precision describes scene-local timing. Scripted times use authored values,
measured times depend on recorded speech, and estimated times can change
after narration. Check again with cached audio. Freezing a 3D pose holds
the model while the video clock and captions continue.

### Local movie clips

Use `movie #take file="clip.mjpeg" w=720 at=500ms loop=true` to play a
[prepared clip](video.md) in an image layout. Omit `at` to start immediately
or `loop` to hold the last frame. The scene owns the duration and audio.

## Selectors and style

`kind`, `#id`, `.class`, `#id/part`, `a b` (inside), `a > b` (child),
`[state=dim]`, `:first`, `:last`, `:nth(2)`, `:not(…)`, `a, b`. Steps take
groups too: `focus #a, #b`.

Values come from, lowest to highest: theme defaults, theme rules, the
script's `style` block (more specific selectors win), the element's own line.
`enter` and `exit` take `draw`, `fade`, `rise`, `pop`, `slide-left`,
`slide-right`, `slide-up`, `slide-down`, `type`, or `none`.
`ease` takes `linear`, `in`, `out`, `in-out`, or `spring`.

## Phones and other shapes

`size portrait` (or `size 1080x1920`) renders a vertical video from the same
script; `size square` renders `1080x1080`. The engine turns rows into columns,
turns wide flowcharts top-to-bottom and scales what still does not fit. To
adjust by hand:

```text
style portrait
  #stack  dir=col
  .aside  hidden=true
```

`dir=row|col` turns a container, `hidden=true` leaves an element out, and
`fit=false` stops the engine from turning a container.

## Themes

`reel themes` lists built-in packs: `hairline` (dark, default) and `paper` (light).
`reel theme export paper` copies a pack to `themes/paper/theme.reel` to edit.
A pack can start with `extends hairline` (or `extends paper`) and change only
some tokens, rules or components.
