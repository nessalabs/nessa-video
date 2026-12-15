# Testing Reel games

## What the evidence measures

[Butt et al., §§4–5](https://arxiv.org/pdf/2311.16645#page=24) selected 189 of 436 sources and organized 63 player-visible fault categories under eight headings. They surveyed 168 people recruited via LinkedIn. Among the symptoms those respondents reported encountering were freezes (109), network lag (106), delayed responses (83), stuck players (70) and collisions (50). People could report several symptoms. These counts describe participants' experiences across games. They supply neither an engine defect rate nor a ranking for Reel. For unexpected crashes in particular, the authors found little correlation between reported frequency and severity or repair priority (§5.1.8).

## What to test first

Prioritize loss of control, corrupted state and blocked progress in Reel. A single invalid transform can end a session even if the triggering asset is rare. The table maps the [study's eight groups](https://arxiv.org/abs/2311.16645) to concrete checks. The engine sources illustrate mechanisms and individual failures.

| Fault group | Reel failure to watch for | Check |
| --- | --- | --- |
| Implementation response | Thin walls leak or catch a sliding actor | Move diagonally at 20 m/s across adjacent walls with both collision lookup paths. [Box2D on tunneling](https://box2d.org/documentation/md_simulation.html) and [Godot seam reproduction](https://github.com/godotengine/godot/issues/72198) |
| Temporal | Held keys trigger repeated actions | Hold jump through landing, release and press again. Replay fixed 1/120-second ticks. [Unity input edges](https://docs.unity3d.com/6000.0/Documentation/ScriptReference/Input.GetKeyDown.html) |
| Non-temporal | A passenger exits into an obstacle and cannot move | Block both doors, attempt to exit, drive clear and retry. |
| Unexpected crash | A short rope creates invalid coordinates | Check finite positions and distances at and around the rider height. A bad pose can break the view even without a process crash. |
| Navigational | A goal never terminates | Collect the last star, return to the gate and inspect the final goal. Try unreachable destinations too. |
| Gaming balance | Two actors score one pickup twice | Contest a pickup and a driver's seat on one tick. Require exactly one award or driver. Playtest route difficulty separately. |
| Network | A guest sees stale movement or retains control after disconnect | Test isolated browser contexts, interrupted input and rejoining. Compare settled poses and host ownership. |
| Sound | A cue fails after browser autoplay blocking | Check first interaction, mute, tab suspension and resume on real devices. [Browser autoplay guidance](https://developer.mozilla.org/en-US/docs/Web/Media/Guides/Autoplay) |

## Regression checks

From the repository root run `node --test cmd/reel/walk/test-reliability.mjs cmd/reel/walk/test-feedback.mjs cmd/reel/walk/test-expedition.mjs`. The tests exercise the simulation without a renderer. Browser timing, multiplayer, audio and subjective difficulty require separate checks.

Three failures reproduced in the simulation. A swing pivot at 1.65 m gave a zero-length rope. Reel now requires 0.6 m of clearance above the rider. Blocked doors used to leave a pedestrian at the car center. The driver now keeps control until a clear exit exists. Editing a returned event previously changed later observations. Each observation now copies its event records.

## Additional checks for Night Shift

Run `node cmd/reel/walk/test-city.mjs /path/to/city.html` after exporting examples/night-shift.reel. This covers indoor camera rotation, the doorway transition, the local dispatch path, entering and leaving a car, non-finite controller inputs, out-of-order decisions, and an authorized delivery. Use a real browser to check the visible geometry separately. A valid transform alone cannot detect a clipped roof, a misplaced sign or an asset hiding the player.

A locally installed model can disagree with its own dialogue. Treat a selected action and a line of speech as separate observations. Check the event record when reporting an outcome. A single encounter is insufficient to compare model reliability.
