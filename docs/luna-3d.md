# Nine 3D composition trials

Nine separate GPT-6 Luna agents on low reasoning received short game briefs and the [composition reference](../skills/reel/references/composition.md). Each wrote one game and a separate Playwright driver. The local arcade's sky-test/flight.mjs saved trials/first before running check and web export. It verifies victory through the public API, resets and checks for an active world with no terminal state. The final three agents got revised documentation and a shared board command alias after the first six showed input confusion. This small test uses different briefs and two engine revisions.

| Game | First source against the brief |
|---|---|
| [Sky Key](../examples/trial-cloud.reel) | The upper corridor bypassed the door. |
| [Metro Meter](../examples/trial-metro.reel) | A zero requirement failed validation and the crate had no pad. |
| [Star Meadow](../examples/trial-grove.reel) | The unspent entry pass counted as a construction reward. |
| [Parcel Sorter](../examples/trial-relay.reel) | The flag allowed a return with no stamps. |
| [Orbit Run](../examples/trial-orbit.reel) | Takeoff opened the grid instead of landing. |
| [Sunset Star Run](../examples/trial-dusk.reel) | Reversed jump and pickup. Missing hazard and checkpoint. |
| [Skyline Loft Fest](../examples/trial-loft.reel) | Required exiting the car instead of entering. |
| [Sky Vault](../examples/trial-kite.reel) | Target event instead of takeoff and no enforced crate placement. |
| [Bell Isle Post](../examples/trial-bell.reel) | Matched. Only the driver needed correction to navigate the delivery board. |

Eight first sources validated and exported. One matched its brief and won without a source edit after the driver was corrected. No agent passed its first end-to-end run with the original driver. All nine final versions passed Chrome win and reset checks after review and fixes by agents and coordinator. These were input scripts with observation access. The trial did not measure human enjoyment or autonomous vision-only play. The median first file was 169 tokens and final file 166 using o200k_base, excluding tests, prompts and inference.

The separate sky-test/board-matrix.mjs exported 15 worlds and exercised all 12 board types with touch input across island, meadow, sunset, city and arena in Chrome at 390 × 800. Each opened and returned to world. Winning every board variation was outside that check.

A single rule session handles inventory, costs, timers, events, actions and results across world and board. Board overlays suspend movement while clocks keep running. Guards can defer one-time pickups, finishes and deliveries. A game still chooses one 3D host, with its own physics and controls. Board implementations keep their internal state and expose events. Arbitrary transfer of movement abilities between hosts and switching between multiple 3D hosts in one file remain open.
