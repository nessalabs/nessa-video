# Models and motion

For games, run `reel assets --game player car star parcel delivery`. Each query accepts a role, model name or alias and returns one world child. Use the printed model name in Reel. Add `at=x,y,z` before any trailing world comment. For example, `delivery` gives `asset mailbox role=delivery # game=city` and `delivery-van` gives a drivable vehicle.

Run `reel assets` for all alpha names, `reel assets --json chair` for placement data, `reel assets --source sofa` for editable code or `reel assets --scene sofa` for a complete framed example.

```reel
video "Small room"
scene demo 3s
  world style=clay
    asset sofa seats=2 tint=#358572 accent=#F7CC72
    asset bed width=1.1 pillows=1 at=2,0,0
    motion walk steps=6 stride=.45
      asset trail-adventurer at=-1.5,0,0
    camera eye=3,2,6 target=0,.8,0
```

Assets are ordinary typed parts. For explicit names use `import { sofa, bed } from "reel:alpha/home.reel"` before video, followed by `use sofa` in the world. Shared geometry is cached by resolved parameters. Use `on`, `attach`, `offset` and `id` for placement. Stay within useful proportions. Use pillows=0 for a single seat, 1 or 2 for larger sofas.

Motion profiles move a group along local +Z. Times are seconds. Add start, at or rotate on motion itself. Heroes have matching arm, hand, leg and foot labels. A rigid object moves as a whole. Use CPU for animated placements and time-selected static exports for GLB. See examples/asset-motion.reel and examples/sunskip.reel.

## Animate a full humanoid

