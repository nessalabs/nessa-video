# What scene authors ask Reel to do

## Reproduce the inventory

Run from the repository root. The default report covers the working tree, so a new scenario can be audited before it is committed.

```sh
go run ./scripts/language-audit
go run ./scripts/language-audit -sites 'use snap='
go run ./scripts/language-audit -sites 'do place'
go run ./scripts/language-audit -sites 'obj vn' examples/pashupatinath
go run ./scripts/language-audit examples/village-direct.reel examples/village-place.reel
```

Each input gets its own report. The Reel parser counts source statements before expanding imports, parts, actions or repetitions. A `use snap=... pin=...` line appears under `use`, `use snap=` and `use pin=`. Scope names the enclosing declaration, such as `part`, `world` or `scene`. The file count shows whether many occurrences came from one module. The inventory also counts literal OBJ positions (`obj v`), normals (`obj vn`), UVs (`obj vt`) and faces (`obj f`) so a single mesh declaration cannot hide the cost of authoring it. Comments, code examples and chart rows contribute no statements.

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

## Music box, loom, bascule bridge and hummingbird

This second sweep reached **59 example files and 67 scenes**. The starting point for each comparison was a visually tuned script. The music box counts all four authored files. Counts below use o200k_base and include comments. For each change we decoded the full native films and compared pixels. The hummingbird tested contact reuse separately.

| Whole input | Original tokens | Revised tokens | Matched native frames | Change |
|---|---:|---:|---:|---|
| [Bridge](../examples/drawbridge.reel) | 2,952 | 2,790 | 168/168 | Repeat the truss cells and crossing stripes |
| [Loom](../examples/weaving-loom.reel) | 2,791 | 2,434 | 144/144 | Repeat the dents, heddles, warp threads and cloth motifs |
| [Music box](../examples/music-box/movement.reel) | 3,757 | 3,589 | 120/120 | Share the winding-key outline and derive each vibration’s end from its start |

**Reuse a word for a straight row.** The loom and bridge share a repeated translation with a count, pitch and starting position. The 3D form `repeat N step=x,y,z` accepts a part or a group of children. It uses the same mesh sharing, layout inspection, draw order within each copy and expansion budget as `radial`. Those two patterns have different geometric inputs. A two-level row preserves the original local construction frames when exact pixels matter. Collapsing the loom’s two-level warp into a single 16-thread row changed a few edge pixels in sampled stills because the intermediate placements round at different points. The delivered nested row reproduced all frames.

**Let the oscillator compute a shared duration.** Fifteen music-box lanes repeated the same calculation, release time equals strike time plus .32 seconds. Keeping the start on each lane and specifying the span once on its tine saved 89 tokens. The existing `part` mechanism saved the other 79 by sharing the two outlines of the key. Re-evaluating the revised source preserved each draw’s triangles, color, scale and transform at all 120 camera samples. Two inspection paths gained the name of the newly shared part. [Timing and motion](../examples/music-box/movement.reel)

**Reuse contact for a living subject.** The hummingbird names its bill tip on the actual beak and uses `place` to approach a point inside a swaying trumpet flower. All 75 frames after arrival measured zero gap. The flight route and wing stroke remain independently authored. This scenario used the existing vocabulary. [Shot](../examples/hummingbird.reel) · [Bird](../examples/hummingbird/bird.reel)

### What the two physical-render studies exposed

- One walnut cabinet edge and 32 metal details shared `#392C27` in the original music box. A Cycles experiment that chose a finish by RGB gave them all wood grain. The revised music box declares `cabinet-wood` and `screw-metal` with the same brown tint. Changing the cabinet declaration to blue changed exactly six of the 380 mesh tints in the sampled scene. All 62 screw and fastener mesh draws kept their metal finish and brown tint. A close-up of the deck corner makes the grain and screw highlight easier to judge than the wide shot. [Material declarations](../examples/music-box/materials.reel)

  ![Blender Cycles comparison of the brown and blue cabinets, with the same brown metal corner screw in both close-ups](images/music-box-materials.jpg)

