# Whole buildings and stepped bases

Use a single line per building inside a world or part. All start at ground centre with entrances toward +Z. Rotate around Y to face a square. These are architectural types with adjustable proportions. Use measured dimensions and add site-specific objects separately.

```reel
video "Courtyard"
scene arrival 4s
  world style=clay shadows=12
    camera eye=16,6,28 target=0,7,0
    pagoda width=18 tiers=9 tier-height=.64 setback=.55 stair-width=3.2 levels=3 guardians=true tile=#634533 timber=#402319 fascia=#CF3018 stone=#A77B55
    palace at=0,0,-17 width=30 bays=11 detail=low
    townhouse at=-17,0,3 rotate=0,90,0 floors=4 detail=low
    plinth at=13,0,4 width=4 depth=5 tiers=2 tier-height=.3 steps=2
```

- **pagoda** defaults to `width=14 tiers=4 levels=3 bays=7 taper=.76`. Width spans the square masonry base. Each roof spans about 1.25 times the top landing width, multiplied by taper for each higher level. Levels count roofs (1–6). Bays count ground gallery intervals per side (2–12). Odd counts leave the central entrance clear. Taper ranges from .55 to .95. Set `rise` for the first roof, normally 23.5% of its span. Roofs include raised hips, fascia, struts and a turned pinnacle. Use `tiers=0` to mount the building directly on a separate platform.
- **plinth** defaults to `width=12 depth=12 tiers=3`. Depth defaults to width. Both plinth and pagoda accept `tier-height` (4.5% of the shorter side), `setback` per side per tier (normally .86 times tier height, limited to keep a landing), `steps=4` per tier, `stair-width` and `guardians=false`. Use 1–16 tiers and 0–10 steps. Zero steps omits stairs and guardians. The inset stair starts slightly beyond the front edge. Leave room for the paired sculptures if enabled. The deck height equals tiers times tier height. Its width equals width minus twice the setback times (tiers minus one).
- **townhouse** defaults to `width=8 depth=6.4 floors=3 floor-height=3 bays=3`. **palace** defaults to `width=24 depth=7 floors=3 floor-height=3 bays=9` and adds a top gallery and a lower canopy on multi-storey wings. Floors range from 1 to 6, bays from 1 to 16. Width and depth measure walls. Depth defaults to 80% of width capped at 7. Roof rise defaults to 28% of the shorter side. Arrange separate wings around an open court.
- All default to `palette=newar`. Use the [architecture](architecture.md) colour overrides, placement, inspection and detail controls. Reserve high detail for close views. Use `detail=low` on distant rows to simplify the lattice, roof ribs and carvings.
