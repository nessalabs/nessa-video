# Profile geometry and placement

Use these inside a world or part. Lengths are in metres. Mesh commands accept
the usual color, material, texture, inspect, motion and transform properties.
Model in local coordinates before applying scale, rotate and at.

```reel
video "Profiles"
scene demo
  world
    beam from=-2,0,0 to=2,1,0 width=.1 height=.2 color=#CC9955
    box size=2,.4,1 bevel=.06 segments=4 at=0,-1,0
    extrude depth=.3 bevel=.03 at=-2,1,0
      point -.5 -.4
      point .5 -.4
      point .5 .2
      point 0 .6
      point -.5 .2
    sweep radius=.04 sides=16
      point -2 0 0
      point -2 2 0
      point 2 2 0
    profile-loft at=1,1,0
      section -.5
        point -.7 0
        point .7 0
        point 0 .8
      section .5
        point -.4 0
        point .4 0
        point 0 .4
```

- `box bevel=...` or `beveled-box` rounds all edges. Use `size=X,Y,Z` for
  equal corner radii, then a bevel smaller than half the shortest side.
  Segments range from 1 to 32.
- `extrude` centers the depth on Z=0. The optional 45° bevel insets both caps.
  Keep the inset small enough to preserve every edge.
- Draw each profile as a simple polygon of 3–256 XY corners in perimeter
  order. Concave outlines work. Omit repeated and collinear points.
  `profile-loft` joins matching corners in increasing Z order. Keep the same
  count, winding and starting corner on every section.
- `beam` and `sweep` make capped tubes (radius .05, 32 sides by default,
  3–256 sides) or rectangular rails with `width` and `height`. For custom
  rails, indent a `profile` containing `point X Y` rows under `sweep` alongside
  the path points. The section follows the tangent through bends. Keep bends
  wide enough to avoid overlaps. Paths need 2–4096 points. A loft or sweep
  samples at most 65,536 corners across all sections.

```reel
video "Placement"
scene demo
  world
    along count=8 align=true
      point -2 0 0
      point 0 0 0
      point 0 0 3
      box scale=.1,.3,.2
    pattern
      point -1 1 0
      point 1 1 0
      sphere scale=.3
    scatter count=24 size=4,0,3 at=0,-1,0 seed=17 yaw=180 variation=.2
      cone scale=.15,.4,.15 color=#447744
```

Each placement repeats all indented geometry together. `pattern` uses the exact
points. `along` uses equal distances including endpoints (midpoint for one)
and optionally aims local +Z along the outgoing segment. `scatter` samples
a box centered at `at`. Zero height gives a flat field. The same unsigned seed
(default 0) repeats positions, yaw within ±180° in this example, and uniform
scale within ±20%. Copies count toward the scene's instance expansion budget.

See [geometry detail](geometry-detail.md) for adaptive bevels, per-point transforms, twist and taper.
