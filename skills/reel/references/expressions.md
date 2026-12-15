# Parametric construction

```reel
video "Display stand"
scene stand 2s
  world style=clay
    material oak color=#9D6124 roughness=1/2 surface=timber
    part rack span:number=4 count:int=3 paint:color=#FFAA44
      box id=base scale={span},.25,2 material=oak
      repeat count={count}
        box on=base offset=(({index}+.5)/{count}-.5)*{span},0,0 scale=.5,{i}/2,.5 color={paint}
    anchor origin at=0,0,0
    use rack id=stand attach=origin span=2+2 count=4
    box id=cap on=stand clearance=.1 scale=4,.1,2 material=brass
    box under=stand scale=4,.25,2 material=walnut
    sphere attach=cap.right scale=.3 material=porcelain
    box align=cap.top offset=0,0,-2 scale=4,.1,.2 material=oak
```

Use decimal arithmetic with `+`, `-`, `*`, `/` and parentheses in numeric 3D properties, vector components and profile coordinates. Quote values containing spaces. Multiplication and division bind first. The resolver substitutes part values before evaluating each component. Counts must be whole numbers.

Part defaults can declare `number`, `int`, `color` (#RRGGBB), `vec3`, `bool` or `string`. Untyped defaults still work. Use `repeat 4` or `repeat count=4` for 0 through 1000 iterations within the shared instance budget. Each iteration has its own `{index}` starting at zero and `{i}` starting at one. Nested loops use the innermost index.

## Placement

Declare a point with `anchor` or name a previous object or group with `id`. Each part keeps its own names. To refer to a part from outside, name the `use` instance. Placement uses the transformed triangle bounds at time zero, so motion after placement is independent.

- `on=stand` puts the bottom of the new object on the top of the stand. `under=stand` does the reverse.
- `attach=origin` matches centers. `attach=cap.right` mates opposite faces. `align=cap.top` matches the two top faces.
- Faces are `left`, `right`, `top`, `bottom`, `front` (+Z), and `back` (−Z). The remaining axes center automatically. Add nonnegative `clearance` along the outward face normal and `offset=x,y,z` for a final shift in parent coordinates.

## Materials

Declare a material in a world or inside a part before its first use. Module parts carry their own declarations. Material properties include `color`, `texture`, `surface`, `metallic`, `roughness`, `emission`, `repeat` and `albedo`. Apply a material to an object that accepts those properties. Explicit properties on the object win. The built-in finishes are `brass`, `walnut` and `porcelain`.
