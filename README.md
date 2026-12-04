# reel

reel makes short explainer videos from a plain text script.
You, or an AI agent, describe the 3D models, code, and diagrams in each
scene and what to say about them. reel draws and animates it, reads the
narration aloud and saves an MP4.

A voice is built in and runs on your computer, so videos can be narrated
with no account and no internet connection.

## What it's for

- **Pull request descriptions.** Ask your coding agent to explain its PR as
  a video. A two-minute walkthrough of the problem, the fix and the edge
  cases is easier to review than a wall of text, and it can be attached to
  the PR.
- **Explaining how something works.** Request flows, data structures,
  caches, queues, load balancers and algorithms, shown moving step by step.
- **Design notes and onboarding.** A short narrated tour of a system for
  someone new to it.

## Render a 3D model

[Nereid 07](examples/submersible.reel) imports a research submersible built entirely in Reel. Its [assembly](examples/submersible/nereid.reel) places one [porthole](examples/submersible/porthole.reel) on both sides. Twelve [hull cross-sections](examples/submersible/hull.reel) set the silhouette, and five instances of one blade turn inside the propeller guard.

Pass `hullColor` and `boltCount` on `use nereid` to change the hull paint and the number of bolts on each porthole. [Side-by-side variant scene](examples/submersible-variants.reel)

[Reel 35](examples/model-turntable.reel) is a rotating camera exported from Blender. Its meshes, materials and leather texture live inside one `gltf` block in the script. Agents can also write vertices and faces in a `three` or `obj` block, embed a base64 `glb`, or reference an external model file.

```sh
make dev
./bin/reel ref 3d
./bin/reel render -o submersible.mp4 examples/submersible.reel
./bin/reel render -o camera.mp4 examples/model-turntable.reel
```

[The swing race](examples/pendulums.reel) shows two pendulums with fading motion trails and live round-trip counters. The short pendulum swings twice while the long one swings once. [Two drops](examples/free-fall.reel) uses clay shading and stop-motion timing to compare falling balls. The [3D reference](skills/reel/references/3d.md) covers authoring, import and animation. The [renderer design](docs/state/render-3d.md) includes measurements.

The four-stroke engine example animates a piston, connecting rod, crankshaft and valves through one cycle. Reel speaks each explanation as the corresponding stroke begins. [Engine source](examples/four-stroke-engine.reel) · [Narration reference](skills/reel/references/audio.md)

```sh
make build
./bin/reel render -o engine.mp4 examples/four-stroke-engine.reel
```

On macOS, play the same file as a transparent model over your desktop with synchronized narration.

```sh
./bin/reel float examples/four-stroke-engine.reel
./bin/reel float --timeout 12s examples/four-stroke-engine.reel
```

Drag to orbit, scroll to zoom, and Option-drag to move the model. With the model focused, Space pauses the animation and voice together, F shows controls, and Esc dismisses the window and stops the audio. The window closes when playback ends. An optional timeout starts when the window opens and keeps counting while paused.

### Direct an action or check a joint

Four more authored scenes exercise different kinds of motion. The [music box](examples/music-box.reel) plucks fifteen tines, the [loom](examples/weaving-loom.reel) alternates warp layers around a passing shuttle, the [drawbridge](examples/drawbridge.reel) opens both leaves for a launch, and the [hummingbird](examples/hummingbird.reel) keeps its bill in a moving flower. Type `reel 3d help repeat` for the row of copies used in the loom and the bridge.

The village courier uses an imported `place` action. The author chooses the route, timing and camera. A second version uses directly authored motion. The walking rig turns along its path and paces its legs by distance traveled. [Action source](examples/village-place.reel) · [Direct source](examples/village-direct.reel)

The music box gives its wood cabinet and metal screws the same brown base color. Change `cabinet-wood` to `color=#386D99` to stain all six cabinet surfaces blue. Run `reel 3d help material` for the syntax. [Material declarations](examples/music-box/materials.reel) · [Cabinet](examples/music-box/case.reel) · [Hardware](examples/music-box/hardware.reel)

### Model an architectural exterior with shared materials

