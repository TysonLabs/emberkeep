# The Whispering Amberwood

The land of the leveling zone `whispering_amberwood` (#576, #549), for levels 7 to 9: a
cozy and slightly spooky autumn forest. Towering golden trees stand over fallen leaves,
lantern mushrooms hang from their crowns, stone bridges arch over misty hollows, and a
light burns in each mossy shrine. This page is about the land and how it is drawn.
Its creatures' attacks are in [Architecture](architecture.md).

**Every new world has the wood**, on `[1, -3]`, `[2, -3]` and `[1, -4]`, north of the Home Hex
([The world hex map](world_hex_map.md)). A world from before #549 Phase 2 has none: its land is the same,
block for block (`TestLandAsBeforeTheBog`, `TestNoAmberwoodYet`). For a picture elsewhere, `-amberwood` puts it on
land of the Old layout.

## Look at it

    go run ./cmd/emberkeep -bog cmd/emberkeep/testdata/amberwood -amberwood cmd/emberkeep/testdata/amberwood -screenshot wood.png -x 1336 -z 1282 -y 196 -face 1310,1240 -pitch 6 -hour 13

`-amberwood DIR` makes the land with the wood on the hexagons `whispering_amberwood`
has in `world/zones.json` in that folder. `cmd/emberkeep/testdata/amberwood` has three
made-up ones, `[3, 1]`, `[4, 0]` and `[4, -1]`. The game's own
[Bubbling Bog](bog.md) lies there, so the same file has the bog far away, on `[-5, 0]`:
give `-bog` the same folder. The flag works only with `-screenshot`
or `-bench`, and not with `-join`: such a world is made in memory and never saved. The
hexagons must form one group along shared sides, and none may be the Heart's, a
player's or another zone's.

Other places to stand in seed 1:

| View | Flags |
|---|---|
| Bridge, from the hollow | `-x 1307 -z 1260 -y 190 -face 1313,1271 -pitch 6` |
| Great shrine | `-x 1293 -z 1264 -y 194 -face 1293,1278 -pitch 4` |
| The owlbear's arena | `-x 1450 -z 1203 -y 194 -face 1473,1203` |
| The edge | `-x 1200 -z 1254 -face 1240,1254 -pitch 4` |
| Telegraphs on its ground | `-x 1473 -z 1203 -face 1473,1190 -pitch -25 -third -fight -casters 1` |

`-life-at SECONDS` holds the leaves, the mist and the glows still, as it does the other
[signs of life](life.md).

## How it is laid out

`internal/amberwood` lays it out (`amberwood.New` gives a `Plan`) on one to three
hexagons, from the seed and the hexagons alone, so it is the same for every player and
stays the same when one joins. `internal/worldgen/amberwood.go` makes it of blocks. What
it shares with the other zones is in `internal/zoneplan`.

- **Sites** (`Plan.Sites`) are the flat, dry glades for encounters, open to the sky. Each
  has an id, `amberwood_<role>_<n>`, a role, a middle and a radius in blocks. A game
  gets them with `worldgen.Land.Amberwood()`, which is nil in a land with no wood.

  | Role | Radius | 1 hexagon | 2 | 3 | What it is |
  |---|---|---|---|---|---|
  | `arena` | 18 | 1 | 1 | 1 | The owlbear's: old stones laid in a ring, in the hexagon farthest from the ways in |
  | `roam` | 12 | 1 | 2 | 3 | Where a treant walks about |
  | `pocket` | 9 | 2 | 6 | 10 | Myconids with scarecrows or wisps |

- **Room between them.** The edges of any two sites are at least 41 blocks apart, in 12
  seeds on six sets of hexagons. A test holds more than the 28 blocks of `clear_reach`
  ([Tooling](tooling.md)), so a keeper at one site does not hold back the return of the
  creatures at the next.
- **Shrines** (`Plan.Shrines`): first the great ones, one in the middle of each hexagon
  where its paths meet, then a small one beside one pocket of each hexagon. `Site` is
  that pocket's id: it is a wisp's home, though wisps may be in every pocket.
- **Paths** (`Plan.Walks`) are earth, 5 blocks wide. They join every site, and one goes
  to each side where a player may come in: from the Heart, a player's hexagon, the bog
  or the crags. None leads to the meadow, which is for beginners. They never step more
  than one block, over the bridges too, and have open air over them
  (`TestAmberwoodSteps`, 40 seeds). A way in that has no room to climb a mountainside so
  is moved along its side of the hexagon, or to another site. Where the land beside the
  wood itself steps two blocks, one column of the five may too.
- **The same on every machine.** Positions are rounded to a small fraction of a block, as
  arm64 and amd64 round differently. `TestAmberwoodOnEveryMachine` holds one digest for
  both: after a change to the layout run it with `GOARCH=arm64` and with `GOARCH=amd64`.
- **Hollows** (`Plan.Hollows`) curl round the middle of each hexagon, 4 blocks deep, with
  a brook one block deep and mist. Paths cross them on arched bridges. A keeper who
  drops in walks out over the banks.
- **Trees** (`Plan.Trees`) keep their crowns 15 blocks or more over the ground, and the
  mushrooms (`Plan.Lamps`) hang 9 or more over it, so a keeper sees and fights below.
- **The edge.** Over the last 34 blocks the wood's height and surface pass into those of
  the land beside it, all inside its own hexagons: no block of a neighbour changes
  (`TestAmberwoodLeavesItsNeighbours`).
- **Whose it is.** A hexagon of it has the kind `worldgen.Amberwood`: anyone may walk
  there, and nobody may build or dig. The Heart, a plot and the other zones come first.

`amberwood_test.go` in `internal/worldgen` walks from every way in to every site.
`amberwood_test.go` in `internal/amberwood` does so for the target hexagons
`[1, -3]`, `[2, -3]` and `[1, -4]`, with no world.

**Its waystone** stands at the edge of a path, away from every site ([Waystones](world_hex_map.md#waystones)).

**A Heroic Challenge banner** for the Elder Owlbear, and one for the Amber Treant at one of its three sites stands beside a path ([Banners](world_hex_map.md#heroic-challenge-banners)).

## Who lives there

`data/world/encounters.json` says who comes out at each site, and `amberwoodSites`
(`internal/server/pockets.go`) gives the server the sites
([Encounter pockets](architecture.md#encounter-pockets-567-570-575-576-578)). The counts are
Design's answers on #576; every other number is a first value for Design.

| Role | Creatures | Levels |
|---|---|---|
| `pocket` | 5 to 8 Lantern-Cap Myconids and 1 or 2 leaders, each a Hollow-Gourd Scarecrow or a Shrine-Bound Will-o'-Wisp: 6 to 10 in all | 7, 8, 7 to 8 |
| `roam` | 1 Amber Treant | 8 to 9 |
| `arena` | The Elder Owlbear | 9 |

- By night a pocket that fills has two more myconids, never past 8 myconids and so never
  past 10 creatures, and all of them are 10% slower. Night is from `night_from_hour` to `night_to_hour`
  (`data/daytime/daytime.json`): the file has no setting for twilight alone. A pocket
  that is already filled keeps its creatures when night falls.
- A cleared site comes back in 60 to 90 seconds, the owlbear in 3 to 5 minutes, and sunrise fills them all.
- The leaders have one count between them (`share` in
  [the file](tooling.md)): a pocket has one scarecrow, one wisp, two of either or one of each.
- A wisp may be in any pocket, with a shrine or without: every pocket is filled by the
  same rule.

`amber_whole_test.go` in `internal/server` fills every site of a wood of one, two and
three hexagons.

## What it is built of

Fifteen block types, `world.AmberLitter` to `world.AmberFern`, at the end of the list. The
Build Library's Amberwood tab offers the whole blocks (#637), not the small mushrooms,
the leaf piles and the ferns. Three glow: the mushrooms' gills (8), the carved stones
(7) and the small mushrooms on the ground (5). The vines are the bog's. They have no
recipe in [fine detail](detail.md): at every quality they are drawn as their tiles.

## How it is drawn

`cmd/emberkeep/amberwood.go`, and the parts named `amber` of the block shader in
`scene.go`.

- Golden leaves fall from the crowns, low mist lies in the hollows, and a pale gold
  glow hangs about the mushrooms and shrines. The mist stays under the height of the
  paths and sites, so it hides no creature and no telegraph there. All of it holds still with Reduced motion.
- By night a warm dusk lies on the ground, so no part is black.
- **Danger colours.** The oranges `#FF8A24` and `#FF5A1F` belong to danger telegraphs.
  The wood is golden yellow, honey and dark russet instead.
  `TestAmberwoodIsNoDangerColour` checks every pixel of its tiles, its leaves and its
  glow with the rule of `cmd/internal/impact`. The low sun would turn gold into orange, so
  the block shader keeps bright gold in the wood out of the danger hues.

## What it costs

Milliseconds a frame on an Apple silicon Mac, 1280 by 720, `-bench 8 -bench-still`, two
runs, with other heavy work on the machine: compare the rows, do not read them alone.

| View | ms a frame |
|---|---|
| The Heart, in a land without the wood | 9.7, 10.7 |
| The Heart, in a land with it | 9.7, 11.1 |
| Under the crowns with the Keep behind, by day | 11.3, 12.8 |
| The same, by night | 11.5, 13.3 |
| In the wood, facing away from the Keep, by night | 3.5, 3.7 |
| A bridge from the hollow | 3.5, 3.2 |

## Which worlds have it

Every new world, on the hexagons of `homeZones` (`internal/worldgen/home.go`). A world says itself which
zones it has and where, in its save and to each game that joins
([The Bubbling Bog](bog.md#which-worlds-have-it)). A world from before #549 Phase 2 keeps its land and never gets the wood.

The Amberwood is the only zone for levels 7 to 9. An older one, `whispering_hollows`, is
gone from the file (Design, #576). It never had hexagons or land, so no saved world names
it.

## Numbers to tune

| What | Where |
|---|---|
| Sizes of sites, paths, hollows, bridges, crowns, and the edge | the constants at the top of `internal/amberwood/amberwood.go` |
| Moss, undergrowth, gaps in the crowns, the shrines' shape | `amberFloor`, `floor`, `tree` and `shrine` in `internal/worldgen/amberwood.go` |
| Light of the glowing blocks (0 to 9) | `internal/world/block.go` |
| Leaves, mist and glow: how many, how far, how bright | the constants in `cmd/emberkeep/amberwood.go` |
| Night dusk, the lanterns' light, the haze in the hollows | the block shader in `scene.go` |
| Tiles | `internal/atlas/amberwood.go` |
