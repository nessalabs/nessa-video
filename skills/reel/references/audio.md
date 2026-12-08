# Narrate a Reel

Set a voice under `video` and add a `say` line when the corresponding visual appears. The release binary synthesizes English narration locally with Phonon in the Micah voice, and also carries Harper. The narrated MP4 carries a mono 24 kHz AAC track.

```text
video "Intake stroke"
  size 1280x720 fps 30
  voice phonon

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
