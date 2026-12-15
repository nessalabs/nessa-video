# Reel game vision

**Make the first playable version fast and cheap enough to try an idea while it is still fresh, and polished enough to play for fun.** A creator and a small local model should be able to build a short game together in a few readable lines. That first version may be the game they keep.

## How we choose between designs

1. Start with what the player will do. Spend the author's tokens on the goal, world and interesting decisions. If most games need the same setup, give it a default in Reel. Keep names readable and measure the full edit and play loop, including retries.
2. Make the first play feel intentional. A player should understand the goal, see where they are going, feel inputs immediately, hear or see meaningful feedback, and be able to finish and retry. A fast export that leaves a broken camera, silent impacts or an unwinnable course fails this test.
3. Compose behavior once. A rideable asset should bring steering, collision, a chase view, appropriate sound and a way to exit. Replacing a car with a bike should preserve the interaction and adapt its presentation. Let authors change one property without reimplementing the behavior.
4. Keep humans and agents on the same rules. Give agents concise observations, intent controls and clear reasons for blocked actions. Keep movement limits, physics and outcomes shared. Local play should work without a hosted model.
5. Preserve a path to deeper work. Start with useful defaults, expose targeted overrides and keep the source editable. Prefer a reusable capability over a one-off demo branch. Ship a small playable example before multiplying variants.

## What an agent should have to write

Give the agent a world, actors, a goal and a few meaningful choices. The world owns shared conditions such as wind and gravity. A model exposes named joints, a behavior binds to those joints, and an instance can tune or disable its response. The same wind should ripple a flag, turn a sail and leave an unbound building still. The same flight path should carry a plane or a helicopter while each spins its own parts.

Use [Windward](../examples/quick-play.reel) as a small test. Swap the car for a bike, tune one response and play again. If this requires camera code, a new controller or duplicated physics, improve the shared behavior. Keep the [authoring examples](../skills/reel/references/assets.md) executable. Show each mechanic once in the catalog and let creators try it with different models.

## Review a change

Compare the same small game before and after. Record source size, model tokens when measured, authoring attempts, time to first playable frame and time to see one edit. Separate cold and warm runs, export time and browser startup. Count tool output and corrections when reporting agent costs. Label estimates.

Play through the goal and reset with defaults, then change one asset or tuning value and repeat. Check controls, camera, contact, feedback and frame pacing on the intended devices. If an improvement saves tokens by hiding a failure, fix the default first. If two designs play equally well, choose the one that requires fewer concepts and cheaper iteration.

[Prism Flight](../examples/arena.reel) exercises short-form authoring. [Skyreach](../examples/skyreach.reel) exercises traversal and co-op. See [reliability checks](game-reliability.md) for regression coverage.

## Working baseline, 14 December 2026

Use the [cross-genre review](game-primitives.md) to choose the next behavior. Its coverage probes are a test plan. They do not estimate market coverage.

| Playable example | Lines | Source tokens | Median export | First navigation | Median repeat navigation |
| --- | ---: | ---: | ---: | ---: | ---: |
| [Windward](../examples/quick-play.reel) | 7 | 68 | 22 ms | 206 ms | 132 ms |
| [Prism Race](../examples/prism-race.reel) | 17 | 326 | 20 ms | 173 ms | 131 ms |

These local measurements count the complete example including comments with o200k_base. They exclude the engine, prompts, model output and review. Export is the median of 11 new CLI processes after a warmup, using an already-built binary. Navigation is a separate run on localhost in a running headless Chrome instance at 900 × 640, measured until the game API and canvas existed plus two animation frames. Each page had one first visit and five repeats. This timing includes loading and rendering work but excludes browser launch and time spent writing. The driving test also entered a car, finished and reset. Test on the target device before setting a performance budget.
