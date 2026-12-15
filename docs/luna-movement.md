# Movement and validation trials

Nine fresh low-reasoning GPT-6 Luna agents received variants of the [previous briefs](luna-3d.md). Each wrote a game and its own Playwright driver. One stalled agent that submitted no files was replaced. The new briefs changed environments or movement requirements and the engine gained stricter checks. This is a comparison of observed outcomes, not a controlled estimate of model improvement.

| Metric | Previous nine | Movement nine | Short-guide follow-up |
|---|---:|---:|---:|
| First file checked and exported | 8/9 | 3/9 | 3/3 |
| Matched brief without game edits, driver fixes allowed | 1/9 | 1/9 | 2/3 |
| Won and reset on the first run | 0/9 | 0/9 | 2/3 |
| Won and reset after review | 9/9 | 9/9 | 3/3 |
| Median initial game tokens | 169 | 181 | 159 |
| Median initial driver tokens | unrecorded | 319 | 36 |

Source token counts use o200k_base. They exclude inference, tools and shared engine code. First run means first submission with both candidate files present. The local arcade's sky-test/flight.mjs captures each in trials/first before checking and exporting. The test uses ordinary public inputs, checks victory, resets, and verifies that control returns to the world. The agents wrote scripts and observed results. These were not real-time vision-only players.

## Where the first submissions failed

| Trial | Finding |
|---|---|
| [Skyline Key Run](../examples/trial-spire.reel) | Chose unsupported city roles and a pickup instead of takeoff. |
| [Pier Dash](../examples/trial-pier.reel) | Used an unsupported vehicle exit guard. Moved the prerequisite onto the event handler. |
| [Sunset Huts](../examples/trial-vale.reel) | Invented a finish asset. The dash itself completes the game. |
| [Rush Hour Parcel](../examples/trial-rush.reel) | Exported with a warning. A premature delivery could consume the parcel. The hint also named the wrong key. |
| [Moonlit Meadow](../examples/trial-moon.reel) | Exported with a search warning. No event awarded the required coins, and a jump could replace the intended flight. |
| [Cloudbreak](../examples/trial-fern.reel) | Assigned a city parcel role to an island star and omitted the checkpoint and hazard. |
| [Festival Jump Build](../examples/trial-expo.reel) | Game matched unchanged. Driver waited for a nonexistent building event. |
| [Crate Flight](../examples/trial-drift.reel) | A crate blocked the flag in a single-width corridor. The corrected board returns on parking the crate. |
| [Letter Run](../examples/trial-post.reel) | Used the city delivered event instead of the grid deliver event. |

## Follow-up

Three more fresh agents used the [short guide](../skills/reel/references/first-game.md). Two used the arcade's play helper and one wrote a custom driver. [Meadow Mail Run](../examples/trial-iris.reel) and [Ember Key Run](../examples/trial-ember.reel) passed immediately. [City Glide Build](../examples/trial-sora.reel) required adding jump to glide from street level. The different briefs, smaller sample and changed guide mean the helper's independent effect is unknown.

After the trials, a counter supply check and a flat-ground glide check changed Moon and Sora from browser failures to validation errors. Rechecking all 12 original sources on the final build yields eight errors, one warning and three clean passes. Replaying the previous nine sources yields four new shortcut warnings plus the preexisting invalid cost error. The checker cannot infer the intended event from prose.

## Scope

All five 3D hosts accept the same four movement abilities and event names with explicit moves. The movement matrix uses an exported Chrome game in each host to jump, glide, land, dash, take off, land again and win. Vehicle handling, collision geometry, ladders and rope anchors remain host-specific. City flight still respects horizontal obstacles at altitude. Board motion pauses the host while rule time continues. Grid search and counter analysis are bounded and separate. A clean check cannot establish timing, real 3D navigation or every possible sequence.

From the local arcade with the server on port 8371, run `node sky-test/movement-matrix.mjs` or `node sky-test/flight.mjs iris`. Use `--original` to replay a frozen pair on the current engine. The main game sources live in the engine examples directory. Trial snapshots and Playwright scripts are in the separate local arcade workspace.
