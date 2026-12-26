# reel

reel makes short explainer videos from a plain text script.
You, or an AI agent, describe the 3D models, code, and diagrams in each
scene and what to say about them. reel draws and animates it, reads the
narration aloud and saves an MP4.

A voice is built in and runs on your computer, so videos can be narrated
with no account and no internet connection.

## Use a generated video clip

For Google AI Studio, run `reel google api set` once per user or provide
`GEMINI_API_KEY`. Preview with `reel google video --text "A rolling ball" --dry-run`.
This uses Gemini Omni. Cloud Veo requires separate Google Cloud credentials.
Both services can incur API charges. Homebrew installs FFmpeg and includes
the Google and ElevenLabs CLIs. Direct builds need FFmpeg for preparation.

For ElevenLabs, preview a video request with `reel elevenlabs video --text "A rolling ball" --dry-run`.
Remove `--dry-run` to generate with credits or use `reel elevenlabs video --file take.mp4`
for a local recording. Preparation uses FFmpeg once. Use the returned path in
a `movie` element and render offline. [Clip guide](skills/reel/references/video.md)

## Playable games

Use short scripts to prototype mechanics and play a complete small game. Our [game vision](docs/game-vision.md) explains how we judge iteration cost and polish. Try `reel export --web -o arena.html examples/arena.reel` and open the HTML locally.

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

The formula built from this revision includes a private copy of the
ElevenLabs CLI for optional [sound effects](skills/reel/references/audio.md).
Local WAV playback and mixing need no account. Try `reel elevenlabs prepare --text "Latch click" --dry-run`
to preview a request without spending credits.

## Or download a release

Direct downloads use `elevenlabs` on PATH for optional sound generation.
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
