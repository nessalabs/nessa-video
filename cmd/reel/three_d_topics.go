package main

var guide3DTopics = map[string]string{
	"tube": `Draw an open round tube from a series of points in metres.

  tube name=handle radius=.04 sides=16
    point 0 0 0
    point .2 .4 0
    point .5 .4 0
  landmark tip on=handle end=end angle=90

If another object follows this route, put the points under path route and use
tube path=route. Both forms interpolate the same centerline and support rim
landmarks, opening, color and named materials. Each tube has one path source.
`,
	"rim": `Anchor a label, marker or joint to the polygon an agent actually rendered.

  lathe name=casting sides=12
    point .78 -.09
    point .92 .03
    point .87 .09 name=lip
  landmark pointer on=casting rim=lip angle=28
  callout "Cast rim" target=pointer

Name any lathe point or loft section with name=ID. The landmark follows that
row after other rows are inserted, paint changes, or sides changes. angle is in
degrees (default 0). On a lathe, 0 points to +Z and 90 to +X. On a loft, 0
points to +X and 90 to +Y, measured before the two ellipse radii are applied.
Between samples the point lands on the straight mesh edge. A lathe cutaway
rejects angles beyond its retained arc. A zero-radius tip has no rim.

rim=start and rim=end select the first and last authored rows. rim=row:N selects
a one-based row. On a lathe, top and bottom select the outer edge at maximum
and minimum Y. Each material of a painted shape shares the same authored rim.
Place or animate the enclosing part to carry its landmark, marker and label.
See examples/porthole-rims.reel.
`,
	"sweep": `Bend a custom cross-section along a named path in the same world or part.

  path rail
    point 0 0 0
    point 0 0 1
    point .8 .1 2
  sweep path=rail up=0,1,0 color=#6A8891
    outline -.3,-.15 .3,-.15 .3,.15 -.3,.15
    hole circle radius=.085

Use the same outline and hole rows as extrude. Both ends are capped around the
openings. The second profile axis starts toward up projected across the path.
The default is world +Y, or +Z at a vertical start. The section then turns with
the path without introducing extra roll. Make tight bends wider than the profile
to avoid self-intersection. Wrap the path and sweep in a part to place or animate
them together. Followers can use the same path. Measure a finished sweep with:
  reel inspect --focus rail --section end,knot:4 --expect-openings 2x.225x.230 examples/swept-rail.reel
`,
	"extrude": `Cut a closed plate, frame or gasket from a flat XY outline.

  part mounting-plate spacing=.55
    extrude depth=.12 color=#477C8E
      outline -1,-.6 1,-.6 1,.6 -1,.6
      hole circle at=-{spacing},0 radius=.10
      hole circle at={spacing},0 radius=.10
      hole -.15,-.2 .15,-.2 .15,.2 -.15,.2

The two flat faces are at Z = -depth/2 and +depth/2. Use exactly one outline
and any number of holes. Each row accepts X,Y pairs or circle radius=R with
optional sides=N (default 32). A row can use scale=X,Y and then at=X,Y.
Either winding works. Keep each hole strictly inside and clear of other holes.
Use named materials, landmarks and placements on the resulting solid.
Run reel check examples/outline-workshop.reel for a window, mount and gasket.
`,
	"lighting": `Light an outdoor scene with two independently colored sources:

  world style=daylight light=-.5,1,.6 sun-color=#FFD69F sun-intensity=.8 sky-color=#BCD9FF sky-intensity=1.2
    box color=#DDDDDD

light points from the surface toward the sun. sun-color sets the direct emitter
and sky-color sets the broad fill. Colors are six-digit sRGB. Omit either for its
preset hue. Each intensity ranges from 0 (off) to 16, with 1 as preset power.
In native, specifying any source control selects separate sun and sky shading.
bg sets the visible backdrop. These controls work in native and Cycles renders.
For scenery behind the meshes, use world backdrop="skies/dawn.jpg". A 2:1
equirectangular JPEG or PNG (up to 16,777,216 pixels) wraps around the camera.
Image center faces -Z, the right quarter faces +X, the left quarter faces -X,
the seam faces +Z and the top is +Y. Camera rotation changes the view. Lighting still comes from the
authored lights. Transparent PNG pixels reveal bg; transparent Float hides
the entire background.

Aim a rectangular lamp at a placed component in any world style:

  world style=studio
    area-light door-fill at=-2,4,3 aim=front-door width=2 height=1 power=80 color=#FFE8D2 only=@aim
    use doorway as=front-door

Position, width and height are in metres. Power is total radiant watts (default
100), size defaults to 1 x 1, and color defaults to white. aim follows the
world-space bounds center of one component at each frame. only=@aim lights
that component and its descendants. Omit only to light everything, or select
other receivers by part name, instance alias, inspect label or exact 3d/... path.
Native samples four points on the rectangle for diffuse fill with angular and
distance falloff. Its sun shadows are independent. Cycles traces the rectangle's
shadows, reflections and indirect light. Linking limits direct illumination.
`,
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
For outdoor scenes, use world style=daylight light=-.5,1,.6. The vector points
toward the sun. Sky fill lights the shaded sides of buildings and foliage, and
metal reflects the sky. Both the native renderer and Cycles support this style.
Run reel 3d help lighting for source colors and intensities.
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
