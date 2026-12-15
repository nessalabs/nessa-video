# Composing playable games in Reel

Save plain UTF-8 as a .reel file. Run `bin/reel check demo.reel` and `bin/reel export --web -o demo.html demo.reel`. Two spaces per indent. No JavaScript is needed.

```reel
video "Night ferry"
scene play
  world game=island rules=compose seed=29
    counter fares
    board pier kind=grid map=P.C/.X./C.G hint="Collect both coins and reach the flag"
    when pier.pickup add=fares:1
    when pier.goal need=fares:2 win=true
```

Choose 1–5 boards. Start on the first, free board. Each retains state and has a tab. Give later boards `cost=fares:2` for a one-time payment. A player can enter an affordable board directly. Use a counter earned only through a prerequisite to enforce order. A rule can also switch automatically with `open=market`. Active timers continue on visited boards. Optional world `deadline=60` in seconds starts on the first accepted action.

Both tab entry and automatic entry pay the board cost. To require a specific action before entry, mint a pass in that action and charge the pass at the board. For example, use `when glacier.goal spend=fuel:5 add=trail:1 open=town` with `cost=trail:1` on town. Charging fuel again could leave the player stuck.

Test a winning route, an attempted shortcut and a restart. The checker searches up to 16,384 grid states per map and 8,192 rule states. It reports unreachable events and some routes around objectives. It cannot prove the full game is playable. Use `need=coins:2,letters:1` to require both tasks in a single win rule. Separate win rules allow either to win.

Grid maps need at least two cells and exactly one P. Use up to 9 rows and 9 columns. Separate equal-width rows with /. A single row (`map=PCG`) or column (`map=P/C/G`) works too. Use . for floor and X for walls. Arrow keys or adjacent taps walk. Optional `lives=3 moves=40` per grid. One life and unlimited moves by default.

| Tile | Behavior and event |
|---|---|
| C | One-use coin, pickup |
| K D | Key, locked door consumes a key, key and unlock |
| B O | Push a crate onto floor or pad, push and pad. Re-entering a pad counts again. |
| S H | Save position, hazard costs life, checkpoint and hurt |
| F T | Carry letters, drop one at a mailbox, take and deliver |
| ^ v < > | Sentries turn clockwise after each move or wait. Beams cause hurt. |
| G | Reusable flag, goal on entry. It only wins with a rule. |

Other boards use `board market kind=shop target=10`. Available kinds and targets are shop (income), build (connected buildings, 1–12), boxes (parked crates, 1–3), match (cleared gems), cards and tactics (score against rival), carry (goals), stealth (keys, 1–3), delivery (parcels), rhythm (correct taps), waves (survived waves). Omit target for default difficulty. Each preset supplies a layout and controls. Each board can have a short quoted hint.

- Use lowercase unique names up to 24 characters, starting with a letter, then letters, digits or hyphens.
- `counter fuel start=2` declares an integer, default 0. Up to five counters.
- `when market.point add=fuel:1` fires per new high score unit. Presets emit win or fail once and then freeze. Every board emits move on accepted input. Grid uses tile events and fail on exhaustion. Use `when pier.fail fail=true` to end the whole game. Otherwise the player can still switch boards. No undo in composed games.
- `action sail spend=fuel:2 open=harbor` adds a button. `timer tide every=3 add=fuel:1` repeats every 3 seconds of play. Up to four buttons, four timers (0.25–300 seconds), 40 when rules.
- Each rule, action or timer can combine one each of need, spend, add, open, cue and one outcome (win=true or fail=true). Use positive whole amounts like need=fuel:4. Need checks without consuming. Require several counters together with `need=keys:1,coins:2`. Separate win handlers provide alternative ways to win. The engine checks need, spends, adds, then pays first entry atomically. Unaffordable effects do nothing. Handlers run in source order. Include a reachable win. Use cues such as chime, pickup, click, boost or checkpoint.
- Agents use `reelGame.observe()`, `reelGame.reset()` and `reelGame.act(action)`. Actions are up, down, left, right, use, zero-based tile index, open:market or do:sail. Observe exposes active board, counters, events, cells, actions, won and failed.

## 3D games

Use `world game=island seed=7 hint="Tell players what to do"` or choose meadow, sunset, arena or city. Omit rules=compose in 3D. Place exactly one `asset cloud-pilot role=player at=0,0,8`. Coordinates are x,y,z. All the counter, timer, action and board declarations above work here. Add a win rule. The implicit first board is world. A 3D event can grant a pass and open a board in one rule. The tab uses the same price. For example, these children under an island world with a player and a collectible let the player earn a puzzle and use its reward.

```reel
    counter pass
    counter seal
    board vault kind=grid map=P.X/..G cost=pass:1 hint="Reach the flag"
    when world.pickup add=pass:1 open=vault
    when vault.goal add=seal:1 open=world
    when world.jump need=seal:1 win=true
```

Board play pauses 3D movement. Timers continue. Players can leave early and resume. Buttons work on boards too, so use a 3D event for the final step if returning matters. To test in Chrome, read `reelGame.observe().rules` (active, counters, events, won, failed), use `reelGame.actBoard("right")` or a cell index, `reelGame.action("sail")` for a custom action, and `reelGame.reset()`. Input methods live on window.reelGame. Let simulation frames pass between movement commands.

