# The Keep

**Status: part K1 built (#383): the format, the tools and the plain
stone shell; the rest is a design spec, not built.** Issue #372, part 1
of the Keep epic #369. See "Built so far" below for what K1 does. Design and content leads were out; the calls here were made by
engineering with a Codex tiebreak (recorded at the end), for design to
review. It assumes the bigger world of #368, being built alongside: a world
512 blocks tall (0.5 m blocks), the ground surface at about block 192, about
96 m of rock under it, and a Heart of 37 small hexagons (the centre and
rings 1 to 3, hexagons of 1.25 acres, `hexgrid.HeartRings`). Players'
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
| The Chasm round the Crag: width / floor | 48 wide, floor y 120 | 24 wide, 94 deep from the Crag top | |
| Curtain wall: height above the Crag / thickness / wall-walk | 60 (top y 368) / 10 / 6 wide | 30 / 5 / 3 | 20× |
| Curtain wall: shape | a flat-top hexagon, 400 flat to flat, 462 corner to corner | 200 / 231 | |
| Footprint, towers included | about 500 across | about 250 | |
| Six corner towers: diameter / top of the stone / roof peak | 40 / y 448 / y 474 | 20 / 130 m above the land / 143 m | 87× |
| Gatehouse: two drum towers | 36 across, top y 408 | 18, 50 m above the Crag | |
| The gate | 20 wide × 36 high | 10 × 18 | 12× |
| The Great Hall: outside / walls / roof ridge | 160 × 96, walls to y 388, ridge y 416 | 80 × 48, 40 m, 54 m over the Crag | |
| The Great Hall: inside height | 60 | 30 | 20× |
| The Spire (the highest tower): diameter / top of the stone | 56 / y 507, its battlements to y 511 (the last block 510) | 28 / **161.5 m above the land** | 108× |
| The Heartfire on the Spire: flame top | y 511, the top block of the world | about 162 m above the land | 108× |
| The Causeway: width / length | 12 / 200 (gate to land) | 6 / 100 | |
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
   ridge (ground + 12) and comes out of the trees on its crest. From there
   the land falls away to the Chasm and **the whole Keep appears at once**:
   from the crest, 120 to 200 blocks from the curtain, the Spire's top is
   30° to 40° above the eye. Nothing is built on the Rise that could
   hide the Keep; trees stop 6 blocks before the crest.
3. **The Rim Road.** A paved ring road along the Chasm's edge (radius 322,
   6 wide). Every road from a plot ends on it (the road rule changes for
   the Heart: roads end at the Rim Road, not the Heart's middle). It leads
   round to the Causeway. **Built in #368 part 4** as a dirt road
   (`worldgen.RimRoad`), with a straight road in from each plot
   and a dirt path on the Causeway's line from the Rim Road to the heart's
   hearth; K2 paves it and replaces the path with the Causeway.
4. **The Chasm.** 48 blocks wide and down to block 120, with mist in it
   (a white fog volume, thickest below the Crag top − 60). Three
   waterfalls pour from the Crag's cliffs into it and on into the caverns.
5. **The Causeway.** On the south, from the Rise at z +400 (y 204) to the
   gate at z +200, 12 blocks wide on giant arches. It is level at the Crag
   top (y 308) over the Chasm and the Crag's edge. **To re-plan in K2:**
   with the Crag 120 blocks over the land (K1, 21 December 2026) the
   Causeway must climb about 104 blocks, not 28, so 90 blocks on land are
   too few for steps of 1 block; K2 chooses a longer ramp, switchbacks or
   a stair with a keeper stair beside it. Statues of giants on both
   sides over the Chasm. Banners on poles every 24 blocks.
6. **The Gatehouse.** Two drum towers and the gate, 36 blocks high, with
   the portcullis up. Inside: the gate passage, 40 blocks long.
7. **The Hearthyard** (safe, enemy level 0). The courtyard behind the
   gate, 160 × 135 blocks, open to the sky. In it:
   - **The dungeon gates**: four great arches, two on each side (the three
     Spring solo dungeons and Elemental's Garden), each with its name over
     it. Walking into an arch asks to start that dungeon, as the Tab
     Guide's Go does today (`internal/server/dungeon.go:156-187`); the
     Guide stays as a shortcut. The end dungeon's arch is sealed by
     embers until the solo dungeons are cleared (`EndOpen`).
   - **The quest board** at the foot of the Great Hall's stair: the daily
     bounties.
   - **The Heart's hearth** moves here, to the middle of the yard (today
     it is at the Heart's middle, `land.go:317-331`, which is now inside
     the Great Hall).
   - Room for traders later.
   - The great stair to the Great Hall's door: giant steps with a keeper
     stair at each side.
8. **The wards.** The ground inside the curtain round the Hall and the
   yard, each its own place with its own monsters and secrets:
   - **Garden Ward** (south-west): an overgrown cloister and herb gardens.
   - **Barracks Ward** (south-east): giant bunk halls, the armoury, a
     drill yard.
   - **Library Ward** (north-west): stacks of giant books, reading towers,
     the most secrets.
   - **Forge Ward** (north-east): the giants' smithy, cold furnaces,
     chains and cranes.
   - **Spire Court** (north): the Spire's foot, the bell tower stair.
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
28 blocks tall: the **Heartfire Beacon**. It is not the Heartfire itself,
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
the Crag, below its cliff. No animal is placed on the Keep itself: it is
all stone, which is no animal's habitat, and birds perch only on trees and
on what players build. The test `TestAnimalsLiveRoundTheKeepAndNeverOnIt`
holds both. Its crows and flocks are the start of the towers' birds; a
perch on the towers is for a later part.

## The caverns

Under the Crag, in the deep rock of #368. They belong to the Keep (nobody
edits them) and are entered from inside the Keep: the Hearthyard's great
well (a spiral keeper stair round its shaft), a stair in the Garden Ward,
and a hidden way from the Library Ward.

