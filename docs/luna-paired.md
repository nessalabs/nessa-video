# Nine 3D games with two authoring workflows

18 fresh GPT-6 Luna agents at low reasoning tackled the [movement briefs](luna-movement.md) from scratch, one agent per brief per workflow. The control used composition.md and wrote a Playwright driver. The other group used first-game.md and the shared play helper. An extra sunset session had a duplicate timer start and was replaced before scoring. The previous movement run lacked start timestamps, so both timed groups are new.

| First submission | Long guide | Short guide + helper |
|---|---:|---:|
| Passed check and web export | 2/9 | 2/9 |
| Won and reset in Chrome | 0/9 | 1/9 |
| Median seconds to submit | 21.345 | 13.974 |
| Median game tokens | 162 | 145 |
| Median driver tokens | 391 | 34 |
| Median combined tokens | 558 | 180 |
| Combined tokens across nine | 5,143 | 1,677 |

The short workflow was faster in eight pairs and produced smaller submissions in all nine. The single extra win gives little evidence about reliability. Most savings came from reusing test code. The comparison combines two changes, so it cannot isolate the guide's effect. The earlier 2/3 pilot used different briefs.

| Brief | Long seconds | Short seconds | Long tokens | Short tokens | Short first result |
|---|---:|---:|---:|---:|---|
| Skyline Key Run | 20.365 | 22.141 | 498 | 192 | Door bypass and invalid move |
| Pier Dash | 26.883 | 13.974 | 650 | 171 | Single row and jump disabled |
| Sunset Huts | 23.139 | 12.058 | 723 | 186 | Unreachable victory |
| Rush Hour Parcel | 31.278 | 17.118 | 504 | 217 | Duplicate need |
| Moonlit Meadow | 19.716 | 13.069 | 670 | 180 | Single row |
| Cloudbreak | 25.663 | 24.735 | 643 | 220 | Unknown star asset |
| Festival Jump Build | 14.800 | 14.227 | 526 | 167 | Board and counter shared a name |
| Crate Flight | 21.345 | 9.263 | 558 | 168 | Won and reset |
| Letter Run | 13.791 | 12.747 | 371 | 176 | Single row |

The control exported Festival and Letter Run. Their drivers failed during play. A failure includes a rejected source or a broken driver. Validation stopped before Chrome for 14 of 18 submissions. Each browser run began without victory, executed public inputs, checked for victory, reset and checked for an active world without win, failure or page errors. This tests one path, with no visual quality rating.

Times run from printing the guide to submitting both files. They include tool latency and overlapping agent workloads and exclude checks, browser startup, play and repairs. Counts use o200k_base on the two frozen files, excluding guides, helper code, reasoning, tools and retries. Combined medians are computed per pair of files. These numbers measure first drafts, including broken ones. Time and cost to a working game remain unmeasured.

In the local arcade workspace, sky-test/paired.mjs records timing and sky-test/flight.mjs freezes files in trials/first. Run `uv run --with tiktoken python sky-test/summarize-paired.py` to generate trials/paired/summary.csv. With the arcade on port 8371, run `node sky-test/flight.mjs minidrift --original` to replay the first winner. Omit --original for reviewed files. Eight short submissions needed repairs. All nine reviewed games passed. Repairs included actual car, parcel and star interactions, separate guard counters, valid grids, additional navigation commands in route.mjs and a pause before repeat takeoff. These edits were excluded from scoring.

Next experiment should add a minimum grid size, distinct naming rule and brief-specific asset and control examples. Measure time to the first verified win including retries.
