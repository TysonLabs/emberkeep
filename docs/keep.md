# The Keep

**Which worlds have it.** Only worlds made before the Home layout (#549) have the giant Keep
in their middle, and they keep it. A new world has the Home Keep there instead
([The world hex map](world_hex_map.md)). To look at the giant Keep, add `-old-land`.

**Status: parts K1 (#383), K2 (#419), K3 (#420), K4 (#431), K5 (#429),
K6 (#430), K7 (#433), K8 (#444), K9 (#443), K10 (#451) and K11 (#432) built: the
format, the tools, the structure of three climbing rings on the Crag, the
Chasm, the Causeway up the cliff and the Rise, the Keep's own stone,
roofs, turrets, lit windows and rocky cliff, the Keep seen from every plot
with the Heartfire burning on the Spire, the Hearthyard with its dungeon
arches, the Great Hall's furnishings, towers to climb, the gallery and the
first pieces, the caverns, 12 hidden rooms with levers, doors and keys,
the monsters of its wards, each keeper's chests, drops and the daily
bounties of the quest board, and its life (birds, the bell, sun shafts,
spray, banners in the wind). Not built: what "Later" lists.** Issue
#372, part 1 of the Keep epic #369. See "Built so far" below for what K1
to K11 do. Design and content leads were out; the calls here were made by
engineering with a Codex tiebreak (recorded at the end), for design to
review. It assumes the bigger world of #368, being built alongside: a world
512 blocks tall (0.5 m blocks), the ground surface at about block 192, about
96 m of rock under it, and a Heart of 37 small hexagons (the centre and
rings 1 to 3, hexagons of 1.25 acres, `hexgrid.Old.HeartRings`). Players'
plots are in ring 4; the farthest plot's far edge is about 690 blocks
(345 m) from the centre. When #368 settles its numbers, the heights here move
with the ground surface (every height below is "ground + n" first).

Tyson, 20 December 2026: "I want players to be in awe when they look at it.
I want it to make the world feel giant and the player small." **Awe is
requirement 1.** Every other choice here (gameplay, cost, schedule) serves
it.

![The Keep's plan and its elevation from the south](images/keep-plan.png)

The picture is a plan, drawn to scale from the numbers below by a small
script; it is not the game's look.

## Scale sheet

One block is 0.5 m (`world.BlocksPerMetre`, `internal/world/block.go:5`).
A keeper is 3 blocks (1.5 m) tall, jumps 2 blocks and walks up 1 block
without a jump (`internal/physics/physics.go:31,35`). Heights are block y
in the 512-block world. The land at the Heart's middle is at block 188 to
about 230 (188 to 200 in most worlds); the Crag's top is at block 308 in
every world, so the Keep stands at the same heights everywhere, and metres
"above the land" are from the lowest land, 188 (Tyson, #369 "Grander than
the pictures", 21 December 2026: a cliff of about 60 m, and the Spire's
stone up to just under block 511).

| Part | Blocks | Metres | Next to a keeper |
|---|---|---|---|
| Keeper | 3 tall | 1.5 | 1× |
| The Crag (the rock the Keep stands on): top above the land | +120 (y 308) | 60 | 40× |
| The Crag: radius | 262 | 131 | |
| The Chasm round the Crag: width / floor | 48 wide (to radius 310), floor y 160 | 24 wide, 74 deep from the Crag top | |
| The three rings: the curtain on the Crag / the middle ward / the citadel | courts at y 308 / 340 / 372 | each 16 m over the one below | |
| Curtain wall: height above the Crag / thickness / wall-walk | 60 (top y 368) / 10 / 6 wide | 30 / 5 / 3 | 20× |
| Curtain wall: shape | a flat-top hexagon, 400 flat to flat, 462 corner to corner | 200 / 231 | |
| Footprint, towers included | about 500 across | about 250 | |
| Six corner towers: diameter / top of the stone / roof peak | 40 / y 404 / y 430 | 20 / 108 m above the land / 121 m | 72× |
| Five wall towers, at the middles of the curtain's sides | 28 across, top y 398, peak y 422 | 14 across | |
| Gatehouse: two drum towers | 36 across, top y 392 | 18, 42 m above the Crag | |
| The gate | 20 wide × 36 high | 10 × 18 | 12× |
| Middle ward: wall / six towers | wall 40 high on its terrace (top y 380); towers 28 across, peaks y 466 | 20; peaks 139 m above the land | |
| Citadel: wall / six towers | wall 32 high (top y 404); towers 20 across, peaks y 478 | 16; peaks 145 m above the land | |
| The Great Hall: outside / walls / roof ridge | 100 × 56 on the citadel, walls to y 428, ridge y 456 | 50 × 28, 28 m, 42 m over the citadel | |
| The Great Hall: inside height | 44 | 22 | 15× |
| The Spire (the highest tower): diameter / top of the stone | 48 / y 507, its battlements to y 511 (the last block 510) | 24 / **161.5 m above the land** | 108× |
| The Spire's four towers | 24 and 20 across, peaks y 500 and 486 | | |
| The Heartfire on the Spire: flame top | y 511, the top block of the world | about 162 m above the land | 108× |
| The Causeway: width / length | 12 wide; 56 over the Chasm, then two switchback roads up the cliff, about 200 each | 6 wide; 28, then about 100 each | |
| The two guardians beside the Causeway | 86 tall, feet at y 228, on pedestals from the Chasm's floor | **43 m** | 29× |
| Sky bridges between towers | 8 wide, 82 and 114 over the Crag | 4 wide, 41 and 57 m up | |
| Giant doors inside | 12 to 16 wide × 24 to 36 high | 6–8 × 12–18 | 8–12× |
| Giant stair: one step | 4 high × 6 deep | 2 × 3 | above a keeper's head |
| Keeper stair cut beside it | 1 high × 2 deep, 3 wide | 0.5 × 1 | |
| Corridors | 16 wide × 28 high | 8 × 14 | |
| Windows | 8 wide × 24 high | 4 × 12 | |
| Highest point under the world's top (block 511) | the Spire's stone ends at block 510; block 511 is the Heartfire's (`keep.Heartfire`) | | |

Built for giants: everything is made for builders about 12 m tall (eight
times a keeper). A giant step is taller than a keeper, so keepers climb the
narrow keeper stairs cut into the side of every giant stair, worn smooth by
the first keepers. Tables, doors and window sills are at giant height. This
is the lore hook: the giants raised the Keep round the Heartfire, and the
first keepers came after them. (Content lead to confirm the words.)

## Where it stands

The Keep stands in the Heart, its middle at the Heart's middle (hex
`{0,0}`, the world's centre, `worldgen.Land.Grid`). It covers the centre
hexagon (152.85 blocks flat to flat, `hexgrid.PlotAcres`) and reaches
into rings 1 to 3 (#368: the hexagons are a quarter of the first size,
and the Heart is 37 of them). The Heart's outline is 537 blocks from the
centre at its widest and 441 blocks at its narrowest (the notches between
ring-3 hexagons). The Crag, the Chasm and the Rim Road (radius 322) fit
inside the narrowest; the land between the Rim Road and the Heart's edge
is the Heartwood. The Heart's hexagons are an ownership rule only: the
Keep is laid out by distance from the centre, not by hexagon.

The curtain hexagon is flat-top like the grid, with its six flat sides
facing the six straight lines of hexagons out from the centre.
The gate is on the south side (+Z).

## The layout

From the outside in:

1. **The Heartwood.** A belt of tall old trees, 30 to 130 blocks deep, at
   the Heart's edge. Every road from a plot comes into the Heart through
   it. No building, no monsters.
2. **The Rise and the reveal.** Inside the trees each road climbs a low
   ridge (ground + 12, its crest 372 blocks from the middle, fading out
   towards the Heart's edge) and comes out of the trees on its crest. From
   there the land falls away to the Rim Road and the Chasm and **the whole
   Keep appears at once**: the Crag's cliff rises about 40° over the eye,
   and the towers of the rings stand over it, at least 50 m over the
   Crag's top from every road (a worldgen test). The Spire itself shows
   over the curtain from farther back on the roads (from player 1's start,
   690 blocks out). Nothing is built on the Rise that could hide the Keep;
   trees stop 6 blocks before the crest, and past it the Heartwood is
   three times as thick as other woods. **Built (K2).**
3. **The Rim Road.** A paved ring road along the Chasm's edge (radius 322,
   6 wide). Every road from a plot ends on it (the road rule changes for
   the Heart: roads end at the Rim Road, not the Heart's middle). It leads
   round to the Causeway. Laid in #368 part 4 (`worldgen.RimRoad`) and
   paved with stone in K2; the dirt path south to the old hearth is gone.
4. **The Chasm.** 48 blocks wide and down to block 160 (74 m under the
   Crag's top, where the rock under the land begins), with a blue-grey
   mist in it that thickens and darkens with depth from 15 m under the
   Crag's top to the floor (the block shader's `chasm` uniform,
   `worldgen.Land.KeepMist`), and scree at the cliff's foot. Three
   waterfalls pour from the Crag's cliffs into pools on its floor; under
   each, a waterfall in the caverns pours from the hall's roof into the
   Underlake, and two tunnels lead from the floor into the caverns. **Built
   (K2; the dark mist, the scree and the waterfalls K3; the caverns K7).**
5. **The Causeway and the climb.** On the south, from the Rim Road at
   z +318 the Causeway crosses the Chasm on giant arches, 12 blocks wide,
   climbing 24 blocks to the lower gate terrace on the cliff, 88 blocks
   under the Crag's top, through the lower gatehouse between two turrets.
   From there **two roads, east and west, switch back up the cliff** on
   ledges cut into it, each through a middle and an upper gatehouse, to
   the terrace before the great gate (three ledges each, every step one
   block, parapets on the Chasm side, terraces at each turn to look out
   over the land). **The two guardians**, hooded giants 43 m tall with
   their swords point down, stand either side of the Causeway on pillars
   rising from the Chasm's floor. Lanterns stand on the parapets of the
   Causeway and the climb. **Built (K2; lanterns K3).**
6. **The Gatehouse.** Two drum towers and the gate, 36 blocks high, with
   the portcullis up. Inside: the gate passage, 40 blocks long. Behind it
   the courts climb in **three rings**: the Hearthyard inside the curtain
   on the Crag; the **middle ward**, a hexagonal terrace 32 blocks up with
   its own wall, gate and six towers; and the **citadel**, 64 up, with
   its wall and six towers round the Great Hall and the Spire's cluster of
   five towers. Wide stairs climb from ring to ring, and sky bridges join
   towers of the rings 41 and 57 m over the Crag. **Built (K2), in the
   Keep's own stone (K3).**
7. **The Hearthyard** (safe, enemy level 0). The courtyard behind the
   gate, 160 × 135 blocks, open to the sky. In it:
   - **The dungeon gates** (**built, K5**): four great arches in the
     middle ward's terrace, two on each side of the great stair (the three
     Spring solo dungeons and Elemental's Garden). Walking into an arch
     shows its dungeon's name on the prompt, and F opens that
     dungeon's party page, as the Guide's Go does; the Guide stays as a
     shortcut. The end dungeon's arch is ringed by embers; while a keeper
     has not cleared the solo dungeons (`EndOpen`), F there opens the
     Dungeons page with its lock.
   - **The quest board** (**built, K5**) at the foot of the great
     stair: the daily bounties (**built, K10**).
   - **The Heart's hearth**, in the yard 172 blocks south of the middle
     (160 in K2 to K4), in line with the gate and the stair (**built,
     K2**, `worldgen.Land.KeepHearth`).
   - **The wells** (**built, K7**): two square shafts, 12 blocks across,
     at K5's two wells by the east and west orchards, (±146, 84), with a
     keeper stair down to the caverns' shore. Later parts keep clear of
     them.
   - Room for traders later.
   - The great stair to the middle ward (**built, K5**): giant steps with
     a keeper stair at each side.
8. **The wards.** The ground round the Hall and the yard, each its own
   place with its own monsters and secrets. **Monsters built (K9, #443)**,
   `data/keep/wards.json`. The Hearthyard took the south of the ground
   inside the curtain (K5), so the four lower wards are its west, east,
   north-west and north-east, and the two rings above are wards too:
   - **Garden Ward** (west, on the Crag): an overgrown cloister and herb gardens.
   - **Barracks Ward** (east, on the Crag): giant bunk halls, the armoury, a
     drill yard.
   - **Library Ward** (north-west, on the Crag): stacks of giant books, reading towers,
     the most secrets.
   - **Forge Ward** (north-east, on the Crag): the giants' smithy, cold furnaces,
     chains and cranes.
   - **Middle Ward**: the middle ward's terrace round the citadel, with
     K6's ward buildings.
   - **Spire Court**: the citadel round the Great Hall, the Spire's foot,
     the bell tower stair.
9. **The Great Hall** in the middle: a hall 30 m high, light shafts from
   the high windows, the giants' empty thrones at the north end, and the
   way up into the Spire.
10. **The six corner towers**, joined by the wall-walk: each a stack of
    rooms up a giant spiral stair (with its keeper stair), a lookout on
    top. Walkways and bridges link the towers, the Gatehouse and the Hall's
    roof.
11. **The Spire** over the Hall's north end: the long climb, the bell
    chamber halfway, the battlements at the top round the Heartfire.

### The Heartfire

A great fire burns in an iron brazier on top of the Spire, the flame about
28 blocks tall: the **Heartfire Beacon** (**built, K4**). It is not the Heartfire itself,
which the dragon still holds under the mountain (design.md, "The story"):
the giants lit it from the Heartfire long ago, and it is the last flame of
it above ground. Taking the Heartfire back stays the story's end. Day and
night the Beacon burns; at night it is the brightest thing in the world.

- At night it is seen from every plot: see "The far view".
- The Heart's hearth in the Hearthyard is lit from it (lore).
- Later: the world boss fights on the battlements round it.
- The story's "old ruined keep by the lake" that the players rebuild is
  each keeper's own keep on their own land, not this one; the Keep in the
  Heart is the giants' and nobody rebuilds it (content lead to confirm).

### Alive

Banners in the wind on the Causeway, the towers and the Spire; birds
circling the towers (a flock of 20 to 40 that never lands, client only);
the Spire's bell at dawn and dusk; light shafts in the Great Hall; spray
and mist where the waterfalls land; torches and braziers in the wards.
The land's wildlife (#387, built: see "Wildlife" in
[Architecture](architecture.md)) lives on the Heart's open land round
the Crag, below its cliff. No animal is placed on the Keep itself: its
own blocks, and the grass and trees on its Crag, are no animal's habitat
and no bird's perch (K3, `world.BlockID.Keep`). The tests
`TestAnimalsLiveRoundTheKeepAndNeverOnIt` and `TestTheKeepIsNoHabitat`
hold both.
The keepers' own hens and cats in the Hearthyard are not wildlife: they
are drawn only, by the hour ([Signs of life](life.md)).

Built (K11, #432): see "Built so far". The towers' birds fly and never
land: they circle in the empty air round their towers, so the Keep stays
no bird's perch. The bell is heard only in what it does for now: at
dawn and dusk the flocks wheel wider and higher while it tolls. Its
object is K6's (the Spire's bell chamber), its sound waits for the game's
sound. Torches and braziers in the wards are K6's too.

## The caverns

**Built (K7, #433).** Inside the Crag, under the Keep, in the deep rock
of #368. They belong to the Keep (nobody edits them). One great cavern,
not four levels: a hall about 64 m high (block 160 to 288) and up to
200 m across, under 8 m or more of the Crag's rock. It is a natural
cavern, not a building: its wall is cut in bands 4 blocks high whose
outline bulges, crumbles and juts out in ledges and overhangs, and that
narrows into a dome over the lake. The Upper Caves, the Sunken Halls and the deeper Ember
Root of the first plan are this one hall, a wonder to come into, more
than four rooms in turn.

| Part | Where (block y; x east, z south from the Keep's middle) | What it is |
|---|---|---|
| The Underlake | still water from 128 to 159, up to 150 blocks from the middle | A lake 16 m deep on the hall's floor. Islands: the Ember Root's (radius 28) and two small ones |
| The shore | block 160, the Chasm's floor, between the lake and the wall | Dry rock round the lake: scree slopes up to the wall, glowing pools over ember beds, shards of ember crystal, stalagmites and lanterns |
| The hall | air from 160 to 287, five layers of radius 150, 200, 180, 150 and 100, joined into one rough outline | Seams of ember winding across the walls (wider on the north side, under the Spire), glowing stalactites and ember patches on the roof, six rock pillars that flare at the foot, bulge and taper, and two natural rock arches across the hall |
| The waterfalls | north (0, −130), east (130, 0), west (−130, 0), 6 m wide | Each pours 48 m from the roof (block 256) into the lake, under the Chasm's waterfall on the same side, round a glowing core of ember. A ring of ember rock glows round its hole; a pocket of still water in the rock feeds it. It lands in a plunge pool, a basin over a glowing ember bed with boulders round it, and spray rises where it lands. In the hall the falling water is drawn white and foamy |
| The Ember Root | under the Spire (0, −90), from the lake bed to the roof | A pillar of dark rock 9 blocks round, wider at its foot and top, with glowing ember seams |
| The causeway | from the south shore (0, 168) to the Root's island | A lit stone bridge 10 blocks wide over the lake, with a parapet |
| The tunnels | from the Chasm's floor at (±205, −205) to the hall at (±127, −127) | Two flat lanterned ways in, 16 blocks wide, at the north-east and north-west, from the Chasm's floor straight onto the shore |
| The wells | in the Hearthyard at (±146, 84), 12 blocks square | Two shafts from the Hearthyard down to the shore, a keeper stair 3 wide down their walls, a parapet and lanterns round the top |

The hall is lit to show its size: a warm light fills it at every hour
(the client's `hallLight`), its haze is warm and far (`hallFog`, to 640
blocks) instead of the caverns' dark, and the ember in its walls, roof,
pools and falls glows. A plot's cavern keeps the dark.

With detail on, the client draws rock in beds, ribs and points of ember,
the Root's winding bark, a timbered gallery in the tunnels and paint on
the walls over these blocks: [The caverns in fine
detail](detail-caverns.md).

The hall stays at least 16 blocks inside the Crag's cliff and 16 under
its top: only the wells come up through it, and only the tunnels go out
past the hall. Water is only in the lake and the falls' pockets, each
closed in by rock, so it is at rest when water flows (#388): digging into
a pocket wakes it, as anywhere.

## What is inside

### Enemy levels by height and depth

Monsters have enemy levels (#367 part 2: −15% harm for each level the
enemy is above the keeper, never below 25%). The Keep gets harder the
higher or deeper a keeper goes, so the way up and the way down are the
grind:

| Place | Enemy levels |
|---|---|
| Hearthyard | 0: safe, no monsters ever |
| Garden Ward (built, K9), the caverns' tunnels and wells | 1 to 3 |
| Barracks Ward (built, K9), curtain wall-walk | 3 to 5 |
| Library Ward, Forge Ward (built, K9), the caverns' shore | 4 to 7 |
| Middle Ward (built, K9), corner towers (rising floor by floor) | 5 to 8 |
| The Underlake: its islands and the causeway | 7 to 9 |
| Spire Court (built, K9), the Spire (rising) | 8 to 10 |
| The Ember Root, the Spire's battlements | 10 |

The monsters are the Spring creatures (`data/dungeons/spring.json`)
at first, with new kinds as tiers arrive. Each ward's kinds, levels,
counts and spawn points are in `data/keep/wards.json` (K9). A creature
is as strong as the Spring dungeon of its level (`dungeon.Tier.Band`):
levels 1 and 2 as the Flooded Root Cellar's foes, 3 to 5 as the
Overgrown Glasshouse's, 6 to 8 as the Hollow's, 9 and 10 as the
Elemental's Garden's. So a ward a keeper reaches is as hard as the
dungeon of the same band, and a higher one needs a levelled keeper and
weapon. The places not yet built (wall-walks, towers, caverns) get wards
when their parts are.

### Monsters in the open world (answers to #369's questions)

- **How many.** At most **40 creatures awake** in the Keep at once, at
  most 10 in one ward (built, K9). A ward wakes when a keeper comes within
  16 blocks of it (its wake reach), so its creatures are out as the
  keeper arrives, and sleeps 30 s after the last keeper went away (its
  creatures are removed and come back when it wakes). A ward asleep has
  no creatures and costs nothing. A creature defeated in an awake ward
  comes back after 3 minutes at its spawn point, but never with a keeper
  within 12 blocks of it, so nothing appears on top of a keeper. Roadmap
  milestone 6 (open-world monsters) is built here: an awake ward is a
  run on the land, its keepers those who stand in it, joining and
  leaving as they walk in and out, and `think`, `mayHurt` and `harm`
  treat it like a dungeon run (see "The Keep's wards" in
  [Architecture](architecture.md)). A test holds that a Keep creature
  targets, moves, telegraphs and harms a keeper in its ward.
- **Only those near see them.** A ward's creatures are told only to the
  keepers within 48 blocks of it (interest management, #369's measure): a
  keeper at their own hearth gets nothing of the Keep's fights.
- **Where they go.** A creature walks on its ward's floors, a block up or
  down at a step, and never leaves its ward: none ever comes into the
  Hearthyard, which no ward touches, and no spawn point is within 28
  blocks of it. Every attack is telegraphed on the ground, as in the
  dungeons.
- **Scaling.** When a ward wakes, its creatures' health is multiplied by
  1 + 0.5 × (keepers near it − 1), at most 4 keepers counted, as a
  dungeon's `party_health` does (`party_health` in `wards.json`). A
  creature that comes back is as strong as the keepers in the ward then
  make it. As keepers come and go in the fight their health follows, and each
  keeps the share it has left ([Who comes and goes](architecture.md#encounter-pockets), #609).
- **When a keeper falls** (#609). They stay where they fell in a
  Hearth-Bubble, and cannot act or be hurt. A friend who stands close for
  2 s helps them up there. With no help the bubble opens by itself 12 s
  after the fall, and they are up with full health: where they fell if no
  creature could reach them there, or else on the last safe ground they
  stood on, or else in the Hearthyard by the hearth. When everyone in the
  ward is down, all their bubbles open together, with the first. Nothing
  is lost. The encounter sites of the open land have the same rule;
  dungeons and Sparring keep their own. A ward with no keeper in it for 10 s heals its creatures to full.
  A keeper out of a fight for 5 s rests and heals, here as everywhere
  ([Health Potions, health orbs and rest](architecture.md#health-potions-health-orbs-and-rest-670)).
- **XP and loot.** Every keeper in the ward gets a dungeon enemy's XP for
  each creature beaten, and rolls their own drop for its level (built,
  K10; below).
- **Fighting mode** is allowed everywhere in the Keep. The spec kept it
  out of the Hearthyard; K9 did not build that (Codex tiebreak): with no
  monsters and no harm between keepers there, a refusal would only get
  in a young keeper's way. No carving anywhere in the Keep (the Heart is
  never carved, design.md "Combat").

### Secrets

K8 (#444) built the first secrets; see [Built so far](#built-so-far).

- **Hidden rooms**: behind cracked walls a keeper pushes open, behind
  doors a lever opens, and behind locked doors of iron bars. 12 in the
  first build; more later (under the Underlake's islands, at the top of
  the bell stair).
- **Keys**: a key is found in one ward and opens a door in another. A
  key is a keeper's own and is kept when they leave. K8's keys rest on
  pale stones in the wards; K10 also gives them from ward chests and
  ward creatures (`loot.json` `keys`, built).
- **Levers** open and close their doors. The server moves the blocks for
  everyone. A lever door stays as it is left, and a lever does not close
  it on a keeper inside (K8's change: no 60 s close).
- **Codex entries** for each hidden room and each key, in "Secrets of the
  Keep" (`data/codex/keep.json`).
- Some secrets open only at a later tier (a door sealed with frost until
  the Winter tier, say). Not built.

### Loot for each keeper

**Built (K10, #451).**

- Chests are the Keep's own things, named in `data/keep/loot.json` (not
  `keep.json`, so tuning them does not stamp the Keep again; K10 decision
  log): two in every ward, each on its ward's floor. Each keeper opens
  each chest for themself, and nobody takes a brother's or sister's
  loot; the server keeps which chests a keeper has opened in their saved
  character. A ward chest fills again for that keeper each day (04:00
  server time, `day_starts_hour` in `bounties.json`); a hidden room's
  chest opens once for good.
- A creature's drops are rolled for each keeper in its ward when it
  falls, as each keeper's own, so nobody fights over them, and a keeper
  who heals their friends gets them too (K10 decision log).
- What a chest or a drop gives goes by the creature's or the ward's
  level, in four bands as the Spring dungeons': ember essence, root fibre
  low down and bright sap higher, and pieces, uncommon more often the
  higher a keeper goes. A ward's chest also gives XP.

### Daily bounties

**Built (K10, #451).** The quest board in the Hearthyard offers three
bounties a day from `data/keep/bounties.json`, one from each group: near
the Hearthyard ("Defeat 8 creatures in the Garden Ward", "Open 3 chests
in the Keep"), the middle wards ("Defeat 2 bramblebacks in the Forge
Ward", "Climb up to the Middle Ward") and high in the Keep ("Defeat the
Drowned Gardener in the Spire Court"). Every keeper on the server sees the
same three that day, so a family can do them together. A keeper takes a
bounty at the board, its count shows as they play, and they claim it back
at the board. A friend in their party within 32 blocks counts with them.
A bounty gives XP, ember essence, a material and a piece; a high one a
sure uncommon weapon. The pool, the amounts and the reset time are in the
data. They reset at 04:00 server time. Finding a hidden room, ringing the
bell and the towers' top rooms come with those parts.

**A world with the Home layout** (`#549`) has no giant Keep, so none of these
bounties can be done there. Its board, by the Central Hearth, has 16 of its own, `home_bounties` in the
same file: creatures to defeat in the five zones. Group 1 is the Mossy
Meadowlands, group 2 the Goblin Crags and the Bubbling Bog, and group 3 the
Whispering Amberwood and the Dragon's Mountain Keep. The rules and each group's
reward are the same. The board offers only a bounty whose creature lives in that
world. The Keep's chests, hidden rooms, keys and wards are not in such a world,
and nothing stands in for them.

### Quests

Most [quests](quests.md) play in the Keep, and lead a new player round it. Its
giants sleep until a keeper's own quest wakes them. Those a keeper has helped sit
in the Great Hall ([The cast](cast.md)).

Quests give at most a third of the XP to level 10 ([Balance](balance.md)). The
dungeons, the wards and the bounties are the main road, as before.

### Later

A world boss on the Spire's battlements round the Heartfire; the dragon.

## How it is built: a generator with authored pieces

**Decision (Codex tiebreak): a hybrid.** A deterministic generator in Go
lays out the large shell from data, and stamps authored detail pieces at
named places in it.

Why not the others:

- **A whole authored structure file** of a 500 × 500 × 280-block castle is
  about 70 million blocks to place by hand, and nothing can edit that:
  workshop blueprints are one chunk, 32 blocks a side
  (`internal/build/blueprint.go:7-10`, `internal/workshop/workshop.go:14-35`).
- **A generator alone** gives the scale but not the hand-made moments that
  make awe: a giant's statue, a carved door, a ruined fountain.

What exists and is reused:

- The world is made whole at server start (`land.go:265-313`) and every
  chunk is saved (`internal/server/save.go:25-48`). The Keep is stamped
  into that world as part of making it.
- The Heart belongs to nobody, so nobody can edit it already
  (`internal/worldgen/rules.go:74-82`, owner 0).
- Blueprint bytes (`world.AppendChunk`) and stamping with a turn
  (`build.Stamp`, `internal/build/blueprint.go:177`) are the piece format.

### The parts

- **`data/keep/keep.json`** (version 3 since K7, read with `strictjson` like every
  data file, listed in `docs/tooling.md`). All positions are blocks
  relative to the Keep's middle at the Crag top (x east, y up, z south),
  which is anchored at the same world height in every world. Sections:
  - `crag`: radius, height over the lowest land height, cliff roughness,
    waterfall places.
  - `chasm`: outer radius, floor y, mist (built, K2).
  - `ledges`, `terraces`, `ramps`, `statues`, `hearth`, and a `base` on
    every wall, tower and hall (built, K2: the Causeway is a ramp on
    arches, the switchbacks are ledges, the rings are terraces; see
    [Tooling](tooling.md#the-keeps-plan)).
  - `walls`: a closed list of points, height, thickness, wall-walk width,
    crenel size.
  - `towers`: middle, radius, height, roof (cone, flat, brazier), floor
    heights, stair kind.
  - `halls`: box, inside height, roof, windows (width, height, spacing).
  - `stairs`: giant or keeper, from, to, width.
  - `caverns` (version 3, K7): the hall's layers (from the bottom: y
    range, radius, roughness, the lowest may be water), islands,
    waterfalls, the Ember Root, pillars, rock arches, bridges, wells and
    tunnels.
  - The wards are not in `keep.json` but in their own file,
    `data/keep/wards.json` (K9): name, bounds (a list of points and a y
    range), enemy levels min and max, creature kinds, counts and spawn
    points, and the caps and times every ward keeps
    ([Tooling](tooling.md#the-keeps-wards)). The blocks do not depend on
    them, so changing a ward does not make the Keep again.
  - `pieces`: piece name, position, turn (0, 90, 180, 270).
  - `things`: chests (id, kind daily or secret), levers (id, the blocks
    they open), doors, keys, the quest board, the dungeon arches (which
    dungeon), the hearth, the Heartfire, banners, bells.
  - The reader checks: everything under block 511 (the land checks that
    everything is inside the Heart, with the Land's own test of the Heart); ids unique; every lever's door exists; every ward's
    creature kind exists in the tier's data; wards do not overlap; the
    Hearthyard has no creatures (`wards.json`'s reader, K9).
- **`internal/keep`** (no graphics library): `Read(name, b) (*Plan,
  error)`; `(*Plan).Stamp(w *world.World, s Site)` writes the blocks
  (the site gives the middle, the lowest block the Crag fills and which
  columns may be written) from the primitives, then the pieces; `(*Plan).Rev()`
  gives a hash of the plan and the pieces. The same plan always gives the
  same blocks: integer maths for the shapes, a fixed seed for weathering
  (cracks, moss, missing stones).
- **Pieces**: `data/keep/pieces/<name>.bp`, each the bytes of one workshop
  blueprint (one chunk at most). Made in the workshop by a designer or an
  agent, then copied out with a small tool: `go run ./cmd/keeptool
  export -save <world save> -slot N -out data/keep/pieces/<name>.bp`.
  Bigger features (a 40-block statue) are several pieces placed side by
  side.
- **Seeing it without the game**: `go run ./cmd/keeptool plan -out
  keep.png` draws the plan and the elevations from `keep.json` (plain Go
  image, no window), as `docs/images/keep-plan.png` is drawn today; and
  `go run ./cmd/emberkeep -screenshot out.png -x X -z Z` shows it in the
  game.
- **New blocks**, added at the end of the block list
  (`internal/world/block.go`) with their tiles: keep stone in three
  shades (ashlar), slate, red roof tile, ivy, iron (the portcullis, the
  rods, the brazier), banner cloth, the Crag's rock in two shades and
  flagstones. Windows and slits are lit windows (#400's `LitWindow`) set a
  block back, so the Keep glows at night. **Built (K3).**
- **Placing and changing it**: worldgen stamps the Keep after the Heart's
  terrain and before trees (`land.go` `fill`), only in the Heart. The save
  keeps the Keep's `Rev`. When the server starts and the build's `Rev`
  differs from the saved one, it puts the Keep's volume back to the
  generated terrain and stamps the new Keep. Nobody edits the Keep, so
  nothing is lost; a keeper standing in it on join is moved to the
  Hearthyard.

### Who may edit it

**Nobody**, as the Heart today: no building, breaking, chipping or carving
by any keeper or host. Only the server changes Keep blocks (levers, doors).
The host has no editing rights here either.

## The far view

The Keep must be seen from every plot by day and by night. With the
small hexagons of #368 the farthest plot's far edge is about 700 blocks
(350 m) from the Spire; the numbers below are for 1200 blocks (600 m),
so they hold if the land grows. The air fog is thickest at 760 blocks,
where it covers 80% of a colour (`scene.go`); there is no far land
detail system yet (#192). **Built (K4, #431)** on the mechanism of #368
part 6; how it works is in [Architecture](architecture.md), "The far
view". What K4 does is under "Built so far".

1. **The silhouette.** The client builds a coarse mesh of the Keep's
   outside from the same plan: cells of 4 blocks (2 m), outside faces only,
   with the towers with cones drawn smooth from the plan (built), at most
   30,000 triangles. Past 256 blocks from the camera it is drawn
   instead of the Keep's own chunks (which are then not drawn), so the
   Keep costs little far away.
2. **Fog never hides it.** At night the Keep and its silhouette take at
   most 45% of the fog colour at 1200 blocks (their own fog curve), so the
   towers read against the sky from the farthest plot. By day (built, K4)
   they take the air's fog, as the land does, for the haze of distance.
   The rest of the land keeps the fog of #368.
3. **The Heartfire at night.** From dusk to dawn the flame is drawn as a
   bright sprite and a soft glow that the fog does not dim, at least 8
   pixels tall at 1200 blocks in a 1280 × 720 window, and a faint column
   of light rises from it into the sky. It is drawn over the land (depth
   tested), so a hill in between hides it, as it should.
4. **By day** the Spire's banners and the brazier's smoke make the top
   readable at distance.
5. **Checks:** a picture with `-screenshot` from the farthest ring-3 plot
   by day and by night (`-time night` if #368 adds it) shows the Keep; a
   test checks the silhouette is the same for the same plan and stays
   under its triangle budget.

## Performance limits

The server is a Mac mini with about 12 keepers.

- **Generation**: stamping the Keep adds at most 3 s to making a world.
- **Memory, save and join**: the Keep (Crag, buildings and caverns) adds at
  most 25% to the world's memory, its save size and the data sent on join,
  as #368's spike measures them. Part K1 measures and records the numbers
  in `docs/architecture.md`. Since K7 the memory is over it (about +37%),
  accepted until #442 wins it back ("Measured (K7)" below).
- **Creatures**: at most 40 awake (above); wards asleep cost nothing
  (measured in "Built so far", K9).
- **Things**: chests, levers and doors are checked only when a keeper uses
  them; no per-tick cost.
- **The client**: the Keep's full chunks are drawn within 256 blocks only;
  beyond, the silhouette. The low-end profile (#190) keeps its frame rate
  target standing in the Hearthyard looking at the Spire, and on the
  farthest plot looking at the Keep.

## Built so far

**K1, format and tools (#383).** Built:

- `data/keep/keep.json`, version 1, with the sections `crag` (radius,
  height), `walls`, `towers` and `halls`; the later parts add the other
  sections of "The parts" above. The format is in
  [Tooling](tooling.md#the-keeps-plan). The reader (`keep.Read`) refuses
  a plan whose stone would reach block 511 (`keep.Heartfire`, kept for
  the Heartfire's flame), names used twice, lengths that are not
  positive or are over 1000, and openings, floors or windows that do not
  fit their part. `playground -validate` checks it with the other data
  files. Whether the plan fits the Heart is the land's question, not the
  reader's: `keep.Plan.Outside` counts its columns of stone outside a test
  of columns, and `worldgen.Land.KeepOutside` gives it the land's own test
  of the Heart (`KindAt`). A worldgen test holds the shipped plan to the
  Heart of 37 hexagons, with 1 player and with 18, and keeps the Crag
  inside the Rim Road.
- `internal/keep` stamps the Crag, the curtain wall with its wall-walk,
  crenels and the gate, the six corner towers, the Gatehouse's two drum
  towers, the Spire and the Great Hall (walls, ceiling, pitched roof,
  window arches, the south door), all in plain stone, at the scale sheet's
  numbers: a cliff of 60 m, the Spire's top 161.5 m over the land, the
  corner towers' stone 130 m (108 m since K2), the curtain's wall-walk 30 m over the Crag,
  251 m across from tower to tower. The shapes are whole-number maths on
  half blocks, so the same plan always gives the same blocks, and a plan
  symmetric east to west gives symmetric blocks.
- The Crag is plain: a round plateau of stone from the rock under the land
  up to block 308, 120 blocks over the lowest land the Heart's middle can
  have (`keep.LowestGround`, 188), in every world (`Plan.Base`). Where the
  land is higher the cliff is lower (about 39 m on the highest land seen
  in 3,000 seeds, 230), and the Keep stays at the same heights, its top
  just under block 511. Its cliffs, the Chasm and the waterfalls are K2.
  Codex tiebreak (21 December 2026): anchor the Crag's top under the
  world's top, not a fixed cliff over each world's land — the land at the
  Heart's middle changes with the seed, so only the anchor puts the Spire
  just under 511 in every world and gives K2 to K4 fixed heights.
- `Rev` is a hash of the plan (without its `note`) and of the
  generator's version. The save keeps `worldgen.Land.KeepRev()`: the Rev
  and which of the Keep's columns are the Heart's. When a
  world is loaded and its Rev is not the game's (the Keep changed since it
  was saved), the server makes the Heart again as
  the land makes it now, the Keep included (`worldgen.Land.Restamp`), and
  moves any keeper standing in or overlapping the Heart to where they
  first stood on their own land. Since K5 a keeper who stood in the Heart
  goes to the Hearthyard instead, 12 blocks south of the hearth on the
  way in from the gate (`worldgen.Land.KeepLanding`).
  A test fails when the stamped blocks of the shipped plan change and the
  generator's version does not.
- The Keep fills the middle of the Heart of 37 hexagons: the largest
  circle inside the Heart has a radius of about 441 blocks, the Crag's is
  262, and the Rim Road (`worldgen.RimRoad`, 322) goes round it with the
  land of the Heart between. K2's Chasm (outer edge 310) fits between the
  Crag and the Rim Road.
- The Heart's hearth was not built while the Keep stood on it; K2 puts it
  back in the Hearthyard.
- Nobody can change a block of the Keep: the Heart is nobody's
  (`worldgen.Land.MayEdit`), and a test holds it.
- `go run ./cmd/keeptool plan -out keep.png` reads the plan with the
  game's reader (or `-file` another plan) and draws it from above and from
  the south, one pixel a block, as it is stamped on the lowest land.
- **The Spire from the plots.** With the Crag 60 m high, the near parts
  of the Keep rise steeply in front of a keeper, and the Spire, at the
  world's top and farther away, shows less. The curtain is 60 blocks over
  the Crag, not the 70 of the first spec, so the Spire's top shows over
  it from player 1's start, due south and facing the gate, 690 blocks
  away: 9 blocks of it with seed 1, 11 with the tests' seed (a worldgen
  test holds at least 6). Ray casts from the 18 starts (seed 1): players
  9 to 15 and 17 and 18, north and west, see 55 to 88 blocks of the
  Spire's top, players 4, 5, 7, 8 and 16 see 16 to 40; from players 2, 3
  and 6 a corner tower, the gatehouse or a tree stands in the line, and
  a few steps aside show it. Codex tiebreak (21 December
  2026): curtain 60, not 50 (26 blocks seen) or moving the Spire to the
  middle — it shows the Spire with the least change to the layout and
  keeps the wall the tallest it can be. K4's far view and the
  Heartfire's beacon make the top read from every plot.

**Measured** (Apple M3 Max, seed 1, 21 December 2026, the Crag 120
blocks high in the Heart of 37 hexagons), the land made with and without
the Keep:

| | Land for 1 player | Land for 18 players |
|---|---|---|
| Making the world | 0.87 s, +0.19 s for the Keep | 2.99 s, +0.15 s |
| Go memory after making it | 88.6 MB, +11.5 MB (+13%) | 115.4 MB, +11.5 MB (+10%) |
| Chunks kept | 9 571, +1 066 | 12 537, +1 066 |
| Chunk bytes sent to a player joining | 3.73 MB, +0.69 MB (+18%) | 4.89 MB, +0.69 MB (+14%) |
| Frame time (`-bench 10`, two runs each) | median 4.28 and 4.15 ms before, 4.40 and 4.36 ms with it (+4%); slowest 1% 5.15 and 5.13 ms before, 6.23 and 5.27 ms with it; chunks drawn a frame 1 011 of 2 599 before, 1 131 of 3 022 with it | |

All are inside the limits of "Performance limits" above (at most 3 s
more to make the world, at most 25% more memory and data sent).

**K2, the structure (#419).** Built (numbers in the scale sheet; the
layout's items 2 to 7):

![K2's plan from above and from the south, drawn by keeptool](images/keep-k2-plan.png)

- `keep.json` version 2 (the format in
  [Tooling](tooling.md#the-keeps-plan)): every wall, tower and hall has a
  `base`, and the new `chasm`, `ledges`, `terraces`, `ramps`, `statues`
  and `hearth`. The reader checks a ramp is never steeper than one block
  up for each block along, and that every wall, tower, hall, statue and
  the hearth stands on the stone of the Keep under it (`checkFooting`):
  the court its base names, a ledge, a terrace, the Crag's top or the
  Chasm's floor. A version 1 plan still reads.
- The **Chasm** round the Crag, open to block 160 where the rock under the
  land begins (so its walls are the land's own rock, and the chunks under
  it stay plain stone), with a pale mist in the block shader that
  thickens with depth. Where the Chasm cuts through a lake or a cavern's water,
  its wall is closed with stone at the water's height, so the land's water
  stays still and does not pour into the Chasm.
- The **Causeway** over the Chasm on arches, between the two **guardians**
  (43 m), to the lower gatehouse; **two switchback roads** up the cliff,
  east and west, through the middle and upper gatehouses, to the great
  gate. A worldgen test walks a keeper (3 tall, one block up at a time)
  from the Rim Road to the great gate, and on up the three rings' stairs
  to the Great Hall's door.
- **Three rings**: the middle ward's terrace 32 up and the citadel's 64
  up, each with its wall, gate and six towers standing on solid feet in
  the court below, and the Great Hall and the Spire's cluster on the
  citadel. The Spire stands 90 blocks north of the middle, on the
  citadel, and its top still shows over the curtain from player 1's start
  (a worldgen test).
- Five **wall towers** at the middles of the curtain's sides, so from
  every road's crest a tower stands over the cliff.
- **Sky bridges** on single arches between the middle ward's towers and
  the corner towers, and between the citadel's and the middle ward's; and
  two covered walks from the Spire to its towers, 76 m up.
- **The Rise, the Heartwood, the paved Rim Road** (`worldgen`): the Rise
  lifts the Heart's land by up to 12 blocks round a crest 372 blocks from
  the middle and fades out towards the Heart's edge; no tree grows inside
  the crest and 6 blocks past it, and past that the Heartwood is three
  times as thick as other woods. The Rim Road is paved with stone. The
  Heart's hearth is in the Hearthyard.
- Saved worlds: the plan and the generator's version changed, so a saved
  world's Keep Rev differs and the server makes the Heart again on its
  next start (the Rise and the Rim Road included), as in K1. The protocol
  and the save form do not change: nothing new is sent or saved.
- The towers are solid stone (a wall as thick as the radius), except the
  Spire and its two towers that the covered walks join: their insides are
  K6, and a hollow tower costs more to send.
- K2 was plain stone: the new blocks, roofs, windows, ivy, the rocky
  cliff and the Heartfire's crown came in K3 (below).

**Measured (K2)** (Apple M3 Max, seed 1, 21 December 2026), the land made
with K2 and without the Keep, both with chunk form 3 (#423):

| | Land for 1 player | Land for 18 players |
|---|---|---|
| Making the world | 1.63 s without, +0.35 s with K2 | 3.96 s, +0.64 s |
| Go memory after making it | 109 MB, +18 MB (+17%) | 152 MB, +18 MB (+12%) |
| Chunks kept | 9 571, +1 291 | 12 537, +1 295 |
| Chunk bytes sent to a player joining | 3.53 MB, +0.27 MB (+8%) | 4.96 MB, +0.26 MB (+5%) |
| Save (gzipped chunks) | 1.24 MB, −0.05 MB | 1.74 MB, −0.05 MB |
| Frame time (`-bench 10`, two runs each, against K1) | median 4.99 and 4.78 ms with K1, 5.43 and 5.33 ms with K2 (+10%); slowest 1% 8.91 and 8.97 ms, 9.88 and 9.68 ms; chunks drawn a frame 1 146 of 3 749, 1 267 of 4 102 | |

In chunk form 2, K2 alone would have sent 5.47 MB against 4.28 MB without
the Keep (+28%), over the limit: every chunk a wall crosses cost about
4 KB. Chunk form 3 writes each chunk in its shortest order (#423), and
was built for this. The Heartwood's extra trees are 0.39 MB of the
total in either form.

**K3, the shell (#420).** Built:

![K1, K2 and K3 from the same place over the Chasm](images/keep-k1-k2-k3.jpg)

![K3: from the air, over the Hearthyard, the Crag's north cliff and waterfall, and the gate at night](images/keep-k3.jpg)

- **The Keep's own blocks**, at the end of the block list with their
  tiles (`internal/world/block.go`, `internal/atlas`): `KeepStone`,
  `KeepStonePale`, `KeepStoneDark`, `Slate`, `RoofTile`, `Ivy`, `Iron`,
  `Banner`, `CragRock`, `CragRockDark` and `Flagstone`. Players may build
  with them too, from the Build Library's Keep and Building Blocks tabs
  (#637).
- **The look** (`internal/keep/look.go`) is worked out from where each
  block is, the same either side of the mirror. The stone is dark to mid
  grey: each block of keep stone is drawn as eight cut stones in courses,
  each its own shade, with dark mortar, so the walls vary with no change
  of block. The foot of every face is 4 courses of darker stone; ivy
  climbs from the ground in patches, thickest low down. Inside, a wall is
  one block all through, so it stays cheap to send.
- **Roofs**: every cone is steeper (the corner towers' 48 blocks over a
  radius of 20, the gate drums' 44 over 18), overhangs the wall by 2
  blocks of eaves and has an iron spike on its tip. The curtain's and the middle ward's are slate; the
  citadel's and the Spire's cluster's are red tile (`tiles`), as is the
  Great Hall's roof.
- **Turrets on towers** (`turrets: 4`): four small round turrets on
  corbels at the corners of the corner towers, the gate drums and the
  middle ward's towers, each with a lit slit and its own steep cone
  (5 times its radius high, with eaves and an iron spike).
- **Lit window slits** look out eight ways from every tower with a radius
  of 8 or more, a row every 14 blocks; arrow slits every 12 blocks along
  every wall with a walk; the Great Hall's windows are lit. Each is set a
  block back from the face.
- **Crenels** on every wall top, tower top and turret; **buttresses**
  (`buttress: 24`) along the curtain's outer face, 4 wide and 6 deep,
  sloping down from the wall-walk; the **portcullis's** iron teeth at the
  top of every gate.
- **Banners** (`banners`): red cloth with two tails, from an iron rod
  under the top, on the corner towers and the gate drums facing out, and
  four on the Spire.
- **The Crag is a mountain**: its cliff stands up to 14 blocks out and
  in from its radius, changing gently with the way round and the height
  (value noise), so it has bulges, overhangs and grassed ledges; spurs of
  rock run up it, and narrow cracks cut into it. Its rock has seams of
  ember ore in waving layers that glow at night.
  Its lip is ragged: it goes in up to 8 blocks, with bare rock, rocks
  standing up to 15 blocks and a few trees. Scree lies against its foot
  on the Chasm's floor. On the south, where the roads climb, the cliff
  stays smooth; the roads are paved on a bed of rock.
- **Three waterfalls**, due north, east and west, run from clefts in the
  lip out on a shelf past the furthest spur and fall into pools on the
  Chasm's floor (they are the three of "The layout", item 4; going on
  into the caverns is K7). The stream runs between rock banks, a brim of
  rock holds the water at the edge, and a rim of rock rings each pool, so
  the water is at rest as generated (`flow.TestGeneratedWaterIsAtRest`).
- **The Chasm's mist** is blue-grey and darkens towards the floor, so it
  reads as depth; it is lit by the hour.
- **Floors and roads**: the terraces, tower floors and the Hall's
  ceiling are flagstone; the Causeway, the stairs, the sky bridges and
  the climb are paved, with lanterns on their parapets.
- **The Heartfire's crown** on the Spire's brazier roof: a bowl of embers
  ringed in iron, with iron tines rising to block 510, under the
  Heartfire's 511.
- The guardians are pale stone on dark pedestals.
- The protocol is 23: an older game does not know the new blocks. The
  save form does not change; the plan and the generator (4) changed, so a
  saved world's Keep Rev differs and the server makes the Heart again on
  its next start.

**Measured (K3)** (Apple M3 Max, seed 1, 21 December 2026), the land with
K2 and with K3, against the land without the Keep from "Measured (K2)":

| | Land for 1 player | Land for 18 players |
|---|---|---|
| Making the world | K2 1.84 s, K3 2.06 s (without the Keep 1.63 s: +0.43 s) | K2 4.19 s, K3 4.61 s |
| Go memory after making it | K2 127 MB, K3 132 MB (+23 MB, +21%) | K2 170 MB, K3 175 MB (+15%) |
| Chunks kept | K2 10 862, K3 10 989 | K2 13 832, K3 13 959 |
| Chunk bytes sent to a player joining | K2 3.80 MB, K3 4.37 MB (+0.84 MB, +23.8%) | K2 5.22 MB, K3 5.79 MB (+17%) |
| Save (gzipped chunks) | K2 1.19 MB, K3 1.30 MB (+5%) | K2 1.69 MB, K3 1.80 MB (+6%) |
| Frame time (`-bench 10`, two runs each) | median 5.38 and 4.94 ms with K2, 5.05 and 5.44 ms with K3 (within the noise, about +2%); slowest 1% 8.39 and 8.67 ms, 8.18 and 10.05 ms; chunks drawn a frame 1 268 of 4 102, 1 305 of 4 219 | |

Inside the limits, but close: join is +23.8% against a limit of 25%. Most
of K3's 0.57 MB more to send is the mountain Crag: its cliff stands in and
out by up to 14 blocks with height and way round, with spurs, cracks,
scree and three waterfalls. The budget went to the mountain first. Stone
shading per block, a fine noise octave, moss per block and a scree tone per
block were cut (together about 0.5 MB); the stone's variety lives inside
the texture tile instead, which costs nothing to send. The first K3 try,
with shaded stones, sent 4.68 MB (+33%); the first mountain sent 4.87 MB
(+38%). Any later K step that adds blocks to the Crag must take bytes out
first. K5 found the bytes: chunks are sent packed (below).

**K4, the far view and the Heartfire (#431).** Built:

![K4 against K3: player 1's plot, a western plot and the woods to the south, each by day and by night](images/keep-k4.jpg)

- **The Keep on the horizon.** Past 256 blocks the Keep is drawn as its
  far piece, not its chunks: the columns of chunks within the Crag's
  reach (276 blocks from the middle), from block 224 to the top of the
  world. It is made from the blocks the game already has and from the
  plan, so nothing more is sent on join (+0 bytes; the protocol and the
  save form do not change). It has three parts, 29,876 triangles in all,
  under the budget of 30,000 (a test, with 1 and 18 players):
  - **The outline** (23,612 triangles): the Keep and its cliff in cells
    of 4 blocks. A cell takes the look of its blocks open to the air, so
    roofs show their slate and red tile, not the stone under them. Rooms
    and halls closed at the size of a cell are filled, as nobody outside
    sees them, and moss and the courtyards' paving take the stone's look.
  - **The towers** (3,696): the 31 towers with cones drawn smooth from
    the plan (`keep.Rounds`): their round bodies, their cones over the
    eaves, their turrets and iron spikes. Cells of 4 blocks lost every
    cone's point and made the towers fat; the outline leaves those
    towers' blocks to them.
  - **Banners and window slits** (2,568): the towers' banners and their
    rows of lit window slits, as flat faces on the towers
    (`keep.Panels`). By day the slits show warm, as the chunks show them.
  - Its faces are lit by the hour as the land is: the sky's light, and
    the sun's as squarely as each face looks at it.
  The Keep's waterfalls still fall in the far view.
- **By day the Keep fades with distance as the land does**: the air's
  blue haze lies over it, lighter the farther away (aerial perspective).
  **By night the fog round it is lighter**, near and far alike: 45% at
  1200 blocks over the Crag, back to the air's 80% at 760 past its Chasm,
  so its dark shape and lit windows stand on the night sky from every
  plot. The change follows the stars at dusk and dawn, and there is no
  seam where the far piece meets the chunks.
- **The Heartfire** burns on the Spire over its crown, day and night: a
  flickering flame 28 blocks tall, at least 8 pixels tall from any plot.
  By day it burns at 40% and grey smoke rises from it and drifts east;
  by night it burns at full, with a wide glow in the air over it and a
  faint column of light rising 640 blocks into the sky. The Keep's own
  towers stand in front of the flame from about half the plots (9 of 18
  starts see the flame itself, seed 7). The glow in the air over it is
  hidden with it: drawn over a tree or a roof it was an orange ball with
  no fire. The column rises over every tower. A
  worldgen test holds that from every one of 18 starts (or a few steps
  aside, past a tree) the Heartfire's light is seen within 160 blocks
  over the flame's foot: at most 110 over it, from player 6.
- **Hundreds of lit windows at night.** The Keep's lit windows and
  lanterns glow in its far outline by night: warm squares on its cells,
  brighter the more windows a cell has, added to the night and dimmed by
  the fog.
- `-bench-still` measures one view, for example the Keep from a plot.

Measured (K4, seed 7, `-bench` on this Mac, median frame, two runs each;
the Mac was busy, so single numbers move by about 1 ms):

| View | Players | Hour | K3 (main) | K4 | Chunks drawn K3 → K4 |
|---|---|---|---|---|---|
| Flying the bench path | 1 | 12 | 7.7, 6.1 ms | 7.7, 7.9 ms | 1305 → 1305 |
| Flying the bench path | 1 | 23 | 8.2, 8.1 ms | 8.2, 6.2 ms | 1305 → 1305 |
| Flying the bench path | 18 | 12 | 8.7, 8.3 ms | 8.7, 8.4 ms | 1764 → 1764 |
| Flying the bench path | 18 | 23 | 9.0, 8.4 ms | 8.5, 8.3 ms | 1764 → 1764 |
| Still, player 1's plot facing the Keep | 18 | 12 | 17.0, 17.5 ms | 13.9, 13.3 ms | 3909 → 2945 |
| Still, player 1's plot facing the Keep | 18 | 23 | 16.5, 15.3 ms | 13.5, 13.7 ms | 3909 → 2945 |

Looking at the Keep from a plot is about 3 ms faster: its outline
replaces 964 chunks. Flying elsewhere does not change. The join is
unchanged (+0 bytes).

With the smooth towers, panels and the hour's light (the day fix, on
main with K11; the Mac was quieter, so every number is lower): flying,
5.5, 5.5 ms (1 player, 12:00), 5.6, 5.4 ms (1, 23:00), 7.4, 7.4 ms (18,
12:00), 7.3, 7.3 ms (18, 23:00); still at player 1's plot, 11.8, 11.7 ms
by day and 11.9, 11.7 ms by night, with the same 2945 chunks drawn. The
far mesh's 238 more triangles cost nothing to measure.

**K5, the Hearthyard (#429).** Built:

![K5: the Hearthyard from over the curtain, by day and by night](images/keep-k5-yard.jpg)

![K5: from the way in, past the hearth, the fountain and the first giant to the great stair and the dungeon arches, by day and by night](images/keep-k5-gate.jpg)

- **The courtyard comes alive** (`internal/keep/yard.go`, the plan's
  `yard`). A paved plaza with the **Hearthyard fountain**: two basins of
  pale stone round a pedestal, and on it **the first giant**, a statue 40
  blocks (20 m) tall holding up a brazier of iron and embers (the
  statues' `pose: "flame"`). The Heart's hearth is before it, on the way
  in from the gate, between four braziers. Flagstone paths with dark
  kerbs join the gate, the plaza, the arches and the houses.
- **18 timber-frame houses** of the keepers' size, for contrast with the
  giants' stone: plaster between timber posts and braces, an upper storey
  that juts out, lit windows, plank floors, a door, roofs of slate or red
  tile with plaster gables, some with chimneys. A chimney stands in the
  middle of a gable, and never the gable with the door in it
  (`House.Stack`; generator 9, #459: five chimneys stood in their own
  doorways before, and a saved world's Heart is stamped again for it).
  A row stands against the
  curtain either side of the gate, and two streets climb the yard's east
  and west sides.
- **The old oak**, 19 m tall with a wide crown, west of the plaza, and
  four smaller trees; market stalls with striped awnings, crates,
  barrels, carts, benches, two wells, garden beds, bushes, 22 lamps and
  12 braziers, so the yard is lit at night.
- **Long blue banners** with a gold ember on the curtain's inner face and
  on the middle ward's terrace face.
- **The dungeon arches** (`arches`): four arches 14 blocks wide and 24
  high cut 16 blocks into the terrace's face, two either side of the
  great stair: a pale frame with a dark keystone, a passage of mossy
  stone with the portcullis's teeth in its head, torches half way along
  and iron doors at the end. The arch of Elemental's Garden is ringed in
  embers. A keeper who walks in sees "Enter" and the dungeon's name on
  the prompt; F opens the dungeon's party page (the Dungeons
  page's Go flow, #326), or, for the end dungeon while it is locked for
  that keeper, the Dungeons page (`cmd/emberkeep/arches.go`,
  `worldgen.Land.KeepArches`). The embers are the same for every keeper:
  blocks are shared, and the lock is each keeper's own. The dungeon's
  name is not carved over the arch: the world has no lettering yet.
- **The quest board** (`board`) at the stair's foot: a board on two
  posts under a little roof, with notices and lanterns. Its daily
  bounties are K10's.
- **The great stair and the keeper stairs**: the middle ward's and the
  citadel's stairs climb in giant steps 4 blocks (2 m) high (a ramp's
  `steps`), with a keeper stair 3 blocks wide at each side, inside the
  parapets, that climbs a block at a time (`keeper`).
- **New blocks**, at the end of the block list with their tiles:
  `Plaster`, `Timber`, `Crate`, `Barrel`, `Chest`, `IronBars` and
  `IronBarsZ` (shaped bars, solid), `MossStone`, `BannerBlue`,
  `Bookshelf` and `StainedGlass` (it glows). K6's insides use the last
  six. Like the Keep's other blocks, they are in the Build Library (#637)
  and are no animal's habitat.
- **The join budget**: busy chunks are now sent packed (chunk form 4,
  below), so the land sends 1.77 MB on join, not 4.37 MB, and the Keep
  is far inside its 25%.
- The protocol is 24 (chunk form 4 and the new blocks). The save form
  does not change: saves keep the runs unpacked, since the save is gzipped
  whole. The plan's version stays 2 (every new field is optional); the
  plan and the generator (5) changed, so a saved world's Keep Rev differs
  and the server makes the Heart again on its next start.

**Measured (K5)** (Apple M3 Max, seed 1, 21 December 2026), main (K3)
against K5:

| | Land for 1 player | Land for 18 players |
|---|---|---|
| Making the world | main 2.95 s, K5 2.31 s (without the Keep 1.73 s: +0.58 s) | main 5.95 s, K5 5.52 s (without 4.53 s) |
| Go memory after making it | main 132 MB, K5 133 MB (without 109 MB: +24 MB, +22%) | main 175 MB, K5 176 MB (without 153 MB: +15%) |
| Chunks kept | main 10 989, K5 11 010 | main 13 959, K5 13 980 |
| Chunk bytes sent to a player joining | main 4.37 MB, K5 1.77 MB (without the Keep, in form 4: 1.66 MB; the Keep +0.11 MB, +7%) | main 5.79 MB, K5 2.41 MB (without 2.30 MB: +5%) |
| Save (gzipped chunks) | main 1.30 MB, K5 1.32 MB (without 1.31 MB) | main 1.80 MB, K5 1.82 MB (without 1.81 MB) |
| Frame time (`-bench 10`, two runs each) | median 8.28 and 8.33 ms on main, 8.33 and 8.26 ms with K5 (the display's 120 frames a second); slowest 1% 16.58 and 17.47 ms, 16.85 and 16.77 ms; chunks drawn a frame 1 306 of 4 219, 1 313 of 4 240 | |

The making times vary by about 0.6 s from run to run on this Mac. The
Keep is now +7% of the bytes sent on joining, +22% of the memory and
under 1% of the save, inside the 25% limits; memory is the closest.
Chunk form 4 packs a chunk's form 3 runs with deflate (the fastest
level) when that is shorter. Packing every chunk of the land for one
player takes about 65 ms on an M3 Max; level 9 would save another 7% for
five times the time. A chunk under 64 bytes is never packed.

**K6, insides and pieces (#430).** Built:

![K6: the Great Hall, by day and by night](images/keep-k6-hall.jpg)

![K6: the gallery under the middle ward, its cells behind iron bars, by day and by night](images/keep-k6-gallery.jpg)

- **The Great Hall** (`furnish: "great"`, `internal/keep/inside.go`): an
  aisle of red cloth from the door to a dais at the north end, two rows
  of pale pillars with dark feet and heads, stained glass in every
  window. On the dais, two giants' thrones between tall braziers and
  banners; four long tables with benches and candles; four iron
  chandeliers of lanterns; a great fireplace in each end wall. K11's
  sun shafts now fall in amber through the stained glass: the game finds
  the windows by the hall's glass (`Hall.Glass`), all 15 as before.
- **The ward buildings**: four stone buildings on the middle ward, the
  houses of the yard built of the Keep's stone (a house's `stone`): the
  barracks (bunks, a weapon rack, armour stands), the armoury (a forge
  and anvil, racks, a cauldron), the library (walls of books, a desk, a
  map table) and the chapel (busts of keepers and a brazier). What fine
  detail draws on them has [its own page](detail-ward-buildings.md).
- **Towers to climb**: the curtain's south-east and south-west corner
  towers and the middle ward's two south towers are hollow, with four
  floors and a keeper's stair 3 blocks wide round the inside of the wall
  that climbs 20 blocks a turn, a block at most from step to step, with
  a keeper's headroom over every step (a tower's `stair`). A door at the
  foot faces north; another opens onto the wall-walk of the curtain or
  the middle ward's wall (`doors`). Lanterns hang under each floor; a
  bell hangs at the top of the south-east tower.
- **The corridors** (`corridors`): from two keeper doors in the middle
  ward's terrace either side of the great stair, passages of dark mossy
  stone lead to the gallery, 160 blocks long under the middle ward, with
  a torch on both walls between every two cells (`Corridor.TorchAt`), and
  the cells behind iron bars either side; every
  third cell has a chest, as set dressing behind its bars (the Keep's
  loot chests are K10's, drawn by the game).
- **The first 20 pieces** (`data/keep/pieces/*.bp`, the plan's `pieces`):
  the giant's throne, the banquet table, the chandelier, a wall of books,
  a weapon rack, an armour stand, a tall brazier, a bunk bed, a pile of
  chests, a stack of barrels, a writing desk, a fireplace, a bell, a
  banner stand, a keeper's bust, a stack of crates, a torch post, a
  cauldron, a forge and anvil, and a map table: 45 placed in the Keep. A
  piece is a workshop room's chunk (`keeptool export`, below); its blocks
  are laid over the Keep's, turned in quarter turns. The pieces' bytes
  are part of the plan's `Rev`, so a changed piece restamps saved
  worlds.
- **`cmd/keeptool export`** writes a keeper's workshop room in a saved
  world as a piece ([Tooling](tooling.md#the-keeps-plan)).
- The protocol and the save form do not change (K5 added the blocks); the
  plan and the generator (6) changed, so a saved world's Keep Rev differs and the server makes
  the Heart again on its next start.

**Measured (K6)** (Apple M3 Max, seed 1, 21 December 2026), K5 against
K6:

| | Land for 1 player | Land for 18 players |
|---|---|---|
| Making the world | K5 2.31 s, K6 2.16 s (within the noise) | K5 5.52 s, K6 4.81 s |
| Go memory after making it | K5 133 MB, K6 133 MB | K5 176 MB, K6 176 MB |
| Chunks kept | K5 11 010, K6 11 016 | K5 13 980, K6 13 986 |
| Chunk bytes sent to a player joining | K5 1.77 MB, K6 1.79 MB (+1%) | K5 2.41 MB, K6 2.43 MB |
| Save (gzipped chunks) | K5 1.32 MB, K6 1.33 MB | K5 1.82 MB, K6 1.82 MB |
| Frame time (`-bench 10`, two runs each, the same hour) | median 5.99 and 6.03 ms with K5, 5.68 and 5.31 ms with K6 (within the noise); slowest 1% 7.48 and 7.23 ms, 8.60 and 7.24 ms; chunks drawn a frame 1 311 of 4 240, 1 316 of 4 250 | |

The first try kept each placed piece's blueprint world in the plan: 29 MB
more memory. The plan now keeps each piece's runs only, read once a file.

**K11, alive (#432).** Built:

![K11: birds round the Spire, sun shafts in the Great Hall, spray at the north waterfall, the east tower's banner](images/keep-k11.jpg)

Every part is drawn by each game on its own, from
`data/keep/alive.json` (see "What makes the Keep alive" in
[Tooling](tooling.md)): nothing more is sent on join (+0 bytes) or saved,
and the protocol and the save form do not change.

- **Birds round the towers.** Four flocks, 76 birds: 32 round the Spire,
  16 round each of the east and west towers and 12 round the gate's west
  drum. Each bird is a dark body with two wings that beat and glide, on
  its own circle and height, and the flock rises and falls slowly. They
  never land. A test holds that each flock's air, at its widest and
  highest and a wingspan round it, is empty in the stamped Keep.
- **The bell at dawn and dusk.** At 6:00 and 18:00 on the land's clock
  the Spire's bell tolls 6 times, one every 2.5 seconds: the flocks wheel
  1.6 times as wide and 18 blocks higher, then settle over three tolls.
  From release 2.4 a sock is on it, and it only thuds, until any keeper of the
  server has done "The Bell That Forgot Its Song" ([Quests](quests.md#order-turns-and-friends)).
- **Sun shafts in the Great Hall.** By day the sun shines through the
  Great Hall's windows on its side: a beam from each window slants down
  across the hall along the sun's light, bright at the window and fading
  60 blocks in. The game finds the hall's 15 windows in the world itself,
  by the hall's glass (`keep.Hall.Glass`); since K6 that is stained glass
  and the beams are amber. They are drawn within 200 blocks of the hall.
- **Spray where the waterfalls land.** White mist rises and spreads where
  each of the three waterfalls meets its pool, and a little at its lip.
- **Banners in the wind.** The banners' cloth sways and ripples in the
  wind from the west: the block shader moves each corner of a banner
  block, so the cloth bends block by block. Red and blue cloth both
  sway (the yard's banners and stalls, K5); cloth laid on stone, as the
  Great Hall's aisle (K6), lies still.

Measured (K11, seed 7, `-bench 10`, median frame, two runs each, against
main; the Mac was busy, so single numbers move by about 1 ms; the bench's
flight looks at the Keep from player 1's start, with the Spire's flock in
view):

| Players | Hour | main (K3) | K11 | Chunks drawn |
|---|---|---|---|---|
| 1 | 12 | 8.3, 5.7 ms | 6.3, 5.8 ms | 1306 → 1305 |
| 1 | 23 | 8.3, 8.0 ms | 7.9, 5.8 ms | 1306 → 1305 |
| 18 | 12 | 9.6, 8.2 ms | 8.2, 7.7 ms | 1764 → 1764 |
| 18 | 23 | 9.8, 8.1 ms | 8.1, 7.9 ms | 1764 → 1764 |
| 18 | 6:03, the bell tolling | 8.0, 8.3 ms | 7.8, 8.1 ms | 1764 → 1764 |

Within the noise: 76 birds are 152 triangles, and the spray and shafts a
few hundred more. The join is unchanged (+0 bytes).

**K9, ward monsters (#443).** Built:

![K9: coming into the Garden Ward, its banner and its creatures with their levels](images/keep-k9-ward.jpg)

![K9: a sproutling's attack telegraphed on the ground under a keeper in the Garden Ward](images/keep-k9-fight.jpg)

- **The wards** (`data/keep/wards.json`, read by `keep.ReadWards`, checked
  by `playground -validate`): six wards with their outlines, floors,
  levels, creatures and spawn points, 40 creatures in all.

  | Ward | Where | Floor (over the Crag) | Levels | Creatures |
  |---|---|---|---|---|
  | Garden Ward | west of the Hearthyard | −3 to 6 | 1 to 3 | 4 sproutlings, 2 mire newts |
  | Barracks Ward | east of the Hearthyard | −3 to 6 | 3 to 5 | 2 sproutlings, 3 cinderhounds, a brambleback |
  | Library Ward | north-west | −3 to 6 | 4 to 7 | 2 mire newts, 3 bloom spitters, a brambleback |
  | Forge Ward | north-east | −3 to 6 | 4 to 7 | 3 cinderhounds, a bloom spitter, 2 bramblebacks |
  | Middle Ward | the middle ward's terrace | 30 to 42 | 5 to 8 | 3 cinderhounds, 2 bloom spitters, 2 bramblebacks, the Bloomwarden (8) |
  | Spire Court | the citadel | 62 to 74 | 8 to 10 | 3 cinderhounds, 2 bloom spitters, 2 bramblebacks, the Drowned Gardener (10) |

- **Waking and sleeping, the caps, interest management, the fall rule,
  strength and XP**: as "Monsters in the open world" above, and "The
  Keep's wards" in [Architecture](architecture.md).
- **In the game** (protocol 25): coming into a ward shows its name and
  enemy levels; down there, the Hearth-Bubble with its rings, and "Hang
  on!"; up in the Hearthyard after a fall, "You woke by the hearth"
  ([UI](ui.md), "Parties").
- **Not built:** fighting mode is not kept out of the Hearthyard
  (decision log); towers, the wall-walk, the Underlake and the Ember
  Root have no wards yet. Drops are K10's (below).

Measured with `EMBERKEEP_WARD_MEASURE=1 go test ./internal/server/ -run
TestMeasureWards -v` on an Apple M3 Max: 18 keepers, two walking in each
ward and six at home, each reporting `Moved` 20 times a second, 20 s
after 3 s to settle. "Filtered" is K9's interest management; "to
everyone" tells every keeper on the land of every creature, as without
it. Bytes are the messages' wire bytes with their 4-byte frames.

| Creatures awake | Tick (mean, slowest 1%) | Server CPU | Bytes a second a keeper, to everyone | Filtered: in a ward | Filtered: at home | Filtered: most |
|---|---|---|---|---|---|---|
| 0 | 0.011 ms, 0.021 ms | under 0.1% of a core | 16.9 KB | 16.9 KB | 16.9 KB | 16.9 KB |
| 10 | 0.013 ms, 0.022 ms | under 0.1% | 22.4 KB | 18.5 KB | 16.9 KB | 20.2 KB |
| 40 | 0.019 ms, 0.031 ms | under 0.1% | 40.0 KB | 24.7 KB | 16.9 KB | 28.2 KB |

The 16.9 KB with no creatures is the 18 keepers' own moves. With 40
awake the filter cuts the creatures' part from 23 KB a second for every
keeper to 8 KB for a keeper in a ward and none for one at home. A tick is
50 ms: the wards take well under 1% of it.

**K7, the caverns (#433).** Built: the great cavern of "The caverns"
above, from `caverns` in `keep.json` version 3 (generator 7). The checks
(`keep.Read`) keep the hall one cavern inside the Crag (see
[Tooling](tooling.md#the-keeps-plan)); tests hold that it changes no
block within 16 of the Crag's top but the wells, nothing past the hall
but the tunnels, that each fall pours over 40 m from a still pocket into
the lake round a glowing core over a plunge pool, that the Root stands
whole under the Spire, that a keeper walks from the Chasm through a
tunnel to the Root's island and up a well to the Hearthyard, that the
caverns' water is at rest, that none of their ember is buried in rock
(the stamp turns ember a later span covered on every side to rock), and
that they add at most 200 000 bytes to send, packed as chunk form 4 packs them (K5, #436).

Measured on an M3 Max, seed 1, main (K4, with K5 and K6; K9 adds no blocks) against K7;
the land without the Keep holds 109 MB and sends 1.66 MB on join:

| | Land for 1 player | Land for 18 players |
|---|---|---|
| Making the world | main 2.98 s, K7 2.82 s (within the noise) | main 7.99 s, K7 5.32 s |
| Go memory after making it | main 133 MB, K7 149 MB (+16 MB; the Keep +37% against the land without it) | main 176 MB, K7 192 MB |
| Chunks that are not one block (32 KB each) | without the caverns 1 206, with them 1 698 (+492, about 15.7 MB) | |
| Chunk bytes sent to a player joining (form 4) | main 1.79 MB, K7 1.97 MB (+176 856 bytes; the Keep +19% against the land without it) | main 2.43 MB, K7 2.60 MB |
| Save (gzipped chunks) | main 1.33 MB, K7 1.45 MB | main 1.82 MB, K7 1.95 MB |
| Faces meshed | main 5.81 M, K7 6.56 M | main 7.31 M, K7 8.06 M |
| The far outline (K4, at most 30 000 triangles) | main 29 876, K7 29 932 (the wells' mouths; the hall is counted as rock) | |
| Frame time (`-bench 10`, two runs each) | The flight (radius 120, block 256; `-bench-low 20`: block 208) passes through the great hall. `-bench` median: main 7.01 and 7.12 ms, K7 4.42 and 4.42 ms; chunks drawn 1 316 and 747 a frame. `-bench-low 20` median: main 4.93 and 4.84 ms, K7 3.35 and 3.31 ms; chunks drawn 978 and 488 | |

Of the bytes sent, packed as form 4: about 38 KB is the hall's outline,
52 KB the stalactites, 14 KB the scree, 14 KB the rough wall, 12 KB the
seams and 13 KB the pillars.

The frame time is lower than main's because the hall is closed: from in
it (`keepHall.hides`), the Keep over its roof and the land past the Chasm
are not drawn, but for the chunks within 64 blocks of a well (the sky and
towers up a well) and the Chasm (seen through the tunnels). From over the
Keep, the client leaves out about 700 of the hall's chunks more than 100
blocks away (`keepRock.hides`). The far outline (K4) counts the rock
round the caverns as rock (`mesh.Outline.Buried`), so the hall, open to
the air by the wells, makes no faces in it.

Memory is over the budget, and the overrun is accepted. After K5 the
land without the Keep holds 109 MB and the Keep 133 MB (+22% of the
25%); K7 adds about 16 MB, to about +37% (149 MB, fine for a Mac mini
server). Every chunk the hall's wall passes through holds 32 KB,
whatever is in it: the prism hall alone took 10.6 MB of it, the rough
wall, dome and features 5 MB more, so no hall this size fits in the
3 MB left as the world stores chunks today. #442 (palette storage for
chunks of few kinds of block, in `internal/world`) is to win it back.

**K8, secrets (#444).** Built:

- **12 hidden rooms** in the walls of the wards and the towers
  (`keep.json` `secrets.rooms`), each with a name, a mossy stone shell, a
  floor of flagstones, two lanterns and its dressing: treasure (chests and
  gold), books, a shrine (embers and banners) or a garden. Each stays
  inside the Keep's stone and under block 511, and a test walks from the
  Hearthyard to every door, lever and key, and into every room.
- **Three ways in**, each with a tell a young keeper can see:
  - **Push**: a wall of cracked stone. F pushes it open for good.
  - **Lever**: a plain stone door, its lever near it (two under a blue
    banner). F at the lever opens the door; F again closes it. The
    lever does not close the door while a keeper is inside, in the
    passage or in the doorway. When two friends pull it within 2 seconds of
    each other, the second pull does not close it again.
  - **Key**: iron bars with a gold lock. F with the right key opens it
    for good; without it, the game says which key opens it.
  - Three doors breathe a draught of mist while they are closed (`mist`).
- **3 keys**, the Gardener's, the Librarian's and the Smith's, each on a
  pale stone in a ward building. F takes it. A key is the keeper's own
  and is kept: each keeper takes their own, the stone keeps the key for
  the next keeper, and a door opened with a key stays open for everyone.
  A key's `sources` list where it lies (`rest`); K10's `loot.json`
  `keys` add chests and creatures, through the server's `giveKey`.
- **Found**: a keeper who walks into a hidden room finds it, once: a
  banner ("Secret found! …"), 25 XP (`xp`), its Codex entry, and a note
  to the keepers near (48 blocks). Taking a key finds its Codex entry.
- **Shared, server-owned state**: which doors are open is the world's
  (saved); which keys a keeper has and which rooms they found are the
  keeper's (saved). Every keeper near sees a door move and gets a toast
  that names who moved it. State is kept by each secret's `id`, not by
  its blocks: a Keep made again (`Restamp`) lays every door closed, then
  the server opens the ones its save names. An id the plan no longer has
  is forgotten, so a removed room never breaks a save.
- **The count**: a room found shows a toast, "Secret found · 3 / 12", with the
  room's name. The keys a keeper holds are in the Codex.
- **The blocks**: Cracked Stone, Lever, Lever (pulled), Gold Key and Gold
  Lock, at the end of the block list.
- The protocol is 26 (the new messages `UseSecret`, `Secrets` and
  `SecretNote`, and the new blocks). The save form is 16 (the open doors,
  and each keeper's keys and found rooms). The plan and the generator (8)
  changed, so a saved world's Keep Rev differs and the server makes the
  Heart again on its next start; its doors stay open.

![The secrets before and after: a cracked wall, a lever under a banner, a locked door of iron bars, a door with mist](images/keep-k8-secrets.jpg)

![Inside two hidden rooms, a key on its stone, and the count as it was before #542](images/keep-k8-inside.jpg)

**Measured (K8)** (Apple M3 Max, the Keep stamped alone, 21 December
2026): the secrets add 2.6 KB (+0.8%) to the Keep's chunk bytes sent on
join and 2.2 KB (+1.3%) to its gzipped save. A keeper's saved finds are
at most 64 ids each. Doors and levers cost nothing a tick: the server
checks them only when a keeper uses one, and finds rooms only when a
keeper moves in the Heart.

**K10, loot and bounties (#451).** Built:

![K10: the quest board's bounties](images/keep-k10-board.jpg)

![K10: a ward's chest, shut and glowing, then opened with its loot](images/keep-k10-chest.jpg)

![K10: a ward creature's drop and a bounty done](images/keep-k10-drop.jpg)

- **Chests** (`data/keep/loot.json`, read by `keep.ReadLoot`, checked by
  `playground -validate`): two in each ward, 12 in all, each keeper's
  own. Each opens once a day for each keeper, from 04:00 server time.
- **Hidden rooms' chests**: each of K8's 12 hidden rooms has a chest of
  its own (by the room's id) on its floor, nearest its middle. It opens
  once for good for each keeper and gives `secret_chest`.
- **Drops**: every keeper in a ward rolls their own when a creature falls,
  by its level's band; a strong one (the Bloomwarden, the Drowned
  Gardener) drops more.
- **Keys** (`loot.json` `keys`, through K8's `giveKey`): each key is also
  in one ward chest at 50% (the Gardener's in `garden_chest_east`, the
  Librarian's in `library_chest_north`, the Smith's in
  `forge_chest_north`) and on its ward's creatures at 3%, so a young
  keeper who never finds the rest still gets it in a few days. A keeper
  who carries the key is not rolled for it.
- **The board** (`data/keep/bounties.json`, `keep.ReadBounties`): 16
  bounties in three groups, three offered a day, the same for everyone;
  take, count, claim; friends in a party near count together.
- **Saved** with each keeper and sent to the game
  (protocol 27); the server owns every chest, count and reward. How it
  works is "The Keep's loot and bounties" in
  [Architecture](architecture.md).
- **In the game:** each keeper's chests drawn shut and glowing or open,
  "F Open chest" beside one, "F Bounties" at the board, the board's
  cards with Take it! and Claim!, and the bounties taken at the top right
  ([UI](ui.md), "The Keep's chests and bounties").

The numbers, by band of creature level (`loot.json`):

| Levels | A creature drops | A strong one | A ward's chest, once a day |
|---|---|---|---|
| 1 and 2 | 1-2 essence, root fibre 40%, a piece 3% | 3-5 essence, 1-2 root fibre, a piece 10% | 30 XP, 4-6 essence, 1-2 root fibre, a piece 60% |
| 3 to 5 | 2-3 essence, root fibre 50%, a piece 5% (15% uncommon) | 4-6 essence, bright sap 50%, a piece 15% (30%) | 45 XP, 6-9 essence, bright sap 50%, a piece 70% (25%) |
| 6 to 8 | 3-4 essence, bright sap 20%, a piece 7% (35%) | 6-9 essence, 1-2 bright sap, a piece 30% (60%) | 60 XP, 9-13 essence, 1-2 bright sap, a piece 80% (50%) |
| 9 and 10 | 4-6 essence, bright sap 30%, a piece 10% (50%) | 9-12 essence, 2-3 bright sap, a piece 50% (80%) | 80 XP, 12-18 essence, 2-3 bright sap, a weapon (70% uncommon) |

A hidden room's chest gives 50 XP, 15-20 essence, 2-3 bright sap and a
piece (60% uncommon), once. A bounty of group 1 gives 150 XP, 10
essence, 4 root fibre and a piece; of group 2 250 XP, 20 essence, 2
bright sap and a piece (40% uncommon); of group 3 400 XP, 30 essence, 3
bright sap and an uncommon weapon. A whole day of the Keep (every ward's
chests, the three bounties and each creature once) gives about 1,900 XP:
short of level 8 (2,850) in a day, past it in two, so a family that comes
back to the Keep reaches the end boss's band of #424 (keeper and weapon
level 9 with an uncommon weapon) over a few days, with the dungeons
besides. A test holds it (`TestADayOfTheKeepFitsTheBossBand`).

### Pieces a player may place

The Build Library's Keep tab offers 19 of the Keep's pieces (`data/keep`)
under "Ready to place" (#637): the banquet table, the giant throne, the
forge and so on. `internal/keep/free.go` lists them.

- A piece has a number, which follows the player's own 100 blueprint slots:
  100 is the first. A build bar and `proto.Stamp` name it by that number. The
  number is saved, so add a piece at the end and never take one out. These 19 must ship
  in the same release as save form 25, and a later one needs a form that no release has
  ([Saved worlds carry forward](architecture.md#saved-worlds-carry-forward-441)).
- The game and the server read the pieces from the same data. No message
  carries one.
- The server holds a piece to the rules of any stamp: the player's own plot
  only, never the road or a zone.
- The armour stand is not one of them, as armour stands are not free. A
  request for a number that is not in the list is refused.
- The cauldron holds a bog pool in place of water, as players place no water.

## Build order (one pull request each)

| Part | What | Needs |
|---|---|---|
| K1 | **Built (#383).** **Format and tools.** `keep.json` v1 reader and checks; `internal/keep` with walls, towers and halls in plain stone; `Rev` and the re-stamp on start; `cmd/keeptool plan`; tests: the same plan gives the same blocks, everything stays in the Heart and under block 511; the cost measured | #368 parts 2 and 4 |
| K2 | **Built (#419).** **The structure.** `keep.json` v2 (bases, terraces, ledges, ramps, statues); three climbing rings; the Chasm and its mist; the Causeway, the switchbacks and three gatehouses; the guardians; sky bridges; the Rise, the Heartwood, the paved Rim Road; the Heart's hearth in the Hearthyard | K1 |
| K3 | **Built (#420).** **The shell.** The new blocks, steep roofs and turrets, crenels, lit window slits, buttresses, ivy, the rocky cliff with ember veins, the Heartfire's crown, banners | K2 |
| K4 | **Built (#431).** **The far view and the Heartfire.** The Keep as a far piece (the mechanism, the fog curve and the beacon are built in #368 part 6), its triangle budget, the Heartfire's night | K3 |
| K5 | **Built (#429).** **The Hearthyard.** The dungeon arches (walk in to start a dungeon), the quest board (its bounties are K10's), the great stair and keeper stairs | K3 |
| K6 | **Built (#430).** **Insides and pieces.** The Great Hall, the ward buildings, tower floors, stairs and walkways; `cmd/keeptool export`; the first 20 pieces | K3 |
| K7 | **Built (#433).** **The caverns.** One great hall in the Crag under the Keep: the Underlake, three waterfalls from the roof, the Ember Root, the causeway, two tunnels from the Chasm and two wells from the Hearthyard | K2, #368 part 7 |
| K8 | **Built (#444).** **Secrets.** Levers, doors, keys, hidden rooms, Codex entries | K6 |
| K9 | **Built (#443).** **Ward monsters.** Waking and sleeping wards, spawns by level, the fall rule, scaling, interest management | K6, #367 part 2 |
| K10 | **Built (#451).** **Loot and bounties.** Each keeper's chests, drops, the bounty board, `data/keep/bounties.json` | K9 |
| K11 | **Built (#432).** **Alive.** Birds, bells, light shafts, waterfall spray, banners in the wind | K3 |
| Later | The world boss on the battlements; the dragon | K9 |

Each part updates this file (its section says "Built"), design.md, and
`docs/playtest.md` with what to try.

## Open

- Whether traders live in the Hearthyard, and what they sell.
- The look of the Keep: K3 chose the stone colours, plain red banners and
  the statues' pale stone; the banners' sign and any change are the
  design lead's (concept art is not part of this spec).
- Whether a keeper can fall from the Spire (today a fall does no harm).

## Decision log

- K8 (#444), engineering's calls with design out (FYI on #369):
  - A lever door toggles and stays as it is left, instead of closing
    after 60 s: a young keeper is never shut in or raced, and a lever
    refuses to close a door on a keeper inside.
  - Keys are each keeper's own and kept, and the rest keeps its key for
    the next keeper: no keeper takes a key away from a friend, and a door
    opened with a key stays open for everyone.
  - A third way in, the cracked wall a keeper pushes: the easiest secret,
    for the youngest keepers.
  - 12 rooms, not about 24: each with its own tell and dressing, inside
    the join budget. More come with the caverns and later parts.
  - 25 XP once a room for each keeper; chests in the rooms are set
    dressing until K10.

- K4 (#431), engineering's calls with design out (FYI on #369):
  - The far piece is round, the columns of chunks within the Crag's
    reach, not a square box: a box's corners would take in the
    Heartwood and the Rise, whose trees and ground the coarse outline
    draws badly.
  - It starts at block 224, not at the Chasm's floor: the cliff under 224
    is below the land seen from the plots, and starting there keeps the
    outline under its 30,000 triangles (from 192 it has about 31,000).
  - The lighter fog is a zone round the Keep in the shader, for its
    chunks and its outline alike, not a fog of the outline alone: with
    the outline's own fog the cliff's chunks under it took the air's fog,
    a seam across the cliff.
  - The flame is depth tested, the glow in the air over it is not: light
    in the night air shows over the tower or hill that hides a fire.
  - The far lights are squares on the outline's cells, not a sprite per
    window: about 6,000 squares in one mesh, drawn only by night.
  - The first K4 made the Keep a dark, flat lump by day (coordinator's
    review): its cells lost the cones' points and made the towers fat,
    took the look of the stone inside, not the roofs, had a fixed shade
    and no haze. The towers with cones are now drawn smooth from the
    plan, with their banners and window slits; the cells take the look of
    their surface; the faces take the hour's light; and the lighter fog
    is for the night only. Cells of 2 blocks were tried and rejected:
    121,000 triangles, four times the budget.
  - K5 and K6 put the Hearthyard, the ward buildings and the gallery on
    the Crag: the far mesh grew to 32,002 triangles. It was brought back
    under 30,000 (29,876) with cuts not seen from the plots, not with a
    higher budget: closed rooms filled (−400), moss and paving in the
    stone's look (−550), pointed iron spikes (−348), no underside under a
    turret's cone of eaves a block wide (−580), and 12 sides on the
    towers narrower than 16 blocks (−248). Cells needing 60% opaque
    blocks were tried and rejected: the giants at the gate lost their
    arms.
  - By day the air's fog, not the 45% of "The far view" item 2: the Keep
    takes about 60% of the haze's colour from player 1's plot by day,
    as K3 did, and stays readable; at night it keeps the lighter fog.
- Codex tiebreak (2026-12-20): a hybrid build, a generator from
  `keep.json` for the shell plus authored one-chunk pieces — the
  generator gives deterministic re-stamping and agent iteration at castle
  scale, and the existing chunk blueprints give authored detail without a
  new whole-structure format.
- K1 (#383): a plain Crag is stamped in K1, not K2, so the Keep stands
  at its real height from the first build and later parts dress it
  rather than move it. Positions in the plan are on a grid whose middle
  is the corner of four columns, the Heart's middle, so the shapes are
  whole-number maths and symmetric. The Keep's Rev in the save includes
  which of the Keep's columns are the Heart's, so a grown Heart re-stamps
  saved worlds. The reader does not know the Heart's shape; the land
  checks the plan against its own Heart (coordinator's change to half-width
  hexagons).
- K10 (#451), engineering's calls with design out (FYI on #369). Codex
  tiebreak (21 December 2026):
  - A creature's drop is rolled for every keeper in its ward, not only
    for those who hit it: as the ward's XP and a dungeon's loot, and a
    keeper who heals their friends with the Ember Censer, or a young one
    who seldom lands a hit, is never left out.
  - The board offers the same three bounties to every keeper on the
    server that day, one of each group, not each keeper their own: a
    family chases the same goals together and shares the counting.
  - A bounty is taken at the board, counted on the HUD and claimed back
    at the board with one big button: the spec's take, count and hand
    in, and coming back to claim makes the reward a moment.
  - A chest in each hidden room opens once for good with a sure piece,
    and two chests in each ward fill again each day: secrets stay worth
    finding, and coming back each day is progress.
  - The chests are in `loot.json`, not `keep.json`, and are not blocks:
    the game draws each chest shut or open for each keeper alone, so a
    brother's open chest still shows shut to his sister. Tuning a chest
    does not stamp the Keep again.
  - The day starts at 04:00 server time, in `bounties.json`; the wards'
    chests fill again then too.
- K9 (#443), engineering's calls with design out (FYI on #369). Codex
  tiebreak (21 December 2026):
  - The wards are in their own file, `data/keep/wards.json`, not in
    `keep.json`: tuning a monster does not change the Keep's Rev, so no
    saved world is stamped again for it.
  - K5's Hearthyard fills the south of the ground inside the curtain, so
    the four lower wards are west (Garden), east (Barracks), north-west
    (Library) and north-east (Forge), and the two rings above are wards:
    the Middle Ward (5 to 8) and the citadel as the Spire Court (8 to 10).
    Height means difficulty.
  - The fall rule: alone, a downed keeper wakes in the Hearthyard after
    3 s; with another keeper up in the ward, after 8 s if nobody helps.
    Replaced on 25 December 2026 by the Hearth-Bubble (#609, above).
  - Fighting mode stays allowed in the Hearthyard (above).
  - A creature's strength is its level's Spring dungeon band, not new
    numbers: one place to tune.
  - A keeper's health was whole again 10 s after leaving every ward. Replaced
    by the rest of #670 on 26 December 2026. Every keeper in the ward gets the enemy XP.
  - A ward wakes at 16 blocks and its creatures are sent within 48: a
    keeper sees them come out as they arrive, and nobody farther away
    pays for them.
- K6 (#430), engineering's calls with design out (FYI on #369):
  Codex tiebreak (21 December 2026):
  - Pieces are files in `data/keep/pieces`, made in the workshop and
    taken with `keeptool export`, read once a file into runs, and hashed
    into `Rev`; not blocks written out in `keep.json`.
  - Four towers are hollow and climbable now; the others stay solid, so
    the bytes and room are kept for K8's secrets and K9's wards.
  - Glowing stained glass, with no light shafts built of blocks: blocks
    would read as solid columns. K11 (merged first) draws the shafts; they
    follow the hall's glass and are amber through it.
  - The first 20 pieces were written by a one-off program, not
    committed: the pieces are the data, and new ones come from the
    workshop.
  - The corridors have their own keeper doors: the arches stay the way
    into the dungeons (F to enter).
- K5 (#429), engineering's calls with design out (FYI on #369). Codex
  tiebreak (21 December 2026):
  - Find the join bytes by packing chunks (chunk form 4), not by sending
    the Keep only near a keeper or trimming it: it frees the most for the
    least risk, and every chunk sent gains, not only the Keep's. Saves
    stay in form 3, as the save is gzipped whole.
  - An arch offers its dungeon on the prompt, as the hearth and the
    Sparring ring do; walking in does not open a menu by itself, which
    would surprise a young keeper walking past.
  - A keeper in the Heart when the Keep is made again goes to the
    Hearthyard, not home: K1 said so, and it is the shared place to be.
  - The hearth moved from 160 to 172 blocks south of the middle, so a
    keeper through the gate sees the hearth, then the fountain and the
    giant, then the great stair.
  - The Hearthyard is not the same east and west (an old oak, stalls,
    houses of different sizes); the mirror test holds only the shell.
- K2 (#419), engineering's calls with design out (FYI on #369):
  - Two switchback roads, east and west, mirror images, not one: the plan
    stays symmetric (a test), and two climbs read grander from the
    Causeway.
  - The Chasm's floor at block 160, the top of the rock under the land,
    not 120: below it the rock is stored as plain stone chunks, so the
    Chasm costs little, and the Keep's stamp starts there.
  - The corner towers lowered from 140 to 96 over the Crag so the
    silhouette climbs ring by ring to the Spire.
  - The reveal from the Rise: with a 60 m cliff, the Crag's edge hides
    the Spire from a crest 110 blocks from the cliff (40° up). The test
    holds that the land never hides the Keep and its towers stand at
    least 50 m over the Crag from every crest; five wall towers were
    added for the roads that face a flat side of the curtain.
- K3 (#420), engineering's calls with design out (FYI on #369):
  - The look is worked out from each block's place, not authored: the
    same either side of the mirror and free to re-stamp. Shades and ivy
    only on faces, so the inside of a wall stays one block and cheap to
    send.
  - Slate on the outer rings, red tile on the citadel and the Spire's
    cluster, so the colour climbs to the middle with the rings.
  - The Crag's shape is spent first, the stone's shades last: the stone
    varies inside each block's picture, not from block to block, which
    sends nothing more. Per-block shades (one stone in 8) cost 0.09 MB,
    random dark scree 0.33 MB, a second, finer layer of noise on the
    cliff 0.08 MB and dark layers in the cliff 0.02 MB; all were dropped,
    and the scree made smaller, to keep inside 25%.
  - The gate drums have steep cones, not flat tops: close up, the small
    turrets' cones on a flat top looked like stepped pyramids.
  - The waterfalls fall into pools, not a lake: water over the whole
    Chasm's floor cost 0.04 MB, and the darker mist gives the depth.
  - No turrets on the Spire: they would rise past block 510. Its crown
    and four banners mark it instead.
  - Lanterns on the roads' parapets, so the climb is lit at night.
- K11 (#432), engineering's calls with design out (FYI on #369):
  - The birds are flight-only: they circle in the air round the towers
    and never perch, so the Keep stays no animal's home (K1/K3).
  - The bell is its timing and what it does to the flocks, no object
    and no sound yet. Codex tiebreak: A, timing and effect now, the bell
    in K6's chamber, its sound with audio. A bell on the Spire's top
    would stand where the Heartfire burns, and leaving it out loses the
    dawn and dusk the bell marks.
  - The banners sway in the block shader, not as separate cloth: they
    stay the Keep's blocks, sent and lit as before. Their faces are never
    joined, so a banner many blocks tall bends.
  - The shafts are drawn near the hall only, as light added to the
    picture, not lit into the world: the hall's light stays the world's.
  - All the numbers are in a data file, checked against the plan, so
    design can tune them without code.

- K7 (#433), engineering's calls with design out (FYI on #369):
  - One great hall, not four levels one under another: a 64 m hall with
    falls from its roof is the wonder #369 asks for, and a hall in
    layers on the chunks' lines is cheap to send. The fallen statue and
    the flooded rooms of the Sunken Halls, and an Ember Root deeper than
    the lake, are not built.
  - The hall's floor at block 160, the Chasm's floor, so the tunnels from
    the Chasm are flat; the lake under it from 128.
  - The ways in are two tunnels from the Chasm (north-east and
    north-west, by the north waterfall) and two square wells in the
    Hearthyard, not one round well, a Garden Ward stair and a hidden way
    from the Library Ward: the wards are not built yet, and round wells
    cost six times as much to send. K6 and K8 may add more ways in.
  - The falls in the hall stand under the Chasm's falls (north, east,
    west), so the water seems to run on down through the rock.
  - The first hall (prism layers on the chunks' lines, dark, stalactites
    cut) was not a wonder: near-black, regular like a building, its
    falls dark blue on dark rock. Chunk form 4 (K5, #436) packs rough
    rock small, so the hall became a natural cavern (rough bands,
    ledges, a dome, arches, bulging pillars, stalactites, scree and
    stalagmites), lit to show its size (a warm light in the hall and a
    far warm haze, client side, at every hour), with white falls, spray
    and plunge pools. The light is the client's, not more lamp blocks:
    lamp blocks cost bytes and memory, and a hall this size needs light
    everywhere.
- The Keep's middle is the Heart's middle; the gate faces south; the
  curtain is a flat-top hexagon so its corners point at the Heart's
  notches and leave room for the Rim Road (geometry, this spec).
