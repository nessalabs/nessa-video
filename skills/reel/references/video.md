# Prepare a video clip

Run from the script directory. Install FFmpeg for the one-time conversion
(`brew install ffmpeg` on macOS). A prepared movie plays offline with Reel
alone. Use `reel elevenlabs login` to sign in for generation. The Homebrew
build includes the official CLI. Direct builds look for `elevenlabs` on PATH.

## Generate or import

Preview the outbound prompt and settings locally first. Dry runs spend no
credits and create no files.

```sh
reel elevenlabs video --text "A clay sphere rolling across a wood table" --seconds 4 --dry-run
```

Only remove `--dry-run` when the user wants to send the prompt and spend
credits. Never put credentials in the prompt. It is stored with the clip.
The default is Veo 3.1 Fast, four seconds, landscape. Reel requests silent
output. Use `--aspect 9:16` for portrait or `16:9` for landscape.

| `--model` | `--seconds` |
| --- | --- |
| `veo-3.1-fast-generate-001`, `veo-3.1-generate-001` | 4, 6 or 8 |
| `bytedance-seedance-v2`, `bytedance-seedance-v2-fast` | 4 through 15 |

To prepare your own MP4 without a provider call, use this instead.

```sh
reel elevenlabs video --file take.mp4
```

## Use the returned path

Copy the exact JSON `path` into `file=` below. Replace the example path.
Set the scene duration explicitly. The actual playback length in seconds
is `frames / fps`. Use the original MP4 at `original` for other editors.

```reel
video "Contact"
  size 1280x720 fps 24
scene roll 4s
  movie #take file="movies/example/clip.mjpeg" w=960 enter=none
  say "Watch where the sphere touches the table."
```

A movie participates in normal layout and focus. A single width or height
preserves aspect ratio. Set `at=500ms` to leave its space empty until that
scene time. Each scene starts the clip from the beginning. The last frame
holds unless `loop=true`. Cuts trim playback. Use `clear` in the next
scene to remove carried elements. Add narration and [local WAV cues](audio.md)
separately. Source audio is never mixed into the movie.

## Retry and reuse

Keep the generated directory together. Its `source.json` records inputs,
provider, job ID, frame count and digests. Signed links stay out of it.
Running the same command verifies and reuses both files offline. Use a
different project-relative `--dir` for a fresh take. Only the Motion JPEG
file is required for rendering.

Reel waits up to 20 minutes. A saved `.job` lets the same command resume
polling or downloading without a new submission. An empty job marker means
submission was uncertain. Check ElevenLabs history before removing that
marker. If the process was killed, confirm no preparation is active before
removing its leftover `.pending` directory.

Use short MP4s up to 128 MiB and 15 seconds. Reel prepares 24 fps Motion JPEG
at up to 1280×720 or 720×1280 without upscaling. Keep all distinct prepared
movies in a script within 96 MiB combined. Check a still near the start and
end and inspect the exported movie at playback speed.
