# The Mossy Meadowlands

The land of the leveling zone `mossy_meadowlands` (#570, #549): deep emerald clover,
patches of tall wildflowers, winding shallow streams and crumbling mossy ruins. It
is sunny and gentle, the first wild place beside home. This page is about the land
and how it is drawn, and about how a player's home is to look different beside it.
Creatures, encounters and effects have their own pages.

**No world of the game has a meadow yet.** The zone's list of hexagons in
`data/world/zones.json` is empty. While it is, the generator makes the same land as
before, block for block (`TestLandAsBeforeTheBog`, `TestNoMeadowYet`). The meadow is
made only for a picture or a measurement, with `-meadow`. All its parts are joined:
once a new world has the hexagons, its sites fill with creatures
([Encounter pockets](architecture.md#encounter-pockets-567-570-575-576-578)) and a Duck Family
swims on each stream.

Tyson decided on 25 December 2026 where it will lie: **`[0, 1]`, `[-1, 1]` and
`[-1, 2]`**. Those are the Heart's land today, so it waits for #549 Phase 2, which
shrinks the Heart to `[0, 0]`. See [below](#before-the-zone-gets-its-hexagons).

## Look at it

    go run ./cmd/emberkeep -meadow cmd/emberkeep/testdata/meadow -screenshot meadow.png -x 1048 -z 1382 -face 1075,1402 -pitch -6 -hour 13

`-meadow DIR` makes the land with the meadow on the hexagons `mossy_meadowlands` has
in `world/zones.json` in that folder. `cmd/emberkeep/testdata/meadow` has two made-up
ones, `[1, 3]` and `[2, 2]`, beside player 1's hexagon. The game's own
Bubbling Bog is on `[3, 1]`, `[4, 0]` and `[4, -1]`, so the picture has both, with a
border between them. The same file has the bog there too, for
`-bog cmd/emberkeep/testdata/meadow` if the game's bog moves. The flag
works only with `-screenshot` or `-bench`, and not with `-join`: such a world is made
in memory and never saved. The hexagons must form one group along shared sides, and
none may be the Heart's, a player's or the bog's.

Other places to stand in seed 1:

| View | `-x -z -face` |
|---|---|
| Stream | `1062 1436 1034,1454` |
| Mossy well | `1161 1371 1161,1355` |
| Ruins | `1044 1422 1028,1431` |
| Flooded Root Cellar | `1171 1392 1171,1412` |
| Stone circle | `986 1442 986,1466` |
| Conservatory, from outside | `1176 1326 1151,1302` |
| Conservatory, from its arch | `1164 1315 1149,1300`, with `-pitch 10` |
| From the edge of home into the meadow | `961 1470 985,1456` |
| The dressed home | `897 1486 896,1507` |

`-life-at SECONDS` holds the pollen, the fireflies and the sunbeams still, as it does
the other [signs of life](life.md).

## How it is laid out

`internal/meadow` lays it out (`meadow.New` gives a `Plan`) on one to three hexagons,
from the seed, the meadow hexagons and the sides open to trails. The bog closes
any side it shares with the meadow. The plan stays the same when a player joins.
`internal/worldgen/meadow.go` makes it of blocks. What it shares with the bog is in
`internal/zoneplan`.

- **Sites** (`Plan.Sites`) are the flat, dry places for encounters. Each has an id, a
  role, a middle and a radius in blocks. A game gets them with
  `worldgen.Land.Meadow()`, which is nil in a land with no meadow.

  | Role | Radius | What it is |
  |---|---|---|
  | `arena` | 16 | One: the ancient stone circle, in the hexagon farthest from the ways in |
  | `conservatory` | 12 | One: the floor of the great glass dome. In a meadow of one hexagon it shares it with the arena |
  | `pocket` | 9 | Small encounters |
  | `roam` | 12 | One in each hexagon, for a creature that walks about |
  | `stream` | 7 | The bank of a stream |

- **Room between them.** In 60 seeds on six sets of hexagons, the edges of any two
  sites were at least 32 blocks apart and their middles at least 60. That is more
  than the 28 blocks of `clear_reach` ([Tooling](tooling.md)), so a keeper at one
  site does not hold back the return of the creatures at the next. A test holds 30.
- **Coming back.** A cleared site is full again after 60 to 90 seconds with nobody near, and
  the stone circle after 3 to 5 minutes ([Balance](balance.md#the-zones-pace-549)).
- **Trails** (`Plan.Walks`) are earth, 4 blocks wide. They join every site, and one goes
  to each side where a player may come in. They never step more than one block and
  have open air over them. None leads to the bog, which is for higher levels.
- **Streams** (`Plan.Streams`) wind from a pond to a pond. They are one block deep, so a
  keeper wades through; a trail crosses on stepping stones level with the ground.
- **Landmarks** (`Plan.Marks`): ruined towers and houses, the well, and the hillside
  entrance of the Flooded Root Cellar. Its door is shut: the dungeon is not part of
  this land.
- **The edge.** Over the last 34 blocks the meadow's height and surface pass into those
  of the land beside it, all inside its own hexagons: no block of a neighbour changes
  (`TestMeadowLeavesItsNeighbours`). Only the leaves of a tree at the edge of the land
  may reach into the empty fog behind it, as beside the bog.
- **Whose it is.** A meadow hexagon has the kind `worldgen.Meadow`: anyone may walk
  there, and nobody may build or dig. The Heart, a plot and the bog come before it.

`meadow_test.go` in `internal/worldgen` walks from every way in to every site, for
several seeds and places, beside the bog too. `meadow_test.go` in `internal/meadow`
does so for the three hexagons Tyson chose, with `[0, 0]` as open land: a trail comes
in from both sides of home.

## What it is built of

Nine block types, `world.Clover` to `world.GlassGold`, at the end of the list. No menu
offers them to a player. The ruins are of the Keep's pale and mossy stone, the domes'
ribs of its plaster. The glass gives a little light. They have no recipe in
[fine detail](detail.md): at every quality they are drawn as their tiles.

## How it is drawn

`cmd/emberkeep/meadow.go`, and the parts named `meadow` of the block shader in
`scene.go`.

- By night the ground is moonlit, so no part is black.
- By day golden sunbeams fall through the conservatory's domes, and pollen drifts over
  the clover. By night there are fireflies. They hold still with Reduced motion.
- No colour is near the oranges of a danger telegraph, `#FF8A24` and `#FF5A1F`.

## The home beside it

Home is to look tended, and the meadow wild, so that a child feels the step from one to
the other.

| What | Where it is |
|---|---|
| Lighter, short grass within 21 blocks of each hearth, fading out by 26: no long grass, no molehills; flowers stay | **In the game.** `cmd/emberkeep/tended.go`. It is only drawn: no block changes, and a saved world stays as it is |
| A flagstone plaza round the hearth, a paved path with lanterns, a timber fence and hedges | **Pictures only**, with `-meadow`: `internal/worldgen/homes.go`. A player's plot is theirs to build on, so the game adds nothing to it |
| The Home Hex itself, in the middle, with paths to the family's plots | Waits for #549 Phase 2 |

## What it costs

`-bench -bench-still`, 1280x720, high detail, 25 December 2026, on a Mac that other work
kept very busy. Each view was run at least twice.

| View | Mean frame, main | Mean frame, this change |
|---|---|---|
| The lawn at home (`-x 870 -z 1520 -face 905,1500 -hour 13`) | 8.5 to 8.9 ms | 8.6 to 9.4 ms |
| From home to the Keep (`-x 896 -z 1520 -face 896,1100 -hour 13`) | 12.5 and 13.9 ms | 12.3 and 14.7 ms |
| The Heart (`-x 962 -z 1050 -face 930,1010 -hour 23`) | 10.5 and 11.4 ms | 10.4 and 12.2 ms |
| The meadow, the first view above | | 4.2 and 4.3 ms |
| The conservatory, away from the Keep (`-x 1133 -z 1284 -face 1151,1302`) | | 4.2 and 4.3 ms |
| The conservatory, with the Keep behind it (`-x 1176 -z 1326 -face 1151,1302`) | | 15.9 to 16.4 ms |

The lawn at home was slower with this change in all four pairs of runs, by 0.1 to 0.9 ms
(0.4 on average): the tended grass has a small cost there.

The last one is slow because of the Keep: 5.4 million faces are in view, against 1.2
million from the other side of the same dome. It costs the same with Detail off.

## Before the zone gets its hexagons

Giving the zone its hexagons is a change of its own. It needs:

1. **#549 Phase 2.** `[0, 1]`, `[-1, 1]` and `[-1, 2]` are the Heart's. The
   generator never puts a meadow on the Heart. First the Heart must shrink to
   `[0, 0]`, which moves the roads that cross those hexagons, the Rim Road, and the
   Keep's land and all that stands on it.
2. **A new protocol version**, as the chunks then hold blocks an older game does not
   know ([server.md](server.md#update-it)).

**Saved worlds are ready for it.** A world says itself which zones it has and where, in
its save and to each game that joins, as it does for the bog
([Which worlds have it](bog.md#which-worlds-have-it)). `worldgen.Fresh` gives the meadow
to a world made after the zone has its hexagons. A world from before keeps its land and
has none.

## Numbers to tune

| What | Where | Now |
|---|---|---|
| Sizes of sites, how far from a hexagon's middle, width of trails and streams, hills, the edge | the constants at the top of `internal/meadow/meadow.go` | above |
| Share of flowers, tall grass, reeds and trees; how much of the glass is left; how mossy the ruins are | `plants`, `trees`, `dome` and `mossy` in `internal/worldgen/meadow.go` | 0.40, 0.16, 0.42, half; about half; half |
| Light of the glass (0 to 15) | `internal/world/block.go` | 5 |
| Pollen, fireflies and sunbeams: how many, how far, how bright | the constants in `cmd/emberkeep/meadow.go` | |
| Moonlight on the meadow, the tended green | the block shader in `scene.go` | |
| How far the tended grass reaches | the constants in `cmd/emberkeep/tended.go` | 21, 26 |
| Plaza, fence, path and lanterns of a dressed home | the constants in `internal/worldgen/homes.go` | 8.6, 21, 44, 8 |
| Tiles | `internal/atlas/meadow.go` | |