- A timed event can have a geometric cause. Each music-box lane still specifies a pin angle and a strike time. Deriving the sound from the moving pins reproduced all 15 visual onsets within 3.34 ms. A future trial can change the drum speed and test whether one reference drives sound and key flex together.
- The loom’s shuttle has 13 pose keys. It crosses, holds on its shelf, and reverses after the shed changes. A sinusoid changes that dwell. Test a repeating pose track on another mechanism before adding a public motion form.

## Temple, task lamp and pottery wheel

Agents authored an exterior of Pashupatinath, a jointed task lamp and a potter’s wheel. Each author recorded where they had to repeat geometry or tune a shot. A second agent reviewed the rendered frames. For the temple, a photograph and the Nepal Tourism Board description guided the two gilded roofs, timber struts, silver doors, riverbank stairs and small shrines. The layout compresses the precinct and represents the exterior. [Temple](../examples/pashupatinath.reel) · [Nepal Tourism Board](https://ntb.gov.np/main-temple-complex) · [Photographic reference](https://ai.stanford.edu/~latombe/mountain/photo/nepal-2023/nepal-2023-6.htm)

| Brief | What the author used | What the review found |
|---|---|---|
| Pashupatinath and the Bagmati ghats | 37 local parts, 23 straight repeats and 7 radial repeats. Both roof tiers share one face and the courtyard reuses the doorway on four sides. | One gilded roof face still required 20 explicit normals to keep the hip sharp and the copper face smooth. The deck, fascia and seams repeat edge positions. Test a surface-following strip on a second unrelated form before adding a new geometry verb. |
| Hinged task lamp | A timed adjustment action drives the hinged wooden arms. Metal pivot caps can share a finish with the foot, while wood retains its grain. | The joints read clearly. A three-quarter shot makes the depth of the shade easier to see. The bright liner approximates a lit bulb. An emissive material would need an explicit contract for lighting nearby surfaces. |
| Turning pottery | A hollow lathe defines the vessel and paired motifs reveal its rotation. | Three separate shells and duplicated radii originally positioned the slip bands. Three `paint y=… color=…` lines on the original vessel replace them. A prop change can now reshape its belly without realigning the paint. |

For the pottery A/B, the tuned direct file used 1,290 o200k_base tokens and the revised one used 1,230, including comments. Across 120 frames, the average absolute RGB difference was 0.46 on a 0–255 scale. The geometry of the colored bands changes slightly because they now lie on the vessel. The temple entry plus its four local modules used 8,282 tokens. The wide shot expands to 1,842 mesh instances. [Direct pottery source](../scripts/language-audit/testdata/pottery-direct.reel) · [Painted pottery source](../examples/material-studies/pottery-wheel.reel) · [Lamp source](../examples/material-studies/task-lamp.reel) · [Roof face](../examples/pashupatinath/sanctuary.reel)

### Which surfaces should ship by default?

A useful preset combines a tint, a texture attached to the object and a response to light. A shape can override the tint and keep the finish. Import a preset where the geometry is declared. A part can use both with one import.

```reel
import { sandstone, brass } from "std:materials"

part finial
  box scale=.35,.08,.35 material=sandstone
  sphere at=0,.15,0 scale=.24 material=brass color=#DDB154
```

- **Available today.** A plain matte surface, diffuse mottled stone, directional wood grain, metal and directional brushed metal. Nine shared names cover stone, fired clay, limewash, wood, iron, silver, copper and brass. The native studio path filters surface marks as the object recedes. Cycles translates the finish into material nodes. Opaque glTF assets can also supply base-color images for native rendering.
- **Next channel to test.** Roughness independent of color and pattern, with a normal map for relief. The same surface controls could describe mortar on brick, tooling marks on metal, glaze over a painted pot and worn roof tiles. Today the temple’s fired-clay tint and roughness give a tile its surface. Actual joints and raised seams come from geometry.
- **Separate optical needs.** Test emission on the lamp and transmission or reflection on the river. Foliage needs fine silhouette coverage as well as green color. The river glints, trees and distant city in this study are simplified geometry.

The music box provided a separate renderer test. Shallow rounded track edges rotate with the barrel. Subpixel sampling lets those edges catch a light without switching a whole pixel on or off. On a separate measuring scale, five camera poses had a mean tick contrast error of 2.0 brightness levels against an 8× render reduced to the target size, down from 6.9. The opaque sliding stop still covers the marks. The final 1280×720, 24 fps music-box exports, including the stereo score, took 4.318, 3.704 and 3.878 seconds on an Apple M5. [Close-up](images/music-box-grooves.jpg)

Run `go run ./scripts/language-audit --help` to compare form counts across example corpora, including inline OBJ vertices, UVs, normals and faces. Use the counts to locate repeated work, then test the smaller form with paired renders and a timed edit. [Audit command](../scripts/language-audit/main.go)

## Repeat with the next brief

1. Give independent authors the same brief and assets. Freeze their first scripts and renders.
2. Count each submission and its shared modules separately. Identify repeated calculations and cite the source scene.
3. Try the smaller spelling on a copy. Edit the prop scale, socket or timing, measure the contact, and have a viewer compare anonymized clips.
4. Record the brief, counts, visible result and decision here. Keep an existing form, move a recipe into the library or propose syntax for a relationship that the available forms cannot reliably express.

## December 4 · Paths used by one tube

Across 72 example files before this change, authors wrote 24 named paths and 12 tubes. Ten of those tubes, spread across six files, were the only literal consumer of their path. They included a sleeve on the heart, two forearms, flower stems, roof seams, a branch and a lamp cord. In the pulmonary-flow and signal-cable examples, the traveler and tube share a centerline; both retain their named path.

A one-off tube now owns its point rows directly. Agents can give the tube a name when a landmark needs a particular rim or knot. A shared centerline still accepts independent tube, motion and landmark consumers. [Tube reference](../skills/reel/references/3d.md)

```reel
tube name=handle radius=.04 sides=16
  point 0 0 0
  point .2 .4 0
  point .5 .4 0
landmark tip on=handle end=end angle=90
```

Converting the ten sites removed ten path declarations and 77 o200k_base tokens, from 99,425 to 99,348 across the six complete files. The task lamp exported 108 frames at 960 × 540 in each form. All 108 decoded frames matched, with video SHA-256 `bb8e5017284a981d99d9fd370cffd73255afa3d732d2656c1a8cc395a57df95b`. Resolver tests check the rim on an animated view with an overridden bend prop. These measurements describe authored source and output equality. They do not measure how long a new agent takes to model a lamp. [Lamp source](../examples/material-studies/task-lamp.reel) · [Rim regression](../internal/resolve/inline_tube_test.go)

Recheck future examples with the commands below. The inventory looks for literal references among siblings and their placement instructions. Bindings supplied by variables or part parameters need manual review before simplifying a module.

```sh
go run ./scripts/language-audit -sites 'tube single-use named path' examples
go run ./scripts/language-audit -sites 'tube inline points' examples
```

## A dragon leaves the keep

The close-up and flyaway share one dragon. Its four glTF mesh assets hold the body, one wing, one foreleg and one hindleg. Reel supplies the joint origins, timing and mirrors. The first draft put a separate signed oscillation on each wing. A preview caught the two tips moving in opposite directions. Mirroring the entire animated shoulder fixed both sides with one motion. A full-frame crop check on `warden` then found zero clipped frames over the 96-frame flyaway. [Rig](../examples/dragon-at-the-keep/dragon.reel) · [Shot and camera](../examples/dragon-at-the-keep/film.reel)

From the timed start to the accepted native previews took 12 minutes 28 seconds of wall time, including parallel authorship and a one-frame Cycles lighting check. Individual scutes on the muzzle, needles on sloped valley terrain and slate tiles on a sloping turret still required Python to distribute geometry over a surface. These three cases make a useful test for a future surface-placement operation. Change the underlying profile, then measure how many instances detach or intersect before deciding which controls belong in the language. [Dragon generator](../examples/dragon-at-the-keep/build-dragon.py) · [Landscape generator](../examples/dragon-at-the-keep/build-landscape.py)
