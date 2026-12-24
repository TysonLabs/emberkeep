# Fine detail: a world down to 3 cm (#459)

This is the contract every builder of #459 works to. It says how the fine
detail of the world is derived, meshed, lit, drawn by distance, made again
after an edit, freed, budgeted and configured, and who owns which file.

**Status.** Wave 1 is built and merged on `feat/detail-foundation`
(ENGINE, MESHER, PIECES, HOUSE): the game draws detail. The Keep's houses
stand in it with their braces, shutters, flower boxes, signs and what
stands at their fronts; timber, plaster, roof tile, slate, the Keep's
stones, lit windows and planks are dressed wherever they are, a player's
wall too. `-detail off` is the game of before. What wave 1 measured, and
where it left this contract, is under "Wave 1 as merged". The numbers
under "Budgets" are still proposals: none is measured on a slow laptop.

A review of this contract on 2026-12-23 changed it before any builder
started. What it found, and what was not taken from it, is at the end:
"The review of 2026-12-23".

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
as one. Each cell is drawn in detail or as plain blocks **on its own**:
nothing about a cell depends on how the cell next to it is drawn.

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
CellMesh               Shell and Pieces, as []Quad and as vertex arrays
   |  cmd/emberkeep    upload, draw by level, free       (ENGINE)
   v
