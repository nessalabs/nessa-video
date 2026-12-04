# The Warden of the Pass

A six-second study of a horned dragon taking off from a mountain keep. The film starts on its eye and cuts to a rear three-quarter view. The same shoulder joint drives the mirrored wings. Each pair of legs folds on a different takeoff beat. The articulated dragon contains 75,460 triangles. The film scales the local mesh coordinates by 1.55.

![Native Reel on the left and Blender Cycles on the right, playing the same six-second shot](comparison.webp)

The preview displays the 8K native master and the 1080p Cycles master at the same size. Both full movies contain 144 frames at 24 fps. Authoring and visual checks took 12 min 28 s of elapsed time. The following are single CLI wall-clock measurements on an Apple M5, including video encoding.

| Export | Settings | Wall time |
| --- | --- | ---: |
| Native, 1920 × 1080 | Slow, CRF 12, automatic workers | 15.58 s |
| Native, 3840 × 2160 | Slow, CRF 12, automatic workers | 29.06 s |
| Native, 7680 × 4320 | Slow, CRF 10, three workers | 4 min 1.05 s |
| Cycles, 1920 × 1080 | Metal, 96 samples per pixel, denoising, slow, CRF 12 | 17 min 36.30 s |

Run these commands from the repository root. A fresh checkout can use the binary produced by `make build` at `./bin/reel`.

```sh
reel check examples/dragon-at-the-keep/film.reel
reel still --at .6 -o portrait.png examples/dragon-at-the-keep/film.reel
reel render --renderer native --scale 2 --preset slow --crf 12 -o warden-4k.mp4 examples/dragon-at-the-keep/film.reel
reel render --renderer native --scale 4 --workers 3 --preset slow --crf 10 -o warden-8k.mp4 examples/dragon-at-the-keep/film.reel
reel render --renderer cycles --samples 96 --preset slow --crf 12 -o warden-cycles.mp4 examples/dragon-at-the-keep/film.reel
```

The 8K UHD command renders 7680 × 4320. Each RGBA frame alone takes about 127 MiB. `--workers 3` bounds the number of frames rendered concurrently and the x264 frame threads per pool. Zero selects automatic parallelism.

The GLBs ship with this example. To reshape the dragon, edit and run `python3 examples/dragon-at-the-keep/build-dragon.py`. To rebuild the masonry, roof tiles, conifers or mountain ranges, run `python3 examples/dragon-at-the-keep/build-landscape.py`. Both generators use the Python standard library. Camera, materials for the keep, lighting and joint animation live in the three Reel files.

The photographed sky is a tone-mapped JPEG derived from **Kloppenheim 06 (Pure Sky)** by Greg Zaal and Jarod Guest, published under CC0. Reel projects it behind the geometry in both exports. The authored daylight and area light illuminate the scene. [Poly Haven asset](https://polyhaven.com/a/kloppenheim_06_puresky)
