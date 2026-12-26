# Humanoid motion in Reel

[Render the example](../examples/humanoid.reel) with `reel render --mute -o heights.mp4 examples/humanoid.reel`. A single run and jump drive three differently sized mannequins. All motion is generated offline.

## Human actions

Use `motion human.walk` to require a full humanoid, or `motion human.sequence` to chain actions. The existing unqualified profiles still select their original rig types. The new actions below require the `human.` prefix. The [action scenes](../examples/human-actions.reel), [stage props](../examples/ranged.reel) and [dialogue](../examples/talking.reel) are runnable examples. Use `asset performer` for facial animation or `asset mannequin` to inspect body mechanics.

| Action after `human.` | Seconds | Direction and placement |
| --- | ---: | --- |
| `precision-jump` | 1.6 | Land 1.15 m forward at the same elevation. The example platform edges are .22 and 1.02 m ahead. |
| `vault` | 1.6 | Travel 2 m over a .64 m high obstacle between .84 and 1.08 m. The right hand plants on top. |
| `backflip` | 1.65 | Take off and land on the same mark. Frame above the actor for the tuck. |
| `karate`, `taekwondo` | 2.4 | Show the block and punches from three quarters and the high kick in profile. |
| `shoot`, `archery` | 2, 3 | Attach a stage prop to the right or left hand respectively. Leave space for the left foot to step forward and out. Both hands meet for the shooting pose. The drawing hand rises to the cheek for archery. The script supplies props and any projectile effects. |
| `salsa`, `salsa-follow` | 6.4 | Two eight-count patterns at 150 bpm. Use opposite headings 1 m apart. |
| `embrace`, `slow-dance` | 3.6, 4.8 | Give both partners the same action and start time. Place them facing each other .47 m apart at native scale. |
| `joy`, `sadness`, `anger`, `fear`, `surprise`, `affection` | 2.5 | Full-body reactions with [optional face controls](face.md). |
| `talk` | Scene clock | A standalone speaker follows the scene's `say` lines. See [speech timing](face.md#dialogue). |

These are authored movements for blocking. Partner poses and obstacles use known marks. They do not adapt to arbitrary distances or differing limb lengths. Changing duration retimes the full motion, including the airborne phase. No music is generated.

### Movement references

