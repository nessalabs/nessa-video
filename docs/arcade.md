# Reel Arcade

Use a board preset for a short 2D game. The world supplies the board and player. Choose a target and optional deadline, then change only the sounds you care about.

```reel
video "Depot"
scene play
  world game=island rules=boxes seed=29 target=2 cues=finish:chime
```

Run `reel export --web -o play.html examples/boxes.reel`. Open the self-contained file. Click or tap cells, use arrows or WASD in directional games, Space for the main action, Z for undo where offered and R to retry. The timer starts on an accepted action. A hidden tab pauses the board clock. Restart restores the seed. A local agent calls `reelGame.observe()`, `reelGame.act(action)` and `reelGame.reset()`. An action can be a zero-based cell index in row-major order, a direction, `use` or `undo`. The game returns false on refusal. Observe after an action to read status, progress, cells and outcome. For example, in the default build example, play cells 15, 16 and 17.

| Example | What target counts | What the game exercises |
| --- | --- | --- |
| [Boxes](../examples/boxes.reel) | 1–3 parked boxes | Atomic push, walls and undo |
| [Match](../examples/match.reel) | Gems cleared | Adjacent swaps, bounded cascades and stable refill |
| [Tactics](../examples/tactics.reel) | Points | Adjacent claims, bot turns and a full-board result |
| [Cards](../examples/cards.reel) | Points | Private hands, costs, discard, redraw and a rival |
| [Shop](../examples/shop.reel) | Income earned | Timed production and wallet balance |
| [Build](../examples/build.reel) | 1–12 buildings | Connected footprints, purchases and refunds |
| [Rhythm](../examples/rhythm.reel) | Correct taps | Four count-in clicks, 100 BPM, ±150 ms window |
| [Stealth](../examples/stealth.reel) | 1–3 keys | Sight lines, cover, alert and exit |
| [Waves](../examples/waves.reel) | Waves survived | Timed spawns and a six-object cap |
| [Carry](../examples/carry.reel) | Goals | Possession, passing, tackling and kickoff |
| [Delivery](../examples/delivery.reel) | Parcels delivered | Carrying, returning to depot and a deadline |

## 3D courses

[Gate Run](../examples/gate-run.reel) uses two named gates. Press E to enter the car, drive forward through blue and reverse through gold. Repeat to finish. [Ledge Run](../examples/ledge-run.reel) saves progress on landing. Jump to blue, mint and gold in order. Red strips cost a life. Release held movement after recovery.

For island, meadow and sunset traversal, `route` lists IDs of gates, platforms or pickups. Checkpoints save a landing per actor. The team shares route progress and lives. Gate direction uses the previous route point and the thin axis of the gate bounds. For a scene with a car the finish requires driving. The optional deadline is in seconds. The passive buddy cannot advance the course.

## Sound and export

The Go resolver validates the world and stores settings in GameConfig. The web exporter embeds a prebuilt JavaScript runtime. Boards skip geometry and Three.js. The 3D runtime unpacks meshes, binds the controls and runs physics locally. The separate catalog viewer uses a WebAssembly module to preview movement.

The shared browser audio player starts on a gesture. Cues are synthesized, so the games need no audio downloads. A soft contact damps metallic ringing. Harder wood contacts can add a crack. Set `surface=wood` on an asset to override inference. Set `impacts=rally-car+cloud-pilot:mute,metal+wood:knock` on a traversal or city world to override pairs. Exact asset pairs take priority over mixed asset and material pairs, then material pairs. Changing operand order preserves the result. See the [authoring reference](../skills/reel/references/assets.md) for cues.

## Scope

These examples exercise the thirteen partial or missing briefs in the [original inventory](game-primitives.md). Each board has a dedicated preset using a shared clock, input interface, audio and renderer. Grid, turns, wallets, visibility and spawning helpers are reusable in JavaScript. [Composition](../skills/reel/references/composition.md) lets authors combine boards, draw custom tile maps, and connect events with counters, actions and timers. See the [six-game Luna trial](luna-composition.md). Arbitrary mixing of board internals, durable saves, full positional acoustics, custom audio recordings and networked board play are outside this version. Preset tests establish behavior for selected seeds. A percentage of all games still needs a representative evaluation.

Run `npm run build` in `cmd/reel/walk` after JavaScript changes, then `make dev` from the repository root. Run `node --test rules/test-*.mjs test-route.mjs` from the same walk directory.

See the [3D composition trials](luna-3d.md) for embedded board support, first-attempt results and remaining limitations.

[Portable movement and validation results](luna-movement.md) cover the subsequent trials.

## Build the local arcade

From the repository root run `make dev`, then `node arcade/build.mjs`. Open `out/arcade/index.html`. The source for each linked game is the matching file under examples.

For browser checks run `cd arcade && npm install && npx playwright install chromium && node test.mjs`. This plays the nine short 3D missions and verifies reset. Pass a single example stem such as `trial-worldexpo` to test just one. The automatic driver follows simple declared objectives through public controls. It assumes a clear path to city interactions. A win does not establish whether the game matches its written brief.
