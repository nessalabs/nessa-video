# Terrain and routes

Use metres, Y up. Give the road explicit heights. Its grade limit is a percentage of horizontal run. The engine grades the ground around the road, samples the resulting triangles for the road surface and tree roots, and excludes trees from clearings, the road, lake and vista. Clearing children use coordinates relative to the clearing centre.

```reel
video "Lake trail"
scene walk 3s
  world
    terrain width=80 depth=80 relief=8 erosion=6 resolution=120 seed=42
      clearing at=0,0,10 radius=6
        box at=3,1,0 scale=2,2,2
      road width=3 max-grade=20 lamp-spacing=4
        point 0 0 10
        point 0 0 4
        point 0 -2 -10
      lake at=0,-5,-22 width=12 depth=10
      vista from=0,-.3,-10 to=0,-5,-22 width=6
      forest count=100 spacing=3 height=5 branches=1
    camera eye=0,2,12 target=0,0,-10
```

Run `reel review --world -o review scene.reel`. Add `--structure` to skip drawing.
Read shots[].audit.terrain in review.json for world-space Route and Vista arrays and the first blocker found for each. At the shot midpoint Reel sweeps a 60 cm square upright body from 18 cm to 1.85 m above the route centreline along each segment. It also tests one sightline excluding its target. Low objects, missing floor support, wider paths and motion outside the snapshot need separate review. Grade is the authored maximum before surface sampling. Keep terrain upright.

One road (2–64 points), lake, forest and vista per terrain. Up to 32 clearings. Resolution is cells per axis (8–320). Forest count is a target capped at 5000. Lower count or spacing if the reported placement falls short. Use a fine enough grid for the road width. Avoid crossing paths and overlapping water and clearings. Vista shapes the land before clearings and roads, so check the resulting sightline. The lake is a static ellipse.

## Landscape detail

Set erosion=1 through 32 for thermal erosion passes before road shaping and flattening. This also adds slope-dependent rock, grass and snow patches and clustered outcrops. The default 0 preserves the simple terrain. Set branches=1 on forest for instanced branch clusters. The web walk switches to a simpler silhouette beyond 55 m.

## Web walks

Run `reel export --web -o walk.html scene.reel` for a self-contained snapshot. Select a scene and time with --scene and --at. A modern browser with WebGL and gzip DecompressionStream is required. The initial camera should be near standing eye height. Use WASD, arrow keys or touch controls, and drag to turn. The first terrain with a route provides guided travel when the sweep is clear. Start, slider and viewpoint controls teleport. The free walker samples triangle support, blocks slopes over about 35 degrees and tests a 60 cm body with 18 cm step clearance. It does not simulate gravity or moving obstacles.

The web renderer provides planar reflections, ripple distortion and edge transparency on generated lakes and horizontal boxes marked inspect=water. Keep those labels reserved, including pine and trunk for forest detail. Native movies and GLBs use opaque surfaces. Browser rendering uses Three.js with its own sky, fog and light.

Add --serve for a temporary room with up to 24 visitors. Share the printed URL only with intended guests. Localhost is the default. For trusted LAN testing, --listen may specify the host's LAN IP and port. The server is plain HTTP without accounts. Anyone with network access and the room URL can join. Positions are exchanged in memory, expire after four seconds of inactivity and are removed on process shutdown. Sharing the HTML by itself provides solo mode.

The embedded browser runtime is built in cmd/reel/walk with npm ci and npm run build before rebuilding the Go binary.
