(() => {
  "use strict";

  const root = document.querySelector("#reel-viewer");
  const el = (id) => document.getElementById(id);
  const canvas = el("model");
  const context = canvas.getContext("2d", {alpha: false});
  const cameraEntry = "camera-cutaway.reel";
  const defaults = () => ({yaw: 0, pitch: 0, zoom: 1, cut: 0, section: false, seconds: 0});
  const clamp = (n, min, max) => Math.max(min, Math.min(max, n));
  const signed = (n) => (n > 0 ? "+" : "") + n.toFixed(2);
  const wrap = (n) => ((n + 180) % 360 + 360) % 360 - 180;
  const formatError = (error) => error instanceof Error ? error.message : String(error);
  let view = defaults();
  let cutRange = [-1.7, 1.7];
  let entry = cameraEntry;
  let draftEntry = entry;
  let initialView = {};
  let drafts = Object.create(null);
  let scenes = [];
  let scene = null;
  let selected = null;
  let engine = null;
  let queuedLoad = null;
  let hostProjectRequested = false;
  let frameID = 0;
  let settle = 0;
  let lowResolution = false;
  let dragging = null;
  let viewEventID = 0;
  let lastFrame = null;

  // DOM events work in the same document. For an iframe, the referrer
  // identifies the embedding origin without broadcasting view state.
  let hostOrigin = null;
  if (parent !== window && document.referrer) {
    try {
      const origin = new URL(document.referrer).origin;
      if (origin !== "null") hostOrigin = origin;
    } catch { /* Same-document events remain available. */ }
  }

  function dispatch(type, detail, cancelable = false) {
    const event = new CustomEvent(type, {detail, bubbles: true, composed: true, cancelable});
    const unhandled = root.dispatchEvent(event);
    if (hostOrigin) parent.postMessage({type, detail}, hostOrigin);
    return !unhandled || Boolean(hostOrigin);
  }

  function snapshot() {
    return {
      entry, title: el("model-title").textContent, scene: scene?.name ?? null,
      sceneIndex: scene?.index ?? null, seconds: view.seconds,
      yaw: view.yaw, pitch: view.pitch, zoom: view.zoom,
      cutAxis: "x", cut: view.section ? view.cut : null,
      selected: selected ? {...selected} : null
    };
  }

  function announceView() {
    if (viewEventID) return;
    viewEventID = requestAnimationFrame(() => {
      viewEventID = 0;
      if (scene) dispatch("reel:viewchange", snapshot());
    });
  }

  function status(message) {
    const node = el("canvas-status");
    node.textContent = message;
    node.hidden = !message;
  }

  function choose(pick) {
    selected = pick?.label ? {label: String(pick.label), description: String(pick.description || "")} : null;
    el("component-label").textContent = selected?.label || "Select a component";
    el("component-detail").textContent = selected ? selected.description : "Click a visible part of the model to inspect it.";
    el("component-detail").hidden = Boolean(selected && !selected.description);
    announceView();
  }

  function updateControls() {
    const sectionEnabled = view.section;
    el("exterior").setAttribute("aria-pressed", String(!sectionEnabled));
    el("section").setAttribute("aria-pressed", String(sectionEnabled));
    el("cut-slider").disabled = !sectionEnabled;
    el("cut-slider").value = view.cut;
    el("cut-readout").value = signed(view.cut) + " m";
    el("view-label").textContent = sectionEnabled ? "Section · X ≤ " + signed(view.cut) + " m" : "Exterior";
    el("zoom-level").value = Math.round(view.zoom * 100) + "%";
    el("cut-slider").closest("section").classList.toggle("off", !sectionEnabled);
  }

  function render() {
    frameID = 0;
    if (!engine || !scene) return;
    const rect = canvas.getBoundingClientRect();
    if (!rect.width || !rect.height) return;
    const cap = lowResolution ? 550 : 1150;
    const scale = Math.min(devicePixelRatio || 1, 1.5, cap / Math.max(rect.width, rect.height));
    const width = Math.max(2, Math.round(rect.width * scale));
    const height = Math.max(2, Math.round(rect.height * scale));
    try {
      const rgba = engine.frame(scene.index, width, height, view.seconds, view.yaw, view.pitch, view.zoom, view.section ? view.cut : null);
      if (!(rgba instanceof Uint8ClampedArray) || rgba.length !== width * height * 4) {
        throw new Error(rgba?.error || "The renderer returned an incomplete frame.");
      }
      if (canvas.width !== width) canvas.width = width;
      if (canvas.height !== height) canvas.height = height;
      context.putImageData(new ImageData(rgba, width, height), 0, 0);
      lastFrame = {width, height};
      status("");
    } catch (error) {
      lastFrame = null;
      status(formatError(error));
    }
  }

  function paint(interactive = false) {
    clearTimeout(settle);
    lowResolution = interactive;
    if (!frameID) frameID = requestAnimationFrame(render);
    if (interactive) settle = setTimeout(() => paint(false), 140);
  }

  function changed(interactive = false) {
    updateControls();
    paint(interactive);
    announceView();
  }

  function applyPose(pose) {
    if (Number.isFinite(pose.yaw)) view.yaw = wrap(pose.yaw);
    if (Number.isFinite(pose.pitch)) view.pitch = clamp(pose.pitch, -80, 80);
    if (Number.isFinite(pose.zoom)) view.zoom = clamp(pose.zoom, 0.4, 3.5);
    if (Number.isFinite(pose.seconds)) view.seconds = clamp(pose.seconds, 0, scene?.duration || 0);
    if (pose.cut === null) view.section = false;
    if (Number.isFinite(pose.cut)) {
      view.section = true;
      view.cut = clamp(pose.cut, ...cutRange);
    }
  }

  function setView(pose) {
    if (!scene || !pose) return;
    if (Number.isInteger(pose.sceneIndex)) {
      const next = scenes.find(s => s.index === pose.sceneIndex);
      if (!next) return;
      if (next !== scene) view.seconds = 0;
      scene = next;
      el("scenes").value = next.index;
    }
    applyPose(pose);
    choose(null);
    changed();
  }

  function resetView() {
    view = {...defaults(), cut: clamp(0, ...cutRange)};
    applyPose(initialView);
    choose(null);
    changed();
  }

  function setMode(section) {
    if (view.section === section) return;
    view.section = section;
    choose(null);
    changed();
  }

  function zoom(factor, interactive) {
    view.zoom = clamp(view.zoom * factor, 0.4, 3.5);
    changed(interactive);
  }

  canvas.addEventListener("pointerdown", (event) => {
    if (!scene || dragging || event.button !== 0) return;
    dragging = {id: event.pointerId, x: event.clientX, y: event.clientY, yaw: view.yaw, pitch: view.pitch, moved: false};
    canvas.setPointerCapture(event.pointerId);
  });
  canvas.addEventListener("pointermove", (event) => {
    if (event.pointerId !== dragging?.id) return;
    const dx = event.clientX - dragging.x, dy = event.clientY - dragging.y;
    if (!dragging.moved && Math.hypot(dx, dy) < 4) return;
    dragging.moved = true;
    view.yaw = wrap(dragging.yaw - dx * 0.45);
    view.pitch = clamp(dragging.pitch + dy * 0.35, -80, 80);
    changed(true);
  });
  canvas.addEventListener("pointerup", (event) => {
    if (event.pointerId !== dragging?.id) return;
    const moved = dragging.moved;
    dragging = null;
    canvas.releasePointerCapture(event.pointerId);
    if (moved) {
      paint();
      return;
    }
    if (!lastFrame || !engine) return;
    const rect = canvas.getBoundingClientRect();
    const x = Math.floor((event.clientX - rect.left) * lastFrame.width / rect.width);
    const y = Math.floor((event.clientY - rect.top) * lastFrame.height / rect.height);
    if (x >= 0 && x < lastFrame.width && y >= 0 && y < lastFrame.height) choose(engine.pick(x, y));
  });
  canvas.addEventListener("lostpointercapture", () => {
    if (dragging) {
      dragging = null;
      paint();
    }
  });
  canvas.addEventListener("wheel", (event) => {
    if (!scene) return;
    event.preventDefault();
    const unit = event.deltaMode === 1 ? 16 : event.deltaMode === 2 ? canvas.clientHeight : 1;
    zoom(Math.exp(-event.deltaY * unit * 0.0014), true);
  }, {passive: false});
  canvas.addEventListener("keydown", (event) => {
    if (!scene) return;
    const step = event.shiftKey ? 15 : 5;
    switch (event.key) {
      case "ArrowLeft": view.yaw = wrap(view.yaw - step); break;
      case "ArrowRight": view.yaw = wrap(view.yaw + step); break;
      case "ArrowUp": view.pitch = clamp(view.pitch + step, -80, 80); break;
      case "ArrowDown": view.pitch = clamp(view.pitch - step, -80, 80); break;
      case "+": case "=": zoom(1.15); break;
      case "-": zoom(1 / 1.15); break;
      case "Home": resetView(); break;
      default: return;
    }
    event.preventDefault();
    changed();
  });
  el("exterior").addEventListener("click", () => setMode(false));
  el("section").addEventListener("click", () => setMode(true));
  el("cut-slider").addEventListener("input", (event) => {
    view.cut = Number(event.target.value);
    choose(null);
    changed(true);
  });
  el("zoom-in").addEventListener("click", () => zoom(1.2));
  el("zoom-out").addEventListener("click", () => zoom(1 / 1.2));
  el("reset-view").addEventListener("click", resetView);
  new ResizeObserver(() => paint()).observe(el("stage"));

  function diagnostics(list) {
    const container = el("diagnostics");
    container.replaceChildren();
    for (const problem of list || []) {
      const item = document.createElement("li");
      const button = document.createElement("button");
      const path = problem.file || draftEntry;
      button.type = "button";
      button.textContent = path + ":" + (problem.line || 1) + "  " + problem.message + (problem.hint ? " — " + problem.hint : "");
      button.addEventListener("click", () => {
        if (typeof drafts[path] !== "string") return;
        el("source-file").value = path;
        showFile();
        const editor = el("source-code");
        const lines = editor.value.split("\n");
        const line = clamp((problem.line || 1) - 1, 0, lines.length - 1);
        const offset = lines.slice(0, line).reduce((total, text) => total + text.length + 1, 0);
        editor.focus();
        editor.setSelectionRange(offset, offset + lines[line].length);
        editor.scrollTop = Math.max(0, (line - 3) * parseFloat(getComputedStyle(editor).lineHeight));
      });
      item.append(button);
      container.append(item);
    }
  }

  function showFile() {
    const value = drafts[el("source-file").value] || "";
    if (el("source-code").value !== value) el("source-code").value = value;
  }

  function updateEditor() {
    const list = el("source-file");
    const priorFile = list.value;
    const paths = Object.keys(drafts).filter(path => typeof drafts[path] === "string");
    paths.sort((a,b) => (a === draftEntry ? -1 : b === draftEntry ? 1 : a.localeCompare(b)));
    list.replaceChildren(...paths.map(path => new Option(path, path)));
    list.value = paths.includes(priorFile) ? priorFile : draftEntry;
    showFile();
  }

  function openSource(open, focus = false) {
    el("source-panel").hidden = !open;
    el("source-toggle").setAttribute("aria-expanded", String(open));
    if (open && focus) {
      el("source-panel").scrollIntoView({block: "nearest"});
      el("source-code").focus({preventScroll: true});
    }
  }
  el("source-toggle").addEventListener("click", () => openSource(el("source-panel").hidden, true));
  el("source-file").addEventListener("change", showFile);
  el("source-code").addEventListener("input", (event) => {
    drafts[el("source-file").value] = event.target.value;
    el("source-state").textContent = "Unapplied edits";
  });
  el("source-code").addEventListener("keydown", (event) => {
    if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
      event.preventDefault();
      el("apply").click();
    }
  });

  function loadProject(project, fromEditor = false) {
    if (!engine) {
      queuedLoad = project;
      return;
    }
    const {entry: path, files: provided} = project || {};
    if (typeof path !== "string" || !provided || typeof provided[path] !== "string") {
      status("Provide an entry .reel file and its source text.");
      return;
    }
    let result;
    try {
      result = engine.load(path, provided);
    } catch (error) {
      result = {ok: false, diagnostics: [{file: path, message: formatError(error)}]};
    }
    draftEntry = path;
    drafts = Object.assign(Object.create(null), provided);
    updateEditor();
    diagnostics(result.diagnostics);
    if (!result.ok) {
      dispatch("reel:diagnostics", {entry: path, diagnostics: result.diagnostics});
      el("source-state").textContent = "Fix the source issues and apply again.";
      openSource(true);
      if (!scene) status("The source has an error.");
      return;
    }

    entry = path;
    const oldName = scene?.name;
    scenes = (result.scenes || []).filter(item => item.hasWorld);
    scene = (fromEditor && scenes.find(item => item.name === oldName)) || scenes[0] || null;
    el("scenes").replaceChildren(...scenes.map(s => new Option(s.name, s.index)));
    if (scene) el("scenes").value = scene.index;
    el("scene-control").hidden = scenes.length < 2;
    el("entry-label").textContent = entry;
    el("model-title").textContent = result.title || path.split("/").pop().replace(/\.reel$/i, "");
    canvas.setAttribute("aria-label", el("model-title").textContent + ". Drag to orbit, scroll to zoom, or click a surface to inspect it.");
    document.title = el("model-title").textContent + " · Reel";
    el("source-state").textContent = fromEditor ? "Changes applied" : "Source loaded";
    if (!fromEditor) {
      initialView = project.view || {};
      if (Number.isInteger(initialView.sceneIndex)) {
        scene = scenes.find(s => s.index === initialView.sceneIndex) || scene;
        if (scene) el("scenes").value = scene.index;
      }
      const range = project.cutRange;
      cutRange = Array.isArray(range) && range.length === 2 && range.every(Number.isFinite) && range[0] < range[1] ? [...range] : [-1.7, 1.7];
      el("cut-slider").min = cutRange[0];
      el("cut-slider").max = cutRange[1];
      el("min-cut").textContent = signed(cutRange[0]) + " m";
      el("max-cut").textContent = signed(cutRange[1]) + " m";
      resetView();
    } else {
      choose(null);
      changed();
    }
    if (!scene) {
      context.clearRect(0, 0, canvas.width, canvas.height);
      status("Add a world to a scene to preview its 3D content.");
    }
    dispatch("reel:ready", {...snapshot(), diagnostics: result.diagnostics || []});
  }
  el("apply").addEventListener("click", () => loadProject({entry: draftEntry, files: drafts}, true));
  el("scenes").addEventListener("change", () => {
    scene = scenes.find(item => item.index === Number(el("scenes").value));
    resetView();
  });
  function loadFromHost(project) {
    hostProjectRequested = true;
    loadProject(project);
  }
  root.addEventListener("reel:load", (event) => loadFromHost(event.detail));
  root.addEventListener("reel:setview", (event) => setView(event.detail));
  window.addEventListener("message", (event) => {
    if (!hostOrigin || event.source !== parent || event.origin !== hostOrigin) return;
    if (event.data?.type === "reel:load") loadFromHost(event.data.detail);
    if (event.data?.type === "reel:setview") setView(event.data.detail);
  });

  el("question-form").addEventListener("submit", async (event) => {
    event.preventDefault();
    const question = el("question").value.trim();
    if (!question || !scene) return;
    const detail = {...snapshot(), question};
    const note = el("question-help");
    el("question-copy").hidden = true;
    if (dispatch("reel:question", detail, true)) {
      note.textContent = "Question shared with the host.";
      return;
    }
    const cut = view.section ? "X ≤ " + signed(view.cut) + " m" : "exterior";
    const lines = [question, "Model: " + entry + " · Scene: " + scene.name,
      "View: " + cut + " · Orbit " + view.yaw.toFixed(1) + "°, " + view.pitch.toFixed(1) + "° · Zoom " + el("zoom-level").value];
    if (selected) lines.push("Selected component: " + selected.label, selected.description);
    const text = lines.filter(Boolean).join("\n");
    try {
      await navigator.clipboard.writeText(text);
      note.textContent = "Question and view copied. Paste them into your chat.";
    } catch {
      el("question-copy").value = text;
      el("question-copy").hidden = false;
      el("question-copy").select();
      note.textContent = "Copy this question and view into your chat.";
    }
  });

  async function boot() {
    const go = new Go();
    const response = await fetch("./dist/reel.wasm");
    if (!response.ok) throw new Error("Could not load the Reel renderer (" + response.status + ").");
    const {instance} = await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
    go.run(instance).catch(error => status(formatError(error)));
    engine = globalThis.reelPreview;
    if (!engine) throw new Error("The renderer did not start.");
    if (queuedLoad) {
      loadProject(queuedLoad);
      queuedLoad = null;
      return;
    }
    const source = await fetch("./dist/" + cameraEntry);
    if (!source.ok) throw new Error("Could not load the example .reel source.");
    const text = await source.text();
    if (!hostProjectRequested) loadProject({entry: cameraEntry, files: {[cameraEntry]: text}, view: {cut: 0}});
  }
  boot().catch(error => status(formatError(error)));
})();
