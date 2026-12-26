# Dragon's Mountain Keep

The land of the leveling zone `dragons_mountain_keep` (#578, #549), for levels 9 and
10: dark basalt cliffs that climb to the north, amber-gold ember vents, a stone
bridge carved as two dragons, a walled courtyard, and the shut summit gate. This page
is about the land: where it is, how it is laid out, what it is built of and how it is
drawn. The packs that live here are under "Creatures and packs"; how a pack works is in
[Architecture](architecture.md#encounter-pockets-567-570-575-576-578), with the creatures'
attacks. It is not the Heart's
[Keep](keep.md).

**Every new world has the mountain**, on `[0, -5]`, the farthest north of the Home Hex
([The world hex map](world_hex_map.md)). A world from before #549 Phase 2 has none: its land is the
same, block for block (`TestLandAsBeforeTheBog`). For a picture on land of the Old layout, there is
`-mountain`.

## Look at it

    go run ./cmd/emberkeep -mountain cmd/emberkeep/testdata/mountain -screenshot mountain.png -x 896 -z 170 -face 896,131 -pitch 10 -hour 12

`-mountain DIR` makes the land with the mountain on the hexagon
`dragons_mountain_keep` has in `world/zones.json` in that folder.
`cmd/emberkeep/testdata/mountain` has the same one, `[0, -5]`. It works only
with `-screenshot` or `-bench`, and not with `-join`: such a world is made in memory and
never saved. Other places to stand:

| View | Flags |
|---|---|
| From the plot to the south | `-players 18 -x 896 -z 290 -y 245 -face 896,131 -pitch -4` |
| The approach | `-players 18 -x 896 -z 214 -face 896,131 -pitch 11` |
| The bridge from its side | `-x 925 -z 172 -y 214 -face 890,166 -pitch -12` |
| The courtyard | `-x 900 -z 132 -face 893,100 -pitch 8` |
| The vents | `-x 940 -z 132 -face 958,136 -pitch -8` |
| The gargoyles' terrace | `-x 926 -z 84 -face 945,86 -pitch 2` |
| The summit gate | `-x 896 -z 84 -face 896,66 -pitch 22` |

`-players 18` places the plot at `[0, -4]`, so that a keeper can stand on it.
`-life-at SECONDS` holds the embers, the smoke and the flames still, as it does the
other [signs of life](life.md).

## How it is laid out

`internal/mountain` lays it out (`mountain.New` gives a `Plan`), from the seed and the
hexagon alone, so it is the same for every player and stays the same when one joins.
`internal/worldgen/mountain.go` makes its ground of blocks, and `mountain_keep.go`
what is built and carved on it.

The hexagon is 153 blocks across. The way in is always from the south. It leads over the
bridge, through the keep's gate and the courtyard, and up the stairs to the summit gate.

- **Sites** (`Plan.Sites`) are flat, dry and open to the sky. Each has an id, a role, a
  middle and a radius in blocks. A game gets them with `worldgen.Land.Mountain()`, which
  is nil in a land with no mountain. East and south of the hexagon's middle:

  | Id | Role | Radius | East, south | Where |
  |---|---|---|---|---|
  | `mountain_bridge_1` | `bridge` | 9 | 0, 36 | The middle of the bridge, over the chasm |
  | `mountain_vent_1` | `vent` | 9 | 56, 4 | The vents east of the courtyard |
  | `mountain_vent_2` | `vent` | 9 | -56, 4 | The vents west of the courtyard |
  | `mountain_vent_3` | `vent` | 5 | -53.6, -36 | A shelf on the way up from the western vents, 8 over them |
  | `mountain_vent_4` | `vent` | 5 | -30.5, -64.4 | The summit's western shoulder |
  | `mountain_pocket_1` | `pocket` | 6.5 | 43.5, 48.5 | The chasm's floor, east of the bridge |
  | `mountain_pocket_2` | `pocket` | 6.5 | -43.5, 48.5 | The chasm's floor, west of the bridge |
  | `mountain_court_1` | `court` | 14 | 0, -17 | The courtyard |
  | `mountain_wall_1` | `wall` | 9 | 43, -45 | The gargoyles' terrace, under the peaks |

  At least 26.1 blocks lie between the edges of any two, over the zone's `clear_reach` of 24.
  No more sites fit: south of the courtyard there is room for one on each side of the bridge,
  and between the western vents and the summit gate for two.
- **Ways** (`Plan.Walks`) join every site. They never step more than one block and have
  7 blocks of air over them. A neighbour's pond can cover the first steps at the border.
  From the courtyard a gate on each side leads to the vents. The terrace is reached
  from the summit and from the eastern vents. Two small ways lead to the two western shelves,
  and the ramps of the chasm lead down to its two packs.
- **Nobody gets stuck.** The chasm's floor is dry ash, and a ramp at each end climbs to
  the vents. Every hollow in the rock is lifted until a keeper can jump out of it
  (`wayOut`). After carving, `backWings` checks the ground again beside the summit,
  stairs and battlement. `TestNobodyIsStuckOnTheMountain` finds every place a keeper can
  get to, and a way back from each. No ember does harm.
- **Every CPU makes the same plan.** `snap` rounds its middle, heights and props, because the last
  bit of a sum is not the same on arm64 and amd64 (`TestMountainIsTheSameOnEveryCPU`).
  `TestMountainOnEveryMachine` holds the ground of 40 seeds to one digest.
- **Heights** follow the land at the way in: the landing is 6 over it, the chasm's floor
  up to 16 under the landing, the courtyard 12 over it, the vents 4 under the
  courtyard, the summit 12 over it, and the highest peak about 58 over the summit.
- **The edge.** The rock comes down to the land beside it over the last 12 blocks. No block
  of a neighbour changes (`TestMountainLeavesItsNeighbours`, with the plot placed and not),
  but for leaves that reach into fogged land.
- **Behind it** only about 55 blocks of fogged land lie before the edge of the world. The
  peaks and the summit gate hide that edge from a keeper before the gate
  (`TestMountainIsMade`).
- **Whose it is.** Its hexagon has the kind `worldgen.Mountain`: anyone may walk there, and
  nobody may build or dig. The Heart, a plot and the zones before it come first.

**The summit gate** is a landmark. Its doors are shut and nothing opens them.

**Its waystone** stands at the edge of a path, away from every site ([Waystones](world_hex_map.md#waystones)). The Summit's waits for #579.

**A Heroic Challenge banner** for the Ashen Dread Knight stands beside a path ([Banners](world_hex_map.md#heroic-challenge-banners)).

## Creatures and packs

Each site has creatures that come back. The numbers are the entry `dragons_mountain_keep`
of `data/world/encounters.json` ([Tooling](tooling.md#worldencountersjson)), and
`mountainSites` in `internal/server/pockets.go` gives the server the sites. Every number is
a first value for Design. A world with no mountain has none of these creatures.

| Site | Creatures | Level |
|---|---|---|
| `bridge` | A guard, by how many keepers come: 2 to 4 Skeleton Warriors (one more by night, never over 4), 1 or 2 Skeleton Mages, 1 Keep Phantom | 9 |
| `pocket` | A pack: 3 or 4 Skeleton Warriors (never over 4 by night), 1 or 2 Skeleton Mages | 9 |
| `vent` | 4 to 7 Cinder-Scale Hatchlings (one more by night, never over 7) | 9 |
| `court` | 1 Ashen Dread-Knight, in the middle | 10 |
| `wall` | 1 Obsidian Gargoyle, in the middle | 10 |

- **The guard.** The warriors walk up to a keeper and the mages stop 4.5 blocks from one, so
  the warriors stand in front (`TestTheWarriorsStandInFrontOfTheMages`). That comes from how
  near each kind goes. No warrior guards a mage on purpose.
- **The guard goes by the party** (`by_party`). It is counted as it comes out, and nothing of it is rolled:

  | Keepers | By day | By night |
  |---|---|---|
  | 1 | 2 warriors, 1 mage, 1 phantom: 4 | 5 |
  | 2 | 3 warriors, 1 mage, 1 phantom: 5 | 6 |
  | 3 | 3 warriors, 2 mages, 1 phantom: 6 | 7 |
  | 4 or more | 4 warriors, 2 mages, 1 phantom: 7 | 7 |

  A keeper counts who is on the land and within 50 blocks of the site's edge at that moment: the 36 it wakes at, and 14
  more for friends a little behind. A guard that is out never grows or shrinks. A friend who comes later only makes it
  healthier, also in the fight (`party_health`), and it keeps the share of its health it has left.
  A guard that went to sleep with none of it beaten is counted
  again for those who come next, and for the hour. The packs in the chasm and the vents do not go by the party.
- **The phantom's chill.** A Chill Pulse that takes health from a keeper leaves them 75% of their walk for 1.5 seconds
  (`Slow` and `SlowFor` of `creature.ChillPulse`). It never adds up: a new hit only starts the time again. It is no root:
  a dodge roll and swimming are as fast as ever, and an attack's or a raised shield's own slower walk is not made slower by it.
  A hit that a ward takes whole does not slow. The keeper sees icy smoke round their feet and reads "Slow 2" by their
  health; friends see the smoke too.
- **The ambush.** The gargoyle waits still on the terrace, on the ground, until a keeper is
  within 7 blocks of it (`notice`) or hurts it. It opens with its rake, never with its leap.
  When it has nobody left to fight and is whole, it waits again.
- **Smaller reaches.** The sites are nearer together than in the other zones. A site wakes
  for a keeper 36 blocks from its edge, and comes out and comes back only with every keeper
  more than 24 away. Its packs run home when they are 24 blocks from their places (27 elsewhere), and
  the courtyard's go 18 blocks past its edge.
- **Coming back.** A cleared site is full again after 60 to 90 seconds, and the courtyard after 3 to 5 minutes, also while a keeper
  fights at the next one. Sunrise fills every site that was fought in.
- **On the bridge** no creature leaves the deck: they go a block up or two down at a step,
  and the parapets are 3 high.

In `internal/server`, `mountain_whole_test.go` checks all of it on the land of three seeds:
who is there, coming back, sunrise, the ambush, and that no creature is ever in a block, in the
air or past its leash while it fights on its own site.

## What it is built of

Fourteen block types, `world.Basalt` to `world.AshTuft`, at the end of the list. The Build
Library's Keep tab offers them under "Dragon's mountain" (#637), but for the ash tufts.

- The cliffs are columns of `Basalt`, each 3 or 4 blocks wide with a top of its own, and
  `EmberCrack` seams run through the rock that shows.
- The dragons are of `DragonScale`, paler than all round them, with `DragonHorn` and
  `DragonEye`. Their bodies are the bridge's parapets, 3 blocks high, so nobody jumps
  over by accident. The keep's gate is a third dragon's open jaws.
- They have no recipe in [fine detail](detail.md): at every quality they are drawn as their
  tiles.

## How it is drawn

`cmd/emberkeep/mountain.go`, and the parts named `mountain` of the block shader in
`scene.go`.

- The light of its glowing blocks is amber-gold. So are its embers and flames. All are
  yellower than the oranges of a danger telegraph, `#FF8A24` and `#FF5A1F`
  (`TestMountainEmbersAreNoTelegraph`).
- At night a cold blue dusk is added, so no part is black.
- Each vent smokes and gives off embers. The great vent on the highest peak smokes high
  enough to be seen from the plots.
- The smoke, the embers and the flames hold still with Reduced motion.

## What it costs

The renderer draws up to seven embers per vent for the nearest 16 vents within
150 blocks. The crater can show smoke out to 420 blocks. Each of the ten fire
bowls within 150 blocks adds one glow and five flame billboards.

Mean frame at night with `-bench 10 -bench-still`, two runs, on a Mac that was busy
with other work: 2.9 and 3.2 ms before the bridge, 2.3 ms in the courtyard and 4.9 ms at a
vent. A look over the Goblin Crags took 3.3 and 3.5 ms. The Heart, with no mountain, took
the same time as before the change (9.0 and 9.5 ms against 9.3 and 9.5 ms).

## Which worlds have it

Every new world, on the hexagons of `homeZones` (`internal/worldgen/home.go`). A world says itself which
zones it has and where, in its save and to each game that joins
([The Bubbling Bog](bog.md#which-worlds-have-it)). A world from before #549 Phase 2 keeps its land and never gets it.

## Numbers to tune

- `internal/mountain/mountain.go`: the first `const` block (sites, bridge, courtyard and
  heights), and `peaks`.
- `data/world/encounters.json`: who is at each site, how many, their levels and XP, the
  gargoyle's `notice`, the reaches, and when they come back.
- `cmd/emberkeep/mountain.go`: how many embers, how high they and the smoke rise, their
  colours, and how far off they are drawn.
- `scene.go`: `lamps` for the light of the vents, and the colour of the dusk.
