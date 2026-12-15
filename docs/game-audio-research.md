# Game audio for short Reel games

See the [implemented audio controls](arcade.md#sound-and-export) and [cue bank](../cmd/reel/walk/cue-bank.js) for the first implementation after this review.

Start with a jump, a pickup and a finish in [Sunskip](../examples/sunskip.reel). Give each a distinct sound by default. Check that a final pickup or gate and the victory it causes sound like one result. Then reuse those responses in a second mode. This tests the [game vision](game-vision.md) without adding setup to every script.

## Starting point

Source review of the local tree on 14 December 2026, before the proposed changes. These observations describe code paths. Listening tests are still needed.

- [City audio](../cmd/reel/walk/city-audio.js) creates Web Audio on a gesture. It synthesizes cues, steps on a fixed cadence, a speed-sensitive motor, traffic, siren and a scheduled score. Ambience, music, effects and engine feed a compressed master. Disabling music also skips traffic and siren setup.
- [City](../cmd/reel/walk/city-logic.js) calls cues directly. [Traversal](../cmd/reel/walk/game.js) uses the same player with music disabled and supplies movement and contacts. Its [simulation](../cmd/reel/walk/game-logic.js) already records jump, glide, pickup, finish and complete. Its history stops growing at 96 entries. [Duel](../cmd/reel/walk/duel-logic.js) numbers events. Neither history needs to become an audio queue.
- [Impact synthesis](../cmd/reel/walk/impact-audio.js) already considers both materials, speed, mass and overrides. It suppresses repeats globally for 35 ms and per material pair for 160 ms. [Handling settings](../cmd/reel/walk/handling-panel.js) persist engine, impact, pitch and decay controls. [Movie narration](../skills/reel/references/audio.md) has a separate render and cache path.

## What the player needs to hear

These are proposed listening tests selected across [game decisions](game-primitives.md). Some need future gameplay support. Passing them would demonstrate reuse across these cases only. No representative genre distribution or percentage coverage is known.

| Game family | Decision or change | Proposed audible response | Failure to test |
| --- | --- | --- | --- |
| Platforming and traversal | Did the jump register and where did I land? | Short takeoff cue, landing weighted by downward speed and surface | Held jump retriggers, footsteps continue in air |
| Driving and racing | Am I accelerating or sliding? | Smooth motor pitch with speed, add tire noise with measured slip | Pitch snaps in reverse, engine persists after exit |
| Exploration and collection | Did I get it and is the path open? | Bright pickup, distinct unlock, resolving final phrase | Final pickup, gate and victory stack |
| Sports and arena play | Whose point was it? | Different local and rival score motifs over a quieter crowd | Multiple spectators drown out the score |
| Round contests and survival | Did I recover and is the round over? | Recovery accent, warning on threshold crossing, decisive result | Warning chatters near threshold or survives retry |
| Story and delivery | Who is talking and did the transfer succeed? | Soften music under speech, restore it after the last line, confirm delivery | Overlapping lines pump the volume |
| Stealth and exploration | Where is the source and has it noticed me? | Position footsteps relative to listener, center alert and show direction | Mono playback loses essential information |
| Puzzle and matching | Was the move legal and how large was the chain? | Separate refusal from placement, climb a bounded scale per cascade | Every tile plays at once, undo replays rewards |
| Cards and turn tactics | Who acts next? | Quiet handling, clear turn handoff, private cues only for owner | Hover repeats or hidden information leaks |
| Building and management | Was the purchase committed? | Confirm transaction, group simultaneous production | Idle income produces a constant tick |
| Rhythm | Was my tap early or late? | Schedule beat on audio clock, compare timestamped input with calibrated offset | Render stalls shift the scoring window |

## Implementation order

1. **Make actions audible.** Send committed changes to one local player through an optional callback. Include actor, target, tick and position when known. A held key or repeated observation must never replay a cue. For network snapshots deduplicate by run and event sequence. Keep the existing contact path as the sole impact source. Resolve simultaneous goal events once per tick, with victory taking precedence. Let a role supply its default and allow a specific instance to replace or silence it.
2. **Control density and dynamics.** Use continuous state for sustained sounds. Smooth gain, pitch and filter changes, fade on exit and vary repeated steps deterministically without consuming simulation randomness. Give each family a voice budget. Drop quiet distant repeats before local feedback. Reserve room for results and speech. Briefly lower background levels under important cues with a quick attack and slower recovery. Keep this gain separate from player preferences. A compressor alone cannot identify a goal.
3. **Separate the world from the score.** Keep interface and personal confirmations centered. Pan and attenuate world sources in metres relative to the active listener. Make ambience, effects, music and speech independently adjustable. Pair essential sounds with text or visuals. Crossfade environments at boundaries. For adaptive music, fade synchronized layers with intensity or switch sections at a beat or bar. Respond to player actions immediately even when music changes later.
4. **Add specialized timing only when needed.** A rhythm game needs output latency estimates, input calibration and a common clock. Ordinary action cues can ship independently. For all modes, unlock on interaction, discard missed triggers, rebase scheduled music after suspension or mute, and cancel pending notes, timers and loops on disposal or restart. Silent play must preserve outcomes.

## Verification before expanding

Play Sunskip through completion and retry, switch a vehicle or contact override and replay. Compare with [Night Shift](../examples/night-shift.reel) for dialogue and delivery and [Star Court](../examples/star-court.reel) for bursts and round changes. Log cue counts and peak active voices during a long run, including after history rollover. Test muted startup, background and return, slow frames, mono and headphones. Compare simulation outcomes with sound off. Record source changes, cold and warm export and first playable frame times separately from listening judgments.

## Primary references

- [W3C Web Audio](https://www.w3.org/TR/webaudio-1.0/) defines the audio clock, parameter automation, panning and compression. [A tale of two clocks](https://web.dev/articles/audio-scheduling) explains why a timer should schedule ahead on the audio clock.
- [Unreal sound concurrency](https://dev.epicgames.com/documentation/en-us/unreal-engine/sound-concurrency-reference-guide) documents retrigger limits, priority, voice stealing and fade times. [Unity Audio Mixer](https://docs.unity3d.com/Manual/AudioMixer.html) illustrates group routing and snapshots.
- Godot documents [synchronized layers](https://github.com/godotengine/godot/blob/master/modules/interactive_music/doc_classes/AudioStreamSynchronized.xml) and [interactive clip transitions](https://github.com/godotengine/godot/blob/master/modules/interactive_music/doc_classes/AudioStreamInteractive.xml) as separate tools.
- Xbox Accessibility Guidelines [103](https://learn.microsoft.com/en-us/gaming/accessibility/xbox-accessibility-guidelines/103) and [105](https://learn.microsoft.com/en-us/gaming/accessibility/xbox-accessibility-guidelines/105) cover redundant feedback and player control of audio.
