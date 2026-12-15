# What should a short Reel game be able to express?

[Arcade implementation and scope](arcade.md) covers the subsequent examples. The table below preserves the original baseline.

**Start with a checkpoint run.** Put the player somewhere safe, teach a goal, let a mistake cost a little progress, and make retry immediate. Then reuse the same rules for a timed delivery and a turn-based puzzle. Those three games test whether the rules travel across worlds, controllers and clocks.

This is a design proposal for the [game vision](game-vision.md). Only the inventory describes shipped syntax. The 80–90% figure is a target to test. We have no representative sample of all games.

## Work backwards from one decision

What can I do here? Who can act? What did the action change? How do I know? What happens next if I succeed, fail or walk away? A jump, a card play and a purchase all need answers. Only the jump requires continuous movement.

| Question | Smallest reusable contract | Example |
| --- | --- | --- |
| Where and who? | Stable entity ID, owner or team, location, optional visible part and body | A key can be on a support, in a bag or spent. Only one location owns it. |
| What may I do? | Named action with actor, optional target and value. Validate against phase, range, cost and authority. Return a reason on refusal. | A button, tap and local bot all request the same ride. |
| When? | Phase with legal actions, fixed ticks or accepted turns, deadlines and scheduled effects | A boost expires after five simulation seconds. A skipped turn advances once. |
| What happened? | Facts such as entered, exited, landed, used, collected, expired or removed | Staying on a pad produces one entry. Occupancy remains queryable. |
| What changes? | Condition and bounded effects on typed state, including counters, flags, ownership, placement, creation and removal | Spend one key and open a door together, or change neither. |
| What counts? | Goal over state, progress, terminal result, tie policy and reset scope | Visit gates in order, then finish. Show the next gate. |
| How can I tell? | Committed events feed visuals, sound, camera, HUD and a compact observation | A save cue names the checkpoint. A blocked action names the unmet condition. |

Reuse a small set of state operations. Keep specialized solvers for continuous collisions, grid occupancy, card ordering and pathfinding. A collection is a set of item IDs when order is immaterial, an ordered list for a deck and a count for interchangeable coins. Choose the cheapest representation that preserves the decision.

## Inventory of the local working tree, 14 December 2026

| Area | Exists | Partial or missing |
| --- | --- | --- |
| Authoring | [Go resolver](../internal/resolve/game.go) infers roles and checks environment-specific lists. [World validation](../internal/resolve/world.go) requires one player. [Export](../scene3d/game.go) carries geometry ranges, bounds, IDs, seed, movement, materials, abilities and bot profiles. | Island, meadow, sunset, expedition, city, arena and duel select behavior as well as setting. No shared author-defined rules or reset policy in GameConfig. |
| Traversal | [Sunskip](../examples/sunskip.reel) and [Twin Trails](../examples/twin-trails.reel) exercise [movement and interactions](../cmd/reel/walk/game-logic.js), including cars, climbing, swinging, pickups, movable solids and a companion. [Skyreach](../examples/skyreach.reel) exercises expedition. | A car changes gate eligibility outside expedition. Expedition requires all pickups before a gate. A race-checkpoint infers **finish**. No authored recovery order. |
| Competition | [Prism Race](../examples/prism-race.reel) uses [arena actions and team scoring](../cmd/reel/walk/abilities.js) with [seeded bot inputs](../cmd/reel/walk/bot.js). [Star Court](../examples/star-court.reel) has [rounds, timed pickups, health and match score](../cmd/reel/walk/duel-logic.js). | Round transitions, target selection, ties and timed effects belong to those modes. No general schedule or team goal declaration. |
| Interaction and presentation | [Night Shift](../examples/night-shift.reel) has [dialogue, ownership and delivery](../cmd/reel/walk/city-logic.js). [Traversal UI](../cmd/reel/walk/game.js) supplies input, camera, prompts, replay and an agent bridge. [Navigation](../cmd/reel/walk/navigation.js) accepts intents. | State shapes and controls vary. No shared board, turns, undo, inventory transactions or durable game save contract across these simulations. |

## Coverage probe

Sample by dominant **decision**, so changing art or perspective alone earns no extra row. These are deliberately varied design probes, equally weighted and selected by hand. **Example** means an existing script demonstrates the specified loop. **Partial** means a related interaction exists but the stated test needs more. **Gap** means the core operation needs a new authoring capability. These are source judgments, not successful playtests.