The Pashupatinath example moves from visitors on the Bagmati ghats to the sanctuary’s two gilded copper roofs and silver doorways. The exterior is hand-modeled from references. Imports, reusable parts, straight rows and radial arrays assemble the temple, its surroundings and the moving figures. [Scene](examples/pashupatinath.reel) · [Sanctuary](examples/pashupatinath/sanctuary.reel) · [Architecture and material study](docs/language-audit.md#temple-task-lamp-and-pottery-wheel)

![Pashupatinath and the Bagmati ghats rendered from Reel](docs/images/pashupatinath-ghats.jpg)

Use `reel 3d help material` to find the built-in palette. The potter’s wheel uses `paint y=.4,.6 color=#267078` on a lathe to apply slip directly to its wall. [Pottery](examples/material-studies/pottery-wheel.reel) · [Task lamp](examples/material-studies/task-lamp.reel)

### Render the blue music box with studio lighting and sound

Use the same scene and stereo score for a fast native export and a path-traced export in Blender Cycles. Run these commands from the repository root. Cycles requires a local Blender 4.2 or newer. Reel finds `blender` on the system path or the standard macOS app, or you can set `BLENDER_BIN`.

```sh
bin/reel render --renderer native --audio examples/music-box/score.wav -o native.mp4 examples/music-box-blue.reel
bin/reel render --renderer cycles --samples 32 --audio examples/music-box/score.wav -o cycles.mp4 examples/music-box-blue.reel
```

The `.reel` file chooses each material's finish and sRGB tint. The blue scene selects `world style=studio` for native reflections. Watch the light stripe on the brass drum as the camera orbits. The cabinet uses the same lights for a softer sheen over its wood grain. Cycles builds a coated wood shader and brushed metal shader in Blender, lights the shot with area lights and traces reflections and shadows. The camera and all motion come from the same Reel timeline. Use `--scale 0.5 --samples 8` for a quick Cycles draft. [Blue scene](examples/music-box-blue.reel) · [Score generator](examples/music-box/score.py) · [Cycles shaders](internal/cycles/materials.py)

![Matched brass drum close-ups with the native clay and studio styles](docs/images/music-box-native-studio.jpg)

In the native studio style, `finish=wood` gives the cabinet irregular fibers that follow the board’s local X axis. As the camera moves away, fibers smaller than a pixel fade into the base tint. [Compare the cabinet grain with Cycles](docs/images/music-box-wood-grain.jpg)

The drum uses `finish=brushed-metal` with the same brass tint as the trim. Fine marks along its local X axis break up the reflected studio lights as it turns. The 15 note tracks share a shallow rounded engraving. The native studio renderer samples narrow geometry at four positions within a pixel to keep thin edges visible in motion. [Brushed drum beside Cycles](docs/images/music-box-brushed-drum.jpg) · [Engraving close-up](docs/images/music-box-grooves.jpg)

For soft cast shadows, set `shadows=6 shadow-softness=.28` on the world. The first value covers a six-metre region around the camera target. The second controls how quickly the edge spreads as a part rises above the table. A foot touching the table casts a tighter shadow than the raised crank. [Blue music box](examples/music-box-blue.reel)

![The same view of the blue cabinet and crank with original and soft native shadows](docs/images/music-box-soft-shadows.jpg)

The blue scene also sets `studio-falloff=1`. Four rectangular lights illuminate the tabletop near the music box and reflect in its metal surfaces. Watch the bright edge move across the steel comb as the camera orbits. The initial camera framing sets the size and location of the lights. Use a value between `0` and `1` to adjust the effect. [Tabletop lighting](docs/images/music-box-studio-cycles.jpg) · [Comb reflections at the start and end of the shot](docs/images/music-box-comb-reflections.jpg)

A named landmark can sit on a real mesh edge, a triangle, a tube or the intersection of two segments. `snap=table.center pin=hole aim=tip toward=table.edge` seats one point and aligns a direction. Inspect the gaps in world coordinates while the shot plays. [Tilting jig](examples/align-joints.reel) · [Repaired heart](examples/heart-references.reel) · [Design and experiment results](docs/world-authoring.md)

```sh
reel 3d help align
reel 3d help place
reel 3d help walk
reel inspect --summary --measure needle.hole,table.center,needle.tip,table.edge examples/align-joints.reel
```

### Follow blood through the heart

The heart lesson follows blood from the body through the right side of the heart to the lungs, then back through the left side and out to the body. The diagram uses blue for oxygen-poor blood and red for oxygen-rich blood. In the body, both are shades of red. The cutaway faces you, so the heart's right side appears on your left. [Lesson script](examples/human-heart.reel) · [Heart model](examples/heart/anatomy.reel) · [NHLBI guide to blood flow](https://www.nhlbi.nih.gov/health/heart/blood-flow)

![Cutaway showing the right and left ventricles ejecting blood toward the lungs and body](docs/images/human-heart.png)

```sh
./bin/reel float examples/human-heart.reel
./bin/reel render -o human-heart.mp4 examples/human-heart.reel
```

## Preview before exporting

Use text bounds to check framing and motion across scenes. Inspect one draft image for occlusion and materials, then export at the authored resolution.

```sh
./bin/reel 3d --help
./bin/reel inspect --at 1 --bounds examples/submersible-variants.reel
./bin/reel inspect --at 4 --focus porthole --ascii=false examples/submersible-variants.reel
./bin/reel inspect --at 4 --focus porthole --crop square --overlaps examples/submersible-variants.reel
./bin/reel inspect --summary --crop square --exclude 3d/plane-1 --sheet worst.png examples/submersible-variants.reel
./bin/reel inspect --at 4 --focus porthole --guides square,golden --sheet guides.png examples/submersible-variants.reel
./bin/reel inspect --from 3 --to 7 --every-frames 30 examples/submersible-variants.reel
./bin/reel inspect --from 0 --to 9 --every-frames 60 --sheet storyboard.png examples/submersible-variants.reel
./bin/reel still --at 1 --scale 0.25 -o draft.png examples/submersible-variants.reel
./bin/reel render --scale 0.25 -o draft.mp4 examples/submersible-variants.reel
./bin/reel render -o final.mp4 examples/submersible-variants.reel
```

The square framing example shows both portholes before and after widening the camera view. Inspect its first frame and its four-second mark to compare the box area lost to the crop, edge clearance, and pairwise overlaps. [Reel source](examples/porthole-square.reel)

![Square crop before and after widening the camera from 23 to 39.5 degrees, bringing both portholes into frame](docs/images/porthole-square-before-after.png)

To show a clickable 3D model next to an agent's question, run `make web` and serve `web/` over HTTP. The camera example opens in cross-section. Click a lens or the sensor to read its explanation. The chat host receives the selection and view as structured data. [Browser integration guide](skills/reel/references/web.md)

## How fast it is

Measured on an Apple M5 laptop (10 cores), 1920×1080 at 30 fps:

| Video | Length | Narration | Time to render |
| --- | --- | --- | --- |
| Pull request walkthrough, 11 scenes | 2 min 33 s | 22 lines, spoken fresh | 17 s |
| Same video, rendered again | 2 min 33 s | lines reused | 9 s |
| Data structures demo, 5 scenes | 58 s | 8 lines, reused | 3.2 s |
| Code review example | 19 s | none | 1.3 s |
| Nereid 07 from imported parts, 360° orbit with a spinning propeller | 9 s | none | 1.83 s (median of three exports after one warmup) |

Video renders at about 17 times real time, and speech adds about 3 seconds
per minute of narration the first time. A re-render only speaks the lines
that changed, so editing a script and rendering again takes seconds. The
two-and-a-half-minute PR video is a 4.7 MB MP4.

> **AI agents:** read [docs/agents/README.md](docs/agents/README.md) first.
> Once reel is installed, `reel help` explains the workflow and
> `reel skill` prints everything needed to write a good script.

## Install with Homebrew

```sh
brew install nessalabs/tap/reel
```

## Or download a release

Every version is on the [releases page](https://github.com/nessalabs/nessa-video/releases),
for macOS (Apple silicon and Intel) and Linux. To install the latest one in
a single step:

```sh
curl -fsSL https://raw.githubusercontent.com/nessalabs/nessa-video/main/install.sh | sh
```

## Make a video

```sh
reel render examples/cache-refresh.reel
```

Run `reel help` to see every command. To teach your agent to write scripts,
run `reel skill install`, or point it at [the reel skill](skills/reel/SKILL.md).

## License

GPL-2.0-or-later. Bundled fonts and libraries are listed in
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
