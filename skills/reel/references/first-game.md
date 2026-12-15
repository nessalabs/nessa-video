# Quick 3D game and playtest

Use only the entities in your brief. One complete example follows.

```reel
video "Star gate"
scene play
  world game=city moves=jump,dash hint="Jump with Space. Find the flag, then dash with W and X."
    asset cloud-pilot role=player at=0,0,8
    counter ticket
    counter solved
    board gate kind=grid map=P./.G cost=ticket:1 hint="Reach the flag."
    when world.jump add=ticket:1 open=gate
    when gate.goal add=solved:1 open=world
    when world.dash need=solved:1 win=true
```

The test driver in the local Reel arcade uses its play helper. Replace the sequence to fit your game.

```js
import {play} from '../sky-test/play.mjs'
export default play('locked:gate jump at:gate right down at:world dash win')
```

- Worlds are island, sunset, meadow, city, arena. Select moves from jump,glide,dash,flight. Events and test words are jump, glide, dash, takeoff, land. Prefix events with world. in Reel. Use moves=jump,glide to glide from flat ground. The test glide command jumps and glides. Give players Space and G. F toggles flight. Toggle again to land. A jump can also cause land, so omit jump if the landing must follow flight.
- Entry spends the ticket on opening. Use a distinct counter for completion. Use lowercase board and counter names. Add deadline=60 on the world for a timer.
- Grid map rows have equal width, separated by /. P starts, . walks, X blocks. B pushes onto O, emitting pad. F takes mail, T emits deliver while carrying. K collects key, D unlocks, G emits goal. Use exactly the relevant board event such as gate.pad instead of gate.goal when a push should immediately return. Make the path mandatory and test directional words one per step.
- For a building puzzle replace kind=grid and map with kind=build target=2 and use gate.win. Test with numeric steps 15 16 to build two adjacent huts.
- The helper understands locked:NAME (denial), at:NAME (wait for board or world), left right up down, numeric cells, jump glide dash takeoff land and win. Finish with win. It uses public inputs and reports failed steps.