| Loop | Short playable test | Today | Decisive capability |
| --- | --- | --- | --- |
| Traversal | Swing, collect, drive through finish | Example | Sunskip |
| Exploration | Gather stars before crossing a gate | Example | Skyreach |
| Target competition | Outscore a local rival | Example | Prism Race |
| Round contest | Win three rounds | Example | Star Court |
| Story errand | Obtain permission and deliver | Example | Night Shift |
| Precision platforming | Recover at the last ledge after falling | Partial | Safe checkpoint |
| Circuit racing | Complete two ordered laps | Partial | Directional crossings and sequence |
| Time trial | Deliver before a deadline | Partial | Clock and explicit failure |
| Survival | Last three waves, then stop | Partial | Scheduled creation and live cap |
| Team sport | Carry a shared object into the other goal | Partial | Possession, zones and kickoff |
| Stealth | Reach the exit unseen | Gap | Sight query and alert state |
| Box puzzle | Push a crate onto each pad and undo | Gap | Atomic cell movement and history |
| Matching puzzle | Swap, clear a line and refill | Gap | Pattern query and bounded cascades |
| Board tactics | Take turns claiming adjacent cells | Gap | Legal moves and turn ownership |
| Card play | Draw, spend and discard privately | Gap | Ordered zones and visibility |
| Management | Buy a producer and earn ten coins | Gap | Periodic production and payment |
| Building | Place three connected tiles within budget | Gap | Footprints and connectivity |
| Rhythm | Tap within a beat window | Gap | Audio clock and timestamped input |

Five examples, five partials and eight gaps. On this **18-brief exercise**, 15 passes would be 83% and 16 would be 89%. Even passing all 18 would say little about long campaigns, open-ended simulation, network scale or the distribution of games people request.

For a credible estimate, freeze the engine and a separate set of real first-playable requests before implementation. Deduplicate variants, publish exclusions and count unsupported requests. Report both frequency-weighted results and per-family counts. Give the same small model, reference, time and correction budget to each attempt. Require valid export, the defining decision, visible progress, success and applicable failure, retry and one changed parameter without engine edits. Have a human check control and readability. Publish failed briefs and uncertainty alongside the numerator and denominator. Track first-pass and repaired results separately.

## Spawn is a lifecycle

In the initial audit, [traversal](../cmd/reel/walk/game-logic.js) starts at the player's exported X/Z bounds center and minimum Y, facing yaw π. Actor 1 offsets X by 1.45 m. A Y below −5 m or nonfinite Y calls spawn again, retaining collected items and gates. Full reset also restores cars, loose objects, elapsed time and progress. [Arena](../cmd/reel/walk/abilities.js) places each bot at its own entity. [Duel](../cmd/reel/walk/duel-logic.js) uses distinct player and opponent placements. Preserve clear authored starts for existing scripts.

**Regression to keep.** In Skyreach, disable the companion, move right for 25 ticks, release for 120 ticks and enable the second actor with `buddy('agent')`. The original fixed offset left only 0.217 m between centers for two 0.28 m radii. The working tree now searches for clear slots. Require at least 0.56 m separation, usable footing and room to move. Repeat with a parked car and after generated terrain loads. The host should choose the pose once and guests should snap to it on a new spawn instead of interpolating through walls.

Proposed behavior for authored recovery:

1. **Resolve a start.** Default to the authored player. Allow an explicit named support or socket and heading. Use its transformed top or socket, Y up in metres, and the actor's floor pivot. Keep a checkpoint trigger separate from its landing place. Crossing a hoop in midair should save the nearby ledge.
2. **Validate placement.** Check world limits, support, headroom, body clearance, hazards and reserved space with the movement solver. Use a vehicle footprint for a vehicle start. Reject a statically impossible start with the offending IDs at check time when geometry is known. Recheck dynamic obstacles at runtime.
3. **Save progress.** On eligible entry, commit one checkpoint per actor by default. Store a support reference and local pose for moving platforms. Shared progress is explicit. A passive follower cannot activate it. Cue the save only after commitment.
4. **Recover once.** On a fall or hazard, cancel navigation, release seat and held contacts, clear motion, buffered actions and stale button edges. Suppress further triggers while inactive. Keep earned progress and the ticking deadline by default. Exhausted lives end the run. Treat invalid coordinates as a diagnostic, never as a chargeable mistake.
5. **Choose a safe pose.** Try saved pose, authored alternatives, then start, in stable order. Reserve successful poses before placing the next actor. If all are blocked, pause with a reason and restart option. Never loop through unsafe spawns. Reacquire camera and controls together and emit a single recovery event.
6. **Separate retry scopes.** Recovery keeps the run. A new round clears transient bodies and timers but retains match score. Restart restores the seed, authored positions and initial state, clearing pending effects and input. Persisting a campaign needs explicit versioned saves later.

