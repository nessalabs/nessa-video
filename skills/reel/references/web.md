# Put a Reel model in an agent conversation

Build the same Go scene resolver and triangle renderer for the browser with Go's WebAssembly target. From the repository root:

```sh
make web
python3 -m http.server 8715 --bind 127.0.0.1 --directory web
```

For a prebuilt bundle, extract it and run the server from the extracted directory with `--directory .`. Open http://127.0.0.1:8715/. To host the inspector, serve the contents of `web/`, including the generated `dist/`, from one static HTTP origin. Brotli or gzip compression reduces the initial WASM download. The browser previews 3D worlds. The native CLI exports stills and MP4s with the full 2D, caption and audio pipeline.

## Author an inspectable model

Give the part you want someone to click actual geometry inside the housing. Model separate surfaces for the shell, lens elements, diaphragm and sensor. A cut retains geometry at world X ≤ the chosen value and opens the crossing surfaces. Each mesh or primitive can identify itself and explain its function.

```text
sphere at=0,0,0.2 scale=0.83,0.83,0.18 color=#6CB9B1 inspect="Rear element" description="This group helps focus the image onto the sensor."
```

The built-in camera is a schematic. Glass uses opaque colors so each element is visible. Selecting the nearest visible surface returns its authored label and description. Drag to orbit, scroll to zoom or move the slider to look deeper. The viewer draws at lower resolution during a drag and refines the frame after release.

## Connect your chat host

Place the viewer in an iframe where the model should appear, alongside the agent's question. Send source text and assets as an in-memory file map. Keys are project paths. File contents are strings or Uint8Array values. Imports resolve relative to their owning file. Keep a referrer that identifies the embedding origin for iframe messaging.

```js
const panel = document.querySelector("iframe");
const origin = new URL(panel.src).origin;
panel.addEventListener("load", () => {
  panel.contentWindow.postMessage({
    type: "reel:load",
    detail: {
      entry: "camera.reel", files: { "camera.reel": source },
      cutRange: [-1.7, 1.7], view: { cut: 0, seconds: 0 }
    }
  }, origin);
});

window.addEventListener("message", event => {
  if (event.origin !== origin || event.source !== panel.contentWindow) return;
  if (event.data?.type === "reel:question") {
    // Your host sends this small payload to its agent.
    onQuestion(event.data.detail);
  }
});
```

The payload contains the question, selected label and description, entry file, scene, seconds, orbit angles, zoom and section plane. `reel:ready` acknowledges a compiled project. `reel:diagnostics` reports a failed compilation with the file, line, column and correction hints. `reel:viewchange` reports interaction state. To display the agent's suggested view, send `reel:setview` with any of `sceneIndex`, `seconds`, `yaw`, `pitch`, `zoom`, and `cut`. A numeric cut enables the section and `cut: null` shows the exterior. The same event names work as DOM CustomEvents on `#reel-viewer` when embedding in one document.

For an agent building the source, run `reel 3d --help` to find the text layout inspector and draft export commands. Keep the model source and its revision in the host conversation so the agent can relate interaction events to the correct geometry.
