# The Goblin Crags

The land of the leveling zone `goblin_crags` (#575, #549), for levels 4 to 6: banded
terracotta and slate cliffs with scrap heaps, a goblin camp behind a palisade, and a
dark quarry of glowing cyan crystal where the boss waits. This page is about the land:
where it is, how it is laid out, what it is built of and how it is drawn. The packs
that live here are under "Creatures and packs"; how a pack works is in
[Architecture](architecture.md#encounter-pockets-567-570-575-576-578).

**The game has no crags yet.** The zone's list of hexagons in `data/world/zones.json`
is empty. Its place is decided, `[-2, 1]`, `[-2, 0]` and `[-3, 1]`, but today those are
the Heart's, until #549 Phase 2 makes the Heart smaller. While the list is empty, the
generator makes the same land as before, block for block (`TestLandAsBeforeTheBog`).
The crags are made only for a picture or a measurement, with `-crags`.

## Look at it

    go run ./cmd/emberkeep -crags cmd/emberkeep/testdata/crags -screenshot crags.png -x 1392 -z 858 -face 1454,852 -pitch 2 -hour 12

`-crags DIR` makes the land with the crags on the hexagons `goblin_crags` has in
`world/zones.json` in that folder. `cmd/emberkeep/testdata/crags` has three made-up
ones that all touch: `[4, -2]`, `[4, -3]` and `[5, -3]`. The first is beside the
[Bubbling Bog](bog.md)'s `[4, -1]`, so the picture has both. The second is the last
player's place, so `-players` must be under 18. It works only with `-screenshot` or
`-bench`, and not with `-join`: such a world is made in memory and never saved. Add
`-meadow` with the same folder for the Mossy Meadowlands beside the crags, on `[5, -4]`.
The hexagons must form one group along shared sides, and none may be the Heart's, a
player's, the bog's or the meadow's (`worldgen.CheckCrags`). Other places
to stand in seed 1:

| View | `-x -z -face` |
|---|---|
| Foothills | `1392 858 1454,852`, with `-pitch 2` |
| Timbercamp, inside the palisade | `1410 735 1432,745` |
| Quarry, from the cliffs above it | `1520 850 1606,822`, with `-pitch 5` |
| Arena | `1607 834 1580,812`, with `-pitch 8` |
| The edge, from the land beside it | `1330 920 1376,912`, with `-pitch 4` |
| The whole zone, from a tree top | `1300 860 1426,850`, with `-pitch -4` |

`-life-at SECONDS` holds the flames, the smoke and the glints still, as it does the
other [signs of life](life.md).

## How it is laid out

`internal/crags` lays it out (`crags.New` gives a `Plan`), from the seed and the
hexagons alone, so it is the same for every player and stays the same when one joins.
`internal/worldgen/crags.go` makes it of blocks.

- **The order of the zone's hexagons names its parts**: first the Scrap-Crag
  Foothills, then the Goblin Timbercamp, last the Crystal Quarry.
- **Sites** (`Plan.Sites`) are the flat, dry grounds for encounters, open to the sky.
  Each has an id, a role, a middle and a radius in blocks. A game gets them with
  `worldgen.Land.Crags()`, which is nil in a land with no crags. Sites lie at
  different heights: ask the land for the ground at each (`Land.Ground`), not `Base`.

  | Role | Radius | How many, in three hexagons | For |
  |---|---|---|---|
  | `arena` | 18 | One, in the quarry | The boss, 4.3 blocks wide and 4.1 tall |
  | `roam` | 12 | Three, one in each part | The Crag Troll, 3.3 blocks wide |
  | `pocket` | 9 | Ten | Packs of goblins |

  The gap between the edges of any two is more than the encounters' `clear_reach`
  (28), so a site can clear while someone stands in the next one. Some gaps are under
  `wake_reach` (40): a keeper between two can wake both. The nearest two are 37.5
  blocks apart on the zone's own hexagons.
- **Paths** (`Plan.Walks`) join every site, with some loops, and one goes to each side
  where open land lies: the Heart, a player's place, or the meadow. None goes to the
  bog, which is for higher levels. They are 5 blocks wide, never step more than one
  block, and nothing stands on them or over them.
- **Heights** count from `Plan.Base`. A site's floor is at the base, or 3 or 4 blocks
  over it. Between the paths and the sites the cliffs rise in ledges of 5 blocks.
- **The edge.** Over the last 34 blocks the crags' height and surface pass into those
  of the land beside them. All of it is inside the crags' own hexagons: no block of a
  neighbour changes (`TestCragsLeaveTheirNeighbours`), but for leaves that reach into
  fogged land from the fogged land that is made behind the crags.
- **Whose it is.** A hexagon of the crags has the kind `worldgen.Crags`: anyone may
  walk there, and nobody may build or dig. The Heart, a plot, the bog and the meadow
  come before it (`TestNoCragsYet`).

`crags_test.go` in `internal/worldgen` walks from every way in to every site, three
blocks wide, for several seeds and places. `crags_test.go` in `internal/crags` checks
the plan on the zone's own three hexagons too, where no world can be made yet.

## Creatures and packs

Each site has creatures that come back. The numbers are the entry `goblin_crags` of
`data/world/encounters.json` ([Tooling](tooling.md#worldencountersjson)), and
`encounterSites` in `internal/server/pockets.go` takes the sites from `Land.Crags()`.
With no hexagons there are no sites, so no goblin is in the game
(`TestAWorldWithNoCragsHasNoGoblins`). Every number is a first value for Design.

| Site | Creatures | Level |
|---|---|---|
| `pocket` | 5 to 10 goblins: 3 to 7 Goblin Scavengers, one more by night (never over 7) | 4 |
| | 1 or 2 Goblin Sappers | 5 |
| | exactly 1 Goblin Shaman | 5 |
| `roam` | 1 Crag Troll, who walks from place to place in his round | 5 or 6 |
| `arena` | 1 Crystal Troll Boss, in the quarry | 6 |

- **Coming back.** A cleared site is full again after 60 to 90 seconds, and the boss after 3 to 5 minutes, counted only while
  every keeper is more than 28 blocks from its edge. A keeper in the next site does not
  hold it up. Sunrise fills every site that was fought in, once nobody is that near.
- **A party.** Two keepers at a site as the fight starts make its creatures 1.5 times as
  healthy, three 2 times and four or more 2.5 times.
- **By night** they walk at 0.9 of their speed.
- **Specials.** A creature never opens with its special, never makes two in a row, waits
  for the special's own cooldown, and makes it only with its target in reach
  (`TestTheCragsPacksKeepTheRuleForSpecials`).

In `internal/server`, `crags_whole_test.go` checks packs, respawn, sunrise and specials
on the preview land. It also checks distances between sites on the zone's own three
hexagons. In `pockets_test.go`, `TestPocketHealthGrowsWithTheKeepersThere` and
`TestNightIsGentle` check the shared party and night rules with bog creatures.

## What it is built of

Seventeen block types, `world.CragEarth` to `world.StakeTip`, at the end of the list.
No menu offers them to a player. The palisades and towers are also of the game's own
logs, planks and lanterns.

- The crystal, its veins and shards and the campfires' embers light the land round
  them as other lamps do (`mesh.BuildLit`).
- They have no recipe in [fine detail](detail.md): at every quality they are drawn as
  their tiles.

## How it is drawn

`cmd/emberkeep/crags.go`, and the parts named `crags` of the block shader in `scene.go`.

- Inside the crags the light of glowing blocks is pale gold and not a hearth's orange,
  and cyan in the quarry. No tile and no flame is near the oranges of a danger
  telegraph, `#FF8A24` and `#FF5A1F` (`TestCragsAreNoTelegraph`).
- At night a cool dusk is added, so no part is black.
- The campfires have pale gold flames and smoke, and glints rise from the crystals.
  They hold still with Reduced motion.
- The world's picture on the Map shows the terracotta, the slate and the crystal.

## What it costs

`-bench 10 -bench-still -hour 23`, 1280x720, high detail, 2026-12-25, two runs back to
back on a Mac that other work kept very busy (a load near 90 on 16 cores). The mean is
10 seconds over the frames drawn:

| View | Mean frame |
|---|---|
| The arena above, with the Keep behind it | 11.0 and 11.7 ms |
| The foothills above | 4.2 and 4.4 ms |
| The Heart (`-x 962 -z 1050 -face 930,1010`) | 11.2 and 12.2 ms |

What the shader's new parts cost outside the crags has not been measured alone.

## Before the zone gets its hexagons

Filling the list is a change of its own. It needs:

1. **A smaller Heart** (#549 Phase 2), so that the three hexagons are free, and pictures
   and the tests of `internal/worldgen` made again on them.
2. **A new protocol version.** The chunks a server sends then hold blocks an older game
   does not know ([server.md](server.md#update-it)).
3. **The meadow's own way in.** The crags bring a path to their side of the meadow. The
   meadow's plan has none that leads to the crags.

**Saved worlds are ready for it.** A world says itself which zones it has and where, in
its save and to each game that joins, as it does for the bog
([Which worlds have it](bog.md#which-worlds-have-it)). `worldgen.Fresh` gives the crags
to a world made after the zone has its hexagons. A world from before keeps its land and
has none (`TestAWorldKeepsItsCrags`, `TestAWorldWithNoCragsHasNoGoblins`).

## Numbers to tune

| What | Where | Now |
|---|---|---|
| Packs: who, how many, levels, XP, when they come back | `data/world/encounters.json` | "Creatures and packs" |
| Sizes of sites, width of the paths, the edge, height of a ledge | the constants at the top of `internal/crags/crags.go` | above |
| Cliffs of each part: how tall, how much of the land | `cliffs` in the same file | 21, 13 and 27 blocks |
| Radius of the camp and of its palisade | `CampRadius`, `PalisadeRadius` | 30; 26 |
| Light of the crystal, its shards and veins, the embers (0 to 15) | `internal/world/block.go` | 9, 5, 4; 9 |
| Flames, smoke and glints: how many, how far, their colours | the constants in `cmd/emberkeep/crags.go` | |
| Gold and cyan of the light, dusk | the block shader in `scene.go` | |
| Tiles | `internal/atlas/crags.go` | |
| Colour and picture on the Map | `data/world/zones.json` | `#6c8fb8`, `goblin_banner` |
