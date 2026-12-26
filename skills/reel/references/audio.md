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

## Local sound effects and ambience in MP4

Put your files beside the script or in a subdirectory. The movie renderer reads 16-bit little-endian PCM WAV, mono or stereo, at 8–96 kHz. Use 24 kHz for the closest match. It averages stereo channels and linearly interpolates other rates to mono 24 kHz. For high-frequency recordings, low-pass before downsampling.

```text
scene response 3s
  box #api "Server"
  pulse #api at=1s mark-start=arrival
  sound "click.wav" at=@arrival
  sound "room.wav" gain=0.2 loop=true across=true for=4s fade-in=50ms fade-out=200ms
scene done 2s
  focus #api
```

A sound starts at scene time zero unless timed. A named cue follows the final speech-adjusted timeline. A one-shot ends at EOF. Loops repeat without expanding the source. Both trim at the cut unless `across=true`, and always stop at the movie end. Use `for` to cap the playing time. Linear fades apply to the complete trimmed interval, including all repeats. Gain is a linear multiplier from 0 to 4. The combined track is attenuated uniformly only if its sample peak exceeds −1 dBFS before AAC encoding. The decoded regression allows two 1024-sample AAC frames (85.4 ms) for codec delay and padding.

Each render reads a path once, up to 32 MiB per WAV, 64 MiB total and 4096 cues. Movies with sound effects can last up to 30 minutes. The mixer uses 6 bytes per output sample for the accumulator and PCM result, about 8.24 MiB per minute, plus source files, speech and encoder buffers. `--mute` skips all voice and effect loading. Use regular CPU or Metal movie export. Browser games and floating model playback retain their own audio paths.

## Prepare an effect once

Run from the script directory. For an existing recording you can use its
relative path directly, or copy it into a reusable folder with a digest
and a record of where it came from.

```sh
reel elevenlabs prepare --file recordings/latch.wav --rights "Recorded by the project team"
reel elevenlabs prepare --text "A short mechanical latch click" --seconds 1 --dry-run
```

A dry run reports JSON locally. To generate a new effect, sign in with
`reel elevenlabs login` or supply `ELEVENLABS_API_KEY` in the environment.
Only run the next command when the user wants to send the brief to
ElevenLabs and spend credits.

```sh
reel elevenlabs prepare --text "A short mechanical latch click" --seconds 1
```

Use `--loop` to request seamless audio, `--model` to choose
`eleven_text_to_sound_v2` or `eleven_text_to_sound_v3`, and `--seconds`
for 0.5–30 seconds. Omit the duration for automatic timing. Generation
requests 24 kHz WAV. A loopable recording still needs `loop=true` to repeat
in the movie.

Use the returned JSON `path` in a sound step, for example in place of
`click.wav` above. Keep the WAV and adjacent `source.json` with the project.
The record includes the brief or source path, settings, provider version,
SHA-256 and declared rights. Unknown rights require review before sharing.
Avoid secrets in the brief or filenames. Rendering uses only the local WAV.

Repeat preparation with the same inputs to verify and reuse the saved
bytes offline, even after a CLI upgrade. Changing the brief selects a
different directory. Use `--dir alternate` for another take without
overwriting the first. A failed or interrupted request never retries
automatically. Check account usage before trying again.

The Homebrew formula installs the official CLI privately. Other builds
look for `elevenlabs` on PATH (tested with 1.21.0). Install it separately
with `brew install elevenlabs/tap/elevenlabs` when needed.
