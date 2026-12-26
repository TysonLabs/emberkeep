# Architecture

Technical decisions made so far, with the reason for each. Sections marked
**Planned** describe intent; nothing in them is built yet. The
[roadmap](roadmap.md) says what exists.

## Decisions

| Area | Decision | Reason |
|---|---|---|
| Language | Go for both client and server | One language, shared world and protocol code, and strong server tooling |
| Shape | Authoritative server, native client | The server owns world state, combat, and loot; this also blocks cheating |
| Single player | The client runs the server in-process | One code path for single player and multiplayer |
| Block size | 0.5 m | Visibly less blocky than 1 m blocks for 8× the data; 0.25 m would cost 64× |
| Textures | 32×32 pixels per block face, in one atlas | The target look; point-filtered so pixels stay crisp |
| Chunk size | 32×32×32 blocks (a 16 m cube) | Small enough to mesh and send quickly |
| World size | A fixed box of 896 m × 896 m and 256 m tall (56 × 16 × 56 chunks), which holds the Heart (37 hexagons of 1.25 acres: the middle and rings 1 to 3), the players' ring 4, and the fogged ring 5. The land's surface is about 96 m up, on 80 m of solid rock, with about 160 m of sky over it. Only land that is placed takes memory, and a chunk that is all one block, as the deep rock is, takes a few bytes | Room for a Heart of 37 hexagons with the Keep in it, 18 players' hexagons round it, and the fogged land round them, and height for a Keep with towers of 120 to 150 m over the Heart and caverns in the rock (#368). Measured on an M3 Max (#368, seed 1, 18 players, with the caverns): 12,537 chunks, 155 MB of Go memory, made in 3.7 s; the save is 1.9 MB and a join sends 6.0 MB. Growing past that needs land that loads and unloads by distance |
| Client library | `raylib-go` to start | Window, input, textures, and audio through a small API with no editor |
| Group size | Alone or in a party of up to 4; a server holds a few parties at most | A massive online world is out of scope |

## Units

- One block is 0.5 m. World positions in code are in **blocks** unless a name
  says metres.
- A chunk is 32 blocks per side. A chunk coordinate is a block coordinate
  divided by 32, rounded down.
- The world is 1792 × 512 × 1792 blocks. X and Z are level; Y is up. The
  middle of the Heart is at the middle of the world, (896, 896). +Z is
  south: the Map has north up.
- The land stands on rock `worldgen.Lift` (160) blocks deep, so its
  surface is about 194 blocks up and the water at 186
  (`worldgen.WaterLevel`). Under Lift is stone, with the caverns carved
  in it under the plots and the fogged land. The world was
  128 blocks tall, with the land on its floor, until #368: the land kept
  its shape and moved up.
- The box was 1536 blocks across at first, then 2240, and 1792 since #368
  made the hexagons smaller.
  The look of the land is still measured from the old middle
  (`world.LandShift`), so a seed gives the same valley round the heart as
  it did then.

## Code layout

