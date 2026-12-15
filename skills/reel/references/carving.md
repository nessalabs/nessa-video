# Carved woodwork and statuary

The four components use the same placement, palette and detail controls as [architecture](architecture.md). Each starts at the bottom centre of its bounding box, faces +Z and scales along X, Y and Z with `width`, `height` and `depth`. Rotate a statue by about 60 degrees to show its profile.

```reel
video "Carved gallery"
scene detail 3s
  world style=clay shadows=12
    camera eye=3,2,6 target=0,1.4,0
    diamond-window width=2 height=2 cols=8 rows=8 palette=newar
    carved-bracket at=-.72,2,.38 width=.65 height=.85 palette=newar
    carved-bracket at=.72,2,.38 width=.65 height=.85 palette=newar
    stone-guardian at=-1.55,0,.6 rotate=0,30,0
    gilded-animal at=1.55,0,.6 rotate=0,-60,0
```

- `carved-bracket width=1 height=1 depth=1` connects its rear foot to a forward bearing beam. Set the Z position half a depth out from the wall. The forks use `timber` with `trim` bands.
- `diamond-window width=1.5 height=2 depth=.24 cols=6 rows=8` places crossing timber strips in front of a recessed opaque `pane`. Columns and rows each allow 1–32. Match their ratio to the opening for square diamonds. Low detail limits the grid to 3 by 4.
- `gilded-animal width=.8 height=1.5 depth=1.2` is a standing horned quadruped with a raised tail. Set `trim` to colour its gold surface.
- `stone-guardian width=.8 height=1.5 depth=1.2` is a seated lion with a darker mane. Set `stone` for the body and base tones.

For repeated runs, put the component in a part and reuse it with `use` or `grid`. Low detail keeps the forked supports and animal silhouettes while simplifying the relief.
