# Review a 3D scene in two passes

## 1. Check shape and framing

If you can view images, start with `reel review -o draft scene.reel`.
Read the compact `draft/sheet.png` and the terminal warnings. Each page
covers up to four shot midpoints, in script order from left to right then
top to bottom. More pages follow as `sheet-002.png` and so on, listed in
`review.json` under `sheets`. Open individual PNGs for details. Use
`--backend metal` for Metal lighting and materials on supported Macs.

For text-only review run `reel review --text --watch -o plan scene.reel`.
This skips rendering. The assembly tree and camera plan update on each save.
Choose `--depth 1` for major assemblies or `--depth 3` to inspect their children.
The earlier `--structure` flag is an alias. Use the remaining checks selectively.

Build the large forms first. Label the smallest detail that must stay visible with `inspect="crest"`. Give the camera its final path before adding fine detail. For a three-second shot in `scene.reel`, run

```sh
reel check --timeline scene.reel
reel check --surfaces scene.reel
reel inspect --from 0 --to 3 --every-frames 12 --ascii --bounds scene.reel
reel inspect --at 2.95 --focus crest --guides safe --position scene.reel
reel review --backend cpu --scale .5 -o draft scene.reel
```

Use the ASCII map to spot a clipped silhouette or a subject that drifts off center. Times are relative to the whole video. Use `--json` for projected rectangles and IDs. Bounds include hidden geometry, so check the actual image for occlusion. The surface check flags coincident faces of differently colored axis-aligned boxes at scene start. It can flag interior faces and miss rotated ones.

Open `draft/index.html` and compare each shot with its reference. The folder also contains `review.json` and a PNG per shot. Check the end of moving shots separately. A crest can start in frame and disappear during a push-in.

## 2. Check light and materials

On a Metal-capable Mac, try this complete `scene.reel`. Keep the camera and geometry fixed while tuning the light.

```reel
video "Crest"
  size 1280x720 fps 24
scene detail 3s
  world style=clay shadows=8 light=-1,2,1 sun-color=#FFE9CC sun-power=1.1 ambient-color=#D6E7FF ambient-power=.8 exposure=1
    camera eye=3,2,5 target=0,1,0
      pose 3s eye=1,1.8,3.8
    point-light at=1,2,1 color=#FFBC75 power=1.5 range=3
    box scale=5,.2,5 at=0,-.1,0 surface=stone color=#BFAC99
    box scale=.6,1.4,.6 at=0,.7,0 surface=timber color=#80543B roughness=.7
    sphere inspect="crest" at=0,1.7,0 scale=.6 surface=gold color=#EAB95C metallic=.9 roughness=.32
```

For textured wood, replace `surface=timber color=#80543B` with `albedo=oak.jpg repeat=2,1`. Supply a PNG or JPEG relative to the script. The default tint is white. Use either `albedo` or `texture` on a primitive. Metallic and roughness range from 0 to 1. Use `emission=.2` to brighten a surface and a point light to illuminate nearby objects. Up to four point lights are supported. Only the sun casts shadows.

```sh
reel review --backend metal --scale .5 -o lit scene.reel
reel still --backend metal --at 2.95 -o end.png scene.reel
reel render --backend metal -o scene.mp4 scene.reel
```

Compare the drafts for lost shadow detail, washed-out highlights and texture scale. Check thin edges at full resolution and watch the final move for shimmer. Metal requires static objects and `style=clay`. Camera motion is supported. CPU previews are useful for placement and do not reproduce Metal lighting and finishes.

## Check a matching camera during edits

```sh
reel review --watch --geometry --temporal --scene approach --reference photo.jpg --backend metal -o draft scene.reel
```

The reference goes before each midpoint on the sheet. Match the framing before interpreting edge density, blue sky or brightness differences. These are sampled warnings, not a fidelity score. Inspect `review.json` for measurements. Temporal review samples one frame on either side of the midpoint when possible. It also saves a `timeline-NNN.png` strip for each eligible shot with the first, middle and last frames so you can check for obstructions. Motion can trigger it and intermittent defects can escape it. Both options require images. For fast structure checks use `--text --geometry`. The support check traces touching posed bounds to Y=0. A disconnected group gets one representative line. Deep box overlaps can be deliberate joints. Inspect the named parts before changing them.

Watch rechecks the entry file after saves. Self-contained 3D scripts can reuse parsed blocks, compiled leaf parts and unaffected shot previews. A change to a shared part invalidates its transitive users. Edits that shift source lines can invalidate later blocks. Imports, external maps, dynamic references, automatic detail and mixed scripts may fall back to a full rebuild. Restart to reload a changed reference photo or external asset. Each process keeps its own cache with fixed review options.

## Find expensive components

Every review includes the number of triangles before culling and the number stored in distinct meshes. Use `--text` or `--geometry` to see the five largest contributions by source line. The complete breakdown is in `shots[].audit.cost.components` in review.json. Each draw object belongs to its deepest authored component. Repeated source lines accumulate across placements.

```sh
reel review --backend metal --profile --scale 1 --scene approach -o costs scene.reel
```

Profile mode also times the full midpoint and the five largest components rendered separately, with one warm-up and the median of three rasterizations per measurement. Each isolated time includes frame overhead and omits occlusion and shadows from the other components. Don't add these times or treat them as exact savings. Compare a complete frame before and after edits. Use [triangle budgets](budget.md) to simplify eligible geometry for all matching shots together.
