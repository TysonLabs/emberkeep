# Fine detail: a world down to 3 cm (#459)

This is the contract every builder of #459 works to. It says how the fine
detail of the world is derived, meshed, lit, drawn by distance, made again
after an edit, freed, budgeted and configured, and who owns which file.

**Status.** The foundation is built: package `internal/detail` with its
types, a first plain mesher and a first recipe; the chunk mesher's `Dressed`
mesh; the light of a point (`mesh.Lighter`). The client does not draw
detail yet: the game looks as before. Every number under "Budgets" is a
first proposal and **not measured**. Part 1 of #459 measures them.

## The fixed decisions

These come from the epic and are not open here.

1. The 0.5 m block stays the base of the world, the saves, the network,
   physics and editing. Detail is **drawn** by the client over blocks. It is
   derived from the blocks and the Keep's plan, the same on every machine.
   Nothing of it is saved or sent.
2. Two sizes: **small cubes** of 6.25 cm (8 a block; `detail.Cubes`, the
   same grid as a parted block) with several materials in one block, and
   **voxels** of 3.1 cm (16 a block; `detail.Voxels`) for pieces.
3. Distance: 3 cm to about 48 blocks, 6 cm to about 96, 12 cm to about 192,
   then plain blocks. A quality setting lowers or switches off all of it.
4. What you see is close to what you bump into: within about 1/8 block.
5. An edited, chipped or carved block falls back to today's drawing at once.
6. World size and terrain heights do not change.

## The path of one cell

The unit of detail is the **cell**: 16 blocks a side (`detail.CellSize`),
so a chunk is 2 x 2 x 2 cells. A cell is made, levelled, drawn and freed
as one.

```
world blocks + Keep plan
   |  Set.For          which Recipe dresses a block, if any
   v
Recipe.Dress           a Grid of 8x8x8 materials, and Placements of pieces
   |  detail.Dress     every dressed block of the cell and of one block round it
   v
Dressed
   |  meshShell        the Grids' faces as Quads        (MESHER)
   |  meshPieces       the placed Pieces' faces as Quads (PIECES)
   v
CellMesh               []Quad: place, side, size, material, light at 4 corners
   |  cmd/emberkeep    upload, draw by level, free       (ENGINE)
   v
the screen, through the block shader and the palette texture
```

`detail.Build(w, inputs, cell, level)` runs all of it for one cell. It
never touches the graphics card and it has no state.

## How detail takes the place of a block's own faces

A block that a recipe dresses is a **dressed block**. Its plain faces must
not be drawn while its detail is, and must be drawn whenever its detail is
not. Detail changes with distance, so the chunk must not be meshed again
each time.

**The chunk mesher splits its faces in two** (`mesh.BuildLitWith`,
`mesh.ChunkMesh`):

- `Opaque` holds the faces of blocks without detail, and every parted
  block, as today.
- `Dressed` holds the plain faces of the dressed blocks: the same faces,
  the same light, joined among themselves. The mesher asks one question a
  face, `mesh.Dresser` = `detail.Set.Dresses`.

The client draws `Opaque` always. For each chunk it draws **either**
`Dressed` **or** the chunk's cell meshes, never both:

- the cells' meshes, when every cell of the chunk that has dressed blocks
  has a mesh ready;
- else `Dressed`: too far, not made yet, over budget, or detail is off.

So a chunk never shows a hole, the swap costs nothing, and "fall back to
today's drawing" is drawing one mesh that is already on the card. With
detail off the Dresser is nil, `Dressed` is empty and the chunk mesh is
byte for byte today's.

A dressed block still **hides its neighbours' faces** in the chunk mesh
and still **casts a shadow** as a whole block. Its detail may have gaps
(a recessed panel). Two rules close them:

- Between two dressed blocks, each draws its own cube faces against the
  other's Empty cubes, also across a cell's edge: `Dress` runs the recipes
  on one block round the cell (the rim) so the mesher knows what is there.
- **Backing.** Against a block without detail that is opaque, the detail
  mesher draws that block's face through the gap, in the block's base
  material (`detail.BaseOf`: the mean colour of its side tile). The chunk
  mesher hides that face, so nobody else draws it.

### Which blocks are dressed