- [Precision landings](https://pubmed.ncbi.nlm.nih.gov/24149735/), [speed vault](https://americanparkour.com/tutorials/speed-vault/), [back tuck takeoff](https://pmc.ncbi.nlm.nih.gov/articles/PMC4096086/) and [landing](https://doi.org/10.3390/jfmk8010010)
- [Punch movement](https://doi.org/10.1038/s41597-021-00801-5), [roundhouse kinematics](https://doi.org/10.1371/journal.pone.0182645) and [salsa timing](https://www.ballroomdancers.com/Dances/dance_overview.asp?Dance=SAL)
- [Embrace styles](https://doi.org/10.1016/j.actpsy.2021.103441), [body language](https://doi.org/10.1037/a0025737) and [perception of dynamic gestures](https://doi.org/10.1068/p5096)

## Rigging a character

The [bone list](../internal/movement/humanoid.go) defines 55 joint centres in metres. Names and parent relationships follow the [VRM 1.0 humanoid hierarchy](https://github.com/vrm-c/vrm-specification/blob/master/specification/VRMC_vrm-1.0/humanoid.md). Reel's own standing pose has straight legs, arms hanging at the sides, +Y up, +Z forward and +X toward the actor's left. The floor is y=0. This is a control skeleton with rigid mesh sections. It does not import VRM files or deform a weighted skin.

The hips carry the spine, chest, upper chest, neck and head. The eyes and jaw follow the head. Each shoulder carries the upper arm, forearm and hand. Each digit has three joints. Each leg has a hip, knee, ankle and toe pivot. A mapped joint may stay at its rest angle through a particular performance.

Bind each section with `use` or `asset` at its standing position. For example, a forearm drawn down from the elbow uses `use sleeve at=-.225,1.133,0 joint=rightLowerArm pivot=0,0,0`. The pivot is in part coordinates. Its resolved position overrides the corresponding default joint centre. Omitted bones still pass motion to descendants. Bind loose props in that same standing pose, omitting their pivot. Unbound objects under the motion follow the hips. Use one rig per group. Bind hip, knee and ankle vertically over one another on each leg. Put the character's heading and location on the motion line.

## Size and timing

`stature` is the desired floor-to-head height in metres, measured to the top of geometry bound to head before the performance. Bind a tall hat separately if it should be excluded from the measurement. The scale factor is stature divided by the authored head height. It scales limb lengths, attached props, stride, bob, lift, jump height and travel together. Divide a desired world-space travel distance by this factor when supplying a distance in rig space. Start time, cadence, duration and scene placement stay independent. This preserves proportions rather than predicting individual physiology from height.

Walk, jog and run share a [step clock](../internal/movement/gait.go). [Walking](../internal/movement/walk_jog.go) rolls from heel to toe with a short interval on both feet. Jogging compresses through midstance and includes a brief flight. The torso and pelvis counterrotate with a speed-dependent phase, the elbows flex and the neck compensates for trunk tilt. At each sample the [leg solver](../internal/movement/human_tracks.go) adjusts pelvis height to respect both reaches and bends each knee toward +Z. The ankle follows a prescribed path. These gaits assume flat ground. Check soles on custom footwear. Two-foot jumps include a countermovement, arm drive, forefoot push-off, flight, tuck and a cushioned landing. Duration includes recovery. Extreme combinations of height and duration can change apparent gravity.

Breathe, wave, punch and drink use [timed joint curves](../internal/movement/performance.go). They last 4, 2.2, 1.45 and 3 seconds by default. Intermediate poses preserve velocity when movement continues in the same direction. Quiet breathing distributes movement across the hips, chest and shoulders. The wave and sip begin with a glance. The punch shifts weight before extending the arm and retracts before the torso settles. Use a sequence to transition between these actions. The rig has no general hand-target or collision solver.

## Continuous shots

[Passage](../examples/passage.reel) uses one actor and one moving camera. Put the rig and its actions beside each other under `motion sequence`. To try another character, replace `asset mannequin` with a rigged part.

```reel
video "Passage study"
scene passage 12.3s
  world style=clay
    camera eye=-17,3,6 target=0,1.4,6 fov=31
    motion sequence blend=.32
      asset mannequin
      motion stairs-up steps=4 duration=2.6
      motion listen duration=1.6
      motion peek duration=1.8
      motion walk steps=4 stride=.47 cadence=2.5
      motion push-door duration=1.6
      motion run style=chase steps=10 stride=.95 cadence=2 end-cadence=4
```

The example file supplies the staircase, corner, moving door and tracking camera. The four walking steps cover 1.88 m from corner to handle mark. The door action begins at 7.6 s. The run begins at 9.2 s and the shot cuts away just before the final footfall.

- Use 2–32 actions within the scene placement budget. Set `at`, `rotate`, `stature` and `start` once on the sequence. All actions share the same forward heading. Stairs, jumps and gaits carry their landing height and distance into the next action.
- Timings add. `blend` (default .32 seconds, range .01–1) shapes the motion either side of a join without changing the shot clock. The window is limited to a fifth of each action and at most three quarters of a gait step. Reel smooths hips and upper-body curves, preserves foot targets and solves both knees again. It does not plan a route, turn corners or infer prop placement.
- Put props on the same clock. For `push-door`, use the same hinge and grip as `open-door`. Animate yaw from 0° at 29% to +90° at 88% with `ease=in-out`. The hand releases halfway through and the panel keeps moving. For the sequence above, those pose times are 8.064 and 9.008 seconds. Change the keys if you retime earlier actions.

## Blocking interactions

Render [the ten-shot example](../examples/blocking.reel) with `reel render --mute -o blocking.mp4 examples/blocking.reel`. For a first pass, put `asset mannequin` under a motion. Replace it with a rigged part to try a different character. Each action plays once and holds its endpoints. Set `duration` in seconds and use `start` for a delay. The defaults below give a starting point for rehearsing a shot. The actor has no knowledge of other geometry.

| Motion | Seconds | Staging at native scale |
| --- | ---: | --- |
| `open-door` | 2.5 | Right hand pulls a vertical handle. Hinge at (.28, 1.15, .57), handle offset (−.57, 0, −.05). |
| `open-cabinet` | 2.5 | Lower reach. Hinge at (.20, 1.04, .49), handle offset (−.42, 0, −.045). |
| `point` | 1.8 | Aim local +Z at the target. The right index extends as the other fingers curl. |
| `stairs-up`, `stairs-down` | 3 | Start on the entry landing, facing +Z. Both feet finish on the destination landing. |
| `listen` | 2.6 | Put the sound on the actor's right (−X). The head turns and tilts, then holds. |
| `peek` | 2.4 | The actor leans left (+X). Try a wall ending at X=.17 in front of the actor at Z=.51. |
| `sit` | 2 | Place a seat about .45 m high at Z=−.44. The hips move back while the feet stay planted. |
| `eat` | 3 | Start seated in the final sit pose. Use a .77 m table and a spoon attached to the right hand as shown in the example. |
| `high-five` | 1.6 | Give both actors the same clock. Use `at=.2,0,-.43` and `at=-.2,0,.43 rotate=0,180,0`. Right palms meet around 56% of the action. |

For the two pull actions, animate each hinged panel separately about its hinge. Keep yaw at zero until 36% of the action, then use `ease=in-out` to reach −53° at 74%. When changing the actor's start or duration, retime the two panel poses too. The example includes the prop geometry and keys.

For stairs, `steps=4 rise=.17 tread=.30` specifies four changes of level followed by one closing footfall. Choose 1–24 steps, .08–.22 m rise and .28–.38 m tread. The first riser is at Z=(tread + .125)/2 to clear the longer front of the shoe. Repeat every tread. End travel is steps × tread, with vertical displacement ±steps × rise. Increase duration for longer flights.

Scale the set, hinge offsets and partner marks with the character. Custom arm lengths, shoes, hand meshes or unequal heights can change contact. Review the contact frames from the intended camera before refining a take.

## Foot chases

```reel
video "Getaway"
scene escape 3s
  world style=clay
    camera eye=0,1.3,5 target=0,1,0 fov=30
      key 0s eye=-7.14,1.3,5 target=-7.14,1,0 fov=30
      key 3s eye=7.14,1.3,5 target=7.14,1,0 fov=30
    motion run style=chase steps=12 cadence=4 glance=1.2 at=-7.14,0,0 rotate=0,90,0
      asset mannequin
```

A 55-joint run uses a [separate swing path](../internal/movement/running.go). The heel rises behind the hips, the knee comes through first, then the foot reaches forward and plants. Arm drive peaks around opposite knee drive. The ordinary run uses the same timing correction.

Choose `style=chase` on a humanoid run for a stronger forward lean and tighter arms. Defaults are 1.19 m per step, 3.8 steps per second, .285 lift and .077 bob. The maximum stride is 1.58 times the shorter leg length in the standing rig. At native scale, 12 steps at cadence 4 cover 14.28 metres in three seconds. Use `glance` for an optional look back over the right shoulder, timed in seconds from the motion start. Allow about .8 seconds before the run ends. This is an authored gesture, independent of other actors.

## Cup contact

The drink is fitted to the reference wrist and mouth. Place this part beside the actor under the same motion. The handle can be modeled toward local −Z. For another mug, inspect the rim at 46%, 58% and 66% of the action. The engine does not infer a new grip.

```reel
video "Sip"
part cup
  cylinder scale=.104,.114,.104 color=#C67634
scene take 3s
  world style=clay
    camera eye=-2.4,1.5,1.8 target=0,1.3,0 fov=30
    motion drink
      asset mannequin
      use cup at=-.225,.806,-.055 rotate=180,0,0 joint=rightHand
```

## Reference and verification

The curves are original procedural approximations. Visual references included [running footage](https://commons.wikimedia.org/wiki/File:Police_running_in_North_Point_lockdown_area_20210128.gif) and [jump photographs](https://en.wikipedia.org/wiki/Long_jump). Research informed the choice of cues, without supplying recorded poses or exact joint angles.

- [Arm swing in walking](https://doi.org/10.1098/rspb.2009.0664), [bent elbows in running](https://doi.org/10.1242/jeb.197228) and [pelvis and thorax coordination](https://doi.org/10.1016/j.gaitpost.2007.05.017)
- [Countermovement and arm swing in jumping](https://pubmed.ncbi.nlm.nih.gov/2287261/) and [arm drive in vertical jumps](https://doi.org/10.1016/j.jbiomech.2004.02.021)
- [Hand trajectories in reaching](https://doi.org/10.1523/JNEUROSCI.05-07-01688.1985) and [phases of drinking](https://doi.org/10.3791/57228)
- [Stair ascent footage](https://commons.wikimedia.org/wiki/File:Man_ascending_stairs.ogv) and [stair negotiation](https://doi.org/10.1016/S0966-6362(01)00162-X)
- [Door opening](https://pubmed.ncbi.nlm.nih.gov/41418502/), [eye and hand coordination](https://doi.org/10.1523/JNEUROSCI.21-17-06917.2001) and [pointing](https://doi.org/10.1038/s41598-022-15016-w)
- [Seated eating footage](https://commons.wikimedia.org/wiki/File:Irish_People_Try_Canadian_Maple_Snacks.webm), [interaction examples](https://www.robots.ox.ac.uk/~vgg/data/tv_human_interactions/) and [boxing biomechanics](https://doi.org/10.3389/fspor.2020.598861)
- [Quiet breathing and posture](https://doi.org/10.1007/s00221-002-1040-x) and [chest and abdominal movement](https://doi.org/10.4187/respcare.01655)

Run `go test ./internal/movement ./internal/resolve` for contact, continuity, scale and attachment checks. Review frames between keys as well. Linear interpolation can leave small contact errors, and rigid pieces may show seams at large joint angles.
