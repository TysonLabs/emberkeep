# Building in fine detail

The contract of wave 3 of #459 (part 5): players build at the detail the
world has. A block may hold several materials, one for each 6 cm small
cube. Players put small things made of 3 cm voxels on their builds: a
lantern, a sign, a flower box, a door leaf. The base is built (see
"What the base has"); six builders finish it, each in their own files.

Words used here, and in the code:

| Word | What it is |
|---|---|
| small cube | an eighth of a block on each side, 6.25 cm (`world.Parts` = 8) |
| voxel | half a small cube, 3 cm (`world.Voxels` = 16 a block) |
| mixed block | a block whose small cubes are of 2 to 16 block types |
| main type | the type most of a mixed block's cubes are of; the lowest ID in a tie. `World.At` gives it |
| piece | a 3 cm model, a file in `data/pieces` ([The pieces](pieces.md)) |
| fitting | a piece that a player put on a build (`world.Fitting`). The player reads "Small Things" |
| home | the block that a fitting's anchor voxel is in |

The rules that stay: the server decides; nobody changes another player's
plot; servers are private, for about 12 players on a Mac mini; the server
checks that a request is a possible one, and there is no other work
against cheats.

## The mixed block

- **In memory** (`internal/world/mix.go`). The chunk holds the main type, as
  one byte a block (`Chunk`). A block that lost cubes, or is mixed, has a
  `world.Part`: 64 bytes that say which cubes are there and, when mixed, a
  list of up to `MaxKinds` = 16 types and 4 bits a cube. A whole block of
  one type has no Part. A mixed block with every cube keeps its Part and
  hides what is behind it (`World.Covers`, `Part.Full`).
- **One form.** The same cubes are always stored the same way: main type
  first, the others by ID, no type that is not used. So worlds compare with
  `Part.Equal` (never `==`), and the same world is always the same bytes.
- **What can be a cube**: any opaque block type, and a player's own blocks.
  Not water, a torch, a lantern block or air.
