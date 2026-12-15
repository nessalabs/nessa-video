# Place objects in furniture and other parts

Use a named `slot` under `asset` or `use`. A bookcase has a `shelf` slot on each row. Count from 1 at the bottom. Replacing one shelf keeps the default books elsewhere. An empty slot clears one shelf. Set `books=0` to start with empty shelves. Both tables have a `top` slot.

```reel
video "Reading corner"
  size 960x640 fps 24
scene demo 2s
  world style=clay shadows=30 bg=#EFECE6
    camera eye=1.7,1.65,3.45 target=0,.78,0 fov=37
    asset bookcase at=-.7,0,0 rows=4 pitch=.39 width=1.18 books=7
      slot shelf row=1 gap=.08
        asset book-row count=8 width=.35 tint=#C66E40
        asset vase
      slot shelf row=3 align=right
        asset radio
        asset mug
      slot shelf row=4
    asset dining-table width=1.3 at=.84,0,0 height=.77
      slot top gap=.11
        asset vase
        asset laptop
        asset mug
    asset coffee-table diameter=.73 at=-.43,0,1.04
      slot top
        asset mug
```

Reel measures each child's initial bounds in parent coordinates. It rests each item on the surface, centres it in depth and packs from left to right with a default .02 m gap. The group accepts `align=left`, `center` (default) or `right`. Width, depth or height overflow produces a diagnostic. Circular tops use a conservative rectangle around all items. Parent transforms and pose keys carry the group. Fit applies at time zero. Animated objects can subsequently leave the socket.

Use rotation and scale on individual items. Child translations are cancelled by automatic placement. Group several pieces into one part to preserve relative offsets. Use local parts and materials from the calling scope. A nested object can have its own slots.

## Define your own support

Inside a part, declare a socket directly under the part. Its `at` is the centre of the bottom surface in local metres. Give width and depth, or a diameter. Optional `height` limits clearance. With `rows` greater than one, set `pitch` for the vertical distance between floors. Height then defaults to the pitch. Optional nested geometry supplies default contents, using `justify=left|center|right` and `gap` for that default group.

```text
part plinth span:number=.8
  box at=0,.1,0 scale={span},.2,{span}
  socket display at=0,.2,0 width={span} depth={span}
    sphere scale=.2
```

Place it with `use plinth` and indent a `slot display` containing a replacement. Socket names are local to each part. All slots accept 1-based row indices. Specify each row at most once.

The bookcase leaves width minus .072 m, depth minus .018 m and pitch minus .03 m clear. A standalone `book-row` takes count, total width, height, depth, tint and band. Use a positive count. For the dining table the flat span excludes .015 m on each edge. The coffee table uses the flat inner 98.6% of its diameter.
