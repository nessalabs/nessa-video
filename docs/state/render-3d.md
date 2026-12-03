---
id: render-3d
title: Render a 3D physics lesson
kind: flow
status: implemented
parent: reel
sources:
  - scene3d/render.go
  - scene3d/shadow.go
  - scene3d/pendulum.go
  - internal/resolve/world.go
  - internal/render/canvas/canvas.go
  - examples/pendulums.reel
  - examples/free-fall.reel
---

# Render a 3D physics lesson

An agent can change one line of a lesson, inspect a particular instant as a PNG, and export a silent MP4. A `world` belongs to a shot. It holds the apparatus, the camera and the physical parameters. The teacher can change the shading or sample the action in stop-motion without rewriting the experiment. The [3D language reference](../../skills/reel/references/3d.md) includes a complete script.

## What the two lessons demonstrate

[The swing race](../../examples/pendulums.reel) releases two pendulums at 38° under identical gravity. The pivot-to-centre distances are 0.55 m and 2.20 m. An ideal pendulum's period at fixed amplitude is proportional to the square root of its length. The orange bob therefore completes two round trips in the time the blue bob completes one. The engine tabulates the finite-angle integral over a quarter-cycle when the pendulum is created. Each frame samples that table directly. The regression test checks a 90° release against a known quarter-period. [Nonlinear pendulum derivation, §7.9](https://people.uncw.edu/hermanr/mat361/ODEBook/Nonlinear.pdf)

[Two drops](../../examples/free-fall.reel) holds different-sized balls at the same drop height above their pads, then releases both. In uniform gravity without air resistance they cover the same vertical distance in the same time. A 2.18 m fall under 9.81 m/s² lasts two-thirds of a second. The lesson samples 12 poses per second so the first landing falls exactly on the eighth pose after release. Rebounds conserve energy. The pad positions and ball radii define the baseline in the script.

## Rendering decisions

- **Share the shape, sample the pose.** Each primitive has one indexed mesh. OBJ imports are reused within a resolved script, and Go callers can supply indexed triangles directly. Frame workers share immutable geometry and keep their own depth, projection and shadow buffers. This borrows the separation between scene synchronization and drawing in Blender EEVEE. [Blender EEVEE instance](https://github.com/blender/blender/blob/608f7c00ea4bb66d3d467d400d3c772b75244b18/source/blender/draw/engines/eevee/eevee_instance.cc)
- **Keep the apparatus legible.** Cartoon shading uses a four-band ramp with cool shadows, warm highlights and depth-based outlines. Clay uses a continuous ramp. The direction follows Gooch and colleagues' use of hue and midtones to communicate shape in technical illustrations. [Gooch et al., SIGGRAPH 1998](https://users.cs.northwestern.edu/~ago820/SIG98/paper/drawing.html)
- **Attach patterns to the object.** Stripes and checks use perspective-correct mesh UVs. A spinning ball or moving camera carries the pattern with the surface. Temporal consistency is also a goal in recent mesh stylization research. Reel obtains it directly for authored primitives with procedural materials. [Haetinger et al., SIGGRAPH 2024](https://studios.disneyresearch.com/2024/07/28/controllable-neural-style-transfer-for-dynamic-meshes/)
- **Spend the lighting budget on contact and depth.** A lesson can enable a directional depth map with an explicit span in metres. Four depth comparisons soften each shadow edge. Filament prepares its shadow and viewport passes around a view. Here the camera colour and depth are followed by a single shadow application and optional ink pass. More elaborate recursive stylization would matter for a lesson about reflected light and mirrors. [Filament renderer](https://github.com/google/filament/blob/82cfb646096f602c907e2487dcc846202cc99619/filament/src/details/Renderer.cpp) · [Tong and Hachisuka, SIGGRAPH 2025](https://cs.uwaterloo.ca/~thachisu/psty.pdf)

The production path uses a headless Go CPU rasterizer. It clips triangles at the camera's near plane, tests visibility per pixel, and writes directly into the RGBA buffer that Reel already gives to its 2D canvas. Captions and diagrams draw on top. The existing bounded frame pipeline converts to I420, encodes in order with x264, and finalizes the MP4. The 3D package adds zero third-party dependencies.

## Draw a frame from Go

Import `github.com/nessalabs/nessa-video/scene3d`. A worker owns one renderer and can reuse its destination image. Multiple workers may sample the same unmodified world.

```go
world := scene3d.NewWorld()
ball := scene3d.NewObject(scene3d.Primitive("sphere"))
ball.Bounce = 1.5
ball.Texture = scene3d.Stripes
world.Objects = append(world.Objects, ball)

img := image.NewRGBA(image.Rect(0, 0, 1280, 720))
var renderer scene3d.Renderer
if err := renderer.Draw(img, world, 0.25); err != nil {
    return err
}
```

## Measurements

Apple M5, 10 CPU cores, 24 GB memory, macOS 26.6, Go 1.27.4. Wall time for the built CLI includes process startup, parsing, drawing, encoding and closing the output. Each number is the median of three separate CLI invocations on the same machine with a warm filesystem cache. Both scripts use 1920×1080 at 30 fps, default x264 settings and one video track.

| Lesson | Rendered objects | Video | PNG at 1 s | Complete MP4 | Export speed |
| --- | ---: | ---: | ---: | ---: | ---: |
| The swing race | 15 | 10 s / 300 frames | 60 ms | 1.32 s | 7.6× realtime |
| Two drops | 6 | 9 s / 270 frames | 45 ms | 0.78 s | 11.5× realtime |

In a separate full export, the pendulum process peaked at 842 MiB resident memory with the default ten frame workers. The first timed pendulum PNG process took 99 ms. A warm single worker drew 20 spheres in 11.6 ms per frame and 100 spheres in 20.6 ms per frame (median of three benchmark runs).

The single-worker benchmark distributes spinning checker spheres across roughly the same viewing area at both counts and enables cartoon ink and directional shadows. Each sphere has 1,920 submitted triangles. It measures already-loaded geometry into a reusable RGBA image, which isolates drawing time from MP4 encoding. There is no object-count cap.

```sh
make dev
time ./bin/reel still --at 1 -o /tmp/swing.png examples/pendulums.reel
time ./bin/reel render -o /tmp/swing.mp4 examples/pendulums.reel
go test ./scene3d -run '^$' -bench BenchmarkClassroom -benchmem -count=3
```

## Development plan

1. **Implemented here** — the agent can build a silent lesson from six shapes, a pendulum or bounce preset, an OBJ asset, and an optional caption. It can pick a visual style and an animation cadence independently. Frame and physics tests cover camera clipping, depth order, texture motion, shadows and timing.
2. **Next teaching tools** — add distance markers, motion trails and a period counter sampled from the same physical clock as the apparatus. A child should be able to count two short swings and one long swing and check the prediction in the video. A spring and a rolling incline would exercise the same controls on two new concepts.
3. **Next performance decision** — measure first-frame latency and complete export on a lower-end classroom laptop with a real imported apparatus. Use a 33 ms draw budget for 30 fps preview. If that workload misses the budget, profile triangle setup, lighting and encoding separately, then compare a GPU implementation on the same inputs and output images.

Current materials cover opaque solids with built-in procedural patterns. OBJ import covers geometry, normals and UVs. General rigid-body contacts, image-mapped materials, transparency and refraction would each require additional rendering or simulation work.
