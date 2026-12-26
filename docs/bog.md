# The Bubbling Bog

The land of the leveling zone `bubbling_bog` (#567, #549): dark peat islands
between glowing lime pools, joined by weathered boardwalks with lanterns, under
gnarled cypresses hung with moss. This page is about the land: where it is, how it
is laid out, what it is built of and how it is drawn. Creatures, encounters and
effects have their own pages.

**It is in new worlds only.** A world made now has the bog on `[3, 1]`,
`[4, 0]` and `[4, -1]` (`homeZones` in `internal/worldgen/home.go`), east of
the Home Hex. [The world hex map](world_hex_map.md) decides
where each zone lies. A world made before the bog was in the game has none, and
never gets one: start a new world to see it. See
[Which worlds have it](#which-worlds-have-it).

## Look at it

    go run ./cmd/emberkeep -bog cmd/emberkeep/testdata/bog -screenshot bog.png -x 1097 -z 1410 -face 1128,1390 -pitch -5 -hour 23

In a new world of your own (seed 1) the game's own bog is there without a flag, for
example from `-x 1338.6 -z 1268.6 -y 192 -face 1293,1278`, the arena with its Barf Hound. To look at one elsewhere,
`-bog DIR` makes the land with the bog on the hexagons `bubbling_bog` has in
`world/zones.json` in that folder. `cmd/emberkeep/testdata/bog` has two made-up ones,
`[1, 3]` and `[2, 2]`. It works only with `-screenshot` or `-bench`, and not with
`-join`: such a world is made in memory and never saved. The hexagons
must form one connected group along shared sides and exclude the Heart and
the plots already placed with `-players`. Other places to stand in
seed 1:

| View | `-x -z -face` |
|---|---|
| Boardwalk | `1097 1410 1128,1390` |
| Pool | `1046 1414 1050,1385` |
| Cypress | `1046 1414 1060,1400`, with `-pitch 8` |
| Arena | `1015 1440 1031,1428` |
| The edge, from the land beside it | `958 1412 975,1435` |

`-life-at SECONDS` holds the bubbles and the mist still, as it does the other
[signs of life](life.md).

## How it is laid out

`internal/bog` lays it out (`bog.New` gives a `Plan`), from the seed and the
hexagons alone, so it is the same for every player and stays the same when one joins.
`internal/worldgen/bog.go` makes it of blocks.

- **Sites** (`Plan.Sites`) are the flat, dry islands for encounters. Each has an id,
  a role, a middle and a radius in blocks. A game gets them with
  `worldgen.Land.Bog()`, which is nil in a land with no bog.

  | Role | Radius | How many |
  |---|---|---|
  | `arena` | 16 | One: in the hexagon farthest from the ways in. A ring of old pillars and arches with six lanterns stands round it, open where a boardwalk comes in |
  | `pocket` | 9 | Two in the arena's hexagon, four in each other one |
  | `roam` | 12 | One in each hexagon |

  At least 16 blocks lie between the edges of any two.
  The game's own bog has 14: the arena, ten pockets and three roams.
- **How many are awake.** A keeper alone never has more creatures near than
  `most_awake` (60) lets out, wherever they stand
  (`TestAKeeperAloneNeverMeetsTheMostAwake`). All ten pockets full are up to 124
  creatures: with keepers spread over the whole bog, a site that would go over 60 stays
  asleep until others sleep, and the one nearest to a keeper comes out first.
- **Coming back.** A cleared pocket or roam is full again after 60 to 90 seconds with nobody
  near, and the arena after 3 to 5 minutes ([Balance](balance.md#the-zones-pace-549)).
- **Boardwalks** (`Plan.Walks`) join every site, with some loops, and one goes
  to each side where open land lies. They are 4 blocks wide and
  have 7 blocks of air over them. Off them a keeper can wade: a pool is one
  block deep and does no harm.
- **Heights** count from `Plan.Base`, the top of the pools' beds: mud 1, islands 2,
  the walks' top 3.
- **The edge.** Over the last 34 blocks the bog's height and surface pass into those
  of the land beside it. All of it is inside the bog's own hexagons: no block of a
  neighbour changes (`TestBogLeavesItsNeighbours`), but for leaves that reach into
  fogged land from the fogged land that is made behind the bog.
- **The ways in** each go in an even slope, no step over one block, from the land at
  the border to the bog's height, or to the first site if that comes sooner (#611).
  Over a pond they begin level with the water. The ground is eased to the boards for
  11 blocks to each side (`TestTheBogsWaysInAreWalked`). In a Home world, 2 of the
  2,000 ways in from `[2, 2]` and `[4, -2]` that were tried need one jump of two
  blocks: the land there falls about as far as the way is long. The neighbour's own
  hillside, outside the bog, can be steeper. Of the boardwalks between the sites,
  about 1 in 250 has a step of more than one block near the border.
- **What is locked.** Design has settled the layout (#567): the height, the sites, the
  boardwalks and where the ways come in. `TestTheBogIsLockedButForItsWaysIn` holds all
  that, and each column farther than 11 blocks from a way in.
- **More ways in.** A Home world (`docs/world_hex_map.md`) has more open land beside
  the bog. `bog.New` takes those hexagons apart from the first (`more`): their
  boardwalks come last, and change neither the height, the sites, nor the other
  boardwalks.
- **Whose it is.** A bog hexagon has the kind `worldgen.Bog`: anyone may walk there,
  and nobody may build or dig. The Heart and a plot come before it. So the game's own
  bog may only have hexagons that can never be a plot
  (`TestOnlyAFreshLandHasTheGamesBog`). In ring 4
  those are `[1, 3]`, `[2, 2]`, `[3, 1]`, `[4, 0]`, `[4, -1]` and `[4, -2]`.

`bog_test.go` in `internal/worldgen` walks from every way in to every site, for
several seeds and places.

**Its waystone** stands at the edge of a path, away from every site ([Waystones](world_hex_map.md#waystones)).

**A Heroic Challenge banner** for the Swamp Bear, at one of its three sites stands beside a path ([Banners](world_hex_map.md#heroic-challenge-banners)).

## What it is built of

Fourteen block types, `world.Peat` to `world.LilyPad`, at the end of the list. The
Build Library's Bog tab offers the whole blocks (#637), not the plants and other small
shapes. The ruins are of the Keep's mossy stone and swamp-slate.

- **`BogPool`** is a block of its own and not tinted water, so no water elsewhere
  changes and the water's flow never moves it. It is opaque and not solid.
- The pools, the lanterns and the glowing mushrooms light the land round them as other
  lamps do (`mesh.BuildLit`).
- They have no recipe in [fine detail](detail.md): at every quality they are drawn as
  their tiles.

## How it is drawn

`cmd/emberkeep/bog.go`, and the parts named `bog` of the block shader in `scene.go`.

- Inside the bog the light of glowing blocks is lime and not a hearth's orange. The 12
  nearest lanterns add a pale gold light of their own. Neither is near the oranges
  of a danger telegraph, `#FF8A24` and `#FF5A1F` (`TestBogLanternIsNoTelegraph`).
- At night a green dusk is added, so no part is black.
- Mist lies up to 14 blocks over the pools and thickens with distance.
- Bubbles swell, climb and burst over the pools. They and the drifts of mist hold still
  with Reduced motion.

## What it costs

`-bench 10 -bench-still -hour 23`, 1280x720, high detail, 2026-12-25, two runs back to
back on a Mac that other work kept busy:

| View | Mean frame |
|---|---|
| The boardwalk above | 5.9 and 6.8 ms |
| The Heart (`-x 962 -z 1050 -face 930,1010`) | 9.3 and 9.4 ms |
| The same view of the Heart in the game before the bog | 9.1 and 9.4 ms |

What the shader's new parts cost outside the bog is within what two runs differ by.

## Which worlds have it

A world says itself which zones have land in it, and on which hexagons. Nothing else
may be asked: `homeZones` says only where a world made now gets the bog.

| Where | What |
|---|---|
| `worldgen.Fresh` | The land of a world made now, in the Home layout, with all five zones. Only what makes a new world calls it |
| `worldgen.New` | A land with none of them |
| `Land.Zones`, `Land.WithZones` | The zones a land has, and a land with those. `WithZones` says no to a zone or a place that no world can have |
| The save, from form 22 | The record of `Land.Zones` (`zones.AppendPlacings`): each zone's id and hexagons. An older form has none, so its world has no bog |
| `Welcome.Zones`, from protocol 33 | The same record. The game makes its land from it: the ground, the fog, the light, the bubbles and the Map |

So:

- **An older world keeps its land,** block for block, also when it grows for more
  players (`TestAWorldFromBeforeTheBogHasNone`). The Map does not show the bog there.
- **The bog can move.** Change its hexagons in `homeZones`. A world that has
  the bog keeps it where it was made (`TestAWorldKeepsItsBogWhereItWasMade`).
- **How the bog is laid out may not change for a world that has one.** Only the
  hexagons are saved. The sites, and the way the ground is laid, are worked out again
  from the seed and the hexagons (`bog.New`), and the blocks are in the save. After a
  change to `bog.New` the creatures' islands would not be where the blocks have them. Such a change
  needs a number for the layout in the record.

## Numbers to tune

| What | Where | Now |
|---|---|---|
| Sizes of sites, how far apart, width of the walks, the edge | the constants at the top of `internal/bog/bog.go` | above |
| Share of columns in a 9-block grid with a cypress, a great mushroom | `growBog` | 0.42, 0.20 |
| Blocks between lanterns; lanterns round the arena | `lampGap`, `arenaLamps` | 13; 6 |
| Light of a pool, a cap, small caps, a lantern (0 to 15) | `internal/world/block.go` | 9, 8, 5, 2 |
| Bubbles and mist: how many, how far, how high, how thick | the constants in `cmd/emberkeep/bog.go` | |
| Lime of the light, lanterns' gold, dusk, mist | the block shader in `scene.go` | |
| Tiles | `internal/atlas/bog.go` | |