## Compose the rules without a second scripting language

Illustrative **future syntax**, unsupported by today's CLI. Reuse asset IDs, role inference and defaults. The platform doubles as a landing sensor. The existing finish role supplies the final crossing.

```text
video "Halfway"
scene run
  world game=island
    asset trail-adventurer at=0,0,6
    asset platform-block id=step at=0,0,2 height=1
    asset finish-arch id=gate at=0,0,-5
    checkpoint step on=land
    goal sequence step gate within=30s
```

Here the first movement starts the clock. Landing saves the step. A fall returns there without resetting the clock. Crossing early prompts “Land on the step first”. Changing only `within` changes the deadline and HUD. Removing both proposed lines restores the ordinary game. Do not silently reinterpret old race-checkpoint assets.

- **Compile once.** Go resolves names, types, ranges and source locations into compact data beside GameConfig. Reject duplicate IDs, missing targets, ambiguous goal ownership and unbounded schedules. JS executes it in the existing simulation. Keep default games free of unused systems.
- **Resolve one step.** Sample input edges once, validate intents, advance movement, collect contact facts, arbitrate exclusive claims, apply effects atomically, evaluate goals, publish events. Use stable IDs to break otherwise equal claims unless the game declares a tie. For this run, a valid finish on the deadline counts. Freeze after one result. Queue derived events for the next step with bounded work.
- **Share control.** Bind keys, touch and gamepads to actions. Bots consume permitted observations and issue those actions with seeded choices and reaction delay. Expose next objective, nearby usable IDs, remaining time and last refusal. Keep render state and hidden cards out of observations. A turn advances only on a legal move. A paused simulation consumes no deadline ticks.
- **Keep feedback cheap to author.** Generate objective text, progress, prompts, checkpoint cue, result and retry from the goal. Pair sound with text or motion. Make the camera follow the controlled body. Expose overrides only after the default is playable.

## What to build and prove, in order

| Slice | Reuse | Acceptance test |
| --- | --- | --- |
| 1. Checkpoint run | Traversal supports, bounds, camera and event log | Fall before and after landing. Block the saved pose, then every pose. Recover two actors together without overlap. Keep one pickup, clear stale input and restart cleanly. Old Sunskip still finishes. |
| 2. Timed delivery and lap | Same sequence and deadline on foot and in a car | Reject out-of-order, reversed and repeated crossings. Test one tick before, at and after expiration. Pause and resume. Replay the same inputs at two render rates and compare results. |
| 3. Turn puzzle | Same actions, validation, goal and feedback with a cell solver | Block an illegal push without spending a turn. Undo a legal push and restore occupancy and counters. A bot replay must reach the same board. |
| 4. Limited waves and shop | Shared scheduling, resource transfer and creation | Cap live entities, reject double spending, cancel future waves on restart and reproduce a seeded run. Profile peak work. |

Defer a generic rule editor, large physics replacement and full save system until a playable brief requires them. Test a second use before promoting a preset to new public syntax.

**Iteration baseline.** One local pair using the existing binary, temporary copies of [Sunskip](../examples/sunskip.reel) and [test-game.mjs](../cmd/reel/walk/test-game.mjs). Both 900-byte scripts finished, collected five items and reset. With speed 5.8 and then 5.9, web export took about 25 ms each and Node tests took 30 and 29 ms respectively. These single process timings include startup, with uncontrolled caches. They exclude browser, visual quality and model work. For each slice measure cold and warm first frame, edit-to-play, input and output tokens with the named tokenizer, tool output, corrections and human play quality as described in the [vision](game-vision.md). Keep the [reliability checks](game-reliability.md).

## Primary references and design choices

- [Unreal Player Start](https://dev.epicgames.com/documentation/en-us/unreal-engine/player-start-actor-in-unreal-engine) distinguishes start location, facing and obstruction. Reel should choose among eligible starts deterministically for replay.
- [Godot InputMap](https://github.com/godotengine/godot/blob/master/doc/classes/InputMap.xml) maps input events to actions. Use the same action names for humans and agents.
- [Box2D simulation events](https://box2d.org/documentation/md_simulation.html) separate contact and sensor data from world stepping. Copy needed facts before removing objects.
- [Unity fixed updates](https://docs.unity3d.com/6000.0/Documentation/Manual/fixed-updates.html) explain why a render frame can contain several physics steps. Preserve Reel’s 1/120-second traversal ticks and consume each button edge once.
- [boardgame.io phases](https://github.com/boardgameio/boardgame.io/blob/main/docs/documentation/phases.md) distinguish phases, legal moves and turn order. This lets the same goal span setup and play without forcing a clock on a puzzle.