| Level | Depth (block y) | What it is |
|---|---|---|
| The Upper Caves | 200 down to 170 | Wet caves and roots; the waterfalls' noise |
| The Sunken Halls | 170 down to 140 | The ruins of the giants' first hall: pillars, a fallen statue, flooded rooms |
| The Underlake | the lake's face at 120, caves round it from 150 | A lake 400 blocks across under the Crag; the three waterfalls fall into it from the Chasm; islands and a ruined bridge |
| The Ember Root | 110 down to 70 | Under the Spire: a glowing seam of ember rock, the deepest and hardest place |

## What is inside

### Enemy levels by height and depth

Monsters have enemy levels (#367 part 2: −15% harm for each level the
enemy is above the keeper, never below 25%). The Keep gets harder the
higher or deeper a keeper goes, so the way up and the way down are the
grind:

| Place | Enemy levels |
|---|---|
| Hearthyard | 0: safe, no monsters ever |
| Garden Ward, Upper Caves | 1 to 3 |
| Barracks Ward, curtain wall-walk | 3 to 5 |
| Library Ward, Forge Ward, Sunken Halls | 4 to 7 |
| Corner towers (rising floor by floor) | 5 to 8 |
| The Underlake | 7 to 9 |
| The Spire (rising) | 8 to 10 |
| The Ember Root, the Spire's battlements | 10 |

The monsters are the Spring creatures (`data/dungeons/spring.json:102-109`)
at first, with new kinds as tiers arrive. Each ward's kinds, levels and
counts are in `data/keep/keep.json`.

### Monsters in the open world (answers to #369's questions)

- **How many.** At most **40 creatures awake** in the Keep at once, at
  most 10 in one ward. A ward wakes when a keeper enters its bounds and
  sleeps 30 s after the last keeper leaves (its creatures are removed and
  come back when it wakes). A creature defeated in an awake ward comes
  back after 3 minutes. Roadmap milestone 6 (open-world monsters) is built
  here. Today creatures think only inside a Sparring or dungeon run
  (`Server.think` and `thinkRun`, `internal/server/brain.go:187,199`), and
  the targeting, `mayHurt` (`internal/server/weapons.go:172`) and player
  harm (`Server.harm`, `internal/server/spar.go:512`) paths all need the
  keeper to be in that run. So an awake ward is a new kind of run in the
  main world: its members are the keepers inside its bounds (joining and
  leaving as they walk in and out), and `think`, `mayHurt` and `harm`
  treat it like a dungeon run. Part K9 adds it, with a test that a Keep
  creature targets, moves, telegraphs and harms a keeper in its ward.
- **Scaling.** When a ward wakes, its creatures' health is multiplied by
  1 + 0.5 × (keepers in the ward − 1), at most 4 keepers counted, as a
  dungeon's `party_health` does. It does not change while they live.
- **When a keeper falls.** As in a dungeon: they are downed, and a friend
  who stands close for 3 s helps them up (`internal/server/downed.go`).
  Alone (or if nobody comes in 8 s), they wake in the Hearthyard by the
  hearth with full health. Nothing is lost. A ward with no keeper in it
  for 10 s heals its creatures to full.
