# Architectural components

Use these inside a 3D world or part. Width follows X, height follows Y and depth follows Z. The front faces +Z. All accept `at`, `rotate`, `scale`, `inspect` and `description`. Place runs along Z with `rotate=0,90,0`.

```reel
video "Covered gallery"
scene approach 3s
  world style=clay shadows=12
    camera eye=9,5,14 target=0,2,0
    pavement width=18 depth=16 palette=slate
    terrace width=10 depth=6 height=1 steps=6 palette=newar
    facade at=0,1,-2 width=8 bays=5 palette=newar
    colonnade at=0,1,2 width=8 bays=5 palette=newar
    balustrade at=4.6,1,0 width=4 rotate=0,90,0
    hip-roof at=0,4.1,0 width=11 depth=7 rise=2 lift=.45 palette=newar
```

## Dimensions and placement

- `hip-roof` uses the eave centreline height at the footprint centre. Defaults are `width=10 depth=6 rise=1.8 ridge=5.2 lift=.432 curve=1.6 thickness=.168 tiles=32 courses=9 rafters=true finials=true`. Omitted rise, ridge length, corner lift and thickness adapt to dimensions. Use `ridge=0` for a pointed roof. Set `curve=1 lift=0` for straight planes. Tiles run across each face (4–128), courses run up it (1–48), with at most 2048 cells per face. Thickness extends down. Finials project above the ridge.
- `terrace width=10 depth=6 height=1` starts at base centre. Its plinth includes steps projecting beyond the front edge. Defaults aim for .18 rise per step, run 1.7 times height and stair width 32% of width. Steps range from 0 to 128. Override with `steps=8 run=2 stair-width=3` or remove with `steps=0`.
- `colonnade width=8 height=3 bays=5` and `balustrade width=8 height=1 bays=5` span the outer post centres. Use 1–128 bays. Override `diameter` for post thickness. The origin sits at the bottom centre. A bay is one interval between posts.
- `facade width=8 height=3 bays=5` includes wall, sill, lintel, posts and framed windows. `window width=1.5 height=2` has a dark pane. `lattice` leaves the openings clear. Both default to one bay. All three start at the bottom centre and accept `cols=5 rows=4` per bay. Openings allow 1–64 bays with 1–32 rows and columns each.
- `streetscape width=30 count=6 floors=3 depth=5 seed=0` creates an adjoining row of houses facing +Z, centred at the base. Width spans the whole row. Floor heights scale with average house width. Seed varies house widths, setbacks, heights, window counts and roof pitches. Use `detail=low` for distant skylines with flat openings or `high` for raised frames and timber trim. Count is 1–64 and floors 1–12, with at most 384 floors in total.
- `pavement width=8 depth=12 cols=10 rows=16` places its walking surface at Y=0. Each patch accepts 1–64 rows and columns. For a 62 × 108 m plaza use `grid cols=2 rows=2 step=31,0,0 row=0,0,54 at=-15.5,0,-27` with an indented `pavement width=31 depth=54 cols=38 rows=56`. `street` adds raised curbs along both sides outside that width. `ornament width=.4 height=.8` is a turned finial with its base at the origin.

## Materials and distance

Choose `palette=vermilion` (default), `newar` (terracotta, brick, dark timber and scarlet fascia), `jade`, `ochre` or `slate`. Override individual colours with six-digit hex on `tile`, `fascia`, `timber`, `stone`, `trim`, `wall` or `pane`. For example, `hip-roof palette=jade trim=#EAC16A`.

Default `detail=high` retains all geometry. Use `detail=low` for distant repetitions. With `detail=auto`, static instances can use simpler meshes for small projected surfaces throughout the shot. The choice accounts for the entire camera path and stays fixed during playback. Orbit cameras and animated placements keep full detail. Use a fixed level across matching cuts. Define a part once and repeat with `use` or `grid` to share meshes.
