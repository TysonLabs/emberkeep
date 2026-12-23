# What players build with

How fine detail (#459) dresses **brick**, **stone** and the **hearth** in the
middle of each plot. Planks and the lit window have recipes of their own
([Fine detail](detail.md), "Who owns which blocks"). Blocks of several
materials and Small Things are in
[Building in fine detail](fine-building.md).

Code: `internal/detail/dress/builds.go` (brick, stone, the arm) and
`builds_hearth.go`. Pieces: `data/pieces/builds_*.json`.

## The rules no build may break

A child stacks grey blocks and leaves a hole in them. The wall then looks
finished, and it is still theirs. `builds_test.go` holds each rule.

1. **The block you placed is the block you see.** The mean colour of a wall and
   of a floor is within 10 of 255 of its tile's.
2. **The outline stays square.** Brick is always whole. Of stone, a joint one
   small cube deep and the one cube where three open sides meet may be gone,
   at most 16 of the 64 cubes of a side.
3. **Still.** A block placed beside another may finish or unfinish an edge of
   it. It never moves or turns its pattern: that is counted in the world's
   small cubes. At most 48 of the 64 cubes of another side change, and its
   mean colour by at most 16.
4. **No gifts.** Nothing is put on a build that its keeper did not place. The
   one exception is the arm that holds a torch or a lantern they hung in the
   air.
5. **Off is instant.** A chipped, carved, mixed or wet block is drawn as the
   plain block ([Fine detail](detail.md)). Its neighbours do not change: a
   chipped block is still part of the wall, so no coping or corner stones grow
   round it.

## Brick

Cut stone, a block long and 3 small cubes high, with pale joints, each course
half a stone from the last.

| Part | When |
|---|---|
| Warm corner stones | Where two open sides meet. Long and short sides swap from course to course, and from one face to the other |
| Stones on end | The lowest 4 cubes of a block with nothing under it and brick on both sides |
| Pale coping | The top 2 cubes of a wall with nothing over it, and 2 cubes in from the edge |
| Slabs | Tops and undersides: one slab is one block |

So a hole has a sill, corner stones and a row of upright stones over it, a
stair has a pale edge on each step, and a pillar is all corner stones. Over a
hole with planks above it there are no upright stones: a block does not decide
for the block above it.

## Stone

Fieldstone: three stones a metre, dark joints, and one level joint in six open
by a small cube, never on a top. A wall and a cliff get the same recipe, which
cannot tell them apart. So stone has no coping, corner stones or stones on
end: on a hill they would look like stairs somebody built.

## The arm

A torch with nothing under it, or a lantern with nothing over or under it, gets
an iron arm from the brick, stone or planks beside it. In a corner the wall that faces
east or west holds it. Between two such walls both do. Another block type's
recipe gives arms by calling `buildsArms` and adding its types to
`buildsHolds`.

## The hearth of a plot

One Place for each of the 18 plots, laid out from the hexagons alone. It
claims a block only where the land laid it and nobody may build
(`TestTheHearthsAreWhereTheLandLaysThem` holds both, on every plot).

| Part | Made of |
|---|---|
| The ring | Worn boulders under a pale seat that runs from stone to stone, black with soot on the side to the fire. A gold flame on its north, east, south and west stones, as on the signpost |
| The logs | Four, pointing at the fire, charred at that end |
| The embers | Coal and glow. The flame and the smoke over them are not drawn here: they are the signs of life's |
| The floor | Slabs, a pale ring and four pale paths, ash inside the ring, and moss where it meets grass |
| On the seat | A pot on an iron crane, two mugs and a bun, and two cushions. The cushions' colours are the plot's own: that is how a friend's hearth differs from yours |
| On the floor | A pile of split logs |

The signpost and the anvil are the game's (`cmd/emberkeep/hearthsign.go`), and
no thing stands within half a block of them. No tuft or cairn stands on the
floor or the stones (`worldgen.Land.OnHearth`). The things are pictures: nobody
sits on a cushion yet.

## Budget

Brick, stone and the hearth are plain at Coarse (12 cm). Counted by
`builds_test.go` on 23 December 2026, under one even light:

| What | Quads | A side |
|---|---|---|
| Brick, two walls crossing | 6,815 | 6.3 |
| Stone, two walls crossing | 6,156 | 5.7 |
| A brick house with a stair and a pillar | 2,992 | 6.5 |
| A stone house, the same | 3,084 | 6.7 |
| A hearth with all its things | 1,658 to 1,724 (limit 2,500) | |
| Natural stone and hearths round a plot, at High | 17,009 to 22,500: under 1% of `MaxQuads` | |

A keeper's own builds come on top. Lamps and shadows break joins, so the game
holds somewhat more.

## See it

```
go run ./cmd/emberkeep -screenshot hearth.png -detail high -wildlife off -hour 11 -x 892.5 -z 1503 -y 194 -face 896,1507 -pitch -22
EMBERKEEP_HOUSE_SHOTS=/tmp/builds go test ./internal/detail/dress -run TestDrawTheBuilds
```

The second draws huts of brick, stone, planks and every block mixed, stairs,
pillars and a hearth, with no window.
