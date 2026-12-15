# Reel authoring and engine standards

Reel should let a small local model describe a complete scene or single-player game in a short, readable script. Keep the cost of the simplest use low.

**Core game tenet** — Make the first playable version fast and cheap to author and polished enough to keep playing. Read [the game vision](docs/game-vision.md) when choosing defaults, APIs or tradeoffs. Test a short game end to end, then change one thing and replay. Report iteration cost alongside play quality.

1. Search `reel assets --json QUERY` before building a model. Use `asset NAME` for bundled parts, or `use NAME` for local and imported parts. Prefer an explicit, versioned import when distributing a script across releases.
2. Separate structure, appearance, motion, and interaction. Define structure in a typed .reel part, derive dependent positions from its parameters, and forward relevant properties into children. New colorways and sizes should be arguments. Share a structural family wherever the constraints are the same.
3. Use metres, Y up, front +Z and a stable floor pivot. Declare named supports, attachment points and joint roles. Compute placement from actual bounds or authored sockets. Keep contents, accessories, wheels and hands attached across the stated range. A rotated or scaled parent must carry all children. Avoid global name lookups and per-asset engine branches.
4. Compose small capabilities. A bookcase is repeated supports with replaceable contents. A vehicle can follow a path, steer and optionally operate a crane. A character may jump while climbing. A directed motion clip and an interactive controller have different contracts. A static prop needs neither. Expose only controls with visible, physically coherent effects.
5. Keep engine additions generic. Prefer expressions, local anchors, grids, shared meshes and existing placement tracks. Add a primitive when it serves multiple families, enforces an invariant or eliminates substantial repeated work. Keep expensive resources lazy, bounded and deterministic. Measure before claiming speed or token savings.
6. Treat an example as an executable contract. Build the binary after editing embedded parts. Check standalone declarations, custom values, anchors, min/max slider values, rig contacts, visual samples, offline export, reset and interaction where applicable. Keep regression tests for reported bugs. Run Go tests, vet and git diff --check. Rebuild embedded web bundles from their readable source. Report what was exercised and where approximations remain.
7. Keep the bundled skill, CLI, catalog and examples in sync. Do not hand-maintain a second physics implementation when the same profile can be compiled or shared. Preserve local-only operation unless publication is requested.

See skills/reel/references/assets.md for examples and current limitations.