the screen, through the block shader and the palette texture
```

`detail.BuildChunk(ctx, w, inputs, chunk, jobs)` runs all of it for cells
of one chunk, on one goroutine, with one light. `detail.Build(w, inputs,
cell, level)` is the same for one whole cell, for tests and tools. Neither
touches the graphics card, and neither has state.

## How detail takes the place of a block's own faces

A block that a recipe dresses is a **dressed block**. Its plain faces must
not be drawn while its detail is, and must be drawn whenever its detail is
not. Detail changes with distance, so the chunk must not be meshed again
each time.

**The chunk mesher splits its faces** (`mesh.BuildLitWith`,
`mesh.ChunkMesh`):

- `Opaque` holds the faces of blocks without detail.
- `Parted` and `Coarse` hold every parted block (chipped, carved, or of
  several types), in the same eight parts, twice: with every small cube,
  and at half fineness. See "Mixed and chipped blocks" under "Distance".
- `Dressed` holds the plain faces of the dressed blocks, in **eight
  parts, one a cell** (`ChunkMesh.Dressed[i]` is the cell
  `detail.CellsOf(chunk)[i]`; `mesh.DressedPart`). The same faces, the same
  light, joined among themselves within their cell. The mesher asks one
  question a face, `mesh.Dresser` = `detail.Set.Dresses`.
- `Split` says a Dresser was given.

The client draws `Opaque` always. For **each cell** it draws **either**
the cell's part of `Dressed` **or** the cell's detail, never both:

- the cell's detail, when the cell has a mesh ready, at any level;
- else its part of `Dressed`: too far, not made yet, just edited, over
  budget, or detail is off.

The swap costs nothing, and "fall back to today's drawing" is drawing one
mesh that is already on the card. With detail off the Dresser is nil and
`Dressed` is empty. The faces of whole blocks are then byte for byte
those of before #459.

Three things follow from the parts, and ENGINE relies on them:

- **A part with no vertices is a cell with nothing to dress.** No detail
  is ever asked for, built or remembered for it. The client never builds
  a cell to learn that it is empty. (Counted at the baker's house in the
  review: of 8,676 cells within 192 blocks, 1,197 have a dressed block.)
- **The cells of a chunk whose mesh has `Split` false are not drawn**, and
  none are made. Its faces are all in `Opaque`, and detail over them would
  fight with them. See "Every way a chunk is meshed".
- **Draw calls.** A chunk's `Opaque` and all its parts are one mesh on
  the card, and each part is a run of its vertices (`solidMesh` in
  `cmd/emberkeep/meshpass.go`). Runs that touch are one call, so a chunk
  with no cell in detail is one call, as with detail off. See "What
  detail costs a frame".

A dressed block still **hides its neighbours' faces** in the chunk mesh
and still **casts a shadow** as a whole block. Its detail may have gaps
(a recessed panel). Three rules close them. Together they are the promise
**every cell is closed by itself**:

- **Inside a cell**, between two dressed blocks, each draws its own cube
  faces against the other's Empty cubes.
- **Backing.** Against a block without detail that is opaque, the detail
  mesher draws that block's face through the gap, in the block's base
  material (`detail.BaseOf`: the mean colour of its side tile). The chunk
  mesher hides that face, so nobody else draws it.
- **On a cell's border a dressed block of the next cell counts as a whole
  block.** The cell's own cubes draw no face against it. Through an Empty
  cube of the cell, the next cell's block is drawn as backing: in the
  material of its own cube there (`Dress` runs the recipes on one block
  round the cell, the rim, so the mesher knows it), or in its base
  material where that cube is Empty too. So **a face on a border is drawn
  by the cell that has the gap**, exactly once.

So a cell in detail next to a cell drawn plain, at another level, not
loaded, or just edited shows no hole, and two cells in detail never draw
one face twice. `TestEveryCellIsClosedByItself` holds it for any mesher:
with one cell in detail and whole plain blocks all round, every gap that
meets something solid has exactly one face.

**The sheets at a cell's border.** Where a recess runs on across a
cell's border (a mortar joint, a recessed panel), both cells have a gap
there, and each draws the other's block in its base material: a sheet as
deep as the recess (6 cm) across it, every 16 blocks. A sheet is needed
whenever the next cell is plain, and is wrong when it is in detail too:
wave 1's pictures showed a grey strip across every plaster panel. So the
sheets are **a list of their own**: `CellMesh.Sheets[side]` (and
`SheetArrays`), by the side of the cell the next cell is on, where
`side` is an index into `detail.Sides`. A face of backing is a sheet when
the next cell's cube there is Empty too; backing in the next block's own
material stays in the shell. ENGINE draws a side's sheets unless the cell
on that side is shown in detail with the same shell
(`detail.SameShell`: Full and Fine share one, Coarse has its own). A cell
still closes itself with no word from its neighbours; only what is drawn
of it changes. `CellMesh.Quads()` counts the sheets, drawn or not.
`TestARecessOverABorderIsClosedByASheetKeptApart` (the mesher) and
`TestSheetsAreDrawnOnlyTowardsACellThatIsNotInDetail` (the client) hold
it.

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
  its **block type's** recipe. A place may also keep it plain
  (`Plainer`, under "Recipes"): then nobody dresses it.

Whether a block is dressed depends **only on the block and the six blocks
that touch its sides**. That is why `Claims` may read no other
(`Context.At` panics in `Claims` on a diagonal): an edit meshes again the
chunks of the changed block and of those six (`build.ChunksOf`), and no
chunk on a diagonal, so the split of `Opaque` and `Dressed` is always
right after an edit.

### Edits

What a cell's detail is depends on the blocks up to **two blocks** from
the cell, diagonals too (`detail.EditReach`): the cell reads its rim, and
a rim block's recipe reads one block further (`detail.Reach`). That is
further than the chunks an edit meshes again. So detail has its own list:

- **`detail.CellsNear(changed)`** gives the cells to **forget** for a set
  of changed blocks. ENGINE needs the changed blocks, not only the
  chunks, at every place the world changes: the player's own edit
  (`scene.remesh`), a server change (`scene.queue`), and a carve, chip or
  regrowth. A forgotten cell draws its part of `Dressed` **at once**, and
  is made again. `TestAnEditChangesOnlyTheCellsNearIt` holds that every
  cell not in the list is what a fresh build gives.
- **Only those cells fall to plain.** The other cells of the chunk keep
  their detail through the chunk's new mesh: their part of `Dressed` has
  the same faces as before.
- **Light.** The chunks an edit meshes again only for their light (a
  glowing block came or went, `build.Edit.Later`) have cells whose light is
  old. ENGINE makes those cells again and **keeps the old mesh drawn**
  until the new one is ready (**refresh**, not forget).
- **A cell is not made while its chunk waits to be meshed, is being
  meshed, or is held.** The cell and the chunk's mesh must be of the same
  world. A chunk is held while the player's placed block pops in
  (`buildfx.Pops.Hold`): the block is already in the world, and the
  chunk's old mesh is drawn under the pop. Its forgotten cells draw the
  old part of `Dressed` (without the new block) until `Release` meshes
  the chunk; then they are made. So a placed block is never drawn twice,
  and only the cells at the edit (1 to 8, mostly 1) go plain and come
  back.
- **The workshop's slicer** (#296) meshes the workshop's chunk from a
  copy of the world without its hidden layers. The Dresser is handed the
  world being meshed (`mesh.Dresser`'s first argument), so the split is of
  that copy. While a slice is shown, **the cells of the workshop's chunk
  are not made or drawn**: the chunk shows its `Dressed` parts. Changing
  the slice forgets them.
- A place's recipe claims a block only while the block is the type its
  plan laid there. A changed block falls to its type's recipe, or to plain.
- A block type's recipe follows the blocks as they now are: what a player
  builds from plaster, timber, roof tile, stone and planks is dressed like
  the Keep's. Nothing is stored for it.

### Every way a chunk is meshed

Detail needs **every** chunk meshed with the Dresser. The client meshes
chunks in five places, and today only two go through `scene.builder()`:

| Where | Today |
|---|---|
| The first load (`startInitialMeshing`, `main.go`) | its own `build` argument |
| The L key, the look changes (`main.go`, "a chunk being meshed in the old look") | `sc.look.build()` |
| Arriving in another world (`main.go`) | `sc.look.build()` |
| The player's own edit (`scene.remesh`) | `scene.builder()` |
| The background queue (`scene.start`, `remesh.go`) | `scene.builder()` |

ENGINE makes **one function** that gives the `mesh.Builder` from the look,
the slice and the Dresser, and uses it in all five. `ChunkMesh.Split` is
the guard: a chunk meshed without the Dresser draws no cells.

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

- **A world that is not the land** (the training grounds, a dungeon, the
  workshop) has no plan of the Keep. Its places are registered with
  `detail.RegisterRealm("halls_dungeon", detail.RealmDungeon, func(w *world.World) []detail.Place)`
  (or `RealmGrounds`, `RealmWorkshop`). The function is called once each
  time such a world is entered, when all of its chunks have come and
  before any is meshed (`detail.NewSetFor`, `detailView.enter`), and finds
  its places in the blocks of `w`. It reads only blocks that stay while
  the world is open (a dungeon's walls, not its doors) and does not keep
  `w`. The Keep's places are never in these worlds, and these places
  never on the land. Block types' recipes work in every world.
- **A copy of a part of a world** (a quest's set piece,
  [Quests](quests.md#a-set-piece)) has the recipes of the world it was copied
  from: `detail.NewSetCopy(realm, site, from)`. A recipe is told where a block
  came from (`Context.X`, `Y` and `Z`) and reads the copy, so each block has
  the very cubes and pieces it has there
  (`TestACopyIsDressedAsTheKeep`). At the copy's edge the neighbours are air.
  The makers of the grounds' places get an empty world for a copy.
- **A place may keep blocks plain** (`detail.Plainer`): for a block where
  `Plain(c)` is true, neither the place nor any block type's recipe is
  asked, and the block is drawn as today. A fight's floor is kept so: no
  tuft or pebble lies over a warning. `Plain` is asked before `Claims` and
  keeps its rules (cheap; only the block and the six that touch it). To
  `Set.Claimers`, and so to "one block, one place", keeping a block plain
  is claiming it.

### Rules for a recipe

1. **Pure.** No state, no clock, no random number. Every choice comes from
   `Context.Hash(salt)`. The same world gives the same detail on every
   machine and on any goroutine.
2. **One block's reach.** Read the world through the `Context` only.
   `Dress` may read the 26 blocks round its own. `Claims` may read only
   the block and the six that touch its sides.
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
8. **Spend quads where a keeper stands.** A block type's recipe dresses
   every block of its type in the world: the curtain wall, the towers and
   the halls, not only a house. It must hold `detail.ShellBudget` on a
   wall of its own blocks: a mean of 8 quads for each side that can be
   seen at Fine, and 2 at Coarse ("Budgets"). Large areas of one material,
   a few accents. At 12 cm a line one cube wide is gone and a pattern of
   single cubes is noise: design the Coarse look as two or three flat
   materials. The rich work belongs to a place's recipe and to pieces.
9. **Three tests a recipe file:** the same every time; the face budget at
   Fine and at Coarse on a wall 16 blocks square of its blocks, with
   another wall meeting it (`CellMesh.Faces`, `detail.ShellBudget`); and
   that every piece it names is in `data/pieces`. Until MESHER's joins are
   merged the plain mesher draws 64 quads a side and no recipe can hold
   the budget: `dress/planks_test.go` holds the older limit of a block's
   outside, and each recipe's budget test is added when the joins land.

### Materials

A `detail.Material` is a colour with a name. It may `Glow` (drawn in
its own light at every hour, as a lit window; it lights nothing round it:
only blocks give light, #400), and it has a **`Grain`**: what the block
shader draws over the colour, at no cost in quads, so that a large face
is not flat plastic.

- `detail.Speckle(strength)`: every 3 cm voxel of the world a little
  lighter or darker, and patches of four voxels (plaster, stone, tile).
- `detail.Streaks(axis, strength)`: lines one voxel wide that run along
  a world axis (0 east, 1 up, 2 south): timber and boards.
  `detail.Timber` runs up; `detail.TimberEast` and `detail.TimberSouth`
  are the same colour for a beam, and `dress/timber.go` picks by the way
  the timber runs.
- Strength is 0 to 63 (`MaxGrain`), in 255ths of the colour. 0 is flat;
  a material that glows should be flat.
- The grain is on the world's grid, not the face's, so it runs on across
  blocks, cells and levels; it fades out where a voxel is smaller than a
  pixel, so far walls do not shimmer. It is in the palette's alpha (255
  less the grain) and drawn by `grainOf` in `cmd/emberkeep/scene.go`.
- The plain blocks' tiles are not changed by it: only detail has grain.

- `internal/detail/material.go` holds the shared ones (plaster, timber
  in its three directions, plank, stone, roof tile, slate, iron, lit
  glass). **Nobody but the architect edits that list.**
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
| `palette` | A list of `{"key": "a", "material": "timber_dark"}` or `{"key": "t", "colour": "#2a6f66", "glow": false}`. A key is one letter or digit. A colour of the piece's own becomes a material named by the colour (`piece.c_2a6f66`), shared by every piece that uses it. **The order counts:** where two materials fill as many voxels of a 6 cm cube at half fineness, the one earlier in the list is drawn |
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

### When pieces are read

Reading the shipped pieces takes about 0.42 s on one core (M3 Max). The
client starts it in the background as its first act (`readPiecesEarly`),
while the land is made or comes, on every core (`detail.LoadPieces`:
0.07 s on 16, 0.13 s on 4). `newDetail` **waits** for them before the land
is meshed, so the first picture has every piece. Only the materials are
defined one file after another, by name, so their numbers do not depend on
the cores. The log says how long the wait was.

### How pieces are drawn

- `Piece.Quads(half)` is the piece's list of faces, worked out once when
  it is read: the **instancing data**. `half` is the piece at half fineness
  (2 x 2 x 2 voxels counted from the anchor become one 6 cm cube of the
  material most of them have; a tie goes by the piece's own palette), the
  stand-in drawn at level Fine, so shutters do not vanish at 48 blocks.
- In waves 1 and 2 a placed piece's faces are **baked into its cell's
  mesh** (`meshPieces`): each gets the light of its own place, and falls
  in the same fog and shadow as the wall behind it. True instancing on the
  graphics card needs light for each instance and is left until part 1
  shows that pieces' memory is the problem.
- A placement that names a piece the library does not have is counted
  (`CellMesh.Missing`) and skipped. A test of each recipe checks its names.

### Players' pieces

A **fitting** is a piece that a player put on a build
([Building in fine detail](fine-building.md)). It is a third part of a
cell, `detail.PartFittings`, beside the shell and the recipes' own pieces
(`PartPlaced`; `PartPieces` is both). `Dressed.Places` holds the fittings after
the recipes' own, and `CellMesh.Fittings` says which quads each has. The
client keeps them apart (`cmd/emberkeep/detail_fittings.go`), because they
have a life of their own:

- **They need no dressed block and no recipe.** A cell is known when it has
  a fitting, also in a chunk with no block. They are drawn by the cell and
  not by the chunk.
- **They are drawn with detail off and in the plain look**, at half
  fineness, to 32 blocks (`detail.BarePolicy`). Else they have the levels of
  the recipes' pieces: whole at Full, half fineness at Fine, none further.
- **They stay drawn while the cell's blocks change.** An edit of a block
  drops the shell and the recipes' pieces to plain, and the fittings keep
  their meshes. A pop does not hold them back.
- **The player's own edit shows in its frame.** One that is taken is blanked:
  its quads get corners in one point (`detailCard.blank`). One that is put
  down gets a small mesh of its own (`fresh`, `makeFresh`), made beside the
  chunks. A job then makes the cell's fittings again as one mesh. An edit with
  more than 16 new ones (`freshMost`, a large blueprint) and what other
  players put down come from the jobs, a few frames later.
- **While the workshop's top layers are hidden**, so are the fittings in
  them. Those below are made from the copy without the hidden layers.
- **They are looked for as cells are** (`detail_near.go`): `newCell` and
  `dropEmpty` are the one way in and out for a cell with fittings alone too,
  every change of a cell's fittings calls `stir`, and with detail off the
  look goes to `BarePolicy`'s reach. A frame draws them from `fitted`, a list
  of the cells with fittings on the card, always in the same order.
- **Their meshes are not joined with the chunk's** (`joinCells`): one that is
  taken is blanked by its place in its own cell's mesh. What a job made goes
  to the card within the frame's budget, and the player's own click does not
  wait for it.
- They count in `MaxQuads`, and the farthest go first, as cells do.
- A fitting of a kind the game does not know is not drawn.

A mean kind of the first 15 has 167 quads whole and 82 at half fineness (23
December 2026). A plot with 4,096 of them is 0.69 M quads whole and 0.34 M at
half fineness (`TestAPlotsFittingsAreWithinTheirFaces`).

Frame times with 4,096 of them in view from 6 blocks, 1280x720, M3 Max, two
runs (23 December 2026):

| Detail | median without | median with | slow 1% with |
|---|---|---|---|
| High | 2.11, 2.34 ms | 2.79, 2.60 ms | 3.79, 3.20 ms |
| Medium | 2.21, 2.31 ms | 2.45, 2.57 ms | 3.38, 2.97 ms |
| Low | 2.21, 2.28 ms | 2.69, 2.42 ms | 3.49, 3.00 ms |
| Off | 2.11, 2.11 ms | 2.19, 2.12 ms | 2.54, 2.57 ms |

A click near a lamp in a house in stripes takes 9 ms of its frame on the same
computer, without the graphics card (`BenchmarkOneClick`, limit 16 ms). F3
shows the last and the longest click.

**What the tools use**, on the scene:

| What | Call |
|---|---|
| The ghost of the small thing in hand | `scene.placing`, a `fittingGhost` set from the preview (`preview.placing`) in each frame, or nil; `Refused` makes it orange |
| The Library's picture of a kind | `scene.thingDraw(id)`: nil until it is drawn, in one of the next frames. `askSmall` asks for those of the bar, the open Library and the Guide before they are shown. It shows the side of `fitting.Spec.PictureTurn` |
| The ghost of a copy, and a blueprint's picture | as before; they have the copy's small things too |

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
all but the joining and the light grid):

- **Hidden faces are not drawn**: a cube face against a filled cube of the
  same or the next dressed block of the cell, or against a whole opaque
  block.
- **Every cell is closed by itself** (above): backing, and the next
  cell's dressed block as a whole block.
- **Light is on a grid, and joining follows it.** The mesher works out
  light at fixed points: the corners of the block grid at least, a
  quarter block apart at most, **the same grid for every mesher and every
  level**, kept for the cell. A quad's four corners take the grid's light
  (between points, in a straight line). **Faces are joined** into
  rectangles of one material, as large as they go
  (`internal/mesh/join.go`'s greedy rule), **only where the grid's light
  over the joined rectangle is equal, or runs in a straight line between
  its four corners**. So a joined face looks the same as its cubes did. A
  wall 12 blocks long with a torch at its middle keeps the torch's pool,
  and a roof's shadow keeps its edge. The same rule goes into the chunk
  mesher (`blockFace.even` in `join.go`), which today joins only faces of
  one colour: the **shaded-edge join**. The study measured 102,158 faces
  for one house at 6 cm with today's rule and 73,242 with it.
- **Two tests of that**, MESHER's: light at points inside joined quads
  against the mesh without joins, for a torch at mid-wall and for a
  shadow's edge across a wall; and the face budget on a wall with a
  corner.
- **Levels.** Full and Fine have **the same shell**: every cube. Coarse
  (12 cm): cubes two by two by two (`Grid.coarse`: the material of most, a
  gap under half). Cells of different levels meet with no hole, because
  each is closed by itself.
- **It can be called off.** The mesher asks `d.Stopped()` once for each
  layer of blocks and returns at once when it is true.
- **The same order every time**: `reflect.DeepEqual` of two builds holds.

`Build` also gives the quads as **vertex arrays** (`CellMesh.ShellArrays`,
`PieceArrays`; `detail.Vertices`), made on the worker: two triangles a
quad, **no index array**, at most `detail.ArrayQuads` (4,096) quads in
one. ENGINE sends each with `gpumesh.Upload` as it is.

- `gpumesh.Upload` takes no index array (it panics on one), a test bans
  `rl.UploadMesh` anywhere else, and raylib's index arrays are 16 bits: a
  mesh could hold 16,383 quads, and one real cell near the baker's house
  had 76,096 with the plain mesher.
- So a quad is 6 vertices of 24 bytes: **144 bytes** (`detail.QuadBytes`).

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
  (72 blocks, through whole blocks), the **lamp light** (torches,
  lanterns, lit windows, 9 blocks, round walls and not through them), and
  the land's light and dark patches.
- **Lamp light in a recess.** The lamp light is that of the cell the face
  looks into. For a face set back into its block (a recessed panel, a
  window's reveal, a mortar joint, a backing face) that cell is the
  dressed block itself, or the next block of the wall: whole blocks, with
  no light in them. The Lighter then takes the light of **the nearest
  cell that light can be in, if it is within one small cube of the
  point**. So a plaster panel between timbers is lit by the torch as the
  timbers are, and a point deep in a wall still gets none.
  `TestARecessedFaceHasTheLampLightOfTheFlushFace` holds it. (A parted
  block has no such trouble: it does not count as whole.)
- **Shadows.** Dressed blocks shade as whole blocks. Detail itself casts
  no shadow, and none on itself: a recess is not darker. MESHER may darken
  the sky's share in a nook of the grid (as corners of blocks are today);
  it must then join across it by the rule above.
- **Cost.** A walk to the sun is up to about 100 block reads. The mesher
  must not make one for each cube face: it lights the grid's points, once
  each for the cell.
- **One Lighter, one goroutine.** A Lighter fills its corners as they are
  asked for, with no lock. It is made once for a job (its lamp light is
  worked out once: 0.3 ms measured in the review, on an M3 Max) and used
  for all that job's cells, by that job's goroutine only ("Off the frame
  thread"). Two Lighters of one chunk give the same light.
  `TestJobsOfDetailRunSideBySide` runs jobs side by side; run it with
  `-race`.
- A material with `Glow` gets `detail.SelfLit`. A test in `internal/mesh`
  holds it equal to the mesher's own.
- **Light from the side.** A place under more than `coverFrom` (8) blocks
  is no darker than a column up to 6 blocks beside it that it is open to,
  but for 2 blocks of cover for each block of the way (`besideCover`). So
  no black stripe runs down a wall under a banner or a tower's ledge, and a
  tunnel is as dark as ever a dozen blocks in.

### The Keep's own light

Within 236 blocks of the Keep's middle and from its floor up, the block
shader adds light of the Keep's own (`cmd/emberkeep/keeplight.go`): by day
its pale stone throws a share of the sky's light into shade
(`keepFillShare`, less blue than red, none in the sun, none at night), and
where the sky hardly reaches, its fires and candles fill the room at every
hour (`keepIndoor`). `topLight` adds the first to what is lit block by
block, so grass and creatures match the ground. The caverns below keep
their own.

**Not measured.** The aims are a median of 65 to 75 of 255 in the
Hearthyard by day, 35 in the gallery and 30 in the hall by night; the
judge's pictures had 41 to 49, 14 and 14. No picture has been taken in the
game since the change, so the shares are worked out, not tuned.

## Distance

`detail.Policy.LevelAt(dist, now)` gives a cell's level from the distance
of its nearest point to the eye (`Cell.Distance`):

| Level | Drawn | Reach at High |
|---|---|---|
| Full | 6 cm cubes and 3 cm pieces | 48 blocks |
| Fine | 6 cm cubes, pieces at half fineness | 96 blocks |
| Coarse | 12 cm cubes, no pieces | 192 blocks |
| Plain | The cell's part of `Dressed` | beyond |

- **A recipe may be plain at Coarse** (`detail.PlainWhenCoarse`). Its
  blocks are in detail at Fine and Full and are the plain block, with its
  tile, at Coarse: for a material whose detail is all one small cube wide
  (a mortar joint, a tile's course, a window's panes), which 12 cm cubes
  cannot show, so that Coarse would show **less** than the tile. Stone,
  the lit window, roof tile and slate are (`dress/stone.go`,
  `dress/rooftile.go`), and so are logs and leaves (`dress/trees.go`). The chunk mesher keeps such a block's plain faces
  apart (`ChunkMesh.Near`, eight parts like `Dressed`;
  `mesh.DressedNear`), and the client draws a cell's Near part while the
  cell is plain **or Coarse**. A cell with only such blocks is never made
  Coarse, so it costs no quads past Fine's reach. No level is drawn that
  shows less than the plain tile: that is the rule, and a recipe that
  cannot keep it at Coarse says so with this. **For the owner:** this is
  where fixed decision 3 is not kept to the letter (see "Open").
- A cell goes finer at once, and coarser only when it is `Margin` (8
  blocks) past its level's reach, so walking along a boundary does not make
  cells again and again.
- While a cell's new level is being made, its old mesh stays drawn.
- **Mixed and chipped blocks** have two forms, and both are in the chunk's
  mesh: every small cube, and **half fineness**, 12 cm. Each cell draws one of
  them, by its distance: every cube to Fine's reach (`detail.CubesReach`; with
  detail off it is High's, 96 blocks), half fineness further on. The change
  needs no job. A cube of 12 cm is of the type most of its eight small cubes
  are, the lowest ID in a tie, and is there when **two or more** of them are,
  so a post one cube thick stays. Where two cells meet, each form closes
  itself against either form of the next
  (`TestHalfAndWholeFinenessCloseAgainstEachOther`). A block of noise, the
  worst, has 90 faces near by and 24 from afar; a plot of noise is 264,000
  faces from afar (`TestAPlotOfNoiseIsWithinItsFacesFromAfar`, limit 300,000).
- **Never made for what is not near, or empty**: only cells inside
  `Reach[Coarse]` whose part of `Dressed` has vertices are ever asked for,
  nearest first, and those in view before those behind.
- **A cell is two parts**, kept as two sets of meshes: the **shell** and
  the **pieces**. `detail.Remake(from, to)` says which to make when the
  level changes. Between Full and Fine it is the pieces alone: the shell,
  which is most of the quads and of the time, is neither built nor sent
  again. A job carries the parts wanted (`detail.Job`), and the
  `CellMesh` says which it holds (`CellMesh.Parts`).

## Off the frame thread

- **A job is one chunk.** `detail.BuildChunk` builds the wanted cells of
  one chunk, one after the other, on **one worker with one Lighter**. At
  most `Policy.Jobs` jobs run at once, each of another chunk.
- The frame thread only picks the cells, takes the finished `CellMesh`es,
  and hands their vertex arrays to the card. It builds nothing.
- **One rule about the world, the one meshing has:** nothing writes to the
  world while a job runs, because the Lighter reads it up to 72 blocks
  away. But detail must **not** hold the game back as chunk meshing does:
  with the plain mesher one real cell took 7.6 ms on average and 23 ms at
  most on an M3 Max, and detail is at work whenever a keeper walks. So:
  - **A detail job does not count as `scene.meshing()`.** Server changes
    and the other things `g.hear` does are not held back for it.
  - **Whoever is about to write to the world calls detail off first**:
    `scene.settle()` before the player's own edit, and the game before it
    takes a server change that changes blocks. Calling off is cancelling
    the jobs' context and waiting for them to return, which each does
    **within one layer of blocks of one cell**. The cells a job had
    finished are kept (they are right for the world as it was, and the
    change forgets those it touches). The cell it was in is dropped and
    asked for again.
  - **No starving.** A cell that was called off twice running is next
    built **held**: that one job, of that one cell, counts as meshing, so
    server changes wait for it, as they do for a chunk. The player's own
    edit calls off even a held job.
  - **A chunk in the background is called off too** (`scene.settle`,
    `mesh.Options.Stop`): the player's own edit does not wait for it. It goes
    back to the front of the queue with its old mesh drawn. One that was
    called off twice running is waited for.
  - **Chunks go first.** No detail job starts while a chunk waits to be
    meshed again or is being meshed, and a chunk remesh that becomes due
    calls detail off.
- **Uploads have their own budget in play.** The 12 ms of `uploadBudget`
  and `takeMeshes` are for loading the land, take `mesh.Result` only, and
  are not used in play (`scene.collect` takes everything). Detail sends at
  most `Policy.UploadBytes` of vertex data a frame (1 MB; 2 MB on High, 8 MB on Ultra),
  **the frame's first upload included**; what is left waits for the next
  frame. One vertex array is at most 0.6 MB, so every frame can send one,
  and a large cell goes over several frames. A cell is swapped in when all
  the arrays of the wanted parts are on the card.
- Part 1 reports, at a walk and at a sprint (14 blocks a second) down the
  Hearthyard's street: the most time one frame spent on detail, how long
  after spawn detail is all there, how far behind the runner it falls,
  how often a job was called off, and the longest wait of a world write.
  If writes wait too long or jobs starve, the next step is to copy the
  cell's blocks on the frame thread. The light is the hard part: the walk
  to the sun reads 72 blocks.
- A `Set`, a `Library` and the recipes are never changed after they are
  made, so workers share them without a lock.

## Memory

Only meshes are kept. Grids and `Dressed` live for one build.

- **Quads held** is the one number: `Policy.MaxQuads`, at 144 bytes each
  on the card. Over it the client frees the **cells** farthest from the
  eye first. A freed cell draws its part of `Dressed`; nothing else
  changes, because every cell is drawn on its own.
- **No making and freeing again and again.** The client keeps a
  **frontier**: the distance of the nearest cell it freed, or did not
  make, for the budget. `Policy.Fits(dist, frontier)`: a cell nearer than
  the frontier is made (and may push out farther ones, which moves the
  frontier in); a cell at or past it is not made until the quads held are
  under `Policy.Refill` (90 hundredths) of `MaxQuads`
  (`Policy.Refilled`), which forgets the frontier.
- A cell that left `Reach[Coarse] + Margin` is freed at once.
- Nothing is remembered for an empty cell: its part of `Dressed` says so.
- Leaving a world, changing the look (L) or the quality frees everything.

## Budgets (proposed, not measured)

| | Off | Low | Medium | High | Ultra |
|---|---|---|---|---|---|
| Full (3 cm) to | - | - | 32 | 48 blocks | 192 |
| Fine (6 cm) to | - | 32 | 64 | 96 | 192 |
| Coarse (12 cm) to | - | 64 | 128 | 192 | 192 (never drawn) |
| Quads held (`MaxQuads`) | 0 | 320,000 | 1,000,000 | 2,400,000 | 6,000,000 |
| On the card, at 144 bytes | 0 | 46 MB | 144 MB | 346 MB | 864 MB |
| Jobs at once | - | 1 | 2 | 4 | 8 |
| Upload a frame | - | 1 MB | 1 MB | 2 MB | 8 MB |

High is the default. **Ultra** is for a strong machine: every cell in
reach has its 6 cm cubes and its 3 cm pieces, and past 192 blocks the
world is plain, as at High. A recipe that is plain at Coarse is in detail
at every distance there.

**The load, counted.** The review counted the sides that can be seen of
the blocks HOUSE is to dress (the Keep's three stones, slate, roof tile,
timber, plaster, planks, lit windows) round the baker's house in a
one-player land. The architect has not counted them again.

| Ring | Sides seen | Level at High | Ceiling a side | Quads at the ceiling |
|---|---|---|---|---|
| to 48 blocks | 21,240 | Full | 8 | 170,000 |
| 48 to 96 | 82,887 | Fine | 8 | 663,000 |
| 96 to 192 | 287,807 | Coarse | 2 | 576,000 |
| All | 391,934 | | | 1,409,000, and the pieces |

- **`detail.ShellBudget`** is the ceiling: the mean quads of a shell for
  each side that can be seen (`CellMesh.Faces`), over a cell, after
  joining: **8 at Full and Fine, 2 at Coarse**. It is a hard limit, held
  by MESHER's test and by each recipe's, on walls as the Keep has them (a
  wall with a corner and a second material), not on a flat floor of one
  material. A plain block's side is 1 quad before the chunk mesher joins
  it.
- **Pieces** are counted in `MaxQuads` too. A place's recipe states its
  own number in its test; the study's house was 73,242 quads with its
  pieces, and ten such houses in a street do not fit. HOUSE's first
  target is 25,000 quads a house at Full, pieces included.
- **At the ceilings the Keep at High does not fit**: 1.41 million against
  1.2 million. The budget rule then drops the farthest Coarse cells, which
  is safe (they draw plain) but is less than 192 blocks. Recipes under
  their ceilings bring it back: plain stone should be far under 8.
- **What part 1 must decide, with pictures and these counts:** whether
  Coarse is worth its quads. At 12 cm the recess of one cube is gone
  (`Grid.coarse` fills a group that is half full), so Coarse differs from
  plain blocks only by its materials. If it is not worth 576,000 quads,
  Coarse ends at Fine's reach. That changes fixed decision 3 (12 cm to
  192 blocks), so **the owner decides it**, not a builder.

### The limits, set by measurement

The first limits (250,000 / 600,000 / 1,200,000 quads) were guesses. On
2026-12-23 one still view of the Hearthyard was measured on an M3 Max in
a 5120x1440 window, noon, two runs of each (the last three rows one run):

| Detail | Quads held | Quads drawn a frame | Card | Median frame | Slowest 1% |
|---|---|---|---|---|---|
| Off | 0 | 0 | 0 | 7.6 / 7.4 ms | 10.2 / 10.3 ms |
| High, reach 48/96/192 | 720,273 | 441,000 | 99 MB | 11.8 / 10.6 ms | 15.4 / 14.6 ms |
| Reach 96/192/192 | 2,400,000 (at its limit) | 1,163,000 | 330 MB | 12.3 / 10.9 ms | 14.4 / 14.6 ms |
| Reach 192 for all | 2,951,072 | 1,293,000 | 405 MB | 10.9 / 11.1 ms | 14.2 / 15.1 ms |
| Reach 384 for all | 7,498,846 | 2,190,000 | 1,030 MB | 12.9 / 12.8 ms | 16.6 / 16.7 ms |
| Reach 192, each mesh drawn 2 times | 2,951,072 | 2,587,000 | 405 MB | 12.8 ms | 16.7 ms |
| ... 4 times | 2,951,072 | 5,174,000 | 405 MB | 15.8 ms | 19.2 ms |
| ... 8 times | 2,951,072 | 10,350,000 | 405 MB | 28.3 ms | 33.0 ms |

- The quads are cheap: five times as many drawn cost 1 to 2 ms. Turning
  detail on at all cost 3 to 4 ms in this view, whatever the count. That
  was the draw calls, and it is mended: "What detail costs a frame".
- So High is now 2,400,000, Medium 1,000,000 and Low 320,000. **Low and
  Medium are not measured on a slow laptop** (#190).
- About 2.5 million quads drawn a frame is the aim for a strong machine.

### What detail costs a frame

The table above is from before this was found (2026-12-23). The frame
thread, not the card, was the slow side: a view of the Hearthyard was
1,242 calls of `rl.DrawMesh` with detail off and about 2,000 with it on,
at 4 to 5 microseconds each. Each was measured by switching it on and off
every 40 frames in one run (5120x1440, High, median frame):

| Suspect | Found |
|---|---|
| The plain parts, a call each (575 to 725) | **Yes.** Without them the frame went from 12.4 to 9.5 ms |
| `rl.DrawMesh` sets the shader, textures and colour, and puts them back, for each mesh | **Yes.** Setting them once a pass took the chunks' part of the frame thread from 7.6 to about 3.4 ms |
| Overdraw | **A little.** Solid faces were drawn with blending on, so the card shaded hidden ones too. Off: 8.8 to 8.2 ms with detail, no change without |
| The grain in the shader | **No.** Within 0.4 ms, which is the noise |
| The palette and the shader values, set once a frame for detail | **No.** One cell in detail cost what none did |

So a chunk's solid faces are one mesh drawn in runs, a `meshPass` sets
the card up once for all the chunks and once for detail, and solid faces
are drawn without blending (`cmd/emberkeep/meshpass.go`). Every solid face
must have an alpha of 1: `TestSolidFacesHaveNoAlpha`. The faces and their
order are as before, and so are the pictures.

Before and after, built from one commit and run in turns, twice each
(M3 Max, median / slowest 1%; no wildlife):

| Window | Detail | Before | After | Calls of plain parts |
|---|---|---|---|---|
| 5120x1440 | High | 11.94 / 14.36 and 12.04 / 14.74 ms | 8.28 / 9.81 and 8.32 / 9.86 ms | 726, now 55 |
| 5120x1440 | Off | 8.27 / 9.97 and 8.23 / 9.70 ms | 8.39 / 9.36 and 8.34 / 9.45 ms | - |
| 1280x720 | High | 8.72 / 13.05 and 8.32 / 9.55 ms | 8.32 / 9.70 and 8.32 / 9.29 ms | 444, now 45 |
| 1280x720 | Off | 8.31 / 9.28 and 8.29 / 9.09 ms | 5.19 / 8.81 and 4.69 / 7.92 ms | - |

**A median of 8.3 ms is a floor, not a cost.** On this Mac many frames
wait for the screen (120 a second) though the bench asks for no wait, so
a frame that needs 6 ms and one that needs 8 can both read 8.3. By the
switching runs, detail at High still costs about 1.4 ms here, not 0.

- What is left of detail's cost grows with the cells drawn: about 0.6 ms
  of the frame thread for some 200 meshes, and the card's time for them.
- Measure with `-bench 10 -bench-still -window 5120x1440 -x 934 -z 1062.5
  -face 990,1060 -pitch 6 -hour 12 -wildlife off`. Compare two builds in turns in one
  sitting, since other work on the machine moves every number.
- The bench's "plain parts" are now the calls they cost over one a chunk.

**The judge of wave 2 found more** (2026-12-23, 5120x1440, the great gate,
median, two runs): High 17.15 and 16.70 ms, Off 11.58 and 11.48, the game
before detail 13.26 and 12.97, with 1,118 calls for detail. In low flight
at 1280x720 the slowest 1% was 16.1 and 10.7 ms at High against 4.0 and
3.6 before detail. So three things changed:

- A frame looks only at the cells near the eye, by chunk, and not at every
  cell held (`detail_near.go`).
- A chunk's eight cells are joined into one mesh with a run for each cell
  (`detail_join.go`).
- What a frame may spend on making and uploading detail, cover, props and
  life is one budget of 2.5 ms (`frameWork`, `framework.go`), taken in
  turn so that none starves. `-bench` prints what the frames over 12 ms
  did.

**These have not been benched yet.** Until they are, whether High can stay
the default at 5120x1440 is open, and the owner's to decide.

### The quads, shared

`MaxQuads` is one number for every builder, so it is shared out here, in
hundredths. A builder's work must fit its share **from every one of the
six fixed views, at Low, Medium and High**; the views and the share of what is
built are in `internal/detail/dress/kit_test.go` (`kitViews`,
`kitAllotment`), and `TestTheQuadsHeldAtTheViewsFitTheirShare` counts the
quads a client would hold there (every cell within Coarse's reach at its
level, the meshers as they are, one even light). A builder adds their
recipe, runs it, and reads their own line of the log against their share.
The architect changes the shares. That test counts the built share alone;
the trees count theirs in `TestTheTreesFitTheirShareOfTheQuads`, and no test
yet counts every recipe together.

| Share of `MaxQuads` | Who |
|---|---|
| 32 | Houses, and the Keep's stone and roofs (built: wave 1 and the base) |
| 12 | The Keep's outside and its ward buildings |
| 12 | The Hearthyard, roads and bridges |
| 26 | Ground, water, trees |
| 8 | Life and light, players' builds |
| 10 | Kept free |

What is built holds, at the base (2026-12-23), as the test counts it.
The hundredths in this table and under it are of the first limits (250,000,
600,000 and 1,200,000):

| View | Low (250,000) | Medium (600,000) | High (1,200,000) |
|---|---|---|---|
| The baker's street | 58,956 (23%) | 194,857 (32%) | 547,455 (45%) |
| The weaver's door | 95,900 (38%) | 267,641 (44%) | 540,266 (45%) |
| The Hearthyard's middle | 19,254 (7%) | 113,272 (18%) | 466,061 (38%) |
| The smith's row | 94,007 (37%) | 297,811 (49%) | 580,933 (48%) |
| Before the great gate | 32,920 (13%) | 194,181 (32%) | 614,799 (51%) |
| The north ward | 30,117 (12%) | 269,164 (44%) | 613,298 (51%) |

The client itself holds more than the test counts, since sun and lamp
light break joins: in the baker's street at High it held 714,029 (60%),
at Medium 260,995 (43%), at Low 70,267 (28%) ("The base, measured"). So
**about 30 of the 32 hundredths of the new limits are spent at High in
the real light**, and what is built may grow only a little: a builder of the shares below has their own share
and no more. Wave 1 held 1,042,506 at High in a street view near this
one; the room came from stone, slate and tile being plain at Coarse.

**Ultra has no shares.** Everything is at Full there to 192 blocks, so
what is built holds far more (the same count, 2026-12-23): 2,470,059 in
the baker's street (41% of 6,000,000), 2,025,597 at the weaver's door
(33%), 2,993,832 in the Hearthyard's middle (49%), 2,011,768 in the
smith's row (33%), 1,930,615 before the great gate (32%) and 3,830,317 in
the north ward (63%). As the other builders' work lands, a crowded view
will reach the limit; the budget rule then draws the farthest cells plain.

Measured in the smith's and baker's street (M3 Max, 1280x720, `-hour 12`,
8 s standing still, two runs each, 2026-12-23): High 5.86 and 6.09 ms
median a frame, 713,960 quads held (98 MB); Ultra 5.73 and 8.35 ms,
3,040,502 held (418 MB), 926,000 drawn. The two runs of Ultra differ by
more than High and Ultra do, so its cost is not settled. All detail was
there 0.42 s after the land at High and 0.7 s at Ultra.

- **A piece's limit is its own:** 700 faces at Full and 350 at Fine
  (`TestTheFaceBudgetOfTheShippedPieces`). There is no mean over all the
  pieces, which one builder's piece could break for another.
- **A solid piece is thin** by the reader's rule (`SolidPieceDeep`), and
  the test of it reads the rule, not a list of names
  (`TestASolidPieceIsThin`): a builder who adds a piece edits no test.

Still to record on the slow laptop of #190: frame time, quads drawn and
held, draw calls, the time of one job, memory. Nothing of this document
was measured there.

## Settings

- One setting, **Detail**: Ultra, High (the default), Medium, Low, Off, in Settings under
  GRAPHICS, kept in the settings file as `detail`
  (`detail.ParseQuality`). Its help line says that Ultra is for a fast
  computer, and Low for a slow one.
- **Off** dresses nothing: no Set, a nil Dresser. Only the players' own
  pieces are made, at half fineness, to 32 blocks.
- Changing between Off and any other meshes the land again (as the L key
  does), because the split of `Opaque` and `Dressed` changes. Changing
  among the others only frees or makes cells.
- The plain look (`-look plain`, the L key) draws no detail but the players'
  own pieces, as Off does.
- `-detail off|low|medium|high|ultra` on the command line overrides it for a
  screenshot or a bench (ENGINE).

## Who owns which files

Nobody edits a file that is not theirs. A change needed elsewhere is asked
for in the builder's result.

| Owner | Files |
|---|---|
| ARCHITECT (frozen; ask for a change) | `docs/detail.md`; `internal/detail/`: `doc.go`, `material.go`, `grid.go`, `quad.go`, `recipe.go`, `registry.go`, `cell.go`, `level.go`, `placement.go`, `build.go`, `detail_test.go`; `internal/mesh/point.go`, `point_test.go`; the `Dressed` split in `internal/mesh/mesh.go`, `light.go` and `join.go` (`joinParts`, `blockFace.part`) |
| ENGINE | `cmd/emberkeep/detail*.go`, and the hooks into `scene.go`, `remesh.go`, `settings.go`, `main.go`, `bench.go` that call them. `docs/architecture.md` "Rendering today", the Settings part of `docs/ui.md`, CLAUDE.md's `-detail` flag |
| MESHER | `internal/detail/shell.go`, `shell_test.go`, `internal/detail/meshbench_test.go`; `internal/mesh/join.go` but for the split, `join_test.go` |
| PIECES | `internal/detail/piece.go`, `piecequads.go`, `piece_test.go`; `data/pieces/*.json` (one piece a file); the `data/pieces` rows of `docs/tooling.md` |
| ARCHITECT, too | `internal/detail/dress/kit.go` and `kit_test.go`: the helpers and the checks every recipe shares, the table of block owners, the views and the shares of the quads |
| HOUSE | `internal/detail/dress/house.go`, `house_*.go` ([The timber houses](timber-houses.md)), `timber.go`, `plaster.go`, `rooftile.go`, `stone.go`, `planks.go` and their tests |
| The Keep's outside | `internal/detail/dress/keep_exterior*.go`, `data/pieces/keepext_*.json`, `stone.go`, [detail-keep-exterior.md](detail-keep-exterior.md) |
| Signs of life and light | `internal/detail/dress/life*.go`, `cmd/emberkeep/life.go`, `data/pieces/life_*.json`, [life.md](life.md). It is no recipe and claims no block: what moves cannot be in a cell. It holds at most 4 of the 8 hundredths of `MaxQuads` it has with players' builds (`LifeShare`), counted beside the client's own count |
| A place builder | **New files** `internal/detail/dress/NAME.go` and `NAME_*.go`, their tests `NAME_test.go`, and new pieces `data/pieces/NAME_*.json` |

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
- **Every package-level name of `NAME.go` and `NAME_*.go` begins with
  `NAME`** (`stoneTones`, `houseOwns`, `rooftileSlope`), but a recipe's
  methods and its `init`. Only `kit.go` declares names without a prefix:
  `walls`, `open`, `face`, `along`, `fdiv`, `fmod`, `turns`, `put`,
  `step`, `stand`, `iabs`. So two builders' files never declare one name.
  `TestEveryNameHasItsRecipesPrefix` holds it. A helper two recipes need
  is asked of the architect.
- **What one timber house has of its own is one entry** of `houseFolks`
  in `house_things.go` ([The timber houses](timber-houses.md)).

### Who owns which blocks

**A block type has one owner**, the recipe registered for it. The table
is also `kitBlockOwners` in `dress/kit_test.go`, and
`TestEveryDressedBlockTypeHasItsOwnerWritten` fails for a type that is
registered and not in it: a builder adds their row here and there in the
change that registers the type.

| Block type | Recipe | Owner |
|---|---|---|
| Keep stone, dark Keep stone, pale Keep stone | `stone` | HOUSE (the Keep's outside asks HOUSE for a change) |
| Lit window | `stone` | HOUSE |
| Timber | `timber` | HOUSE |
| Plaster | `plaster` | HOUSE |
| Roof tile, slate | `rooftile` | HOUSE |
| Planks | `planks` | HOUSE |
| Brick, stone | `builds` ([What players build with](player-builds.md)) | Players' builds |
| Log, leaves | `trees` ([Trees](trees.md)) | Trees and the forest |
| Flagstone | `roads_flag` | Roads and bridges ([Roads](roads.md)) |
| Ember ore | `ember_ore` | The caverns ([The caverns in fine detail](detail-caverns.md)) |
| Grass, dirt, sand | `ground` | Ground and water ([ground-water.md](ground-water.md)) |
| Every other type | none yet | Whoever registers it first, with a row here |

**A place has one box and one owner**, and inside a box a block has one
place. `TestNoTwoPlacesClaimOneBlock` asks every place of the shipped
Keep about every block where two boxes overlap (`Set.Claimers`): today
830 places, 1,302 overlapping pairs, no block claimed twice.

| Place | Box | Owner |
|---|---|---|
| Each house of the Keep's plan that the `house` recipe dresses (18 today) | Its own box (`house.Bounds`): its roof's footprint (the walls, the jetty and a block of eaves), from its base to over its chimney | HOUSE |
| The roof of each timber house (`house_roof`, 18 today) | The same box; it claims the roof's blocks and `house` does not | HOUSE |
| The barracks, the armoury, the library and the chapel on the middle ward, recipe `fourhalls` (4) | Its own box, as a house's. `house.go` leaves these four out by name | The ward buildings ([their page](detail-ward-buildings.md)) |
| The Keep's walls, towers, gates, guardians, Spire and the Great Hall's outside (`keep_exterior`; [The Keep's outside](detail-keep-exterior.md)) | One column of the world's chunks, two places over each (what is drawn at Coarse, and the rest). It claims only the trim, and leaves the ward buildings, the insides and the bridges' decks their own blocks. The ivy over a hidden room's way in is the outside's | The Keep's outside |
| The Great Hall's inside, the gallery and its two ways in, the four towers with a stair, the twelve hidden rooms (`great_hall`, `great_hall_things`: two places over one table, 40 in all; [The insides of the Keep](great-hall.md)) | Each room's inside and one block of its walls, floor and ceiling | The Great Hall |
| The ring of stones round each hearth (`hearthstone`), with a flame, a leaf or a house cut in half of them | Five by five blocks at the middle of each plot and in the Hearthyard; it claims only stone that stands on flagstones. The signpost and the anvil by it are pieces the game stands there (`cmd/emberkeep/setpieces.go`), as a dungeon's flowers, glowcaps, lanterns and cold frames are | HOUSE |
| Each of the Keep's five named trees (`trees_named`) | Its roots and its crown (`treesNamed.Bounds`); it claims only the tree's own logs and leaves | Trees and the forest |
| The three waterfalls: each cleft and each pool's rim (`falls`), crag rock only | The stream's cleft, from the brim to its end wall; the ring round the pool, three blocks high | Ground and water |
| The Hearthyard's ground, its fountain, stalls, board, arches and props | A box for each: the paving is one block high, and a stall, the board, an arch or a prop has its own ([The Hearthyard's detail](hearthyard-detail.md)) | The Hearthyard |
| The Rim Road, every lane, the Causeway's deck and parapets, the climb's and the sky bridges' decks and copings (`roads`; [Roads, lanes and bridges](roads.md)) | An arc of the ring, 32 blocks of a lane, a ledge or a bridge, each its own box | Roads and bridges |
| The dungeons' rooms and the training grounds (`halls`; worlds of their own, [Fine detail: dungeons and grounds](detail-halls.md)) | A run's rooms, from the floor to the roof; the grounds' floor and wall | Dungeons and grounds |
| The caverns: the hall under the Keep, its floor, the Ember Root, two tunnels, two wells, and the caverns under the land | [The caverns in fine detail](detail-caverns.md), "How it is made" | The caverns |
| The hearth of each of the 18 plots (`builds_hearth`) | 11 by 11 blocks round a plot's middle; it claims only the brick floor nobody may build on, and what the land lays on it | Players' builds |

The rows without a recipe yet are the architect's proposal: the owner or
the orchestrator may give those places to other builders, and the table
then changes with them. A builder whose place must reach into another's
box asks that owner to give the block up in `Claims`; the test finds it
if nobody does.

**`detail.Site` does not gain the land's plan.** It holds the Keep's
plan and where the Keep stands, and that is what waves 1 and 2 may read.
A recipe for the land (ground, roads outside the Keep, trees) is a block
type's recipe and reads the blocks round it (`Context`), which is the
same on every machine and needs no seed. A builder who cannot do their
place from the blocks asks the architect; a seed in `Site` would be a new
input every client must agree on, and is not added for a look.

## What each builder supplies

Every seam below compiles and runs today, so all four start at once.

**ENGINE** (`cmd/emberkeep/detail*.go`). Given: `detailInputs`,
`detailDresser` in `detail.go`; `detail.BuildChunk`, `Job`, `Remake`,
`Policy` (`LevelAt`, `Fits`, `Refilled`), `CellsNear`, `Palette`,
`CellMesh`'s vertex arrays, `Cell.Distance`, `CellsOf`;
`mesh.ChunkMesh.Dressed` and `Split`.

- `newDetail(w, land, quality) *detailView`: inputs (with
  `Inputs.PaletteRows` from `detail.Palette`), the palette texture.
- **One function for the `mesh.Builder`**, from the look, the slice and
  the Dresser, used in all five places of "Every way a chunk is meshed".
  `scene.put` uploads the solid faces as one mesh (`solidMesh`), with the
  run of each part of `Dressed` and `Near`.
- `(*detailView).want(eye, seen)`: the cells to make and the parts of
  each, nearest first: only cells whose part of `Dressed` has vertices,
  in a chunk with `Split`, not waiting, not held by `Pops`, not the
  workshop's while a slice is shown; by `Policy.LevelAt`, `Remake` and
  `Fits`.
- `(*detailView).start(w)` / `collect()`: jobs of `detail.BuildChunk`, one
  chunk a worker, at most `Policy.Jobs`; no job while a chunk waits or is
  meshed. `collect` sends vertex arrays within `Policy.UploadBytes` a
  frame and swaps a cell in when its arrays are all on the card.
- `(*detailView).callOff()`: cancel, wait, keep the finished cells. Called
  from `scene.settle()` and before a server change is taken. The held job
  for a cell called off twice.
- `(*detailView).draw(...)`: for each cell its meshes (shell, pieces) or
  its part of `Dressed`, with the block material; the palette bound for
  detail.
- `forget(cells []detail.Cell)` and `refresh(chunks [][3]int)`, from
  `scene.remesh`, `scene.queue`, the carve and regrowth paths, `Pops`'
  release and the slicer, as "Edits" says. Those callers pass the
  **changed blocks**.
- `(*detailView).trim(eye)` and `unload()`: the memory rules above, with
  the frontier.
- The Detail setting, `-detail`, F3's line (cells, quads held and drawn,
  draw calls, the last job's time, jobs called off), and `-bench` numbers
  for part 1.
- Tests: an edit two blocks from a cell across a chunk's border forgets
  it; a chunk held by `Pops` makes no cell; a chunk without `Split` draws
  none; a frame's uploads stay within the budget.

**MESHER** (`shell.go`, `join.go`).

- `meshShell(d *Dressed, light Light, level Level) []Quad`: greedy joins
  on the light grid, closed by itself, `d.Stopped()`, within
  `detail.ShellBudget`.
- The shaded-edge join in `internal/mesh/join.go` for whole blocks.
  `TestJoinedFacesLookTheSame` must still hold, and the faces of dressed
  blocks still go to their cell's part (`joinParts`).
- The two light tests and the budget test of "Meshing"; a bench of one
  house-like cell at each level. `TestEveryCellIsClosedByItself`,
  `TestTheFaceOnABorderIsDrawnByTheCellWithTheGap` and
  `TestAnEditChangesOnlyTheCellsNearIt` must hold unchanged.

**PIECES** (`piece.go`, `piecequads.go`, `data/pieces`).

- `pieceQuads(p *Piece, half bool) []PieceQuad`: joined faces.
- `meshPieces(d, lib, light, half) ([]Quad, missing int)`. It may be
  handed a `Dressed` without its rim (a job for the pieces alone), and
  asks `d.Stopped()` between placements.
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
  and what players build, so rule 8 is theirs first: the three stones and
  the two roofs are nearly all of the 392,000 sides.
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

## Wave 1 as merged

Where the merged code differs from the text above, this section is right.

- **Edits use a signature** (ENGINE). `build.Edit` and a server's chunk
  carry chunks, not blocks, so `scene.remesh` and `scene.queue` call
  `detailView.changed(chunks)`: each made cell of those chunks and of the
  ring round them compares a hash of its blocks and `EditReach` round
  them. `CellsNear` stays for tests and tools.
- **One more budget rule** (ENGINE): a cell farther than every held cell
  is not made while it would pass `MaxQuads`.
- **Detail is High** when no setting is saved, and for `-screenshot` and
  `-bench` without `-detail`. The owner has not confirmed it.
- **The mesher** (MESHER) asks light at block corners; slices inside one
  layer of blocks share the light of the layer's front face; faces join
  where the joined light stays within 1 step of 255 of each cube corner's
  (`shadeSlack`); a nook darkens the sky's share to 5/6, 4/6 or 3/6.
  Coarse is 2.15 quads a side under a torch on the sample wall, over its
  ceiling of 2. The shaded-edge join for whole blocks
  (`internal/mesh/join.go`, `joinShaded`) is written and **off**:
  pictures with it are not the same pixel for pixel.
- **The three frozen tests of `detail_test.go` count cube faces**
  (`CubeFaces`), so they hold with joins on. The `TestMain` that turned
  joins off for the test binary is gone (the base, 2026-12-23).
- **Pieces** (PIECES): a palette entry may say `"sway": true`; it is read
  and carried (`PieceQuad.Sway`) and drawn still. The reader's limits are
  in `docs/tooling.md`. A piece that is not `passable` may be 3 voxels
  thick (`SolidPieceDeep`): the integrator raised it from 2 for the
  house's shutters, which lie in a recess one cube deep and stand one
  voxel proud. **The architect accepts 3**: it is the recess of one cube
  (2 voxels) and a voxel, still within fixed decision 4's 1/8 block of
  what a body bumps into, measured from the wall the body meets. Where a
  piece is placed is its recipe's to hold (rule 4);
  `TestTheHousesStayWithinTheirDepth` does for the houses.
- **The house** (HOUSE, `dress/house.go`) places its own 21 pieces
  (`house_*.json`) and, added at the merge, what stands at a front
  (the baker's bench with the cat, loaves, basket and barrel; one thing
  of `houseSpare` at other houses) and a trade's own sign (`sign_bread`,
  `sign_anvil`, `sign_candle`, `sign_honey`). Wave 2 replaced
  this with [The timber houses](timber-houses.md). A trade's sign hangs 9 voxels into blocks the recipe
  cannot read (`Reach`). **The architect accepts it for the Keep's
  houses only**, on this ground: the blocks under a jetty are the plan's,
  no player can build there (the Heart is not land), and
  `TestTheHousesStayWithinTheirDepth` holds every placed voxel free in the
  shipped Keep. It is not a rule for others: a recipe of a block type,
  which also dresses what players build, places nothing further than it
  can read.
  `stone.go` registers one recipe, "stone", for the three Keep stones and
  the lit window; `rooftile.go` serves slate too.
- **The baker's house had no doorway in the world**: the plan put its
  chimney in its own doorway, and the smith's, the healer's, the
  armoury's and the chapel's the same. Fixed at the base: see "The base".
- **Measured at the merge** (M3 Max, 1280x720, `-hour 12`, 10 s, twice
  each, under the lock; the Hearthyard street standing still, and the
  bench's flight):

  | View | Detail | Median frame | Slow 1% | Faces drawn a frame |
  |---|---|---|---|---|
  | Street, still | Off | 5.78 / 4.71 ms | 9.87 / 7.75 ms | 1,390,238 |
  | Street, still | High | 6.83 / 6.87 ms | 10.65 / 10.27 ms | 1,709,693 (440,058 of detail) |
  | Flight | Off | 4.76 / 4.34 ms | 9.30 / 9.48 ms | 830,293 / 840,480 |
  | Flight | High | 5.79 / 6.07 ms | 10.88 / 13.22 ms | 867,077 / 859,380 (49,355 / 43,351 of detail) |

  At High in the street 1,247 cells hold 1,042,506 quads (143 MB on the
  card) against the 1,200,000 allowed, 410 draw calls a frame are
  detail's, a job takes 7.7 ms on average and 33 ms at most, the frame
  thread spends 0.23 ms a frame on detail, and all detail is there 1.05 s
  after the land. The baker's house is 28,653 quads at Full with the real
  meshers under one even light (target 25,000), 25,286 at Fine and 3,918
  at Coarse.
- **Seen in the pictures, and fixed at the base** (below), but the roofs' steps: the detail materials of stone
  are lighter than the plain blocks' tiles, so the Keep's walls change
  colour where detail ends; a player's wall of timber, plaster and roof
  tile is flatter in detail than plain (no grain on timber, no courses on
  a roof tile's side); the roofs are still the plan's block steps.

## The base, after the review of wave 1's pictures

What changed between wave 1 as merged and the base wave 2 builds on
(2026-12-23). Where it differs from the text above, this section is
right.

- **No chimney stands in a door.** `keep.House.Stack` puts a house's
  chimney at the west or north gable, but at the east or south one when
  the door is in that gable; `keep.House.DoorAt` is the doorway's rule,
  and the recipe reads both. Five houses changed (the baker's; the
  smith's, the healer's, the armoury, the chapel).
  `TestNoHousesDoorwayIsFilled` holds every doorway open, with the
  columns before and behind it. **Saves:** the generator is 9, so the
  Keep's `Rev` differs and a saved world's Heart is stamped again on its
  next start, as for every change of the plan ([The Keep](keep.md),
  `Land.Restamp`). The save form does not change, and no player's land is
  touched: the Heart is not land.
- **The seams on plaster are gone** ("The sheets at a cell's border").
- **Stone, the lit window, roof tile and slate are plain at Coarse**
  ("Distance"), and stone's colours are its tiles' own, so a Keep wall no
  longer loses its courses and changes colour 96 blocks away.
- **A stone top is paved**: setts of 8 by 6 small cubes in rows, flush
  joints, three shades (`stonePave`), 2.05 quads a side on a floor.
- **Every material has a grain** ("Materials"), from the shader.
- **Roofs**: three tiles in eight are lighter or darker (they were three
  in sixteen), one tile in eight is a small cube longer than its course,
  and a roof's end shows its courses. Wave 2 gave the timber houses' roofs
  one slope, eaves, a ridge and barge boards ([The timber houses](timber-houses.md));
  every other roof is still the plan's block steps.
- **Warmth**: plaster is warmer (230, 212, 174), braces are three small
  cubes wide, and five to seven windows in eight have a box of flowers.
  Wave 2 gave the timber houses bigger ivy and flowers. **Not done:** a lantern's light (a
  light is a block; the plan would have to hold one).
- **Names cannot meet** ("Who owns which files", "Who owns which
  blocks").

### The base, measured

M3 Max, 1280x720, `-hour 12`, 10 s, under the lock, no wildlife. The
street is `-x 941 -z 1046 -face 953,1076 -pitch 14` standing still (wave
1's street view was not recorded to the block, so its row above is near
this one and not the same); the flight is the bench's own. Each was run
**four times, in two rounds of two** about an hour apart, on the same
build but for a colour.

| View | Detail | Median frame, round 1 | round 2 | Slow 1%, round 1 | round 2 | Faces drawn a frame | Quads of detail held |
|---|---|---|---|---|---|---|---|
| Street, still | Off | 4.93 / 4.99 ms | 6.84 / 5.24 ms | 8.60 / 8.63 ms | 10.05 / 9.04 ms | 1,010,514 | - |
| Street, still | Low | 8.31 / 8.33 ms | 5.40 / 5.68 ms | 9.59 / 10.04 ms | 6.47 / 7.34 ms | 1,063,238 (61,100 of detail) | 70,267 of 250,000 |
| Street, still | Medium | 8.32 / 8.32 ms | 6.20 / 5.51 ms | 9.58 / 9.91 ms | 9.58 / 6.93 ms | 1,150,622 (161,158 of detail) | 260,995 of 600,000 |
| Street, still | High | 8.10 / 8.34 ms | 6.29 / 6.21 ms | 9.99 / 9.83 ms | 9.78 / 9.60 ms | 1,343,719 (384,813 of detail) | 714,029 of 1,200,000 |
| Flight | Off | 5.16 / 5.19 ms | 4.94 / 5.41 ms | 9.17 / 9.82 ms | 10.32 / 12.18 ms | 829,832 to 837,883 | - |
| Flight | High | 6.93 / 6.87 ms | 5.43 / 5.81 ms | 10.90 / 10.93 ms | 10.20 / 10.54 ms | 858,775 to 868,511 (35,987 to 38,648 of detail) | 445,042 at most |

**The counts are steady and the times are not.** The two rounds differ by
2 ms on one build: other work ran on the machine (the lock holds one
heavy job at a time, not every job). Round 1 alone would say detail
costs 3.4 ms in the street at any quality, and round 2 that High costs
about 1 ms; neither is proved. What the rounds do show: no run's median
was over 8.4 ms (120 a second), and High in the street is in the range
wave 1 measured (6.8 ms). The times want a quiet machine and are **not
settled here**. At High in the street 228 draw calls a frame are
detail's and 216 the plain parts'; at Low 47 and 378. Go memory was 2.6
to 3.3 GB in every run, Off included, and 98 MB of detail were on the
card at High in the street. The baker's house is 23,832 quads joined at
Full, 20,282 at Fine, 2,576 at Coarse.

## Open, and not decided here

- **For the owner: Coarse and fixed decision 3.** Decision 3 says 12 cm
  to about 192 blocks. At the base, stone, lit windows, roof tile and
  slate are the plain block from Fine's reach (96 blocks at High) on,
  because 12 cm cubes show less of them than their tile; timber, plaster,
  planks and the houses' own blocks are still drawn at 12 cm to 192.
  The architect chose it and the owner has not agreed. To take it back,
  delete the `PlainWhenCoarse` method of `stone` and of `rooftile`: one
  line each. The walls then lose their courses between 96 and 192 blocks
  again, and the quads held rise towards wave 1's.
- **For the owner:** whether detail is High when no setting is saved.
- Every number under "Budgets", on the slow laptop of #190.
- A recorded walk along the Keep's wall, to see whether anything pops
  where a level ends. Only still pictures were taken.
- The mesher's Coarse sample wall is 2.15 quads a side under a torch,
  over `ShellBudget`'s 2. Stone no longer has a Coarse level, so the
  Keep does not meet it; the number is not brought under 2.
- Land in detail (part 4): block types' recipes for `Grass` and `Dirt`,
  which touch far more cells than houses do. The budgets must be measured
  with them before they ship ("The quads, shared"). Roads are built
  ([Roads](roads.md)).
- Players placing pieces and blocks of several materials (part 5): it
  changes saves and the protocol, and is not in this design.

## The review of 2026-12-23

A critic read the first contract against the code and raised 15 points.
The architect checked each. All 15 name a real fault. Four were confirmed
by a test that failed first (1, 2, 5, and 3 by a shared Lighter under
`-race`); the others by reading the code named. The numbers the review
measured (cell counts, sides seen, build times, quads of one cell) were
**not measured again**; they are quoted here as the review's. Where the
review's own fix was not taken, the row says so and why.

| # | The fault | What changed |
|---|---|---|
| 1 | Holes at a border when one side is in detail and the other plain, or at another level | Every cell is closed by itself. **Not taken:** a skirt drawn by both sides. Two cells would draw one face twice, and where both have a gap the skirt from the next block's Grid is empty, so the hole stays. Instead the cell with the gap owns the face, and the next cell's block counts as whole |
| 2 | A recessed face has no lamp light | `Lighter.At` takes the nearest cell light can be in, within one small cube |
| 3 | One Lighter shared by workers is a data race | A job is one chunk on one worker with one Lighter (`BuildChunk`). The review's choice (a) |
| 4 | "Indexed" upload cannot be done | No index array; 144 bytes a quad; arrays of 4,096 quads at most. The review's choice (a) |
| 5 | An edit two blocks away leaves a cell stale | `CellsNear` (two blocks, diagonals too). `Claims` is limited to the six blocks at the sides, so no chunk on a diagonal needs a new mesh |
| 6 | Thousands of cells built to learn they are empty; work never ends | An empty part of `Dressed` is an empty cell. `HeldPlain` is gone. **Not taken:** a batch set by a time budget. A job can be called off within a layer instead, and part 1 measures the time to settle |
| 7 | A chunk swapped only when all its cells were ready, against cells levelled and freed one by one | **Not taken:** presence by chunk, and freeing whole chunks. `Dressed` is in eight parts instead, so each cell swaps on its own: nothing is built and not drawn, and freeing one cell changes one cell. The frontier and `Refill` are taken |
| 8 | The Keep does not fit the budget | `ShellBudget`, the load table, rule 8. **Not taken:** dropping Coarse. It is fixed decision 3; it is put to the owner with the numbers |
| 9 | No upload budget in play; arrays built on the frame thread | `Policy.UploadBytes`, the first upload included; vertex arrays made on the worker; arrays cut to 0.6 MB |
| 10 | A click and every server change wait for detail | Detail does not count as meshing; it is called off (`BuildChunk`'s context, `Dressed.Stopped`); the held job against starving; chunks first. **Not taken yet:** a copy of the blocks and a light that needs no world. It is the next step if part 1's numbers ask for it |
| 11 | Light sampled "after joining" contradicts joining by light | The light grid, and joining only where it is equal or straight |
| 12 | Three of five ways to mesh a chunk do not pass the Dresser | "Every way a chunk is meshed", one function, `ChunkMesh.Split` |
| 13 | The workshop's slicer is ignored | `mesh.Dresser` takes the world being meshed; no cells in the workshop's chunk while a slice is shown |
| 14 | A placed block is drawn twice while it pops in | No cell is made while its chunk is held; only the cells at the edit go plain, the rest of the chunk keeps its detail |
| 15 | Full and Fine build and send the same shell twice | `Remake`, `Job.Parts`, shell and pieces kept apart |
