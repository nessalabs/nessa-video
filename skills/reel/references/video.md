# Prepare a video clip

Run from the script directory. Homebrew installs FFmpeg for conversion.
For direct builds install FFmpeg separately. A prepared movie plays offline with Reel
alone. Use `reel elevenlabs login` to sign in for generation. The Homebrew
build includes the official CLI. Direct builds look for `elevenlabs` on PATH.

## Directing a model with a 3D reference

When the provider accepts video references, describe what each input controls. Use the portrait for identity, a set still for materials and lighting, and the Reel clip for blocking. Example direction for a running shot follows.

> Use the 3D clip as a loose storyboard. Preserve camera angle, camera movement, framing, screen direction, destination and the order of events. Rebuild the performance as live action. Let the runner shift weight forward, push off, accelerate with alternating arm swing, plant each foot without sliding and absorb each landing through the knees and hips. Keep the gaze on the destination. Let timing between beats breathe. Disregard stiff poses, exact joint angles, mesh proportions and animation artifacts. Match the portrait throughout.

Give each shot its own concrete action and ending pose. Reuse the same identity and location references. Prefer cuts at changes of camera angle. Compare the last and first frames across each cut for gaze, foot phase, props, lighting and direction. The text prompt commands below do not attach a storyboard automatically.

## Google video

Homebrew includes Google's [gemini-api CLI](https://aistudio.google.com/docs/cli.md).
For direct builds install it on PATH. Each user supplies their own AI Studio
key through Google's interactive login or the `GEMINI_API_KEY` environment
variable. Keep keys out of command arguments, scripts and version control.

```sh
reel google api set
reel google api status
reel google video --text "A clay sphere rolling across a wood table" --dry-run
```

Set opens Google's login, which prefers the OS keychain and can fall back to
Google's config file. Login can replace existing Google CLI credentials.
Status reports sources only. `reel google api unset` runs Google's shared
`gemini-api auth logout`. It leaves environment variables intact.

The default is `gemini-omni-1.2-flash` (3 to 15 seconds, default 4).
Google stores the interaction for background processing. The original MP4
may contain audio. Reel plays only the frames.

For [Veo on Google Cloud](https://docs.cloud.google.com/gemini/platform/models/video/generate-videos-from-text),
enable the Vertex AI API on a billing-enabled project and configure application
default credentials, for example with `gcloud auth application-default login`.
Reel uses the Google Gen AI Go SDK in us-central1. Supply `--project` or
`GOOGLE_CLOUD_PROJECT`. The two Veo models below support 4, 6 or 8 seconds.

```sh
reel google video --model veo-3.1-fast-generate-001 --project my-project --text "A rolling ball" --dry-run
```

Both paths support `--aspect 9:16` or `16:9`. Only remove `--dry-run` with
approval to send the prompt and incur API charges. Check API billing and
applicable Cloud credits first. Google One Flow credits do not pay API bills.

## ElevenLabs generation and local import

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
submission was uncertain. Check provider history before removing that
marker. If the process was killed, confirm no preparation is active before
removing its leftover `.pending` directory.

Use short MP4s up to 128 MiB and 15 seconds. Reel prepares 24 fps Motion JPEG
at up to 1280×720 or 720×1280 without upscaling. Keep all distinct prepared
movies in a script within 96 MiB combined. Check a still near the start and
end and inspect the exported movie at playback speed.
