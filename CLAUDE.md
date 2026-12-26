# Emberkeep

A co-op voxel dungeon RPG in Go. Read `docs/README.md` first; it indexes the
game design, the architecture decisions, and the roadmap.

## Commands

- `make quick`: the check before a merge, five minutes at most: format, vet, build, and the tests of what changed. It says
  what it did not run. GitHub runs no checks, so nothing else tests the change.
- `make gate`: everything, once per release. Run nothing heavy beside it.
- `make playtest SCENE="troll level=4 weapon=bow"`: start at an exact place, level and gear (docs/playtesting.md). With no SCENE it lists them.
- `make release-check`: the check before a release, on main, on a Mac. It builds every program of a release for the
  Mac, Windows and Linux from a clean checkout. It runs no tests. A version is tagged only when it passes.
- `make test`: tests only. Packages under `internal/` need no window.
  Every test in `internal/server` starts with `t.Parallel()` and changes only its own server (docs/tooling.md, "The server's tests").
- `make run`: start the client.
- `make playtest SCENE="troll level=4 weapon=bow"`: start in a playtest scene (#624); with no SCENE it lists them all (`docs/playtesting.md`).
- `go run ./cmd/emberkeep -screenshot out.png`: draw the start view to a file
  and exit. Use it to check a rendering change. The window stays hidden, for `-bench` too; set `EMBERKEEP_SHOW_WINDOW=1` to see it.
  The sky follows the real clock, so give `-hour 12` when you compare two pictures or two benches.
  Unit tests cannot see shader or texture faults; this can. Add `-x N -z N`
  to start somewhere else, for example `-x 896 -z 896` for the heart's hearth.
  Add `-y N` to start at that height, flying, for example inside a cavern, and `-face X,Z`
  to look at that column. Add `-old-land -x 896 -z 1330 -pitch 28` for the giant Keep from the
  Heart's land south of it, the view tilted up to its top (#383), or
  `-old-land -players 18 -x 940 -z 1540` for the Keep on the horizon from player 1's plot, drawn as its far outline (#431);
  `-hour 23` shows it at night, and `-bench 10 -bench-still` with the same place measures that view's frames. Add
  `-third` for the third-person view. Add `-size 1920x1080` to take the
  picture at another window size, to check the UI at another scale. Add `-demo` to build a small wall first (`-demo-wall house` builds it of timber, plaster and roof tile, to check their fine detail)
  and show the hotbar and the build preview: it runs the same edit and re-mesh code as a click.
  With `-demo`, `-brush 1/8|1/4|1/2|1|2|3|4|6|8` sets the brush the preview shows, in blocks, and `-point X,Y` (each -1 to 1)
  aims it at another point of the screen, for example `-point 0,-0.55` with `-third` for a place
  refused because the character stands there. `-pointer X,Y` (pixels, with `-third`) shows the
  mouse free, as while Left Alt is held, with the pointer there, for example `-fight -pointer 640,648` for a hovered
  slot of the fighting bar (#284: third-person fighting mode captures the mouse in play). Add
  `-pose run -orbit 120` (with `-third`) to check the character: `-pose`
  takes stand, walk, run, sprint, back, strafe, jump, fall, land, roll, swim or tread
  (or the relaxed rest of #270: build idle, build run, fight idle, fight run and the others),
  and `-orbit` turns the camera round the character in degrees. `-model N`
  picks one of the gear sets in `cmd/internal/figure/voxel.go`, and `-boom N` sets
  the camera distance for a closer picture. `-detail off|low|medium|high|ultra` sets how finely
  the world is drawn for one run (#459, docs/detail.md; the default is the Settings
  choice, or High), and `-detail off` gives the picture from before #459 to compare. `-life off` leaves out the signs of life (smoke, flames,
  washing, hens and cats: docs/life.md), and `-life-at SECONDS` holds their motion for a picture. `-look plain` draws the world without the
  sun, shadows and ground cover (`internal/mesh/light.go`,
  `cmd/emberkeep/props.go`), and `-demo -chips` also knocks pieces out of the
  wall and the ground (`internal/world/part.go`, `internal/mesh/part.go`).
  `-dig` digs a trench from the pond nearest the `-face` column into its bank first and waits for the water
  to run in (#388); `-spring` puts a spring on a pillar at the `-face` column, to look at flowing water, for example
  `-old-land -x 896 -z 1498 -y 195 -face 902,1508 -spring`.
  `-wildlife gallery` draws one of each animal (#387, `data/wildlife/wildlife.json`) in a row in front of the camera, `gallery:fox` that one in each of its poses,
  `-wildlife night` the night's animals and `-wildlife off` none; `-bench 20 -bench-low 8` flies low among them.
  `-quest ID -quest-step N` starts on that step of that quest, with the quests before it done (`-quest-all`: every other one too; #465, `docs/quests.md`;
  with `-bench N -bench-still` it measures the step's set piece and how long that takes to load;
  `go run ./cmd/questtool check` checks every quest file, and `questtool map -out quests.svg` draws the set, with no window).
  `-scene crystal_troll -scene-level 4 -scene-weapon bow` starts in a playtest scene, in a world that is not kept; F5 starts it again (#624, `docs/playtest-scenes.md`).
  `-cast pip@hearth` puts one of those who talk in the picture (`docs/cast.md`; `go run ./cmd/casttool -out /tmp/cast.png` draws them all with no window).
  `-bench-herd A,B,BOSS` with `-bench N` or `-screenshot` stands 100 creatures and a boss before a still camera, all moving, to measure what their bones cost (#627; docs/models.md, "How many bones to use").
  `-stand-demo row|hall|screen` puts up dressed armour stands, 20 for `hall` with `-bench`, or opens the screen of one (#604; `docs/ui.md`, "Armour stands").
  `-loot-demo fountain|beams|card` puts loot on the ground before the start (#604; `fountain,1.2` is 1.2 s after the pop; also in play, with the chimes, and 20 pieces for fountain and beams with `-bench`; `docs/ui.md`, "Loot on the ground").
  `-menu loading` (or `loading-join`, `loading-stopped`) draws the loading screen (#545).
  `-menu settings -window 1024x600` (or `-window 1920x1080 -ui-size extra_large`)
  draws the Settings pane in another window and UI size, and `-menu sound`, `-menu reading` and `-menu pip` its other pages.
  `-fight -joke riddle_stick` (or `riddle_stick:answer`) has Pip tell that joke; without `-screenshot`, it is the first he tells (`docs/pip.md`).
  `-menu guide` (with `-demo` to show the HUD)
  draws the Game Guide (`cmd/emberkeep/guide.go`); `-menu ideas`, `-menu blueprints` and `-menu stats` open it at those pages.
  `-menu quests`, `story` and `greathall` draw the quest book, and `-quest-screen NAME` the other quest screens ([Quests](docs/ui.md#quests)).
  `-menu character`, `-menu weapons`, `-menu inventory` and `-menu talents` draw the Character, Weapons, Inventory and Talents & Abilities
  menus (`cmd/emberkeep/rpg.go`) with a sample keeper and kit. `-fight -menu levelup` (add `-third` to see the
  burst) draws a level-up from a dungeon clear: the +XP rising, the banner and the gold burst (`cmd/emberkeep/grind.go`).
  `-menu paperdoll` (and `paperdoll-pack`, `-hands`, `-empty`, `-busy`) and `-menu lootcraft` (and `lootcraft-weapon`, `-salvage`, `-sure`) draw the
  keeper's ten slots, making and salvage over made-up loot (`cmd/emberkeep/lootpane.go`, #604). P and I open them in play over the real kit (`keeperloot.go`): `-menu character`, `keeper-stats`, `inventory` and `salvage`.
  `-menu map` (and `map-world`, `map-local`, `map-tip`, `map-card`, `map-waypoint`, `map-waystone`, `map-spot`, `map-friends`, `map-no-quests` and more, see README.md) draws the Map (`cmd/emberkeep/worldmap.go`);
  `-scene crystal_troll -menu panel-keeper` (and more, see docs/ui.md) draws the playtest panel (`cmd/emberkeep/playpanel.go`);
  `-menu map-zones -map-zones cmd/emberkeep/testdata/mapzones` draws it with made-up zones, in place of the game's own.
  `-bog cmd/emberkeep/testdata/bog` makes the land with the Bubbling Bog on made-up hexagons instead of the game's own, for a picture or `-bench` (docs/bog.md).
  `-meadow cmd/emberkeep/testdata/meadow` makes the land with the Mossy Meadowlands and a dressed home; add `-bog` with the same folder for the bog beside them (docs/meadow.md).
  `-crags cmd/emberkeep/testdata/crags` makes the land with the Goblin Crags; add `-meadow` with the same folder for the meadow beside them (docs/crags.md).
  `-amberwood cmd/emberkeep/testdata/amberwood`, with `-bog` and the same folder, makes the land with the Whispering Amberwood (docs/amberwood.md).
  `-mountain cmd/emberkeep/testdata/mountain` makes the land with Dragon's Mountain Keep (docs/mountain.md).
  The land of a picture is a new world's, in the Home layout with all five zones (docs/world_hex_map.md); add `-players 4` for four plots, and `-old-land` for
  the land of a world from before, with the giant Keep: every place in the Keep or on ring 4 above needs it. `-home-stage 4` shows the Home Keep whole (docs/home-keep.md).
  Add `-workshop` to start in the player's workshop (with `-demo` to save two demo blueprints, a tower and a tower with a wall, and show the Game Guide at the workshop with their pictures; add `-menu toolbar` for no menu, to see the workshop's toolbar, `-menu box` for it with a box chosen and the top layers hidden, `-menu ghost` for the ghost of the tower-and-wall blueprint being placed, `-menu myblocks` to paint four own blocks, build with them and show the bar's first My Blocks page, `-menu myblockspage` for the Guide's My Blocks page with them, `-menu librarytab0` to `librarytab10` for the Build Library's tabs in their order (`librarytabempty`: Favorites with nothing in it), or `-menu painter` for the block painter open on one).
  Add `-grounds -spar-screen end3` (or `ready`, `teach`, `wave1`, `up`,
  `friend` and others, see "Sparring" in `docs/ui.md`) for a Sparring
  screen, driven by the server's events.
- `go run ./cmd/keeptool plan -out keep.png`: check the Keep's plan (`data/keep/keep.json`,
  or `-file FILE`) with the game's reader and draw it from above and from the south. See "The Keep's plan" in
  `docs/tooling.md`.
- To check a character or a movement without the world, use the playground:
  `go run ./cmd/playground -motion run -out /tmp/run.png` saves a sheet of the
  movement moment by moment, and with no `-motion` a sheet of the character
  from five sides. `-motion slash` (or chop, thrust, block, cast) shows an
  action with its hit moment and reach. `-item NAME` shows a weapon alone and
  `-hold NAME` puts it in the hand. `-wear bog_hide,bog_walker_boots`
  dresses it in loot (add `-item "Armour stand"` for the stand in it). `-focus head` gives a close-up. `-model Cinderhound` (or `Sproutling`) shows a creature
  (movements: stand, walk, run, turn, attack); `-motion attack -at 0,800,1200`
  shows its sparring attack at those ms, and `-telegraph` adds
  the enemy ground telegraph, and `-telegraphs FILE` saves a sheet of every
  designed telegraph from above. `-vfx slam` (or swing, dodge, lunge,
  sproutling-land, defeat) shows an effect by the design's name, with `-material`,
  `-cam first|third|top|low|side`, `-seed`, `-quality`, and `-frames-out`
  with `-slow 4` for a slowed clip. `-motion slash -base walk` lays an
  attack over a movement, and `-then chop -blend 120` plays a second clip
  to show the crossfade (`data/blending/blending.json`). `-motion "turn in place"
  -feet` marks the planted feet and how far each slides. With no `-out` it opens a
  window; `-snap /tmp/window.png` saves a picture of that window and exits.
  See `docs/playground.md`. `go run ./cmd/playground -validate DIR` checks
  every data file in a folder with the game's readers; `docs/tooling.md`
  lists the data formats and what a tool may import.

## How we work

Fast rounds and short playtests come before long automatic testing.

- **While building,** run only the tests of what you change, by name, two minutes at most.
- **Before a merge,** `make quick` passes. A look, a feel or a fight is also played: give the tester a playtest scene and
  two or three questions. Playtest scenes are the main test of the game.
- **A review by another model** is for risky changes only: saved worlds, playing together, and updates.
- **Per release,** run `make gate` and `make release-check` once, then tag. Release small and often.
- **Hold a release only for** a lost world or lost progress, a game that does not start, join or update, or a quest that
  cannot be finished. Everything else is fixed in the next one.
- **Stop any run that passes 10 minutes** (`make gate` aside) and look at why.
- **Say what was not run** and what nobody has played, in the pull request and the release.
- **Ask the owner first** before a change takes away or changes something people have in their saved worlds.

## Rules

- Packages under `internal/` must not import the graphics library
  (`raylib-go`). Only `cmd/` may.
- World positions are in blocks. One block is 0.5 m (`world.BlocksPerMetre`).
- Player movement lives in `internal/physics` and advances only in fixed
  ticks. Keep it free of frame time and of anything random, so the server can
  run the same code and get the same result.
- Add new block types and atlas tiles at the end of their lists, so stored IDs
  stay stable.
- Saved worlds carry forward (#441): every save form from 18 on must load in
  every later version. (Forms 1 to 17 are refused, with a plain message, and
  their files left as they are: the owner's one hard cut, 23 December 2026,
  #459.) A change of the save form adds, in the same pull
  request, an upgrade step (`upgrades` in `internal/server/save.go`) and a
  saved world of the new form in `internal/server/testdata/saves` (written by
  `TestWriteSaveFixture`, `-tags fixturegen`); never drop a form or raise
  `oldestForm`. A world generation change may rebuild only the Heart (the
  Keep's restamp), never players' land. See "Saved worlds carry forward" in
  `docs/architecture.md`.
- A change in behaviour updates `docs/` and the README in the same pull request.
- Any work on a screen, in the game or the launcher, follows `docs/ui.md`:
  its tokens, its interaction rules and its work packages. Where a
  reference picture there and `docs/design.md` differ, the game design wins.
- Spoken lines are made only with `tools/speech/speech.py`, by the rules in
  `docs/speech.md`: always copy the character's kept voice, never a real person's.
  Run `python3 tools/speech/speech.py check` after changing a line.
- The base branch is `main`.
- Emberkeep is an original game. Do not use names, characters, art, or text
  from other games.