- **Fighting mode** is allowed everywhere in the Keep except the Hearthyard.
  No carving anywhere in the Keep (the Heart is never carved, design.md
  "Combat").

### Secrets

- **Hidden rooms**: behind false walls opened by a lever, under the
  Underlake's islands, at the top of the bell stair. About 24 in the
  first build.
- **Keys**: a key is found in one ward and opens a door in another (a
  ward's own chest, a tower's top room). A key is a keeper's own and is
  kept when they leave.
- **Levers** open doors and bridges. The server moves the blocks for
  everyone; a secret door stays open for 60 s, then closes again.
- **Codex entries** for each secret room and each ward found
  (`data/codex/places.json`).
- Some secrets open only at a later tier (a door sealed with frost until
  the Winter tier, say).

### Loot for each keeper

- Chests are the Keep's own things, named in `keep.json`. Each keeper
  opens each chest for themself; the server keeps which chests a keeper
  has opened in their saved character. A ward chest fills again for that
  keeper each day (04:00 server time); a secret chest opens once for good.
- A creature's drops are rolled for each keeper who hit it, as each
  keeper's own, so nobody fights over them.

### Daily bounties

The quest board in the Hearthyard offers each keeper three bounties a day,
from `data/keep/bounties.json`: "Defeat 10 creatures in the Garden Ward",
"Find a hidden room", "Ring the Spire's bell", "Clear a corner tower's top
room". A bounty gives XP and ember essence; the pool, the amounts and the
reset time are in the data. They reset at 04:00 server time.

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

- **`data/keep/keep.json`** (version 1, read with `strictjson` like every
  data file, listed in `docs/tooling.md`). All positions are blocks
  relative to the Keep's middle at the Crag top (x east, y up, z south),
  which is anchored at the same world height in every world. Sections:
  - `crag`: radius, height over the lowest land height, cliff roughness,
    waterfall places.
  - `chasm`: inner and outer radius, floor y, mist.
  - `causeway`: from, to, width, arch spacing, statue sockets.
  - `walls`: a closed list of points, height, thickness, wall-walk width,
    crenel size.
  - `towers`: middle, radius, height, roof (cone, flat, brazier), floor
    heights, stair kind.
  - `halls`: box, inside height, roof, windows (width, height, spacing).
  - `stairs`: giant or keeper, from, to, width.
  - `caverns`: chambers (ellipsoids), tunnels (capsules), the lake's face,
    waterfalls.
  - `wards`: name, bounds (a list of points and a y range), enemy levels
    min and max, creature kinds and counts, most awake.
  - `pieces`: piece name, position, turn (0, 90, 180, 270).
  - `things`: chests (id, kind daily or secret), levers (id, the blocks
    they open), doors, keys, the quest board, the dungeon arches (which
    dungeon), the hearth, the Heartfire, banners, bells.
  - The reader checks: everything under block 511 (the land checks that
    everything is inside the Heart, with the Land's own test of the Heart); ids unique; every lever's door exists; every ward's
    creature kind exists in the tier's data; wards do not overlap; the
    Hearthyard has no creatures.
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
  (`internal/world/block.go:14-27`) with their tiles: keep stone (pale
  grey ashlar), keep stone dark, worn floor stone, roof slate, iron (the
  gate, bars, the brazier), giant timber. Windows are open arches in the
  first build (no glass).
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
detail system yet (#192). **The general mechanism is built** (#368 part
6, docs/architecture.md "The far view"): a far piece with an outline in
4-block cells drawn past 256 blocks instead of its chunks, its own fog
curve (`keepFog`, 45% at 1200 blocks), and a beacon that fog does not
dim, at least 8 pixels tall. K4 gives it the Keep's box, the triangle
budget check and the Heartfire's night cycle.

1. **The silhouette.** The client builds a coarse mesh of the Keep's
   outside from the same plan: cells of 4 blocks (2 m), outside faces only,
   at most 30,000 triangles. Past 256 blocks from the camera it is drawn
   instead of the Keep's own chunks (which are then not drawn), so the
   Keep costs little far away.
2. **Fog never hides it.** The Keep and its silhouette take at most 45% of
   the fog colour at 1200 blocks (their own fog curve), so the towers read
   against the sky from the farthest plot. The rest of the land keeps the
   fog of #368.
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
  in `docs/architecture.md`.
- **Creatures**: at most 40 awake (above); wards asleep cost nothing.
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
  corner towers' stone 130 m, the curtain's wall-walk 30 m over the Crag,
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
  and which of the Keep's columns are the Heart's (save form 14). When a
  world is loaded and its Rev is not the game's (a world of form 12 or 13,
  saved before the Keep, has none), the server makes the Heart again as
  the land makes it now, the Keep included (`worldgen.Land.Restamp`), and
  moves any keeper standing in or overlapping the Heart to where they
  first stood on their own land (to the Hearthyard once it exists, K5).
  A test fails when the stamped blocks of the shipped plan change and the
  generator's version does not.
