# Triangle budgets for 3D worlds

Set `world triangles=120000` to target up to 120,000 triangles per frame before culling. Each placed copy counts, even if the renderer shares its mesh. Use a positive integer. Omit the property to keep the usual detail settings.

For a movie, put the set in a shared part. Use the same budget and placements in every shot. Change the camera freely.

```reel
video "Market square"
part square
  hip-roof at=0,4,0 detail=high
  colonnade at=0,0,2 height=4
  streetscape at=0,0,-16
  pavement width=24 depth=24 cols=30 rows=30
scene wide 3s
  world triangles=30000
    use square
    camera eye=15,9,20 target=0,3,0
      pose 3s eye=8,6,16
scene entrance 2s
  world triangles=30000
    use square
    camera eye=2,2,8 target=0,3,2
```

- Pin important architecture with `detail=high`. Use `detail=low` for distant scenery that should always stay inexpensive. Leave detail unset or use `detail=auto` for automatic selection under the budget.
- Reel reduces static architecture and spheres in order of estimated size on screen, smallest first. It considers camera waypoints, the paths between them, field of view and orbit. Matching shots share the same choices throughout the movie. The estimate ignores occlusion.
- Other meshes and placements with moving origins keep their original triangle counts. No objects are deleted.
- If the target is too low, `reel check` warns with the achievable minimum. Reduce repeated geometry, remove a high-detail pin, simplify imported assets or raise the target. A budget cannot override the separate expansion limit for generated geometry.
