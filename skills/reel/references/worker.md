# Persistent Metal movie worker

Use `reel worker` on macOS with a cgo build to render several silent 3D movies in one local process. Use the same scripts as `reel render --backend metal-video`. Each scene needs a world and an explicit duration covering a whole number of frames. Leave out narration, overlays and steps.

Save this as `scene.reel`.

```reel
video "Box"
  size 640x360 fps 24
scene box 1s
  world style=clay
    box
```

Start the worker once. Send one JSON object per line to stdin and read one JSON reply per line from stdout in request order. Flush each request when driving the process over a pipe. Close stdin to finish.

```sh
reel worker <<'JOBS'
{"id":"1","file":"scene.reel","out":"results/a.mp4"}
{"id":"2","file":"scene.reel","out":"results/b.mp4"}
JOBS
```

Paths are relative to the worker's working directory. Imports and assets resolve relative to their scripts. The worker creates output directories and atomically replaces the destination after encoding succeeds. Use trusted input only. Requests can read and replace local files.

A successful reply looks like this. Timings vary by machine.

```json
{"id":"2","ok":true,"out":"results/b.mp4","cache":"hit","frames":24,"setup_ms":0.12,"total_ms":94.2}
```

The optional string `id` is echoed back. Check `ok` on every reply. A failed request returns `ok:false` and an `error` string. The worker continues with the next line. Startup and stream errors go to stderr and terminate the process.

`setup_ms` measures reading and preparing the scene. `total_ms` includes setup, rendering, encoding and publishing the file. The worker keeps the most recently compiled packet in memory. Matching source and SHA-256 checked dependencies give a `hit`. External scripts must also match the source directory. A fresh compilation reports `external` for file dependencies or `miss` for self-contained scripts. `off` means no packet was selected. Every successful request renders a fresh MP4.
