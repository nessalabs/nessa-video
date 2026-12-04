package main

var guide3DTopics = map[string]string{
	"material": `Give a surface a name so several parts can share its tint and finish.
For common surfaces, import any of these bundled names at the top of the file:

  import { sandstone, slate, terracotta, limewash, oak, iron, silver, copper, brass } from "std:materials"

Set material=sandstone on a shape, or material=sandstone color=#A09481 to tint it.
In studio lighting, finish=stone gives a rough matte surface with mottling and
fine flecks. The marks stay on the object as it moves. For a custom palette,
in materials.reel, declare each material at file scope after any imports.

  material cabinet-wood finish=wood color=#895A3D
  material screw-metal finish=metal color=#895A3D
  material drum-brass finish=brushed-metal color=#D4A653

Import the materials in the file that builds the geometry.

  import { cabinet-wood, screw-metal } from "./materials.reel"
  part panel surface=cabinet-wood
    box scale=3.8,.14,1.29 material={surface}
  part fastener
    cylinder scale=.12,.02,.12 material=screw-metal

Change the cabinet declaration to color=#386D99 to recolor every cabinet-wood
surface. Wood adds grain in the object's local frame. Metal catches highlights
as the view moves. Omit finish for the ordinary surface response. An explicit
color= on geometry overrides its tint and keeps the selected finish.
Material names supplied as part props must be in scope in the geometry's file.
For a native studio-lit preview, set style=studio on the world. Metal picks up
bright studio lights. Wood has fine, irregular fibers along the object's
local X axis and a softer sheen as the camera orbits. Use finish=brushed-metal
for fine directional marks that travel with a metal surface.
On the world, shadows=6 shadow-softness=.28 keeps contact tight and softens
shadows from higher objects. The first number is the shadow-map width in metres.
Add studio-falloff=1 to place four studio lights around the camera's initial
subject. Metal reflects their rectangular shapes as the camera or object
moves. Surfaces farther from the lights fade into a dimmer surround.
Try reel render --audio examples/music-box/score.wav examples/music-box-blue.reel.
Use reel render --renderer cycles FILE for physically traced light, reflections
and shadows in Blender. Set --samples 32 for quality or --scale .5 --samples 8
for a draft. Both renderers use the same named materials and evaluated poses.
See examples/music-box/materials.reel and examples/music-box/case.reel.
`,
	"repeat": `Make a straight row in a world, part or repeated group:
  repeat 6 at=-.75,0,0 step=.30,0,0
    box scale=.04,.45,.04 color=#A8B2AF

The first copy starts at the optional at= position (default 0,0,0).
Each later copy moves by one more step in the group's local axes. A copy
can contain several shapes or animated parts. Meshes and motion are shared.
Use a count prop for a configurable row, or nest rows for a grid:
  part grille slots=12
    repeat {slots} step=.04,0,0
      box scale=.01,.45,.02

Use radial count=12 axis=y for a full circle. Keep individual placements
when each item has its own position or timing. See examples/weaving-loom.reel.
`,
	"align": `Name points in the object's own frame. One-based indices address emitted geometry.
  box name=deck scale=2,.15,1
  landmark center on=deck bounds=center
  landmark pin on=deck bounds=.5,1,.5
  landmark rim on=deck bounds=1,1,.5
  landmark mid between=pin,rim fraction=.5
  landmark crossing intersect=nw,se and=ne,sw

For an actual mesh edge use on=shape edge=1,2 fraction=.5. For a triangle
use on=shape triangle=1 weights=.2,.3,.5. On multipart meshes select surface=N.
Bounds are local extents. A bounds point on a curved object may be in empty space.
Use a path knot or a tube rim to keep a joint tied to an authored feature.

  use pointer snap=rig.pin pin=hole aim=tip toward=rig.rim

The child pin meets rig.pin. Its hole-to-tip axis points toward rig.rim.
Both receiver points live in the same rigid frame. Omit aim/toward for a
free pivot. The receiver's rotation carries the child. Scale stays authored.
Check both constraints over the whole shot without rendering a frame:
  reel inspect --summary --measure needle.hole,table.center,needle.tip,table.edge FILE
`,
	"place": `Import place from "std:actions" at the top. In a world or a part:
  use jug as=cargo
    do place from=pickup.seat to=cart.seat via=lane duration=4s delay=1s

Use via=lane to share a named path. Its interior knots set the route.
For a one-off curve write via="0,.21,.82 0,.045,.25" (interior bends only).
Omit via for straight travel. The source at pickup and the destination at
landing always supply the ends. The child origin (or pin=localName) stays
on the source first, then rides the destination.
Place preserves the child's authored orientation. Set your own world camera:
  camera follow=cargo eye=.4,1,4 target=0,.25,0 fov=34
Use a fixed eye/target for an overview. See examples/village-place.reel.

An action can wrap another action, a procedural driver or an ordinary pose track:
  action deliver via
    do place from=counter.seat to=cart.seat via={via} duration=3s
`,
	"walk": `Import { walker, walk } from "std:people". In a world or a part:
  path lane
    point -2 0 0
    point 0 0 .8
    point 2 0 0
  use walker as=neighbor coat=#627F55 hat=#BB9659
    do walk via=lane duration=5s stride=.74

Walk turns local +X along the ground route. Stride is metres traveled per full
gait cycle. Give walkers different colors, phases, routes or stride lengths.
For your own joint, indent this under use:
  oscillate clock=travel rotate=0,0,25 period=.8s phase=.5
With walk, travel distance sets the phase. Else period sets a time-based cycle.
Use the scene clock (omit clock=travel) for independent machine or waving motion.
For a brief vibration use oscillate rotate=3.5,0,0 period=.124s start=.79s duration=.32s.
An absolute stop=1.11s gives the same interval.
`,
}
