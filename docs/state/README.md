---
id: reel
title: reel
kind: system
status: mixed
summary: An agent writes a .reel script; reel checks it and renders it to an MP4 from a single binary.
parent: null
sources:
  - cmd/reel/main.go
  - internal/app/check.go
  - internal/app/still.go
  - internal/app/render.go
  - examples/cache-refresh.reel
  - Makefile
diagramLinks:
  Script: script-language
  Resolve: check-a-script
  Composition: cascade
  Theme: theme-packs
  Stage: draw-a-still
  Motion: play-a-scene
  Render: render-pipeline
  Encode: render-pipeline
  Code: show-code
  Data: show-data
  Fit: fit-the-frame
  Voice: narrate
  Words: domain-language
---

# reel

An agent writes a short text script. reel checks it, works out what is on
screen in each scene and how it moves, and renders an H.264 MP4. Everything,
including the encoder and fonts, is inside one binary. Choose a box with a +
to learn more.

```mermaid
flowchart LR
    Agent[Agent or person] --> CLI[reel command]
    CLI --> Script[Script language]
    Script --> Resolve[Check and resolve]
    Theme[Theme pack] --> Resolve
    Code[Code and diffs] --> Resolve
    Data[Arrays, charts, timelines, diagrams, maths] --> Resolve
    Resolve --> Composition[Scenes and styles]
    Composition --> Fit[Fit the frame]
    Fit --> Stage[Layout and stage]
    Motion[Motion] --> Stage
    Stage --> Render[Render frames]
    Render --> Encode[Encode video]
    Voice[Voice: ElevenLabs] --> Encode
    Words[Shared words]
```

These boxes are parts of one program, arranged as separate areas that each
own one job. Each area only depends on the areas to its left, so the drawing
code never needs to know how a script is written. [Shared words](domain-language.md)
defines the terms every page uses.

## What works today

A scene can include a [3D world](render-3d.md) with inline or imported models, cartoon, clay, studio or daylight shading, textured shapes, motion trails and pendulum counters.

- `reel check FILE` parses and resolves a script and reports problems with
  line numbers and a fix hint. `--json` prints the same report for agents.
- `reel check --explain SELECTOR FILE` shows where each property of the
  matching elements came from.
- `reel still FILE` draws each scene as a PNG, in its state after all of the
  scene's steps. `--scene NAME` draws one scene.
- `reel render FILE` renders the whole script to an MP4. `--crf` trades size
  for quality and `--preset` trades speed for size.
- `reel ref` prints the built-in kinds, steps and properties.
- `voice elevenlabs VOICE_ID` in a script narrates its `say` lines; see
  [Narrate a video](narrate.md).
- `reel themes` lists theme packs and `reel theme export hairline` copies the
  default pack to edit.
- The same script renders for 16:9 and 9:16; see [Fit the frame](fit-the-frame.md).
- An agent skill in `skills/reel` teaches coding agents to write scripts.
- `go run -tags resvg ./cmd/bench` renders a four-shot storyboard to measure
  drawing speed. It does not read scripts.

Every block kind is drawn: [code and diffs](show-code.md), and
[arrays, charts, timelines, diagrams and maths](show-data.md).
The [design spec](../spec.html) describes them.

## Try it

```sh
make build          # needs x264 to build, not to run
./bin/reel render examples/cache-refresh.reel
./bin/reel render examples/code-review.reel
./bin/reel render examples/data-blocks.reel
./bin/reel check examples/cache-refresh.reel
./bin/reel check --explain '#p3' examples/cache-refresh.reel
./bin/reel still -o out examples/cache-refresh.reel
```

`go build ./cmd/reel` without x264 still works for `check` and `still`;
`render` then explains that the encoder is missing.