`detail.Set.For` is the single rule, used by the chunk mesher and by
`Dress`, so they never disagree. A block is dressed only if **all** hold:

- it is a built-in opaque block that fills its cell. Not a torch, lantern
  or bars (they have a shape), not a player's own block (My Blocks), not
  banner cloth (it moves in the wind);
- it is whole. A parted block (chipped, carved, regrowing) is drawn as
  today, at once, because the edit meshes its chunk again;
- no side of it touches water (water hides its face against a whole
  block, and a gap would show nothing);
- at least one of its six sides can be seen (so buried rock costs nothing);
- a recipe claims it: first a **place's** recipe whose box holds it, then
  its **block type's** recipe.

### Edits

- An edit meshes again its chunk, and the chunk next door for a block on a
  border (`build.ChunksOf`), with the chunks whose light may change. The
  client drops the cell meshes of exactly those chunks and makes them again
  (ENGINE: `detailForget(chunks)`, called where `scene.remesh` and
  `scene.queue` are). Until they are ready the chunk draws its `Dressed`
  mesh: the new chunk mesh, so the edit shows at once.
- That is why a recipe may read the world only **one block** from its own
  (`detail.Reach`; `Context.At` panics past it): one block is as far as an
  edit is sure to reach a cell.
- A place's recipe claims a block only while the block is the type its
  plan laid there. A changed block falls to its type's recipe, or to plain.
- A block type's recipe follows the blocks as they now are: what a player
  builds from plaster, timber, roof tile, stone and planks is dressed like
  the Keep's. Nothing is stored for it.

## Recipes

A recipe is a pure function from a block's `Context` to a `Block`: a `Grid`
of small cubes and a list of `Placement`s.

```go
type Recipe interface {
    Name() string
    Claims(c *Context) bool        // cheap: asked for every face a chunk draws
    Dress(c *Context, out *Block)  // at least one cube
}
type Place interface { Recipe; Bounds() (lo, hi [3]int) }
```

- **A block type's recipe** dresses every block of some types, anywhere:
  `detail.RegisterBlock(r, world.Plaster)`. A type has one recipe.
- **A place's recipe** dresses the blocks of one place from the Keep's
  plan: `detail.RegisterPlace("house", func(detail.Site) []detail.Place)`
  gives one `Place` for each house of the plan. It may know more than the
  blocks do (which wall is the front, where the door is) and so place
  shutters, a sign, a door leaf standing open.

### Rules for a recipe

1. **Pure.** No state, no clock, no random number. Every choice comes from
   `Context.Hash(salt)`. The same world gives the same detail on every
   machine and on any goroutine.
2. **One block's reach.** Read the world through the `Context` only.
3. **Stay close to the solid shape.** `Dress` may take cubes only from the
   outermost layer of a side that is `Open`. So detail is never more than
   one cube (1/8 block) inside what a body bumps into, and never outside
   it: the `Grid` cannot leave its block.
4. **Pieces.** A piece that is not `passable` stays within one cube of the
   block's solid shape. A `passable` piece (a sign, a flower, ivy) may hang
   out, into blocks that are `Open` when the recipe runs. A doorway that is
   open today stays walkable: draw the door leaf standing open, as a
   `passable` piece against the wall.
5. **Cheap `Claims`.** A few reads. `Dress` is run only for blocks that are
   seen and near.
6. **Run pattern on the world's grid**, not the block's: count boards,
   tiles and stones in world cubes (`c.X*detail.Cubes + x`) so they run on
   from block to block. `dress/planks.go` is the pattern to copy.
7. **Variety is more materials**, never a tint: `plaster` and
   `plaster_worn`. Equal materials join into large faces; a tint per cube
   would stop every join.
8. **Two tests a recipe file:** the same every time, and a face budget
   (`dress/planks_test.go`).

### Materials

