# The timber houses

The Keep's 18 timber houses, drawn at fine detail (#459). Each is one
trade's, and it reads as that trade from the street, from the garden and
through the door. This page says what makes a house and how to change one.
[Fine detail](detail.md) has the rules every recipe obeys, [The pieces](pieces.md)
the models, and [The Keep](keep.md) the blocks the houses are made of.

Nothing here changes a block, a save, a collision or the protocol. With
Detail off, or beyond its reach, the houses are the plain blocks.

## What tells one trade from another

| Where | What | In |
|---|---|---|
| The gable | A **badge** of 12 x 12 marks, framed in timber: a loaf, an anvil, a hive | `house_art.go` |
| The upper storey | The **braces** cut to a figure of 12 x 16 marks: a ladder, a heart, waves | `house_art.go` |
| Shutters and door | One of eight **dyes**. No two houses that stand side by side share one. The weaver has them all | `house_folk.go` |
| Plaster | One of five **washes**: cream, butter, rose, mist, sage | `house_folk.go` |
| The roof | A **picture** laid over the tiles: hearts, stars, a comb, soot, moss | `house_roof.go`, `house_things.go` |
| Over the door | The trade's **sign**, without a letter on it | `house_things.go` |
| Round it and inside | Its **work**: the baker's rack and oven, the beekeeper's hives, a loom | `house_things.go` |
| Somewhere | One **brass mouse** | `house_things.go` |

The healer's badge and sign are a heart with a leaf. They are never a red
cross, which is a protected emblem.

## The roof

The plan lays a roof as steps of whole blocks, three up for two in. The
place `house_roof` lays pieces over the steps: courses of tiles six voxels
up for four in, so the slope is one slope; eaves with their rafters' ends;
a ridge and two finials; and barge boards up the gables, with the plaster
drawn out to them. A body passes through all of it, as it must: only blocks
stop a body. The tiles stand up to two blocks over the lowest part of a
step.

The roof is a place of its own because it is plain past Fine's reach while
the walls are not. Where the wall of the house next door stands against an
eave, the eave is left out.

## Changing a house

`houseFolks` in `house_things.go` has one entry a house, by its name in
`data/keep/keep.json`. A house of timber with no entry gets a plain one
(`houseFolkOther`). A wall is a letter: `N`, `E`, `S`, `W`, `D` for the
door's side and `C` for the chimney's. `b.at('E', 5, 0, 0, "log_pile")`
stands a piece five blocks along the east wall, on the ground, against the
wall; `b.on` puts a piece on a piece, and `b.room` puts one inside.

A house needs its pieces' sizes to place them, and they are written in
`house_sizes.go`. After you change a piece's size or anchor, change it there:
`TestTheHousesKnowTheirPiecesSizes` fails until the two agree.

To see the houses without the game, front and back:

```sh
EMBERKEEP_HOUSE_SHOTS=/tmp/houses EMBERKEEP_HOUSE_ONLY=baker,smith \
  go test ./internal/detail/dress -run TestDrawTheHouse
```

## What the tests hold

`house_folk_test.go`, on every timber house of the shipped Keep:

- every house has a trade, and every piece made for the houses is in use;
- every piece is placed once, and every house has one mouse on something;
- all 8 blocks of every doorway are open, and no piece stands in the way
  from four blocks inside to six before it (a step and a rug lie flat);
- badges and braces read the right way round on all four walls;
- no cube is taken but from the outermost layer, and no piece is in a wall;
- a changed block falls to its type's recipe, and a carved one to today's
  drawing;
- the same world gives the same quads twice.

## What it costs

Quads of one house with its roof and pieces, joined, under one even light
(`TestEveryTimberHouseIsInItsBudget`):

| Level | Least | Most | Cap |
|---|---|---|---|
| Full | 27,258 | 47,225 | 48,000 |
| Fine | 25,337 | 42,744 | 44,000 |
| Coarse | 2,221 | 3,729 | 5,000 |

HOUSE's first target was 25,000 a house at Full. These are over it: the
roof, the garden and the room are new. What a frame may hold is the share of
`TestTheQuadsHeldAtTheViewsFitTheirShare`, 32% of each quality's quads, and
the six views keep it. The fullest are the smith's row at Low and at Medium.

## Not done

- A lantern by a door glows and lights nothing: a light is a block, and the
  plan would have to hold one.

The four ward buildings of stone are not this recipe's:
[The ward buildings](detail-ward-buildings.md) has them.