| Path | Contents |
|---|---|
| `cmd/emberkeep` | The game client |
| `internal/world` | Block types (16-bit IDs, with each player's custom blocks from 256: `custom.go`), the block registry, chunks, the fixed-size world that holds them, and chunk ordering by distance. Shared by client and server. A chunk can be written as bytes and read back (`AppendChunk`, `LoadChunk`), for sending to a player and for saving; every length is checked on the way in |
| `internal/worldgen` | Generates the land: which hexagons exist and whose they are, terrain, ponds, trees, roads, hearths and the caverns in the rock |
| `internal/mesh` | Turns chunks into triangles, drawing only visible faces, on background workers. No graphics library dependency, so it is unit tested |
| `internal/detail` | The fine detail drawn over blocks (#459, [Fine detail](detail.md)): the grid of small cubes with several materials, the material table, recipes and their registry, pieces of 3 cm voxels (`data/pieces`), levels by distance, the background job of one chunk's cells (`BuildChunk`), and the meshers of the shell and of pieces, which join faces. The recipes are in `internal/detail/dress`, one a file. No graphics library dependency. The client draws it (`cmd/emberkeep/detail*.go`). `dress/life*.go` is no recipe but the pure half of the signs of life, smoke, flames, washing, hens and cats, which `cmd/emberkeep/life.go` draws ([Signs of life](life.md)) |
| `internal/atlas` | Builds the block texture atlas. The textures are generated in code, so there are no image files |
| `cmd/playground` | The playground: shows characters on a plain stage, in a window or as sheets of pictures. See [The playground](playground.md) |
| `cmd/launcher` | The launcher: gets the newest game, server and launcher, checks them, and starts the game alone, on a server it hosts, or on a server it joins. See [The launcher and releases](launcher.md) |
| `cmd/mkrelease` | Writes and signs the list of a release's files |
| `cmd/skillicons` | Draws the sixteen 48 × 48 icons of the weapon skills of levels 2 to 8 (#371 S5), the Herb Satchel's six (#468) and the keepsakes', into `cmd/emberkeep/art`: `go run ./cmd/skillicons -sheet sheet.png`. A test checks the committed pictures are what it draws |
| `cmd/uisheet` | Draws every part of the UI kit in every state and saves the picture: `go run ./cmd/uisheet -out sheet.png` |
| `cmd/soundtool` | Renders, draws, checks and compares the game's sounds, plays scene files through the game's mixer to a file, and writes the page on which people vote on them. It opens no window and no audio device. See [The synth and the sound tool](soundtool.md) |
| `internal/synth` | Makes the samples of a sound from its recipe (`data/audio/recipes`), the same on every computer. No graphics or audio library dependency |
| `internal/soundstage` | The part of the sound's director that needs no window: loops, beds, bird calls, walls and the music's states over the mixer (`internal/audio`). The game feeds it from `cmd/emberkeep/audio_*.go`, and `cmd/soundtool scene` from a file |
| `cmd/internal/figure` | Draws a character: sculpted voxel parts on joints, their light, their shadow, and loading them from files. Gathers the glowing voxels of a creature into the spots its halos sit on (`halo.go`, #557). Dresses a character, or an armour stand, in loot (`wear.go`, `stand.go`, #604), and lays a piece on the ground (`lying.go`). Shared by every program with a window |
| `cmd/internal/datadir` | For design: reads the clip files (a creature's too) and every effect settings file from a folder on disk (`-data`) and again when they are saved; nothing is put in use until every file read is good. Shared by the game and the playground. See "Data files and reloading" |
| `cmd/internal/impact` | How a hit looks and feels: hit-stop, camera shake, debris, dust and the ground's extras from data-defined emitters (`emitters.go`, `particles.go`), the ground flash, the marks on the ground (`marks.go`, `marks_draw.go`: the trail, the crack ring, which lies in a carved crater through `Effects.Surface`, the ripple, the scorch, the embers), the flash of light, the shape of a blow on the ground, and the training dummy. Reads every file of `data/effects` (`impact.Files`) and holds the effects quality (High, Low, Off). Draws the halos of creatures (`halos.go`). Shared by the game and the playground, so the playground previews what the game plays |
| `cmd/internal/batchring` | A ring of buffers for the flat shapes raylib queues, in place of its single one, so that no flush writes a buffer the card still draws from. The game uses it from the moment its window opens; `-bench` prints the flushes a frame (docs/skills.md, "What effects cost") |
| `cmd/internal/gpumesh` | Puts meshes on the graphics card and takes them off, for every program with a window (#229). After an upload the card holds the only copy; a free gives back only what the card holds, once per upload, so a mesh copied by value is not freed twice and no Go memory reaches C's `free()`. Its test fails when other code calls `rl.UploadMesh`, `rl.UnloadMesh` or `rl.GenMesh*` |
| `cmd/internal/glow` | Carries the flashes of light of big hits to the block, figure and stage shaders: the shader part that adds them, and the uniforms it reads. Also holds what a creature's halo is (`Halo`), which `figure` places and `impact` draws |
| `cmd/internal/ui` | The UI kit: the colours, type sizes and spacing every screen uses, the two fonts, and the parts built from them (panel, button, slot, text field, tag, key cap, bar, tooltip). Also holds the loot icons (`looticons.go`, #604). Laid out in design units and drawn at a UI scale. Shared by every program with a window |
| `cmd/internal/smallmap` | The picture of the whole land for the Map (M): one pixel for each column, coloured by its top block, with relief; and which blocks are looked through. No graphics library calls, so it is unit tested. See "Map" in [ui.md](ui.md) |
| `cmd/emberkeep/scene.go` | The 3D view: the atlas texture, the block shaders, uploading chunk meshes, and drawing |
| `internal/physics` | Moves a player through the world in fixed ticks: gravity, jumping, collision, stepping up, swimming. No graphics library dependency. The server will run the same code |
| `internal/view` | View maths: how far the camera can sit behind the player (`Boom`, `SoftBoom`), which block a line of sight points at, the line of sight through a point on the screen, and the steering. No graphics library dependency |
| `internal/vox` | Reads and writes MagicaVoxel `.vox` files, with the strength of their emitting colours, checking every length in a file it reads. No graphics library dependency |
| `internal/rig` | A skeleton: bones in a tree, each turning about its joint. Works out where every bone is from how far each is turned. Knows nothing about people, and has no graphics library dependency |
| `internal/dungeon` | The dungeons (#324): reads `data/dungeons/spring.json` strictly (`Read`, `Built`), lays out a run's world from a dungeon and a seed (`Build`: rooms, doors, props, flood water), and a keeper's deeds, the dungeons cleared and challenges done, with their record (`Deeds`). No graphics library dependency. See "Dungeon runs" |
| `internal/combat` | The rules of fighting: a weapon's length, basic attack and skills, the harm of each, aiming a skill and confirming it, the wait after a use, the squares of ground a blow covers, whether a blow lands on a body, and the ground a creature's attack covers (`Area`). The game and the server both use them. No graphics library dependency |
| `internal/pose` | Animates the character: turns how the body moves into joint angles for standing, running, jumping, falling, landing and swimming, then lays the Ready stance and actions over it from their clip files. No graphics library dependency |
| `internal/strictjson` | Reads a hand-edited JSON data file strictly: a field missing, unknown, written twice or in the wrong case, or anything after the document, is an error |
| `data` | The game's data files, built into the program: Codex entries, challenges, clip files for every action and stance (`data/animation/`) and the effect settings (`data/effects/impact.json`, `data/effects/vfx.json`, `data/effects/emitters.json`, `data/effects/marks.json`, `data/effects/carve.json`, `data/effects/abilities.json`); see [Clip files](animation.md) |
| `internal/creature` | Animates bodies that are not people. A `Kind` is a creature read from its files (`models/creatures/<name>/creature.json`, its `.vox` parts, and its clips in `data/animation/<name>/`), strictly: a skeleton with its legs, tail, head and jaw found by name. An `Animator` gives a walk and a gallop by code, and plays the attack's clip over them, and its flinch and its fall (`react.go`). An `Attack` is a creature's attack in a sparring run: its ground, its times and how far it travels, taken from its clip, so the server and the game both run the same file. No graphics library dependency |
| `internal/proto` | What a client and a server say to each other: requests from a client, events from a server. Go values; `internal/wire` is their form as bytes. `Version` is the protocol number |
| `internal/wire` | The messages of `internal/proto` as bytes, and the messages for joining. No graphics library |
| `internal/echo` | The Echoes (#486): reads `data/echoes` strictly (`Read`, `Built`). The server's rules are in `internal/server/echoes.go`, the drawing in `cmd/emberkeep/echoes*.go`. See [Echoes](echoes.md) |
| `internal/quest` | The quests' formats (#461): reads `data/quests` strictly (`Load`, `Built`) and keeps a keeper's `Journal`. See [Quests: the formats](quests.md) |
| `internal/jokebook` | Pip's jokes: reads `data/jokes` strictly (`Read`, `Built`) and picks one that was not told (`Pick`). When he tells one is in `cmd/emberkeep/pip_jokes.go`. No graphics library. See [Pip's jokes](pip.md) |
| `internal/hints` | The Codex as this game has it (#483): `Load` and `Book` leave out a mix whose weapon or skill is not built, and `InMix` and `Seen` say which skills go into a mix. The game and the server both read it. No graphics library dependency. See [The Codex](codex.md) |
| `internal/questcheck` | The quest checker (#465): names, places that can be walked to (`internal/questcheck/ground`, which makes a server), quests that can be finished, and the reading rules; and the quest map as an SVG. No graphics library. See [Writing a quest](quests.md#writing-a-quest) |
| `internal/questbot` | The robot player (#465): plays a quest on a server with the messages a game sends, alone or as four, and leaves and comes back in every step. Only tests use it |
| `cmd/questtool` | The checker and the quest map on the command line. Opens no window |
| `internal/madelook` | The looks keepers make for their weapons (#487): the boxes, a look's cubes and a keeper's shelf as records |
| `internal/feats` | What a world keeps of its keepers' deeds from save form 25 on: the lit waystones, the best times against bosses, and how far a keeper's arrival is. The save and the wire share its records, which are bounded and in order |
| `internal/record` | What the smaller saved records share: ids, lists and a reader that trusts nothing |
| `internal/identity` | A player's key pair: makes it, keeps it in a file, signs to join, and checks a signature |
| `internal/host` | Puts a server on a network: listens, lets players join, carries requests and events, and saves the world. No graphics library |
| `internal/client` | A game's line to a server, in the same program or across a network. No graphics library |
| `cmd/emberkeep-server` | The server program: a world for a family or a group of friends, with no window. See [Hosting a server](server.md) |
| `internal/server` | Owns a world, its land and its players. The one place a block changes. Takes requests, decides by the rules of the land, and tells every player what changed. No window, no network, no graphics library |
| `internal/update` | Finds a release, checks its signature, downloads a file and checks it, and keeps each version in a folder. No graphics library |
| `internal/version` | The version a program was built as. A release sets it |
| `internal/lan` | Finds games on the home network: a launcher that hosts answers a question over UDP. The server has no part in it. No graphics library. See [The launcher](launcher.md) |
| `internal/logfile` | A program's log file: keeps the logs of the runs before, stops at a size, takes crash output. No graphics library. See [Logs](logs.md) |
| `internal/build` | Breaks and places groups of blocks, and lists the chunks to draw again. No graphics library dependency |
| `cmd/internal/carving` | How the game and the playground draw carved ground growing back (#203): `Regrow` keeps the blocks the server healed while they rise over `grow_ms`, gives their rising parts and the mend shimmer as meshes (`Geometry`), and says when each is grown (`Due`). `Overlay` uploads and draws the rising parts; `DrawShimmer` draws the shimmer |
| `internal/carve` | Carving the floor of a combat place (#203): the rules from `data/effects/carve.json`, each move's footprint, the carve of a hit (at most 2 layers), and on the server the carved blocks, caps, regrow timers, telegraph waits and network budget of one place (`Ground`). A game applies `Carved` and `Healed` with `Apply` and `Heal`. No graphics library dependency. See "Carving" |
| `internal/lootdrop` | Loot on the ground (#604): how a dropped piece flies, from fixed inputs, where a fountain's pieces land, which chimes are heard, and which piece's card shows ("Loot on the ground" in ui.md) |
| `internal/footing` | Which ground a shape on the ground lies on: the slopes, steps and edges round its middle, whom it reaches there, and the shape cut to lie on it ("Shapes lie on the ground" in [ui.md](ui.md)). The server judges harm with it and the game draws with it. No graphics library dependency |
| `internal/flycam` | The free-flying camera's maths |
| `internal/turntable` | The creation studio's turntable (#537): where the camera is and its limits, the views, the block turned over, and which pixel of which side the pointer is on (`Ray.Cube`) or went over (`Across`). Its sides lie as `internal/mesh` draws them, and a test holds the two together. No graphics library dependency. The painter uses it: see "The painter" in [ui.md](ui.md) |
| `internal/aggro` | How packs notice keepers and give them up (#670): the `aggro` numbers of a zone and of a dungeon, and their ranges. See "Packs notice, chase and give up" |
| `internal/encounter` | The encounter pockets' tuning (#567): reads `data/world/encounters.json` strictly (`Read`, `Built`, `CheckZone`), and what a site is (`Site`). The tools may import it. See "Encounter pockets" |
| `internal/daytime` | The day and night (#400): reads `data/daytime/daytime.json` strictly (`Read`, `Built`), turns the server's phase of the day into an hour and back, gives the sky's look by the hour (`At`), where the sun and the moon are, when the night's animals are out, and a game's copy of the server's clock (`Clock`). No graphics library dependency. See "Day and night" |
| `internal/bog` | The layout of the Bubbling Bog (#567, [The Bubbling Bog](bog.md)): its encounter sites, boardwalks, pools and heights from the seed and its hexagons. `internal/worldgen` makes it of blocks. Every new world has it |
| `internal/meadow` | The layout of the Mossy Meadowlands (#570, [The Mossy Meadowlands](meadow.md)): their encounter sites, trails, streams and landmarks from the seed and one to three hexagons. `internal/worldgen` makes it of blocks. Every new world has it |
| `internal/crags` | The layout of the Goblin Crags (#575, [The Goblin Crags](crags.md)): their encounter sites, paths, cliffs, camp and crystals from the seed and one to three hexagons, whose order names the parts. `internal/worldgen` makes it of blocks. Every new world has it |
| `internal/amberwood` | The layout of the Whispering Amberwood (#576, [The Whispering Amberwood](amberwood.md)): its encounter sites, paths, hollows, bridges, shrines and trees from the seed and one to three hexagons. `internal/worldgen` makes it of blocks. Every new world has it |
| `internal/mountain` | The layout of Dragon's Mountain Keep (#578, [Dragon's Mountain Keep](mountain.md)): its encounter sites, ways, vents and the height of every column from the seed and its hexagon. `internal/worldgen` makes it of blocks. Every new world has it |
| `internal/zoneplan` | What the layouts of the leveling zones share: a site, a walk that winds, the ways in, and the noise they are made with |
| `internal/duel` | How hard keepers hit each other in a friendly duel (#635): reads `data/duel/duel.json` strictly (`Read`, `Built`). The rules are `internal/server/duel.go`. No graphics |
| `internal/knockback` | How far hits push creatures, what each creature resists, and the poise of the strong ones (#639): reads `data/knockback/knockback.json` strictly (`Read`, `Built`). The server's side is `internal/server/knockback.go`. It imports `internal/combat` for the names of the skills. No graphics library dependency. See "Pushes and poise" |
| `internal/loot` | The rules of the new loot (#604, [Loot and gear](loot_and_gear.md)), used by `internal/gear`: the ten slots, five rarities and six tiers. Its drops (`Roll`) are the server's loot on the ground ([below](#loot-on-the-ground-604)). It reads `data/gear/catalogue.json` strictly (`Read`, `Built`; [Tooling](tooling.md#gearcataloguejson)) and gives a piece (`Piece`, `Unique`, `Name`), what it costs and gives back (`Recipe`, `Salvage`), one keeper's drops for a win (`Roll`), and what comes off when a piece goes on (`Worn`). No graphics library dependency |
| `internal/zones` | The leveling zones (#549), data for the map: a name, a level band, a tint, an icon and 1 to 3 hexagons each in the Old layout (a new world's are in `worldgen`'s `homeZones`) (`Load`, `Built`, `At`, `Borders`). `internal/zones/zonefile` reads `data/world/zones.json` strictly and is what the tools may import ([Tooling](tooling.md#worldzonesjson)) |
| `internal/combos` | What each boss does in a fight (#635): its single blows and combos, its rests and its change at half health. It reads `data/world/combos.json` strictly (`Read`, `Built`). No graphics library dependency. See "[Boss combos and half health](#boss-combos-and-half-health-635)" |
| `internal/heroic` | The Heroic challenges' numbers and bosses (#635): reads `data/world/heroic.json` strictly (`Read`, `Built`), and gives how long a Heroic warning is ([below](#heroic-challenges-and-best-times-635)) |
| `internal/homekeep` | The Home Keep's rebuild stages (#549, [The Home Keep's stages](home-keep.md)): reads `data/world/home_keep.json` strictly (`Read`, `Built`), gives a world's stage from its keepers' deeds (`Reached`) and what is open at it (`Opens`, `At`) |
| `internal/rack` | The Starter Weapon Rack's weapons (#609): reads `data/rack/rack.json` strictly (`Read`), and gives those that are in the game (`Built`, `Has`) |
| `internal/homehex` | The Home Hex of the Home layout (#549, [The Home Keep](home-keep.md#the-home-hex)): its ground (`NewGround`), and all that stands in it at each stage of the Home Keep (`Stamp`), with the places of the arches, the board and the pedestals. `internal/worldgen` puts it into the land (`homehex.go`) |
| `internal/wildlife` | The land's harmless animals (#387): reads `data/wildlife/wildlife.json` strictly (`Read`, `Built`), places groups from the world seed, the cell of land and the time of day (`Herd`), and moves each animal: rests, goes about, flees, perches, takes off, drifts, swims, curls up, sits, pounces and walks in a row. No graphics library dependency. See "Wildlife" |
| `internal/hexgrid` | Divides the land into hexagons: which hexagon a place is in, where each one is, its size in acres, and the order hexagons are placed in as players join |

Packages under `internal/` do not import the graphics library. Only code
under `cmd/` does. Drawing code that more than one program needs is in
`cmd/internal/`, which only programs under `cmd/` can import. This keeps the shared code usable by a server with no
window, and lets it be unit tested without one.

## Data files and reloading

The numbers design tunes are data, not code: clips in `data/animation/`,
effect settings in `data/effects/`. Each file is built into the programs (`data/data.go`)
and read with a strict reader (`internal/strictjson`) and its own checks,
when the program starts: a built-in file with a mistake stops it.

- **Effect files.** `impact.Files` lists the files of `data/effects`,
  each with its reader. The game and the playground read the built-in
  ones at start (`impact.UseBuiltIn`). A test checks that every
  `data/effects/*.json` file has an entry, so a new file is never left
  unread. A lane that adds effects (lights #205, carving #203, debris v2
  #204, breakables #206) adds its own file and one entry; see "Effect
  settings" in [Clip files](animation.md) for the layout rules.
- **Reloading (`-data DIR`).** The game and the playground take a folder
  laid out as `data/`. `cmd/internal/datadir` reads it at start, then
  looks at it every 0.3 s from the main loop. A file whose size or time
  changed, and then stayed the same for one more look, is read again: a
  save shows within about 0.6 s. Every file is read and checked before any
  is put in use, so a mistake never leaves the program half changed. The
  last good values stay in use and the mistake shows in red at the top of
  the window until it is mended. A file the folder does not have comes
  from the program, so a folder made before a file existed still plays.
- The game's `-data` is for design only: it is not listed by `-h`, the
  launcher never passes it, and it is refused with `-join`. It plays the
  data in the game's own server too.
- **Effects quality.** `impact.SetQuality` picks High, Low or Off. Each
  caps what is thrown up, by the `quality` block of `emitters.json`,
  what the trail, the ripple and the embers keep, by the `quality` block
  of `marks.json`, and how many lights shine, by
  `lights.most_by_quality` in `impact.json`. The
  game sets it from Settings, GRAPHICS, Effects (High by default); the
  playground's `-quality` and Q pick one.
- **The same pieces in every game.** What a hit throws up is drawn from a
  seed made for that hit (`impact.HitSeed`), every draw in the same order
  whatever is kept, so each game shows the same pieces. A player's blow
  carries its seed (`Strike.Seed`, passed on as `Blow.Seed`, protocol 5);
  a creature's attack makes its seed from what every game knows of it.
  See "Debris and dust" in [ui.md](ui.md).

## The world today

- `worldgen.New(seed, players)` is the layout: a `Land`. Its `Kind` says
  what a hexagon is: the `Heart`, a player's `Plot`, `Fog` (generated land
  that touches a placed hexagon), or `Beyond` (nothing). The Heart is
  37 hexagons: the middle and rings 1 to 3 (`Layout.HeartRings` and
  `Layout.HeartHexes` size it; `Layout.Heart` lists
  them). `Owner` gives the player's number. There is room for 18 players
  (`MaxPlayers`): the first 18 of the 24 places of ring 4, round the
  Heart. `MaxPlaced` is the most placed hexagons.
- That is the Old layout (`hexgrid.Old`), which every world from before #549 Phase 2
  keeps. A
  land says which layout it has (`Land.Layout`). The Home layout
  (`hexgrid.Home`), which every new world has, has one
  hexagon in the middle, no Keep, and wild land (`Wild`) that nobody owns:
  [The Home layout](world_hex_map.md#the-home-layout-in-the-code). With
  seed 7 a server makes such a world in 4.7 to 5.3 s, for 1 to 18 players
  (Old: 4.1 to 6.8 s), and saves it in 3.0 MB (Old: 2.1 to 2.7 MB).
- `Land.Generate()` builds the whole world in memory. Measured on an M3
  Max with seed 1 (`#368`): with 1 player, 9,571 chunks, 84 MB of Go
  memory, made in 0.9 s; with 18 players, 12,537 chunks, 110 MB, made in
  3.1 s (the 5-acre layout before it: 21,442 chunks, 187 MB, 10.2 s).
  The game's mean frame (`-bench 20`) is 4.8 ms with 1 player and 6.4 ms
  with 18 (the 5-acre layout: 3.6 ms and 8.5 ms): with 1 player the
  Heart's 37 hexagons are more land in view than one 5-acre plot. Those
  numbers are before the caverns; with them, 18 players take 155 MB and
  3.7 s, and a mean frame is 5.9 ms (see "Caverns" below). A
  chunk takes memory only
  once it holds a block that is not air, so open sky, and land that is not
  there, cost nothing. Where no land exists there is nothing at all.
- **The rock under the land.** Under `worldgen.Lift` the rock fills every
  chunk of each column of chunks the land reaches into, whole
  (`worldgen.RockChunks` layers), so the land's edge stands on a straight
  foot. A chunk that is all one block is stored as that block alone
  (`world.Chunk`, `World.FillChunk`, `World.Settle`): the 32 KB of its
  blocks are made only when a block in it changes. Saved and sent, such a
  chunk is one run of blocks, a few bytes. The mesher skips a chunk that
  is solid stone with solid chunks round it (`mesh.buried`), and does not
  draw the rock's side that faces a column of chunks with nothing in it:
  that is the land's foot, which only someone outside the world could see.
- **Caverns (#368 part 7, `worldgen/caverns.go`).** The rock under the
  plots and the fogged land holds caverns. Where they are is one function
  of the seed and the hexagon grid, not of which hexagons are placed, so
  the caverns of two hexagons meet wherever they are generated:
  - **Chambers** have a flat floor that rises gently to the wall and a
    domed roof, with a wandering wall and a few spikes hanging from it.
    Each hexagon (153 blocks across) has a **great cavern**, 44 to 64
    blocks across and about 25 high, a quarter of a side out from its
    middle: away from the Heart in the players' ring, towards it in the
    fogged ring, where the caverns narrow (`greatCavern`). Three in ten
    are **giant halls**, 60 to 80 across and about 55 high. One square of
    96 blocks in four holds a smaller chamber (24 to 44 across).
    **Tunnels** (6 to 8 blocks wide, an arch 7 high) join each chamber to
    its neighbours and to the great cavern of its hexagon; their floors
    climb at most 0.6 (walkable one block at a time), or they are left
    out.
  - **Water.** Lakes, pools and sources are still water (sources, see
    "Flowing water" below); a fall is falling water (`world.Falling`).
    A **lake** is a bowl dug into a flat floor, its surface level with the
    floor. A **waterfall** is a column of falling water 3 or 4 blocks square. It
    pours from a **source**, a pocket of still water 1 or 2 blocks deep in the
    rock over the roof that reaches a block past the fall on every side,
    into a **pool** dug in the floor where the floor is still flat. A lake
    or pool is kept only if no cavern is carved in the rock beside or
    under it, looked at over the caverns whole (`caves.holds`), so the
    water never spills and never depends on what is placed. A waterfall is
    kept only with its source in whole rock and every column landing in
    its pool (`caves.fed`), clear of any other fall, and only where the
    cavern does not narrow round it. The source feeds the fall and the pool
    takes it, so the caverns' water is at rest when water flows (#388): a
    test wakes every cell of a generated land's water and nothing moves.
  - **Ember ore** (`world.EmberOre`, a block that glows) is set in clusters
    in the roofs and, more rarely, the floors, and round each waterfall's
    crack and pool.
  - **Ways in.** Each player's plot has up to two ways in from the surface
    (`Land.WaysIn`): a straight tunnel across the plot, starting and
    ending 50 to 62 blocks from the middle (`wayOut`), so it keeps well
    away from the hearth, falling at most three blocks in four, from a
    wide mouth with five boulders by it down to a chamber at block 144.
    Where it is within 14 blocks of the ground (`wayCover`), it keeps
    clear of every road the plot can ever have (those of a full world),
    the hearth and any pond; deeper, it may pass under them. It stays
    inside the plot. From the chamber at its end the way down goes on
    ahead, then winds round the great cavern, a bend at a time and always
    the same way round, until the cavern is near enough to reach at a
    walkable slope (`caves.descend`). A way whose way down would pass
    where the caverns narrow is not made (`descentFits`). A seed and plot
    can have no way in (ponds and roads everywhere): 4 plots of 54 over
    three seeds. Which falls stand is worked out on a full world, so it
    does not change as players join.
  - **What may hold caverns.** They are carved only under plots and fogged
    land (`Land.room`). Before the Heart and before the ring that never
    holds land they narrow to nothing, with 6 blocks of rock kept whole, so
    the Heart's rock stays whole for the Keep's own caverns (`docs/keep.md`,
    K7, built) and the land's foot stays solid. Fogged land has no ways in.
  - Every cavern is under block 156 (`caveTop`, 4 under Lift) and over
    block 6, but the ways in. So the ground, every road and every hearth
    stand on at least 28 blocks of rock.
  - **Memory.** The great caverns and the chambers stand inside one layer
    of chunks where they can (two for a giant hall), so about one chunk of
    the rock in ten is carved and costs its 32 KB; the rest stays Stone
    alone. Measured on an M3 Max, seed 1, before and after the caverns:

    | Players | Generate | Memory | Chunks sent on joining | Save | Mesh all | Faces |
    |---|---|---|---|---|---|---|
    | 1 | 0.88 → 1.26 s | 89 → 110 MB | 3.73 → 4.29 MB | 1.19 → 1.34 MB | 0.94 → 1.21 s | 3.52 → 4.31 M |
    | 18 | 3.10 → 3.71 s | 116 → 155 MB | 4.89 → 6.01 MB | 1.59 → 1.88 MB | 1.10 → 2.79 s | 4.55 → 5.88 M |

    `EMBERKEEP_MEASURE=1,18 go test ./internal/mesh -run TestMeasureLand -v`
    measures them.

    Frames, by `-bench 20` (mean, and faces drawn a frame): 4.55 → 4.66 ms
    and 1.48 → 1.51 M faces for 1 player; 5.53 → 5.88 ms and 1.84 →
    1.91 M faces for 18. Without leaving out the far deep chunks
    (`underRock`) a frame drew about a fifth more faces (measured on the
    5-acre layout).
  - **Players** dig into the caverns of their own plot as they dig
    anywhere there. Spawning stands a player on the highest block of a
    column (`physics.Spawn`), so never in a cavern.
- The natural terrain (`worldgen.Height`) is rolling hills with ponds in the
  hollows and here and there a higher, rocky hill. It is one function of
  the seed for the whole world, so land placed later meets land placed
  earlier.
- **Hearths.** The ground at the middle of each plot is
  level, at least one block above the water, with a floor of flagstones, a ring of
  stones and logs (`Land.Hearths`). The Heart's hearth stands on the
  Keep's stone in the Hearthyard (`Land.KeepHearth`, the plan's
  `hearth`). The Heart's rings and fogged hexagons have none.
- **Roads** (`worldgen.Land.road`). Each is a list of straight stretches
  (`stretches`) and one ring:
  - A dirt road 3 m wide joins the middles of every two neighbouring
    plots. It sways once to each side of the straight line, and is on the
    line at both ends and at the border. The line is the same from either
    end, so the halves meet at the border.
  - Each plot (all are in ring 4, next to the Heart) has a straight road
    from its middle towards the Heart's middle, through the Heart's
    rings, ending on the Rim Road.
  - The Rim Road (`worldgen.RimRoad`) is a ring 322 blocks from the
    Heart's middle, inside the Heart, where docs/keep.md puts it, paved
    with stone. Due south of the middle the Keep's Causeway leaves it.
    No road is built inside the Rim Road.
  - **The Rise** (`rise`): the Heart's land outside the Rim Road is lifted
    by up to 12 blocks round a crest 372 blocks from the middle, fading
    out towards the Heart's edge, so each road from a plot comes over a
    crest and sees the Keep. No tree grows inside the crest and 6 blocks
    past it; past that the Heartwood is three times as thick as other
    woods (`treeChanceAt`).
  - A road's height is the ground along its middle line, averaged so it
    rises and falls by single steps, and never below one block above the
    water. Where a road meets the Rim Road its height eases to the Rim
    Road's over 24 blocks. The ground beside it is eased to meet it over a
    shoulder half as wide again as the height between them, 4 to 20
    blocks, so the shoulder does not step more than about 2 blocks. Over a
    pond the road is a plank deck with the water left under it.
    `Land.Ground` is the height with roads and hearths counted.
- Placing a player changes only their hexagon, the fogged land that comes
  into being round it, and a strip where each new road runs. A test holds
  this.
- **The Keep** (#383, #419, #420, #429, #430, #431 and #433, parts K1 to K7 of [The Keep](keep.md)). The land stamps
  the Keep into the Heart after its terrain and its caverns and before
  its trees
  (`worldgen/keep.go`), from `data/keep/keep.json` (`internal/keep`):
  a Crag of rock, radius 262, with its top at block 308 in every
  world (120 blocks, 60 m, over the lowest land the Heart's middle can
  have), the Chasm round it down to block 160 (its mist is the block
  shader's `chasm` uniform, from `Land.KeepMist`), the ledges cut into
  its cliff, the terraces of the three rings, and on them the walls,
  towers and halls, the ramps (the Causeway, stairs and sky bridges) and
  the two guardians, the Spire's stone up to block 510 (block 511 is
  kept for the Heartfire). Under the Crag's top, in the rock under the
  land, it carves its great cavern (K7, `internal/keep/caverns.go`): the
  only part of the Keep written under the Chasm's floor (`Site.Floor`,
  block 160). Its wall is cut in bands 4 blocks high with a rough, bulging
  outline, ledges and a dome, so it reads as a natural cavern; two square
  wells cut straight shafts from the Hearthyard to its shore. The lake, the waterfalls and their
  pockets are still water closed in by rock, at rest when water flows. Its blocks are the Keep's own (K3:
  `world.KeepStone` to `world.Flagstone`, in protocol 23; K5's and K6's
  `world.Plaster` to `world.StainedGlass`, in protocol 24; K8's
  `world.CrackedStone` to `world.GoldLock`, in protocol 26), and their
  shades, ivy and the cliff's broken bands are worked out from each
  block's place (`internal/keep/look.go`), only on faces, so the inside
  of a wall is one block. A ramp's end on the land reads the land's
  surface as the stamp runs. Only the Heart's columns are written, and
  the whole Keep is inside the Heart and inside the Rim Road. The
  shapes are whole-number maths on half blocks round the Heart's middle,
  so the same plan gives the same blocks. The save keeps the Keep's Rev
  (`Land.KeepRev`: the plan's hash, the generator's version and which of
  the Keep's columns are the Heart's); `server.Load` calls
  `Land.Restamp` when it differs, which makes every Heart column again
  from a fresh fill of the Heart and the hexagons round it, and moves a
  keeper standing in or overlapping the Heart to their start on their
  own land. Measured on an M3 Max, seed 1: see "Built so far" in
  [The Keep](keep.md) for K1's, K2's, K3's and K7's cost against the land
  without the Keep.
- **The Keep's secrets** (#444, part K8 of [The Keep](keep.md)): the
  plan's `secrets` (`keep.Secrets`: rooms, levers, keys) are stamped last,
  every door closed (`Room.DoorCells`). `worldgen.Land.KeepSecrets` gives
  them in world cells. The server owns their state
  (`internal/server/secrets.go`): the open doors by id (`Server.open`,
  saved after the Keep's Rev), and each keeper's keys and
  found rooms (`keep.Finds`, saved with the keeper). `UseSecret{ID}`
  asks to use a lever, a door's front or a key's rest; the server checks
  the keeper is within `SecretReach` (5 blocks), sets the blocks, sends
  the changed chunks to everyone on the land, and tells the keepers
  within 48 blocks with `SecretNote`. A keeper's own finds come in
  `Secrets` (on joining, and when they change). A move in the Heart
  checks the rooms' boxes, so finding costs nothing a tick. A keeper who
  appears inside a closed lever room (a move that came after the lever,
  a return from another world, a rejoin) opens its door again
  (`reopenLeverRoom`), so nobody is shut in. After
  `Land.Restamp` the server lays its open doors again (`layOpen`), and
  ids the plan no longer has are dropped, from the doors and from each
  keeper's finds. `giveKey` is the hook K10's chests and monsters call.
- **The Keep alive** (#432, part K11 of [The Keep](keep.md)): drawn by
  the client alone (`cmd/emberkeep/alive.go`), from
  `data/keep/alive.json` (`keep.Alive`, checked against the plan). Nothing
  is sent or saved. `keep.Plan.BirdAt` places each of the towers' birds
  on its own circle in the air round its tower (`Plan.FlockSpace`, which a
  test holds is empty in the stamped Keep), so they never land; they are
  drawn as two dark triangles each. The Spire's bell is the land's hour:
  at its hours the flocks widen and rise while it tolls. The sun's shafts
  in the Great Hall start at the hall's windows, which the client
  finds in its own world when it arrives (`hallWindows`, by the hall's
  `keep.Hall.Glass`: stained glass in the Great Hall since K6, so the
  beams are amber), and are drawn
  added, along the sun, within 200 blocks of the hall. The waterfalls'
  spray is billboards at each fall's foot and lip (`Plan.Falls`, where K3
  stamps them). The banners sway in the block shader: the mesher gives the
  faces of cloth that hangs free (`Banner` or `BannerBlue` whose column of
  cloth ends over a block that is not opaque) alpha 254
  (`mesh.BannerAlpha`) and never joins them; cloth laid on stone keeps
  alpha 255 and lies still,
  and the vertex shader moves those corners with the `wind` uniform; the
  fragment shader draws them whole.
- Water fills every empty block below the water level, as still water (a
  source, see "Flowing water"). Sand lies at and just
  above the water line, grass above that, and bare stone above the rock line.
  Under the surface block are 3 m of dirt (or sand), then stone; a pond's
  bed is sand over the rock.
- Trees grow on grass: a one-block trunk with a rounded canopy of leaves.
  How they are drawn near the eye is in [Trees](trees.md).
  Leaves never grow within 3 m of the ground under them
  (`worldgen.LeafClearance`), so a canopy never stops a player, even where
  the ground rises under it.
- The same seed gives the same world on the same machine. Results can differ
  between processor types, because the terrain maths uses floating point. This
  is acceptable because the server is the only source of the world.
  The layout of a leveling zone is the exception: each game works it out for
  the zone's lights, bubbles and mist, so it must not depend on the
  processor. `internal/zoneplan` rounds what it compares (`snap`).
- Blocks have two separate properties. **Solid** means nothing can move through
  it. **Opaque** means it hides what is behind it. Water is neither.

## Flowing water

Water flows (#388). The server owns the flow; the game only draws the
blocks it is sent.

- **Blocks.** `world.Water` is still water: a **source**, which never moves.
  The land's ponds and lakes, the caverns' lakes, pools and the pockets over
  their falls are sources. Water that runs out of a source is **flowing
  water**: `world.Flow1` to `world.Flow7` by depth in eighths of a block,
  and `world.Falling` where it falls, a block deep. They are at the end of
  the block list. `BlockID.Liquid` is any water, `Flowing` the flowing kinds
  and `Depth` the depth (8 for a source and for falling water).
  `World.WaterHeight` is how high a block's water reaches: 1 with water over
  it, else its depth over 8. A save keeps the blocks, so it keeps the depth.
- **The rules** (`internal/flow`). Only air and flowing water change:
  - water with water over it falls: it becomes `Falling`;
  - else it is fed from the side by each next water that rests on a block (a
    source also on another source) and runs its way, one eighth shallower:
    a source or falling water feeds 7, the last is 1, so water runs at most
    7 blocks over flat ground. Water runs only towards the nearest place it
    can fall from within 4 blocks (`flow.Reach`), every way when there is
    none;
  - a cell resting on a block or a source, next to a source, becomes a
    source: water finds its level, and a hole or trench dug beside a pond,
    as deep as the pond there, becomes part of it. Falling water that lands in a
    hole that holds it (nothing in it more than 8 blocks from where it lands,
    `flow.PoolReach`, and no way down out of it) becomes a source too, so a
    hole fills to its brim a level at a time, whatever the pond's depth beside it;
  - water with nothing feeding it dries up a step at a time from the end
    that lost its feed. Flowing water that falls into a pool does not spill
    round it.
- **Never a block.** Water only fills air. It never breaks a block. Building
  into water replaces it (`build.Place` counts any water as empty), and a
  break leaves any water alone.
- **Steps.** `flow.Water` watches the land (`World.Watch`: every block `Set`
  changes) and keeps a queue of cells to look at: the cells round each
  changed block, and round each cell the water changed. It steps 4 times a
  second (`flow.StepSeconds`, on `Server.Tick`, one step a tick at most).
  A step works out every waiting cell from the world as it is, then changes
  them all, so the order of the queue changes nothing. Still water costs
  nothing: nothing waits. A step looks at no more than 4096 cells
  (`flow.MaxCells`, about 3 ms on an M3 in `BenchmarkFloodStep`); the rest
  wait, so a flood is slower, never a stall.
  It looks for water round no more than 4096 changed blocks
  (`flow.MaxBlocks`) and about 16,384 cells (`flow.MaxAround`), each cell
  once; the blocks after those wait too. So a whole room stamped on the land,
  or its undo, never holds up a tick
  (`TestABigStampAndItsUndoDoNotStallTheTick`). A save looks round all that
  wait, as it keeps cells and not blocks.
- **Where.** Only the land's water flows. The grounds, the workshops and the
  dungeons keep theirs still: a dungeon's flood water lies in strips along
  its walls and goes down all at once. Water does not need anyone's leave
  to flow: it runs over plot borders and into the Heart where the generator
  left air, and the owner can build over it. Nobody's edit rule changes.
  Water never runs past the land's edge (a column of `worldgen.Beyond`
  counts as rock).
- **Sent.** The server sends the chunks a step changed to everyone on the
  land, each once a step (`build.ChunksOf`, `sendChunk`).
- **Saved.** A saved world keeps the cells still waiting, so
  water half way through filling a hole goes on after a restart.

## Movement today

The rules are in `internal/physics`. The numbers are constants at the top of
`physics.go`; change the feel there.

- The player is a box just under 1.5 m tall and 0.5 m wide (2.95 by 1
  blocks). The eye is 1.34 m up, in the middle of the head.
- Movement runs in fixed ticks of 1/60 s (`physics.Tick`), whatever the frame
  rate. `physics.Clock` turns frame times into ticks. The client draws the
  eye part of the way between the last two ticks, so the view is smooth at
  any frame rate. A pause longer than 0.25 s is dropped, not replayed.
- The same inputs always give the same movement. This is what lets the server
  run the same code and check what a client claims.
- Running is 4.5 m/s and sprinting 7 m/s. Straight backwards is 65% of a
  run, and less slow on a backward diagonal. Sprinting needs forward movement.
- Speed builds up and dies away over about a tenth of a second: quick, but
  not a jump in speed. In the air there is far less control.
- A dodge roll (`Input.Roll`) is a burst of 9.5 m/s for 0.42 s along the
  ground: the way the body is moving, or else the way it faces. It cannot be
  steered, cut short or jumped out of. The next one may start 1.3 s after the
  last one started. There is no roll in the air or in deep water. The
  middle of a roll is untouchable (#635, "The dodge roll" in
  [movement.md](movement.md)).
  `Player.Rolling` reports how far through it is.
- A blow's forward step (`Input.Push`, #235) moves the body on the ground
  by a set distance in a tick, sliding along walls like walking but never
  climbing. A tick of it that would leave the body over a drop taller than
  `Input.PushDrop` is not made. It does nothing in a roll, in water or in
  the air. The distances are in `data/movement/fluidity.json`; see
  [movement.md](movement.md).
- A move that goes up (`Input.Hop`, #480) throws the body so many blocks
  up from the ground. Until it lands, `Input.Push` moves it in the air
  too, with the drop measured from where it left the ground.
- `Input.Haste` (#480) makes walking and sprinting faster, at most twice as
  fast. `Input.Solids` are the short-lived solid things a skill raised
  (`internal/physics/solid.go`): a body stops at one, steps up on one of a
  block or less, stands on it, and is carried up as it rises.
- A jump rises about 1.3 m: it clears a ledge of two blocks, not three.
- Collision is tested one axis at a time, in moves shorter than one block, so
  the player stops exactly at a block face and slides along walls.
- A ledge of one block is walked up without a jump. The move is tried again
  one block higher and kept if it gets further.
- A drop of one block is walked down without leaving the ground. A taller
  drop is a fall.
- The eye glides after the body over a few ticks on both, so stairs do not
  jolt the view.
- Leaves and trunks are solid. Water is not.
- In water to the waist or deeper the player swims: slower, sinking slowly,
  and rising while the jump key is held, in flowing water as in still water.
  A body is in water only below its surface (`World.WaterHeight`), so shallow
  flowing water reaches the ankles; the current does not push yet. Pushing against a bank with the jump
  key held lifts the player onto a bank up to two blocks above the water.
- The world's floor and four outer walls are solid, so nobody can leave. The
  top is open.
- Input that is not a finite number counts as no movement.
- The fly camera is a debug tool: Z starts it only while the F3 text shows, and
  lands at any time (`pressFly`, #507). It ignores collision. Switching back puts
  the body at the camera, or at the nearest place to it where a body fits.

Not yet: fall damage, ladders, crouching, and any limit on swimming.

## Point of view today

- The game is third-person only (#641). There is no key and no setting for the
  view; the fly camera is for looking at the land.
- The camera turns about a point 0.6 m above the eye and sits at most
  4 m behind it on the line of sight (`cmd/emberkeep/camera.go`).
  - `view.Boom` is how far it may go: `view.Reach` along its line, with a box
    0.4 blocks wide round the camera clear of every whole block, so that a
    wall it only grazes does not cut into the picture. It also stays before a
    wall thinner than half a block. A post does not stop it.
  - `view.SoftBoom` looks along lines round its own, up to 19° away, and
    brings the camera part of the way in as a wall comes near it.
    `easeCamera` follows that distance smoothly, in quickly and out slowly.
    `aim` never puts the camera past `Boom`, so it is never in a wall
    or behind one.
  - The point it turns about comes down under a low ceiling and goes up again
    the same way. After a jump of more than 6 blocks the camera is in place at once.
  - All these places are on one line through the middle of the screen, so
    a move in or out does not move what the reticule is on.
  - From 1.8 blocks between the camera and the eye the player's own body
    fades, and at 1.25 it is gone (`ownFade`), so that it does not fill the view.
- A reticule marks the middle of the screen. That is where
  the camera is aimed, and where the player aims in both modes.
- The mouse is captured in build mode
  (#280) and fighting mode (#284), except while Left Alt is held, which
  frees it. Captured, it turns
  the character and the camera together, so the camera stays straight
  behind the character; there is no camera swing any more. `view.Steer`
  holds the steering, and is unit tested; the game passes "the mouse is
  captured" as its right button (`lockedSteering`):
  - Captured: the mouse turns the character and the camera together, and
    A and D strafe.
  - With the mouse free, the mouse turns nothing and A and D turn the
    character at half a turn a second. In build mode Q and E always
    strafe; in fighting mode Q drinks a Health Potion and E does nothing.
- Movement keys follow the character's heading, not the camera's.
- The fly camera keeps ordinary mouse-look; holding Left
  Alt frees the cursor. Tab opens the Game Guide (`cmd/emberkeep/guide.go`),
  and F uses what is near (`usekey.go`).
- Coming back from flying turns the character to face
  where the camera looks.
- `view.Reach` visits every block the line passes through, in order, and
  stops the camera 0.25 m short of the first solid one, so it never looks
  through a wall, even one the line only clips at a corner. The camera also
  stays inside the world. Water does not stop it; leaves do.
- The character is sculpted from voxels of 1/32 block, about 1.5 cm
  (`cmd/internal/figure/voxel.go`). That is the size of one pixel of a block's
  texture, so the character and the land have the same grain.
  - Each part is blocked out in boxes at 1/16 block, cut into voxels of
    half the size (`grid.finer`), and softened: voxels on the edges of
    thick parts are removed, so a limb is eight-sided, not square
    (`grid.soften`). Thin things such as a brim or a buckle are left.
  - What only fine voxels can show is then sculpted on (`gear.fineHead`):
    eyes with an iris, lids, brows, a nose, lips and a chin, and a round
    hat brim that curls at the sides. Each body part is its own small model, built in
  code, meshed with hidden faces removed, and hung on a joint: hips, knees,
  shoulders, elbows, waist and neck.
- The character is lit as the land is, by a shader of its own
  (`voxFragmentShader`), from the same sun and sky (`mesh.Sun`). The sky
  lights every face a little, more from above. The sun lights the faces
  turned to it, wherever the character turns.
  - The land's shadows fall on it: `mesh.SunAt` asks whether the sun
    reaches three points up the body, and the answer is followed smoothly
    (`game.lightFigure`), so walking under a tree dims the sun's share.
  - It casts a shadow with its own outline (`cmd/internal/figure/shadow.go`).
    The land's shadows are worked out when a chunk is meshed, so a moving
    body cannot use those. Each frame the character is drawn once more,
    seen from the sun, into a picture of 1024 points each way that keeps
    only how far from the sun each point is. The block shader and the
    character's shader look each point up in it: where the character is
    nearer the sun, the point is in shadow.
  - So the shadow follows the pose, falls across steps and walls, and the
    character shades itself: a hat brim shades the face.
  - The shadow falls only on faces turned to the sun, and fades as the
    character walks into the land's shade. Ground cover and other props do
    not take it.
  - Creases are darkened when a part is meshed (`grid.crease`): a corner
    of a face is darker the more cells crowd it. This is within one part;
    an arm does not darken the body beside it.
- **Dynamic point lights** (#205): the light of the land is baked, so a
  big hit's flash is added in the shaders. `glow.With` puts a small part
  into the block shader, the character's shader and the playground's
  stage shader, in place of a `// GLOW` line, as `figure.WithShadow` does
  for `// SHADOW`. It reads at most 4 lights, as three small uniform
  arrays (`glowAt`: place and reach, `glowCore`: colour and strength,
  `glowEdge`: colour at the reach) and a count, `glowCount`: 12 vectors and
  one integer, well inside what GLSL 330 (the version every shader here uses,
  on Windows, macOS and Linux) allows. `glowLit` gives baked + colour ×
  strength × (1 − d/r)², at most 1.4 times the baked light, summed over
  the lights; `glow.Lit` is the same sum in Go, for tests. Each frame the
  game sets every shader's lights at once with `glow.Shine`, from
  `impact.Glows`. Ground cover and other props do not take the lights.
  - Each voxel is one colour in one of three shades, in small patches
    (`tone`), so a surface looks painted. Skin, eyes and bone are marked
    smooth and vary little. Glowing voxels skip all of this and are drawn
    at full brightness.
- A gear set gives every part its look, and a weapon for the right hand.
  Three sets exist to show the range: Wayfarer, Ironbound and
  Emberforged. M switches between them. Nothing is an item yet: there are no
  gear slots, and parts are not loaded from files.
- The body is `pose.Standard`: 94 voxels tall, just under 1.5 m, with human
  proportions in a heroic style: about six heads high, long legs, a neck,
  and shoulders broader than the waist. The head is 16 voxels each way. The
  physics body is the same size.
- The face is sculpted, not painted: the brows and the nose stand out from
  it, so the eyes sit in sockets.
- The animation scales with leg length: shorter legs take shorter, quicker
  steps and bounce less.
- The body is a skeleton (`internal/rig`): a list of bones, each with a
  parent and the place of its joint. A person is 14 bones
  (`internal/pose/bones.go`). A creature with another shape is another
  list of bones, with no new drawing code.
  - Each frame the pose becomes a stance: how far each bone is turned.
    The rig then works out where every bone is, in ordinary arithmetic
    with no graphics library.
  - The client draws each part where its bone is. `Figure.Where` gives
    the place of any bone in the world, for example a hand. A server can
    ask the same question with no window: that is how a hit will be
    judged.
- A weapon or a shield is an item (`cmd/internal/figure/items.go`), not a
  part of a character. Each character comes with its own, and any
  character can hold any item: a `Figure` says what is in its main hand
  and its off hand. An item sits on a hand bone of the skeleton. Armour is
  still sculpted into the body's parts.
- `internal/pose` gives its pose each frame from the body's speed, split
  into forwards and sideways, its upward speed, and whether it is on the
  ground or swimming. See "The character's animation" below.
- The character turns and runs (`view.Travel`): the movement
  keys pick a direction relative to the heading, and the body faces that way
  and runs forwards at full speed. It does not step backwards or sideways.
  Standing still it keeps looking the way it last ran, until the player turns
  the heading.
- The drawn body turns to that direction over a moment (`pose.Turn`). The
  physics body turns at once.
- The head looks where the camera looks, within limits.
- A character can also come from files (`cmd/internal/figure/modelfiles.go`): a
  folder with one `.vox` file for each part and a `model.json` with the
  joints and the voxel size. `-export-models` writes the built-in
  characters in that form, and they read back voxel for voxel.
  - Each part has its own voxel size (`grid.size`), so a character from
    files can be finer or coarser than the built-in ones.
  - The files are not trusted. Sizes and counts have limits, a part's file
    is opened only inside its character's folder (`os.Root`), and a
    character that fails is reported and left out.
  - [Making a character](models.md) is the guide for the people who make
    them.
- The character is drawn on foot and while flying.
- The character takes no fog.

## The character's animation

The looping Ready stance (`internal/pose/action.go`) is laid over the
movement in fighting mode, and an action is laid over that: a slash, a
chop, a thrust, a block, a cast. An upper-layer action takes over the arms
and the turn of the shoulders; its leg keys are shifts added to the
movement. Each action has a wind-up, a strike and a recovery, and one
moment when its hit lands. Timing and poses, as keys at chosen moments,
come from clip files in
`data/animation/`, built into the game and the server alike (see
[Clip files](animation.md)); what it hits stays in the code. `Action.Hits` says
whether a hit reaches a place, from the reach and the shape alone, with
no graphics: a server can judge a hit with it. The shape is a sector,
given by `Arc` to each side, or a rectangle from the body's middle,
given by its whole width `Wide`. `combat.Lands` adds the width of the
body that is hit, and `combat.Cover` gives the squares of the shape on
the ground. The game does not start
actions yet.

A creature that is not a person (`internal/creature`) uses the same
skeleton code with its own list of bones, read from its `creature.json`
(see "Creatures" in [models.md](models.md)). Each leg swings through one
cycle, and the legs are set apart in time: one after another at a walk,
in pairs at a gallop. Its actions are clip files with joints named by bone
and axis. The files are built in (`models.Creatures` and `data.Animation`)
and read when a program starts, by the game and the server alike; the
creature package reads the `.vox` parts too, without graphics, so a
mistake stops the server as well. The drawing code (`cmd/internal/figure`)
puts one part from its `.vox` file on each bone, whatever the skeleton, so
a new creature needs files and no new drawing code.

`internal/pose` is drawn, not simulated: each movement is a curve, and no
forces are worked out.

- An `Animator` holds the state between frames. `Advance` takes what the body
  is doing; `Pose` returns the joint angles and the height of the hips.
- The stride is drawn from life. A leg's stride is eight moments (`strideAt`):
  the foot meets the ground, the knee gives under the weight, the body
  passes over the foot, the foot pushes off, the heel kicks up, the folded
  leg comes through, the knee drives up, and the shin reaches for the
  ground. A smooth curve joins them (`through`).
- There are three gaits, a walk, a jog and a sprint, each a set of angles
  for those moments. The stride is blended from them by speed. A run folds
  the knee far more than a walk and carries the arms bent.
- Each arm goes with the opposite leg. The shoulders turn against the hips
  (`Pose.Twist`, `Pose.HipTwist`), and the head stays facing ahead.
- The stride runs with the distance covered. A faster body takes longer
  strides and leans further. At a run the feet still slide a little: the
  character is quick for its size, and a stride with no slide would be
  too hurried to look human.
- On the ground the hips sit where the lower foot touches it. In a run the
  body also sinks as a leg takes the weight and floats between steps, with
  both feet off the ground. Feet never go into the ground.
- The legs have no ankle joint. The push off the toes shows as the foot
  leaving the ground a little early.
- The grip keeps the weapon about level as the elbow bends (the
  auto-bend). A clip can turn it off with `AutoBendOff`, to snap the
  wrist itself (rig v2, see [animation.md](animation.md)).
- Going backwards is the same stride run the other way, and smaller.
  Sideways, the legs open and close.
- A dodge roll tucks the body into a ball low to the ground and turns it
  right over (`Pose.Tumble`).
- In the air: a knee comes up while rising, and the arms spread while falling.
- A landing crouches by how fast the fall was. A step down does not crouch.
- In deep water: a stroke and a kick when moving, and treading water when
  still.
- The chest rises and falls with breathing.
- One kind of movement blends into the next over a fraction of a second. A
  test checks that no joint jumps between frames, whatever the input does.
- The animation is for show only. It never changes where the body is, so the
  server does not need it.

## Editing blocks

The rules live in `internal/view` and `internal/build`, with no graphics
dependency. The client calls them.

- `view.Pick` finds the block a line points at, and the empty cell just
  before it, where a new block would go. It walks every cell on the line, the
  same way the camera does. Water is looked through. Leaves are not.
- `view.ScreenRay` gives the line of sight through any point on the screen.
- The server edits groups: cubes of 1, 2 or 4 blocks a side, lined up on a
  grid from the world's origin (`build.Group`), as `proto.Place` and
  `proto.Break` ask.
- The player's brush is not on that grid (#280). `build.PlaceCorner` and
  `build.BreakCorner` anchor it to the aimed face (`view.PickPoint` gives
  the point on it). `build.PlanPlace` and `build.PlanBreak` work out the
  cells an edit changes and those it may not (`build.Plan`); the client
  draws that plan as the preview and carries out the same plan as the edit.
  It asks the server for the brush as the grid cubes `build.Cubes` splits it
  into, so the server's world comes out the same. The server sends each
  changed chunk once while it is still waiting to go (`sendChunk`), however
  many of those cubes changed it.
- `build.Break` turns a group to air and leaves water alone, still or flowing.
- `build.Place` fills the empty cells of a group and keeps blocks already
  there. Water, still or flowing, counts as empty. It changes nothing if any cell it would fill
  overlaps a keep-out box, such as a player's body.
- Each edit lists the chunks to draw again: the changed cells' own chunks, and
  the neighbour chunk for a cell on a chunk border.
- Two building blocks exist besides the natural ones: planks and brick.
  `build.Palette` is the build bar: the blocks a player can place. The
  game draws it with the UI kit (`cmd/emberkeep/buildbar.go`).

In the client:

- In build mode the line of sight through the middle of the screen aims, and
  the mouse is captured for it. A press edits at
  once and a held button edits again every 0.2 s, on a timer that keeps its
  remainder (`holdRepeat`). Presses are read as events: the library's
  `IsMouseButtonPressed`, and on macOS also an AppKit event monitor
  (`clicks_darwin.go`), because there a click pressed and let go between two
  frames is otherwise lost.
- Fighting mode reads presses the same way (#284): with the mouse captured,
  a press of the attack button acts at once. A Bow press begins its
  held draw; letting go fires. Every other basic attack starts at once
  (`fightButtons`). There is no separate tap-to-aim rule.
- Reach is 12 blocks from the eye to the nearest part of the block
  (`view.Near`). The line itself starts at the camera.
- The body's box is passed to `build.Place` as a keep-out box.
- After an edit the client meshes the listed chunks again at once, side by
  side on the workers, and swaps them in in the same frame
  (`scene.remesh`). It first calls the background remesh off
  (`scene.settle`), as the edit writes the world; those chunks go back to
  the front of the queue. A chunk keeps its place in
  the drawing order.
- Editing is off until every chunk has loaded, because the loading workers
  read the world and it has no locking.
- Blocks are unlimited, and nothing is saved.

## Rendering today

- The client generates the land at start, then meshes every chunk on
  background workers, one fewer than the number of processor cores. Chunks
  nearest the camera go first.
- A chunk's mesh has a third part, `Dressed` (`mesh.ChunkMesh`,
  `mesh.BuildLitWith`): the faces of the whole blocks a `mesh.Dresser`
  says fine detail is drawn for (#459, [Fine detail](detail.md)), in
  eight meshes, one for each cell of 16 blocks, so detail can take their
  place cell by cell with no chunk meshed again. A fourth part, `Near`,
  holds in the same eight meshes the faces of blocks that are in detail
  only up to 6 cm (`mesh.DressedNear`: stone, roof tile, slate, lit
  windows), which the client draws while their cell is plain or at
  12 cm. `Parted` and `Coarse` hold the mixed and chipped blocks of each
  cell, with every small cube and at half fineness; the client draws one of
  the two, by distance. `ChunkMesh.Split` says a Dresser was given. `mesh.NewLighter` gives the packed light of a point
  for that detail.
- **Fine detail is drawn (#459, the engine).** Code:
  `cmd/emberkeep/detail.go` (the Dresser, the one builder, the setting
  and the flag), `detail_view.go` (which cells hold detail),
  `detail_jobs.go` (the workers and the uploads), `detail_fittings.go`
  (the pieces players put on their builds) and `detail_draw.go`
  (drawing, F3 and `-bench`). The contract is [Fine detail](detail.md).
  - The game gives the Dresser of the registered recipes
    (`detail.NewSet`) to every way a chunk is meshed, through one
    function, `chunkBuilder`: the loading at start, a re-mesh after a
    change, a chunk a server sends, the workshop's slice and the L key.
    In the plain look, or with Detail off, it gives none and `Dressed`
    is empty.
  - `scene` keeps a chunk's eight `Dressed` parts as eight meshes on the
    card, and its eight `Near` parts as eight more. Each frame a cell is
    drawn either as its detail (shell and pieces) or as its `Dressed`
    part, never both and never neither; its `Near` part is drawn with the
    `Dressed` part, and also under a cell at 12 cm, whose detail leaves
    those blocks out. A cell with only a `Near` part is never made at
    12 cm. A cell is known only when its chunk was meshed with `Split`
    and one of its parts has faces.
  - A cell's sheets (the faces that close a recess at the cell's border)
    are meshes of their own, by side, drawn only towards a cell that is
    not shown in detail with the same shell.
  - The block shader draws a material's grain over detail (`grainOf`,
    uniform `grain`): the palette texture's alpha holds it.
  - `detailView.tend` runs once a frame. It takes what the jobs made,
    frees detail past the budget, picks each cell's level by distance
    (`Policy.LevelAt`, so a cell at an edge does not flicker), and starts
    jobs nearest first: up to `Policy.Jobs` goroutines, one chunk each
    (`detail.BuildChunk`). No job starts while the land loads, while a
    chunk waits to be meshed or sent, or for a chunk that is held back
    (a pop under way) or blocked (the workshop's slice).
  - A finished cell goes to the card within `Policy.UploadBytes` a frame
    (a cell larger than the budget goes alone, in a frame of its own),
    then takes the place of what was drawn in one frame. A cell whose
    level or light changed keeps its old mesh until the new one is on
    the card.
  - **A change to blocks.** `scene.remesh` and `scene.queue` call
    `detailView.changed` with the chunks that changed. Each made cell in
    those chunks, and in the ring of cells round them, has kept a
    signature of the blocks and parts it was made from (the cell and
    `detail.EditReach` blocks round it); a cell whose signature differs
    now is forgotten in that frame and its `Dressed` part is drawn, and
    it is made again by a job like any other. A cell of a changed chunk
    whose signature is the same (only its light changed) is made again
    with its old mesh drawn until then. This is how the client meets
    "an edited block falls back at once": the contract's
    `CellsNear(blocks)` needs the changed blocks, and `build.Edit` and a
    server's chunk carry chunks only.
  - **The world lock.** A job reads the world on its own goroutine, so
    every job is called off (cancelled and waited for) before the world
    is written: in `changed`, before a re-mesh job starts or is settled,
    before the events of a frame that change blocks are applied, and
    before a carved block regrows. A chunk called off twice is made one
    cell at a time on a held job, and that job counts as `scene.meshing`,
    so edits wait for it as they wait for a re-mesh.
  - **The budget.** `Policy.MaxQuads` caps the quads on the card. Past
    it the farthest cells are freed down to `Policy.Refill`, and a cell
    farther than every cell held is not made while it would go past the
    cap, so the edge does not make and free the same cells.
  - Detail is drawn with the block shader and a second material whose
    texture is the detail palette (`detail.Palette`), after the chunks
    and before water, so the sun, shadows, lamps, fog and the hour light
    it as its neighbours. `flowTime` is 0 for that pass, so no palette
    texel moves as water does.
  - Another world (a dungeon, Sparring, a new land), the L key and a
    change of the Detail setting drop every cell and its meshes;
    `scene.unload` frees the palette too. The recipes go with the world:
    `detailView.leave` when the player leaves it, and
    `detailView.enter(realm, land)` when the new one is whole and before
    it is meshed, so a dungeon's or the grounds' places
    (`detail.RegisterRealm`) are found in its own blocks.
  - **`-detail off|low|medium|high|ultra`** sets the quality for one run and
    does not change the setting; without it the Settings choice is used,
    and High when there is none. A picture (`-screenshot`) waits until
    every cell in reach holds its detail.
  - **Counting.** F3 has a line for detail: the quality, cells and quads
    held and drawn, draw calls of detail and those plain parts add, the last
    and the longest job, jobs called off, and the frame thread's last
    and longest time on detail. "Faces drawn" counts a cell's detail quads in place
    of its part's faces. `-bench` prints the same and more after its
    frame times: cells and quads a frame, the most held, draw calls of
    detail and of plain parts, jobs and their times, the frame thread's
    time on detail, the most bytes sent in a frame, the longest a write
    to the world waited, and how long after loading every cell was there.
  - **Measured** (Apple M3 Max, lit look, `-bench 10 -hour 12`, two
    rounds, with the one recipe that exists, planks): Detail off 5.35 and
    5.95 ms mean a frame; High 5.54 and 6.08 ms, with 8 cells and about
    37,500 quads drawn a frame, 478,928 quads held at most (65.8 MB), 15
    draw calls of detail, 0.026 ms a frame on the frame thread and 0.29
    ms at most, and every cell there 0.3 s after loading. Medium 6.14 ms
    and Low 5.87 ms, one round each. The two rounds differ by more than
    Off and High do, so these do not show a cost; they show none larger
    than the noise. Not measured: the slow laptop the budgets are for,
    and the full set of recipes.
- Each frame of loading, the main thread uploads finished meshes to the
  graphics card for 12 ms after the first one (`uploadBudget`,
  `cmd/emberkeep/upload.go`), so loading does not freeze the camera. The
  first upload is not counted, because a graphics driver can make it wait
  for the frame before: when it counted, against 4 ms, some starts on
  Windows sent one chunk a frame and took 80 s, not 5 s. After an upload the
  client drops its own copy of the mesh. Every mesh goes on and off the card
  through `cmd/internal/gpumesh`.
- Chunks behind or beside the camera are not drawn (`view.InView`). Chunks
  hidden behind a hill, and chunks far away, still are, except chunks a far
  piece covers past 256 blocks (see "The far view" below: the Keep's). While the camera
  is over the rock (at or above `worldgen.Lift`), chunks deep in it (under
  block 128, where the caverns are) more than 64 blocks away across the
  level are not drawn either (`underRock`, #368): rock stands between. In
  the same way, while the camera is over the Keep's caverns (at or above
  16 blocks under the Crag's top), chunks in the rock round them more
  than 100 blocks away across the level are not drawn (`keepRock.hides`,
  `Land.KeepHidden`, #433), but for the chunks round the wells, which
  open it from above: a look down a well meets the hall's floor nearer
  than that. Down in the caverns (under that height, within their
  radius) the deep chunks are drawn at every distance: the Underlake's
  bed shows through its water. In the hall (`keepHall`, `Land.KeepHall`)
  the Keep over its roof and the land past the Chasm are not drawn
  (`keepHall.hides`), but for the chunks round the wells; and
  the block shader adds a warm light (`hall`, `hallLight`) to every face
  inside its cylinder, and makes the steep faces of its water (the falls)
  white; the camera's haze there is `hallFog`, warm and far, not the
  caverns' near-black `caveFog`. The falls' spray (`keepAlive.spray`,
  K11) rises at the hall's falls too (`Plan.CaveFalls`).
  Nearer ones are, so a cavern shows down a shaft dug into it.
- Ground cover is drawn in patches of 32 by 32 columns near the camera.
  A patch out of view is not drawn either: each keeps the heights its
  props stand between, and is tested as a sphere (issue #77).
- The debug overlay (F3) and the log's `running:` line give the faces on
  the graphics card and the faces drawn in the last frame. The first
  counts chunks only; the second counts the chunks in view and the ground
  cover in view, so it is the one to compare between machines.
- The mesher emits a face of an opaque block only where it borders a block
  that is not opaque. It reads neighbouring chunks, so faces hidden across a
  chunk border are left out.
- Water goes into a second mesh per chunk, drawn after the opaque one with
  alpha blending. Water shows a face only against air, and, for flowing
  water (#388, `mesh/water.go`), against shallower water. Its surface is at
  `World.WaterHeight`, so shallower water is drawn lower, and a side shows
  from the surface beside it to its own. Faces that are not whole are not
  joined. Flowing water's sides have `TileFlowDown`, whose streaks the block
  shader moves down; its top has the flow tile of the way it runs (to the
  side where the surface is lowest), whose streaks move that way
  (`flowShader`, `flowSpeed` 1.5 blocks a second).
- The world's bottom and its four outer walls are never drawn. The top is open.
- `mesh.BuildAsync` meshes a list of chunks on background workers. The world
  must not be written while it runs; there is no locking yet.
- **Joined faces** (greedy meshing, #191). The mesher goes through each
  chunk one slice at a time for each of the six sides
  (`internal/mesh/join.go`). Faces of whole blocks in a slice that have the
  same tile, the same alpha and the same colour at all four corners are
  joined into rectangles, as large as they go. A face whose corners differ
  in colour (a nook, a shadow's edge, the broad patches of light in the lit
  look) is never joined, because a larger face would spread its shading
  over its neighbours. Each face, joined or not, is two triangles. Parted
  blocks join their small faces on their own (see "Joined faces" under
  "Carving"); props are not joined.
- A joined face keeps the look of its blocks. Its texture coordinates run
  on past its tile, one tile per block, and a second coordinate
  (`mesh.Mesh.Repeats`, uploaded as raylib's second texture coordinate)
  counts the blocks along the face. The block shader takes one tile's width
  off per block counted, so the tile is laid again on each block, exactly
  as on a face one block wide, which keeps a count of 0. The mipmap level
  comes from the running coordinate, so it is the same as before too.
- Lighting is a fixed brightness per face direction, stored in vertex colours.
  It stands in for real lighting.
- Up close, texture pixels are point-filtered so they stay crisp squares. Far
  away, mipmaps are used so the ground does not shimmer.
- Blocks are drawn with the client's own shaders, for two reasons that both
  come from keeping all textures in one atlas:
  - With anti-aliasing on, a pixel on the edge of a face is sampled just
    outside the face, which lands in the neighbouring tile. The shader
    interpolates the texture coordinate at the centroid to stop this.
  - The smallest mipmaps blend neighbouring tiles together. The shader picks
    the mipmap level itself and stops at `atlas.MaxMipLevel`, where each tile
    is one pixel.
- Unused cells of the atlas are a muted ground colour.
- The atlas is 75 tiles a side (2400 pixels): the built-in tiles, then
  three for each custom block (My Blocks, #297), which show a pale canvas
  until painted. See "Custom blocks".
- Distant blocks fade into the sky colour. The fade starts 45 m away and
  never fully hides the far mountains. With the camera under water the fog is
  blue and hides everything past 28 m, and the view has a blue tint.
- The water surface is not drawn from below.
- A block ID with no definition is drawn solid with a magenta checker, so bad
  data is visible.

### The far view (#368 part 6, the Keep's in K4)

The way to see something big from far away, built for the Keep (see
[keep.md](keep.md), "The far view"). The Keep is its only far piece (K4,
#431).

- **A far piece** (`cmd/emberkeep/far.go`, `farPiece`) is a box of the
  world, grown to whole chunks, with an outline, its lights and maybe a
  beacon. A round piece (`round`) is only the columns of chunks whose
  nearest point is within `round` of its middle across the level. The
  scene drops them all with the land (`clear`, `unload`).
- **The Keep's piece** (`keepFarOf`) is the columns within the Crag's
  reach (`keep.Plan.CragReach`, 276 blocks: the Crag's radius and its
  cliff's most out) from block 224 to the top of the world: the Crag over
  the land and the whole Keep on it. The cliff under block 224 is below
  the land seen from the plots and stays as its chunks. The piece is made
  from the blocks the game already has (`makeKeepFar`), so nothing more
  is sent on join. A worker makes it while the land's first meshing
  runs, as that meshing reads the world; the land is not loaded
  (`loadProgress.far`), so nothing edits the world, until it is on the
  graphics card. It is made again each time the player comes back to the
  land. A lever that moves Keep blocks (K8) will have to make it again.
- **The outline** is `mesh.SilhouetteOf`: the box cut into cells of 4
  blocks (2 m), a cell solid when at least half its blocks are opaque, in
  the look of the opaque block it has most of. The Keep's three shades of
  stone, its moss stone and the courtyards' paving count as one, and its
  two of rock as one (`farLook`). Faces are made only
  in the piece's columns, where a solid cell meets one that is not, in
  the box or just outside it, so the inside and the sides against the
  ground round it cost nothing. Faces of one look side by side are
  joined, as in the chunk mesher. The same blocks always give the same
  outline. Its options (`mesh.Outline`): `Columns`; `Look`; `Surface`, a
  cell in the look of its blocks open to the air (the Keep's: roofs show
  their slate and tile, not the stone under them); `Skip`, blocks left
  out as air because another mesh draws them; `Fill`, air no open air
  reaches through cells filled, so closed rooms and halls make no faces;
  `Buried`, cells nobody outside sees into, counted solid (the Keep's:
  the rock round its caverns, whose hall the wells open to the air, #433);
  and `Lit`, faces with the
  light codes of the open sky and the sun (as `BuildLit`'s), drawn with
  the lit chunks' decoding so the hour lights them in either look.
- **The Keep's towers** with cones are drawn smooth from the plan, in the
  same mesh: `keep.Plan.Rounds` gives each body, cone over the eaves,
  turret and iron spike as a round solid that narrows evenly
  (`mesh.Rounds`: 16 sides on the great towers, 12 on the others, a
  pointed spike, and an underside only under a big cone's eaves), and the outline skips their
  blocks (`keep.InRound`, a test holds it covers every block of their
  roofs). `keep.Plan.Panels` gives their banners and rows of window slits
  as flat faces (`mesh.Panels`); a lit slit glows at every hour. Cells of
  4 blocks lost the cones' points and made the towers fat. The Keep's far
  mesh has 29,876 triangles (cells 23,612, towers 3,696, panels 2,568),
  under its budget of 30,000 (`keepOutlineMost`, a test with 1 and 18
  players).
- **Its lights** are `mesh.FarLights`: for each face of a cell with lit
  windows or lanterns in it facing out, a flat square a quarter block out
  from the face, warm, brighter the more of the face glows (full at a
  fifth). By night they are drawn after the water, added to what is
  behind them, dimmed by the fog at their distance, and hidden by what
  stands in front, so the Keep's hundreds of windows glow from every plot.
  The Keep's have about 15,000 triangles (budget 16,000), drawn only by
  night.
- **Past 256 blocks** (`farNear`, from the camera to the nearest point of
  the piece) the outline is drawn and the chunks it stands for are not;
  their water is, so the waterfalls still fall far away. Nearer, the
  chunks are drawn as usual. The Keep is far from about 580 blocks from
  its middle: from the farther plots.
- **The fog round the Keep.** By night the block shader's fog is
  lighter within the Crag's reach (`farZone`, the shader's `farZone` and
  `farFog`, at the night's share, `look.Stars`; by day the Keep takes the
  air's fog and fades into its blue with distance as the land does):
  `keepFog`, which starts where the air's does and covers at most 45% of
  a colour, at 1200 blocks, so the Keep reads against the sky from the
  farthest plot. It fades back to the air's fog by 24 blocks past the
  Keep's whole reach (the far side of its Chasm and its guardians). It is
  the same near and far, so there is no seam where the outline meets the
  chunks. It is off under water and fades in caverns. The land's mist
  over hexagons that are not placed still applies.
- **The beacon** is the Heartfire on the Spire (`Land.KeepHeartfire`,
  over block 511): a flame of four soft tongues, 28 blocks tall, that
  flicker, drawn after the land with additive blending and no fog. It is
  depth tested, so a hill or a tower in between hides it; the glow in the
  air over it is not, as light in the air shows over what hides a fire.
  It is at least 8 pixels tall at any distance in a 720-pixel-high window
  (`beaconHeight`), and its own size up close. It burns by day at 40%
  (`heartfireLight`) with grey smoke rising and drifting east, and by
  night at full, with a wide glow and a faint column of light 640 blocks
  up into the sky.
- **Cost.** Measured in [keep.md](keep.md) ("Measured (K4)"): about the
  same frame time in the usual flight, and less from a far plot, where
  the Keep's chunks are not drawn.
- **`-old-land -bench 10 -bench-still -players 18 -x 940 -z 1540`** measures the
  frames from player 1's plot looking at the Keep; add `-hour 23` for
  the night.

## Custom blocks (My Blocks, #297)

Each player can paint up to 100 blocks of their own. This section is the
storage and the server; the game's painter is described in
[ui.md](ui.md).

- `world.BlockID` is 16 bits. IDs below 256 are built-in block types.
  Player o's slot s is `world.CustomBase + o*100 + s` (`world.Custom`),
  for players 0 to 17 (`world.CustomOwners`, kept equal to
  `worldgen.MaxPlayers` by a test). Every game and server works the IDs
  out the same way, so no table is sent.
- Each custom block has three atlas tiles (top, side, bottom) after the
  built-in tiles, at fixed places (`BlockID.CustomTiles`). A custom block
  is solid and opaque.
- A chunk still keeps one byte a block. A custom block is stored as the
  byte 0xFF, with its ID in a small map on the chunk, so the world uses no
  more memory until custom blocks are placed.
- Chunk bytes are form 5 (#459; the ordered runs began in form 3, #423):
  after the form, one byte says the order
  the runs go in, and each chunk is written in whichever of three orders
  takes the fewest runs: along X (the stored order, best for flat
  layers), up each column (best for walls and towers) or along Z. A
  wall that a row crosses costs two runs a row along X, about 4 KB a
  chunk, but a few runs going up. The encoder counts the changes in each
  order eight bytes at a time; encoding every chunk of a world for one
  player takes about 0.16 s on an M3 Max (0.12 s in form 2), and the
  chunks sent on joining were 3.46 MB, not 4.97 MB (seed 1, with the
  Keep of K1). Each run's block is a uvarint (introduced in form 2,
  #297). `World.LoadChunk` reads only forms 5 and 6; the pre-fine-detail
  chunk forms 1 to 4 are refused.
- Chunks are sent in chunk form 6 when it is shorter (#429,
  `world.AppendChunk`): after the form, a uvarint gives the length of the
  chunk's form 5 bytes, then those bytes packed with deflate at its
  fastest level, each chunk on its own. A chunk under 64 bytes, or one
  that packing does not shorten, is sent in form 5. The reader refuses a
  length over the most a chunk's runs can take, a stream that gives more
  or fewer bytes than its length, and bytes after the stream. The land
  for one player sends 1.77 MB on joining, not 4.37 MB (seed 1, with the
  Keep of K5), and packing every chunk takes about 65 ms on an M3 Max.
  The save keeps chunk form 5 (`world.AppendRuns`), and so do blueprints
  and the workshop rooms in it (`build.TakeBlueprint`): the save is
  gzipped whole, packed chunks would not gzip.
  The `Place`, `PlacePiece`, `FillBox` and `ReplaceBox` messages send
  blocks as uvarints too.
- A painted block is a `myblock.Block` (`internal/myblock`): a name, a
  16 by 16 or 32 by 32 picture of colours from `myblock.Palette` (one
  byte a pixel), one face for all sides or a top, a side and a bottom,
  and a finish (matte, speckled, outlined). `Block.Tile` paints a face as
  a 32 by 32 tile; a finish is applied then, not stored.
- The server keeps each player's blocks (`internal/server/myblocks.go`).
  `PaintBlock` keeps one in a slot and `ForgetBlock` empties a slot, from
  any world. Each change is told to every player as `MyBlock`, and a
  player who joins is told every player's blocks, so everyone sees the
  same blocks. The picture is checked (`Block.Check`) and the name is
  cleaned as a blueprint's is.
- A custom block may be placed (`Place`, `PlacePiece`, `FillBox`, the
  `To` of `ReplaceBox`) only by its owner, and only while its slot is
  painted. A forgotten block's placed copies stay and look unpainted.
  A blueprint holds the IDs, so a stamped copy keeps the blocks' look.
- The saved world keeps each player's blocks (form 4 and later).

## Light and ground cover

- `mesh.BuildLit` draws the same cubes as `mesh.Build`, with light in the
  vertex colours. `mesh.BuildAsyncWith` takes the mesher. The L key, or
  `-look plain`, switches to `Build`: every face lit by its direction only,
  and no ground cover. Changing the look meshes the whole land again.
- **Light.** Each corner of the block grid gets sky light, less in a nook
  (more than four of the eight cells round it full), and sun light if a walk
  towards the sun through the blocks finds nothing in the way within 72
  blocks. The walk starts 1.9 blocks out, so a single step casts no shadow
  at its own foot. A face multiplies the sun light by how squarely it faces
  the sun. Broad patches of slightly lighter and darker ground break up
  large areas of one block.
- **Under rock it is dark (#368).** A corner with more than 8 opaque blocks
  over it (the fewest of the four columns that meet there) loses the sun
  and the sky's light by degrees, to 30% of the sky's light with 24 or
  more, deep in a cavern (`mesh.darkness`). Under a roof, a canopy or a
  ledge it stays light. A chunk counts the opaque blocks over each column
  once, a chunk stored as one block at a time. Water faces are darkened
  the same way. The fog turns from the sky's to a warm dark as the camera
  goes under rock (`mesh.Darkness`, `caveFog`), and the sun on the
  character fades too (`mesh.SunAt`).
- **Glowing blocks.** A block that glows (`BlockID.Light` above 0: ember
  ore 7, a lit window 7, a torch, a lantern and a hearth's embers 9) is
  drawn in its own light and lights what is round it with a warm light
  (#368, #400). The light spreads from each glowing block one block a
  step through the cells that let light by (`World.Covers` is false: air,
  water, a torch, a block with pieces gone), one level weaker each step,
  so it goes round a wall and through a door, and never through rock
  (`mesh/lamp.go`, `findLamps`). It is worked out for the chunk and
  `world.GlowReach` (9) blocks round it each time the chunk is meshed; a
  path that leaves that box and comes back is not followed. A whole face's
  corner takes the mean of the four cells in front of the face that meet
  there; a small cube's face, the cell in front of it. The light is
  strongest next to the block and falls off as the square of its level,
  so a torch makes a pool 2 or 3 blocks round that fades out by about 7.
  Its colour at full strength (`glowLight`, 1.4, 0.72, 0.26) is more than
  white in red, so the pool reads as firelight on grass and stone at
  night; by day the sky and the sun already give near full light, the
  sum is held at full, and the pool barely shows. Ground cover takes the
  same light (`mesh.LampsNear`): a prop's vertex alpha is the lamp light
  over its column, which the prop shader (`props.go`) adds to the hour's
  tint. A chunk counts its glowing blocks
  (`Chunk.Glowing`), so the mesher looks through only the chunks round it
  that have some.
- **Torches and lanterns** have a shape (`BlockID.Shape`, a fixed set of
  small cubes: a stick 2 small cubes square for a torch, a box 4 square
  and 6 tall with a ring for a lantern). They are not solid and not
  opaque; the mesher draws them as a block with pieces gone (`addPart`),
  with their own tiles on every face, and water beside one still shows
  its face. With a brush under a block the game aims at whole blocks
  while one is held (`lookAt`).
- **The light is baked in parts (#400).** A lit chunk's vertex colour
  holds three numbers, not a colour (`mesh.LightCode`, `mesh.code`): red
  is the sky's light (with nooks, the dark under rock and the patches),
  green the sun's (facing, shadow, dark, patches), and blue the light of
  glowing blocks near; a blue of 255 marks a face that glows itself. The
  block shader turns them into a colour with the hour's colours of the
  sky's and the sun's light (see "Day and night"), so a chunk is never
  meshed again as the day passes. Water's grey is packed as sky and sun
  light that make a grey. The full day gives back the colours of before,
  within a step of rounding (`mesh.Decode`, `mesh.ToDay` for a tool with a
  shader of its own). Everything else the block material draws (the plain
  look, the far outlines, the overlays) has its light in its colour and is
  multiplied by the hour's share of the day's light (`dayTint`).
- **Limits.** The land's shadows are cast from one direction, worked out
  when a chunk is meshed: the sun passes that way at 14:00, and at other
  hours, and at night for the moon, the shadows stay where they were. A shadow is only worked out again when
  its own chunk is meshed again, so an edit can leave a stale land shadow in
  another chunk. The same holds for the dark under rock: digging a shaft
  into a cavern changes the light in other chunks only when they are
  meshed again. Placing or digging out a glowing block draws again every
  chunk its light reaches (`world.GlowReach`, `build.Edit.GlowChanged`),
  and so does any edit within `world.GlowReach` of a chunk that has a
  glowing block, since a wall put up or taken down changes where the light
  goes.
  The character's moving shadow is separate, as described
  above. Ground cover casts no shadow.
- **Ground cover.** `cmd/emberkeep/props.go` scatters tufts, flowers, bushes
  and stones on natural ground, by a hash of the column, and lights each by
  `mesh.TopLight`, with the light of torches near in its alpha (#400). Each patch of 32 by 32 columns is one mesh, made when the
  camera comes within three patches and freed when it leaves. A patch is
  made again when a chunk in its column is edited. Nothing collides with
  ground cover.
  Under leaves the floor of the wood is laid too, with Detail at Medium or
  finer (`props_forest.go`, [Trees](trees.md)).
  With Detail on, a meadow and the ponds' shores stand beside the props
  (`cover*.go`, [ground-water.md](ground-water.md)), in the same light.
  Near a hearth the grass is drawn mown and lighter (`tended.go`,
  [meadow.md](meadow.md#the-home-beside-it)).

## Day and night (#400)

The land has a day and a night. The sun and the moon go across the sky,
the sky's colour follows the hour, with sunrise and sunset colours and
stars at night, and the light on the land follows it.

- **The server owns the time.** It counts the phase of the day, 0 at
  sunrise to 1 at the next, on with `Tick` (`internal/server/daytime.go`),
  keeps it in the saved world and tells every player
  (`proto.Clock`, protocol 20) when they join and every 30 seconds
  (`proto.ClockEvery`). A game runs the clock on itself between
  (`daytime.Clock`), so every player sees the same hour. Nothing the
  server decides depends on the hour.
- **A short, gentle night.** A whole day takes 20 real minutes
  (`day_minutes`; the host sets it with `-day-minutes`, 2 to 240). The day,
  06:00 to 18:00, takes 75% of it (`day_share`): 15 minutes. The evening,
  the night and the dawn share the other 5, and real dark (19:30 to 05:00)
  is about 4 minutes. The night is never black: the sky's light stays at
  a third or more of the day's, blue, and the moon's light takes the sun's
  part. A new world starts at 08:00.
- **The look by the hour.** `internal/daytime` reads
  `data/daytime/daytime.json`: keys at some hours, each with the sky's
  colour overhead, the horizon's (which is also the fog's), the share of
  the day's sky light and sun light for each colour, and how bright the
  stars are. Between two keys the look is mixed, smoothly (`At`).
  `cmd/emberkeep/daylight.go` sets them each frame: the sky's gradient,
  the air's fog (the far view's lighter fog keeps its distances and takes
  the colour), the block shader's light, the characters' light
  (`figure.Daylight`), the ground cover's and the animals' tint, and
  draws the sun, the moon and the stars first in the 3D view, writing no
  depth, so the land covers them.
- **Where the sun goes.** It rises low towards -z, passes high over and
  sets towards +z (`daytime.Tuning.Sun`), on a circle tipped 25° from
  overhead and turned so it passes through the direction the land's
  shadows are cast from at 14:00. The moon is opposite.
- **Other worlds.** The workshop, the training grounds and the dungeons
  keep the full day's light; the hour is the land's. `-hour H` shows the
  land at hour H, standing still, for pictures and the frame bench.

## Wildlife (#387)

Harmless animals make the land feel alive: rabbits, squirrels, deer,
frogs, hedgehogs and foxes on the ground, songbirds, crows and owls on perches and in the sky,
butterflies and fireflies in the air, and fish in the ponds.

- **On each computer only.** Nothing is sent and the server knows nothing
  of them. `internal/wildlife` divides the land into cells of 16 by 16
  columns. A cell's groups come from a hash of the world seed, the cell and
  the time of day alone, so every computer places the same animals in the
  same land, and a cell left behind and come back to holds the same ones.
  How they move after that is each computer's own: two players may see a
  rabbit in slightly different places. A flock crossing the sky comes from
  the seed and the wall clock's slot of 45 seconds, so players together
  see it at the same time.
- **Where.** A column's habitat is read from the world as it is now, with
  what players built (`Terrain.Column`): meadow (grass in the open), woods
  (grass under a crown), woods_edge (grass in the open with a tree 6
  blocks away or nearer), hearthside (any ground of the land by a player's
  hearth, sand and rock too), shore (grass or sand with water 3 blocks away or
  nearer), water (2 blocks deep or more), and perch (the top of a crown, or
  of something built 2 blocks tall or more: a wall or a roof). No animal is
  placed in the fogged land, in a dungeon, the grounds or a workshop, nor
  on the Keep: a column whose ground is one of the Keep's blocks, or stands
  on one (the Crag's grass and trees), is no habitat and no perch.
  Biomes are not built yet: `Terrain.Biome` and each kind's `biomes` are
  the hook, and every kind lives everywhere until biomes exist.
- **When.** The day's animals are out by day, and the night's (fireflies,
  owls, and the frogs, deer and fish that are out at any time) from 19:30
  to 05:00 on the land's clock (`daytime.Tuning.Night`, #400): the game
  calls `Herd.SetNight` each frame. `-wildlife night` shows the night's at
  any hour, for pictures. An animal takes the hour's share of the day's
  light on top of the light of the ground under it.
- **Their own hours (#504).** The hedgehog (16:30 to 10:00) and the fox
  (at dusk and dawn, and about a third of them by day) have `when` "hours".
  Their groups are the cell's visits (`visits.go`), from the seed and the
  cell alone, apart from the day's animals and the night's: they stay when
  those change over. Nobody sees one appear or vanish. A group whose hour
  comes while its place may be seen walks in from past `draw_blocks` (60),
  or from 33 blocks off behind the camera; with no ground there it tries
  again 5 seconds later. One whose hours are over walks off, and is gone
  once it is past `draw_blocks`, or 30 blocks off behind the camera. The game
  gives the hour (`Herd.SetTime`) and the way the camera looks (`Herd.Ahead`)
  each frame. These kinds stand and step on natural ground only, never on
  what a player built.
- **By the hearth (#504).** A new world starts at 8:00, and a family stays
  by its hearth at first. So a kind may have a greater chance in the cells
  within `hearth_blocks` (22) of a player's hearth
  (`groups_per_cell_by_hearth`). `TestAFamilyMeetsOneInItsFirstTenMinutes`
  walks a keeper about the hearth for the first ten minutes of 40 worlds:
  a hedgehog comes within 20 blocks and into view in 35 of them, a fox in
  29, and one or the other in all 40. Over the lands of 8 other seeds, with
  20 walks each (`go test ./internal/wildlife -run FamiliesOfManyLands
  -many-lands 8 -v`), one or the other is met in 95% to 100%, a hedgehog in 85%
  and a fox in 15% to 75%: a plot with few trees has few foxes.
- **How they act.** A keeper nearer than a kind's `shy_blocks` frightens
  it. A keeper running faster than `running_blocks_s` (11; a walk is 9, a
  sprint 14) frightens it from `wary_blocks`. So a keeper who walks can
  come close, and one who sprints sends everything off. Ground animals
  rest, graze and go about within `wander_blocks` of where they were
  placed, and flee away from the keeper, stepping up or down one block at
  most; a frog that flees into a pond dives and is gone. A perched bird
  takes off with its whole group when frightened or when its perch is
  broken, climbs, and is gone once far away. Butterflies drift away; fish
  dart away inside their pond. A hedgehog does not flee (`fright` "curl"):
  it rolls into a prickly ball, waits, peeks out and goes on, though the
  keeper stays; only one who runs makes it curl again at once. When it stops
  it sniffs along the ground, and its young walk behind it in a `row`. It waits
  12 seconds for one that is held up, then goes on; the young one follows
  again when it can. A fox
  sits with its tail round its feet and watches whoever is near, or creeps
  and leaps on nothing in the grass, where the ground is level. It runs off
  with its tail out, and sits and looks back. It hunts nothing. These are
  general (`habits.go`): any kind that hops or runs may have them. The free camera frightens nothing.
- **Never in the way.** Animals are only drawn. Nothing collides with
  them, a click never aims at them, and nothing can harm them.
- **Cost.** Animals live within `reach_blocks` (72) of the camera, and at
  most 4 new cells are placed a frame, the nearest first, so walking into
  new land costs little. Each frame `cmd/emberkeep/wildlife.go` draws at
  most `visible_cap` (40) of them, the nearest within `draw_blocks` (60)
  that are in view. Each part of each figure, in each tint, is a mesh made
  once at the start; an animal is one draw call per part, lit by
  `mesh.TopLight` of the ground under it, as ground cover is.
- **Figures.** Each kind's figure is boxes of small voxels on parts
  (body, head, front and back legs, wings, tail, the tip of a tail, and the
  ball of one that curls up) in the data file. The
  drawing turns each part about its joint by its role: legs swing, wings
  flap, a tail sways and a head dips. `Animal.Hold` (`pose.go`) says how
  each part is held, for the poses too: sitting, creeping and rolled up.
  `scale` sizes a figure;
  `-wildlife gallery` with `-screenshot` draws one of each in a row in
  front of the camera, and `-wildlife gallery:fox` (or `gallery:hedgehog`)
  that one in each of its poses.
- **Duck Families** (#570) are not of this file: they are the creature model
  `duck_family` on the Mossy Meadowlands' streams, drawn only by the game
  (`cmd/emberkeep/ducks.go`). The server knows nothing of them, so nothing
  can aim at one, hit one or be hit by one, and nothing collides with them.
  `wildlife.NewDucks` makes a round from a stream's points and width: up one
  side and back down the other, swimming, with a waddle and a rest on the
  bank. `On` gives the place from the land's time of day, so every player
  sees them in the same place. The ducklings are part of the one model and
  follow in a line. Where the bank is built on they turn off to the water in
  good time, and they swim under a bridge. `duckStand` works that out from
  the land alone and keeps nothing between frames, so it is the same for
  every player too. A stream under 8 blocks long has none. `duckStreams` in `ducks.go` gives the
  streams: none yet, until the meadow's plan does. `-wildlife ducks` with
  `-screenshot` puts one family on the water in front of the camera, and `-life-at`
  picks the seconds of its round.

`data/wildlife/wildlife.json` (version 1) holds every number and figure.
Top level: `visible_cap`, `reach_blocks`, `draw_blocks`, `cell_blocks`,
`running_blocks_s`, `flock_every_s`, `flock_chance`, `hearth_blocks` and `kinds`. Each kind:
`id`, `name`, `habitats` (meadow, woods, shore, water, perch, sky,
woods_edge, hearthside),
`biomes` (empty: every biome), `when` (day, night, any or hours),
`groups_per_cell`, `group_min`, `group_max`, `spread_blocks`, `move` (hop,
run, fly, flutter or swim), `speed_blocks_s`, `flee_speed_blocks_s`,
`shy_blocks`, `wary_blocks`, `wander_blocks`, `height_blocks` (the low and
high height of a flier over the ground, or a fish's depth), `glows`,
`scale`, `tints` (#rrggbb) and `figure`: parts, each a `role`, a `joint`
in voxels and `slabs`, each a `box` (x0, y0, z0, x1, y1, z1, both corners
in, x forwards, y up, z to the right) and a `colour` (#rrggbb, or `tint`
for the animal's own). A kind may also have: `hours`, with `when` "hours",
each `from`, `to` (over midnight too) and the `share` of its groups that are
out; `groups_per_cell_by_hearth`; `fright` (flee, the default, or curl, which
needs a part `ball`); `habits`, each a `do` (sit, pounce or sniff) and the
`share` of the times it stops; `row` (`gap_blocks`, and the `size` of the
young); and on a leg `opposite`, so it swings against the others of its
role. The reader checks every range, that perches and
the sky are for fliers and water for swimmers, and that a figure has one
body. `playground -validate` checks it.

## Parted blocks

A block can also hold small cubes of several types, and small things made
of 3 cm voxels: see [Building in fine detail](fine-building.md).

A block can lose pieces (`internal/world/part.go`).

- A parted block is a grid of `world.Parts` = 8 small cubes along each side,
  stored as 64 bytes of bits, and for a block of several types also its list
  of types and 1, 2 or 4 bits a cube (`world.Part`, `mix`). Only blocks that
  have lost something, or are of several types, store one, in a map on their
  chunk, so a chunk with none costs nothing to ask about. A Part is never
  changed: an edit stores a new one, and a clone of the world shares them.
  `Set` makes a block whole again.
- `World.Carve` takes small cubes out. A block with none left becomes air.
  `World.Covers` reports whether a block hides what is behind it: a parted
  block does not.
- `build.Chip` follows a line to the first small cube that is still there
  and takes a ball of them, from every block the ball reaches. The C key
  makes the left mouse button do this, with a ball 0.45 blocks in radius.
- Both meshers draw a parted block as the faces of its small cubes
  (`internal/mesh/part.go`). An outer face keeps the block's texture, lined
  up with its neighbours. A face that was inside shows the block's underside
  texture, so the inside of grass is earth.
- `World.TopLayers` and `World.SetTopLayers` read and set the top two
  layers of a block as two 64-bit masks, one bit per column: the form
  carving uses (see "Carving").
- The brushes under a block (1/8, 1/4 and 1/2: `build.Brushes` holds every
  brush as its size in small cubes) build with small cubes
  (`internal/world/piece.go`, `internal/build/piece.go`). `World.AddPiece` puts one small cube into air
  (the block takes the cube's type and holds only that cube) or into a
  parted block of any type; a block of one type that is full again forgets
  its grid. `World.TakePiece` takes one out.
  `build.PickPiece` walks the line through the grid of small cubes, at 8
  times the scale of the block walk, and gives the cube hit and the one
  before it. `build.CanPlacePiece` is the rule the preview and the edit
  share. The messages are `proto.PlacePiece` and `proto.BreakPiece`
  (protocol 8), with `Size` (protocol 9): 1, 2 or 4 small cubes a side,
  a cube lined up on that grid inside the block (`Piece.Align`,
  `build.PlacePiecesIf`, `build.BreakPiecesIf`). The server refuses any
  other size, checks the land and bodies as for `Place`, and sends the
  true block back when it refuses or adds only part of the cube.
- Physics meets small cubes one by one (`physics.blocked`): a body
  stands on chipped and carved ground at the height of what is left, and
  bumps into built small cubes. `World.Firm` (a solid block with at least
  half of its small cubes) is still what the camera and `physics.Spawn`
  use. Nothing solid, even one small cube, may be placed or stamped into
  a body. A body walks up a step of up to a block; where there is no
  headroom to rise a whole block it tries lower rises, a small cube at a
  time, so a low doorstep under a low lintel can be walked over
  (`Player.walk`).
- Parted blocks are saved with their chunk.
- **A chunk keeps the bytes it was last written as** until it changes
  (`Chunk.written`), as the save has them and, once sent, as a player gets
  them. So an autosave and a join write only the chunks that changed since
  the last, and copy the rest. `BenchmarkTwelveMixedPlots` and
  `BenchmarkSnapshotOfAFullServer` (`internal/world`) measure it: with 12
  plots of 11,060 blocks of 4 types, packing the plots' chunks takes 13 ms
  for a save and 46 ms for a join with nothing kept, and
  `Server.Snapshot` takes 163 ms the first time and 7 ms after an edit of
  one block (M3 Max, 23 December 2026, with the land of 12 players, 12,806
  chunks).
- **Not done.** Block picking
  for the whole-block brushes treats a parted block as whole. Parted blocks
  let sunlight through, and chips drop nothing.

## Workshops (protocol 8)

A workshop is a player's own place to build (`internal/workshop`,
`internal/server/workshop.go`).

- `workshop.Build` makes the place: a stone floor with a sand line every
  4 blocks, a sand rim, and nothing else. `workshop.Inside` is the room to
  build, 32 by 32 blocks and 32 high above the floor. The server and the
  game both ask it, so the preview and the rule agree.
- `proto.Travel{To: proto.Workshop}` from anywhere but the workshop goes
  there; `Travel{To: proto.Land}` comes home. The server
  makes the workshop the first time and keeps it in `Server.workshops` by
  player number. The room's build is saved with the world (form 3, #296).
- Inside the server the player is in a world numbered from their own
  number (`workshopIn`), above every number a game can name. The rules
  that tell the players of one world about each other (`tellIn`, `meet`,
  the chunks an edit sends) then keep each workshop to its owner. The
  game is told `proto.Workshop` in `Entered`.
- `Server.Handle` edits the world the player is in: the land, with
  `MayEdit`, or their workshop, with `workshop.Inside`. Both mark the
  world to be saved, and so does a Load into the workshop.
- The game arrives flying, with the camera above and behind the body, in
  build mode. The camera looks `workshopAim` blocks into the room, within
  `armReach`, so the first click places (`workshopArrival`). B is refused
  there and the build bar does not show its key. The scene draws the
  room's edges as thin gold lines (`drawRoom`).
- Undo and redo (protocol 10, `internal/server/undo.go`): a step is the
  room chunk's bytes from before it. The game sends `proto.EditStep`
  when a mouse button is pressed, here or on the land (`markStep`), not while
  it repeats; the first edit after it that changes something pushes the
  room's bytes, and later edits join that step. `LoadBlueprint` is a step
  of its own. `proto.Undo` and `proto.Redo` put the room back and send
  the chunk; they are refused, and answered with `proto.StepAside`, while a
  small cube that is not there now would come back into a body. A new step clears the redo list. At most 64 steps (`maxSteps`);
  the history is not saved.
- The toolbar (`cmd/emberkeep/toolbar.go`) is drawn at the top of the
  screen in the workshop and used with the mouse free. Save, Save as new
  and Load reuse the Guide's blueprint code on the bar's chosen
  blueprint. `proto.ClearRoom` and `proto.MirrorRoom{Axis}` (protocol 10)
  edit the whole room as one step (`Server.roomStep`, with
  `build.ClearBox` and `build.MirrorBox`, which mirrors small cubes in
  their block too). An edit that would put a new small cube in a body is
  put back at once and answered with `proto.StepAside`.
- The toolbar's second row (`cmd/emberkeep/boxtools.go`) works on a box
  chosen with two clicks. `proto.FillBox`, `proto.ReplaceBox` (one undo
  step each, through `roomStep`; `build.FillBox`, `build.ReplaceBox`) and
  `proto.CopyBox` are clipped to the room (`build.Within`). A copy
  (`build.TakeBox`) is a `build.Shape` kept per player while connected
  (`player.clipboard`) and pasted with `proto.Stamp{Slot:
  build.Clipboard}` (-1); the game keeps its own copy for the preview.
- The layer slicer is the game's only: the room's chunk is meshed from
  `workshop.Sliced`, a copy without the hidden layers (`scene.builder`),
  and the pointer aims at the same copy (`game.aimWorld`), so hidden
  blocks are neither drawn nor clicked. It ends on leaving the workshop.
- Undo on the land (protocol 28, `internal/server/landundo.go`): a step is
  the blocks that the edits after one `proto.EditStep` changed, each as it was
  and as it became (`build.Step`), so what friends and water did to the land
  round them stays. Every edit asks `build.May` of a block before it changes
  it; the `recorder` is that May, and keeps the block as it was. `Undo` and
  `Redo` go through the normal edit path, so everyone on the land is told. A
  block that changed since is left alone. While something solid would come
  back into a body the whole step waits, and the player is told
  `proto.StepAside`. A player has 16 steps (`maxLandSteps`) of 65,536 blocks
  in all (`maxLandBlocks`), forgotten when they leave.
- The game's nudge offset (`game.nudge`, `placing.go`) moves a copy's place
  before it is sent as `Stamp.At`; the server sees only the final place.
- What an edit tells (protocol 28): an edit of one block, and a refused
  request for one, tell that block (`proto.Cell`, `sendCell`); larger ones
  tell the chunks. A block whose chunk still waits to be sent joins it, so
  a brush asked as several cubes never shows a chunk half done.

## Blueprints (protocol 8)

A blueprint is a build saved from a workshop (`internal/build/blueprint.go`,
`internal/server/blueprint.go`).

- The workshop's room is exactly one chunk, `workshop.Chunk`. A blueprint
  is that chunk's bytes as `world.AppendChunk` writes them, so it is
  checked, saved and sent with the chunk code. `build.TakeBlueprint`
  takes them (nil for an empty room); `build.ReadBlueprint` reads them
  into a `Shape`: the blocks in a world of their own and the box they
  fill.
- `build.Stamp` places a shape as a `build.Copy` says: `At` is the middle of
  its bottom, `Mirror` flips it west to east, and then `Turn` is quarter
  turns about the vertical. A cell is filled only when it is empty (no
  fitting either), may be changed, and, for a solid block, overlaps no body.
  `build.StampPlan` works it out for the preview and for the stamp. Small cubes turn
  with their block (`turnXZ` for both). `World.PutPieces` writes a block
  with its small cubes.
- `proto.SaveBlueprint{Slot, Name}` in the player's own workshop keeps
  the room in one of `build.Slots` slots (100, #296), under a name as `server.CleanName`
  keeps it, and answers with `proto.Blueprint{Slot, Name, Data}`.
  An empty room saves nothing: the server tells the slot again as it is.
  `proto.DeleteBlueprint{Slot}` (protocol 10) empties a slot, from any
  world, and answers with an empty `proto.Blueprint`.
  `proto.RenameBlueprint{Slot, Name}` and `proto.DuplicateBlueprint{Slot}`
  (protocol 10) work from any world too; a copy goes to the first empty
  slot (`server.FirstEmpty`, which the game uses to say where) and shares
  the bytes, which are never changed once made.
- Thumbnails (`cmd/emberkeep/thumbs.go`): the game meshes each blueprint's
  own world (`Shape.World`) with `mesh.Build` and draws it once into a
  128 px texture, with the block vertex shader and a plain fragment
  shader (no fog, mist or shadow), a few a frame, before the scene is
  drawn. `thumbView` frames the build's box. Textures of shapes the game
  no longer holds are freed. The Guide's slots and the build bar show
  them; until one is drawn, a slot shows the block the build has most of.
- A blueprint goes on the build bar from the Build Library (#311,
  `cmd/emberkeep/library.go`); choosing its slot places it (`planning`,
  `barPlan`). The Guide's panel still shows the 100 slots a page of 8 at
  a time (`pagePlan`).
  `proto.LoadBlueprint{Slot}` puts a slot's bytes back in the room's chunk
  (`World.LoadChunk`) and sends the chunk; it is refused, with
  `proto.StepAside`, while a small cube of it that is not there now would be
  in a body (`Shape.InTheWay`).
  `proto.Stamp{Slot, At, Turn, Mirror}` places a copy where the player may build:
  the land or their workshop. Slots from 100 are the Keep's free pieces
  (`keep.Free`, #637), which the game and the server read from the same data. After a stamp the server sends the asker
  every chunk the stamp's box touches, so a game that stamped its own copy
  first is put right. A player is told their blueprints when they join.
- The saved world is form 7: each player's record has their blueprints
  (slot, name, bytes), then their workshop's build: its length, 0 for an
  empty or unvisited room, then the room's chunk bytes, then their own
  blocks (see "Custom blocks"), then their build bar: 8 slots of kind and
  index, then their Season 1 progress record (see "Season 1 progress"),
  then their gear record (see "Season 1 gear"). Form 6 loads with every
  keeper holding the starting kit, form 5 with every keeper at level 1, form 4 with the default bar,
  form 3 with no own blocks, form 2 with empty workshops, and form 1 with
  no blueprints.
- The build bar (#311, protocol 11, `internal/server/bar.go`): the server
  keeps each player's 8 slots (`proto.BarSlot`): empty, a built-in block
  (`build.Palette` index), one of their own blocks (slot), one of their
  blueprints (slot) or one of the Keep's free pieces (from 100, #637). The blocks after
  the first 11 and the pieces are of save form 25 and protocol 36
  ([Saved worlds carry forward](#saved-worlds-carry-forward-441)). A new player has `proto.DefaultBar`, the 8 built-in
  blocks. `proto.SetBar{Seq, Slots}` keeps a bar, from any world; a slot
  that is not one refuses the whole request, and a slot naming an empty
  blueprint or own block slot is kept empty. When the server keeps
  something other than was asked, it answers `proto.Bar` with the
  request's Seq. `DeleteBlueprint` and `ForgetBlock` empty that slot on
  the bar too, and send a `proto.Bar` with the last Seq heard, so a
  blueprint saved in the slot later does not come back on the bar by
  itself. A game applies a `Bar` only when its Seq is that of the last
  `SetBar` it sent (0 after joining): any other has a newer bar behind it.
  A player is told their bar when they join, with Seq 0.

## The world as hexagons

The design gives each player a hexagon of land in a world the server owns
(see design.md, "The land"). The hexagon is also the unit the engine works
in. This replaces the valley the game began with.

- Chunks stay square. A hexagon is a rule from a column (x, z) to hexagon
  coordinates, so ownership, biome and roads are looked up, not stored per
  block. `internal/hexgrid` holds that rule. Hexagons have flat tops, are
  named by axial coordinates with the heart at (0, 0), and are 1.25 acres
  (`hexgrid.PlotAcres`, #368; 5 acres before): a side of 88.25 blocks,
  152.85 blocks across.
- **Order of placing (Old layout).** `hexgrid.Old.Place(n)` gives the hexagon of the nth to
  arrive: 0 is the heart, then the plots go outwards ring by ring from
  the ring past the Heart (`HeartRings` + 1, ring 4), so each new hexagon
  touches the Heart or one placed before it. Each ring starts at its south corner,
  `{0, k}`, facing the Keep's gate. `hexgrid.Old.Index` undoes it and gives 0
  for every hexagon of the Heart. A saved world depends on this order, so
  it is fixed by a test. The Home layout has a list in place of the spiral.
- **Built so far:** the geometry; the land generated by hexagon, with
  roads and hearths; fog over the fogged land; a border that stops the
  player; edits limited to the owner; and a player joining. Not yet:
  loading or saving by hexagon, biomes, and other players.
- **The rules** are in `internal/worldgen` (`rules.go`), with the layout
  they depend on, so a server can apply them later. The client applies them
  now.
  - `Land.Open(x, z)`: players may stand anywhere in the Heart and on any
    player's land. `physics.Player.Confine` undoes the part of a step that would
    take the body off open ground, so the player slides along the border.
    The free camera (F) may go anywhere, and cannot set the body down on
    closed land.
  - `Land.MayEdit(player, x, y, z)`: a player changes blocks only in their
    own hexagon, and not a road, the 10 blocks of air above a road, or
    their hearth. Nobody changes a block of the Heart's 37 hexagons. `build.BreakIf`, `PlaceIf` and `ChipIf` take the rule
    and leave the blocks it refuses, so an edit across a border is cut at
    the border.
  - `Land.Join(world)` places one more player. Every column that the new
    layout generates differently is replaced: the new hexagon, the new
    fogged land, and a strip along each new road. Every other column keeps
    what players built. The client then meshes everything again.
- **Fog.** `Land.Mist(x, z)` is how much fog lies on a place: none on
  placed land, then more with every block past its border, quickly over the
  first 48 blocks (`MistBlend`) so that the edge still shows, and complete
  110 blocks from it. It has no step at the border: that was a hard line
  down the view from a hearth. The block shader works out the same number for every point from the
  middles of the placed hexagons, the Heart's 37 among them
  (`Land.Placed`, at most `MaxPlaced`; `scene.setLand`), using the measure in
  `hexgrid.Grid.Outside`. The fog is the colour of the sky at the horizon,
  so the land fades out before its far edge. Ground cover is not grown on
  fogged land.
- **Loading.** Only the hexagons that have a player in or near them are
  kept in memory, by the server once there is one. The client meshes and
  draws only chunks near the player, and skips those outside the view.
  Built so far: empty chunks take no memory, and chunks outside the view
  are not drawn. Every chunk that holds blocks is still loaded and meshed
  at the start. The rest is put off to the server split (see the
  roadmap).
- **Saving.** One record per hexagon: its blocks, its parted blocks, its
  owner and its biome.
- **Simulation.** Creatures, growth and weather run only in loaded hexagons.
- **Permissions.** The server will check every edit against the owner of
  the hexagon it falls in. The client checks too, to answer at once; today
  it is the only check.
- **The fogged ring.** Every hexagon next to a player's hexagon or the
  Heart, and not itself placed, is generated from the same seed and kept as
  fogged land: sent to clients near it, drawn under thick fog, and closed to
  all edits. Players cannot enter it: its border with placed land is solid
  to movement, on the server and in the client. Land beyond that ring is not generated. When a fogged hexagon
  is given to a new player it keeps its terrain, so what was glimpsed
  through the fog is what they get.
- **Edges.** Land is generated from one seed across all hexagons, so heights
  meet at the borders. Light, ground cover and meshes already work across
  chunk borders and need nothing new for hexagon borders.

**Measuring.** `emberkeep -bench 10` flies a fixed path round the middle of
the world for 10 seconds, without waiting for the screen, and prints how
long frames took. Use it before and after any change that could cost or
save time, on the same machine. On an M3 Max with the lit look:

| | Mean frame | Slowest 1% of frames | Chunks drawn a frame |
|---|---|---|---|
| The old valley, every chunk drawn | 1.6 ms | 4.3 ms | 422 of 422 |
| The old valley, chunks in view only | 1.2 ms | 3.6 ms | 222 of 422 |
| The land for one player (ten hexagons, 2.25 million faces) | 1.9 ms | 2.6 ms | 615 of 1496 |

`-bench` also prints the faces drawn a frame: the chunks in view and the
ground cover in view, as the F3 overlay counts them, and the animals drawn
a frame (#387). `-bench-low 8` flies the same circle 8 blocks over the
ground, among the animals, and `-wildlife off` leaves them out, to
compare.

**Wildlife** (#387), M3 Max, lit look, `-bench 20`, two rounds each, mean
of the rounds:

| | Mean frame | Median | Slowest 1% | Animals drawn a frame |
|---|---|---|---|---|
| Low flight (`-bench-low 8`), `-wildlife off` | 3.04 ms | 2.66 ms | 6.70 ms | 0 |
| Low flight, animals on | 3.20 ms (+5%) | 2.83 ms | 6.58 ms | 11.6 |
| High flight (the usual), `-wildlife off` | 3.67 ms | 3.31 ms | 7.60 ms | 0 |
| High flight, animals on | 3.70 ms (+1%) | 3.35 ms | 7.81 ms | 0.3 |

With the hedgehog and the fox (#504), standing by a hearth at dusk (`-hour
18.2 -seed 3 -x 906 -z 1500 -face 901,1502 -pitch -22 -bench 8
-bench-still`), in turns, on a busy Mac: 13.5 animals a frame, median 4.13 and
3.88 ms with them, 3.99 and 3.86 ms without. To move the whole herd takes
0.01 ms a frame (`BenchmarkAFrame`).

**Joined faces** (#191), the land for one player, seed 1. Faces on the
graphics card are every chunk's; faces drawn are the mean a frame of
`-bench 10`. `go test -run - -bench StartingLand -benchtime 1x
./internal/mesh/` gives the first column.

| | Faces on the graphics card | Faces drawn a frame |
|---|---|---|
| Lit look, before | 2 252 563 | 1 140 619 |
| Lit look, faces joined | 2 079 003 (−8%) | 1 050 226 (−8%) |
| Plain look, before | 2 252 563 | 1 088 680 |
| Plain look, faces joined | 798 278 (−65%) | 391 189 (−64%) |

The lit look gains little: the broad patches of lighter and darker ground
(`patch` in `internal/mesh/light.go`) give nearly every corner its own
colour, and only faces with one colour at all four corners are joined.
On this M3 Max the mean frame did not change (3.2 to 3.3 ms lit, 3.0 to
3.1 ms plain, within the noise of a busy machine); a weaker graphics card
is where fewer vertices should count (#190).

Pictures: screenshots before and after (`-screenshot` at the start, at
`-x 1120 -z 1120`, `-demo`, `-demo -chips`, `-look plain`
and `-look plain -x 1120 -z 1120`) differ in 0 to 5.5% of their pixels,
all along the old faces' inner edges. With anti-aliasing a pixel on a
triangle's edge took a texture sample from each triangle; a joined face
has no edge there, so the pixel takes one sample, as every other pixel of
a face does. Drawn without anti-aliasing the difference falls to 0 to
0.13% of pixels, on the outline of joined faces. The faces meet the
smaller faces beside them in the middle of an edge, which can leave a
single pixel unfilled without anti-aliasing (2 pixels in the plain-look
picture); the game always asks for 4× anti-aliasing, and with it those
pixels are filled.

That is far inside the 8 ms a frame that 120 frames a second allows, on a
fast machine. A weaker machine is not measured yet.

Known limits to remove on the way: far and hidden chunks are still drawn;
block faces are joined only where their light is even, which in the lit
look is seldom; the sun's light is baked into
the colours, so a moving sun would mean meshing everything again; a chipped
block can cost several hundred faces.

## Server and client

The game is being split into a server and a client. Each family or group
of friends hosts its own server, on a machine of theirs, with no window.
The players on a server know each other, so the server does not try to
stop cheating: it is there so that everyone in a world sees the same one.

**Built so far** (`internal/server`, `internal/proto`, `internal/wire`,
`internal/identity`, and the chunk form in `internal/world`):

- The server owns the world and the land. A client asks to break, place or
  chip; the server checks whose land it is and that nobody is walled into
  a block, changes the world, and sends every player each chunk whose look
  changed, whole.
- A server has a capacity: how many players may have land, 12 unless its
  host says, 18 at most. The land for every place is made when the server
  starts. A new player is given the next hexagon that has no owner.
- **A player is known by a key.** The game makes an Ed25519 key pair the
  first time it runs and keeps it in `player.key` in the `Emberkeep`
  folder. The server keeps a player's land and place under the public
  half. The name is a label: a player who joins with the same key and
  another name is the same player. Two players may not have the same name
  at once. The key file is the player: copied to another computer, it is
  the same player there; lost, the server no longer knows them.
- A joining player is sent the whole world: for six players it is 1.6 MB
  deflated. The client does not generate land from the seed, because
  arithmetic can round differently on different processors.
- A client says where its own player is, and the server passes it on. The
  server takes a player's word for it, so there is no prediction to correct.
- Requests that make no sense (a size of zero, a number that is not one, a
  reach of a million blocks) change nothing.
- **Fighting** (protocol 3). A client says when its weapon comes out or
  goes away (`Stance`) and when a blow starts (`Strike`: which skill, and
  the way it goes (the aim), since protocol 5 the seed of what the blow
  throws up, since protocol 6 the combo step: 0 slash down, 1 slash up,
  2 the shield finisher, and since protocol 7 the combo time `At`: where
  the combo's clock is as the step starts, so the server lands the hit at
  the step's moment and other games play the step on the same clock).
  `Moved` and `Player` carry the aim since protocol 6: other games turn
  that player's upper body toward it in fighting mode, and a `Strike`'s
  yaw is the aim. Since protocol 32 a `Strike` that shoots carries the place
  under the reticule (`Target`), and `Moved` how far up the aim is (`Rise`). The server tells the other players (`Stanced`, `Blow`, with
  the seed), and their games play the blow on that player's body and
  throw up the same pieces. As with
  where a player stands, the server takes a player's word for when a blow
  may start.
- **What a blow lands on is the server's to say.** The server has time of
  its own: `Tick` moves it on, from the host's loop every 50 ms, and from
  the link of a server inside the game. When a blow's hit moment comes, the
  server tests it against each thing with `combat.Lands`, from where the
  player stands then, and sends `Hurt` to everyone. The length of the
  weapon is in `internal/combat`; a test holds it to the drawn sword.
- **Things.** What is in the world and is not a player is a thing: it has
  an ID, a kind, a place and health (`Thing`). The one kind so far is the
  dummy, a target that takes blows and is whole again when its health is
  gone. Things are not saved.
- **More than one world.** The server keeps the land and, beside it, the
  training grounds: a small arena that is built when the server starts
  (`internal/server/grounds.go`), with one dummy in it. Each player is in
  one world. `Travel` asks to go to another: to the grounds or the
  workshop from anywhere (protocol 9; before, only from within 12 blocks
  of the player's own hearth), and home to where the player left the
  land. The server answers with `Entered`, then every chunk
  of that world, then the players and things there.
- **Messages carry no world ID.** The server knows which world each
  player is in. It takes a request as said in that world, and sends a
  player only what happens there. So a game that has asked to travel says
  nothing more until it hears `Entered`; what it said would be taken as
  said in the world it is leaving. This replaces the earlier plan of a
  world ID on every message. `Carved` and `Healed` alone name their world,
  as the design asked: a game ignores one of a world it is not in.
- Building is on the land alone. What is saved for a player who is in the
  grounds is where they stood on the land, and a player who leaves the
  server from the grounds comes back on the land.
- **In the game**, `Entered` empties the game's copy of the world. The
  body stands still until every chunk has come, then the world is drawn
  from the player outwards as at the start (`cmd/emberkeep/travel.go`).
  If the answer takes more than 6 seconds the player is told it is slow,
  but the body stays still and the game stays silent: the server may
  already have moved the player even though `Entered` is late.
- A game and a server must have the same protocol number. A game of
  another number is refused when it joins.
- **Saving.** A world is saved as one file: who the players are, where they
  stand, and every chunk, packed with gzip. A save is written under another
  name and put in place in one step, and the file from before is kept
  beside it as `.bak`. A file that is damaged is refused and never loaded
  in part. Started with a bigger capacity, a saved world gains the land for
  the new places; with a smaller one it loses nothing. Saved worlds carry
  forward from one version to the next: see "Saved worlds carry forward".

- **The messages as bytes** (`internal/wire`). Each message is a frame:
  four bytes of length, then the message, whose first byte says what it
  is. A server opens with a challenge: a number it has never sent before.
  The client answers with its name, its key, and a signature of that
  number, which proves it holds the key. If the server has a password, the
  client also sends a proof of it, so the password itself never crosses
  the network. The proof is made from that number and from a secret the
  two sides agree on for this one join (an X25519 exchange), so that
  someone who records a join cannot try passwords against it afterwards. Every length is checked before it is
  believed, and a frame over its limit is refused before it is read.

- **The network** (`internal/host`, `internal/client`). A server listens
  on TCP port 27400. One goroutine owns the world; each connection has one
  goroutine that reads and one that writes. A connection has 10 seconds to
  join. A player who sends something that is not a request, or who stops
  taking what is sent, is dropped, and the others are told. A server lets
  four more connections than it has places be open, and tells the rest it
  is busy.
- **The server program** (`cmd/emberkeep-server`). It has no window. It
  loads the world in its folder or makes a new one, saves it every minute
  if it changed and again when it is stopped. See
  [Hosting a server](server.md).
- A game's line to a server (`client.Link`) is the same whether the server
  is in the same program or across a network.

- **The game plays on a server, always** (`cmd/emberkeep/online.go`). With
  `-join` it is one across a network. Without, it is one inside the
  program, with one player. The game keeps its own copy of the world, made
  from the chunks the server sends; the welcome says how many make the
  whole world.
- **A block appears at once.** When a player builds, the game changes its
  own copy first and then asks the server for the same. The server sends
  every chunk it changes, whole, so a copy that differs is put right. If
  the server refuses a place (another player stood there), it sends that
  chunk back as it is, which takes the block out again. Chunks that already
  agree are not drawn again.
- The game tells the server where its player is 20 times a second while
  they move, and draws the other players moving smoothly to where the
  server last said.

**Not built yet:**

- Every other player is drawn as the same character, with no name above.
- A world of your own is not saved: only a server program saves.
- A host cannot yet hand a player's land to a new key if they lose theirs.
- The connection is not encrypted. Anyone on the path can read what is
  built and said, but cannot join as someone else, and cannot learn the
  password from what they read.
- The dummy is drawn with plain boxes. It is not a sculpted model and has
  no shadow.

**Earlier decisions:**

- The frames of `internal/wire` go over TCP.
- A dungeon run is another world the server runs beside the land,
  as the training grounds are.
- Players, monsters, quest givers and dropped items are all **entities**.
- Combat is decided on the server. An ability request names where the shape
  is aimed, never a result. See "Combat" in the [game design](design.md).
- A fingerprint of the computer was considered for knowing a player, and
  not chosen: it changes with a new part or a reinstall, and two players on
  one computer would share it. A key file is used instead.
- A small launcher updates the client, and hosts or joins a server. It is
  built: see [The launcher and releases](launcher.md). To host, the
  launcher starts the server program as a program of its own and holds its
  standard input; the server saves and stops when that closes, so a server
  never outlives its launcher. The launcher reads two fixed lines of the
  server's log (`host.SaysListening`, `host.SaysJoinAt`) to know when
  players can join, and where.

## Saved worlds carry forward (#441)

From save form 18, an update never costs a family their world. The rule,
for every pull request:

- **Every save form from 18 on loads, for good.** `oldestForm` (18) is
  the floor and never goes up again. It went up once: on 23 December 2026
  the owner decided that the world built in fine detail (#459) starts anew,
  as the land, the Keep and what players build in changed together. Forms 1
  to 17, with those of 1.0, are refused by `server.Load` with
  `ErrOldWorld`, whose message says to start a new world. The file and its
  `.bak` are left as they are. Form 18 is upgraded to 19 (#461): every
  keeper has the four basic weapon types, their old perks each leave a free
  Twist pick, and their journal, Codex and made looks start empty. Form 19 is
  upgraded to 20 (#469): the weapon types built since are locked and at level 1. Form 20 is
  upgraded to 21 (#472): no quest says where what was built for it is. Form 21 is
  upgraded to 22 (#567): no zone has land of its own, so the world has no Bubbling
  Bog ([Which worlds have it](bog.md#which-worlds-have-it)). Form 22 is upgraded to 23
  (#549): the world has the Old layout of the hexagons, and its Home Keep is at stage 0
  ([The Home layout](world_hex_map.md#the-home-layout-in-the-code)). Form 23 is upgraded to
  24 (#604): the gear record in it is converted as it is read, by the table under
  ["The record"](#season-1-gear-protocol-12-323), and nothing else in the file changed. Form 24 is
  upgraded to 25 (#609, #633, #635, #637): no waystone is lit, there are no best times, every
  keeper has arrived (so nobody who played before sees the arrival), and every door is shut. A build
  bar is kept as it is.
- **An older form is upgraded as it loads, one form at a time.**
  `server.Load` reads the fields the file's form has (`decode`), then
  runs the steps of `upgrades` from that form up to `saveForm`, each from
  form N to N+1 (`loaded.upgrade`): a step gives what form N+1 adds the
  value an older world has (an empty list, a default). Only then is the world made a running server
  (`loaded.finish`).
- **A change of the save form adds, in the same pull request,** a step in
  `upgrades` and a saved world of the new form in
  `internal/server/testdata/saves` (`form-NN.emberkeep` and its manifest
  `form-NN.json`), written by
  `go test -tags fixturegen -run TestWriteSaveFixture ./internal/server/ -args -fixture-commit <commit>`
  (`savefixture_gen_test.go`; a new form's data goes in
  `fixtureExtras`). The saved world of a form that is
  released is never written again; the commit is in each manifest.
  `TestTheSaveFormHasAnUpgradeAndAWorldForEachForm` fails when either is
  missing, or when the floor goes up. `TestEverySavedFormLoads` loads
  every saved world and checks that the players' land is the same block
  for block, that each player's blueprints, own blocks, build bar, levels,
  gear, materials, armour stands, deeds, finds, ledger, journal, Codex, looks and arrival, the lit waystones and the best times are as saved, and that the world saves again in
  the form written now (`TestAWorldSavedAgainIsTheSame`: byte for byte the same). A record inside the save with its own form
  (`progress`, `gear`, `dungeon.Deeds`, `keep.Finds`, `keep.Ledger`, the
  chunk forms)
  keeps reading its older forms the same way: the old saved worlds hold
  them, so dropping one fails the test.
- **A new number on the build bar needs a save form that no release has.** A bar is saved
  as kinds and numbers, and a game refuses a whole world, as a broken file, when a bar
  holds a number it does not know: a block added to `build.Palette`, a piece added to
  `keep.FreePieces`, a new small thing. In a newer form it says instead that the world is
  newer. The blocks and Keep pieces of #637 belong to form 25 and protocol 36, so **they must
  ship in the same release as form 25**. If a release has form 25 without them, 2.9.0's
  problem comes back: that release calls a world with one of them on a bar broken.
- **A zone's land is for new worlds.** The save says which zones the world was made
  with and on which hexagons, and the game never adds one to a saved world.
- **A world generation change touches only the Heart.** Every chunk of a
  saved world is in the file, so a change to how land is made never
  reaches a saved world's players' land. The Heart is the server's own:
  nobody builds in it, so when the game's Keep (`Land.KeepRev`: the plan,
  the generator's version, which columns are the Heart's) is not the
  saved world's, `Land.Restamp` makes the Heart again and leaves every
  column outside it alone (`TestARestampNeverTouchesPlayersLand`,
  and `TestEverySavedFormLoads` with a Keep Rev from another generator).
  A generator change that must reach players' land (new caverns under a
  plot, say) is not allowed: put it in the Heart, or in land added when
  the server grows.
- **The file as it was is kept.** Before the first save in the new form
  writes over it, `server.LoadFile` copies an older form's file to
  `world.emberkeep.bak-formN` (N its form), once; if the copy cannot be
  made, the world is not loaded. The server's log says so.
- **A newer form is refused.** A world saved by a newer Emberkeep is
  refused with `ErrNewWorld` and never written over; the server says to
  update Emberkeep.
- The protocol may change in any version: games and servers update
  together.
## Sparring (protocol 4)

Sparring is a short run of creature waves in the training grounds. The
design is in `design/sparring/sparring_mode_v1.md` on the design branch.
Protocol 4 has every message the run needs. The server runs the run, the
waves and player health (`internal/server/spar.go`), and the creatures'
moves and attacks (`internal/server/brain.go`); see "Sparring" in
`docs/design.md`. The game takes the creature events (`Thing`,
`ThingMoved`, `Vanished`, `WindUp`, `Landed`, `Opened`, `Closed`,
`Cancelled`) and keeps the clock offset: see "Creature cues" in
[ui.md](ui.md). Its screens and HUD take `SparState`, `PlayerHurt`,
`Downed`, `Up`, `Vitals`, `Dodged` and `Embers`, and send `Spar`: see
"Sparring" in [ui.md](ui.md).

**Who hears what.** `SparState` goes to the players in the run only. A
player who leaves the run hears `SparState` with `SparOff`, and a player
who comes into the grounds during a run hears no `SparState`: they are
not in it. Everything else goes to every player in the grounds: things,
`Vanished`, `ThingMoved`, `WindUp`, `Landed`, `Opened`, `Closed`,
`Cancelled`, `PlayerHurt`, `Dodged`, `Downed`, `Up` and `Vitals`, so that
a watcher sees the creatures and the players where they are. `Embers` go
to the players in the run.

**What the server sends for an attack**, in order: `WindUp` when it
starts; `ThingMoved` as the creature's middle travels; at the hit
`Landed`, then a `PlayerHurt` for each player it hit and a `Dodged` for
each clean dodge, then `Opened`; `Closed` at the end of the open time.
A creature defeated in its wind-up sends `Cancelled` and then
`Vanished`.

**Units.** Positions are feet, in blocks. Yaw is in radians: 0 faces +X,
and it grows towards +Z, as for players. Times are **server seconds**:
the server's own clock, which starts at 0 when the server starts.

**Times are stamped, not ticked.** The server stamps each event with the
time the thing is due, as it planned it (for a hit, the start of the
wind-up plus its length), never with the time of the tick that sent it.
A game keeps one offset from the server's clock: the smallest of its own
time less the stamp, over every stamped event since it last heard
`Entered`. It shows a wind-up from `WindUp.Start` plus that offset. The
creatures and the Sparring screens share the one offset (#185), so a
banner and a creature's cue stamped at one server time show at one
moment. A `SparState` with no run (`SparOff`) is not a stamp: the server
sends it with no time.

**The attacks and the ground they cover** are shared code, so the server
and the game cannot disagree:

- `combat.Area` is the ground: a circle (`Radius` around `At`) or a strip
  (from `At`, `Length` along `Facing`, `Width` across). `Area.Inside`
  says whether a body of a given girth is in it; a body that touches the
  edge is in. A strip is judged as the shield slam's rectangle is.
- `creature.Attack` is the timeline of each attack: the hit at `WindUp`,
  open until `OpenEnd`, recovered at `RecoverEnd`, and `Cooldown` after
  that. `WindUp` is the clip's `hit_ms`. `Forward(t)` is how far the creature's middle has moved; the
  travel starts inside the last part of the wind-up. It may finish after
  the hit, as the Ember Lunge's skid does.

| Attack | Creature | Ground | Travel | Hit | Open | Recovered | Cooldown |
|---|---|---|---|---|---|---|---|
| Seedling Hop | Sproutling | circle, radius 1.5 | 0.6–1.0 s, a leap onto the middle of the circle | 1.0 s | to 2.3 s | 2.7 s | 2.0 s |
| Ember Lunge | Cinderhound | strip 6 × 1.5 | 0.55–0.8 s to 4 blocks, a skid to 4.5 by 1.0 s | 0.8 s | to 2.2 s | 2.6 s | 2.5 s |
| Bramble Roll | Brambleback (bonus wave) | strip 8 × 2 | 0.6–1.0 s to the far end, speeding up | 1.0 s | to 3.0 s | 3.5 s | 3.0 s |
| Bounce-Splat | Barf Blob | circle, radius 1.5 | 0.5–0.7 s, a leap onto the middle of the circle, at most 3 blocks | 0.7 s | to 1.25 s | 1.75 s | 2.0 s |
| Staff Bolt | Bog Goblin Mage | strip 6 × 1.5 | 0.65–0.76 s to 0.25 blocks | 0.76 s | to 1.15 s | 1.65 s | 2.5 s |
| Heavy Claw Swipe | Mossback Swamp Bear | strip 2.5 × 2.5 | 0.68–0.75 s to 0.3 blocks, to 0.4 by 0.92 s | 0.75 s | to 1.3 s | 1.9 s | 2.5 s |
| Triple-Bite | Three-Headed Barf Hound | strip 5 × 2.5 | 0.52–0.9 s, to 4.05 blocks from its target at the nearest (`Attack.Short`), at most 3 blocks | 0.7 s | to 1.3 s | 1.8 s | 2.5 s |
| Headbutt Hop-Lunge | Sproutling (meadow) | circle, radius 1.5 | 0.66–0.88 s, a leap onto the middle of the circle | 0.8 s | to 1.9 s | 2.3 s | 2.5 s |
| Acorn Lob | Acorn Slinger | circle where its target stood, radius 1.5; lobbed at 14 blocks a second; nothing shows on the ground | to 0.18 blocks by 0.7 s | 0.7 s, and the flight | to 1.05 s | 1.6 s | 2.8 s |
| Horn Charge | Brambleback (meadow) | strip 7 × 2 | 0.9–1.56 s to 6.8 blocks | 1.2 s | to 2.1 s | 2.6 s | 3.0 s |
| Heavy Stone-Fist Sweep | Mossy Ruin Golem | strip 4 × 2.5 | 0.77–1.05 s to 0.48 blocks | 0.85 s | to 1.4 s | 2.05 s | 2.8 s |
| Coil Strike | Meadow Snake | strip 3 × 1.2 | draws back, darts 1.25 blocks, and back to its place by 1.8 s | 0.7 s | to 1.15 s | 1.8 s | 3.0 s |
| Prism Swoop | Glasswing Moth | strip 5 × 1.5 | 0.15–0.9 s to 0.85 blocks | 0.72 s | to 0.95 s | 1.6 s | 2.8 s |
| Vine Whip | Vine Lash | strip 4.5 × 1.5 | sways 0.08 blocks, and back | 0.76 s | to 1.0 s | 1.6 s | 2.5 s |
| Scrap Slash | Goblin Scavenger | strip 2.5 × 1.5 | 0.6–0.98 s, to 1.55 blocks from its target at the nearest, at most 0.7 blocks, and back to where it stood by 1.55 s | 0.72 s | to 1.1 s | 1.55 s | 2.0 s |
| Bomb Lob | Goblin Sapper | strip 6 × 1.5 | 0.7–0.82 s to 0.15 blocks | 0.82 s | to 1.15 s | 1.65 s | 2.5 s |
| Crystal Bolt | Goblin Shaman | strip 6 × 1.5 | 0.65–0.76 s to 0.25 blocks | 0.76 s | to 1.15 s | 1.65 s | 2.5 s |
| Club Chop | Crag Troll | strip 4 × 2.5 | 0.81–1.07 s, to 3.05 blocks from its target at the nearest, at most 0.45 blocks | 0.85 s | to 1.4 s | 2.05 s | 2.5 s |
| Maul Chop | Crystal Troll Boss | strip 5.3 × 2.5 | 0.96–1.22 s, to 3.7 blocks from its target at the nearest, at most 0.45 blocks | 1.0 s | to 1.6 s | 2.4 s | 2.5 s |
| Cap Bash | Lantern-Cap Myconid | strip 1.65 × 1.5 | 0.22–0.72 s, back a little and then to 1.6 blocks from its target at the nearest, at most 0.45 blocks; it springs back to 0.2 | 0.72 s | to 1.05 s | 1.5 s | 2.0 s |
| Scythe Sweep | Hollow-Gourd Scarecrow | strip 1.75 × 2 | 0.68–0.82 s, to 1.85 blocks from its target at the nearest, at most 0.35 blocks; it springs back to 0.15 | 0.82 s | to 1.18 s | 1.7 s | 2.0 s |
| Ember Spark | Shrine-Bound Will-o'-Wisp | strip 6 × 1.5 | from 0.02 s 0.27 blocks back, then 0.6–0.72 s to 0.3 blocks ahead; it drifts back to 0.15 | 0.72 s | to 1.05 s | 1.5 s | 2.5 s |
| Branch Haymaker | Amber Treant | strip 2.35 × 3 | 1.0–1.35 s, to 2.4 blocks from its target at the nearest, at most 0.35 blocks | 1.15 s | to 1.7 s | 2.4 s | 2.5 s |
| Claw Combo | Elder Owlbear | strip 2.3 × 3 | 0.85–1.25 s, to 2.3 blocks from its target at the nearest, at most 0.4 blocks | 0.95 s | to 1.45 s | 2.05 s | 2.5 s |
| Sword Chop | Skeleton Warrior | strip 2.1 × 1.5 | 0.64–0.98 s, to 1.6 blocks from its target at the nearest, at most 0.95 blocks | 0.76 s | to 1.1 s | 1.5 s | 2.3 s |
| Ember Bolt | Skeleton Mage | strip 6 × 1.5 | 0.65–0.76 s to 0.25 blocks | 0.76 s | to 1.15 s | 1.65 s | 2.5 s |
| Phantom Reach | Keep Phantom | strip 2.1 × 1.5 | from 0.24 s 0.25 blocks back, then 0.64–0.98 s, to 1.36 blocks from its target at the nearest, at most 1.15 blocks | 0.76 s | to 1.1 s | 1.6 s | 2.5 s |
| Dread Cleave | Ashen Dread-Knight | strip 2.5 × 3.5 | 0.75–1.1 s, to 1.85 blocks from its target at the nearest, at most 1.05 blocks | 0.9 s | to 1.45 s | 2.1 s | 2.8 s |
| Cinder Bite | Cinder-Scale Hatchling | strip 2.5 × 1.5 | 0.62–0.79 s, to 2.15 blocks from its target at the nearest, at most 0.7 blocks | 0.65 s | to 1.0 s | 1.45 s | 2.0 s |
| Obsidian Rake | Obsidian Gargoyle | strip 2.5 × 2.5 | 0.63–0.93 s, to 1.78 blocks from its target at the nearest, at most 1.05 blocks | 0.75 s | to 1.2 s | 1.75 s | 2.6 s |

The four from the Barf Blob on are the Bubbling Bog's (#567), the next
seven the Mossy Meadowlands' (#570, below), the next five the Goblin Crags'
(#575), the next five the Whispering Amberwood's (#576) and the last six the
mountain's (#578). The bog's, the crags', the wood's and the mountain's
creatures' health and girth are in
`foes` (`internal/server/spar.go`), and their speed and how near they come
in `manners` (`internal/server/brain.go`):

| Creature | Role | Level | Health | Girth | Speed | Comes as near as | Attack: range, harm |
|---|---|---|---|---|---|---|---|
| Barf Blob | swarm | 5 | 32 | 0.5 | 4 | 2.5 | 3, 8 |
| Bog Goblin Mage | caster | 6 | 50 | 0.5 | 2.5 | 4.5 | 6, 14 |
| Mossback Swamp Bear | elite | 6 | 140 | 1.1 | 3 | 2.85 | 2.95, 20 |
| Three-Headed Barf Hound | mini-boss | 7 | 300 | 1.8 | 3.5 | 4.1 | 5, 22 |
| Goblin Scavenger | swarm | 4 | 30 | 0.5 | 4 | 2.5 | 2.6, 10 |
| Goblin Sapper | thrower | 5 | 38 | 0.5 | 2.5 | 4.5 | 6, 12 |
| Goblin Shaman | caster | 5 | 44 | 0.5 | 2.5 | 4.5 | 6, 13 |
| Crag Troll | elite | 5–6 | 130 | 1.2 | 2.5 | 2.7 | 3.5, 18 |
| Crystal Troll Boss | mini-boss | 6 | 280 | 1.5 | 2.5 | 3.3 | 4.15, 22 |
| Lantern-Cap Myconid | pack | 7 | 44 | 0.6 | 3.5 | 1.9 | 2.05, 12 |
| Hollow-Gourd Scarecrow | skirmisher | 8 | 64 | 0.6 | 4 | 2.05 | 2.2, 16 |
| Shrine-Bound Will-o'-Wisp | caster | 7–8 | 56 | 0.5 | 3 | 3.1 | 6, 15 |
| Amber Treant | elite | 8–9 | 190 | 1.2 | 2 | 2.6 | 2.75, 24 |
| Elder Owlbear | mini-boss | 9 | 380 | 1.3 | 3 | 2.55 | 2.7, 26 |
| Skeleton Warrior | pack | 9 | 70 | 0.5 | 3.2 | 2.5 | 2.55, 16 |
| Skeleton Mage | pack caster | 9 | 58 | 0.5 | 2.5 | 4.5 | 6, 18 |
| Keep Phantom | pack | 9 | 62 | 0.5 | 3 | 2.5 | 2.55, 16 |
| Ashen Dread-Knight | elite | 10 | 260 | 1.1 | 2.5 | 2.85 | 2.95, 27 |
| Cinder-Scale Hatchling | swarm | 9 | 36 | 0.6 | 4.2 | 2.85 | 2.9, 11 |
| Obsidian Gargoyle | elite | 10 | 190 | 1.2 | 3 | 2.85 | 2.95, 25 |

These are *estimates*, and the health and harm are those of the level
shown: what brings one out puts no level band (`Tier.Band`) on them. The
bear, the hound, the two trolls, the treant, the owlbear, the dread-knight
and the gargoyle are `big`: they and any other creature keep both their girths between their middles, where
the rest keep 1.2 blocks. The bog's four come out of its pockets
([The Bubbling Bog](bog.md)), the Crags' five out of theirs
([The Goblin Crags](crags.md)), the Amberwood's five out of
[theirs](#encounter-pockets-567-570-575-576-578) and the mountain's six out of
theirs ([Dragon's Mountain Keep](mountain.md)), in a world that has them; no
world of the game has the last three zones yet.

Each also has a special with its own clip, `special.json`. The attacks are
`creature.BlobSpit`, `BogHex`, `BogSlam`, `SlimeLob`, `SpinLeap`, `BigBomb`,
`CrystalHex`, `CragSlam`, `CrystalSlam`, `SporeFlash`, `HarvestWhirl`,
`LureFlash`, `RootQuake`, `WingGust`, `ShieldBash`, `LavaRing`, `ChillPulse`,
`DreadSlam`, `SparkBreath` and `StoneSlam`, and `pickSpecial` starts them ("A creature's special" in [animation.md](animation.md)):

| Special | Creature | Ground | Hit | Open | Recovered | Cooldown | Range, harm |
|---|---|---|---|---|---|---|---|
| Burp-Spit | Barf Blob | strip 5 × 1.5 | 1.0 s | to 1.65 s | 2.35 s | 6 s | 5, 10 |
| Bubbling Hex | Bog Goblin Mage | circle, radius 3 | 1.25 s | to 1.75 s | 2.3 s | 8 s | 6, 16 |
| Bog Slam | Mossback Swamp Bear | circle round the bear, radius 3 | 1.15 s | to 1.8 s | 2.55 s | 8 s | 3.5, 24 |
| Slime-Lob | Three-Headed Barf Hound | circle, radius 2 | 1.5 s | to 1.7 s | 2.3 s | 7 s | 6, 20 |
| Spin Leap | Goblin Scavenger | circle, radius 2.5; it leaps onto the middle, 0.9–1.45 s | 1.25 s | to 1.5 s | 2.3 s | 7 s | 4, 14 |
| Big Bomb | Goblin Sapper | circle, radius 3 | 1.25 s | to 1.7 s | 2.25 s | 8 s | 6, 16 |
| Crystal Hex | Goblin Shaman | circle, radius 3 | 1.25 s | to 1.75 s | 2.3 s | 8 s | 6, 16 |
| Crag Slam | Crag Troll | circle round the troll, radius 3.5 | 1.3 s | to 1.95 s | 2.8 s | 8 s | 3.7, 22 |
| Crystal Slam | Crystal Troll Boss | circle round the troll, radius 4 | 1.5 s | to 2.2 s | 3.15 s | 8 s | 4.2, 25 |
| Spore Flash | Lantern-Cap Myconid | circle round the myconid, radius 2.5 | 1.0 s | to 1.45 s | 1.9 s | 8 s | 2.7, 16 |
| Harvest Whirl | Hollow-Gourd Scarecrow | circle round the scarecrow, radius 2.5 | 1.25 s | to 1.45 s | 2.15 s | 7 s | 2.7, 20 |
| Lure Flash | Shrine-Bound Will-o'-Wisp | circle round the wisp, radius 3 | 1.0 s | to 1.45 s | 1.9 s | 8 s | 3.2, 18 |
| Root Slam (`RootQuake`) | Amber Treant | circle round the treant, radius 4 | 1.55 s | to 2.25 s | 3.15 s | 8 s | 4.2, 29 |
| Wing Gust | Elder Owlbear | circle, radius 3.5; it leaps onto the middle, 1.05–1.5 s | 1.5 s | to 1.75 s | 2.45 s | 8 s | 3.5, 31 |
| Shield Bash | Skeleton Warrior | strip 2.1 × 2 | 1.0 s | to 1.4 s | 1.9 s | 7 s | 2.55, 19 |
| Lava Ring | Skeleton Mage | circle, radius 3 | 1.25 s | to 1.75 s | 2.3 s | 8 s | 6, 21 |
| Chill Pulse | Keep Phantom | circle round the phantom, radius 3 | 1.25 s | to 1.75 s | 2.3 s | 8 s | 3.3, 19 |
| Dread Slam | Ashen Dread-Knight | circle round the knight, radius 3.5 | 1.3 s | to 1.95 s | 2.8 s | 8 s | 3.7, 32 |
| Spark Breath | Cinder-Scale Hatchling | strip 4 × 2.5 | 1.0 s | to 1.6 s | 2.2 s | 6 s | 4, 14 |
| Stone Slam | Obsidian Gargoyle | circle, radius 3.5, and a leap onto its middle from 1.12 s | 1.9 s | to 2.3 s | 2.7 s | 8 s | 5, 30 |

The four attacks as Design answered (#567):

- The Claw Swipe is as long as the claws reach. The strip and half a
  keeper's width are 3 blocks, so its range is just under that and it hits
  a keeper who stands still.
- The Bounce-Splat's range is its longest leap: its circle is where its
  target stood, and it starts on no one farther off.
- The Triple-Bite stops short. The hound's snout is up to 3.16 blocks ahead
  of its middle, so its middle stays 4.05 blocks from where its target
  stood, and the snout 0.9. It waits at 4.1 blocks for the same reason.
  `WindUp.Radius` tells the game how far away the target stood, so both
  move it as far.
- The slime leaves the hound's jaws at 0.95 s and lands 0.55 s later, so the
  hit is at 1.5 s.

The Goblin Crags' three melee attacks and the Amberwood's four stop short in
the same way. `Short` leaves about 0.9 blocks between the front of the body
or the weapon and where the target stood. It scales the whole travel by its
farthest point, which for the scavenger, the myconid and the scarecrow is
not its last: they spring back. The strips of the trolls
are longer than they reach, so their ranges are where their whole travel ends
short, not the ends of the strips. The strips of the Amberwood's four end
about 0.5 blocks past what is seen to reach at the hit (Design, #576). A strip
hits a keeper whose middle is up to 0.5 blocks past its end, so each just hits
one who stands still at its range: tune the three together. The wisp's
Ember Spark is a shot, and its strip is as long as its range.

The mountain's attacks (#578) follow the same rules:

- A sword, claw or jaw hits as far as it gets in its pose with a small step
  in. The strips of the Sword Chop, Shield Bash, Phantom Reach, Dread
  Cleave and Obsidian Rake are shorter than in Design's files for this, and
  the steps longer. All but the ranged ones have an `Attack.Short` that
  leaves 0.8 to 1.0 blocks between the weapon, claw or snout and where the
  target stood.
- The Stone Slam is a leap of at most 5 blocks, its range. The gargoyle
  leaps only if it can get there ("A creature's special" in
  [animation.md](animation.md#a-creatures-special)).
- The Chill Pulse slows whom it hurts (`Attack.Slow`, `Attack.SlowFor`): 75%
  of their walk for 1.5 s, from the hit. The server tells it as `StatusSlow`
  of the keeper, with its share and its end. A game moves its own keeper, so
  it takes that share until that moment, as part of
  `physics.Input.AttackShare` (`walkShare`). The server's own `hasteOf` has the same.
- The Keep Phantom floats 0.65 blocks over the ground: its bones do, and
  `Thing.Pos` is on the ground as for any creature. Its telegraph lies on
  the ground, and a shot under its hem hits it too.

**The Mossy Meadowlands' seven** (#570) are for levels 1 to 3. Every number
is a proposal for tuning. The meadow's [encounter pockets](#encounter-pockets-567-570-575-576-578)
bring them out:

| Creature | Role | Health | Girth | Speed | Comes as near as | Attack: range, harm |
|---|---|---|---|---|---|---|
| Sproutling (meadow) | swarm | 14 | 0.5 | 3.5 | as others do | 4, 5 |
| Acorn Slinger | ranged | 18 | 0.5 | 6.5 | 8 | 14, 6 |
| Brambleback (meadow) | bruiser | 60 | 0.8 | 3 | as others do | 6.5, 12 |
| Mossy Ruin Golem | elite, `big` | 220 | 1.3 | 2 | 3 | 3.5, 16 |
| Meadow Snake | hit and run | 12 | 0.5 | 5 | as others do | 2.8, 5 |
| Glasswing Moth | flyer | 20 | 0.5 | 3 | 3.5 | 4.5, 6 |
| Vine Lash | rooted | 26 | 0.6 | 0 | does not walk | 4.5, 8 |

| Special | Creature | Ground | Hit | Open | Recovered | Cooldown | Range, harm |
|---|---|---|---|---|---|---|---|
| Pollen Pop | Sproutling (meadow) | circle round it, radius 2 | 1.0 s | to 1.8 s | 2.3 s | 8 s | 2.2, 6 |
| Triple-Acorn Scatter | Acorn Slinger | circle round it, radius 2.5 | 1.0 s | to 1.4 s | 2.05 s | 8 s | 2.7, 8 |
| Thorn-Shake | Brambleback (meadow) | circle round it, radius 2.5 | 1.1 s | to 1.9 s | 2.4 s | 8 s | 2.7, 14 |
| Ruin Ground-Stomp | Mossy Ruin Golem | circle round it, radius 3.5 | 1.3 s | to 1.95 s | 2.8 s | 9 s | 3.7, 18 |
| Dazzling Dust | Glasswing Moth | circle round it, radius 2.5 | 1.0 s | to 1.3 s | 2.0 s | 8 s | 2.7, 8 |
| Blossom Spin-Lash | Vine Lash | circle round it, radius 2.5 | 1.22 s | to 1.5 s | 2.15 s | 8 s | 2.7, 10 |

- The Sproutling and the Brambleback of the meadow are kinds of their own.
  Those of sparring, the dungeons, the wards and the quests keep the
  Seedling Hop, the Bramble Roll and all their numbers, with the new models
  (`TestTheOldSproutlingAndBramblebackAreAsTheyWere`).
- The Meadow Snake hits and runs (`flee` in `manners`): it comes near,
  coils and strikes, then slithers off to 6 blocks from its target until it
  may strike again. `slither` picks the way: straight off, or else the
  nearest turn to it that is free. It goes round corners and along walls,
  and never leaves its ground.
- The Vine Lash is rooted (`rooted` in `manners`): it turns to its target,
  and neither walks nor is pushed.
- The Acorn Slinger has ways of his own (`antics` in `manners`, `slinger.go`). Each mood is a `Status` of his, and a game plays a
  clip of his for it (`cmd/emberkeep/moods.go`). Their lengths are the same, and a test holds them together.

  | What | When | What a keeper sees |
  |---|---|---|
  | Out of acorns | after his third attack | `StatusEmpty` 0.9 s: he pats his satchel. `StatusPanics` 0.9 s: he runs. `StatusDigs` 2.4 s: he digs, open. Then he has three again |
  | Gloats | he hit somebody | `StatusGloats` 2.4 s, inside the wait before his next attack: he shakes his tail |
  | Bolts | a keeper within 3.5 blocks, 2.2 in company | `StatusPanics` 0.55 s at 12 blocks a second; then he shoots at once. After two, `StatusPuffed` 2.4 s, open. Rested, he strikes once before he bolts again, and that near it may be his scatter: he never walks up for it |
  | Batted | the nearest keeper his Acorn Lob would hit faces it within 60 degrees, with a shield up, or a blow that swings something and lands from 0.12 s before to 0.18 s after | nobody from that keeper on is hurt. `LobStopped` with `Back`, and as the acorn is back (18 blocks a second) 4 harm to him and `StatusDazed` 2.6 s, open |
  | In company | another of his pack is about | he stands 1.7 blocks behind the nearest that is no slinger, no nearer than 6 to his target |
  | The last | he had company at a site of the open land and has none now | `StatusPanics` for 7 s at 10.5 blocks a second: a sprint catches him. Caught, he drops once more, for sure. Else he is gone (`slipAway`): no XP and no drop of his, and the site is cleared. The journal's fight ends `away` |
  | Sees a keeper | he or one of his pack near him notices a keeper, and it is no blow | `StatusSpots` 1.5 s: he freezes, and squeals at 0.7 s. The others of the site wait for that (`pocket.hush`). A blow ends the wait |
  | Has a grudge | one got away from this site before (`pocket.grudge`, until he is beaten there or the server stops) | `StatusGrudge`, told as he comes out and to whoever comes late: he wears his bandage. As he sees a keeper it is `StatusBoasts` 2.6 s. Beaten, he drops for sure, as a strong creature does |

  His **tricks** (`tricks` in `manners`, `creature.AcornBomb` and `AcornBazooka`) never come first, always have an ordinary attack
  between them, are 5 s apart at least, and take no acorn from his satchel. A game draws their props in `slinger_tricks.go`.

  | Trick | Ground | From, to | Harm | Hit, and wait |
  |---|---|---|---|---|
  | Giant Acorn, 68 | circle, radius 2.4, where its target stood | 5 to 12 blocks | 14 | thrown at 1.65 s, lies from 2.55 s (`Throw`, `Lands`), bursts at 3.95 s; 10 s |
  | Acorn Bazooka, 69 | strip, 22 by 1.4 | 9 to 22 blocks | 12 | shot at 1.64 s, and reaches a keeper at 30 blocks a second (`Speed`); it stops at the first it hits; 12 s |

  A blow that lands within 2.8 blocks of the giant acorn as it lies sends it back to him. A blow that hurts him from 0.45 s into
  either, until he lets go, has him drop it. Both ways it bursts on him: 12 harm to him and to those of his pack within 2.4 blocks,
  and he is dazed. It is told as `Cancelled` and `LobStopped` with `Back`.

  His hop shot and spin shot are Acorn Lob with another clip (`life.also`): each game picks the same one from the attack's seed.

Hits on the Brambleback of the older places do no harm from the start of its
wind-up to its hit: it is in its shell (`Attack.Shell`). The meadow's has no
shell.

**Request** (tag 8):

| Message | Says |
|---|---|
| `Spar{Act}` | `SparStart`: start a run, from within `SparReach` (3 blocks) of the ring's middle (`SparX`, `SparZ`), when no run goes on. Every player in the grounds joins it. `SparLeave`: take this player out of the run. `SparAgain`: a new run, from the end screen, for the players still on it. The end screen ends after 30 s with `SparOff` to those still on it. The server ignores any other |

**Events:**

| Tag | Message | Says |
|---|---|---|
| 22 | `Thing` (changed) | now has `Since`: when the thing's spawn cue started. Kinds: `Dummy` 1, `Sproutling` 2, `Cinderhound` 3, `Brambleback` 4; #325 adds `MireNewt` 5, `BloomSpitter` 6, `DrownedGardener` 7, `Bloomwarden` 8, `OldRootmother` 9, `NatureElemental` 10, `Seedling` 11; #567 adds `BarfBlob` 12, `BogGoblinMage` 13, `SwampBear` 14, `BarfHound` 15; #570 adds `MeadowSproutling` 16, `AcornSlinger` 17, `MeadowBrambleback` 18, `MossyRuinGolem` 19, `MeadowSnake` 20, `GlasswingMoth` 21, `VineLash` 22; #575 adds `GoblinScavenger` 23, `GoblinSapper` 24, `GoblinShaman` 25, `CragTroll` 26, `CrystalTrollBoss` 27; #576 adds `LanternMyconid` 28, `HollowScarecrow` 29, `ShrineWisp` 30, `AmberTreant` 31, `ElderOwlbear` 32; #578 adds `SkeletonWarrior` 33, `SkeletonMage` 34, `KeepPhantom` 35, `AshenDreadKnight` 36, `CinderHatchling` 37, `ObsidianGargoyle` 38 |
| 25 | `SparState{Run, Phase, Wave, Waves, From, Until}` | where the run is: `SparOff`, `SparBanner`, `SparSpawn`, `SparFight`, `SparClear`, `SparWon`, `SparDone`. `Until` is 0 for a phase that ends on what players do |
| 26 | `ThingMoved{ID, Pos, Yaw}` | a creature is somewhere else |
| 27 | `Vanished{ID, At, Fade}` | a thing is gone; `Fade` if it was defeated |
| 28 | `WindUp{ID, Attack, Form, At, Facing, Radius, Length, Width, Start, WindUp}` | a creature starts an attack. The ground is fixed now; the hit is at `Start + WindUp`. #567 adds the attacks 15 to 18 (`BounceSplat`, `StaffBolt`, `ClawSwipe`, `TripleBite`) and the specials 19 to 22 (`BlobSpit`, `BogHex`, `BogSlam`, `SlimeLob`); #570 adds 23 to 35, the attacks and specials of the Mossy Meadowlands, from `HopLunge` to `SpinLash`; #575 adds 36 to 45 (`ScrapSlash`, `SpinLeap`, `BombLob`, `BigBomb`, `CrystalBolt`, `CrystalHex`, `ClubChop`, `CragSlam`, `MaulChop`, `CrystalSlam`); #576 adds 46 to 55 (`CapBash`, `SporeFlash`, `ScytheSweep`, `HarvestWhirl`, `EmberSpark`, `LureFlash`, `BranchHaymaker`, `RootQuake`, `ClawCombo`, `WingGust`); #578 adds 56 to 67, each creature's attack and then its special: `SwordChop`, `ShieldBash`, `EmberBolt`, `LavaRing`, `PhantomReach`, `ChillPulse`, `DreadCleave`, `DreadSlam`, `CinderBite`, `SparkBreath`, `ObsidianRake`, `StoneSlam`; #635 adds 70 and 71, made for combos (`SecondSwipe`, `BloomBurst`). A strip that stops short of its target (`Attack.Short`) has how far away the target stood as its `Radius`; for any other strip it is 0 |
| 29 | `Landed{ID, At}` | the hit |
| 30 | `Opened{ID, At, Until}` | the creature is open (stars) |
| 31 | `Closed{ID, At}` | the open time is over |
| 40 | `Cancelled{ID, At}` | the creature was defeated during its wind-up. A hit that does not defeat it never cancels |
| 41 | `PlayerHurt{Who, By, Harm, Health, At, Keeper}` | a creature's hit took health from a player. `Keeper` is the player who hit them in a duel, from protocol 36; always 0 until #635 |
| 42 | `Downed{Who, At, UpAt}` | a player's health is gone; `UpAt` is when they get up by themselves, 0 for not known. Sent again when that changes |
| 43 | `Up{Who, Pos, Yaw, Health, SafeUntil}` | a downed player is up, at `Pos`. The server moved them: the game of `Who` moves its own body there |
| 44 | `Vitals{Who, Health, Most}` | a player's health |
| 45 | `Dodged{Who, ID, Count, At}` | a clean dodge: the player was inside the ground during the wind-up and out of it at the hit |
| 46 | `Embers{Who, Dodges, Embers}` | what a player earned in a run that is over: a score for this session |

Tags 32 to 34 are the messages for joining, so the events after them
start at 40. A game of protocol 3 is refused when it joins, as any game
of another protocol is.

## Potions, orbs and sealed arenas (protocol 37, #670)

These are the messages for the potions, orbs, alert beat and leash of #670 and
for the bosses of #639 and #635 (`internal/proto/survive.go`). All of them are in
use: the potions, the orbs and `StatusDrinks` (below), `StatusAlert` and
`StatusEvading` ([Packs](#packs-notice-chase-and-give-up-670)), and `Arena`
([Sealed arenas](#sealed-arenas-670)). Nothing here is saved: the save form stays 25.

| Tag | Message | Who sends it, to whom | When | Used first by |
|---|---|---|---|---|
| 198 | `Drink{}` | the game | the player presses the potion key | potions |
| 199 | `Potions{Charges, Most, Next, From, Until, Refused}` | the server, to its keeper only | they join, their potions change, and after every `Drink`. `Refused` says why one was not drunk: `DrinkEmpty`, `DrinkFull`, `DrinkSoon`, `DrinkCannot` | potions |
| 200 | `Orb{ID, Source, Thing, Pos, From, Until}` | the server, to the orb's keeper only | an orb comes out of a defeated creature (`OrbCreature`) or at a notch of a boss's bar (`OrbNotch`) | orbs; bosses for the notches |
| 201 | `OrbGone{ID, Why, At}` | the server, to the orb's keeper only | nobody took it (`OrbOver`), or the server gave its keeper a charge (`OrbCharge`) or health (`OrbHeal`) | orbs |
| 202 | `Arena{Boss, At, Radius, Half, From, Until, Inside}` | the server, to everyone in that world, and to who comes later | the arena seals, a keeper in `Inside` changes, and it opens (`Until`): the boss is defeated, or resets | in use |

The new states of `Status` go to everyone in the world, and to who comes later:

| State | Of | When | Used first by |
|---|---|---|---|
| `StatusAlert` 23 | a creature | it has seen a keeper and stands for its beat, until `Until`. `Amount` is 1 for the one of its pack that barks, and who comes later is told 0. `Until` at the time it is sent ends it: the keeper left | in use |
| `StatusEvading` 24 | a creature | it gave up, and nothing hurts it until it is home and whole. `Until` is the latest that can be; it is told again as it gets home, and once more, with `Until` at that time, as it is over | in use |
| `StatusDrinks` 25 | a keeper | they drank, and the slow part heals until `Until`. This is all that others see of a drink | potions |
| `StatusRoar` 26 | a boss | it is at half its health and roars until `Until`: it hits nobody, and then makes other moves (#635). `Until` at the time it is sent ends it: the fight was reset | in use |

`StatusSpots` stays the Acorn Slinger's own notice, with his own clip.

**An arena's shape.** A site on the land is a circle (`Radius`); a dungeon's
room is a box (`Radius` 0, and `Half` to each side of `At`). The fog edge and
the stop of a game's own body both come from it.

How these features use older messages.

| What | Carried by |
|---|---|
| A held block, seen by others (built, #635) | `Guarded` with an `Until` far ahead as it is raised, and again with `Until` at the time it is lowered. It goes to everyone in the world, and to who comes later |
| Health of a potion or an orb | `Mended` with `By` 0 for each part that heals, for the +n; `Vitals` where no +n is to show |
| Regeneration out of combat | `Vitals`. The keeper's game sees its health rise with the same `Most`, no `Mended`, and no slow part of a potion under way (`Potions.Until`): that is regeneration, and its bar shimmers |
| A boss's bar on the land, its phase and its reset | `Boss`. The notches are 75, 50 and 25 % of the thing's `Most`. `Phase` is `PhaseWhole` or `PhaseHalf`, or -1 for a boss with no phases. The Nature Elemental alone has `PhaseRoots` to `PhaseBlossom` with the same numbers: the `Kind` tells which. A reset is a `Boss` with full `Health` and `PhaseWhole`, and an `Arena` with its `Until`. On the land a `Boss` goes to the keepers in the fight, and one with `Health` 0 says that they are in it no more: their bar goes |
| Several blows in one attack | In use ([Boss combos](#boss-combos-and-half-health-635)). Each blow has its own `WindUp` when it starts, with its attack's number. Only `WindUp` carries `Attack`. `Landed` gives the creature's `ID` and hit time `At`. A delayed blow has a longer wind-up. Only the last blow is followed by `Opened` |
| The time to punish | `Opened` starts it and says when it ends; `Closed` ends it |
| A retry after a wipe | `Up`, with the `Pos` of the fog gate outside the arena: the server puts a keeper wherever it says. In a dungeon `DungeonAgain` asks for it, as before |
| Whether a keeper sprints, for the shorter notice | In use. `Moved` reports position without a sprint flag, so the server measures the speed over half a second, and two such in a row count (`gait`). Base forward speeds are 9 blocks a second walking and 14 sprinting. Haste, slows, attacks, guarding and water can change those speeds |

**New attack numbers** (`proto.WindUp.Attack`) may be added at the end of their
list under protocol 37 with no new version, until a build that speaks 37 is
published: no released game speaks it. After that a new number needs a new
version, as an older game drops an attack it does not know. The same holds for
new states of `Status`.

### Health Potions, health orbs and rest (#670)

The server decides all of it: `internal/server/potions.go` and `orbs.go`, with
the numbers of `data/world/survival.json`
([its keys](tooling.md#worldsurvivaljson)), read by `internal/survival`. The
game shows it (`cmd/emberkeep/potions.go`, [the look](ui.md#health-potions)).

- **A drink** (`Drink`, on Q) spends a charge and heals 35% of the most health
  at once and 15% over 3 s. The next one is a second later. The slow parts
  of two drinks run side by side, each to its own end. It is refused, and spends nothing, in
  this order: `DrinkCannot` (down, in a duel or on a quest's film), `DrinkFull`,
  `DrinkEmpty`, `DrinkSoon`. It stops no movement and protects from nothing.
- **Charges** are 4. The first dungeon cleared gives a 5th and the Spring Ember
  in the keeper's hearth a 6th, read from the deeds already saved. A new charge
  comes full. Nothing of the potions is saved: they are full when a keeper
  joins.
- **They are filled** at a lit waystone, at home (the Home Hex, or the
  Hearthyard of an older world), as a keeper gets up after a knockout or a
  second wind alone, at Try again, and when a run ends. In a fight a waystone fills them only as the keeper
  arrives. A friend's helping hand in a fight does not fill them.
  Sparring costs no potions: they are full again after it.
- **An orb** belongs to one keeper, and only they are told of it. A defeated
  creature rolls once: 15%, or 35% for a pack's leader, a strong foe or a boss, doubled while a
  keeper there is under 60% health. Then each keeper who took part gets a copy.
  Seedlings, quest foes, Sparring, duels and friendly things give none. It lies on ground that a
  keeper can reach, for 30 s, at most 12 for a keeper: the oldest makes room. Within 2.5 blocks
  it gives one charge, or 15% health when the charges are full. With both full
  it stays.
- **Notches:** as a boss's health passes 75, 50 and 25%, each keeper there gets 2
  or 3 orbs near it, clear of any marked attack. A blow past two gives both, and the last
  blow gives what is left. Each comes once in a fight: a boss that heals does not renew
  them, and one that is reset does. A boss is what an arena, a court or a Heroic
  banner has, a dungeon's boss or mini-boss, and a ward's. The Obsidian Gargoyle has none.
- **Rest:** 5 s after the last harm taken or done, 8% of the most health a
  second in two parts a second, until whole or until any harm. The burn of a keeper's own blow counts as harm
  done. There is none in Sparring, in a duel or while down. It took the place of
  the wards' old rule (whole again after 10 s outside).

**Who comes later.** The change that first sends a state or an `Arena` also
tells it to a keeper who comes into the world or sees the creature only then:
a keeper's states in `partStates`, a creature's in `thingStates`. A stagger is
told there already (`staggerSaid`). An attack under way is told only for
creatures with antics; the bosses' change is to tell a chain's current `WindUp` too.

## Carving (protocol 5, #203)

Hits in a combat place take whole layers of small cubes off the top of
the floor (`internal/carve`, `internal/server/carving.go`). The design is
`design/vfx/vfx_destruction_v1.md`, sections 2 to 4 and 10, on the
design branch. Every number below is in `data/effects/carve.json`.

- **The rules.** One layer is one world part, 1/8 block. A light hit
  takes 1 layer, a heavy hit up to 2, and a column (one of the 64 of a
  block's top) is never deeper than 2. Carving never removes a whole
  block, never touches the block below, and drops nothing. A block is
  carved only if its top is open to the air and its material carves on
  that weight: sand, dirt and grass on both, stone only on heavy, brick,
  wood, leaves and water never.
- **Footprints**, each from where the move is done and the way it faces:
  the swing's tip disc (r 0.25, 1.6 ahead and 0.4 left of the feet); the
  slam's ellipses round the middle of its strip (radii 1.0 × 0.75 for 2
  layers, 1.75 × 1.25 for 1, inside the 6 × 3 strip); the Sproutling's
  landing disc (r 0.5); the Cinderhound's furrow (0.5 wide, the last 1.5
  blocks of its slide); the Brambleback's track (1 wide, the whole roll).
  A column is in a footprint when its middle is.
- **When.** A player's blow carves at its hit moment (Swing 332 ms, Shield
  slam 362 ms), whether or not it meets anything, unless the player's
  feet are more than 1 block above the floor. A Sproutling carves at its
  hit; a Brambleback when its travel ends. The Cinderhound's furrow grows
  over its skid (`grow_steps` 4, `grow_ms` 300 on the move): 4 `Carved`
  events, at its hit (800 ms) and 100, 200 and 300 ms later. Each carves
  the next quarter of the furrow from its start, so the furrow is whole at
  1100 ms (`carve.Rules.Times`, `Hit.Step`). Each step has its own seed
  (the hit's time is the step's). A step that the budget refuses is not
  made, as any carve. The steps stop when the creature goes. Only in the
  training grounds: the land is never carved.
- **Protected.** The grounds' arrival pad (3 blocks round it), the
  target's place (1 block round it, also during a run) and the wall's
  ring are never carved. A block is protected if any part of it is within
  the radius.
- **Caps.** At most 256 carved blocks in the grounds (1024 in a dungeon)
  and 64 in one chunk. Past a cap, the block carved longest ago grows back
  early.
- **Regrow.** A carved block grows back 20 s after the last carve on it,
  but not while an enemy telegraph covers any part of it: from the
  wind-up's start to 200 ms after its hit (the flash hold and fade), or
  120 ms after a cancel. Every carved block grows back at once when a run
  starts (from the start screen or with Again, so practice carves made
  outside a run go too), when a run ends, and when the last player leaves
  the grounds. The server makes the block whole at once and sends one
  `Healed`; the game shows it growing back over 800 ms.
- **Sync.** `Carved` gives each changed block as it is now: its two top
  layer masks, not what the hit took, so a game that applies the events
  in order has the server's floor, and applying one twice changes
  nothing. `Healed` names blocks that are whole again; the server sends
  at most one every 250 ms, except at a run's end. A block that grew back
  and is carved again before its `Healed` is sent is left out of that
  `Healed`. A player who comes in later gets the carved floor in the
  grounds' chunks, which carry parted blocks.
- **Seed.** A player's carve uses the seed of their `Strike`, so the
  striker's own game can throw the same pieces before the server answers.
  A creature's carve uses FNV-1a of the world, the creature's ID, the
  attack and the hit's time in ms.
- **Budget.** In any 1 s a world sends at most 20 `Carved` and 4096 bytes
  of `Carved` and `Healed`. A carve past it is not made at all, so the
  floor stays the same everywhere. Blocks that grew back wait in the next
  `Healed` until there is room, and a large batch is split; only the
  heal-all (a run's start or end, the grounds empty) goes outside the
  budget. A carved block takes 21 bytes on the
  wire and a healed one 5; a slam is about 15 blocks, 330 bytes, and is
  always one `Carved`. The Cinderhound's furrow is 4 small `Carved` of
  1 or 2 blocks each.
- **In the game** (`cmd/emberkeep/online.go`, `remesh.go`) a `Carved`
  is applied to the game's copy of the world at once. A `Healed` starts
  the regrow animation (`cmd/internal/carving`): the block is made whole
  in the world only after `grow_ms` (800), and a new `Carved` on it stops
  the growth. The changed chunks, with the chunk beside a block on a
  chunk's edge, wait in a queue where the same chunk joins.
- **Remesh.** Each frame, when no build runs, the game starts a build of
  at most 2 waiting chunks (1 with Low or Off effects) on the background
  mesh workers (`mesh.BuildAsyncWith`). The main thread only uploads what
  is done. The world has no locking, so nothing writes it while a build
  runs: new `Carved` and `Healed` events wait in the link, grown blocks
  wait in the regrow, and a dig, a place or the look toggle first
  calls the build off (`scene.settle`): its chunks go to the front of the
  queue, and one called off twice running is waited for. A travel drops the build's
  result (`forgetMeshing`). F3 shows the last and the most main-thread
  remesh time and the chunks waiting.
- **Exposed faces** (spec §3.3). A face that a carve or a chip lays bare
  shows what the block is made of (`world.BlockID.Exposed`): grass the
  dirt tile, and sand, dirt and stone a tile of their own
  (`TileSandExposed`, `TileDirtExposed`, `TileStoneExposed`). The atlas
  paints each from the block's tile, each colour channel times 1 +
  `exposed_percent`/100 of the material in `carve.json`: sand -12, dirt
  -10, stone +8. A face is laid bare when it was inside the block, or when
  it meets an opaque block that lost pieces (the wall of a cut, and the
  face of a whole block beside it). A face that meets air or water keeps
  the block's own tile. There is no decal: it is the tile alone, so the
  joined faces, the light and the telegraphs (which lie on it) are as they
  were. The rising parts of a regrow show the same tile below the old top.
  With `-data`, a changed `exposed_percent` paints the atlas again on the
  next frame (`carving.Tint`); the meshes do not change.
- **Joined faces.** A parted block's small faces that face the same way,
  lie in the same slice and have the same picture and colour are drawn as
  one rectangle (`addPart` in `internal/mesh/part.go`). The colours are
  still worked out per small face, so the picture is the same.
- Every game applies the same events in the same order, so the worlds
  match after the same events whatever the frame times
  (`TestTwoGamesCarveAlike`).

| Tag | Event | Meaning |
|---|---|---|
| 47 | `Carved{World, Seed, Cells}` | a hit carved the floor. Each cell is `{Block, Top, Second}`: the block and the columns gone from its top layer and the layer under it, bit z*8+x |
| 48 | `Healed{World, Blocks}` | these carved blocks are whole again |

**Measured** (Apple M3 Max, `go test -bench Grounds ./internal/server/`,
the grounds' chunk with the most sand, 1024 blocks of sand on top):

| The chunk | Mesh, no light | Mesh with light | Light bake | Vertices |
|---|---|---|---|---|
| As made | 0.22 ms | 0.68 ms | 0.46 ms | 6 090 |
| At the cap (64 carved blocks in it, 256 in the grounds), before joined faces | 1.56 ms | 3.80 ms | 2.25 ms | 36 798 |
| At the cap, faces joined (#203 part 2) | 2.0 ms | 4.4 ms | 2.4 ms | 13 476 (15 918 lit) |

Joining faces costs a little more time to mesh but sends about 40% of
the vertices to the graphics card. The time is on the background workers
now. A single slam changes
1 to 4 chunks. Four players spamming slams and swings for 20 s
(`TestFourPlayersSpammingSlams`) sent 380 `Carved`, at most 20 and 2621
bytes in one second, and the server's carving and ticks took 2.6 ms in
all.

**Main-thread cost of a remesh at the cap** (2 carved chunks, the most
one frame starts; median of 41, hidden window, same machine):

| | On the main thread | Vertices |
|---|---|---|
| Before (#203 part 1: build and upload at once) | 9.6 ms | 73 518 |
| After (build on the workers, faces joined; upload only) | 0.02 ms | 31 416 |

The build itself (about 8.6 ms of worker time for the 2 chunks) runs
beside the frame, and its result shows one or more frames later.

## Season 1 progress (protocol 12, #322)

Since protocol 29 (#461) what this part calls a family is a weapon **type**
(`progress.Type`), and a family is a role with several types
(`progress.Family`). The progress record is form 3: it adds, for each type,
whether it is unlocked and its Twist picks and mastery, and the hand may be
empty. See [Quests: the formats](quests.md#weapon-types-and-families).

Each keeper has a keeper level and a level for each of the four starter
weapon families (`internal/progress`, `internal/server/progress.go`).

- `progress.Character` holds the keeper level and XP, the family in hand,
  each family's level, XP, Twist picks and mastery pick, and the Sparring
  XP of the day. Levels run from 1 to `progress.MaxLevel` (10); at 10 the
  XP is 0 and stays 0. A new keeper is `progress.New()`: level 1, with
  the Sword & Shield in hand.
- `Character.Gain` gives XP to the keeper and to the family in hand, and
  moves each up while its XP is enough. `Character.SparGain` gives one
  Sparring creature's XP within the day's cap. The server calls it for
  every keeper in the run when a creature is defeated (`Server.defeat`):
  each gets the full amount (the design default for a party, #322 open
  question 1). Dungeon enemies, chests and clears give `awards.enemy`,
  `chest` and `dungeon_clear` (#324); the end boss will give `boss`
  (#325).
- **Twists (#477):** `Character.PickTwist` keeps a pick once the family's
  level reaches its `twist_levels` or `mastery_level`, or where an old perk
  left a free pick. The server (`Server.pickTwist`,
  `internal/server/twists.go`) refuses one during a fight: in a Sparring
  or dungeon run, while down, or while a blow of the keeper's is under way
  (`Server.mayPick`). Holding the weapon out is not a fight: the training
  grounds keep keepers in fighting mode. It refuses a choice not built, and
  a change of one picked away from a hearth (`Server.byHearth`).
- **What they do** (layer 2): `combat.Weapon.Twisted` gives the weapon with
  the picks that count (`Character.TwistsOn`): the same skills, those with
  a Twist changed as the weapon's file says. It is the same pointer each time
  for the same picks, and the weapon itself for none. The server takes a
  blow's skill from it (`Server.held`) as the blow starts, so a pick never
  changes a blow, shot or spot already out. The game holds it
  (`game.wield`; `Fighter.Change` lets the waits run on), and starts a
  friend's blow from theirs (`other.twists`, from `Outfit`). A pick the
  data no longer offers counts as none, so taking a Twist out of the data
  never stops a world loading. `Skill.Twist` says which it is, for
  `Shot.Twist`, `Spot.Twist` and `Laid.Twist`. See
  [Weapon skills](skills.md#twists-477).
- **What levels give** (#367 part 1): `level_power` in progress.json.
  `Tuning.Harm(c, family)` is 1 + `weapon_harm` × (the family's level −
  1) + `keeper_harm` × (keeper level − 1): ×1.54 for a level 10 weapon,
  ×1.63 with keeper level 10. The server applies it in `Server.strike`
  after the gear (`combat.Stronger`) and before the Bow's
  draw (`combat.Drawn`), through `combat.Levelled`: the hit, a shot's
  burn and a spot's harm, so every harm path (blows, shots, spots and
  burns of all four families, basic attacks and skills) has it, and
  the end boss's glow multiplies on top where the blow lands.
  Heals and wards (#371 S3) are made more by `Tuning.Heal(c, family)`,
  1 + `weapon_harm` × (the family's level − 1), with no keeper part:
  `combat.Levelled` takes both factors, and scales a spot's `heal` and
  its ward's `absorb` by the second. `Tuning.Health(level)` is `keeper_health` ×
  (keeper level − 1), added to the most health with the gear's
  (`Server.fit`, `player.most`): 172 at level 10. The sum of most health
  and of harm (the gear's damage times the levels') is
  `gear.Tuning.Might`, once: `Server.fit` takes the health from it, and
  the game's Character screen its numbers and its Power (#367 part 4,
  `Might.Power`: harm × health × (100 + armour)/100, 100 for a new
  keeper). `progress.BaseHealth` (100) is the one base health of the
  server's `playerMost` and the game's. A keeper level gained
  (`Server.gained`, `levelHealth`) makes the keeper whole at the new most
  outside a run; in a Sparring or dungeon run it adds the health gained
  to what they have (not while down) and tells everyone in the run's
  world a `Vitals`. On joining, `fit` counts the saved level.
- A pick that changes nothing (the same Twist again) does not mark the
  world to be saved, and Sparring at both level caps changes nothing.
- The server tells the keeper a `proto.Progress` when they join, after
  each pick (kept or not, so the game shows what is kept) and after each
  gain. `XP` is the gain, for the game's "+XP"; the game compares levels
  with the last `Progress` to show a level-up. It keeps the last one as
  `game.progress`. Since protocol 16 (#367 part 4) a gain says what gave
  it and where (`For`, `At`; `Server.gained` takes an `xpFrom`): an
  enemy (`XPEnemy`, at its feet, in a dungeon or Sparring), a chest
  (`XPChest`, at the chest), a dungeon's clear (`XPClear`) and the day's
  first clear (`XPDaily`), both at the keeper's feet. `XPNone` is a pick
  or the join.
- **The first clear of the day** (#367 part 4): in `Server.dungeonWon`,
  `Deeds.FirstToday(dungeon, Server.today())` says whether this is the
  keeper's first clear of that dungeon on the server's day; if so they
  also get `awards.daily_first_clear` XP, in the haul too. The day and
  the dungeons cleared on it are kept in the deeds (`Deeds.Day`,
  `Deeds.Today`), so a restart does not give it twice.
- The record (`Character.Append`, `progress.ReadRecord`) has a form of
  its own, now 3; form 1 still reads with the default skill loadout, and form 2 with no Twists, so
  later progress can be added without a new world form. Gear has a
  record of its own (see "Season 1 gear"). The saved
  world (form 6 and later) stores each player's record after their
  build bar. A record out of range
  (a level above 10, XP at level 10, a pick that is not one) stops the
  world from loading, as every other bad part of a save does.

`data/progress/progress.json` holds the rules. Every field is required
and the reader is strict (`internal/strictjson`).

| Field | What it is | Range |
|---|---|---|
| `keeper_xp_to_next`, `weapon_xp_to_next` | XP from each level to the next: 9 numbers, from 1→2 to 9→10 | 1 to 1000000 |
| `awards` | XP for a dungeon `enemy`, a `chest`, a `dungeon_clear`, the `boss`, a Sparring creature (`spar_enemy`), the most Sparring gives a keeper in a day (`spar_daily_cap`), and the more each dungeon's first clear of a day gives (`daily_first_clear`, #367 part 4) | 0 to 100000 |
| `skill_levels` | The 4 weapon levels that bring a new skill (#371): every skill of a weapon after the signature is at one of them (`combat.CheckLevels`, run by `playground -validate` and a test); a level whose skill is not built yet says "Coming soon" | 2 to 10 |
| `twist_levels` | The 4 weapon levels at which a Twist is picked, in order (#477). Each is above the level of the skill it changes (`combat.CheckLevels`) | 2 to 10 |
| `mastery_level` | The weapon level at which the mastery is picked | 2 to 10 |
| `level_power` | What each level above 1 gives (#367): `weapon_harm`, the harm a weapon level adds to that family's blows, as a fraction (0.06); `keeper_harm`, the harm a keeper level adds whatever the weapon (0.01); `keeper_health`, the most health a keeper level adds (8). And enemy levels' soft gate (#367 part 2): `below_enemy`, the share of harm less for each keeper level below an enemy's (0.15), and `least_harm`, the least share (0.25) | 0 to 0.25; 0 to 0.1; 0 to 50; 0 to 0.5; 0.05 to 1 |
| `weapons` | Every weapon type, planned ones too: each an `id` and a `name`. What a type's Twists do is in its file in `data/weapons` | |

No level is two things: a skill level, a Twist level and the mastery
level are all different. The starting curve is tuned toward the 2–4
hour Season 1: about 350 XP for a solo dungeon run of 12 minutes reaches
keeper level 3 at about 20 minutes, 6 at about 1 hour, 9 at about 2
hours and 10 at about 2 h 15 min (`TestBuiltPacing` keeps the shape).

## Weapon families (protocol 12, #321)

Each keeper holds the starter weapon of one family: the Sword & Shield,
the Bow, the Fire Staff or the Ember Censer (`combat.Of`, by
`progress.Character.Hand`). Each is read from
`data/weapons/<id>.json` (`internal/combat/families.go`) as the
program starts; the Sword & Shield's basic attack, combo and finisher
stay in code (`combat.SwordAndShield`) and in `fluidity.json`. Each has a
basic attack and its skills: the signature skill and up to four more at
the skill levels (#371, [Weapon skills](skills.md)). Every weapon has the
shared Dodge roll.

- **The loadout (#371):** `progress.Character.Loadout` keeps, for each
  family, the skill in each of the four bar slots by the skill's level
  (1 the signature, else 2, 4, 6 or 8; 0 empty), saved in record form 2
  (a form 1 record reads as all zeroes). A level names one skill and
  stays the same skill as skills are added to the data, where a place
  in the file would not. `combat.Weapon.Bar` turns it into places: a
  kept skill stays in its slot while it is unlocked, and an empty slot
  takes the next unlocked skill in level order, so all zeroes is the
  default (the first four unlocked) and a new skill goes on the bar by
  itself while there is room. `proto.PickLoadout` sets it under
  `Server.mayPick` (`combat.Weapon.CheckLoadout`: each slot an unlocked
  skill, none twice), answered with `Progress`. `Server.strike` refuses
  a `Strike` whose skill is not on that bar (`Server.onBar`): a locked
  skill, or one the keeper left off. `Strike.Skill` stays the skill's
  place in the weapon (file order).

- **Later weapons (#469)** are sets of files named after them, which put
  themselves on the lists: `doesOwn` on the server, `combat.OwnPart`, `lookAs`
  in the game. No list is edited. [How to build a weapon](weapons.md).
- **Trying a weapon (#469):** in the training grounds a `SetWeapon` for a type not
  unlocked lends it (`Server.tryOut`) until the keeper picks another, starts
  Sparring or leaves. `Config.Armed` and `Config.AllWeapons`, the game's `-all-weapons`, gives a new
  keeper every type at a level.
- **The shared parts (#480):** spots that move, waves, hopping and
  returning shots, short-lived solid things, creature states and the rest
  are data in the weapons' files (`internal/combat/parts.go`) and are played by
  `internal/server/parts*.go`: `Server.tickParts` runs after the burns and
  before the creatures think. [Weapon skills](skills.md), "Shared parts",
  has the fields, the rules, and what a game is told and shows.

- `proto.SetWeapon` changes the family in hand outside a fight
  (`Server.mayPick`, as for picks), with the weapon out or put away. The server saves it with the keeper's
  progress, answers with `Progress`, and tells the others in the world a
  `Wielded`. `Player` carries the weapon, so a player who arrives sees
  what the others hold. `Blow` carries the striker's family, so a game
  plays another player's blow with that player's weapon.
- A skill is one of three kinds. A melee skill (no `shot`, no `spot`)
  lands where the body stands, as the sword does. A **shot** (`Skill.Shot`)
  leaves the middle of the body at the blow's hit moment, toward the
  place under the reticule (`Strike.Target`, protocol 32, #505): up, down
  or level. See "Where a shot goes" below. It leans toward the enemy
  nearest that line within `assist_deg` and its range, the soft aim of the
  kid-friendly rules. Its range is measured along its way.
  The server moves it in steps of a quarter block (`Server.flyShots`). It
  stops on a solid block, on the first thing it may hurt, or at its range,
  and the server sends `Shot` when it leaves and `ShotEnded` where it
  stops; a game moves it in between. A Lantern Bolt's `burn` takes harm again
  after the hit (`Server.tickBurns`). A **spot** (`Skill.Spot`) is a circle
  placed at `Strike.Point`, the ground under the reticule, which the
  server holds to the skill's range (`placeAt`). Every `every_seconds` for
  `seconds` it takes the skill's harm from enemies inside it, or gives
  `heal` to every player inside it, its user too (`Server.tickSpots`).
  The server sends `Spot` with its time and whether it heals.
- **Where a shot goes** (#505; `internal/server/shotaim.go`,
  `internal/combat/shotaim.go`, `cmd/emberkeep/reticle.go`). The camera and
  the hand are not in one place, so the game sends a place and not an
  angle. `game.reticle` follows the line of sight from beside the body, so that nothing between the camera and the
  body counts, to the first block, creature or other thing to hit, at most the shot's range away. For a
  creature less than a block before the body it takes a place far off along
  the same line; a block that near is aimed at. The server refuses a
  `Target` that is not finite or more than `proto.MaxTarget` (128 blocks) away, and a `Moved.Rise` steeper than
  straight up. A `Target` of all zeros is none: the shot flies level along
  the yaw. The shot leaves toward the place from where the keeper stands by
  then. One that leaves long after its key (Big Wind-Up, Round and Round,
  Come Back! out again) goes by `Moved.Aim` and `Moved.Rise` at that moment.
- The help (`Server.lean`) first looks at what the shot would meet with no
  help. If the reticule is on an enemy, the shot goes to the middle of that
  one, at the height aimed at. If it is on a pane, a lantern or a quest's
  thing, the shot is left alone. Else it leans to the enemy with the least
  angle off the line (`combat.OffWay`; what is over the line counts half,
  for children aim at the ground in front of an enemy), when no wall is
  between. The body of a creature taller than a keeper is as tall as it is
  drawn, so a shot at the boss's head hits.
- Healing (`Server.mend`) raises a player's health up to their most and
  sends `Mended` with the amount, for the game's +n. No player skill
  harms a player (skill-shot rule 9), and a healing spot never harms.
- A basic attack of a weapon with no combo hits at its clip's moment
  (`hitIn`); the combo's clock is the Sword & Shield's only.
- When a player leaves, their shots, spots and burns go (`Server.dropOwn`).
- The server takes a player's word for when a skill may be used again, as
  it does for the sword (see "Fighting" in `fight.go`).

The game side (`cmd/emberkeep`):

- Progress puts the weapon of `Character.Hand` in hand (`game.wield`);
  the Weapons menu's Equip Weapon (`weaponsmenu.go`, #337) sends SetWeapon. Another player's
  weapon comes from Player.Weapon and Wielded, and their Blow is played
  with `combat.Of(Blow.Family)`.
- The held models of the Bow, the Fire Staff and the Ember Censer are
  blocky stand-ins sculpted in code (`figure.StarterItems`) until design
  delivers models; `arms` picks the one of the family in hand. The
  censer's lantern and chain are drawn piece by piece from the pose's
  chain (`cmd/internal/figure/chain.go`, #478; see animation.md).
- The Bow's basic attack is drawn (#341, `cmd/emberkeep/draw.go`):
  pressing starts the clip and holds it (`Animator.Hold`) while the
  button is down, moving it through the wind-up with the draw; letting
  go goes on from the end of the wind-up (`Animator.Let`, `Continue`)
  and sends the `Strike` with `Draw`, the ms held. A Dodge, a right click
  or Esc drops the draw (`game.dropDraw`, `dropClick`, #606); a menu that
  opens by itself lets the arrow go. The server copies the skill with the
  harm and speed of that draw (`combat.Drawn`: let go before `starts_s`
  it is a tap, the quick shot, `tap_power` and `tap_speed` of the full
  one; from there it is a power shot, growing to the whole at `full_s`;
  the harm grows with the square of the draw, and a full draw is
  `full_bonus` times the whole, #366). A full one goes on through
  `full_through` enemies and stops on the next, and a half drawn one
  through half as many; those after the first take `through_share` of the
  harm (`Server.flyShot`, `shotHurts`). No message says that a shot is a
  power shot: its speed does (`powerShot` in `cmd/emberkeep/spots.go`)
  and the arrow leaves `combat.LooseIn` after the Strike. Other games
  play the blow from the end of the wind-up.
- A placed skill sends `Strike.Point` from `placedAt` at the skill's
  range (`game.spotAt`). Only the Sword & Shield's basic attack runs the
  combo; another weapon's hits at its clip's moment.
- Shots, spots and Mended are drawn in `spots.go`: a shot is moved from
  its From and At by its speed and stops where ShotEnded says; a spot
  lies from its From to its Until. Shot and Spot carry server times, so
  they set the server clock as other timed events do (`stampOf`).
- Each weapon skill's own effect (#371 S5) is picked in `skilllook.go`
  (`skillLooks`, by skill id): a shot's by its `Skill` (protocol 21), a
  spot's by its family and skill, and the circles round the body, a
  dash (`dashLook`), Meteor's falling star, a raised shield, a ward and
  a Snare Arrow's hold (`Pinned`, protocol 21, `pinsAt`) by the effect
  they name. `trackAbilities` in `spots.go` runs them from
  `data/effects/abilities.json`. Spin Slash's spin lays the blade's
  trail (`swinging` in `effects.go`). `-bench -bench-skills`
  (`benchskills.go`) measures frames with them all firing.

`data/weapons/<id>.json` (version 3, #469) holds one weapon: the Sword & Shield,
the Bow, the Fire Staff, the Ember Censer, and later ones as they are built. Each has an
`id`, a `name`, a `family` tag (Melee, Ranged, Magic, Support) for the
one-family-per-party check (#326), `length_blocks` (what the weapon adds
to a melee reach), a `basic` (all but the Sword & Shield, whose basic
attack is in code; it must leave `basic` out) and `skills`: 1 to 5, the
signature first at `level` 1, then one at each later `level` in order,
2 to 10. Beside `basic` and `skills` a weapon may have a `signature`: a
skill with no `level`, open from the start, that is on key 1 until the
keeper chooses otherwise (#606; [Weapon skills](skills.md), "The signature
on key 1"). A skill has an `id` (snake case, 3 to 32 of `a`-`z` and `_`,
unique in the weapon), its `level`, a `name` and a
`note` (the fighting bar's words, from the copy review), a `clip`
(`cast`, `chop`, `thrust`, `slash`, `slam`, `block`, `bow-shot`, `volley`, `staff-bolt`,
`staff-cast`, `censer-swing`, `blessing`, or the skills' own of #371 S5: `spin`,
`shield-bang`, `shield-charge` or `bow-leap`, or the Fire Staff's of #478:
`staff-ring`, `staff-nova` (#606), `staff-line`, `staff-fireball` or `staff-meteor`, or the
Ember Censer's of #478: `censer-hug`, `censer-spin`, `censer-blow` or
`censer-set`, or the Bow's of #478: `bow-triple`, `bow-pierce` or
`bow-snare`, and its `bow-volley` of #606: its timing,
and a melee skill's shape), `harm`, `wait_s`, and a `shot` or a `spot`,
not both. A basic attack with a shot may have a `draw` (#341): it is
held to draw and let go to shoot. A skill with a shot or a spot may be
`cast` (#342): a cast bar fills over its clip's wind-up, and a dodge
before its hit cancels it. #371's shapes (S2): `self` (used at once,
no aim), `around` (a circle round the body hit once, with an optional
`burn`), and in a spot `at_self`, `strip` and `first_harm`, and in a
shot `count` and `spread_deg`; [Weapon skills](skills.md), "New
primitives", gives their rules and `Server.around`, `Server.fire`,
`Server.place` and `spot.area` play them. #371's states (S3): `guard`
(a raised shield on a self skill), `taunt_s` (an around hit's taunt),
`knock_blocks` (a push), a shot's `pin_s` and a spot's `slow` and
`ward`; `internal/server/states.go` plays them (`Server.raise`,
`guarded`, `warded`, `giveWard`, `taunt`, `pin`, and `slowAt` in
`weapons.go`), and the games are told of a raised shield and a ward
with `Guarded` and `Warded` (protocol 18), and of a pinned creature with
`Pinned` (protocol 21, also told to a keeper who arrives); a `Shot` says
its skill's place (`Skill`, protocol 21). #371's moves (S4): a skill's
`move` (a dash, `combat.MoveStep`, moved by the game in the physics
ticks; `Server.charge` hurts a forward dash's strip), a shot's `burst`
(`Server.burst`) and a spot's `revive` (`Server.rekindle`). The reader
holds every number to the skill-shot rules:

| Field | What it is | Range |
|---|---|---|
| `shot.speed_blocks_s` | How fast it flies (rule 8: 30 for players) | 1 to 60 |
| `shot.range_blocks` | How far it flies (rule 3) | 1 to 32 |
| `shot.width_blocks` | How wide it is (rule 4) | 1 to 4 |
| `shot.assist_deg` | How far it may lean toward an enemy | 0 to 30 |
| `shot.pierce` | Optional (#343): it flies on through what it hits, hitting each enemy in its path once, until a solid block or its range. The Ember Censer's Ember Wave | `true` or left out |
| `shot.burn` | Optional: `harm`, `ticks`, `every_seconds` after a hit | 1 to 100, 1 to 20, 0.1 to 5 |
| `spot.range_blocks` | How far from the body it may be placed | 1 to 32 |
| `spot.radius_blocks` | Its size (rule 4) | 1.5 to 8 |
| `spot.seconds`, `spot.every_seconds` | How long it lasts, and how often it acts | `every` to 30, 0.1 to 5 |
| `spot.heal` | Healing for each friend inside, each time; a spot with heal has no harm (rule 9) | 0 to 100 |
| `spot.slow` | Optional (#371 S3): enemies inside walk at this share of their speed while it lasts; an enemy spot (rule 9) | 0.2 to 0.9 |
| `spot.ward` | Optional (#371 S3): `absorb` and `seconds`, a ward each friend inside gets; a friend spot (rule 9) | 1 to 200, 1 to 15 |
| `shot.pin_s` | Optional (#371 S3): the enemy hit cannot walk for this long | 0.5 to 4 |
| `guard` | Optional (#371 S3): `seconds`, `share`, `arc_deg` of a raised shield, on a self skill with no around, shot or spot and harm 0 | 0.5 to 5, 0 to 0.9, 60 to 180 |
| `taunt_s` | Optional (#371 S3): on an around skill, how long the creatures it hits pick the user | 0.5 to 10 |
| `knock_blocks` | Optional (#371 S3): on an around skill or a melee blow, how far the creatures it hits are pushed, less what they resist | 0.5 to 4 |
| `move` | Optional (#371 S4): `blocks`, `seconds`, `back`: a dash; not with a shot, spot, around, guard or cast. Forward: aimed, harm, a clip with a width. Back: self, no harm | 2 to 10, 0.2 to 0.6 |
| `shot.burst` | Optional (#371 S4): `radius_blocks` of the circle a ball bursts in; not with `pierce` or a `count` | 1.5 to 6 |
| `spot.revive` | Optional (#371 S4): downed friends inside in a dungeon run get up, then take the heal; a friend spot (rule 9) | bool |
| `draw.starts_s` | Optional (#606): a button let go before this is a tap; the draw grows from here to `full_s`. Left out, it grows from the press | 0 to `full_s` minus 0.1 s |
| `draw.full_s` | Seconds to a full draw: the whole harm and speed. Its clip must have a wind-up | 0.2 to 2 |
| `cast` | A cast bar (#342): its clip's hit must be 0.3 to 1.5 s; not on a drawn shot | `true` or left out |
| `draw.tap_power`, `draw.tap_speed` | The share of the harm and of the speed for a tap; a draw grows them to the whole by `full_s` | 0.2 to 1 |
| `draw.full_bonus` | The harm of a full draw, times the whole (#366); left out is 1 | 1 to 2 |
| `draw.full_through`, `draw.through_share` | Optional (#606), together: how many enemies a full draw goes on through (half as many at half the draw), and the share of the harm that those after the first take | 0 to 5, above 0 to 1 |

A basic attack is never a spot, and a melee skill's clip must hit
something. The starting numbers are in the file's note and are to tune
in the playground.

## Pushes and poise (#639)

`internal/server/knockback.go`, with the numbers of
`data/knockback/knockback.json`
([its fields](tooling.md#knockbackknockbackjson)). Every number there is a
placeholder for Design and the playtest.

- **One push.** `Server.push` is the push of every hit: a skill's
  `knock_blocks` (`knock`, `shove`), a basic attack's (`basicPush`, by the
  weight of the weapon) and the perk Big Shove's. The distance is less by what
  the creature resists. It goes in steps of 0.1 block, each as the creature
  could walk it, and stops at the first wall, raised thing, drop or edge of its
  ground. A basic attack's push and Big Shove's also stop at the first body; a
  skill's goes past bodies, so that it moves a crowd. An attack under way goes on from the new place
  (but see `knock` below); its ground on the floor stays. A push stops no attack.
- **Who stands.** The end boss and rooted creatures never move. Bosses, the
  zones' too, resist all of a push, and large creatures and leaders most of it.
- **A basic attack** pushes the same creature once in `basic_rest_s`, however
  many keepers hit it. **Every weapon's push is 0 as shipped**: the
  weapons were balanced without one, and small pushes move their balance
  tests. The Sword & Shield's combo is also locked (#606).
- **`knock` keeps the start of an attack.** A creature that `knock_blocks`
  pushes in the middle of an attack goes on from where the attack began: the
  weapons were balanced so. Every other push moves that start along.
- `Server.putOut` is not a hit: it moves a creature off the ground a wall
  comes up on, whatever it resists. It goes through nothing either.
- **Poise** is what a strong creature or a boss has against being staggered
  (`poise.on` turns it all on or off). A common creature has none (0) and is
  never staggered by poise, nor is the Acorn Slinger. A Perfect Parry makes it reel for a moment (#635).
- **Good timing drains a share of the whole poise** (`Server.wear`, #635): a
  Perfect Parry, the counter after it, and a roll through a blow. The shares
  are `poise.parry_share`, `counter_share` and `roll_share`.
- **The end boss has poise 0 as shipped**, so no plain hit staggers him. He has
  `timed_poise`, which only good timing drains and which does not refill in
  the fight: three parries break him, or ten rolls through his blows. The code
  for it is there and tested. With poise off, three weapon pairs are already
  14 to 15% apart against him, and their tests allow 15%: any stagger, rare or
  not, moves some of them over it. Bring those weapons closer first, then set
  `ranks.end_boss.poise`.
- `Server.drainPoise(t, points, at)` is the one way to drain poise. Each hit
  drains what its weapon does (`hitPoise`). A combo's finisher and the skills
  named in the weapon's `heavy` drain their own points on top (`heavyPoise`).
- **How often** (`TestHowOftenAFightStaggers`): two to four breaks in 45 s of
  a solo fight with every weapon, and always fewer than its attacks. A weapon
  that hits seldom drains more with each hit.
- **A break** gives up the attack the creature winds up. A shot already in the
  air, and an attack that has hit, run their course. For `window_s` it stands
  and starts nothing, and a hit does `harm_factor` times its harm. A glow (the
  end boss's, or the Old Keeper's arrow) counts in place of that factor, not
  with it. The end boss still changes its phase and goes on mending.
- **No lock.** While staggered and for `immune_s` after, nothing drains
  poise, and then it is full again. It is also full after `refills_after_s`
  without a drain, and when a ward is made whole.
- **What the games are told:** `Cancelled`, which takes the attack's ground
  away too, then `Status` staggered, held and open, all until the end of the
  window. A keeper who arrives is told of the three in the same order.
  A longer hold or glow keeps its own end. A creature that
  its ward heals in a stagger is steady at once (`steadied`): the same three
  with an end of now. A camp out of the doors heals only 10 s after the last
  hit, when no stagger is on. One that is defeated is gone
  with its states. See "Creature cues" in [ui.md](ui.md).

## Season 1 gear (protocol 12, #323)

Each keeper owns gear: pieces worn in ten slots, a backpack of other
pieces, materials, ember essence, fragments and embers
(`internal/gear`, `internal/server/gear.go`). The slots, rarities, tiers and
the rules of what is worn are those of `internal/loot` (#604,
[Loot and gear](loot_and_gear.md)).

- **The model.** A `gear.Piece` has an ID (never 0, never used again in
  the keeper's kit), a slot (Helm, Chest, Legs, Boots, Gloves, Cape,
  Amulet, Ring, Main Hand, Off-Hand), a rarity (Common, Uncommon, Rare,
  Epic, Legendary), a tier, its attack, defense and health, at most one
  perk, and the id of the signature piece it is, if it is one. A main-hand
  piece has a weapon type. There are two kinds:
  - **A tier's piece** (`Tier` 1 to 6) is made by `internal/loot` and
    `data/gear/catalogue.json`. Nothing of it is rolled here.
  - **A Spring piece** (`loot.NoTier`) is of the gear from before the tiers.
    It also has a line, for its name and its numbers: the four weapon
    families' (Melee, Ranged, Magic, Support, in `progress.Family` order)
    and Cloth, the starting set's. It may have a gild level (0 to 5) or be a
    keepsake. `data/gear/gear.json` has its numbers. Spring has no Cape and
    no Ring, and makes no Off-Hand piece.

  A `gear.Kit` holds every piece in `Pieces`, the ID worn in each slot in
  `Worn` (0 for none), `Materials` by id (Spring's and the tiers'),
  `Essence`, `Fragments`, `Embers` and the next ID. The pack is the
  pieces not worn. A Kit is never changed in place: every change gives a
  new one, so the server shares it with snapshots and messages.
- **Names.** A tier's piece has the catalogue's name ("Copper Cap"). A
  Spring piece has the line's word and the slot's noun ("Bramble Hood"), or
  the weapon type's name ("Bow"). The rarity goes before it ("Epic Bow"),
  but not for a signature piece or a keepsake.
- **Stats** (`Tuning.Of`, `Tuning.Stats`): a piece's attack is a percent
  more harm, and a weapon gives its numbers only while its type is the one in
  hand. Every other piece gives all of its armour and health with every
  weapon: there is no penalty for another family (#604). Only an off-hand
  piece gives nothing while a lent weapon takes both hands. Each gild level adds
  `gild.step` (5%) of the piece's numbers.
- **Perks.** A piece keeps its perk's id. `Kit.HasPerk` is the one question the
  server and the games ask ([below](#loot-on-the-ground-604), "Perks").
- **In play.** The server scales a blow's harm, and a shot's burn, by the
  worn weapon's damage (`combat.Stronger`, as the blow
  starts; healing is not scaled). A hit on a keeper takes
  harm×100/(100+armour), rounded, at least 1 (`gear.Taken`, in
  `Server.harm`). Health adds to `playerMost` (100): `Vitals.Most`
  follows, and outside a Sparring run a keeper is whole at the new most
  (`Server.refit`). The starting cloth and the common weapons give
  nothing, so a new keeper fights as before gear and Sparring stays as
  tuned.
- **The start** (`gear.Start`): the common cloth set worn in Helm,
  Chest, Legs, Boots and Gloves, and a common weapon of each of the four
  families, the one of the family in hand held. No amulet, and no off-hand piece.
- **Two hands** (`Kit.Equip`, by `loot.Worn`): the Sword & Shield is the
  only type for one hand, so it alone leaves the Off-Hand free. Equipping any
  other weapon takes the off-hand piece off, and equipping an off-hand piece
  takes such a weapon off, which leaves bare hands. What comes off goes to the
  pack, a full one too: nothing is ever lost.
- **Any piece may be worn** (#604, a working assumption to be confirmed):
  also a weapon whose type no quest has unlocked. `mayWear` in
  `internal/server/unlock.go` is the one place that says so. Weapons still
  drop only for the unlocked types.
- **The weapon in hand.** Equipping a weapon holds it: the family in
  hand changes with it, and the server tells `Wielded` and `Progress`.
  `SetWeapon` (Equip Weapon on Weapons) holds the best weapon of the new family in
  the pack (`Kit.HoldType`: the most damage, then the rarest). When that
  leaves the Off-Hand free and empty, it also takes up the best off-hand piece
  of the pack. With no weapon of the type left, the Main Hand is empty, and
  the Off-Hand too for a two-handed type. A loan changes nothing worn. A worn
  weapon of another family than the one in hand gives no damage.
- **The hearth** (`Kit.Craft`, `Upgrade`, `Forge`, `BreakDown`,
  `Gild`), all pure, rolls from an injected `gear.Rand`:
  - Craft (`CraftTier`) makes a tier's piece of a slot by the catalogue's
    recipe, for the tier's material. Without a tier (`CraftType`) it makes a
    common Spring piece of a slot and a family's line (not cloth) for
    `craft.common`.
  - Upgrade makes a common Spring piece (not cloth) uncommon, same slot and
    line, rolled again, in its place, for `craft.uncommon`.
  - Forge makes an Epic Spring piece of a chosen slot and line for
    `forge_fragments` (10).
  - Salvage (`break_down` in the file) takes a piece in the pack (never a worn one). A tier's
    piece gives some of the tier's material (`loot.Catalogue.Salvage`). A
    second Epic Spring piece of the same slot and line gives
    `break_down.fragments` (3); any other Spring piece gives
    `break_down.essence` by its rarity.
  - Gild adds a level to an Epic Spring piece, up to 5, for
    `gild.costs[n]` × `gild.unit_essence` essence: 10, 30, 90, 270 and
    810 with the starting data. Gilding never fails. The design also
    asks for fragments and materials; the data has essence only for now.
  - Craft and Forge are refused when the pack holds `pack_size` (40)
    pieces.
  - `gear.Giftable` says Epic and Legendary gear stays with its keeper. Giving
    is not built.
- **Taking off** (`Kit.TakeOff`, the request `TakeOff{Piece}`): a worn piece
  goes into the pack with nothing in its place. It is refused in a fight, with a
  full pack (`PackFull`), and for what the hands hold while a weapon is lent.
- **Where.** The hearth works from anywhere, as the Game Guide that
  opens it does, outside a fight (`Server.mayPick`, as for Twists). Equip
  is refused in a fight too. Dungeons (#324) have their own rule in
  `mayPick`; the game then says "Not inside a dungeon!"
  (`proto.NotDungeon`).
- **Loot** (`Kit.Loot`, `Server.loot`): one keeper's drop from a source:
  an enemy, a strong enemy, a solo dungeon boss, a chest or the end boss.
  Every source gives ember essence (the same for everyone); enemies and
  bosses a material with a chance; a chest now and then a common or
  uncommon piece; the end boss `embers` and either a rare finished
  Epic piece or `fragments`. Loot is for the weapon in hand: a
  piece is of a random slot and the hand's line, so a weapon is of the
  hand's type. These are Spring pieces, as a dungeon is in no zone with a
  tier. A win of a zone (`Kit.Reward`, `gear.Win.Tier`) gives pieces of the
  zone's tier, at the same chance. A piece that finds the pack full breaks down at once.
  Loot is personal: a win calls `Server.loot` for each keeper. The
  dungeons call it (#324, see "Dungeon runs"), and the Nature Elemental
  (`FromEndBoss`) for each keeper in the run (#325).
  Sparring drops no loot.
- **Messages** (protocol 12, unreleased, so no new version):
  `Equip{Piece}`, `Craft{Slot, Tier, Rarity, Line, Weapon}`, `UpgradePiece{Piece}`,
  `Forge{Slot, Line, Weapon}`, `BreakDown{Piece}`, `Gild{Piece}` and
  `UpgradeHearth{}` (#325) from the game; the server answers each with a `Gear{Kit, Act, Piece, Refused}`,
  kept or not: `Act` is the request, `Piece` what it made or changed,
  and `Refused` why not (`NotFighting`, `NotDungeon`, `NotEnough`,
  `PackFull`, `NotThat`, and `NotAgain` for a hearth already upgraded).
  `NotThat` is also the answer for a weapon type not unlocked (#466,
  `internal/server/unlock.go`). `UpgradePiece` renews a keepsake too: its
  numbers go up to the best uncommon ones. What keepsakes do is in
  `internal/server/charms.go` and `data/gear/keepsakes.json`.
  `UpgradeHearth` (`ActHearth`) spends one Spring Ember and raises the
  keeper's hearth (`Deeds.Hearth`) once; the server sends the new
  `Deeds` after its `Gear`. It also sends `Gear` on joining (then `Vitals`, as worn health raises the
  most health) and after loot,
  and `Found{Found}` before the `Gear` of a win, for the game's toasts.
  The server trusts nothing: package gear checks the piece is the
  keeper's, the slot and line can be made, and the cost is theirs.
- **What the others see** (`Outfit.Gear`, `Kit.Shown`): for each slot, the
  tier and the signature piece worn, and nothing else of the kit. A weapon
  shows only while its type is in hand, and an off-hand piece only beside a
  weapon for one hand. The server tells it on joining and on a change. The game
  dresses the keeper in it (`cmd/emberkeep/gearlook.go`, `figure.Dress`). A
  Spring piece has no look of its own, so it shows as the character's own
  clothes and weapon.
- **Armour stands** (#604). A stand is a fitting (`fitting.ArmourStand`,
  [Building in fine detail](fine-building.md)) and nothing more. What it shows
  stays in the owner's kit, marked as on that stand (`Kit.Stands`,
  `internal/gear/stand.go`): so a piece is never in two places, and one whose
  stand goes is in the pack again by losing the mark. The stand is known by its
  home block and its fitting. No way of removing a stand knows of gear: each
  Tick `Server.tellStands` drops the marks of stands that are no longer there,
  for keepers who are away too. `StandAct{Do, At, Piece}` puts a piece on, takes
  one off or takes all off; the server answers with a `Gear` (`ActStand`). It
  works on the keeper's own land only (`Server.mayDress`, the one rule of where),
  and not in a dungeon or a fight. `Stand{Who, At, Gear, Weapon}` tells every game
  what a stand shows, as `Outfit` does: on joining and on a change. The game draws
  the wood as any fitting and the gear over it (`cmd/emberkeep/stands.go`,
  `figure.NewStandGear`): the nearest 24 within 64 blocks (placeholders), each one mesh and one
  draw. Equal ones share a model, one model is made in a frame, and one not seen for
  30 s leaves the graphics card, on which there are never more than 32.
- **The record** (`Kit.Append`, `gear.ReadRecord`) has its own form,
  now 4 (#604). In order: the next ID, essence, fragments and embers, the
  materials (sorted by id), the pieces, the ID worn in each slot, then
  `EndBossDry`, the end-boss defeats in a row without an Epic piece, then the
  armour stands with gear on: each one's home and fitting, and the ID on it in
  each slot. A piece is its ID, slot, rarity and tier, its line if it has no tier, its three
  numbers and its gild, its weapon type if it is a main-hand piece, then its
  perk, signature piece and keepsake ids. Reading trusts nothing: a number out
  of range, a material or a perk the data does not have, a piece that cannot
  be, an ID of 0, twice or not below the next, a worn ID it does not hold or
  in the wrong slot, an off-hand piece worn beside a two-handed weapon, a
  piece on a stand that is worn, on another stand or in the wrong slot, a
  short record or bytes after it stop the world from loading. The saved
  world (form 7 and later) stores it after the progress record; a world of
  form 6 or older gives each keeper the starting kit, holding the family in
  hand. `Gear` carries the same record on the wire.
- **Forms 1 to 3 are still read, and converted** (`internal/gear/older.go`).
  They had seven slots and three qualities. Every piece keeps its ID, its
  gild and its keepsake, what was worn is worn, and every count stays:

  | Before | Now |
  |---|---|
  | Weapon | Main Hand |
  | Weapon of the Sword & Shield type | Main Hand, and a second piece: a shield with no numbers, of the same rarity, with the next free ID. It is worn if the weapon was |
  | Head, Chest, Legs | Helm, Chest, Legs |
  | Hands | Gloves |
  | Arms | Boots |
  | Charm | Amulet: its essence number is its Health |
  | Ember-Forged | Epic, with its gild |

  The new shields may bring the pack over `pack_size`. All of it is kept, and
  only new crafts and drops wait for room. No keeper's Power falls:
  `internal/server/gear_tier_test.go` holds this for each world in
  `testdata/saves`, against the Power that the game before #604 gave
  (`testdata/saves/strength.json`).

`data/gear/gear.json` holds the numbers (`gear.Read`; every gameplay
field is required, `note` is optional, and the reader is strict):

| Field | What it is | Range |
|---|---|---|
| `slots` | The ten slots in the order `helm`, `chest`, `legs`, `boots`, `gloves`, `cape`, `amulet`, `ring`, `main_hand`, `off_hand`: an `id`, a `name` on screen and a `noun` for names ("" for the main hand) | |
| `qualities` | The rarities a Spring piece may have: `common`, `uncommon`, `epic`, each with a `name` | |
| `lines` | `melee`, `ranged`, `magic`, `support`, `cloth`, each with a `word` for names | |
| `stats` | For each slot, the range of each stat by quality: `damage` (`main_hand`), `armour` and `health` (armour), `health` (`amulet`). No other slot and no other stat | 0 to 1000, least first, each quality's least not below the one before |
| `cloth` | The starting cloth's `armour` and `health` ranges | 0 to 1000 |
| `gild` | `step` (share of the stats a level adds), `unit_essence`, and five `costs`, rising | step above 0 to 1; 1 to 1000000 |
| `materials` | Each an `id` (a to z, 0 to 9, _), a `name`, and its `quality` (common or uncommon) | 1 to 100 of them |
| `craft` | The `common` and `uncommon` costs: `materials` by id and `essence` | material counts 1 to 1000000; `essence` may be 0, up to 1000000 |
| `forge_fragments` | Fragments to forge a piece | 1 to 1000 |
| `break_down` | `fragments` from a second Epic piece; `essence` by quality from any other | 1 to below `forge_fragments`; 1 to 1000000 |
| `pack_size` | The most pieces in the pack | 1 to 200 |
| `loot` | `enemy`, `strong_enemy`, `boss`: `essence` range, a `material`, its `chance` and `count`; `chest`: `essence`, `piece_chance`, `uncommon_share`; `end_boss`: `essence`, `fragments`, `ember_forged_chance`, `ember_forged_pity` (#367 part 4: the most defeats in a row without an Epic piece; the next always gives one, `Kit.Loot`, `Tuning.PityLeft`), `embers` | essence at least 1: every run gives some; chances 0 to 1; `ember_forged_pity` 1 to 100 |

The numbers are a draft to tune by playtest. The item names other than
the weapons' are drafts for the Player Experience lead.

## Loot on the ground (#604)

What a zone's leaders and bosses and a dungeon's bosses drop of
`data/gear/catalogue.json` lies on the ground for one keeper alone
(`internal/server/grounddrops.go`, `internal/proto/loot.go`).

- **Who rolls.** Each keeper who earned the win has a roll of their own
  (`loot.Catalogue.Roll`), in the zone's tier: a leader or an elite is
  `pack_leader` at its `loot_chance`, and a zone's boss is `boss`. Beaten in its
  Heroic challenge they are `heroic_leader` and `heroic_boss`. An ordinary
  weapon is of a type the keeper has learned. The tier's material and the
  essence go to the kit at once. Small creatures drop nothing, so `enemy` is not
  rolled, and `raid_boss` waits for the raid. The Keep's wards, chests and
  bounties are as before, with no loot on the ground.
- **Dungeons.** A mini-boss and an end boss give all that `gear.json` says, to the
  kit at once: essence, materials, fragments, embers, the ember-forged piece and
  its count of dry wins. Beside it each keeper has one `boss` roll on the
  ground. A dungeon is in no zone, so its tier is that of the first zone whose
  levels reach the boss's (`tierOfLevel`, a placeholder).
- **Where.** `lootPlaces` walks out from the keeper's feet, one block up or
  down at a step, and gives the dry ground it reaches: never in a wall, in
  water or over a chasm. In a zone only what is outside the Heart and the plots
  and within the leash of the site's creatures counts, and in a dungeon only the boss's room.
  Each piece takes the place nearest to where the fountain throws it
  (`lootdrop.Fountain`), a gap from the others. With no such place the pieces go
  to the kit.
- **The messages.** `LootDropped` goes to its keeper only: what popped up from
  where, and for each piece its number, its `loot.Item`, its place, its moment and
  its seed. `TakeLoot{ID}` asks for one. The server checks that it is theirs,
  that it still lies there, that they are not down and that they are within 4
  blocks. `LootNote` answers: taken, the pack is full (it stays;
  what is worn or on an armour stand does not count), too far (it
  stays), or no such piece, as for a request that comes twice. After a piece is
  taken come `Found` and `Gear`.
- **Nothing is lost.** A piece is on the ground or in the kit, and moves in one
  step. What still lies goes to the kit, over the pack's size if need be
  (`sweepLoot`), when the keeper leaves the site, the dungeon or the world they
  are in, goes down, or leaves the game, and after 180 seconds. A saved world has
  what lies in the kit already (`wholeKit`), so a server that stops loses none.
  Once the kit holds 2000 pieces, further ground loot is broken down
  (`gear.Kit.Take`). The record holds up to 2048 pieces to allow for quest gifts.
- **After the last boss** the clear screen waits up to 8 seconds more while
  pieces lie, and then has them all in the haul.
- **Perks** ([what each does](loot_and_gear.md#perks)) are `internal/server/perks.go`.
  `hurtBy` asks for Big Shove and Warm Spark after a hit (`perksHit`), and `harm`
  for Thorn Bounce and Good Friend. A spark and a thorn wait in `Server.perkHits`
  and land in `tickPerks`, through `hurtBy`, so that they earn what a blow earns.
  Their `proto.Hurt` has the cause `CauseSpark` or `CauseThorns`, which sets off no
  perk. `proto.PerkSpark` tells the games of a spark on its way.
  Two are the games' own: Muck Walker makes shallow water no slower
  (`physics.Input.Sure`), and Lantern Light is a lamp of `charmLamps`, for a friend
  by `proto.Outfit.Lantern`. The lamps share the four lights of a frame
  (`glow.Most`) with the hits, the nearest keeper first.

## Dungeon runs (protocol 12, #324)

A dungeon is a row of rooms joined by doors. A keeper starts a run of
one from the Game Guide, from anywhere; the server runs it
(`internal/server/dungeon.go`) and the game shows it
(`cmd/emberkeep/dungeons.go`; see "Dungeons" in [ui.md](ui.md)).

- **A world of its own.** Each run is a new `world.World`, laid out by
  `dungeon.Build` from the dungeon's data and a seed drawn when the run
  starts. It is never part of the land: the land, the grounds and the
  workshops are not touched, and the run is never saved. Its world
  number in the server is `dungeonBase` (1<<24) plus the run's number,
  above every workshop's; the game is told `proto.Dungeon`. Several runs
  go on at once, each with its own world, creatures and props, and the
  keepers of one never see another's. A run ends, and its world and
  creatures go, when nobody is left in it: everyone left early, the
  clear screen closed, or the last keeper left the server.
- **The party.** A run holds the keepers of a party (see "Parties",
  #326): one to four, who all go in together. Nobody joins after the
  start, so the run keeps its size at the start (`size`): it sets how
  much stronger the run is, for good, and the challenges played alone.
- **Kept apart.** Going in moves the keeper as travel does (`move`): the
  world comes whole after `Entered`, then the props, then
  `DungeonState`. From a dungeon the only way is home (`Travel{Land}` or
  `DungeonAct{Leave}`), to where they left the land, even if the run
  started from the workshop or the grounds. Travel to the grounds or the
  workshop from inside is refused, and so is a new run.
- **Rules inside.** Nothing may be placed or broken: building is only on
  the land and in the player's own workshop. Every gear request is
  refused with `NotDungeon`, and the weapon cannot change (`mayPick`).
  Creature brains, health, `PlayerHurt`, `Downed`, `Up` and `Vitals` are
  Sparring's, through the run (`thing.run`), but going down is the
  dungeon's own: downed and revive (see "Parties"). Carving is only in
  the grounds.
- **Rooms and doors.** Each room is walled, with a doorway of planks to
  the next. A room's foes come out when a keeper walks into it, each at a
  spot in the room's far part, and stay inside its walls. They notice keepers as
  [a pack](#packs-notice-chase-and-give-up-670) does, but for a mini-boss and the
  end boss, who come at once. While they are
  out its door is shut: a keeper who comes up to it is told
  (`DungeonNote{NoteLocked}`, with `First` the first time in the run).
  The last foe beaten opens the door (the planks become air, and the
  chunks are sent) with `NoteOpen`. The last room's last foe clears the
  dungeon.
- **Enemies** (#325). The kinds are the Sproutling, the Cinderhound, the
  Brambleback (a bruiser that rolls), the Mire Newt and the Bloom
  Spitter (lobbers that keep away and throw a seed that lands where its
  circle is), and in each solo dungeon's last room a mini-boss with boss
  loot: the Drowned Gardener (three splashes in a row across where the
  keeper stood, with room between), the Bloomwarden (a ring of thorns
  with a safe middle) and the Old Rootmother (a sweeping fan close by, a
  slam under a keeper out of its reach). Their health, speed, harm,
  reach and wait come from the file's `enemies`, times the dungeon's
  `health` and `harm`, and their health times the party's (#326). A lob hits when its seed lands: its wind-up plus
  its flight at 10 to 14 blocks/s. Every attack's wind-up in the spring
  tier is at least 0.65 s (#339: a standard enemy's is 0.7 to 1.0 s) and every shape leaves somewhere safe to stand
  (tested).
- **Rewards.** Each foe beaten gives every keeper in the run the enemy XP
  and their own loot (`Server.loot`: `enemy`, `strong_enemy` or `boss` as
  the data says). A chest in a beaten room opens when a keeper comes up
  to it (`NoteChest`): chest XP and chest loot for each. Clearing opens
  every chest left, gives `dungeon_clear` XP, marks the dungeon cleared
  for each keeper, and after the "Dungeon clear!" moment sends each their
  own `DungeonHaul{XP, Found}` and the clear screen. Every enemy loot
  gives Ember Essence, so every run does. The clear screen stays at most
  120 s; then the keepers on it go home.
- **Challenges.** Hits change props: a blow or a shot breaks a glass
  pane and lights a lantern (`Prop` with `State` 1). The run keeps
  whether any glass broke and any lantern was lit, and when the cellar's
  water goes down (`flood_seconds` after the start, the water becomes
  mud). Cleared without breaking glass (Untouched garden), without a
  lit lantern (Lights out) or before the water went down (Against the
  flood), the challenge is done for each keeper (`NoteChallenge`). Any
  dungeon finished alone with no dodge roll and no Shield Slam is Brave
  and bold (#325).
- **Deeds.** The dungeons each keeper has cleared and the challenges done
  (`dungeon.Deeds`) are saved with them (save form 8) and sent on joining
  and when they change (`Deeds`), with the hearth's tier (#325). The
  Elemental's Garden opens when each solo dungeon is cleared once
  (`Tier.EndOpen`); `DungeonGo` for it is refused before
  (`server.Config.OpenEnd` opens it for pictures and tests).
- **Messages** (protocol 12, unreleased, so no new version):
  `DungeonAct{Act, ID}` from the game (`DungeonGo`, `DungeonLeave`,
  `DungeonAgain`); `DungeonState{Run, Dungeon, Phase, Room, Rooms, From,
  Until}` (`DungeonStart`, `DungeonFight`, `DungeonOpen`, `DungeonWon`,
  `DungeonClear`; `DungeonOff` when the keeper is out of it),
  `DungeonNote{Note, First, Challenge, At}`, `DungeonHaul{XP, Found}`,
  `Deeds{Deeds}`, `Prop{ID, Kind, Pos, Yaw, State}` and (#325)
  `Boss{ID, Kind, Phase, Health, Weak, Mend, MendAt, MendRadius}` from
  the server. The boss's notes are `NoteBoss`, `NoteThorns`,
  `NoteBlossom`, `NoteWeak`, `NoteMend`, `NoteCalmed` and `NoteEmber`.
  `WindUp` now carries `Arc` and `Inner` (a fan's width in radians, a
  ring's safe radius) and `Lob` (a thrown seed's speed, 0 for none); an
  attack with several shapes sends one `WindUp` for each, with the same
  `Start`. From protocol 37 `Boss` may tell of a boss on the land too: see
  [Potions, orbs and sealed arenas](#potions-orbs-and-sealed-arenas-protocol-37-670).
  `DungeonState`, notes and hauls go to the run's keepers; things and
  props to everyone in its world.
- **The deeds record** (`Deeds.Append`, `dungeon.ReadDeeds`) has its own
  form, now 3: how many dungeons cleared and challenges done, then each
  id with its length, sorted and each once, then the hearth's tier (0 or
  1, `MaxHearth`), then (form 3, #367 part 4) the day of the last clear
  and the dungeons cleared on it, as the other lists. Forms 1 and 2 are
  still read, with the hearth at 0 (form 1) and no day. Reading trusts nothing: a day past 2^40, an
  id that is not lower case letters, digits and _, longer than 40, out of
  order or twice, more than 64 of either, or a short record stop the
  world from loading.

`data/dungeons/spring.json` holds the dungeons (`dungeon.Read`; strict;
`note`, `challenge`, `flood_seconds`, `shuffle`, `chest` and a foe's
`health` and `loot`, and a boss attack's sizes it does not use, are
optional). The playground checks it with
`-validate`:

| Field | What it is | Range |
|---|---|---|
| `version` | The file's form | 1 |
| `tier`, `title` | The tier's id and the Guide's title ("Spring Dungeons") | |
| `dungeons` | Each an `id`, a `name`, a one-line `line`, its `levels` band, its `foe_level` (#367: the level of its foes, within the band), its `look` (`cellar`, `glasshouse` or `hollow`), its `challenge` (`untouched_garden` needs the glasshouse, `lights_out` the hollow, `against_the_flood` the cellar and `flood_seconds`), `health` and `harm` (how much stronger its enemies are), `shuffle` (the middle rooms without a chest are shuffled for each run) and its `rooms` | levels 1 to 10, least first; `health` and `harm` 0.5 to 5; `flood_seconds` above 0, up to 3600, and only with `against_the_flood` |
| `rooms` | Each a `width` and a `depth` in blocks, `chest`, and its `foes` | 3 to 5 rooms; sides 12 to 28; a chest only in the last two rooms, at least one |
| `foes` | Each a `kind` (`sproutling`, `cinderhound`, `brambleback`, `mire_newt`, `bloom_spitter`; a mini-boss `drowned_gardener`, `bloomwarden` or `old_rootmother`; `nature_elemental`), a `count`, its own `health` (times the dungeon's, 1 to 5; 1 if left out), its `loot` (`enemy`, `strong_enemy` or `boss`; `enemy` if left out) and its own `level` (#367; the dungeon's `foe_level` if left out; within the dungeon's band) | 1 to 10 in a room; a mini-boss one, in the last room |
| `enemies` | For each kind but the boss: `health`, `speed` (blocks/s), `harm`, `range` (how near it comes to attack) and `wait` (seconds between attacks) | health 1 to 2000; harm 1 to 200; speed 0 to 10; range above 0 to 32; wait 0 to 30 |
| `aggro` | In a dungeon and in `end`, optional: how its foes notice keepers and give them up (#670), with the keys of `aggro` in [world/encounters.json](tooling.md) and `notice` too. Left out, they come at once and never give up | `notice` 1 to 64 |
| `end` | The end dungeon: a dungeon's fields (look `garden`, no `challenge`, `flood_seconds` or `shuffle`), the `locked` words, its `boss` and `party_health` | the last room is the boss's arena: one `nature_elemental` and nothing else |
| `boss` | `health`; `phases` (the two shares of its health where Thorns and Blossom start); `seedlings` and `seedling_health`; `pause` between attacks; `weak` (what a blow in the weak window is multiplied by); `mend` (`seconds`, `heal` a second, `per_seedling` more a second for each seedling standing, `radius`); `attacks` | health 100 to 20000; phases falling, between 0 and 1; 1 to 8 seedlings of 1 to 500; pause 0.3 to 10; weak 1 to 5; mend 1 to 10 s, patch 1.5 to 10 |
| `attacks` | Exactly `root_sweep` (`radius`, `arc` in degrees), `root_slam` and `bloom_blast` (`radius`), `thorn_walls` (`width`, `gap`, `count`), `falling_petals` (`radius`, `count`); each with `harm` and `windup` | harm 1 to 200; wind-up 0.6 to 5 s; fan 3 to 16 long, 25° to 180°; circle 1.5 to 12; petals 1.5 to 4, 1 to 12; walls 1 to 4 wide, gap 3 to 8, 1 to 3 |
| `party_health` | The boss's and the end's enemies' health times this for 1 to 4 keepers at the start | 1 to 5, never going down |
| `party` | #326: `solo_health` (a solo dungeon's enemies' health times this for 1 to 4 keepers), `solo_foes` and `end_foes` (more common foes in every room but the boss's arena), and `revive` | `solo_health` 1 for one, rising, 1 to 5, never above `party_health`; foes 0 for one, rising, 0 to 10, `solo_foes` never above `end_foes` |
| `revive` | `seconds` a friend stands within `reach` blocks of a downed keeper to help them up, with `health` and `safe` seconds; `second_winds` (solo dungeons) and `end_second_winds` for a keeper alone, each after `wind_seconds` | seconds 1 to 10; reach 1 to 6; health 1 to 100; safe 0 to 5; winds 0 to 5; wind seconds 0.5 to 5 |

The end's health and harm make its enemies stronger; the boss's numbers
are its own, times `party_health` alone. Enemy levels (#367 part 2):
`Dungeon.LevelOf(foe)` gives a foe's level, which the server keeps on the
thing (`thing.level`) and tells in `proto.Thing.Level` (protocol 15, #367);
the arena's `nature_elemental` foe has level 10, its seedlings the end's
`foe_level`, Sparring creatures `sparLevel` (1, in `spar.go` with their
other numbers) and the dummy none (0). `Server.hurt` takes the share
`progress.Tuning.Against(keeper level, enemy level)` of every harm a
keeper does (blows, shots, spots and burns all pass through it), rounded
and at least 1, before the end boss's glow doubles it. `strictjson` reads an embedded
struct's fields as the outer one's, so `End` takes `Dungeon`'s. The numbers are a starting point to tune by playtest; the names
and lines are HearthKeeper's copy.

## The Elemental's Garden (protocol 12, #325)

The Spring tier's end dungeon (`internal/server/boss.go`; the game's side
is "The Elemental's Garden" in [ui.md](ui.md)). It is a run as any
dungeon's: rooms of the end's enemies in a garden open to the sky, then
the arena, 28 by 26, where the Nature Elemental waits 6 blocks from the
back wall. It is tuned to be hard for one keeper at level 10.

- **Out.** As a keeper walks into the arena the boss comes out with its
  seedlings at grow spots round it (`NoteBoss`, then `Boss`). Seedlings
  have no brain, and give no XP or loot. The boss does not move; it
  turns to the nearest keeper who is up, and aims each attack at the
  keeper who is up it aimed at longest ago, so its attacks go round a
  party (#326). Its and its seedlings' health are times `party_health`
  for the party's size at the start.
- **Phases,** by its health, never back: Roots (from full), Thorns (from
  `phases[0]`), Blossom (from `phases[1]`), each told with a note and a
  `Boss`. Between attacks it waits `pause`. Roots: a sweeping fan and a
  slam under each keeper who is up, in turn. Thorns: two waves of thorn
  walls across the arena, their gaps on alternate sides, then the Bloom
  Blast, a big circle round it whose wind-up is the weak window
  (`NoteWeak` once): a blow anywhere on it then does `weak` (2) times the
  harm, and its `Hurt` has `Weak` set (protocol 13, #340) so the games
  show `×2!`. Every weapon's blow lands through `hurt`: swings, Shield
  Slam, arrows, bolts and their burn, placed circles and ember waves
  (each enemy an Ember Wave passes through, #343). The
  blast's radius (5.8) leaves a sword swing (4.5 + the boss's girth 2.2
  = 6.7) and Shield Slam (6 + 2.2 = 8.2) able to reach from where it
  misses a keeper (radius + `physics.HalfWidth` = 6.3); a test holds the
  data to it. Blossom:
  falling petals (a circle on each keeper and more round them), and
  Blossom Mending once it is hurt: for `mend.seconds` it heals
  `heal + per_seedling × seedlings standing` each whole second, shown as
  a pink patch (`NoteMend` once). Blows still land while it mends.
- **Calmed.** At 0 health the run is won: `NoteCalmed`, `NoteEmber`, and
  each keeper's own end-boss loot (`FromEndBoss`, with the Spring Ember)
  in their haul. The seedlings go.
- **Challenges,** for each keeper as the run is won: Let them grow (no
  seedling broken), Root and branch (every seedling broken before the
  boss's last blow), Wrong tools (no keeper wielded or struck with a Fire
  Staff in the run), Alone in the garden (one keeper all through), Brave
  and bold, and Two is plenty (#326: a run that started with four,
  won by the two left in it).
- **The hearth.** `UpgradeHearth` spends the Spring Ember and saves
  `Deeds.Hearth` = 1; the Season 1 complete screen follows.
- **For pictures and tests,** `server.Config.OpenEnd` opens the end
  without the deeds and `Config.SkipTo` starts a run in that room (the
  last for a large number), its doors before open.

## Parties (protocol 12, #326)

Parties of one to four keepers on one server, who run dungeons together
(`internal/server/party.go`, `downed.go`; the game's side is "Parties"
in [ui.md](ui.md)).

- **Forming.** A keeper is in a party of their own until they join one.
  `PartyAct{PartyInvite, Who}` asks keeper Who into the asker's party (a
  party of one who has invited is a party); `PartyAct{PartyJoin, Who}`
  joins the party of Who, who invited them, if it has room (four,
  `dungeon.MaxParty`) and none of it is in a dungeon run, else
  `DungeonNote{NoteStarted}`; `PartyLeave` leaves. Joining another party
  leaves the old one; a party left with one keeper and no invitations is
  none. Leaving the server leaves the party and drops invitations to
  them. The party stays together between runs, and leaving a run does
  not leave it.
- **Told.** `Party{Members, Invites, Keepers}` goes to every keeper here
  whenever a party, an invitation, a keeper here or a weapon in hand
  changes (`partyNews`, sent by `Events` and `Tick`): their party in the
  order it formed, the parties that invited them (by their first
  keeper), and every other keeper here with `Invited` for those their
  party invited. Each with name and weapon.
- **Health** (#609). `Vitals` of each member goes to the others of the party as they join it and whenever it
  changes, wherever each is (`tellFriends`, once a tick).
- **Pings** (#609, `internal/server/pings.go`). `Ping{What, At}` from a keeper with a friend in their party goes to
  every member in the same world, them too, as `Pinged{Who, What, At, Until}`, for `proto.PingShown` (6 s). The server
  says where: `At` is the keeper's own place, and only a `PingLook` keeps the asked one, if it is finite and within
  `proto.PingReach` (160 blocks). One each `proto.PingAgain` (3 s) for each keeper; an earlier one, an unknown one and
  one without a party are dropped with no answer. A keeper who is down may ping. Nothing is saved.
- **Starting.** `DungeonGo` from any member starts the run for the whole
  party, from wherever each is. It is refused while any member is in a
  dungeon run (`NoteStarted` to the asker) or in Sparring, and while two
  members hold weapons of one family (`gear.LineOf`): every member hears
  `DungeonNote{NoteFamily, Who}` with the two. Nothing else is checked:
  the party sorts out its jobs. The Elemental's Garden must be open for
  the one who starts it; friends may come along. Weapons are fixed inside
  (`mayPick`).
- **Harder for more.** The party's size at the start (`delve.size`)
  makes every foe's health `solo_health` (solo dungeons) or
  `party_health` (the end, its boss too) times stronger, and brings out
  `solo_foes` or `end_foes` more of each room's first common foe, each at
  a spot mirrored across the room; the boss's arena has no common foe, so
  it gets no extra one. It never changes after the start.
  Loot and XP stay each keeper's own (`Server.loot`).
- **Dropping out.** A keeper who leaves a run before it is won
  (`DungeonLeave`, travel home or leaving the server) is out of it for
  good; the rest hear `DungeonNote{NoteHome, Who, Name}` and choose on
  their own screens to keep going or leave. The run stays as hard.
- **Foes spread.** In a dungeon run a creature counts each other creature
  already after a keeper as 3 blocks (`crowd`) farther, so a party's foes
  spread over it. Sparring's creatures still go for the nearest.
- **Downed.** At 0 health a keeper in a dungeon is down: they kneel,
  cannot move, strike or be hurt, and `Downed` says `UpAt` 0. A friend
  who is up and within `revive.reach` helps them up: the time they stand
  by counts (pausing, never lost, while nobody does), and after
  `revive.seconds` in all the keeper gets up where they knelt with
  `revive.health`, safe for `revive.safe` (`Up`). `Revive{Who, Share,
  Rate, At}` tells the run when a friend comes or goes.
- **Second winds.** A keeper alone in a run (`size` 1) has
  `second_winds` (`end_second_winds` in the end dungeon), counted in
  `DungeonState{Winds, WindsMost}`. Going down uses one: `Downed` with
  `UpAt` `wind_seconds` later, then `Up` where they knelt and
  `NoteWind`. A party has none.
- **Falling.** When every keeper in the run is down and none has a
  second wind coming, in a fight, the party fell: the room's foes go
  (the boss and its seedlings too) and the run is `DungeonFell`, until
  120 s later the keepers go home. `DungeonAgain` then is "Try again":
  every keeper is up and whole at the way into that room, the second
  winds are back, and the room's foes come out again (`NoteBack`
  outside the boss's arena); in the arena a whole new boss. Nothing
  earned is lost: XP and loot came when they were won. Outside a fight
  (no foes), everyone down gets up at once.
- **Sparring** is unchanged: its keepers get up by themselves, together
  when all are down.
- **Messages** (protocol 12, unreleased, so no new version):
  `PartyAct{Act, Who}` from the game; `Party{Members, Invites, Keepers}`
  (each a `PartyKeeper{Who, Name, Weapon, Invited}`, at most 64 in a
  list) and `Revive{Who, Share, Rate, At}` from the server;
  `DungeonState` gains `Winds` and `WindsMost`, the phase `DungeonFell`;
  `DungeonNote` gains `Who` and `Name`, and the notes `NoteFamily`,
  `NoteStarted`, `NoteHome`, `NoteWind` and `NoteBack`.

## The Keep's wards (#443, part K9)

Monsters live in the Keep's wards, on the land itself, not in a world of
their own. The server runs them (`internal/server/wards.go`); where each
ward is, its levels and creatures, and the rules every ward keeps are in
`data/keep/wards.json` (`internal/keep/wards.go`, see
[Tooling](tooling.md#the-keeps-wards)). The design is "Monsters in the
open world" in [The Keep](keep.md).

- **A ward is a run on the land.** The server places the wards on the
  first tick (`makeWards`): each outline moved to the world's blocks
  (`worldgen.Land.KeepOrigin`) and each spawn point put on the floor of
  its column. A ward sleeps with no creatures and no `run`. When a keeper
  comes within its wake reach it wakes: it gets a `run` in
  `proto.Land` with `run.kw` set, and its creatures come out. Its keepers
  (`run.players`) are those who stand in it, joining and leaving as they
  walk in and out (`setKeepers`); `runOf` gives a keeper's ward run from
  `player.inWard`. So `think`, `look`, `mayHurt`, `harm`, `knockDown`,
  `getUp`, Rekindle and `revives` treat it as a dungeon run. 30 s after
  the last keeper left its wake reach it sleeps: its keepers leave it and
  its creatures go. Nothing of a ward is saved; a loaded world has every
  ward asleep.
- **Creatures on the Keep's floors.** A ward's creature moves as a
  dungeon's does, but `wardKeep` holds it to the ground: it stays inside
  its ward's outline, and steps to a floor at most a block up or two down
  from its feet, with room for a body two blocks high, in its ward's
  range of floors. Where it cannot, it stays where it is. So it never
  climbs a wall or comes out of its ward, and the Hearthyard, which no
  ward overlaps (checked by the reader), never sees one.
- **The caps.** At most `most_in_ward` (10) creatures in a ward and
  `most_awake` (40) in the Keep (`wardSpawns`). A ward that wakes while
  the Keep is full brings out the rest as others are beaten or sleep.
- **Who hears what (interest management).** A ward's creature events
  (`Thing`, `ThingMoved`, `WindUp`, `Landed`, `Opened`, `Closed`,
  `Cancelled`, `Vanished`, `Hurt`, `Pinned`, `Dodged`) and its keepers'
  (`PlayerHurt`, `Downed`, `Up`, `Revive`) go only to the keepers within
  its watch reach, `kw.watch` (`tellOf`, `tellThing`). A keeper who comes
  near is told of each creature (`Thing`); one who walks away on the land
  is told each `Vanished`. One who leaves the land or the server is
  forgotten (`unwatch`): their game drops the land's things on its own.
  `meet` does not tell a joining keeper of a ward's creatures; the next
  tick does, if they are near. Everything else on the land (keepers'
  moves, blows, shots) goes to everyone there, as before.
- **Strength.** A creature's health is its kind's in the dungeons' file
  times its level's band (`dungeon.Tier.Band`: the dungeon whose foes'
  level is the highest at or below it) times `party_health` for the
  keepers in the ward (or near it as it wakes); its hits' harm is its
  kind's times the band's. Its level is its own, so a keeper below it
  does less harm (`Server.against`, #367 part 2).
- **Downed in a ward: the Hearth-Bubble** (`wardDown`, and
  `internal/server/bubble.go`, #609). The keeper stays where they fell.
  `Downed` has in `UpAt` when the bubble opens by itself: `bubble_s` (12 s)
  after the fall, or with nobody up in the ward when the first bubble there
  does (`opensAt`), so all who are down get up together. The time only ever
  becomes earlier; then `Downed` is sent again (`fallNews`). A friend who
  stands within the revive reach for `revive_s` (2 s; `reviveTime`) helps
  them up in place with part of their health (`revives`, `delveUp`), and the
  bubble does not open while they help, nor while the Old Keeper is on his
  way (`bubbleHeld`). Opened by itself (`openBubble`), it is `Up` with full
  health at the first of these that will do: where they fell; `safeSpot`,
  the last safe ground they stood on (`noteSafeGround`, each tick; not
  saved); `Land.KeepLanding`, or their own plot in a world with no Keep.
  Ground is safe (`safeGround`) when a body stands still on it, out of the
  water, and it is neither in a ward with a creature out nor within the
  leash of a site that is not cleared. They settle there (`heed` takes no
  `Moved` from far away until the game has moved them), and where they get
  up is saved. A keeper who comes in is told who is down (`tellFallen`):
  `Downed`, and `Revive` if a friend has begun to help, after the `WardState`
  with the name. `Up` goes to everyone on the land, as one who saw the fall
  may have walked out of the ward's reach since, and the game forgets a
  friend's fall and revive ring on `Gone`.
  In a dungeon and in Sparring none of this holds: `UpAt` is
  0 in the one, and the revive takes `party.revive.seconds`. A keeper rests by one rule
  wherever they are ("Potions, orbs and sealed arenas", #670).
- **XP and drops.** A creature beaten gives every keeper in its ward the
  enemy XP (`awards.enemy`) and their own drop for its level (part K10,
  below).
- **The game** (protocol 25). `WardState{Name, Levels, Home}` tells a
  keeper the ward they came into (`setKeepers`) and that they left it (an
  empty `Name`; `Home` after getting up in the Hearthyard, sent after its
  `Up`). The game keeps it in `game.ward` (`cmd/emberkeep/wards.go`):
  `fightRun` gives its body, so `Downed`, `Up` and `Revive` work there as
  in a dungeon run, and `drawWardOver` draws its banners, the marks over
  friends who are down and "Hang on!". `bubblesNow` and `drawBubbles`
  (`hearthbubble.go`) draw the Hearth-Bubbles in the 3D view. Travel
  forgets it.

**Measured (K9).** See "Built so far" in [The Keep](keep.md) for the tick,
the CPU and each keeper's bytes a second with 18 keepers.

## Encounter pockets (#567, #570, #575, #576, #578)

Packs of creatures on the open land of The Bubbling Bog, the Mossy
Meadowlands, the Goblin Crags, the Whispering Amberwood and Dragon's Mountain
Keep, that come back (`internal/server/pockets.go`). The numbers are in
`data/world/encounters.json` ([Tooling](tooling.md#worldencountersjson)).

The sites are those of the generated land (`Land.Bog`,
[The Bubbling Bog](bog.md); `Land.Meadow`, [The Mossy Meadowlands](meadow.md);
`Land.Crags`, [The Goblin Crags](crags.md); `Land.Amberwood`,
[The Whispering Amberwood](amberwood.md); `Land.Mountain`,
[Dragon's Mountain Keep](mountain.md)).
A world from before the zones were in the game has none, so it has no sites,
and nothing here runs in it ([Which worlds have it](bog.md#which-worlds-have-it)).
The meadow, the crags, the Amberwood and the mountain have no hexagons in `data/world/zones.json` yet,
so no world of the game has their sites. On this land the Sproutling and the Brambleback
are the meadow's own kinds (`openLandKind`).

A site needs every creature of its role to have a row in `kindNumbers`, `foes`
and `manners` (`creatureKind`). With one missing it is not placed, so no site
is filled by halves. `TestTheGameHasEveryCreatureOfAZoneWithLand` fails for a
zone with hexagons and a creature the game does not have.

- **Sites.** A site (`encounter.Site`) is a circle with a role: `pocket`, a
  pack; `roam`, the round of an elite; `arena`, the mini-boss's;
  `conservatory`, the creatures of the meadow's glass house; `stream`, those of
  a stream's bank. Only the meadow has the last two. The mountain has four of
  its own: `bridge`, a guard; `vent`, a clutch of hatchlings; `wall`, the
  gargoyle; `court`, the dread-knight. They are placed once, on
  the first tick (`makePockets`), zone by zone. The land gives each zone's
  sites with the nearest to a way in first, so the zone's `first_pockets`
  are the first ones a new keeper comes to.
- **One ward for them all.** A keeper is in one run at a time, and two sites'
  circles may meet, so every site of every zone is part of one `keepWard` with
  `packs` set, held in `Server.packs` and not among `keepWards`. Its creatures think, wind
  up, harm, are beaten and are told of as the Keep's wards' are, and a keeper
  who falls there has a Hearth-Bubble as in a ward. As the run is the whole
  land's, only the keepers at the same site count (`together`): those who are
  down there get up together when nobody there is up.
  `wardsOnLand` gives it with the Keep's.
- **Several zones.** Each site goes by its own zone's numbers (`packZone`).
  `most_awake` is each zone's own, so a full zone never holds up another. All
  the zones together never have more than 160 creatures out
  (`encounter.MaxAwake`). A site comes out whole when there is room for it in
  both, and otherwise waits. The waiting site nearest to a keeper goes first,
  and those behind it do not take the room it waits for (`pocketsWake`). No
  creature is taken away to make room: that comes when a site is cleared or
  sleeps. Where two
  zones meet a keeper is in one fight with the creatures of both. They are told
  the name of one zone at a time (`zoneAt`, `WardState`): that of the nearest
  site they are at. A site of another zone must be 8 blocks nearer before
  the name changes, and it does not change while anybody there is down.
- **Out of sight.** A sleeping site has no creatures and no cost but a
  distance to each keeper. It wakes when a keeper is within `wake_reach` and
  nobody is within `clear_reach`, whichever zone they are in, so nothing
  appears near anybody. A keeper
  who is inside already, as when they joined there, finds it empty until they
  have been away. `sleep_after_s` after the last one left, it sleeps: those
  beaten stay beaten, the others are whole and in place when it wakes, or
  beside it if another body stands there.
- **What is in it** (`pocketFill`) comes from the land's seed, the site's id
  and how many times it was filled: counts, levels, places and the time it
  will be empty (`Tuning.RespawnOf`: a boss has a longer one). A creature with `by_party` has no roll: its
  number is by the keepers near as the site comes out (`pocketParty`, `CountFor`), and a site that slept with
  none beaten is filled again if the party size changed or day turned to night or night to day.
  The hour adds `night_extra`. Creatures with one `share` have one count,
  and each of that number is one of them. A place is on dry, open ground,
  clear of every body on the land; never on a plot or the Heart's hexagon.
- **Coming back** (`pocketCount`). When the last creature is beaten the site
  is cleared. Its time passes only while every keeper is past `clear_reach`,
  also with nobody online. Then it is ready to be filled anew.
- **Sunrise.** `Server.dawns` counts the sunrises that `passDay` passes. A
  site that somebody came to before a sunrise, cleared or not, is filled anew
  once after one or more of them, when nobody is within `clear_reach`. A fight
  begun after the sunrise waits for its own time or the next one.
- **Noticing.** How a pack notices, chases and gives up is
  [below](#packs-notice-chase-and-give-up-670). In an arena and a court it is
  the older way: the site leaves a keeper alone until one of its creatures sees
  them within `notice` blocks of itself, they step into the site, or a blow
  hurts one of it (`noticed`, `alarm`). Then all of it goes for the keepers
  (`pocket.roused`), after the same alert beat as a pack. The blow that began
  the fight still counts. A [sealed arena](#sealed-arenas-670) takes in only the
  keepers inside its edge, and its creatures stay within it.
- **Its ground.** A creature has to do with any keeper within the leash of its
  site's edge (`pocket.leash`: a pack's `aggro.leash`, and else the zone's
  `leash`) and 12 blocks of its height (`thing.minds`). `pocketKeep` holds it to
  that circle, off the plots and
  the Heart, a block up or two down at a step, and a pack also off the quiet
  ground of a waystone. Two packs can meet between their sites, and one never
  calls the other. In the Home layout a keeper on a plot
  or the Home Hex, or within 6 blocks of where one arrives at a waystone
  (`waystoneQuiet`), is out of its fight even within the leash (`pocket.fights`):
  a blow that lands after they step home misses, but they still get their share
  if it is beaten just then.
- **Giving up, in an arena or a court.** With no keeper within the leash each
  walks home, at its full speed until it is back in the site (`stroll`). After
  `give_up_s` it must notice a keeper anew, and after `heal_after_s` it is whole
  again. A pack's site has its strength for the party reset after `heal_after_s`
  with none of it up, and a Heroic fight's clock ends then. An
  elite with nobody to fight walks from place to place in its round.
- **An ambush.** A creature with a `notice` of its own waits in its place, by
  itself, until a keeper it can see comes that near to it, or one hurts it
  (`thing.waiting`). No call of its pack reaches it, and a sprint does not hide a
  keeper from it. It gives up as the others do, and waits again. Only the mountain's gargoyle has one.
- **Strength.** Health and harm are the kind's own times the file's, with no
  dungeon band. `party_health` is set as the first keeper comes to a whole
  pack.
- **Who comes and goes** (#609, `partyscale.go`). In the fight health follows
  the keepers within the zone's `leash` and `join_reach` who are not safe at home. It
  grows at once, and falls only 10 s after each one goes, so that nobody makes a
  boss weak by a step out and in. It changes by 0.6 of the creature's own
  health a second, in steps of a quarter of a second, and each creature keeps the exact share it has left:
  coming and going never heals or beats one, and its bar does not jump. Harm,
  XP, drops and the number of creatures stay. The Keep's wards of an old land do the
  same. Dungeons, sparring and a quest's foes do not. The 0.6 and the 10 s
  are placeholders.
- **XP and drops.** Each keeper at the site as a creature falls earns its
  `xp_share` of the enemy XP, less for one above the zone's levels
  (`Tuning.XPFor`). One creature is worth less than one XP, so the server adds it
  up for each site (`player.packXP`) and pays the whole part as the site is cleared, or as the
  keeper leaves the packs, falls or leaves the game (`payPacks`), or as the host stops (`Settle`, before the last save). What is left
  over counts for the next pack, and is not saved. An autosave pays nothing, so a crash loses the XP of the
  packs not yet cleared, with whatever else came after the last save. Unless `loot` is `none` they
  roll their own drop for its level too, at its `loot_chance`, but never for a key of the Keep. It counts on
  the zone bounties of a Home world (`countZoneDefeat`).
- **Nothing is saved.** A server that starts has every site full and asleep.

#### Packs notice, chase and give up (#670)

`internal/server/aggro.go`, with the numbers of `internal/aggro`: the `aggro`
object of a zone in `world/encounters.json`, and of a dungeon in
`dungeons/spring.json`.

**Who.** A pack is the creatures of one site (a pocket, a stream, a crossing, a
round of an elite), or of one dungeon room. Each has a mind of its own for it
(`brain.wits`).

| Creatures | Notice and call | Alert beat | Leash, run home, whole |
|---|---|---|---|
| Packs and elites of the open land, also a Heroic elite | yes | yes | yes |
| An ambusher with its own `notice` | its own notice; no call reaches it | yes | yes |
| A dungeon's foes | yes | yes | yes, by the keeper's distance |
| A site's arena or court: its boss and his guards | the whole site at once, as before | yes | no: he is whole at once with nobody left to fight ([Sealed arenas](#sealed-arenas-670)) |
| A dungeon's mini-boss, and the end boss | come at once, as before | no | no |
| The old Keep's wards, sparring, quests' creatures, wildlife | as before | no | no |
| The last Acorn Slinger of his pack, who runs off with his sack | - | - | no: he gets away |

- **Notice.** Each creature looks round four times a second, not all at the same
  time. It notices a keeper within `notice` blocks whom it can see, or within
  `fast_notice` if they go at `fast_speed` or faster. The speed is over two
  half seconds in a row (`gait`), so a late report or a warp is no run.
- **Sight.** Solid blocks hide a keeper. `clearWay` walks each cell the line
  goes through, so it misses no corner. Their chest or their head will do; from more than `ledge` blocks of height both must show.
- **The call.** The one that notices, or is hit, calls those of its own pack
  within `call` blocks of itself. They call nobody. A blow is noticed from any
  distance.
- **The beat.** All that were called turn to the keeper for `alert_s` and do not
  move or attack (`stares`). One of them barks. Who gets out of the notice or out
  of the ground in that time is let go, unless they hit one. The Acorn Slinger
  squeals instead, and has no mark; hit first, he waits out the beat too.
- **The leash.** A creature more than `leash` blocks from its home, or one that
  has seen no keeper it goes for in `lose_sight_s`, gives up. Its home is its
  place in the site; an elite's is where it stood as it noticed. Until then it goes to
  where it last saw them. Those of the pack after the same keeper, or after
  nobody, turn back with it, and those that fight another keeper stay. Those after one
  keeper tell each other where they see them.
- **Running home** (`evade`, `goesHome`). It drops its attack and every state,
  a stagger too. It runs at `home_speed` times its speed, past everybody, and
  nothing harms, moves or holds it (`thing.evading`). At home it is whole after
  `reset_heal_s`, and only then can it notice anybody or be hurt. Held up for 2 seconds,
  or after twice the time the way takes and 3 seconds more, it is put at home; if
  somebody has built there, at another place of the site; with no place, it gets whole where it stands. It gives no XP
  and no drop, and as it is whole again there is nothing to gain by it.
- **In a dungeon** a foe never leaves its room, and a room is at most 28 blocks
  long, so it is never `leash` (40) blocks from its home. There the leash is on the keeper: one more than
  40 blocks from a foe's home is out of its fight, can not hurt it, and is lost
  from sight after `lose_sight_s`. The foe then runs home and is whole, as above.
- **What a player sees** (`cmd/emberkeep/alerts.go`): a cream "!" with a dark line
  round it over each head, one call in the creature's own voice (its `idle`
  sound), and on the way home a cool white shimmer with a few motes. None of it is
  orange or red. `-skill-fx parts-alert` shows them.

#### Boss combos and half health (#635)

Twelve bosses fight by `data/world/combos.json` ([its fields](tooling.md#worldcombosjson)):
`internal/combos` reads it, `internal/server/combos.go` plays it, and
`internal/server/phases.go` has the half health. The Nature Elemental has his own
phases. Every other creature attacks as before.

- **A move** is a single blow or a combo of two or three. A boss makes its moves
  in their fixed order: a single blow, the combo, and again.
- **Each blow of a combo** has its own `WindUp` and `Landed`, so each can be rolled
  through, blocked and, if it is of the body, parried. `Opened` comes once, after
  the last hit.
- **The next blow starts** only where a normal attack could: its target is alive,
  known, in the arena and in reach, and the way of a leap is free. Its reach
  counts for 2 blocks more. A step with `aim` turns to its target first; one
  without goes the way of the blow before. If a check fails, the combo ends there
  with the boss's ordinary short recovery.
- **A combo also ends** with a poise break, a held state, a reset, a target that
  is lost and the boss's defeat. Nothing of it is left over (`newCourse`).
- **A delayed blow** (`delay_s`) waits with its blow raised (`creature.Attack.Hold`)
  and comes down in its usual time. Its shape on the ground fills over the whole
  longer warning, so it is full at the hit.
- **The rest** after a move is at least 1.2 s from its last hit to the next wind-up.
  The boss hangs spent under its stars, and a cream glint shows 0.4 s before it is
  over. See "Creature cues" in [ui.md](ui.md).
- **At half health,** once in a fight, a boss roars for 1.5 s when its move under way
  is over: `Status` with `StatusRoar`. It hits nobody then and can be hit. After it, it
  makes the moves of `half`, with shorter rests. A reset makes it whole again.
  In an arena its bar is told with the roar: `Boss` with `PhaseHalf` (`phaseIs`).
  The game draws nothing for that yet: it shows the roar and the `damaged` look.
- **A shut edge** (#670) stops a combo as it stops all else. A keeper who is put outside
  gets no next blow. A leap starts only if the boss's whole body has room where it ends,
  a lunge stops where he touches the edge, and a lobbed or thrown circle that would
  come down past it comes down at it.
- **Heroic:** the warning is shorter as always, never under 0.7 s; `delay_s` is added
  to that. A rest is 0.8 as long and never under 1.2 s.
- **Harm.** A combo multiplies the harm of each of its blows, so that a boss does
  about as much harm in the same time as with its single blows before: up to 3% less or 2% more
  while whole, and 7 to 13% more after half health (`TestCombosHurtAsMuchAsBefore`).

Each blow has its own warning in seconds; **+** is its delay. The time after the hit
before is the "after". The number in brackets multiplies the harm. The rests are the same for
all: 2.6 s after the single blow and 3.2 s after the combo, and from half
health 2.3 s and 2.8 s.

| Boss | Single blow | Combo while whole | Combo from half health | `damaged` look |
|---|---|---|---|---|
| Mossy Ruin Golem | Stone-Fist Sweep 0.85 | Stone-Fist Sweep 0.85, then after 0.45: Ground-Stomp 1.3 **+0.5** (x0.45) | Stone-Fist Sweep 0.85, then after 0.4: Stone-Fist Sweep 0.85, then after 0.45: Ground-Stomp 1.3 **+0.6** (x0.45) | yes |
| Swamp Bear | Heavy Claw Swipe 0.75 | Heavy Claw Swipe 0.75, then after 0.4: Bog Slam 1.15 **+0.5** (x0.55) | Heavy Claw Swipe 0.75, then after 0.4: Heavy Claw Swipe 0.75, then after 0.4: Bog Slam 1.15 **+0.6** (x0.45) | yes |
| Three-Headed Barf Hound | Triple-Bite 0.7 | Triple-Bite 0.7, then after 0.4: Triple-Bite 0.7, then after 0.4: Slime-Lob 1.5 **+0.4** (x0.45) | Slime-Lob 1.5, then after 0.4: Triple-Bite 0.7, then after 0.4: Slime-Lob 1.5 **+0.6** (x0.55) | yes |
| Crystal Troll | Maul Chop 1 | Maul Chop 1, then after 0.5: Crystal Slam 1.5 **+0.5** (x0.5) | Maul Chop 1, then after 0.45: Maul Chop 1, then after 0.5: Crystal Slam 1.5 **+0.7** (x0.5) | yes |
| Amber Treant | Branch Haymaker 1.15 | Branch Haymaker 1.15, then after 0.45: Root Slam 1.55 **+0.4** (x0.55) | Branch Haymaker 1.15, then after 0.45: Branch Haymaker 1.15, then after 0.45: Root Slam 1.55 **+0.6** (x0.5) | yes |
| Elder Owlbear | Claw Combo 0.95 | Claw Combo 0.95, then after 0.3: Second Swipe 0.7, then after 0.4: Wing Gust 1.5 **+0.4** (x0.45) | Wing Gust 1.5, then after 0.4: Claw Combo 0.95, then after 0.3: Second Swipe 0.7 (x0.45) | none yet |
| Ashen Dread Knight | Dread Cleave 0.9 | Dread Cleave 0.9, then after 0.4: Dread Cleave 0.9, then after 0.4: Dread Slam 1.3 **+0.5** (x0.4) | Dread Cleave 0.9, then after 0.4: Dread Slam 1.3 **+0.6**, then after 0.5: Dread Cleave 0.9 (x0.45) | yes |
| Crag Troll | Club Chop 0.85 | Club Chop 0.85, then after 0.45: Crag Slam 1.3 **+0.5** (x0.55) | Club Chop 0.85, then after 0.4: Club Chop 0.85, then after 0.45: Crag Slam 1.3 **+0.6** (x0.5) | none yet |
| Obsidian Gargoyle | Obsidian Rake 0.75 | Obsidian Rake 0.75, then after 0.4: Stone Slam 1.9 **+0.4** (x0.6) | Obsidian Rake 0.75, then after 0.4: Obsidian Rake 0.75, then after 0.4: Stone Slam 1.9 **+0.6** (x0.5) | none yet |
| Drowned Gardener | Watering Can Splash 1.5 | Watering Can Splash 1.5, then after 0.6: Watering Can Splash 1.5 (in the gaps) (x0.55) | Watering Can Splash 1.5, then after 0.6: Watering Can Splash 1.5 (in the gaps), then after 0.6: Watering Can Splash 1.5 (x0.55) | none yet |
| Bloomwarden | Thorn Ring 1 | Thorn Ring 1, then after 0.5: Bloom Burst 1 **+0.4** (x0.65) | Thorn Ring 1, then after 0.5: Bloom Burst 1 **+0.4**, then after 0.5: Thorn Ring 1 (x0.55) | none yet |
| Old Rootmother | Root Sweep 1.2 | Root Sweep 1.2, then after 0.5: Root Slam 1.2 **+0.4** (x0.65) | Root Sweep 1.2, then after 0.5: Root Sweep 1.2, then after 0.5: Root Slam 1.2 **+0.5** (x0.6) | none yet |

The Drowned Gardener has no delayed blow: his second splash falls into the gaps of the
first. The Elder Owlbear opens with his long gust from half health, at its own time.

#### Heroic challenges and best times (#635)

A keeper turns a boss's challenge on or off at its banner
(`Land.Banners`, `internal/server/heroic.go`). The bosses are those of
`data/world/heroic.json`: the Swamp Bear, the Crystal Troll, the Amber Treant,
the Elder Owlbear and the Ashen Dread Knight. The Heartfire Dragon waits for #579.

- **The mode is fixed as the fight begins** (`fightBegins`), when the site's
  creatures notice a keeper, or at the first blow to the boss if that is sooner. The banner cannot be turned until the
  boss is beaten or the site is whole again. What is rolled for is the fight's
  mode, not the banner's.
- **Heroic** changes only the boss: its health (`den.most`), its harm
  (`thing.power`), its rest (`brain.wait`) and its warnings (`heroicShift`). The
  `WindUp` event has the shorter time, and `creature.Attack.Clock` moves the boss as much
  faster through its own way, on the server and in the game, so it is where its
  hit is. No other creature of the site changes, and a normal fight has none of it.
- **The banner turns itself off** after a Heroic win, and when no keeper has been within the
  site's `wake_reach` of it or of the site for `sleep_after`. It stays on after a
  fight that was lost. It is not saved.
- **The time** runs from the first harm a keeper does to the boss to the harm that
  beats it (`bossHit`), by the hits' own server times. It starts again from
  nothing after a reset (nobody in the leash for `heal_after`), when the site
  sleeps, and when the server starts.
- **Alone or a party** is by the rule that makes the pack healthier: a fight that ever had two keepers within the
  zone's `leash` and `join_reach` is a party's, whoever leaves. One who leaves the game
  and comes back in the same fight is one keeper.
- **What is kept** (`keepBest`): for each boss the fastest of normal and
  Heroic, alone and party, with the names of up to four who stood in the leash.
  An equal time does not replace one. It is in the save (`feats.Bests`).
- For a boss with more than one site, a normal win at any of them counts.

**Measured.** Four keepers, each in a pocket of their own with the most it
has (25 December 2026, one busy Mac, other creatures in place of the meadow's;
`EMBERKEEP_POCKET_MEASURE=1 go test ./internal/server -run TestMeasurePockets
-v`):

| Keepers | Creatures out | Tick, mean | Tick, 99th percentile | Sent to each |
|---|---|---|---|---|
| Four in the bog | 48 | 0.050 ms | 0.076 ms | 26 KB/s |
| Two in the bog and two in the meadow | 44 | 0.046 ms | 0.073 ms | 23 KB/s |
| Four in the Amberwood (#576), with the Mac busy, when a pocket had up to 12 (now 10) | 48 | 0.082 ms | 0.117 ms | 31 KB/s |
| Four on the mountain (#578): the bridge, two vents and the courtyard | 22 | 0.039 ms | 0.064 ms | 14 KB/s |
| Four, with the pockets empty | 0 | 0.022 ms | 0.044 ms | 3 KB/s |

In the Amberwood's own run the full bog took 0.055 ms and 0.087 ms, and the wood's empty pockets 0.030 ms and 0.057 ms. In the mountain's run the full bog took 0.055 ms and 0.090 ms, and the mountain's empty sites 0.025 ms and 0.050 ms.

A new-layout world with all five zones, keepers standing among their packs
(25 December 2026, a busy Mac; `EMBERKEEP_POCKET_MEASURE=1 go test
./internal/server -run TestMeasureHomeZones -v`):

| Keepers | Creatures out | Tick, mean | Tick, 99th percentile | Sent to each |
|---|---|---|---|---|
| Four in one zone | 26 | 0.036 ms | 0.052 ms | 15 KB/s |
| Four in four zones | 38 | 0.046 ms | 0.114 ms | 11 KB/s |
| Eighteen in five zones | 115 | 0.259 ms | 0.336 ms | 74 KB/s |

A tick has 50 ms, so creatures need not be sent by distance yet (#595).


### Sealed arenas (#670)

`internal/server/arena.go`; its numbers are `world/arenas.json`.

| Fight | Edge | Whole again, bar, gate |
|---|---|---|
| A site of the role `arena`: Barf Hound, Mossy Ruin Golem, Crystal Troll, Elder Owlbear | the site's circle, shut while the fight goes on | yes |
| The last room of a dungeon: its mini-boss, or the end boss | the room's box, shut the same way until its boss is beaten, also with other foes left | whole and bar yes; "Try again" is its gate. A beaten boss does not come back |
| A site of the role `court`: Ashen Dread Knight | never shut: other keepers walk through | yes |
| Roaming bosses (`roam`) and those of a wall | none | no: they are as packs |

- **Begin.** The boss notices, or is hurt by, a keeper who stands inside.
  Everybody who stands there is in the fight (`player.arena`), also one who does
  nothing. A friend who walks in later is in it too.
- **The edge** is a `physics.Edge`, made from the same `proto.Arena` on both
  sides. The game holds its body inside after each tick (`Player.Enclose`), and
  the server holds what a game says (`enclosed`). It has no top, so no roll,
  leap, blink, push, block or flight goes over it. Creatures stay in as well.
- **Across it** nobody harms anybody, and a parry or a roll wears no poise (`walled`): a blow or shot at the boss from
  outside shows the hit with no harm (`bounces`), and he looks up. A shot fired out of the fight ends at the edge.
- **Leaving.** Whoever is put elsewhere (a warp, a bubble) or quits has left;
  `arenaTick` sees it by where they are.
- **`bossReset`** is the one way back to a whole boss. It runs when nobody in the
  fight is up, nobody is left, or `idle_s` went by with no harm. For `calm_s` after
  it he takes no harm and begins no fight (`resting`). It clears the
  phase (`arena.phase`), the combo under way (`newCourse`), the attack, poise, stagger and states, the notches, the counters of parries, burns, taunts, axes stuck in him and
  Heroic mode, puts him in his place and opens the edge. What a boss gets more
  is to be cleared there too. A Heroic banner stays on, so the next try is
  Heroic, with a new clock.
- **Every other end** (beaten, the site sleeps or is emptied, the run closes)
  goes through `arenaOpens`.
- **The gate.** On the land those who fell get up together `retry_s` after the
  last fall, whole and with full potions, on safe ground outside the edge on the side they came in
  from (`fogGate`). With a friend up in the fight a bubble opens after its usual
  12 seconds, at the gate too. Only a friend inside can help them up, where they lie.
- **The bar.** `Boss` goes to each keeper in a fight of the land, and once more
  with no `Health` as they are in it no more (`bossBars`).
- **Later.** Who comes into the world is told of every shut arena (`toldArenas`).

## The Keep's loot and bounties (#451, part K10)

The design is "Loot for each keeper" and "Daily bounties" in
[The Keep](keep.md). Everything is the server's, and every chest, drop
and reward is each keeper's own.

- **Data.** `data/keep/loot.json` (`keep.ReadLoot`, checked against the
  wards and `gear.json`): the chest reach, the bands by creature level (1
  to 10, as the Spring dungeons' bands: each band's `drop`, `strong_drop`
  and ward `chest`), the hidden rooms' `secret_chest`, and the wards'
  `chests` (id, ward, column). `data/keep/bounties.json`
  (`keep.ReadBounties`, checked against the wards, their creatures, the
  zones' creatures and `gear.json`): the hour the Keep's day starts, the groups, the board's
  and the sharing reach, and the bounties (id, group, the board's line, a
  goal `defeat`, `chest` or `reach`, and a reward). A reward is XP and a
  `gear.Win`: essence, a material at its chance, and a piece at its
  chance, uncommon at its share, of the weapon slot or any.
  `gear.Kit.Reward` rolls a win as `Loot` rolls a source: for the weapon
  in hand's line, or of the zone's tier for a win in one (`Win.Tier`, #604), a piece that finds the
  pack full broken down. `playground -validate` checks both files.
- **The day.** `Server.keepDay` is the days since 1970 in the server's
  zone, each starting at `day_starts_hour` (04:00, `keepDayOf`); tests set
  `Server.clock`. `keepDayTick` looks once a second, and on a new day
  sends every keeper here their `KeepLedger`.
- **Chests.** `makeChests` places each ward's chest with the wards, on its
  ward's highest floor in its column (`floorIn`); a chest's level is its
  ward's highest. `OpenChest{ID}` opens it for the keeper who asks, within
  `chest_reach_blocks` and up and down: once a day for a ward's chest
  (the ledger's day for it is not today), once for good for a hidden
  room's. Its band's `chest` reward: XP (`XPChest`, at the chest) and the
  win (`Found`, `Gear`). Nothing is a block: the game draws each chest,
  shut or open, for that keeper alone. After the wards' chests,
  `makeChests` puts one in each of K8's hidden rooms (`Land.KeepSecrets`),
  by the room's id, on the room's floor nearest its middle
  (`roomChestAt`): `secret`, it gives `secret_chest` once for good.
- **Drops.** `wardDefeat` rolls each keeper in the ward their own drop:
  the band of the creature's level, `strong_drop` for a strong one
  (`loot: strong_enemy`). The rolls are `Server.rand`'s, as all loot.
- **Keys.** `keyDrops` rolls each key of `loot.json` `keys` found where
  the chest was opened or the creature fell, for a keeper who does not
  carry it, and gives it with K8's `giveKey` (`Secrets`, `SecretNote`).
- **Bounties.** `keep.Bounties.Offers(day)` gives the day's offers, one of
  each group, each group stepping on a bounty a day: the same for every
  keeper on the server, so a family does them together. `BountyAct{Take}`
  within `board_reach_blocks` of the board (`Land.KeepBoard`) takes one
  of today's offers; `countBounties` counts one more on each bounty taken
  whose goal matches: a creature beaten in a ward (`countDefeat`, every
  keeper in the ward), coming into a ward (`countReach`, from
  `setKeepers`) and a chest opened (the opener only). With sharing, a
  friend in the keeper's party, here on the land within
  `share_reach_blocks`, counts too, each keeper once. `BountyAct{Claim}`
  at the board, with the goal reached, gives the reward (`XPBounty`).
  Every answer is a `KeepNote`.
- **Bounties in a Home world (#549).** `Server.offers` asks the land: with a
  Keep it is `Offers(day)`; without one `HomeOffers(day, can)`, the same
  turns over `home_bounties`, of which `can` (`Server.hasGoal`) keeps those
  whose creature is at an encounter site of the zone in this land. The
  server alone chooses, and tells the game in `KeepLedger`.
  `countZoneDefeat` (from `pocketDefeat`) counts a zone's creature for the
  keepers at its site and their friends near. The ledger and the protocol
  are as they were: an id is in one list only.
- **The ledger.** `keep.Ledger` is a keeper's own: the day, the bounties
  taken (id, count, claimed) and the chests opened (id, last day), each
  list in id order. A new day takes the bounties away (`Ledger.Today`);
  the chests stay. It is saved with the keeper (its own
  record form 1) and sent in `KeepLedger` with the day's offers; on
  loading, a chest (of `loot.json` or a hidden room) or bounty the data no longer has is forgotten
  (`keptLedger`). The record's reader trusts nothing: lists over their
  most, ids out of order or twice, counts over a goal's most.
- **The game** (protocol 27). `KeepChests` on joining gives each chest's
  id, feet, level and kind; `KeepLedger` the day, the offers and the
  ledger; `KeepNote` what happened (`NoteChestOpened`, `NoteChestEmpty`,
  `NoteTook`, `NoteCounted`, `NoteDone`, `NoteClaimed`) or why not
  (`NoteNotOffered`, `NoteNotDone`, `NoteFar`). `OpenChest{ID}` and
  `BountyAct{Act, ID}` are the requests; every id is `keep.SecretIDOK`'s on
  the wire.

## Planned: lighting

1. Start with a plain renderer: textured faces with simple directional
   shading. Done, and since then the sun, its shadows and nook shading are
   worked out on the processor when a chunk is meshed (see "Light and ground
   cover").
2. Keep the renderer behind a small interface so it can be replaced.
3. Add ray tracing by stepping rays through the block grid in shaders. The
   world near the player is uploaded to the graphics card as a 3D texture.
4. Order of effects: sun shadows, then reflections on water and glass, then
   light-emitting blocks and bounced light with denoising. (The plain
   renderer has a simple form of glowing blocks since #368: see "Light and
   ground cover".)

The ray traced mode needs OpenGL 4.3 or later, so it targets Windows and Linux
with a modern graphics card. `raylib` does not expose what it needs, so the
renderer moves to `go-gl` at that point. macOS caps OpenGL at 4.1 and keeps the
plain renderer.

Hardware ray tracing through Vulkan is not planned. It would need a different
client language.
