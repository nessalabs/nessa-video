# Short 3D missions

Write one .reel file. Use only 3D interactions. A win can follow a chain of real events.

```reel
video "Take the leap"
scene play
  world game=island moves=jump,dash hint="Space jumps. Then hold W and tap X to dash."
    asset cloud-pilot role=player at=0,0,8
    counter leaps
    when world.jump add=leaps:1
    when world.dash need=leaps:1 win=true
```

- Replace game, moves, hint, counters and events to suit the mission. Optional deadline=60 on world. Declare every counter on its own line. Only when rules award victory in these missions. Never put win=true on guard. Use world.glide for a required glide. Use distinct lowercase names. Use need=a:1,b:1 for multiple conditions. Order rules by objective.
- WASD moves, W decreases Z. X dash, Space jump, Space then G glide (moves=jump,glide), F toggles flight (moves=flight, events world.takeoff and world.land, Space ascends). For a flight landing omit jump. No boards or rules presets.
- Append id=unique at=x,y,z to discovered asset lines. For cars move the player to at=0,0,16 to clear the crossing. City car at=2,0,16 uses E for world.drive then E for world.exit. City parcel at=0,0,4 and delivery at=0,0,-6 use F for world.pickup then world.delivered (P with flight). Use guard world.delivered need=leaps:1 to block early handoff when required.
- Island, sunset and meadow stars at=-3,1,3 and at=3,1,-4 each emit world.pickup. Count via when world.pickup add=stars:1. For a final star after a prerequisite use guard world.pickup need=leaps:1 then when world.pickup win=true. Guards only for pickup, delivered or finish. For other events use when with need.
- Use reel assets --game player star to find compatible declarations. Include only requested objects. Put one clear objective and keys in hint.