- **What sees only the main type**: light (a mixed block gives its main
  type's light), the far view, water, footsteps. This is by choice: they are
  the same for a chipped block today.
- **Collisions**: a body meets the cubes that are there, whatever they are
  of. `internal/physics` needs no change. A mixed block is as solid as its
  shape.

The calls: `CubeAt`, `CubesAt` and `PutCubes` (a whole block's cubes),
`AddPiece`, `TakePiece`, `PaintCube`, `CopyCell` (a block with its cubes and
fittings, turned and mirrored) and `AppendCell` with `LoadCell` (one block's
bytes).

## The fitting

- `world.Fitting{ID, At, Turn, Mirror}`: a kind, the voxel of its home that
  the piece's anchor voxel is at, quarter turns clockwise (0 faces south),
  and whether it is mirrored. It is stored with its home
  (`internal/world/fitting.go`).
- **The kinds** are in `data/fittings/fittings.json`, read by
  `internal/fitting`. An entry says `id`, `piece`, `name`, `group` (its
  heading in the Library) and `mount` (`floor`, `wall` or `ceiling`). The
  size, the anchor and whether it glows come from the piece's file. **An ID
  is for good, because it is in saves: only add entries.** A fitting whose
  ID the game does not have stays in the world and is not drawn.
- **Light.** A kind that glows has an ID from 3000 up (`world.LitFitting`)
  and lights as far as a lantern block, 9 blocks. The number alone says so:
  the light needs no table. `World.LightAt` and `World.Glowing` count it.
- **A fitting stops nobody** and holds no water back. A door leaf stands
  open or shut as it is placed. It holds nothing: a chest among the fittings
  is a picture of a chest.
- **It stays when what it hangs on goes**, as a torch does. It goes when its
  home is filled with a block, or is broken by a brush of whole blocks.
  Water comes and goes round it.

### Limits

| What | Limit | Where |
|---|---|---|
| types in one block | 16 | `world.MaxKinds` |
| fittings with the same home | 8 | `world.MaxFittings` |
| fittings in a cell of 16 blocks a side | 256 | `world.MaxFittingsCell` |
| fittings on a plot, or in a workshop room | 4,096 | `build.MaxPlotFittings` |
| longest side of a fitting's piece | 64 voxels (4 blocks) | `fitting.MaxSide` |

There is no limit on mixed blocks: a chunk with every block of 16 types is
12.2 MB, and one message and one saved chunk hold that
(`world.MaxChunkBytes`, `wire.MaxEvent`).

## On the wire and on disk

A chunk is form 5, or form 6 when packed is shorter
(`internal/world/codec.go` has the bytes). After the runs of main types come
the Parts, then the fittings. A Part writes its cubes in 1, 2 or 4 bits
each, the fewest that hold its types, and leaves out the 64 bytes when every
cube is there. The reader takes only the bytes the writer gives.

**An edit of one block sends that block** (`proto.Cell`), not its chunk.
The game works out which chunks to draw again (`build.ChangedIn`). A larger
edit sends chunks, as before.

Protocol 28 adds:

| Message | What it is |
|---|---|
| `PlaceFitting`, `TakeFitting` | put a fitting in a block, or take that very one out |
| `Paint` | change the type of the cubes that are there; the shape stays |
| `Cell` | the server tells one block |
| `BarFitting` | a kind of build bar slot; `Index` is the fitting's ID |
| `Undo`, `Redo`, `EditStep` | as before, and on the player's own land too |

### Measured

`go test -v -run TestWhatAPlotCosts ./internal/server`, on 23 December 2026
(M-series Mac). The plot has 20 houses, 11,060 blocks built, in 18 chunks.
*Carved*: a corner of 2 x 2 x 2 cubes is off every block. *Mixed*: every
block has 4 types in noise, which does not pack, and the plot has all its
4,096 fittings.

| | Plain | Carved | Mixed |
|---|---|---|---|
| in memory, over the empty land | 33 KiB | 1.3 MiB | 4.9 MiB |
| the plot's chunks, on the wire | 10 KiB | 39 KiB | 1.5 MiB |
| the largest chunk, on the wire | 1 KiB | 4 KiB | 193 KiB |
| in the save, gzipped | 11 KiB | 39 KiB | 1.5 MiB |
| as runs, before gzip | 34 KiB | 758 KiB | 1.5 MiB |
| one block's bytes (`Cell`) | 4 | 69 | 136 |
| packing the plot's chunks | 1 ms | 5 ms | 14 to 19 ms |

Twelve plots as dense as the last column are 18 MiB to send to a keeper who
joins, and 60 MiB of memory. Without `Cell`, each click in the densest
chunk would send 193 KiB to every player; with it, 136 bytes.

Drawing, `go test -run xxx -bench MixedWall ./internal/mesh`: a mixed block
in a wall is 8.5 faces in stripes (as people build) and 100 in noise (the
worst). A whole plot of noise is then about 1.1 million faces: see
"Distance".

## How it is drawn

**A mixed block.** The chunk mesher draws it cube by cube, each with its own
type's atlas tile on every side, and joins equal faces within the block
(`mesh.addPart`). So it is right in every look and with Detail off. It is
not dressed: a recipe skips a block that has a Part, and the 3 cm surface
begins again at the next whole block. A block of one type that is chipped
still shows what it is made of inside (`BlockID.Exposed`).

**Light.** Each face takes the light at its middle, as a chipped block's
does. Light does not pass a full mixed block.

**Joins.** The face between a mixed block and a neighbour shows only where a
cube is missing. That includes a dressed neighbour (`detail`'s `covers`).

**A fitting** goes through the detail renderer as a piece:
`detail.FittingPlacement` gives its place, and `Dressed.Places` holds it
after the recipes' own. A cell with a fitting and nothing dressed must be
made too. The ghost is the same piece, drawn see-through.

**Distance.** (The drawing builder's.)

| How far | Mixed and chipped blocks | Fittings |
|---|---|---|
| near (Full, to 48 blocks on High) | every cube | whole pieces |
| Fine (to 96 on High) | every cube | half fineness |
| further | half fineness: cubes of 12 cm, the most common type of each 2 x 2 x 2 | not drawn; their light stays |

The half-fine faces are apart from the rest of the chunk's
(`ChunkMesh`, a part a cell, as `Dressed` is). With Detail off, fittings are
still drawn, at half fineness, to 32 blocks. **Budgets**: a plot with 4,096
fittings holds the frame time of [Fine detail](detail.md) on each preset; a
plot of noise is at most 300,000 faces beyond 96 blocks; making one chunk
again after a click takes at most 8 ms on one core for a plot in stripes.

## Edits

`internal/build` has the rules that the preview and the server both ask.

| Edit | Call | What it does to mixes and fittings |
|---|---|---|
| place small cubes | `PlacePiecesIf` | adds cubes of any type to a block with room |
| take small cubes | `BreakPiecesIf` | takes cubes of every type; fittings stay |
| place blocks | `PlanPlace`, `Do` | fills empty blocks; a fitting in one goes |
| break blocks | `PlanBreak`, `Do` | takes blocks, and the fittings in the brush |
| paint | `PaintIf` | changes the type and never the shape |
| place, take a fitting | `CanPlaceFitting`, `PlaceFittingIf`, `TakeFittingIf` | gives a reason when it cannot (`Refusal`) |
| clear, mirror, fill, replace, copy a box | `room.go` | mirror and copy take both along; replace goes by small cube; fill leaves a block that has cubes |
| stamp a blueprint | `StampPlan`, `Stamp` | turns both along |
| undo | `Record`, `Step.Back`, `Step.Again` | the block as it was, with everything |

- **Undo.** In the workshop: 64 steps of the whole room, as before. On a
  player's own land: 16 steps, a press of a button each (`EditStep`), of at
  most 65,536 blocks in all for a player; the oldest go first. A block that
  changed since is left alone, and nothing solid comes back into a body.
  Steps are kept while the server runs, and are forgotten when the player
  leaves.
- **Blueprints** are chunk bytes, so they hold mixes and fittings, and so do
  the workshop, the clipboard and the pieces of the Keep
  (`data/keep/pieces/*.bp`). A fitting alone in the air is part of the shape.
  A stamp leaves out a fitting that would be one too many where it goes.
- **Chests** are the Keep's, by its plan. Players cannot place one that
  holds anything.
- **Regrowth and carving by skills** are in the training grounds and the
  wards, where nobody builds. No skill changes a player's build.
- **A refused request** sends the asking game the block or the chunk as it
  is, so its copy is put right.

## The player's tools

What it costs: **nothing.** Every block, brush, paint and small thing is
there from the first minute. Nothing is earned, paid for or used up.

### For a 6-year-old

1. Press X. The Library opens. A fourth tab is **Small Things**: big
   pictures, a name under each, under Lights, Doors, Garden, Signs, Home and
   Friends.
2. Click a picture. It goes on the bar and is in hand.
3. Point at the house. A see-through lamp sticks to the wall. It turns its
   own back to the wall. A thing that stands on the floor turns its front to
   the player.
4. Right click. It is there, with a small pop.
5. Point at it and left click. It is gone. Nothing behind it breaks.
6. Ctrl+Z takes back the last click. It works on the land too.

A thing that cannot go there has an orange ghost and one short line:

| Reason (`build.Refusal`) | The line |
|---|---|
| the wrong side for it (`Seat`) | "Try a wall" / "Try the floor" / "Try a ceiling" |
| `NotYours` | "This is not your land" |
| `InTheWay`, `AlreadyIn` | "Something is there" |
| `TooClose` | "Too many things here" |
| `PlotFull` | "Your land is full of small things" |

**Mixing needs no new tool.** With a small brush (T), put another block on
the bar and right click: the cubes go in beside the others.

**Paint: hold N.** The brush's box turns to a paint colour. Right click
changes what is pointed at to the block in hand. The shape stays. It works
with every brush.

### For a parent

| Key | With a small thing in hand | Else |
|---|---|---|
| G | a quarter turn | turn a blueprint, as today |
| Shift+G | mirror it | mirror a blueprint |
| arrows, Page Up, Page Down | move it one voxel (3 cm) from where it is aimed | move a blueprint, as today |
| Left Ctrl held | line up to 3 cm and not to a quarter block | as today |
| middle click | take the kind and the turn of the one pointed at | pick a block; from a mixed block, the cube pointed at |
| Ctrl+Z, Ctrl+Y | undo and redo, on the land too | the same |

In the workshop the box tools, fill, replace, mirror, copy and
blueprints all keep mixes and small things. A small room with timber, plaster
and a lit window can be made once and stamped as often as wanted.

**Which thing is pointed at.** `fitting.Catalogue.Pick` gives the first
fitting on the line, and how far it is. If it is nearer than the block, a
left click takes the fitting. With C held (chip) or a brush over 1 block, a
left click ignores fittings and breaks blocks.

## Older worlds are refused

The owner decided on 23 December 2026 that worlds saved before this do not
carry forward. The save is form 18, and form 18 is the oldest form read
(`oldestForm`). A world of any older form is refused with
`server.ErrOldWorld`: "it was made by an older Emberkeep, before the world
was built in fine detail: start a new world". **The file and its `.bak` are
not changed, moved, copied or removed**
(`TestAWorldFromBeforeFineDetailIsLeftAsItIs`, with a real form 17 file). The
Emberkeep that saved it still opens it.

From form 18 on, worlds carry forward again
([Architecture](architecture.md), "Saved worlds carry forward"). Until this
work is released, form 18 may still change: write its saved world again
(`TestWriteSaveFixture`), and add no form 19.

## Who owns what

One branch each, `feat/w3-<name>`, from `feat/w3-foundation`. Nobody edits
another's files; ask the owner for a change. Contract tests are in files
with `//go:build w3`: run them with `go test -tags w3 <package>`. **A builder
is done when their contract tests pass and the tag is off**, and the limits
and pictures named here are shown.

| Builder | Files | What is left to do |
|---|---|---|
| **world** | `internal/world`, `internal/physics`, `internal/flow`, `internal/view` | Keep Parts by chunk, not in one map for the world: `partsIn` looks at every Part there is for each chunk that has one, so a full server's join is slow. Then lower the memory of a mixed block (4.9 MiB a plot). Fuzz `LoadCell`. Test bodies on mixed blocks. The API and the bytes stay |
| **server** | `internal/server`, `internal/proto`, `internal/wire`, `internal/host`, `cmd/emberkeep-server`, `cmd/launcher`, `docs/server.md` | The three requests; `Cell` for an edit of one block; undo on the land; counting a plot's fittings (only its own: `MayEdit`); the workshop's steps for them. Contract: `fine_contract_test.go` |
| **drawing** | `internal/mesh`, `internal/detail` (but not `dress/`), `cmd/emberkeep/detail_*.go`, `remesh.go`, `ghost.go`, `thumbs.go`, `docs/detail.md` | Fittings in the cells; both kinds of distance; fittings with Detail off; the ghost and the Library's pictures of a fitting. Contract: `internal/detail/fittings_contract_test.go` |
| **tools** | the rest of `cmd/emberkeep` (`main.go`, `online.go`, `library.go`, `buildbar.go`, `toolbar.go`, `boxtools.go`, `placing.go`, `preview.go`, `pick.go`, `undo.go`), `docs/ui.md`, `docs/playtest.md` | "The player's tools", all of it. The game already takes `Cell` |
| **pieces** | `internal/fitting`, `data/fittings`, new files in `data/pieces`, `docs/pieces.md`, `docs/tooling.md` | From the 15 kinds of the base to about 60 that families want, in the six groups; new pieces where none fits (a welcome sign, a child's bed, a kite, a flower pot in each colour). Each stands, hangs or leans right on its mount |
| **builds** | `internal/build`, `internal/detail/dress/builds.go`, `data/pieces/builds_*.json` | The dress of the blocks players build with and of the plots' hearths (the `player-builds` spec). Rules of `internal/build` as others need them; `BenchmarkStamp` for a room of mixes |

The order to merge: world, server and builds in any order, then drawing,
pieces and tools. `main.go` has one owner, tools.

## What the base has

Built and tested: the mixed block, the fitting, their bytes, the save form
and its refusal, the protocol and its bytes, all of the table in "Edits",
the catalogue with 15 kinds, `Seat`, `Box` and `Pick`, the drawing of a
mixed block near by, the light of a lit fitting, and the game taking a
`Cell`.

Not built: everything in "What is left to do". In a game of the base a
small brush already mixes types; a fitting cannot be placed and is not
drawn.

## Defaults chosen

Each was open. Say so on #459 to change one.

1. Nothing is earned or paid for.
2. Fittings stop nobody, doors too. A door that opens is not in this work.
3. A fitting stays in the air when its wall goes.
4. A lit fitting lights as a lantern block, whatever its size.
5. A mixed block gives its main type's light, so one glowing cube in a stone
   block looks lit and lights nothing.
6. A mixed block is not dressed in 3 cm detail. It shows the plain tiles.
7. 16 types a block, 8 fittings a block, 256 a cell, 4,096 a plot.
8. Undo on the land: 16 presses.
9. Paint is on N. J and O stay free.
10. The player reads "Small Things"; the code says fitting, because "piece"
    has two meanings already.
11. Fittings may overlap. Only the anchor's place must be free.