- The Keep fills the middle of the Heart of 37 hexagons: the largest
  circle inside the Heart has a radius of about 441 blocks, the Crag's is
  262, and the Rim Road (`worldgen.RimRoad`, 322) goes round it with the
  land of the Heart between. K2's Chasm (outer edge 310) fits between the
  Crag and the Rim Road.
- The Heart's hearth is not built while the Keep stands on it; it comes
  back in the Hearthyard with K2. The roads from the plots end on the Rim
  Road as #368 laid them; the path from the Rim Road to the heart's hearth
  ends at the foot of the Crag until K2's Causeway.
- Nobody can change a block of the Keep: the Heart is nobody's
  (`worldgen.Land.MayEdit`), and a test holds it.
- `go run ./cmd/keeptool plan -out keep.png` reads the plan with the
  game's reader (or `-file` another plan) and draws it from above and from
  the south, one pixel a block, as it is stamped on the lowest land.
- **Not in the format yet: tiers.** `keep.json` v1 puts every part on one
  floor, the Crag's top. It has no height of its own for a part and no
  terraces, so it cannot say "a middle ward raised over the Hearthyard"
  or "an inner citadel on higher ground". A later part adds a `base`
  (height over the Crag's top) to walls, towers and halls, and a
  `terraces` section of raised platforms with their retaining walls; the
  reader would check each part stands on stone. Climbing rings, sky
  bridges, statues and new roofs are K2 and K3 (Tyson, #369).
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

## Build order (one pull request each)

| Part | What | Needs |
|---|---|---|
| K1 | **Built (#383).** **Format and tools.** `keep.json` v1 reader and checks; `internal/keep` with walls, towers and halls in plain stone; `Rev` and the re-stamp on start; `cmd/keeptool plan`; tests: the same plan gives the same blocks, everything stays in the Heart and under block 511; the cost measured | #368 parts 2 and 4 |
| K2 | **The land.** The Crag, the Chasm and its mist, the Causeway, the Rise, the Heartwood, paving the Rim Road (laid, with the road rule for the Heart, in #368 part 4); the Heart's hearth moves to the Hearthyard | K1 |
| K3 | **The shell.** Curtain wall, six towers, Gatehouse, Great Hall and Spire outsides, roofs, the new blocks, banners | K1 |
| K4 | **The far view and the Heartfire.** The Keep as a far piece (the mechanism, the fog curve and the beacon are built in #368 part 6), its triangle budget, the Heartfire's night | K3 |
| K5 | **The Hearthyard.** The dungeon arches (walk in to start a dungeon), the quest board (a stub until K10), the great stair and keeper stairs | K3 |
| K6 | **Insides and pieces.** The Great Hall, the ward buildings, tower floors, stairs and walkways; `cmd/keeptool export`; the first 20 pieces | K3 |
| K7 | **The caverns.** Upper Caves, Sunken Halls, Underlake, the waterfalls, the Ember Root | K2, #368 part 7 |
| K8 | **Secrets.** Levers, doors, keys, hidden rooms, Codex entries | K6 |
| K9 | **Ward monsters.** Waking and sleeping wards, spawns by level, the fall rule, scaling | K6, #367 part 2 |
| K10 | **Loot and bounties.** Each keeper's chests, drops, the bounty board, `data/keep/bounties.json` | K9 |
| K11 | **Alive.** Birds, bells, light shafts, waterfall spray, banners in the wind | K3 |
| Later | The world boss on the battlements; the dragon | K9 |

Each part updates this file (its section says "Built"), design.md, and
`docs/playtest.md` with what to try.

## Open

- The lore words for the giants and the Heartfire (content lead).
- Whether traders live in the Hearthyard, and what they sell.
- The look of the Keep: stone colours, the banners' sign, the giants'
  statues (design lead; concept art is not part of this spec).
- Whether a keeper can fall from the Spire (today a fall does no harm).

## Decision log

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
- The Keep's middle is the Heart's middle; the gate faces south; the
  curtain is a flat-top hexagon so its corners point at the Heart's
  notches and leave room for the Rim Road (geometry, this spec).
