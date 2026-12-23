# Ground and water in fine detail

How grass, earth, sand, ponds and the Crag's three waterfalls are drawn
with Detail on (#459). [Fine detail](detail.md) is the contract they work
to. Nothing here changes a block, a height, a save or the protocol, and
with `-detail off` the land is drawn as before.

There are two parts:

- **The blocks**: a recipe for grass, dirt and sand
  (`internal/detail/dress/ground_water.go`, "ground") and a place for each
  waterfall (`internal/detail/dress/falls.go`, "falls").
- **The ground cover**: the meadow and the shores
  (`cmd/emberkeep/cover.go`, `cover_meadow.go`, `cover_shore.go`). A block
  that touches water is never dressed, so all that stands at the waterline,
  on the water and under it is cover.

## The blocks

| Block | What it gets |
|---|---|
| Grass, its top | Drifts of deeper, lighter and drier green, metres wide, in squares of 25 cm. Beside a path its edge is worn to earth in bites |
| Grass, an open side | Turf hangs 25 to 37 cm down, one small cube (6 cm) proud of the soil. One side in five is ragged. Where the step stands on grass, a row of grass grows up its foot |
| Dirt | A level dark seam that runs round a whole cut; hollows with stones or a root in them; a nick out of a step's edge. Rarely a find: a bit of the giants' blue plate, or an ember bead |
| Sand | Steps slump: the top edge has lost one or two small cubes here and there. Tops have patches of paler sand. A step over water is damp at its foot |

- Every block of the three that can be seen is dressed, so no dressed top
  lies beside one with a tile. Their colours are the tiles' own means.
- They are plain past Fine's reach (`PlainWhenCoarse`): at 12 cm a step
  would be a green half over a brown half, which the tile shows as well.
- Blades hang from the turf, and stones, roots and now and then a snail sit
  under and on it. None is placed over a path or a floor.
- The finds cannot be picked up. Digging the block breaks them.

**The falls.** The cleft of each stream is cut in long wet ledges, mossy
under each lip, with roots at its top. The pool below has a rim laid in
the giants' blocks. Two rocks part each stream near its edge. Each fall
has one thing of its own: the north one the giants' fish, cut in the wall
behind the spring, and a tin cup on a chain; the east one a nest; the west
one two stranded toy boats. The stream's own bed and banks touch the water
and stay as they are.

## The ground cover

Nothing grows in the column of a small thing that a player put on the grass
(`ground` in `cmd/emberkeep/props.go`).

Cover is sculpted in patches of 32 x 32 columns, as the props of
`props.go` are, and stands beside them: a column with a prop has no
meadow. It reads only the blocks, so it is the same on every machine, and
only the land has it (no dungeon, workshop or training ground, and nothing
in the mist).

**The meadow**, on open grass:

- Long grass with seed heads, tufts, and short grass, in drifts. Nothing
  is taller than 14 voxels, under a block, so no creature and no mark on
  the ground is hidden.
- Flowers of one kind stand together: daisies, buttercups, cornflowers,
  poppies, pinks, lilac bells, primroses, marigolds.
- Low mats of clover, a few molehills, and in some patches a ring of
  toadstools.
- Under a tree it is sparse: the wood's floor is laid by the trees
  ([Trees](trees.md)).
- Before a door and beside a path nothing grows, and the next block has
  short grass only (`coverTread`). A door is known from the blocks: a place
  to stand in with something built over it.

**The shore**, at still water with a bed of the land's own. One smooth
field over the land says what a stretch of shore is (`shoreBayAt`): a
reedbed, a corner of lilies, or open beach to get in from. Weed grows on
the bed in groves, sand runs out at the waterline so it is ragged, and
marram, shells and driftwood lie on the sand. On some beaches somebody left
their things: a rod with its float on the water, toy boats, or a place to
sit (`shoreSetOf`, one a patch at most). Flowing water, water under a deck
and built basins have none of it, and a drained pond loses it.

### Where it is drawn, and what it costs

| Detail | Near, at 3 cm | Thin, to | The most quads in any view (`coverPolicyFor`) |
|---|---|---|---|
| Ultra | 48 blocks | 128 | 340,000 |
| High | 34 | 96 | 225,000 |
| Medium | 2 | 56 | 85,000 |
| Low | none | 32; reeds and lilies, no weed or sand | 20,000 |

- Thin cover has fewer and wider blades, and pieces at half fineness.
- A quad of cover is 96 bytes on the card. It is **not** in `MaxQuads`.
- It is sculpted on the frame thread, a row of columns at a time, for
  about 1.5 ms of a frame at most (`coverFrame`).
- An edit marks the patches over it and beside it. They stay drawn as they
  were until sculpted again, a few frames later.
- A picture (`-screenshot`) waits until all of it is there.

### Frame time

Measured on an M3 Max on 2026-12-23, under the lock, with no wildlife,
standing at the first hearth (`-x 832 -z 1507 -face 896,1470 -hour 14`),
twice each. The two runs differ by 0.2 ms at most on High.

| Detail | Mean frame | Draw calls of plain parts a frame |
|---|---|---|
| High, all of it | 18.4 / 18.5 ms | about 3,200 |
| High, no cover | 18.2 / 18.4 ms | |
| High, the ground not dressed | 8.3 / 8.4 ms | 177 |
| High, neither | 8.3 / 8.3 ms | 177 |
| Medium | 18.5 / 18.5 ms | about 3,250 |
| Low | 18.9 / 19.4 ms | about 3,280 |

- The cover costs about 0.2 ms.
- **Dressing the ground costs about 10 ms at every quality, and it is not
  the quads**: Low draws 41,000 of them. The faces that a recipe may dress
  are kept in parts of 16 blocks, so that a part can give way to its
  detail (`scene.go`), and each part is a draw call of its own, however far
  away it is. Grass is in nearly every chunk of the land, so the whole
  land is drawn in parts. **This has to be mended in the scene before the
  release**: a chunk with no cell in detail should be drawn in one call.
- 8.3 ms is the screen's own rate (120 a second), so the true cost without
  the ground may be lower, and the 10 ms higher.

### The blocks' share

Under one even light, as `detail.md` counts shares, the ground's shell and
pieces hold at most 13 hundredths of `MaxQuads` in every view of
`TestGroundFitsItsShareAtEachQuality`: half of what ground, water and
trees share. The fullest is the Heartwood. **In the real light they hold
about 1.5 times as many there**, because the sun through leaves splits
joins. In the Keep's views the ground is about one hundredth.

To add ground cover of another kind, add a function to `coverKinds`.

`go test ./cmd/emberkeep -run 'Cover|Shore|Beach|Door' -v` and
`go test ./internal/detail/dress -run 'Ground|Falls|Sand' -v` print the
counts.
