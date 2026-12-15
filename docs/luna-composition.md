# Six games from fresh Luna agents

Six independent low-reasoning GPT-6 Luna agents each received a game brief and the [composition guide](../skills/reel/references/composition.md). They wrote Reel source and ran the checker and web exporter. The last two agents used a revised guide and checker. Briefs differed, so these results describe the trial and cannot isolate the effect of the changes.

| Example | Initial authoring through export, seconds | Final source tokens | Finding |
|---|---:|---:|---|
| [Orchard Rescue](../examples/luna-orchard.reel) | 27 | 153 | Missing mailbox and independent win rules. Added a joint requirement and closed a path around the door. |
| [Radio Rescue](../examples/luna-radio.reel) | 29 | 135 | Uneven rows, then a tab bypassed the shop. Charged credits at entry. |
| [Power Station](../examples/luna-skies.reel) | 19 | 121 | Agent corrected an unknown asset name. Three pickups enable a custom action in 3D. |
| [Luna Time](../examples/luna-time.reel) | 20 | 188 | Made the rhythm rewards and timer fund board entry. Both boards must clear. |
| [Lighthouse](../examples/luna-port.reel) | 13 | 109 | Reaching the flag with two coins and no delivery correctly fails to win. |
| [Polar Camp](../examples/luna-frost.reel) | 24 | 192 | Reused name, then duplicate fuel payment. The goal now issues a single entry pass. |

Median initial time was 22 seconds from agent reports, excluding follow-up review and fixes. Only Luna Time and Lighthouse reported passing the first check. Median final source length was 144 tokens using o200k_base. This counts the files after edits, excluding prompts, tool output and inference. Agents and the coordinator revised the games before verification.

The local arcade's sky-test/luna.mjs exercised all six web exports in Chrome at 410 × 820 using keyboard input, taps and the player API. Each reached a win and reset. These are scripted smoke tests. They do not measure unaided agent play, difficulty or fun.
