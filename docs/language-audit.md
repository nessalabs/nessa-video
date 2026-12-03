# What scene authors ask Reel to do

## Reproduce the inventory

Run from the repository root. The default report covers the working tree, so a new scenario can be audited before it is committed.

```sh
go run ./scripts/language-audit
go run ./scripts/language-audit -sites 'use snap='
go run ./scripts/language-audit -sites 'do place'
go run ./scripts/language-audit examples/village-direct.reel examples/village-place.reel
```

Each input gets its own report. The Reel parser counts source statements before expanding imports, parts, actions or repetitions. A `use snap=... pin=...` line appears under `use`, `use snap=` and `use pin=`. Scope names the enclosing declaration, such as `part`, `world` or `scene`. The file count shows whether many occurrences came from one module. Comments and raw bodies such as Blender mesh data, code snippets and chart rows contribute no statements.

## December 3 baseline

The village and harbor/orbital examples brought the corpus to **39 example files and 58 scene declarations**, plus **4 standard-library modules**. This baseline precedes the alignment jig. The shared village set counts once. The two original village submissions are archived locally under `out/place-village/comparison/source/`.

| Written form | Examples | Standard library |
| --- | ---: | ---: |
| `use … snap=` | 7 | 2 |
| `use … pin=` | 2 | 0 |
| `use … follow=` | 7 | 0 |
| `camera follow=` | 3 world, 1 scene | 0 |
| `do place` / `transfer` | 3 / 0 | 0 / 1 |
| `do walk` / `locomote` | 2 / 0 | 0 / 1 |
| `oscillate` | 2 | 5 |
| `pose` | 226 | 0 |

### Collapse the hand pivot into `snap`

The direct courier shifts the porter by `.277,-.285,-.018` and shifts its wrapper back by the opposite vector. The action courier scales the offset to `.299,-.308,-.019`. Both recreate a pivot from two existing landmarks, the jug's `grip` and the porter's `hand`. The dial uses `snap=mount pin=hole` to rotate around an off-center bore. Extending its receiver to `snap=cargo.grip pin=hand` expresses the same contact during the lean. The author still directs the approach and release. [Jug and porter](../examples/village/delivery.reel) · [Direct courier](../examples/village-direct.reel) · [Action courier](../examples/village-place.reel) · [Dial](../examples/references/instrument-pointer.reel)

The subsequent alignment jig adds two scenes and nine `snap=` sites. Only the two pointer placements need `aim=tip toward=table.edge`. The bearing needs just the mounting point. The jig also illustrates why `between=` and `edge=` differ. A bolt lies between a corner and the diagonal crossing. The sight lies on a mesh edge, whose two vertices must share a triangle. [Wide and tall shots](../examples/align-joints.reel) · [Jig geometry](../examples/references/alignment-jig.reel)

### Teach the action once

The market jug, harbor lantern and orbital detector all use `do place`. One receiver rolls away, one bobs and one moves through space. Only the action body spells `transfer`. Both background walkers say `do walk`, and only their action body spells `locomote`. Teach one spelling for each job and use the lower-level forms to compose actions. The cable bead needs translation alone. The walker also turns with the path and times its stride by distance. [Market](../examples/village-place.reel) · [Harbor and orbit](../examples/place-worlds.reel) · [Walkers](../examples/village/square.reel) · [Cable bead](../examples/references/signal-cable.reel) · [Place action](../internal/resolve/stdlib/actions.reel) · [Walk action](../internal/resolve/stdlib/people.reel)

The crane guide repeats the pier position and berth height in its first knot. The orbital guide estimates the moving tender's position in its last knot. Reel replaces these knots with the actual contacts at pickup and landing. Trial a form that accepts only interior bends and check the approach after moving the receiver. The village still needs a complete path because its courier independently follows that lane. [Transfer guides](../examples/place-worlds.reel) · [Endpoint calculation](../scene3d/transfer.go)

### Inline one-off bends on `place`

In the rescue-suit fitting, the breastplate, crown and visor each had a private four-knot guide. The actions already named where each part starts and lands. An agent can now supply just the two interior bends on the action line. For a straight approach it can omit `via`. Shared routes still accept a name, as in the market scene where the courier and jug use the same lane. [Suit assembly](../examples/suit/assembly.reel) · [Shared market route](../examples/village-place.reel)

```reel
do place from=chestRack to=chestDatum via="0,.21,.82 0,.045,.25" delay=2.70s duration=1.47s
```

The edit removed three private path declarations and twelve point lines. The assembly module fell from 713 to 605 o200k_base tokens. The camera entry stayed at 640 tokens. All six authored files, including the inline geometry and comments, went from 6,152 to 6,044 tokens. The 360 decoded 1280 × 800 frames matched the named-guide version byte for byte with SHA-256 `17d041d902d3d9cf37cccfa26202e7f3abf0a29b55deba2bd13468601bc9590c`. Independent resolver tests also move the receiving seat and compare straight, one-bend and two-bend routes through pickup and landing. [Route equivalence tests](../internal/resolve/actions_test.go)

### Keep directed poses and camera choices

The direct village entry has 25 poses, including 7 on its camera target. The action entry has 23, including 13 on its camera target. The action handles cargo pickup and landing. The author still directs the courier's lean and the shot. In the engine, 108 poses sample the piston, rod, wheel and gas through a slider-crank cycle. Combining those counts would hide three different uses of a keyframe. [Direct shot](../examples/village-direct.reel) · [Action shot](../examples/village-place.reel) · [Engine stroke tracks](../examples/engine/strokes.reel)

In the earlier moving-tray trial, one author wrote 88 pose keys in 3,399 tokens of Reel. The other submitted 203 tokens of prototype JSON. Its compiler emitted 707 keys across seven tracks. Both films showed acquisition, carry, placement and departure. The blind reviewer found contact easier to see in the direct film. These figures describe two submissions to one brief. The local archive under `out/reel-design-lab/comparison/` holds the review, token counts and both sources.

### Results after the larger sweep

The full sweep through the rescue suit and clockwork reached 50 example files with 62 scenes and four separate standard-library modules. The example authors wrote 18 placements with `snap`, only two of which requested axis alignment. They called `place` seven times across the village, harbor, orbital and suit examples. Raising the revised village cart's deck from .62 m to .80 m moved the seated jug with it for all 90 frames after landing, with zero measured gap. The author changed only the deck geometry. These results support keeping direction optional and deriving contacts from the receiving surface.

## Repeat with the next brief

1. Give independent authors the same brief and assets. Freeze their first scripts and renders.
2. Count each submission and its shared modules separately. Identify repeated calculations and cite the source scene.
3. Try the smaller spelling on a copy. Edit the prop scale, socket or timing, measure the contact, and have a viewer compare anonymized clips.
4. Record the brief, counts, visible result and decision here. Keep an existing form, move a recipe into the library or propose syntax for a relationship that the available forms cannot reliably express.
