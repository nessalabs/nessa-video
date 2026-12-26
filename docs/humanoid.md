# Humanoid motion in Reel

[Render the example](../examples/humanoid.reel) with `reel render --mute -o heights.mp4 examples/humanoid.reel`. A single run and jump drive three differently sized mannequins. All motion is generated offline.

## Rigging a character

The [bone list](../internal/movement/humanoid.go) defines 55 joint centres in metres. Names and parent relationships follow the [VRM 1.0 humanoid hierarchy](https://github.com/vrm-c/vrm-specification/blob/master/specification/VRMC_vrm-1.0/humanoid.md). Reel's own standing pose has straight legs, arms hanging at the sides, +Y up, +Z forward and +X toward the actor's left. The floor is y=0. This is a control skeleton with rigid mesh sections. It does not import VRM files or deform a weighted skin.

The hips carry the spine, chest, upper chest, neck and head. The eyes and jaw follow the head. Each shoulder carries the upper arm, forearm and hand. Each digit has three joints. Each leg has a hip, knee, ankle and toe pivot. A mapped joint may stay at its rest angle through a particular performance.

Bind each section with `use` or `asset` at its standing position. For example, a forearm drawn down from the elbow uses `use sleeve at=-.225,1.133,0 joint=rightLowerArm pivot=0,0,0`. The pivot is in part coordinates. Its resolved position overrides the corresponding default joint centre. Omitted bones still pass motion to descendants. Bind loose props in that same standing pose, omitting their pivot. Unbound objects under the motion follow the hips. Use one rig per group. Bind hip, knee and ankle vertically over one another on each leg. Put the character's heading and location on the motion line.

## Size and timing

`stature` is the desired floor-to-head height in metres, measured to the top of geometry bound to head before the performance. Bind a tall hat separately if it should be excluded from the measurement. The scale factor is stature divided by the authored head height. It scales limb lengths, attached props, stride, bob, lift, jump height and travel together. Divide a desired world-space travel distance by this factor when supplying a distance in rig space. Start time, cadence, duration and scene placement stay independent. This preserves proportions rather than predicting individual physiology from height.

Walk, jog and run share [foot paths and timing](../internal/movement/gait.go). The torso and pelvis counterrotate with a speed-dependent phase, the elbows flex and the neck compensates for trunk tilt. At each sample the [leg solver](../internal/movement/human_tracks.go) adjusts pelvis height to respect both reaches and bends each knee toward +Z. The ankle follows a prescribed path. Ground is flat. Check soles on custom footwear. Two-foot jumps include a countermovement, arm drive, flight, tuck and landing. Duration includes recovery. Extreme combinations of height and duration can change apparent gravity.

Breathe, wave, punch and drink use [timed joint curves](../internal/movement/performance.go). They last 4, 2.2, 1.45 and 3 seconds by default. Intermediate poses preserve velocity when movement continues in the same direction. These are separate actions. Blending actions, solving arbitrary hand contacts and part-to-part collision response are outside this implementation.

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

Run `go test ./internal/movement ./internal/resolve` for contact, continuity, scale and attachment checks. Review frames between keys as well. Linear interpolation can leave small contact errors, and rigid pieces may show seams at large joint angles.
