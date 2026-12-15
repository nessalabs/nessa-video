# Crane, railway and flight motion

Use the stock vehicles at their authored origin and scale. Apply offsets, heading and start time to the motion. These profiles place rigid meshes using the named joints below. An outer part can transform the whole rig. Use a scene at least as long as the motion to see the end pose.

```reel
import { crane-truck, locomotive, rail-track } from "reel:alpha/vehicles.reel"
video "Depot"
  size 960x540 fps 24
scene lift 4s
  world style=clay shadows=64 bg=#C3DEEA
    motion crane yaw=75 lift=24 duration=4
      use crane-truck drop=1.75
    camera eye=-17,11,16 target=0,4,-1 fov=36
scene departure 4s
  world style=clay shadows=64 bg=#C3DEEA
    grid rows=6 at=0,0,-3 row=0,0,6
      use rail-track
    motion rail speed=5 turn=0 duration=4
      use locomotive
    camera eye=16,8,24 target=0,2,10 fov=36
      pose 4s eye=16,8,34 target=0,2,20
```

## Crane

- yaw turns the turret around Y by −180 to 180 degrees, default 85.
- lift adds 0 to 28 degrees of upward pitch, default 22.
- duration spans 1 to 10 seconds, default 4. Both rotations ease together.
- drop sets a constant cable length in metres on the crane-truck asset. The hook stays vertical. The clip has no load dynamics or self-collision solver.

A compatible model marks the yaw assembly crane-turret, rotating around (0, 1.628, −1.783), and the boom crane-boom, hinged at (−.317, 2.449, −2.721). crane-cable and crane-hook hang from the pulley at (−.317, 5.761, 4.273). The crane-ram and crane-piston slide between (−.317, 2.25, −.59) and (−.317, 3.918, .708). Unmarked parts stay on the chassis.

## Railway

- speed runs from .5 to 10 metres per second, default 5.
- turn is heading change in degrees **per ten metres**. Choose −18 to 18, default 12. Zero is straight. Positive bends toward +X.
- duration spans 1 to 6 seconds, default 4. For example, speed=5 turn=12 duration=4 travels 20 metres and turns 24 degrees.

Substitute train-car for locomotive with the same joint names. The body follows a chord between train-front-bogie and train-rear-bogie at local Z ±3. Each bogie follows the tangent. train-axle-1 through train-axle-4 span front to rear at Z 3.75, 2.25, −2.25 and −3.75. Their wheels have a .45 m radius. On curves the common axle approximates mean wheel travel.

The catalog draws track from the compiler's rail-path guide automatically. Native motion moves the vehicle only. Place scenery separately. Each straight rail-track asset is six metres long, gauge 1.5 m between rail centres and .30 m high. The profile already raises the vehicle .30 m. For curved scenery, sample guide distance s with curvature k = turn × π / 1800, heading k × s radians and centre (x, z) = ((1 − cos(k × s)) / k, sin(k × s) / k). For k = 0 use (0, s). Allow track before and beyond the clip for both bogies.

## Flight

Use `motion fly` to move an aircraft along a path and control its orientation independently. This helicopter hovers four metres above the ground and turns once in place over six seconds.

```reel
video "Hover"
scene turn 6s
  world
    motion fly at=0,4,0 speed=0 turn=0 rise=0 yaw=360 pitch=0 bank=0 duration=6
      asset helicopter
    camera eye=12,9,17 target=0,5,0 fov=40
```

- `speed` sets horizontal travel in metres per second, 0 to 40, default 4. The path starts along +Z.
- `turn` bends the path by −180° to 180° over the clip, default 35°. Positive turns toward +X. `rise` adds −12 to 12 metres of vertical travel, default 1.
- `yaw` adds a sweep relative to the path heading, −360° to 360°, default 0°. For a sideways slide along a curved path with a fixed heading, set yaw to the negative of turn.
- `pitch` holds the nose at −90° to 90° above horizontal, default 0°. Positive values point the nose upward.
- `bank` rolls around the aircraft's forward axis, −65° to 65°, default 15°. It peaks halfway through the clip and returns to level. Positive values lower the +X wing.
- `duration` spans .1 to 10 seconds, default 2. Apply `rotate=0,90,0` to the motion to start the whole path facing +X.

The helicopter rotors and prop-plane propeller spin around their own axles even at zero travel speed. The clip follows the specified path directly and does not simulate thrust or lift.