Prefer `motion human.NAME` for a rigged character. Use `human.sequence` with child motions for a continuous shot. The [action list and marks](../../../docs/humanoid.md#human-actions) cover vault, precision-jump, backflip, karate, taekwondo, shoot, archery, salsa, salsa-follow, embrace, slow-dance and the six reactions joy, sadness, fear, anger, surprise and affection.

Use `motion human.talk emotion=joy` with `asset performer` as its child and a scene-level `say "Welcome home."` to speak. Put `voice phonon` under video. Use one speaker per scene. See the [dialogue example](../../../examples/talking.reel) and [face guide](../../../docs/face.md).

Use `asset mannequin` for a 55-joint character. See [the three-height example](../../../examples/humanoid.reel) and [rig design and references](../../../docs/humanoid.md). The other human assets use the simpler leg rig described below.

```reel
video "Landing"
scene take 2s
  world style=clay
    camera eye=-3,1.4,4 target=0,1.2,0 fov=32
    motion jump stature=1.75 height=.36 duration=1.55 start=.15
      asset mannequin
```

For one action, place the character directly under its motion. Walk, jog and run accept the gait controls below. Jump accepts height, distance and duration. Breathe, wave, punch and drink accept duration. Use lowercase names. Set `stature` in metres to scale the standing rig, stride, travel and held items together. Leave it out for native model units. Place and rotate the actor on the motion line. The old short limb names and the humanoid names belong to separate rigs.

For continuous shots, use [motion sequence](../../../docs/humanoid.md#continuous-shots). Put one rig and 2–32 child motion lines under the sequence. Set placement and start on the parent. Child timings add, and `blend=.32` smooths joins while retaining the foot paths. Copy [Passage](../../../examples/passage.reel) for stairs, listening, peeking, walking, pushing a door and running. Use `push-door` to clear the path ahead. Keep the panel poses synchronized with the hand.

For quick blocking, use `motion point`, `listen`, `peek`, `sit`, `eat`, `open-door`, `open-cabinet` or `high-five` with optional `duration` and `start`. Use `motion stairs-up steps=4 rise=.17 tread=.30 duration=3` or `stairs-down` for a flight. The actor follows preset marks. Stage furniture, animate hinged panels separately and match the other actor’s timing. Copy the [working scenes](../../../examples/blocking.reel) and [contact dimensions](../../../docs/humanoid.md#blocking-interactions). Preview the grasp, bite or palm contact after changing scale or rig.

For a fast escape, use `motion run style=chase steps=24 glance=2.2` with `asset mannequin` or another humanoid. The optional glance begins 2.2 seconds after motion starts. The head turns first, followed by the shoulders. The stride continues straight. For a running start cut into the shot after the first step. See [chase timing](../../../docs/humanoid.md#foot-chases).

For custom characters, use `reel assets --source mannequin` to see the binding pattern. Set `joint=rightHand` on an additional part in its standing position to move it with the wrist. Omit pivot on accessories so they share the hand pivot. A drink action assumes the example cup geometry in the rig guide. Preview the grip and contact if you change the prop or the actor's proportions.

## Block a human performance

Start with `asset human`, `asset human-courier` or `asset human-guard`. Swap the child without rewriting the action. See [rigged-run.reel](../../../examples/rigged-run.reel).

```reel
video "Crossing"
scene street 4s
  world
    camera eye=0,1.5,7 target=0,1,0
    motion jog at=-2,0,0 rotate=0,90,0 start=.5 steps=8 stride=.5 cadence=2 end-cadence=3
      asset human tint=#885599
```

Use `walk`, `jog` or `run`. Distance is steps × stride in metres. Cadence is steps per second. A positive end-cadence ramps the rate linearly over time, so this jog takes 8 / 2.5 = 3.2 seconds. Omit it or set it to zero for constant speed. Adjust bob for pelvis movement and lift for foot clearance. Articulated jogs and runs tilt the torso over the hips and raise the heel in swing. For a brisk run, start near three steps per second and adjust stride to cover the shot. Keep elbows bent in the model and check the gaze after the torso leans forward.

For a custom character, combine `asset human-legs` with a torso whose hips sit at y=.96. Bind each arm as a unit, for example `use sleeve at=.23,1.44,0 joint=left-arm pivot=0,0,0` when the sleeve origin is the shoulder. Include the hand and any held prop inside that part. Surface inspection labels remain available.

To replace the legs, bind each side's leg, shin and foot on separate sibling placements. Use `joint=left-leg` at the hip, `joint=left-shin` at the knee and `joint=left-foot` at the ankle, then repeat on the right. Each pivot is in the placed part's own coordinates. A shin joint requires explicit pivots for all six placements. Keep the bind pose upright facing +Z with knees straight or bending forward. Rotate the motion to change heading. The solver works in the YZ plane on flat ground. Shorten stride if reach fails. Rigs without shin joints retain rigid foot motion and can infer pivots from combined bounds.

Run `reel review --world -o review examples/rigged-run.reel` for framing and `reel still --at 1.6 -o stride.png examples/rigged-run.reel` to inspect a stride. Check several contact frames before exporting. For authored gestures see [reusable clips](3d.md#reuse-a-motion-clip).

## Compose world rules and part behavior

Start with the smallest playable loop. Place the actor, object and goal. Add only the overrides that change play. This is the route in `examples/quick-play.reel` with a pushable crate.

```reel
video "Windward"
scene ride
  world game=island wind=8
    asset cloud-pilot at=0,0,9
    asset rally-car at=3,0,9
    asset signal-flag at=6,0,-6
    asset supply-crate at=3,0,2 surface=wood mass=12
    asset finish-arch at=3,0,-6
```

- **World defaults.** Gravity defaults to 9.81 m/s². Game worlds accept `gravity=1` through `100`. Jump height is specified separately, so gravity changes airtime. Static scenery stays planted. World wind defaults to 5 and accepts 0–16.
- **Wind response.** In island, meadow, sunset, expedition and city games, the flag's `cloth-1` through `cloth-16` strips and the sailboat's `sail` and `boom` use the world wind automatically. On a placed `asset` or `use`, set `wind-response=0` to disable it, or use a multiplier up to 4. Other models stay rigid unless given a positive response, which adds visual sway at the root. Wind leaves collision bounds fixed. For a directed clip, use `motion flutter` or `motion sail` to inherit world wind.
- **Contacts.** Use `role=solid` for a blocking prop and `role=decor` for scenery players can pass through. In the island family and expedition, a solid with positive `mass` in kilograms can slide horizontally on impact. Omit mass to keep a prop fixed. City props use mass for sound and remain fixed. These are approximate contacts without tumbling or fracture.
- **Sound.** The browser synthesizes impact tones from both surfaces, speed and effective mass. Override inferred sounds with `surface=wood`, `metal`, `stone`, `glass`, `plastic`, `rubber` or `soft`. Audio starts after user input.
- **Impact overrides.** Add `impacts=metal+wood:thud,metal+soft:mute` to the game’s `world` line to change just those contacts. Each side can be a surface or a bundled asset name, as in `impacts=rally-car+cloud-pilot:mute,rally-car+wood:knock`. List each pair once, in either order. Choose `thud`, `knock`, `clink`, `crack` or `mute`.
- **Event sounds.** Set `world game=island cues=pickup:chime,jump:mute` to play a chime on collection and silence jumps. List each event once. Events are `jump`, `land`, `pickup`, `finish`, `fail`, `enter`, `exit`, `swing`, `climb`, `glide`, `cast`, `hit`, `select`, `footstep`, `checkpoint`, `talk`, `drop` and `alert`. For the sound, use any event name or `blast`, `bow`, `error`, `splash`, `rustle`, `chime`, `click`, `boost` or `mute`. Unlisted events keep their defaults.

### Attach motion to named parts

Use `id` to address an asset instance and `inspect` to label the moving geometry inside it. Give the same label to every piece that shares a joint. Leave the stationary support outside that label. Keep the pivot in model coordinates, in metres with +Y up and +Z forward.

```reel
video "Flyby"
scene pass 2s
  world
    motion fly duration=2
      rotor propeller axis=z rpm=-120 pivot=0,1.05,2.31
      asset prop-plane
    camera eye=9,5,12 target=0,1,4
```

The flight path carries the propeller's axle. The nested `rotor` overrides its spin using signed revolutions per minute. Choose axis `x`, `y` or `z`. A custom role such as `inspect=fan` uses the origin unless given a pivot. For a built-in aircraft, `motion fly rotor=.5` halves powered rotor speed. Zero stops the powered rotors while landing wheels coast on ascent.

For `motion drive` or a playable `role=car`, label tires, rims and treads `inspect=wheel-front` or `inspect=wheel-rear`. Use `inspect=wheel-drum` for a roller. Keep axles parallel to X. Reel infers radius from geometry and turns each wheel by distance divided by radius. Check forward, reverse and a stopped pose. For a new rig, inspect the exported model at rest and mid-motion to catch missing labels or detached joints.

## Local game and controllers

Run `reel export --web -o play.html examples/sunskip.reel` and open the file. Set `world game=meadow seed=29` for the meadow or `game=island` for the island. The seed changes scenery. Use one hero and add platforms, a ladder, a swing frame, a sports car, a ramp, pickups and a race checkpoint as needed. The example uses a fixed route. Its controllers assume that layout.

For island, meadow and sunset games, set `route=gate1,gate2 laps=2` on the world to visit two checkpoints in order twice. Give each checkpoint a distinct top-level `id` such as `asset finish-arch id=gate1`. The route accepts finish, platform and pickup roles. List each ID once. A route defaults to one lap. Set `role=hazard` on an obstacle. Optional `lives=3` limits attempts and `deadline=30` sets a time limit in seconds. Laps and lives take whole numbers from 1 to 999. Deadlines range from 0.01 to 86400 seconds.

For custom maps, shared resources, timers, multiple boards or 3D event rules, see [composition](composition.md).

For a rules preset, use `world game=island rules=boxes seed=29` without child assets. These presets render a 2D board. Choose `boxes`, `match`, `tactics`, `cards`, `shop`, `build`, `rhythm`, `stealth`, `waves`, `carry` or `delivery`. Optionally set `target` to a whole number from 1 to 999 and `deadline` in seconds. The maximum target is 3 for boxes and stealth, and 12 for build. Omit `route`, `laps` and `lives` when using a preset.

WASD moves, Space jumps or releases the rope, E interacts, Shift brakes. Click Buddy to send the local driver along the road, then cycle to Solo or Buddy. Watch agents restarts with both local controllers. Reset restores keyboard control.

The browser exposes `window.reelGame.observe()` for state, `act(1,{forward:true})` for the companion, `act(1,{})` to release inputs, `buddy('follow')` to return to following and `reset()` to restart. Actor 0 accepts external input until reset. Actions persist until replaced. Inputs are forward, back, left, right, jump, use and brake. Use ordinary inputs for local policies. Keep continuous control inside the simulation. Send a planning model a goal and relevant state on changes or failures. The rolling event list holds 96 entries. Events alone lack navigation geometry.

Run `node cmd/reel/walk/test-game.mjs play.html` to verify the co-op route and reset. The adjacent bench-agents.mjs measures simulation time without rendering and emits samples for optional token counting. Controller source size excludes prompts, reasoning, retries and tools. For furniture contents see slots.md.

## Tracking a named subject

Give a top-level placement an ID, for example `motion walk id=walker` with an indented hero. In a rendered shot use `camera follow=walker eye=0,1,5 target=0,0,0`. Eye, target and pose keys are offsets from the subject's initial bounds centre. The camera follows translation using the torso or body when present, otherwise the first mesh. It does not inherit limb rotation.

In a web game use `asset sports-car id=roadster` and `camera follow=roadster`. The game uses its interactive chase framing. Switch at runtime with `window.reelGame.follow('roadster')` and return to the player with `window.reelGame.follow()`. Follow mode leaves the collectibles and gates to the human. Give the companion control explicitly for an independent task.

## Playable examples

Use `reel export --web -o game.html examples/night-shift.reel` to build a standalone game.
The compiled browser engine includes Three.js. Keep placements, identity and roles in the scene.
Use the short examples as executable starting points.

- `game=city` uses a seeded street grid, one player, one parcel and one delivery destination. Give each resident, clerk, rival, officer and courier a stable unique id for memory. Attach `role=room` to a record-shop at 18,0,18 to switch camera profiles on entry. The sample city reserves that block and its west entrance. Additional layouts need matching street geometry and doorway metadata. `camera-rig.js` can accept other bounds, collision queries and walk, room and drive presets.
- Night Shift supports local rules offline. Its companion loopback server provides event-based model decisions on port 8397 or manual agent responses on 8398. Each character keeps the last 64 notes in browser storage, scoped by seed and id. Requests include the recent eight notes. Reset preserves memory. The Memory panel includes a clear action. Never grant the model raw game-state writes. The game owns movement and validates action names.
- `game=expedition` in skyreach.reel uses two player slots, shared objectives and a return gate. `glide=2.6` sets terminal descent in metres per second. Hold G while falling. The Scout button delegates movement to the local pathfinder. Browser controllers can call `reelGame.observe()`, `reelGame.intent(1,"goTo","skyglass-star")` and `reelGame.say("Meet me at the arch")`. The host simulates both players in a network game. The static export uses PeerJS signaling on invitation. It requires HTTPS or localhost, and some networks need a TURN relay that the example lacks.
- `game=arena` in arena.reel lets one pilot light floating gems by casting abilities. See the arena example below.
- `game=duel` in star-court.reel uses two competitors, pickups and a first-to-three score. `game=sunset` in sunset.reel shares the island course and uses a warm sky shader.
- Run the checks in docs/game-reliability.md when changing game behavior. Rebuild the browser bundle with `npm run build` under cmd/reel/walk before rebuilding the CLI.


### Arena and flight

Run `reel export --web -o arena.html examples/arena.reel`. A minimal playable arena needs exactly one player and at least one target.

```reel
video "Glow"
scene sky
  world game=arena
    ability flight speed=12 climb=7
    asset cloud-pilot at=0,0,7
    asset prism-gem role=target at=0,1,4
    asset prism-gem role=target at=5,5,-6
```

All six abilities are available by default. Write at most one line per ability, overriding only the values you want. Cooldowns use seconds, distances use metres, speeds use metres per second and angles use radians. The compiler exports each parameter's value, minimum, maximum and slider step to the browser.

| Ability | Default parameters |
| --- | --- |
| `pulse` | `cooldown=.25 speed=23` |
| `arc` | `cooldown=.58 speed=15 height=4` |
| `fan` | `cooldown=.42 speed=20 spread=.32` |
| `star` | `cooldown=.86 speed=19 reach=11` |
| `swipe` | `cooldown=.38 reach=4` |
| `flight` | `speed=11 climb=6 bank=.4 ceiling=9` |

Use `world speed=6` to adjust walking speed independently of flight speed. A cast locks onto the nearest unlit target. Move close to the gem for a swipe.

#### Arena teams

See `examples/prism-race.reel` for a nine-crystal race. Add `role=enemy` for a rival or `role=bot` for a teammate. Both roles work with `asset` and `use`. These pilots run locally using the world seed. Give each a stable id for tuning.

```reel
    asset frost-ranger id=river role=enemy at=2.4,0,6 difficulty=hard reaction=.6
    asset hooded-scout id=fern role=bot at=-2,0,6 accuracy=.8
```

Choose `difficulty=easy`, `normal` (default) or `hard`. Override individual settings with `aggression` and `accuracy` from 0 to 1, and `reaction` from 0.1 to 3 seconds. Overrides leave the named presets intact.
