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
  heading in the Library) and `mount` (`floor`, `wall`, `ceiling`, or
  `doorway` for what stands on the floor in the middle of an opening), and
  may say `words`, more words that a search finds it by, and `earned`, the lasting
  thing of a quest that has it (`quest.Lasting`): the server refuses it from who has not
  got that yet (`build.NotEarned`), and the Library does not show it. No two have the same
  name, a group's entries stand together, and the file's order is the order
  they are shown in. `Catalogue.Groups` and `Catalogue.Search` give them to
  the Library, and `Spec.PictureTurn` the turn for its picture. The size, the
  anchor and whether it glows come from the piece's file. **An ID
  is for good, because it is in saves: only add entries.** A fitting whose
  ID the game does not have stays in the world and is not drawn.
- **Light.** A kind that glows has an ID from 3000 up (`world.LitFitting`)
  and lights as far as a lantern block, 9 blocks. The number alone says so:
  the light needs no table. `World.LightAt` and `World.Glowing` count it.
- **A fitting stops nobody** and holds no water back. A door leaf stands
  open or shut as it is placed. It holds nothing: a chest among the fittings
  is a picture of a chest. The gear on an Armour Stand (#604) is no exception:
  it is marked in its owner's gear, not in the fitting, so a copy or a
  blueprint of a stand is an empty one ([Architecture](architecture.md),
  "Armour stands").
- **It stays when what it hangs on goes**, as a torch does. It goes when a
  player takes it, or breaks its home with a brush of whole blocks. Water
  comes and goes round it.
- **Placing never takes one away.** A place, a fill and a stamp leave a block
  that is the home of a fitting empty, and the preview shows it in orange
  (`Plan.Held`, `Stamping.Barred`). A small cube does not go where a fitting's
  anchor is, so cubes never bury one.
- **All of it is on the player's own land.** Every block that any part of it
  is in must be one the player may change (`MayEdit`). So nothing hangs over
  a neighbour's land, over the road (up to the height the road needs) or the
  hearth, or out of the workshop's room.
- **Where it goes** (`fitting.Spec.Seat`): its middle at the aimed place, to a
  quarter of a block. If small cubes are in the way there, it slides along
  the surface, by up to half its size, until it is clear. If it fits
  nowhere, it goes where the least of it is in the wall and its anchor is
  free. A door goes to the middle of the opening aimed at. Give `Seat` the
  world the player sees (`game.aimWorld`: the workshop may hide layers).

### Limits

| What | Limit | Where |
|---|---|---|
| types in one block | 16 | `world.MaxKinds` |
| fittings with the same home | 8 | `world.MaxFittings` |
| fittings in a cell of 16 blocks a side | 256 | `world.MaxFittingsCell` |
| fittings on a plot, or in a workshop room | 4,096 | `build.MaxPlotFittings` |
| longest side of a fitting's piece | 64 voxels (4 blocks) | `fitting.MaxSide` |

The plot's limit holds for a hand, a stamp, undo and redo
(`Rules.Fittings`, from `build.FittingsOn`). A stamp places what fits and
says how many it left out (`Stamping.LeftOut`, `Full`). Mirroring a room
only moves fittings, so it needs no count. `FittingsOn` takes 3 ms with 12
full plots: the server counts once a request, and the game must keep its
count and take it again only when its world changed, not in every frame.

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
The game works out which chunks to draw again (`build.PutCell`). A larger
edit sends chunks, as before. A block whose chunk still waits to be sent
joins that chunk, so a brush asked as several cubes never shows it half done.

Protocol 28 adds:

| Message | What it is |
|---|---|
| `PlaceFitting`, `TakeFitting` | put a fitting in a block, or take that very one out |
| `Paint` | change the type of the cubes that are there; the shape stays |
| `Cell` | the server tells one block |
| `UseFitting` | open or shut the door that is there (protocol 36, #637). The server ignores it until #637 is built |
| `BarFitting` | a kind of build bar slot; `Index` is the fitting's ID |
| `Undo`, `Redo`, `EditStep` | as before, and on the player's own land too |
| `Stamp` | has `Mirror`: the copy is flipped west to east, then turned (`build.Copy`) |
| `StepAside` | the server tells the asker that an undo, a redo, a blueprint to load or an edit of the room was not done, because something solid would be in a body. The game says "Step out of the way first" |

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
after the recipes' own. The client keeps the fittings of a cell apart from
the recipes' pieces (`detail.PartFittings`): a block edited beside a lamp
drops the cell to plain, and the lamp must not blink. A cell with a fitting
and nothing dressed is made too. The ghost is the same piece, drawn
see-through.

**Distance.**

| How far | Mixed and chipped blocks | Fittings |
|---|---|---|
| near (Full, to 48 blocks on High) | every cube | whole pieces |
| Fine (to 96 on High) | every cube | half fineness |
| further | half fineness: cubes of 12 cm, the most common type of each 2 x 2 x 2 | not drawn; their light stays |

The half-fine faces are apart from the rest of the chunk's
(`ChunkMesh`, a part a cell, as `Dressed` is). A cube of 12 cm is kept when
2 or more of its 8 small cubes are filled; the lowest block ID wins a tie.
With Detail off, every cube is drawn to 96 blocks, and fittings are still
drawn, at half fineness, to 32 blocks. **Budgets**: a plot with 4,096
fittings holds the frame time of [Fine detail](detail.md) on each preset; a
plot of noise is at most 300,000 faces beyond 96 blocks; and "One click"
below.

### One click

The limit is on the whole click and not on one chunk: **at most 16 ms of the
frame it is in**, near a lamp and at a chunk's corner too, for a house in
stripes. That includes the wait for a chunk the workers have in hand
(`scene.settle`): it calls those jobs off (`mesh.Options.Stop`) and does not
wait for them, except for a chunk called off twice before.

- An edit says which chunks must be drawn again at once (`Edit.Now`: their
  faces changed) and which may follow (`Edit.Later`: only their light may have
  changed, or what shows through a small cube at their side). The game makes
  the first in the frame and queues the others on the workers. This is in
  the base.
- An edit that leaves what a block hides (`World.Covers`) and the light it
  gives (`World.LightAt`) as they were changes no light, so it has no
  `Later` for a lamp's sake. Most edits of small cubes, and paint, are so.

Measured with `go test -run xxx -bench ClickNearALamp ./internal/mesh` on 23
December 2026 (M3 Max, loaded, one core, twice): in a house with a lamp where
8 chunks meet, a click made all 8 again in 64 to 67 ms; now it makes 1, in
8 to 12 ms. For a whole block at the corner of its chunk it is 4 chunks, 30
ms: over the limit. So the chunks of `Now` are made side by side on the
workers, and the frame waits for them: the whole click is then 9 ms on 16
cores, without the graphics card (`BenchmarkOneClick`; F3 shows it). A slow
laptop is not measured.

## Edits

`internal/build` has the rules that the preview and the server both ask.
`build.Rules` is what they hold an edit to: whose land, whose bodies, and how
many fittings the plot has.

| Edit | Call | What it does to mixes and fittings |
|---|---|---|
| place small cubes | `PlacePiecesIf` | adds cubes of any type to a block with room, but not where a fitting's anchor is |
| take small cubes | `BreakPiecesIf` | takes cubes of every type; fittings stay |
| place blocks | `PlanPlace`, `Do` | fills empty blocks; one with a fitting is left empty |
| break blocks | `PlanBreak`, `Do` | takes blocks, and the fittings in the brush |
| paint | `PaintIf` | changes the type and never the shape |
| place, take a fitting | `CanPlaceFitting`, `PlaceFittingIf`, `TakeFittingIf` | gives a reason when it cannot (`Refusal`) |
| clear, mirror, fill, replace, copy a box | `room.go` | mirror and copy take both along; replace goes by small cube; fill leaves a block that has cubes or a fitting |
| stamp a blueprint | `StampPlan`, `Stamping.Do`, `Stamp` | turns and mirrors both along; adds its fittings to those there; leaves out what `CanPlaceFitting` refuses |
| undo | `Record`, `Step.Back`, `Step.Again` | the block as it was, with everything |

- **Open doors.** `world.Fitting.Open` says that a door is open. An open door is the same
  fitting as when it is shut (`Fitting.Is`): it cannot be placed twice, `TakeFitting` takes it
  either way, and it keeps its place in the block's list. In the bytes of a chunk or a `Cell` it is the
  highest bit of the fitting's two bytes of place. `PlaceFitting` and `TakeFitting` do not send
  it, and the server places every fitting shut. Nothing opens a door yet (#637).
- **Undo.** In the workshop: 64 steps of the whole room, as before. On a
  player's own land: 16 steps, a press of a button each (`EditStep`), of at
  most 65,536 blocks in all for a player; the oldest go first. A block that
  changed since is left alone, and nothing solid comes back into a body.
  **Water is nobody's edit**: air and any water count as the same, so a bank
  comes back after its pond ran into the hole. Where the step wants air or
  water back, what is there now stays.
  Steps are kept while the server runs, and are forgotten when the player
  leaves. While something solid would come back into a body, on the land as
  in the workshop, the whole step waits and the player is told `StepAside`:
  half a step could not be finished later.
- **Bodies are tested by small cube**, against cubes that are not there now
  (`Shape.InTheWay`, `Step.Back`). A keeper who stands on half a block can undo,
  redo, mirror, fill, replace and load.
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

1. Press X. The Library opens. The small things are in its tabs (#637): big
   pictures, a name under each. **Furniture** has Home, Friends, Lights,
   Signs and Gifts, **Doors & Windows** has Doors and Windows, and
   **Meadow** has Garden.
2. Click a picture. It goes on the bar and is in hand.
3. Point at the house. A see-through lamp sticks to the wall. It turns its
   own back to the wall. A thing that stands on the floor turns its front to
   the player.
4. Right click. It is there, with a small pop.
5. Point at it and left click. It is gone. Nothing behind it breaks, with any
   brush, and however long the button is held.
6. Ctrl+Z takes back the last click. It works on the land too.

A thing that stands also goes on another small thing: a bear on a chair, a
bed or a table. It sits at the height of the voxels pointed at
(`detail.FittingShape`), not on the top of the box round them. Pointed at a
chair's back, it goes on the seat below. It moves clear of the back
by itself. A side with nothing to sit on, such as a barrel's, is no such
place: then the block behind counts.

A thing that cannot go there has an orange ghost and one short line:

| Reason (`build.Refusal`) | The line |
|---|---|
| the wrong side for it (`Seat`) | "Try a wall" / "Try the floor" / "Try a ceiling" |
| `NotYours` | "Only on your own land, and not over the road" |
| `InTheWay`, `AlreadyIn` | "Something is there" |
| `TooClose` | "Too many things here" |
| `PlotFull` | "Your land is full of small things" |

**Mixing needs no new tool.** With a small brush (T), put another block on
the bar and right click: the cubes go in beside the others.

**Paint: hold N.** The brush's box turns to a paint colour. Right click
changes what is pointed at to the block in hand. The shape stays. It works
with every brush.

### The left button

`game.smallFirst` gives the first fitting on the line of aim: the first the
line meets a voxel of, so a bear on a chair and not the chair, and else the
first whose box it meets. It is **first** when it is nearer than the block on
the same line, or there is no block. `leftHold` (`cmd/emberkeep/buildinput.go`) has the
rule; `game.leftClick` asks it. The brush makes no difference.

| In hand | Points at a fitting first | Points at a block first |
|---|---|---|
| a small thing | takes it | nothing: a small thing in hand never breaks a block |
| a block | takes it | breaks, with the brush |
| a block, C held | chips the block behind | chips |
| a blueprint | takes it | nothing, as today |

One press does one kind of thing. A press that took a fitting does nothing
more until the button is let go. A held break goes on along a wall, and does
nothing where a fitting is first. The preview shows what the click would do:
a frame round the fitting, and none on the blocks behind. A right click with
a small thing in hand places one, and does not repeat.

### For a parent

| Key | With a small thing in hand | Else |
|---|---|---|
| G | a quarter turn | turn a blueprint, as today |
| R | a quarter turn, as G (#637) | a bigger brush |
| J | mirror it | mirror a blueprint |
| arrows, Page Up, Page Down | move it one voxel (3 cm) from where it is aimed | move a blueprint, as today |
| middle click | take the kind and the turn of the one pointed at | pick a block; from a mixed block, the cube pointed at |
| Ctrl+Z, Ctrl+Y | undo and redo, on the land too | the same |

In the workshop the box tools, fill, replace, mirror, copy and
blueprints all keep mixes and small things. A small room with timber, plaster
and a lit window can be made once and stamped as often as wanted.

Shift and Left Ctrl are not used for building: they roll, sprint, sink and
fly fast, and the workshop starts flying. The arrow keys are the careful
way to place: aim, then move by 3 cm. The offset is kept while the same thing
is in hand, as a blueprint's is.

## Older worlds are refused

The owner decided on 23 December 2026 that worlds saved before this do not
carry forward. Form 18 is the first form of this world, and the oldest read
(`oldestForm`). A world of any older form is refused with
`server.ErrOldWorld`: "it was made by an older Emberkeep, before the world
was built in fine detail: start a new world". **The file and its `.bak` are
not changed, moved, copied or removed**
(`TestAWorldFromBeforeFineDetailIsLeftAsItIs`, with a real form 17 file). The
Emberkeep that saved it still opens it.

From form 18 on, worlds carry forward again
([Architecture](architecture.md), "Saved worlds carry forward"). The save is
form 25 now, and a world of form 18 to 24 is upgraded as it loads.

## Who owns what

One branch each, `feat/w3-<name>`, from `feat/w3-foundation`. Nobody edits
another's files; ask the owner for a change. Contract tests are in files
with `//go:build w3`: run them with `go test -tags w3 <package>`. **A builder
is done when their contract tests pass and the tag is off**, and the limits
and pictures named here are shown.

| Builder | Files | What is left to do |
|---|---|---|
| **world** | `internal/world`, `internal/physics`, `internal/flow`, `internal/view` | **First:** keep Parts by chunk, not in one map for the world: `partsIn` looks at every Part there is for each chunk that has one, so joins and autosaves are slow ("What the server may spend"). Then lower the memory of a mixed block (4.9 MiB a plot). Fuzz `LoadCell`. Test bodies on mixed blocks. The API and the bytes stay |
| **server** | `internal/server`, `internal/proto`, `internal/wire`, `internal/host`, `internal/workshop`, `cmd/emberkeep-server`, `cmd/launcher`, `docs/server.md` | Done: the three requests, with `Server.rules`; `Cell` for an edit of one block; undo on the land, also when water moved (`landundo.go`); the workshop's steps for them. Contract: `fine_contract_test.go`, with the tag off |
| **drawing** | `internal/mesh`, `internal/detail` (but not `dress/`), `cmd/emberkeep/detail*.go` (`detail.go` too), `scene.go`, `upload.go`, `remesh.go`, `ghost.go`, `thumbs.go` and their tests, `docs/detail.md` | Done: fittings in the cells; both kinds of distance; fittings with Detail off; the ghost and the Library's pictures of a fitting, which the tools use; "One click". Contract: `internal/detail/fittings_contract_test.go` |
| **tools** | the rest of `cmd/emberkeep` (`main.go`, `online.go`, `library.go`, `buildbar.go`, `buildinput.go`, `toolbar.go`, `boxtools.go`, `placing.go`, `preview.go`, `pick.go`, `undo.go`), `docs/ui.md`, `docs/playtest.md`, and this file | "The player's tools", all of it. The base has the rule of the left button (`leftHold`), `game.rules`, `game.planCopy` with `game.mirror` for J to turn on, and takes `Cell` and `StepAside`. Contract: `finetools_contract_test.go` |
| **pieces** | `internal/fitting`, `data/fittings`, new files in `data/pieces` (but not `builds_*`), `docs/pieces.md`, `docs/tooling.md` | Done: 103 kinds that families want, in the six groups, with 23 new pieces (`home_*`). Each stands, hangs or leans right on its mount, and the tests of `Seat` run over every kind |
| **builds** | `internal/build`, `internal/detail/dress/builds*.go`, `data/pieces/builds_*.json` | The dress of the blocks players build with and of the plots' hearths (the `player-builds` spec). Rules of `internal/build` as others need them; `BenchmarkStamp` for a room of mixes |

Three shared tables take **rows** from builds, and nothing else of them:
`kitBlockOwners` in `internal/detail/dress/kit_test.go`, the table of block
owners in `docs/detail.md`, and the `builds_*` pieces in `docs/pieces.md`.
Anyone who finds this file wrong tells tools in their result.

The order to merge: **world first** (the server's tests with full plots
wait on it), then server and builds in any order, then drawing, pieces and
tools. `main.go` and this file have one owner, tools; `scene.go` has one,
drawing.

### What the server may spend

The slow lookup of Parts is not only in joins. An autosave packs the world on
the server's own loop (`internal/host`), once a minute when something changed,
and every player waits for it. `go test -run xxx -bench TwelveMixedPlots
./internal/world` has 12 plots of 11,060 blocks of 4 types: "save" took 202 to
204 ms and "join" 238 to 241 ms (23 December 2026, M3 Max, loaded, twice).
The red team had 2.83 s for the first save and 0.47 s for the next, with the
land round it.

World is done when: "save" and "join" are at most 100 ms each; a second
save after an edit of one chunk is at most 10 ms (keep a chunk's packed bytes
until it changes); and `Server.Snapshot` of 12 such plots on real land is
measured and at most 250 ms the first time. The limits are the architect's
aim and not yet shown to be possible: if one is not, say so with the numbers.

## What the base has

Built and tested: the mixed block, the fitting, their bytes, the save form
and its refusal, the protocol and its bytes, all of the table in "Edits",
stamps that mirror and keep to the plot's limit, on the server too, the
catalogue with 103 kinds, its groups and search, `Seat`, `Box` and `Pick`, the drawing of a mixed
block near by and far, placed fittings and their ghost, the light of a lit
fitting, the split of a click's chunks, the
rule of the left button, the game taking a `Cell`, the player's tools
(pictures: `-workshop -demo -menu small`, `smallfloor`,
`smalldone`, `librarytab1`), and the server
that does what they ask: small things, paint, and undo on the land
(`TestTheToolsAndTheServerAgreeOnFineDetail` joins the two).

Not built: the rest of "What is left to do".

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
12. No part of a fitting is over the road or another's land, so a shop sign
    does not hang over the street in front of a plot.
13. Placing blocks goes round small things. To build where one is, take it
    first.
14. A brush of whole blocks still takes the small things in it, and the
    preview frames them.

## What the red team changed

| Fault found | What was done |
|---|---|
| A first click on a lamp broke the wall behind it | "The left button"; `leftHold` and its tests; `finetools_contract_test.go` for the default brush and a hold of 0.5 s |
| A fitting could hang over a neighbour | `CanPlaceFitting` and `StampPlan` ask for every block of `Spec.Box`; the road counts too |
| `Seat` put anchors in walls | `Seat` has the world, slides, and centres doors (`doorway`) |
| A click near a lamp made 8 chunks in one frame | `Edit.Later`, queued; the rest is "One click", drawing's |
| Placing erased small things | They are kept; `Plan.Held` |
| Stamps passed 4,096 | `Rules.Fittings`, `Stamping.LeftOut` and `Full`; undo and redo too. `MirrorBox` only moves what is there, so it has no check |
| Nothing carried a mirrored stamp | `proto.Stamp.Mirror`, `build.Copy` |
| Shift+G and Left Ctrl also move the body | J mirrors; no key for 3 cm, the arrows do it |
| Undo failed where water moved | Air and water count as the same |
| Undo was refused on half a block, without a word | Bodies are tested by small cube; `StepAside` |
| Files with no owner, or the wrong one | "Who owns what" |
| A buried lamp's light stayed | Every edit compares `LightAt` and `Covers` before and after |
| Autosave stalls everybody | "What the server may spend"; `BenchmarkTwelveMixedPlots`; world merges first |
