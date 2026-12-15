# Continuous 3D missions

Nine fresh GPT-6 Luna agents at low reasoning wrote one game each. After the request to keep play in 3D, the new briefs retained the earlier themes and dropped the board puzzles. These are shorter missions. The [earlier benchmark](luna-paired.md) measures a different task.

| Mission | Source tokens | Author seconds | First result |
|---|---:|---:|---|
| Skyline Key Run | 123 | 6.757 | Pass |
| Pier Dash | 111 | 8.571 | Test tried entering again instead of exiting |
| Sunset Star Dash | 116 | 4.879 | Pass |
| Rush Hour Parcel | 117 | 5.587 | Invalid guard |
| Moonlit Meadow | 110 | 7.377 | Pass |
| Cloudbreak | 106 | 5.508 | Won with a jump instead of the required glide |
| Festival Jump | 91 | 7.516 | Pass |
| Crate Flight | 120 | 6.188 | Pass |
| Letter Run | 128 | 5.375 | Invalid guard and missing counters |

Seven exported, six won and reset, five followed the requested sequence and met both budgets. All nine were under 200 source tokens and 15 seconds. Median source was 116 o200k_base tokens and median authoring took 6.188 seconds from guide output through first submission. The timer excludes discovery, inference before the guide, validation, export and play. The guide with assets and brief added a median 457 input tokens. These counts exclude reasoning, shared helper code and tool messages. Median validation and test time across all attempts was 15.869 seconds including early failures. The city bundle was rebuilt during the batch for street and camera fixes. This small run cannot measure their effect.

In the local arcade, sky-test/worlds.mjs saves the prompt and first run under trials/worlds. sky-test/flight.mjs saves original sources under trials/first. Run `uv run --with tiktoken python sky-test/score-worlds.py` to score the frozen logs. The script checks the order of required events. A winning path alone cannot prove there are no shortcuts. The helper reads simple line-based game declarations, uses public inputs, and assumes a clear approach to city interactions.

After scoring, three game rules and the test's repeated-event selection were corrected. Parked car starts were moved away from crossings. All nine passed Chrome win and reset. Replay a reviewed game with `node sky-test/flight.mjs worldpier --auto` on the local arcade server at port 8371. To test a new game, put its source in trials using a lowercase alphabetic filename and pass its stem to the same command. The helper lives in the arcade project.
