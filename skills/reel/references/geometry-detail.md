# Rounded boxes, pattern transforms and shaped extrusions

This rack uses one rounded base and three copies of a twisted fin. The fins
share a mesh, including the mirrored copy.

```reel
video "Fin rack"
scene rack 3s
  world style=clay
    camera eye=3,3,6 target=0,.6,0
    box size=4,.3,1.5 bevel=.09 segments=5 detail=auto color=#204B61
    pattern
      point -1.3 .9 0 rotate=0,25,0
      point 0 1.05 0 scale=1.2
      point 1.3 .9 0 mirror=x rotate=0,-25,0
      extrude depth=1.5 twist=105 taper=.55 steps=14 rotate=-90,0,0 color=#EE9A36
        point -.45 -.18
        point .45 -.18
        point .45 .18
        point -.45 .18
```

## Choosing a bevel

Set `size` in local units, then choose a positive `bevel` below half the
shortest side. Using nonuniform `scale` afterwards stretches the roundover.
Identical dimensions, samples and detail policy share the same geometry
across placements and colors within a script resolution.

Each box costs 12 × (2 × segments + 1)² triangles. The default of 4 costs
972 triangles. A single segment costs 108 and retains rounded normals.

- `detail=high` keeps your chosen segment count even under a world triangle budget.
- `detail=low` uses one segment.
- `detail=auto` lets the camera distance reduce small stationary boxes to one
  segment for the entire shot. Orbit cameras keep full detail without a budget.
- With `world triangles=...`, the budget controls reductions for automatic
  and unspecified detail. Without a budget, unspecified detail stays high.

## Placing copies

Each `pattern` point takes X Y Z followed by optional `scale` (one positive
number), `mirror` (x, y or z) and `rotate` (Euler degrees). These apply to
the whole indented group around its local origin before translation.
Use [along or scatter](geometry.md) for regularly spaced or seeded copies.

## Shaping a profile

On `extrude`, the XY polygon at −depth/2 stays fixed. The opposite cap turns
by `twist` degrees around local +Z and scales by the positive factor `taper`
about the origin. Both vary linearly along the depth. Negative angles reverse
the twist. Keep the profile centered for an axial twist.

Reel samples one interval per 15 degrees by default, rounded up with a minimum
of one. Set `steps` from 1 to 4095 for more control. Each step allows up to
90 degrees. The total (steps + 1) × corner count cannot exceed 65,536.
Use more steps for thin, highly twisted profiles to avoid folded faces.
Cap bevels are available on straight extrusions without these modifiers.