### Testing the full loop

- All modes accept `reelGame.act("open:vault")` or `reelGame.actBoard("open:vault")` for a board command in 3D. Use `reelGame.actBoard("right")` or `reelGame.actBoard(15)` to place on a board. For build, plots 15 then 16 connect to the starting hut. Read `reelGame.observe().rules.active` and `.rules.counters` in 3D. Wait for state changes between inputs.
- An auto-open rule already paid the board cost. Check the active board, expect a spent pass to be zero, and use a separate reward for clearing the board. A board can be left early. A player can re-enter for free. Verify that skipping the puzzle cannot win. Put need and reward on the same rule.
- Use `guard world.pickup need=seal:1` to keep a collectible available until the puzzle is solved. A guard gates the actual interaction. A need on a when rule gates only that rule's effects. Guard supports pickup and finish in traversal, pickup and delivered in city. Require all puzzle steps before granting a reward. Make sure walls prevent walking around locked doors.
- For traversal jump use `reelGame.act(0,{jump:true})` then `reelGame.act(0,{})`. In city use `reelGame.control("jump")`. In arena press F to take off, wait for height, then F to land. Use event names exactly as listed. Flight-only games need no targets. A city without delivery events needs no parcel.

### City

Use `game=city`. Events are drive, exit, talk, pickup, drop, delivered, dispatch, stopped, jump, cast, hit, hurt and impact. A delivery mission needs both `asset master-tape role=parcel id=tape at=0,0,7` and `asset studio-sign role=delivery id=studio at=0,0,1`. Use F near the parcel and again near the destination. For a car use `asset rally-car role=car id=cab at=2,0,8`. E enters and exits. Space jumps on foot. Agents use `reelGame.control("parcel")`, "jump" or "use", and `reelGame.act({x:0,z:-1})` then `reelGame.act({})` to stop. Stay along the street x=0.

### Arena

Use `game=arena`. Events are takeoff, land, move, target, complete and cast. F toggles flight, Space rises, Shift descends, WASD moves. Wait until airborne before landing. Movement begins with a nonzero direction. For targets use `asset prism-gem role=target id=sun at=0,1,3`. For agent input use `reelGame.act({toggle:true})` once, then `reelGame.act({rise:1})` or `reelGame.act({x:0,z:-1})`, then `reelGame.act({})` to stop.

### Traversal

In island, meadow or sunset use a player asset and place objects. Counters, buttons and timers work as above. Use `when world.pickup add=coins:1`. Events are jump, glide, pickup, checkpoint, drive, ladder, swing, release, impact, recover, lap, finish (gate), complete (normal course goals met). Add a win rule. Use `reelGame.intent(0,"goTo",{x:0,z:3})` for navigation. Use `reelGame.action('sail')` for custom buttons. Movement uses `reelGame.act(0,{forward:true})`, pass {} to stop. Agent observations include rules. Coordinates in metres, forward decreases Z.

```reel
video "Toll"
scene play
  world game=island deadline=40
    asset cloud-pilot at=0,0,8
    asset collectible-star at=0,1,3
    counter coins
    when world.pickup add=coins:1
    action pay spend=coins:1 win=true
```

## Portable 3D movement and preflight

For island, meadow, sunset, city and arena place `moves=jump,glide,flight,dash` on the world line or select just the abilities you need. Omission retains the environment's traditional movement. Add `ability flight climb=7 ceiling=12 speed=10` under a world with flight for optional tuning. Walking remains available. X dashes while moving, Space jumps or ascends, F toggles flight, Shift descends, G glides while falling. In a flight-enabled city use P for parcels. E enters and exits cars.

The same agent input works across those five worlds. Use `reelGame.act({x:0,z:-1,dash:true})` for a forward dash, `reelGame.act({jump:true,glide:true})` to jump then glide, or `reelGame.act({toggle:true})` for a flight toggle. These are held controls. Send `reelGame.act({})` and allow a frame before repeating. Toggle off and wait for land to touch down. Dash lasts 0.17 seconds and has a 0.8 second cooldown. Events are world.move on motion input starting, world.jump on launch, world.glide on opening during descent, world.dash on a moving dash, world.takeoff and world.land. A jump also generates land. An input that opens a puzzle freezes the world until return, possibly in midair.

Use this pattern inside an exported Playwright test driver. Wait for events instead of guessing frame times.

```js
const input = k => page.evaluate(k => reelGame.act(k), k)
const waitBoard = b => page.waitForFunction(b => reelGame.observe().rules.active === b, b)
const waitEvent = e => page.waitForFunction(e => reelGame.observe().rules.events.includes(e), e)
await input({toggle:true})
await waitEvent('world.takeoff')
await input({})
```

Check the exact order in the brief. Entry consumes a pass once. Give completion a different counter. Require a crate pad with the pad event, not a nearby flag. Require both coins on the goal rule. A key and door need walls so no route goes around them. Make the hint match the controls. The checker searches finite grid states, counter balances and event order. Inspect shortcut warnings even if export succeeds. It cannot read the brief or guarantee a route in 3D.