A `detail.Material` is a flat colour with a name, and may `Glow` (drawn in
its own light at every hour, as a lit window; it lights nothing round it:
only blocks give light, #400).

- `internal/detail/material.go` holds the shared ones (plaster, timber,
  plank, stone, roof tile, slate, iron, lit glass). **Nobody but the
  architect edits that list.**
- A recipe that needs another defines it in **its own file**, with its own
  prefix: `var teal = detail.Define(detail.MaterialDef{Name: "house.shutter_teal", ...})`.
- A piece file names materials, or gives colours of its own (below).
- Numbers are not stable from one version to the next, and need not be:
  nothing stores them. `detail.Palette()` gives every colour as one small
  picture; the client makes a texture of it once, after the pieces are
  read. No material can be defined after that. At most 4,096.

## Pieces

A piece is a small model of 3 cm voxels: a shutter, a flower box, a door
leaf, a lantern, a sign. One piece is one file, `data/pieces/NAME.json`,
read strictly (`detail.ReadPiece`, `internal/strictjson`).

### The piece format (`$schema_version` 1)

| Field | Meaning |
|---|---|
| `$schema_version` | 1 |
| `name` | The file's name without `.json`: a-z, 0-9 and `_` |
| `size` | `[x, y, z]` in voxels: east, up, south. Each 1 to 64 (4 blocks) |
| `anchor` | `[x, y, z]`: the voxel a placement puts at its place. It is the pivot of turns and the mirror |
| `passable` | Optional. `true`: a body may pass through it |
| `palette` | A list of `{"key": "a", "material": "timber_dark"}` or `{"key": "t", "colour": "#2a6f66", "glow": false}`. A key is one letter or digit. A colour of the piece's own becomes a material named by the colour (`piece.c_2a6f66`), shared by every piece that uses it |
| `layers` | The voxels, the lowest layer first. A layer is its rows from north to south; a row is one letter a voxel from west to east: a palette key, or `.` for none |

A piece faces **south**: its front is its +z side.

### Placement

`Block.Place(piece, vx, vy, vz, turn, mirror)` puts the anchor voxel at a
voxel of the block (0 to 15 is inside it). In this order:

1. `mirror` flips the piece west to east about the anchor voxel. One
   shutter file is both shutters; the Keep is the same either side of its
   mirror line.
2. `turn` is quarter turns clockwise seen from above: 0 faces south, 1
   west, 2 north, 3 east.
3. The anchor voxel moves to its place.

Both pivot on the middle of the anchor voxel, so voxels stay on the 3 cm
grid of the world.

### How pieces are drawn

- `Piece.Quads(half)` is the piece's list of faces, worked out once when
  it is read: the **instancing data**. `half` is the piece at half fineness
  (2 x 2 x 2 voxels counted from the anchor become one 6 cm cube), the
  stand-in drawn at level Fine, so shutters do not vanish at 48 blocks.
- In waves 1 and 2 a placed piece's faces are **baked into its cell's
  mesh** (`meshPieces`): each gets the light of its own place, and falls
  in the same fog and shadow as the wall behind it. True instancing on the
  graphics card needs light for each instance and is left until part 1
  shows that pieces' memory is the problem.
- A placement that names a piece the library does not have is counted
  (`CellMesh.Missing`) and skipped. A test of each recipe checks its names.

## Meshing

`meshShell(d, light, level) []Quad` (MESHER) and `meshPieces` (PIECES)
turn a `Dressed` cell into quads. A `detail.Quad` is whole numbers:

| Field | Meaning |
|---|---|
| `At` | The rectangle's lowest corner, in voxels from the cell's lowest corner (`int16`: a piece may hang out of its cell) |
| `Side` | 0 to 5: +X, -X, +Y, -Y, +Z, -Z (`detail.Sides`, the chunk mesher's own order and axes) |
| `W`, `H` | Its size in voxels along the side's right and up axes |
| `Mat` | The material: a texel of the palette (`detail.PaletteUV`) |
| `Light` | The packed light at its four corners, in the order of `Quad.Corners()` |

What the mesher promises (the first plain one in `shell.go` already does
all but the joining and the corners' light):

- **Hidden faces are not drawn**: a cube face against a filled cube of the
  same or the next dressed block, or against a whole opaque block.
- **Backing** is drawn (above).
- **Faces are joined** into rectangles where material and light allow, as
  large as they go (`internal/mesh/join.go`'s greedy rule). Light that
  differs at the corners must not stop a join where the shading runs on
  evenly across the edge: the **shaded-edge join**. The same rule goes
  into the chunk mesher (`blockFace.even` in `join.go`), which today joins
  only faces of one colour. The study measured 102,158 faces for one house
  at 6 cm with today's rule and 73,242 with it.
- **Levels.** Full and Fine: every cube. Coarse (12 cm): cubes two by two
  by two (`Grid.coarse`: the material of most, a gap under half). At the
  seam between two cells of different levels a face may be drawn that the
  finer side hides, or a hairline gap show at 96 blocks or more: accepted.
- **The same order every time**: `reflect.DeepEqual` of two builds holds.

## Light, shadow, fog and the time of day

Detail is lit by the same code as blocks, so it sits in the same light.

- The chunk mesher bakes light as a **code** in the vertex colour: red the
  sky's share, green the sun's, blue the light of glowing blocks, and blue
  255 for a face that glows itself (`mesh.LightCode`). The block shader
  mixes them with the hour's colours. A `Quad` carries the same code at
  each corner, and the client draws detail **with the block shader**, the
  palette texture bound in place of the atlas. So the hour, the fog, the
  mist over unplaced land, the Chasm's mist, the Keep's fog, the great
  cavern's light, the character's shadow and a hit's flash all reach
  detail with no code of their own, and no detail is made again as the day
  passes.
- `mesh.NewLighter(w, cx, cy, cz).At(p, side)` gives the code of a small
  face at a point: the sky's light and the darkness under rock of the
  nearest corner of the block grid, the **sun looked for from the point**
  (72 blocks, through whole blocks), the **lamp light** of the cell the
  face looks into (torches, lanterns, lit windows, 9 blocks, round walls
  and not through them), and the land's light and dark patches. It is what
  a parted block's small faces get today.
- **Shadows.** Dressed blocks shade as whole blocks. Detail itself casts
  no shadow, and none on itself: a recess is not darker. MESHER may darken
  the sky's share in a nook of the grid (as corners of blocks are today);
  it must then join across it by the shaded-edge rule.
- **Cost.** A walk to the sun is up to about 100 block reads. The mesher
  must not make one for each cube face: it samples the Lighter on the
  quads it has **after** joining, or on a grid of points a quarter block
  apart, and keeps what it worked out for the cell. One Lighter serves a
  whole chunk (its lamp light is worked out once): ENGINE shares it between
  the chunk's cells in a batch.
- A material with `Glow` gets `detail.SelfLit`. A test in `internal/mesh`
  holds it equal to the mesher's own.

## Distance

`detail.Policy.LevelAt(dist, now)` gives a cell's level from the distance
of its nearest point to the eye (`Cell.Distance`):

| Level | Drawn | Reach at High |
|---|---|---|
| Full | 6 cm cubes and 3 cm pieces | 48 blocks |
| Fine | 6 cm cubes, pieces at half fineness | 96 blocks |
| Coarse | 12 cm cubes, no pieces | 192 blocks |
| Plain | The chunk's `Dressed` mesh | beyond |

- A cell goes finer at once, and coarser only when it is `Margin` (8
  blocks) past its level's reach, so walking along a boundary does not make
  cells again and again.
- While a cell's new level is being made, its old mesh stays drawn.
- **Never made for what is not near**: only cells inside `Reach[Coarse]`
  are ever asked for, nearest first, and those in view before those behind.
- A chunk swaps from `Dressed` to its cells only when all its cells that
  hold dressed blocks are ready, at any level.

## Off the frame thread

- `detail.Build` runs on background workers. The frame thread only picks
  the cells to make, takes finished `CellMesh`es and uploads them, inside
  the frame's existing upload budget (`uploadBudget`, `takeMeshes`).
- **One rule about the world, the one meshing has:** nothing writes to the
  world while a `Build` runs, because the Lighter reads it up to 72 blocks
  away. The client already holds server changes back while it meshes
  (`scene.meshing`) and waits for the workers before the player's own edit
  (`scene.settle`). ENGINE counts a detail job as meshing in both.
- So a job is **a small batch**: at most `Policy.BatchCells` cells, one a
  worker. An edit waits for one batch at most. Part 1 measures how long a
  cell of the baker's house takes; if a batch is longer than a frame or
  two, the next step is to copy the cell's blocks on the frame thread and
  bake light from the chunk's own corners, which needs no world at all.
- A `Set`, a `Library` and the recipes are never changed after they are
  made, so workers share them without a lock.

## Memory

Only meshes are kept. Grids and `Dressed` live for one `Build`.

- **Quads held** is the one number: `Policy.MaxQuads`. Over it the client
  frees the cells farthest from the eye first and does not make the
  farthest wanted ones; their chunks draw `Dressed`.
- A cell that left `Reach[Coarse] + Margin` is freed at once.
- A cell with no dressed block (`CellMesh.Blocks == 0`) is remembered as
  empty (a few bytes; `Policy.HeldPlain` of them) so it is not built every
  frame. An edit of its chunk forgets that.
- Leaving a world, changing the look (L) or the quality frees everything.
- On the card a quad is 4 corners of position, palette coordinate and
  light code, with 6 indices: about 108 bytes, so 1.5 million quads are
  about 160 MB. **Not measured.**

## Budgets (proposed, not measured)

| | Off | Low | Medium | High |
|---|---|---|---|---|
| Full (3 cm) to | - | - | 32 | 48 blocks |
| Fine (6 cm) to | - | 32 | 64 | 96 |
| Coarse (12 cm) to | - | 64 | 128 | 192 |
| Quads held | 0 | 300,000 | 800,000 | 1,500,000 |
| Cells in a batch | - | 1 | 2 | 4 |

Per recipe, checked by its own test: a dressed block costs at most the
faces of its outside at 6 cm (6 x 64 quads) before joining; the mesher's
joining must bring a plain wall or floor to a few quads a block.

Part 1 records, on an M3 Max and on the slow laptop of #190: frame time,
quads drawn and held, the time of one `Build` of the baker's house's
cells at each level, and memory. The table is then set from them.

## Settings

- One setting, **Detail**: High, Medium, Low, Off, in Settings under
  GRAPHICS, kept in the settings file as `detail`
  (`detail.ParseQuality`). Its help line says that Low or Off can help a
  slow computer.
- **Off** is today's game exactly: no Set, a nil Dresser, no detail job.
- Changing between Off and any other meshes the land again (as the L key
  does), because the split of `Opaque` and `Dressed` changes. Changing
  among Low, Medium and High only frees or makes cells.
- The plain look (`-look plain`, the L key) draws no detail.
- `-detail off|low|medium|high` on the command line overrides it for a
  screenshot or a bench (ENGINE).

## Who owns which files

Nobody edits a file that is not theirs. A change needed elsewhere is asked
for in the builder's result.

| Owner | Files |
|---|---|
| ARCHITECT (frozen; ask for a change) | `docs/detail.md`; `internal/detail/`: `doc.go`, `material.go`, `grid.go`, `quad.go`, `recipe.go`, `registry.go`, `cell.go`, `level.go`, `placement.go`, `build.go`; `internal/mesh/point.go`; the `Dressed` split in `internal/mesh/mesh.go`, `light.go` |
| ENGINE | `cmd/emberkeep/detail*.go`, and the hooks into `scene.go`, `remesh.go`, `settings.go`, `main.go`, `bench.go` that call them. `docs/architecture.md` "Rendering today", the Settings part of `docs/ui.md`, CLAUDE.md's `-detail` flag |
| MESHER | `internal/detail/shell.go`, `shell_test.go`, `internal/detail/meshbench_test.go`; `internal/mesh/join.go`, `join_test.go` |
| PIECES | `internal/detail/piece.go`, `piecequads.go`, `piece_test.go`; `data/pieces/*.json` (one piece a file); the `data/pieces` rows of `docs/tooling.md` |
| HOUSE | `internal/detail/dress/house.go`, `timber.go`, `plaster.go`, `rooftile.go`, `stone.go`, `planks.go` and their tests |
| A place builder, later | **One new file** `internal/detail/dress/NAME.go`, its test `NAME_test.go`, and new pieces `data/pieces/NAME_*.json` |

How a dozen place builders never meet in one file:

- **A recipe is one file that registers itself** from its `init`. There is
  no list of recipes to add a line to: `detail.Registered()` is the list.
  The client imports `internal/detail/dress` once, for the inits.
- **A material is defined in the file that uses it**, with the recipe's
  name as prefix. `material.go` is not edited.
- **A piece is one file**, named with its owner's prefix
  (`house_shutter.json`, `mill_wheel.json`). `data/data.go` already embeds
  the whole folder; no list of pieces is kept.
- **A block type has one recipe.** Registering a second one panics when
  the package loads, so any test finds it. A place builder who wants a
  type's look changed asks its owner; inside their own place they claim
  the block with their `Place` instead.
- Two places whose boxes overlap: the one whose name sorts first is asked
  first. Keep boxes tight.

## What each builder supplies

Every seam below compiles and runs today, so all four start at once.

**ENGINE** (`cmd/emberkeep/detail*.go`). Given: `detailInputs`,
`detailDresser` in `detail.go`; `detail.Build`, `Policy`, `Palette`,
`PaletteUV`, `Quad.Corners`, `Cell.Distance`, `CellsOf`.

- `newDetail(w, land, quality) *detailView`: inputs, the palette texture.
- `(*detailView).want(eye, seen)`: the cells to make, nearest first, by
  `Policy.LevelAt`, inside the budget.
- `(*detailView).start(w)` / `collect()`: batches of `detail.Build` on
  workers; uploads inside the frame's budget. `scene.meshing()` and
  `scene.settle()` count a running batch.
- `uploadCell(m *detail.CellMesh) drawnCell`: quads to the card, indexed.
- `(*detailView).draw(...)`: the cells, with the block material and the
  palette; and for each chunk `Dressed` or its cells.
- `detailForget(chunks [][3]int)`: from `scene.remesh` and `scene.queue`.
- `(*detailView).trim(eye)` and `unload()`: the memory rules above.
- `scene.builder()` passes `detailDresser`; `scene.put` uploads `Dressed`.
- The Detail setting, `-detail`, F3's line (cells, quads held and drawn,
  the last batch's time), and `-bench` numbers for part 1.

**MESHER** (`shell.go`, `join.go`).

- `meshShell(d *Dressed, light Light, level Level) []Quad`: greedy joins,
  the shaded-edge join, light at each corner within the cost rule.
- The shaded-edge join in `internal/mesh/join.go` for whole blocks.
  `TestJoinedFacesLookTheSame` must still hold.
- A bench of one house-like cell at each level, and a face budget test.

**PIECES** (`piece.go`, `piecequads.go`, `data/pieces`).

- `pieceQuads(p *Piece, half bool) []PieceQuad`: joined faces.
- `meshPieces(d, lib, light, half) ([]Quad, missing int)`.
- Harden `ReadPiece` and `LoadPieces` (`playground -validate` already
  reads `data/pieces` with them).
- The first 25 pieces, original art, in the study's warmth: shutters,
  window frames and bars, flower boxes, a door leaf with straps, a door
  step, a hanging sign and its bracket, a wall lantern, a chimney pot, a
  weathervane, a bench, a barrel, a crate, a log pile, ivy patches.

**HOUSE** (`dress/`).

- `timber.go`, `plaster.go`, `rooftile.go`, `stone.go`: block types'
  recipes for `Timber`; `Plaster`; `RoofTile` and `Slate`; `KeepStone`,
  `KeepStoneDark`, `KeepStonePale` and `LitWindow`. They dress the Keep
  and what players build.
- `house.go`: `detail.RegisterPlace("house", ...)`, one `Place` for each
  `keep.House` of the plan, proved on the baker's house
  (`data/keep/keep.json`, "the baker's house"): the front, the door leaf
  open, shutters, flower boxes, the sign, the jetty's joists.
- Until PIECES lands, place pieces by the names agreed in the task; a
  missing piece is skipped and counted, not a failure.

**Order.** None waits. ENGINE draws the plain mesher's quads of the planks
recipe on day one. MESHER and PIECES replace two functions behind fixed
signatures. HOUSE's recipes are drawn by whatever mesher is merged. The
branches meet only in `docs/` and are merged ENGINE, MESHER, PIECES, HOUSE.

## Open, and not decided here

- Every number under "Budgets".
- Whether Coarse (12 cm) is worth its cells over plain blocks at 96 to 192
  blocks. Part 1's pictures decide.
- Land, roads, trees and ground cover in detail (part 4): they are block
  types' recipes for `Grass`, `Dirt`, `Flagstone`, `Log` and `Leaves`, and
  touch far more cells than houses do. The budgets must be measured with
  them before they ship.
- Players placing pieces and blocks of several materials (part 5): it
  changes saves and the protocol, and is not in this design.
