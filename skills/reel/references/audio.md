# Narrate a Reel

Set a voice under `video` and add a `say` line when the corresponding visual appears. The release binary synthesizes English narration locally with Phonon and the Harper voice. The narrated MP4 carries a mono 24 kHz AAC track.

To add a score or recorded sound, pass `--audio path/to/music.wav` to `reel render`. Both native and Cycles exports accept mono or stereo signed 16-bit PCM WAV files at standard AAC sample rates, including 44.1 and 48 kHz. The track begins at frame zero, keeps its channels and sample rate, and is trimmed or padded to the video duration. If the script also speaks, Reel mixes its narration into the score. `--mute` skips synthesized narration and keeps an explicitly supplied soundtrack.

```sh
reel render --renderer cycles --audio examples/music-box/score.wav -o music-box.mp4 examples/music-box-blue.reel
```

```text
video "Intake stroke"
  size 1280x720 fps 30
  voice phonon Harper

scene intake 8s
  world style=clay
    camera eye=3,2,5 target=0,0,0
    cylinder
  say "Intake stroke" speak="The intake valve opens as the piston moves down."
```

`say` speaks its displayed text by default. Use `speak=` for a separate spoken explanation under a short heading. A scene grows to fit its spoken lines. Use `at=2s` on a line to delay its start within the scene.

```sh
reel render -o engine.mp4 examples/four-stroke-engine.reel
reel float examples/four-stroke-engine.reel
reel check --timeline examples/four-stroke-engine.reel
```

The first render stores the speech by voice, settings, and text. After rendering, `reel check --timeline` reads exact line lengths from that cache. Changing the camera, materials, or geometry reuses the recorded lines.

On macOS, `reel float` plays the 3D worlds and their narration in a transparent window. Space pauses both. Esc dismisses the window and stops the voice. Playback closes at the end of the timeline. Use `--timeout 12s` to set an earlier deadline, including while paused, or `--mute` for a silent preview.

In a source checkout, run `make build` to synthesize new lines with the bundled voice. Prefix commands with `./bin/` to use that build. The faster `make dev` build can export speech already in the cache. Use `reel render --mute` for a silent edit.
