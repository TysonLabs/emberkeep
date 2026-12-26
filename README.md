# Emberkeep

A co-op voxel dungeon RPG, written in Go.

A dragon stole the fire that kept the valley warm. You and your friends are the
last keepers of a ruined keep by the lake. Run dungeons to bring back embers
and rare materials, rebuild the keep, survive each longer winter, and one day
cross the ice to take the Heartfire back.

## Status

The newest release is 2.9.0. It opens the worlds of 2.6.0 to 2.8.1. Only a world
made in 2.8.0 or later has the new land with its five zones. A world made in 1.0.0 does not open in it. One to four players on a family's own server can:

- **Build** on their own land with half-metre blocks, down to pieces of 3 cm.
- **Fight** with 16 weapons, each with its own skills and Twists, and mix their
  skills with a friend's. A lantern calls the Old Keeper to help.
- **Play quests:** 25 are in the game, from the first weapon, through a whole
  castle of sleepy giants, to the end of the story.
- **Run dungeons:** three Spring dungeons and the Nature Elemental's garden.
- **Climb the Keep** in the middle of the world, with its wards, caverns, hidden
  rooms and daily bounties.

Seasons and the dragon are still to come. See the
[roadmap](docs/roadmap.md) for what comes next, and
[A playtest for a family](docs/playtest-family.md) for what to try first.

![A brick wall with a plank top and two windows, built on the player's own land, with the build bar below](docs/images/milestone-3b.png)

![Standing at the hearth on the dirt road, looking towards the heart](docs/images/milestone-3a.png)

![Third person: the character on the road, seen from behind](docs/images/third-person.png)

## Run it

You need Go 1.26 or later and a C compiler, because the graphics library is
built from C source.

- **macOS:** install the Xcode command line tools (`xcode-select --install`).
- **Linux:** install a C compiler and the X11 and OpenGL development packages
  that [raylib-go](https://github.com/gen2brain/raylib-go#requirements) lists.
- **Windows:** install a MinGW-w64 C compiler.

```sh
make run          # build and start the client
make quick        # before a merge: format check, vet, build, and the tests of what changed
make gate         # once per release: format check, spoken lines, vet, all tests, and build
make release-check  # before a release, on main: every program builds for the Mac, Windows and Linux
```

The first build compiles the graphics library and takes about a minute.
The game needs a graphics card with OpenGL 3.3 or later.

You start on foot beside the hearth at the middle of your own hexagon of
land, on the dirt road, looking along it towards the heart. The land fills
in around you over the first second or two.

The land is the Heart in the middle, your 1.25 acre hexagon next to it,
and the hexagons that touch either. Dirt roads join the middles of the heart
and your hexagon, and cross ponds on plank bridges.

| Flag | Effect |
|---|---|
| `-seed N` | Generate the world from seed `N` (default 1) |
| `-x N`, `-z N` | Start at this place on the heart or a player's land, in blocks from the west and north edges of the world (default beside your hearth). The world is 1792 blocks each way, with the Heart's middle at 896, 896, where the Keep stands (#383) |
| `-pitch N` | Tilt the start view up by this many degrees (down below 0), for example `-pitch 28` to take in the top of the Keep. 0, the default, looks along the road |
| `-third` | Start in the third-person view, whatever the Camera view setting says. It does not change the setting |
| `-model N` | Start as character `N`, from 1. The first three are the built-in gear sets |
| `-models FOLDER` | Read characters made in a voxel editor from this folder (default `models`) |
| `-export-models FOLDER` | Write the built-in characters as `.vox` files for a voxel editor, and exit |
| `-look plain` | Start in the plain look: every face lit the same, and no ground cover. The default is `lit` |
| `-chips` | With `-demo`: also knock pieces out of the wall and the ground |
| `-demo-wall house` | With `-demo`: build the wall as a timber frame with plaster and a course of roof tile, whole, to check their fine detail |
| `-detail off`, `low`, `medium`, `high` or `ultra` | How finely the world is drawn in this run, whatever Settings says: for a picture or with `-bench`. `off` gives the picture from before fine detail |
| `-brush N`, `-point X,Y` | With `-demo`: the brush size in blocks (1/8, 1/4, 1/2, 1, 2, 3, 4, 6 or 8) and the point of the screen (from -1 to 1 each; `0,0` is the middle) the build preview shows |
| `-pointer X,Y` | With `-screenshot -third`: the mouse is free, as while Left Alt is held, with the pointer at that pixel, to show a hovered slot of a bar |
| `-plot` | Show the border of your land from the start |
| `-grounds` | Go to the training grounds as soon as the land is drawn |
| `-dungeon ID` | Start a run of a Spring dungeon as soon as the land is drawn: `root_cellar`, `glasshouse`, `old_tree_hollow` or `elementals_garden` (the game's own server opens it for the picture) |
| `-arena` | With `-dungeon ID`: the run starts in the dungeon's last room, the guardian's or the Nature Elemental's, its doors open |
| `-ward-wait SECONDS` | With `-screenshot`: wait until the keeper stands in a ward of the Keep, then this many seconds more, so its creatures come out and fight (#443). Start on a ward's ground with `-x` and `-z`, for example `-x 736 -z 861` in the Garden Ward of seed 1; a start on a roof or a wall top is in no ward, and the picture gives up with an error after 20 s |
| `-dungeon-screen NAME` | With `-screenshot -dungeon ID`: show a screen of the run as the server's events would: `start`, `locked`, `lock`, `open`, `chest`, `challenge`, `clear` or `down`; for parties (#326) `party` (friends' names and health), `hangon` (down, a friend helping), `windwait` (down alone, a second wind coming), `wind` ("Second wind!" and the hearth embers), `revive` (a friend down, the revive ring), `up` ("Up you get!"), `fell` ("Try again?"; the garden's with `-dungeon elementals_garden`), `home` ("Keep going?") or `back`; `fight` waits for the first room's enemies. With `-arena`: `boss` (the Nature Elemental's bar and banner), `sweep`, `slam`, `thorns`, `weak` (its gold glow, and a blow's gold `×2!`), `mend` (its pink mending), `petals`, `calmed`, `ember` (the clear screen with the Spring Ember), and for the guardians `lob` (the Drowned Gardener's seeds, `-dungeon root_cellar`), `ring` (the Bloomwarden's, `glasshouse`) or `rootsweep` (the Old Rootmother's, `old_tree_hollow`) |
| `-workshop` | Go to your workshop as soon as the land is drawn. With `-screenshot -demo`, it builds a small tower and a wall, saves them as blueprints 1 and 2, and the picture shows the Game Guide at the workshop, with its blueprint slots |
| `-menu hub`, `ask`, `codex`, `entry`, `locked`, `search`, `stats`, `character`, `keeper-stats`, `weapons`, `weapons-bare`, `weapons-locked`, `charm-` and a keepsake's id, `perk-warm_spark`, `waypoint`, `waystone`, `rack` (a first weapon), `heroic`, `echo-` and an Echo's id, `echo-wheel`, `echo-leaves`, `inventory`, `inventory-keepsakes`, `salvage`, `talents`, `map` (and `map-world`, `map-local`, `map-tip`, `map-card`, `map-waypoint`, `map-waystone`, `map-spot`, `map-friends`, `map-zones`, `map-no-quests`, `map-no-family`, `map-no-secrets`, `map-no-danger`), `achievements`, `challenges`, `settings`, `sound`, `pip`, `playtest`, `mark`, `mark-many`, `marksign`, `marksign-later`, `guide`, `hearth`, `forge`, `gild`, `upgradehearth`, `emberhearth`, `hearthask`, `season`, `hearthdone`, `hearthlit`, `loot`, `dungeons`, `dungeons-open`, `party`, `party-family`, `party-invited`, `party-lesson`, `party-hud`, `pings`, `ping-wheel`, `leave-dungeon`, `challenges-done`, `board`, `chestopen`, `keepdrop`, `secretfound`, `quests`, `story`, `greathall` or `panel-` and a page of the [playtest panel](docs/ui.md#playtest-panel) (with `-scene`) | With `-screenshot`: the picture shows the game menu, its Save and Exit question, a Codex screen, Achievements, Challenges or Statistics (opened from the Game Guide), the Character, Weapons, Inventory or Talents & Abilities menu with a sample keeper and kit (`weapons-bare`: bare hands; `weapons-locked`: a weapon not found yet), a friend with a keepsake at work (`charm-lullaby`), friends at an Echo ([Echoes](docs/echoes.md)), Settings (`sound`: its Sound page; `pip`: its Pip page), the Game Guide, a tab of the Hearth (`emberhearth`: Upgrade Hearth with the Spring Ember; `hearthask`: its question; `season`: Season 1 complete; `hearthdone`: the tab after), the keeper's lit hearth on the land (`hearthlit`), the loot toasts (add `-demo` to show the HUD), the Guide's Dungeons page (`dungeons-open`: each dungeon cleared), Your Party (`party`: three keepers and a friend invited; `party-family`: two melee weapons refused; `party-invited`: a friend's party asking to join; `party-lesson`: no weapon yet, and the lesson for one), the question to leave a dungeon (with `-dungeon`), Challenges with one done, the Keep's quest board with a bounty done and one on its way (`board`), the Keep chest beside the start opened by the server (`chestopen`; start beside one with `-x` and `-z`, for example `-x 735.5 -z 861.5 -face 737.5,863.5` in seed 1's Garden Ward), a ward creature's drop and a bounty done (`keepdrop`; add `-demo`), or the toast of a hidden room just found (`secretfound`; add `-demo -fight`) |
| `-menu paperdoll`, `paperdoll-pack`, `paperdoll-hands`, `paperdoll-empty`, `paperdoll-busy`, `lootcraft`, `lootcraft-weapon`, `lootcraft-salvage` or `lootcraft-sure` | With `-screenshot`: the keeper's ten slots (as they are, a piece of the pack chosen, a weapon for both hands, nothing worn, in a fight), or making and salvage (a piece, a weapon, salvage, its question), over made-up loot (#604). `character`, `inventory` and `salvage` show the same menu over a sample kit |
| `-bog DIR` | With `-screenshot` or `-bench`: the land has the Bubbling Bog, in place of the game's own, on the hexagons `world/zones.json` in this folder gives it, for example `cmd/emberkeep/testdata/bog` ([The Bubbling Bog](docs/bog.md)). Never in play or in a saved world |
| `-meadow DIR` | With `-screenshot` or `-bench`: the land has the Mossy Meadowlands on the hexagons `world/zones.json` in this folder gives them, for example `cmd/emberkeep/testdata/meadow`, and the players' hexagons have the paths, fences and hedges proposed for them ([The Mossy Meadowlands](docs/meadow.md)). Never in play or in a saved world |
| `-crags DIR` | With `-screenshot` or `-bench`: the land has the Goblin Crags on the hexagons `world/zones.json` in this folder gives them, for example `cmd/emberkeep/testdata/crags` ([The Goblin Crags](docs/crags.md)). Never in play or in a saved world |
| `-amberwood DIR` | With `-screenshot` or `-bench`: the land has the Whispering Amberwood on the hexagons `world/zones.json` in this folder gives it, for example `cmd/emberkeep/testdata/amberwood` with `-bog` and the same folder, as the game's bog lies there ([The Whispering Amberwood](docs/amberwood.md)). Never in play or in a saved world |
| `-mountain DIR` | With `-screenshot` or `-bench`: the land has Dragon's Mountain Keep on the hexagon `world/zones.json` in this folder gives it, for example `cmd/emberkeep/testdata/mountain` ([Dragon's Mountain Keep](docs/mountain.md)). Never in play or in a saved world |
| `-old-land` | With no `-join`: the land of a world from before the Home layout of #549, with the giant Keep in the middle. Without it, the land is that of a new world ([The world hex map](docs/world_hex_map.md#the-home-layout-in-the-code)) |
| `-home-stage 4` | With `-screenshot` or `-bench`: the stage of the Home Keep, 0 (the ruin) to 4 (whole) ([The Home Keep](docs/home-keep.md)) |
| `-map-zones DIR` | With `-screenshot`: the Map shows the zones of this data folder in place of the game's, for example `cmd/emberkeep/testdata/mapzones` with `-menu map-zones` |
| `-quest-screen NAME` | With `-screenshot`: show a quest screen with quests made for pictures (#464): `objective`, `count`, `tick`, `talk`, `more`, `answers`, `bubble`, `hint`, `mark`, `edge`, `trail`, `prop`, `done`, `weapon`, `hall` (start in the Great Hall: `-x 896 -z 878 -y 376 -face 896,840`), `wakes` (Pip's hello to a new keeper), `lessons` (the four pictures), `any_order` (three steps at once), `lasting` (all that quests give for good: by the hearth, in the yard, and more at night) or `told` (the ring of light over the Keep) |
| `-window WxH` | With `-screenshot`: the window the picture is taken in, from 1024x600 to 3840x2160 (default 1280x720) |
| `-joke any` or a joke's id | Pip tells this joke first, about 2 seconds after it is calm. With `-screenshot -fight` it is in the picture, and `-joke riddle_stick:answer` shows its answer ([Pip's jokes](docs/pip.md)) |
| `-ui-size small`, `auto`, `large` or `extra_large` | With `-screenshot`: the UI size the picture is drawn at, as in Settings |
| `-weapon ID` | With `-fight`: hold another weapon, by its file in `data/weapons`: `bow`, `storm_rod`, `war_drum` and so on. With `-aim 1` the picture shows its skill's aimed circle |
| `-skill-fx NAME` | With `-screenshot -fight`: show a starter weapon's attack or effect just before the picture, with that weapon in hand (#341): `draw` (half drawn), `full-draw`, `arrow` (in flight), `volley`, `rain` (Rain of Arrows), `bolt` (a Lantern Bolt in flight), `bolt-hit` (its pop), `cast` (Burning Ground's cast bar half full), `flames` (Burning Ground), `wave` (an Hearth-Mend in flight), `ring` (Ring of Embers), `swing` (the censer's swing at its hit), `bless` (its blessing), or a weapon skill of levels 2 to 8 by its id with dashes, a moment after its hit, with the weapon at level 10 (#415): `raise-shield`, `shield-bang`, `spin-slash`, `shield-charge`, `leap-back`, `triple-shot`, `piercing-arrow`, `snare-arrow`, `arcane-nova`, `fire-ring`, `flame-line`, `fireball`, `meteor`, `meteor-cast` (its cast half way), `warm-glow`, `ember-shield`, `drowsy-smoke`, `rekindle`. Of the Herb Satchel (#468): `tea-time`, `quick-sip`, `stinky-cloud`, `vine-hug`, `big-bloom`, `seeds`, `tea-cups`, `teapot-walks`, `sip-steam`, `hedge`, `whole-garden`. The effects come from `data/effects/abilities.json`; the playground's `-vfx` and `-vfx-sheet` show each on its own (docs/playground.md) |
| `-slam` | With `-screenshot -fight`: use the shield slam just before the picture, so its debris, dust and ground flash show |
| `-sparring` | With `-screenshot -fight`: show the Sparring HUD with sample values (wave 2 of 3, 3 clean dodges) and no mode pill |
| `-spar-screen NAME` | With `-screenshot -grounds`: show a Sparring screen as the server's events would: `ready`, `ready-later`, `teach`, `wave1` to `wave4`, `clear`, `won`, `dodge`, `hurt`, `up`, `friend`, `end1`, `end2`, `end3`, or a friendly duel: `duel-page`, `duel-asked`, `duel-count`, `duel-fight`, `duel-out` or `duel-over`. `-spar-at SECONDS` takes the picture that long after the event |
| `-hits` | With `-screenshot -grounds`: land blows on the dummy just before the picture, to check how a hit looks |
| `-players N` | In a world of your own: place `N` players' hexagons, from 1 to 18 (default 1) |
| `-join ADDRESS` | Play on a server: its address, as `192.168.1.20` or `name:port`. Without it you play in a world of your own |
| `-name NAME` | With `-join`: the name other players see. 1 to 24 letters, digits, spaces, `-` or `_` |
| `-password WORD` | With `-join`: the server's password, if it has one. The environment variable `EMBERKEEP_PASSWORD` does the same |
| `-key FILE` | With `-join`: the file that holds your player's key. Default: `player.key` in the `Emberkeep` folder. It is made if it is not there |
| `-bench N` | Fly a fixed path for `N` seconds once the world has loaded, print how long frames took, and exit. For comparing one build with another |
| `-bench-skills` | With `-bench`: stay with the player instead of flying, and fire every weapon skill's effect round them, many at once, every 0.5 s (#415). Use it with `-fight -third` to measure frames in a busy fight |
| `-bench-parts` | With `-bench`: also print the processor's time a frame in each part of the drawing of a fight |
| `-bench-skip A,B` | With `-bench`: leave these parts out, by the names `-bench-parts` prints. The difference is what they cost in all, the graphics card with it |
| `-bench-cpu FILE` | With `-bench`: write a processor profile of the measured frames, for `go tool pprof` |
| `-bench-herd A,B,C` | With `-bench` or `-screenshot`: 100 creatures of the kinds given and the last one as a boss, all moving, before a still camera (#627). Built-in names, or folders such as `cmd/emberkeep/testdata/herd/mob_20` ([How many bones to use](docs/models.md#how-many-bones-to-use)) |
| `-casters N` | With `-bench` or `-screenshot`, and `-fight`: N players (1 to 4) cast skills round the player at once, over two enemy telegraphs (#479) |
| `-effects NAME` | With `-bench` or `-screenshot`: how much the effects throw up: `high`, `low` or `off` |
| `-calm` | With `-bench` or `-screenshot`: play with Reduced motion on |
| `-cast-level N` | With `-bench` or `-screenshot`: show the player's own effects as with a weapon of level N, 1 to 10 (#479) |
| `-stand-demo NAME` | Show armour stands with gear on before the start, in this game's own copy only (#604): `row` (one for each tier), `hall` (20, for `-bench`) or `screen` (the screen that dresses one, for `-screenshot`). Not with `-join` |
| `-loot-demo NAME` | Show loot on the ground before the start, in this game's own copy only (#604): `fountain`, `beams` (one piece of each rarity) or `card`. In play the fountain comes again every 6 s, with its chimes. With `-screenshot`, `fountain,SECONDS` is that long after the pop. With `-bench`, fountain and beams show 20 pieces. Not with `-join` |
| `-log FILE` | Keep the log of this run in `FILE`, or `none` for no log. Default: `logs/game.log` in the Emberkeep folder. See [Logs](docs/logs.md) |
| `-screenshot FILE` | Draw the start view, save it to `FILE` as a PNG, and exit. Unless `-pose` is given, the body first stands 0.5 s on the ground, so it shows its stance as in play: in fighting mode, the first-person hold of the weapon in hand |
| `-demo` | With `-screenshot`: build a small wall in front of the start first |

### First-person controls

| Key | What it does |
|---|---|
| W A S D | Walk |
| Space | Jump. In water, swim up. When someone talks to you, and at the end of a quest: go on (Enter does it too) |
| Left Shift | Dodge roll |
| Left Ctrl | Sprint |
| V | Switch between first person and third person. The view is kept as the Camera view setting, so the next game starts in it |
| F | Use what is near: talk, open a chest, pull a lever, take, open the Hearth beside your hearth, enter a dungeon arch. The hint above the action bar names it (**F Open chest**). Hold it where the hint says "(hold)". With nothing near, F does nothing. F also closes the page it opened |
| Mouse | Look |
| Left mouse button | Break blocks, at once on the press. Hold to keep breaking, 5 times a second. In fighting mode: swing on the press, or use the skill that is aimed |
| Right mouse button | Place blocks, at once on the press. Hold to keep placing, 5 times a second. In fighting mode: cancel the skill that is aimed |
| Hold C | Chip: while C is held, the left mouse button knocks pieces off instead of breaking whole blocks |
| Middle mouse button | Pick the block you aim at: a building block, one of your own blocks or a small thing. Of a block of several materials it takes the one you point at. If it is on your bar, its slot is chosen; if not, it goes in the chosen slot |
| 1 to 8, or the mouse wheel | Pick a slot of the build bar: a block, one of My Blocks, a blueprint or a small thing. In fighting mode, 1 to 4 aim the skills on the fighting bar (the shield slam is on 1 at first); hold the key and let go to use it. A skill that needs no aim (Spin Slash, Fire Ring, Warm Glow, Raise Shield, Shield Bang, Leap Back) goes at once |
| Click a slot of the build bar | Hold Left Alt and click: pick that slot, or open the Build Library with its Library cell (in build mode) |
| R, T | Make the brush bigger (R) or smaller (T): 1/8, 1/4, 1/2, 1, 2, 3, 4, 6 or 8 blocks |
| X | Open or close the Build Library, to choose what is on your build bar. The **Library** button at the right end of the bar does the same |
| G, J | With a blueprint or a small thing in hand: turn it a quarter turn (G), or flip it like a mirror (J). R turns a small thing too |
| Arrow keys, Page Up, Page Down | With a blueprint in hand: move it one block. With a small thing in hand: move it 3 cm |
| Hold N | Paint: while N is held, the right mouse button changes what you point at to the block in your hand. The shape stays |
| Ctrl+Z, Ctrl+Y | Undo your last building step, and do it again, on your land and in your workshop |
| B | Change between build mode and fighting mode |
| Tab | Open or close the Game Guide: where to go and what to do, Statistics, the Codex (the book of what you have found), Achievements and Challenges. In Character and Inventory, Tab moves focus and Enter chooses. The Guide stays closed during a Sparring run |
| P | Open or close **Character**: your Keeper Level, your stats, the gear you wear, the weapon in your hand and its Twists |
| U | Open or close **Weapons**: every weapon you have found, its level, its basic attack and what is on keys 1 to 4 with your Twists, its mastery, and the shapes of those that quests will give you; **Equip Weapon** changes the weapon in your hand |
| O | Use the charm you wear, if it is one that does something: a ghost, a hum, a whistle |
| Y | Open the wheel of **Echoes**: funny copies of the creatures' moves. Dodge a creature's move three times and win to learn its Echo. When a friend near you does one, Y joins in |
| , (the comma key) | In a party: open the wheel of signs for your friends. 1 is **Follow me!**, 2 is **Look here!** (what you look at), 3 is **Need heal!** |
| Backspace | In a party, with all your friends on the land far away: warp to them. A box under their names says so |
| . (the dot key) | Turn the gold trail to the quest you track off, and on again. It is kept on this computer |
| I | Open or close **Inventory**: the gear you found, with **Wear** on each piece, your crafting materials, and Visit Hearth |
| K | Open or close **Talents & Abilities**: your Weapon Levels, skills, Twists and masteries; **Put on bar** chooses which four skills are on the fighting bar. P, U, I, K and M change from one to another; Esc closes them. The buttons at the bottom right open them too, and the Guide |
| M | Open or close the **Map**: the whole land from above, with everything built on it, you, your friends, quests, secrets and danger. Drag to move, roll the wheel or press + and - to look closer, point at a mark for its name. Right-click the land or a mark to put your own waypoint there, and the trail leads to it in blue; right-click it again to clear it. Click a lit Waystone, then **Fast Travel**, to go there at once; click a friend in your party, then **Warp**, to go to them. Only on the land |
| Hold Left Alt | Free the mouse. Let go to capture it again |
| F3 | Show or hide the debug text: the keys, the frame rate, the gear set and whose land you are on. Hidden at the start |
| F4, F7, F8 | In a playtest world (`-scene`) only: open or close the [playtest panel](docs/ui.md#playtest-panel), and start the scene again a level lower or higher |
| F6 | Put on the next built-in gear set |
| F9 | Mark this moment, when Playtest marks is on in Settings, and always in a playtest scene (`-scene`): it keeps a picture and how things stand, and asks for a note after the fight. Enter saves the note, Esc keeps the mark with no note. It stays on your computer: see [the playtest journal](docs/playtest-journal.md) |
| F11, or Alt+Enter | Full screen, and back. The game starts in full screen, or the way you left it. The window can also be resized and maximised; the HUD grows with it |
| Esc | In fighting mode with a skill aimed: cancel it, with no cooldown spent. Otherwise open the game menu: Resume, Settings (Reduced motion reduces first-person arm motion and turns off screen shake, hit pauses, menu fades and dodge sweeps; Screen shake, on by default, shakes the view a little when big hits land; Camera view is the view you play in, and V changes it too; Effects sets how much dust, debris and sparks hits throw up; UI size makes the menus and the HUD smaller or larger; its Sound page sets how loud everything, effects, voices, music and places are, turns the sound off, and keeps the game quiet while you use another window; its Pip page sets how often Pip tells a joke: Lots, Some or Off; its Playtest page turns on the marks of F9), Leave sparring (in a Sparring run) or Leave the dungeon (in a dungeon), or Save and Exit (it asks first). Esc again goes back. With the Game Guide, Character, Inventory or Talents & Abilities open, Esc closes it first. The window's close button also quits |

By default, the game starts in first person; the Camera view setting changes
the starting view. In third person the camera follows behind your character
and moves closer when a wall or a tree is in the way. A
reticule marks the middle of the screen. In first person that is where you
aim.

### Third-person controls

Third person aims as first person does, in build mode and in fighting
mode: the mouse is captured, a reticule marks the middle of the screen,
and that is where you aim. Moving the mouse turns your character and the
camera together. In build mode the left button breaks and the right
button places, at once on the press, and holding a button repeats 5 times
a second. In fighting mode the left button swings at once on the press,
toward the reticule, and every skill is aimed the way the camera looks. A
and D run to the side. Hold Left Alt to free the mouse, for example to
click a slot of the build bar or the fighting bar; with the mouse free,
nothing in the world is aimed at. Let go of Alt to capture it again.

| Input | Action |
|---|---|
| Mouse | Turn your character and the camera together |
| W S | Walk forward and back |
| A D | Run to the side. With the mouse free: turn |
| Q E | Run to the side |
| Left Shift | Dodge roll |
| Hold G | When the party's lantern is full: call the Old Keeper |
| Left mouse button | Build mode: break the blocks at the reticule; hold to keep breaking. Fighting mode: swing at once on the press, toward the reticule, or use the skill that is aimed |
| Right mouse button | Build mode: place blocks against the blocks at the reticule; hold to keep placing. Fighting mode: cancel the skill that is aimed |
| 1 to 8, or the mouse wheel | Pick a slot of the build bar. In fighting mode, 1 to 4 aim the skills on the fighting bar (the shield slam is on 1 at first); hold the key and let go to use it. A skill that needs no aim (Spin Slash, Fire Ring, Warm Glow, Raise Shield, Shield Bang, Leap Back) goes at once |
| Click a slot of the build bar | With the mouse free (hold Left Alt): pick that slot. The click breaks and places nothing |
| Click a skill on the fighting bar | With the mouse free (hold Left Alt): aim that skill, as its number key does. The click does not swing |
| R, T | Make the brush bigger (R) or smaller (T) |
| X | Open or close the Build Library |
| G, J | With a blueprint or a small thing in hand: turn it (G) or flip it (J) |
| Hold N | Paint with the right mouse button: change a block and keep its shape |
| Ctrl+Z, Ctrl+Y | Undo your last building step, and do it again |
| Hold C | Chip instead of breaking whole blocks |
| Hold Left Alt | Free the mouse. Let go to capture it again |
| B | Change between build mode and fighting mode. Going into either mode captures the mouse |
| F | Use what is near, as on foot in first person |
| Tab | Open or close the Game Guide |
| Space, Left Ctrl, V, Esc | As on foot in first person |

Standing still in fighting mode, a small turn of the mouse turns only your
character's chest and head toward the reticule. Past 45° the hips turn
round after it.

Movement is quick, in the style of an action game. In third
person your character turns to the way you move and runs there at full
speed: S turns it round and runs towards the camera, and it never steps
backwards. It walks, jogs and sprints with a human stride, swings its arms, jumps, lands with
a crouch, and swims, and its head follows where you look.

Left Shift is a dodge roll: a fast tumble the way you are moving, or the way
your character looks when you stand still. You cannot steer or jump during
it, and the next roll is ready 1.3 s after the last one started. In the
middle of a roll no creature's attack touches you, so you can roll through
one. The start and the end of the roll are open.

In first person, backwards is slower than forwards and you can only sprint
forwards.

### The character and its gear

Your character has a human shape in a heroic style: long legs, broad
shoulders and a sculpted face. It is just under 1.5 m tall and is built
from small voxels of about 1.5 cm, the size of one pixel of a block's
texture. The sun and the shade of the land fall
on it as they do on the world, and it casts a shadow of its own shape. Armour and weapons are separate sculpted pieces,
because finding better-looking gear is a large part of the game.

The armour you wear ([Fighting](#fighting), Gear) does not show on your
character yet; the weapon in your hand does. Press M in third person to see the same character in three sets of gear:
a starter tunic and hat, mid-game iron, and end-game ember-forged plate.

![One voxel character in a starter tunic and hat, iron plate, and ember-forged plate](docs/images/voxel-gear.png)

You can also make a character yourself in a voxel editor such as
MagicaVoxel. The game writes its own characters out as a starting point, and
reads yours from a `models` folder. See
[Making a character](docs/models.md).

To look at a character without loading the world, use the playground. Its
window shows a character moving, and shows your own character again each
time you save it in a voxel editor. It also saves sheets of pictures: a
character from every side, a movement one moment at a time, every
character side by side, or a weapon on its own. For effects, `-vfx`,
`-material`, `-cam`, `-seed` and `-slow` make review pictures and clips
with no server.

```sh
make build
./bin/playground                            # the window
./bin/playground -motion run -out run.png   # a sheet
./bin/playground -vfx slam -material stone -at 362,450 -out slam.png
./bin/playground -creature-dir DIR -anim attack -out-gif attack.gif   # a creature that is not built in
```

See [The playground](docs/playground.md).

### The launcher

A small program that gets the newest version of the game, checks that it is
the real one, and starts it: alone (PLAY), on a server it starts on
this computer (HOST A GAME), or on someone else's (JOIN). It also
keeps itself current. Download it from the
[newest release](https://github.com/TysonLabs/emberkeep/releases/latest). See
[The launcher and releases](docs/launcher.md).

### The land

The world is made of hexagons of land, 1.25 acres each (see
[the game design](docs/design.md)).

- **The Home Hex** is in the middle, with the ruined Home Keep. It belongs to the server: nobody
  builds there. A world made before the Home layout has the heart there instead, with the giant
  Keep: 37 hexagons ([The world hex map](docs/world_hex_map.md#the-home-layout-in-the-code)).
- **Your land** is a hexagon near it. You start at the hearth at its
  middle. You can break, place and chip blocks anywhere on your own land,
  but for three things: the roads, the open air above a road, and your
  hearth.
- **Roads** of dirt join the middles of all placed hexagons, and cross ponds
  on plank bridges.
- **Fogged land** lies round the edge: real land that nobody owns yet, seen
  through fog that thickens with distance. You can look at it and cannot
  walk into it or change it. Beyond it there is nothing.
- **Five zones** lie round them, each with its own creatures: [the Mossy Meadowlands](docs/meadow.md),
  [the Goblin Crags](docs/crags.md), [the Bubbling Bog](docs/bog.md) with its Three-Headed Barf Hound,
  [the Whispering Amberwood](docs/amberwood.md) and [Dragon's Mountain Keep](docs/mountain.md). A trail
  leads to each. Anyone may walk there, and nobody may build. A world made before keeps the land
  it had: start a new world to see them. A pack gives its XP when its last creature falls,
  and is back a minute or so after you walk on. The Barf Hound takes 3 to 5 minutes.

Animals live on the land: rabbits, squirrels and deer, frogs by the
ponds and fish in them, birds on trees, roofs and walls and in flocks
overhead, and butterflies over the grass. Walk and you can come close;
sprint and they run, hop or fly off. At dusk and in the early morning look
for a hedgehog, which rolls into a ball and peeks out again, and a fox,
which sits and looks at you. They are harmless and never in the
way. Start with `-wildlife off` to leave them out, `-wildlife night` to see
the night's animals (fireflies, owls and hedgehogs), or `-screenshot out.png
-wildlife gallery` for a picture of one of each (`gallery:fox` for a fox in
each of its poses), or `-wildlife ducks` for a Duck Family.

Press H to show the border of your own land as a low fence of light, and H
again to hide it. While it shows, a label at the top of the screen says so
and that H hides it. With the debug text on (F3), the top left of the
screen says whose land you stand on.

Start with `-players N` to see the land with `N` players' hexagons: each
has its own land out of the fog, with roads to it, and fogged land beyond.
Up to 18 players' hexagons fit in the ring round the Heart, which is the
middle hexagon and the three rings round it, 37 hexagons. Nobody can change the Heart. You can walk through another player's land and cannot change it.

### Playing together

One computer runs the server, and everyone's game joins it. See
[Hosting a server](docs/server.md).

```sh
./bin/emberkeep-server -dir ~/emberkeep-world        # on the computer that hosts
./bin/emberkeep -join 192.168.1.20 -name Ann         # on each player's computer
```

Each player gets a hexagon of their own, builds on it, and sees the others
and what they build. A player is known to the server by a key that the game
makes the first time it joins, so a player can change their name and keep
their land.

![Another player seen from behind, standing on the road in front of a brick wall they built](docs/images/two-players.png)

![The edge of your land: a fence of light on the border, and fogged land fading into mist beyond](docs/images/fog-border.png)

![A hearth at the middle of a hexagon, with a dirt road leading to it](docs/images/hearth.png)

### Light, ground cover and chipping

The world is made of cubes and stays that way. Three things make it richer.

- **Light.** A sun lights the land. Trees, hills and buildings cast
  shadows, and nooks are darker. Press L for the plain look, where every
  face is lit the same, to compare or to spare a slow machine. A change
  takes a few seconds while the land is drawn again.
- **Ground cover.** Grass tufts, flowers, bushes and stones stand on the
  ground, sculpted from the same small voxels as the character. You walk
  through them.
- **Chipping.** Every block is a grid of small cubes, 8 along each side,
  about 6 cm each. Hold C and use the left mouse button: each hit knocks
  a ball-shaped piece out of what you aim at, and further hits dig deeper. A
  block with nothing left is gone. Let go of C to break whole blocks again.

![A chipped wall and chipped ground in sunlight, and a view from a tree top](docs/images/world-chips.png)

You stand on what is left of a chipped block, and can walk into a hole that is
large enough for your body. Chips drop nothing.
The sun moves: a day and a night take 20 minutes.

### Building

- You aim with the middle of the screen, in first and third person.
- A preview shows what the next edit changes. A frame shows the blocks a
  break takes, and a faint ghost in the colour of the chosen block shows the
  blocks a place fills. What would be refused, because it is in someone's
  way, not on your land, or out of reach, shows in orange.
- You can reach blocks up to 6 m from your eyes.
- The brush is a cube. It starts at 2 blocks a side, which is 1 m. Press R
  for a bigger brush and T for a smaller one: 1/8, 1/4, 1/2, 1, 2, 3, 4, 6
  and 8 blocks a side. After 8 comes 1/8 again.
- **The brushes under a block** (1/8, 1/4 and 1/2) build with small cubes:
  an eighth of a block on each side, about 6 cm. The 1/8 brush places and
  breaks one small cube, 1/4 a cube of 2 by 2 by 2 of them, and 1/2 a cube
  of 4 by 4 by 4. Their cubes line up inside a block, so two side by side
  never overlap. Right mouse adds a cube of the chosen block on the face
  you aim at, and left mouse takes away the one you aim at. You can build
  small cubes in the air, or add them to a block that has lost some. One
  block can hold small cubes of up to 16 kinds: put another block on the
  bar and place it beside the first. A block that is filled up with one
  kind becomes a normal block again.
- **Paint**: hold N and right click to change what you point at to the block
  in your hand. The shape stays as it was. It works with every brush.
- **Small Things** are lamps, signs, doors, flowers and friends, made of
  3 cm pieces. Press X, open **Furniture** and click a picture. Point at
  a wall, the floor or a ceiling: a see-through one shows where it goes.
  Right click to put it there. R or G turns it, J flips it, and the arrow keys,
  Page Up and Page Down move it 3 cm. An orange one cannot go there, and a
  line says why. Left click takes a small thing away, and never breaks the
  blocks behind it. Some stand on others: a lamp on a barrel.
- You stand on small cubes and bump into them, one by one: on chipped
  ground you walk at the height of what is left.
- A place grows out from the face you aim at. A break digs into the face
  from the block you aim at. Across the face the brush is centred on that
  block; for 2 and 4, it leans to the side of the block you aim at.
- Placing fills the empty part of a cube and keeps the blocks already there.
  You cannot place blocks where anyone stands.
- A press breaks or places at once. Holding the button repeats 5 times a
  second.
- The build bar, at the bottom of the screen, has 8 slots. Each can hold a
  block, one of **My Blocks** (your own painted blocks), a **blueprint** or
  a **small thing**, side by side. A new player's bar holds planks, brick, stone, dirt, grass,
  sand, log and leaves. Each slot shows its key and its name, and the
  chosen slot has a gold outline. A blueprint's slot shows a picture of the
  build and a small house in its corner: choosing it places the whole
  build. The line above the slots shows the brush size ("brush 1/8" to
  "brush 8"), or the keys that turn, move and flip a blueprint or a small
  thing, or that you are chipping (C) or painting (N). Blocks are unlimited for now. The server keeps
  your bar, so it is the same next time you play.
- The **Build Library** (press **X**, or click **Library** at the right
  end of the bar) chooses what is on your bar. It has a tab for
  **Favorites**, **Furniture**, **Doors & Windows**, **Building Blocks**,
  the four places **Meadow**, **Crags**, **Bog** and **Amberwood**, the
  **Keep**, **My Blocks** and **Blueprints**. Turn the mouse wheel for
  more of a tab. A click on a picture puts it in your hand at once and
  closes the Library. Click the star in its corner and it is in
  **Favorites**, beside what you placed last. The Keep tab also has whole
  pieces to place, such as a giant throne. To put an item on a slot, drag
  it there, or point at it and press 1 to 8; in My Blocks and Blueprints
  you can also click it and then a slot. **Reset bar** puts the 8 blocks back.
  **+ Paint new block** opens the painter, and **+ Open Workshop** takes
  you to your workshop. X, Esc or a click outside it closes the Library.
- **Put on bar**: after you save a blueprint with the workshop's toolbar,
  a **Put on bar** button shows over the bar for a few seconds (hold Left
  Alt to click it). The Game Guide's blueprint panel and its My Blocks
  page have a **Put on bar** button too. The item goes in an empty slot,
  or else in the chosen slot.
- **Pick a block**: aim at a block and press the middle mouse button.
- **My Blocks** are your own painted blocks, up to 100. Place them as any
  block, also as small cubes, in your workshop, in blueprints and on your
  land. Everyone on the server sees them. Only you can place your own
  blocks. When you forget one, or delete a blueprint, its slot on the bar
  empties.
- Building starts when the whole land has loaded, a second or two after
  the start.

On foot you walk up half-metre steps without jumping. A jump clears a ledge
of 1 m. Hold Space against a bank to climb out of the water.

### Fighting

![A character with a sword and a shield in the training grounds, the straight strip of the shield slam marked in gold on the ground in front, and the fighting bar below](docs/images/fighting-aim.png)

The game has two modes, and one action bar shows at a time. Press B to
change. The game starts in build mode.

- **Build mode** is for your own land. Away from it, B does not go back to
  build mode, and a line on the screen says why.
- **Your first weapon** comes from the rack by the big fire in the courtyard. A
  new keeper has none: Pip, the small spark in your hearth, says hello and sends
  you there, along the gold lights. Press F and pick one. Pip's short lessons
  give you the others: press F by Pip. **I know all this!** there gives you all
  four at once.
- **Fighting mode** puts the weapon you hold in your character's hands.
  There are 16. Pip's lessons give the four starter weapons: the Sword &
  Shield, the Bow, the Fire Staff and the Ember Censer. Quests give the
  other twelve. Press U for Weapons and press **Equip Weapon**
  on one, anywhere outside a fight and outside a dungeon. The
  rest of this list is the Sword & Shield; the others are below it.
- **Left click swings the sword.** This is the basic attack. It reaches
  4.5 blocks in a wide arc in front of you. It has no wait: you can swing
  again as soon as the swing has ended.
- **1 aims the shield slam.** A gold shape on the ground shows what it
  will reach: a straight strip in front of your character, 6 blocks long
  and 3 wide, the way the camera looks. Left click uses it, or hold 1 and
  let go. Right click, Esc, or 1 again, cancels, and costs no wait.
- The fighting bar at the bottom shows three slots: Swing (left mouse),
  Shield Slam (1) and Dodge (Shift), with your health at the bottom left.
  Hold Left Alt and rest the pointer on a slot to read what it does.
- **Shots go to the reticule,** up and down too, and lean a little towards an
  enemy close to it.
- **The Bow:** tap left click for a quick arrow. Hold it to draw a mighty
  one: a gold ring closes, and let go when it is whole. That arrow flies
  through up to three enemies in a row. Right click, Esc or a dodge puts it
  back. You walk more slowly while you draw. 1 aims Volley, three arrows in
  a fan. 2 aims Rain of Arrows until you choose your own keys: a gold
  circle on the ground where the reticule points, up to 16 blocks away.
  Arrows rain from the sky on enemies inside it.
- **The Fire Staff:** left click shoots a quick bolt of golden light that
  keeps burning what it hits for a moment. 1 is Arcane Nova: a ring of light
  that pushes small enemies away from you. 2 aims Burning Ground until you
  choose your own keys: a gold circle that
  burns enemies standing in it. After you pick the spot, you raise your
  staff while a bar fills, and the flames start when it is full. A dodge
  stops the cast and gives the skill back.
- **The Ember Censer:** left click swings the censer and sends a wave of
  warm embers ahead, 12 blocks. It goes through every enemy in its path. 1
  aims Ring of Embers: a sky-blue circle with a plus in the middle. You
  and your friends inside it heal, and +n shows by your health.
- **The Herb Satchel** is not there from the start: the Gardener gives it to
  you at the end of the quest The Very Polite Weeds. Left click tosses three
  seeds, 10 blocks. 1 aims Tea Time: a teapot that mends everyone near it.
- **The others:** the Great Axe, the Spear and the Twin Daggers (melee); the
  Crossbow, the Throwing Axes and the Sling (ranged); the Frost Staff, the
  Storm Rod and the Stone Wand (magic); the Warding Bell and the War Drum
  (support). Weapons (U) shows the shape of each and the quest that gives it.
  Try any of them in the training grounds before you have it.
- **Mixes.** Two skills that meet make something new: an arrow through a
  Burning Ground catches fire. There are 20, to do alone or with a friend.
- **The Old Keeper.** The lantern by your health fills in a dungeon. When it
  is full, hold G: a kind old keeper comes to help.
- **Levels and Twists.** Beating creatures and finishing quests gives XP to you (your Keeper
  Level) and to the weapon in your hand (its Weapon Level), up to level
  10. At weapon levels 3, 5, 7 and 9 you pick one of two Twists: each
  changes what one skill does. At 10 you pick a mastery, which makes one
  skill grand. Levels 2, 4, 6 and 8 each bring a new skill: you have five,
  and four of them go on the bar. Press K for Talents & Abilities: it shows what every level
  gives. Each weapon level makes that weapon hit 6% harder (and heal and
  ward 6% more, for the Ember Censer), and each
  Keeper Level gives 8 more health and 1% more damage with any weapon.
  You can change a Twist for free, as often as you like, beside any
  hearth. A gold dot on its button says a pick
  waits. The strip above your health (or the build bar) shows your
  Keeper Level and the weapon in your hand with its level, and its XP
  bar fills as you gain. "+10 XP" rises from each enemy and chest you
  beat; a level bursts gold light round you. Each dungeon's first clear
  of the day gives 100 XP more.
- **Gear.** You wear gear in ten slots: Helm, Chest, Legs, Boots, Gloves,
  Cape, Amulet, Ring, Main Hand and Off-Hand. Each piece is Common, Uncommon,
  Rare, Epic or Legendary. Only a sword leaves a hand free for a shield. Gear
  from the zones shows on you, and your friends see it.
  You start in a cloth set. The rack and Pip's Lessons give you a common weapon
  of each of the four kinds. A better weapon makes your blows hit harder, armour takes less
  harm, and health adds to your most health. Press P for
  Character to see what you wear and your Power, one number for how
  strong your levels and gear make you. The Nature Elemental gives an
  Epic piece now and then, and always after 10 wins in a row
  without one: Character counts down. Press I for Inventory to see the gear
  you found, which piece is better than yours,
  and wear it with one click. Press P for your ten slots, to take a piece off, make a zone's
  gear and salvage what you do not need. Not while fighting.
- **The Hearth.** Press F beside your hearth (it has a signpost), or
  Visit Hearth in Inventory (I), or Tab for the Game Guide, then Your land,
  then Hearth. Craft a common piece from materials and ember essence, upgrade
  a common piece to Uncommon, forge an Epic piece from 10
  fragments, and gild that Epic piece up to +5.
  Upgrade Hearth places the Spring Ember in your hearth, once: "Your
  hearth burns brighter!", and Season 1 is complete. The Spring dungeons
  give materials and ember essence, and their chests can give pieces.
  The guardian at the end of each dungeon and the Nature Elemental give
  more, fragments too.
- After a shield slam its slot counts down 6 seconds before you can aim it
  again: a dark shade clears round the slot, and the seconds show.
- While a blow is under way, a gold shape shows what it reaches. It is
  bright at the moment the hit lands. Every shape has a dark and a pale
  edge, so it shows on sand and in shade.
- You cannot start a blow while you roll, swim or fly, or in the middle
  of another blow.
- A dodge roll that starts before your blow lands cancels it: it hits
  nothing and digs nothing, and a cancelled shield slam does not count
  down. A roll after the hit changes nothing.
- Jump, and land a melee hit as you fall: it does a quarter more harm, and
  its number is gold.
- While an attack plays (a swing, a shot, a cast or a skill, with any
  weapon) you move at a little under half speed. A dodge roll still rolls
  at full speed, and full speed comes back as soon as the attack ends.
  Aiming a skill does not slow you.

Other players see your sword and shield in fighting mode, and see your
blows. The server works out what a blow lands on. [Balance](docs/balance.md)
says how the 16 weapons compare.

Limits for now: in first person you do not see your own character, only the
shapes on the ground. A game and a server of different versions cannot
play together: update both.

### The Game Guide

Press Tab to open the Game Guide. It lists what there is to do in the
game, and it is the way to the other places. Press Tab or Esc, or click
**Close**, to close it.

- The list at the left has **What should I do?**, **Your land**,
  **Training grounds**, **Sparring**, **Your workshop**, **Blueprints**,
  **My Blocks**, **Creature Workshop** and **Dungeons**. The row for where
  you are says "Here". Click a row to see what it is and what you can do.
- **What should I do?** shows ideas to try, each with a picture: build a
  tower, make tiny furniture, build a house with Mirror, try Sparring.
  Nothing is locked or required.
- The Guide opens at the row for where you are. Your body stays where it
  is while the Guide is open, and the mouse is free.
- A **Go** button takes you to that place, from anywhere: from any spot on
  your land, and straight from the training grounds to your workshop or
  back. The page of the place you are in has **Go home**, which takes you
  back to where you left your land.
- In the training grounds and in your workshop the **Tab Guide** hint shows
  above the action bar. Beside something you can use the hint has the F key
  instead (**F Hearth**); Tab opens the Guide there too.
- **My Blocks** shows your 100 own blocks. Choose one and click **Paint
  it** (or click it again) to open the painter; **Make a copy** paints a
  copy in your first empty slot; **Forget** (it asks first) empties the
  slot. Blocks you placed stay, and turn blank.
- In the painter your block stands on a turntable. Paint right on it with
  the left button. Drag with the right button to turn it, and use the
  wheel to zoom. **Spin left**, **Spin right**, **Flip**, **Front**,
  **Side**, **Top** and **Reset** turn it with one click.
- Tools: **Brush**, **Fill**, **Eyedropper** (takes a colour from the
  block), **Eraser**, **Line** and **Rectangle**. **Mirror** paints the
  right side as you paint the left. **Flat** shows one picture flat and
  large. **Stamps** lay stripes, checks, bricks, dots, stars or hearts in
  the chosen colour. There are 32 colours.
- **Paint all 6 sides** uses one picture for the whole block. **Top**,
  **Sides** and **Bottom** give it three. **Start from** copies a block
  you know. Choose a **Look** (plain, speckled or outlined) and a 16 by 16
  or 32 by 32 **Size** (going back to 16 asks first: some detail goes
  away). Name it and click **Save**. Ctrl+Z undoes and Ctrl+Y redoes;
  Cancel and Esc ask first when there are changes. If a Sparring run or a
  friend's dungeon closes the painter, your painting waits in its slot
  until you close the game.
- **Dungeons** has the three Spring dungeons, each with **Go**. See
  "Dungeons" below.
- The Creature Workshop is not built yet: its row says "Soon".
- The Guide does not open during a Sparring run, and a run that starts
  while it is open closes it.

### Quests

A quest is a small story with a gold mark that shows the way. Talk to who has
the mark over them, and do what the panel at the right of the screen says. Pip's
four lessons come first and give you your weapons. Then Pip's stolen hat, a hungry
Cook and five sleepy giants need help, and most quests give a new weapon.

- All of it shows in one place: at the top right, as one line with its count. Hints come under it. The dot key
  turns the gold trail on the ground off and on.
- The people of the Keep say their lines aloud. Space goes on. Creatures of the
  quest wait while you read.
- Nobody can fail a quest. If you are stuck, a hint comes by itself.
- Friends may do one together: a step that one of you does counts for all who
  are there and on it.
- The rewards are a weapon, things to build with, a memory of the Keep, and some
  XP. Most XP comes from dungeons and the Keep.

See [Quests](docs/quests.md).

### Dungeons

A dungeon is a row of rooms joined by doors, away from your land. Open
the Game Guide (Tab), choose **Dungeons**, and click **Go** on a dungeon
card. **Your Party** opens: click **Start!** to go. It works from
anywhere.

- **Play with friends.** Up to four keepers on the same server go in
  together. On **Your Party**, click **Invite friends**; a friend who was
  invited sees one invitation at a time with **Join** on their own Your
  Party page (and "Name · Join" at the top left of their screen). Any of
  you clicks **Start!** and the whole party goes in. Each of you needs a
  different kind of weapon: two melee weapons (or two of any kind) and
  the game says "Two of you picked melee weapons! Pick different kinds."
  With no weapon yet, **Learn it!** starts one short lesson for a kind your
  party does not have.
  Nobody joins a dungeon that has started. **Leave party** takes you out.
- More friends, more enemies: rooms bring out more foes for a bigger
  party, except the Elemental's arena, and every foe has more health, set
  when you start. The Elemental's Garden grows stronger with friends than
  the other dungeons do. Loot and XP are each keeper's own.
- If a friend goes home, the rest of you choose: **Keep going** or
  **Leave**.

- **Flooded Root Cellar** (best for levels 1–3), **Overgrown Glasshouse**
  (3–6) and **Hollow Under the Old Tree** (6–9). A run can differ from
  the last: the middle rooms may change places, and the props move.
- Every enemy has a level, shown as "Lv 3" by its health bar. It is red
  when it is above your Keeper Level: your blows do 15% less to it for
  each level between you, down to a quarter. Nothing stops you trying,
  but the Nature Elemental (level 10) is for keepers who come back
  stronger.
- You arrive in fighting mode. You cannot build or break blocks, change
  your gear or your weapon, or fly inside.
- Walk into a room and its enemies come out. Its door stays shut until
  you beat them all. Beat the strong enemy in the last room to clear the
  dungeon.
- Every enemy gives XP and loot. Walk up to a chest to open it. Chests
  you did not reach open when you clear the dungeon, so you miss nothing.
- If you fall, you kneel: "Hang on! A friend can help you up!" A friend
  who stands next to you for about 3 seconds helps you up (a sky-blue
  ring fills over you). Alone, you have two hearth embers (one in the
  Elemental's Garden), shown over your health: each gets you up by
  itself, "Second wind!". If everyone is down with no second wind coming,
  "So close! Try again?" shows: **Try again** starts that room again, and
  **Leave** takes you home. Your loot is safe: you never lose what you got.
- **Dungeon clear!** shows what you got: XP, Ember Essence, materials and
  gear, and where it went: your Inventory (I). **Again** starts the
  dungeon again; **Leave** takes you home. **Open Inventory** shows what you
  found, and **Open Character** the gear you wear; wear new gear once you
  are home. **Visit Hearth** takes
  you home to the Hearth to craft.
- To leave early, press Esc and choose **Leave the dungeon**. You go back
  to where you left your land.
- Each dungeon has a challenge: finish the glasshouse without breaking
  any glass, the root cellar before the water goes down, or the hollow
  without lighting a lantern. The Challenges pane shows the ones you
  have done.
- A guardian waits in the last room of each dungeon: the Drowned
  Gardener, the Bloomwarden and the Old Rootmother. Their name and health
  show at the top of the screen.
- Enemies show where they will strike: an orange patch with a spiky edge
  and stripes grows from the middle out. Step out of it before it fills.
  Some enemies throw seeds that land where the patch is.
- Clear each Spring dungeon once to open the **Elemental's Garden**: a
  garden of hedges and blossom trees, then the Nature Elemental, a grumpy
  guardian that will not give up its ember. It is made for a keeper at
  level 10.
  - **Roots:** it sweeps a wide fan and slams the ground under you.
    Seedlings grow round it.
  - **Thorns:** walls of thorns with a gap to run through. When it
    charges its Bloom Blast it glows gold: hit it anywhere while it
    glows for ×2 damage. A ×2 blow shows a big gold "×2!". A sword
    swing reaches it from just outside the orange ring.
  - **Blossom:** petals fall round you. A pink patch means it is healing:
    hit it hard, and break its seedlings so it heals less.
  - Calm it to get the **Spring Ember**. Put it in your hearth from the
    Hearth's Upgrade Hearth tab.

### Your workshop

Your workshop is a blank place of your own to build in. Nobody else is
there, and nothing else happens there.

1. Press Tab, anywhere.
2. In the Game Guide, click **Your workshop**, then **Go to your workshop**.
3. You arrive in the air above a stone floor 16 m on each side, looking into
   the room: your first right click places a block. A thin gold line
   marks the edges of the room you can build in. Lines of sand
   every 2 m help you measure. Move with W, A, S and D, up with
   Space and down with Left Shift. Z sets you down on your feet, to walk
   through what you build. To see it from the air again, go home and come
   back.
4. Build as on your land, with every brush, the 1/8 brush too. You can
   build anywhere above the floor, up to 16 m high. The floor and the sand
   rim outside it cannot be changed. Hold Left Alt to click
   a block on the build bar.
5. Press **Ctrl+Z** to undo your last step, and **Ctrl+Y** (or
   Ctrl+Shift+Z) to redo it. One click, or one held drag, is one step.
   Loading a blueprint is a step too. You can undo up to 64 steps. The
   steps are kept while the server runs.
6. The **toolbar** at the top of the screen works without the Game Guide.
   Hold Left Alt and click:
   - **Undo** and **Redo**.
   - **Save** saves to the blueprint last chosen: on the build bar, in the
     Game Guide, or the one you loaded. Over a filled blueprint it asks
     first: **Replace N?**
   - **Save as new** saves to your first empty blueprint.
   - **Load** puts the chosen blueprint in the room. Over a build it asks
     first: **Replace build?**
   - **Mirror X** and **Mirror Z** flip your build from side to side, or
     from front to back.
   - **Clear room** empties the room. It asks first: **Clear it all?**
   - **Select box**, then click two blocks: they are opposite corners of a
     box, shown in blue.
   - **Fill** fills the empty part of the box with the block chosen in the
     build bar.
   - **Replace** changes every block like the box's first corner into the
     block chosen in the build bar.
   - **Copy** keeps what is in the box. **Paste** then places the copy like
     a blueprint: right-click to place it, G to turn it. The copy lasts
     while you play.
   - **Hide layer** hides the top layer of your build, to build inside it;
     **Show layer** shows it again. Hidden blocks cannot be clicked.
   Every change to the room is one step you can undo.
7. Press Tab and click **Go home** to return to where you left your land.

- The workshop is for building: B does not go to fighting mode there, and
  the build bar does not show it.
- Your workshop is saved with the world. You find it as you left it, even
  after the server stops and starts again.

#### Blueprints

A blueprint is a copy of what you built in your workshop. You can place
it on your land as many times as you like.

1. In your workshop, press Tab. The Game Guide opens at **Your
   workshop**. Under **Blueprints**, click a slot. You have 100 slots,
   8 to a page: click **<** and **>** to turn the page. A slot that holds
   a blueprint shows a small picture of the build and its name.
2. Type a name in **Name of blueprint**: 1 to 24 letters, digits, spaces,
   `-` or `_`. Click **Save to** (or press Enter). The Guide stays open,
   and the slot fills with your blueprint. Saving to a filled slot asks
   first: click **Replace Blueprint N?** to put the new blueprint in its
   place. With an empty workshop there is nothing to save.
   - **Load** puts the blueprint back in your workshop. Over a build it
     asks first: **Replace build?**
   - **Rename** gives the blueprint the name in the box.
   - **Duplicate** copies it to your first empty slot.
   - **Delete** empties the slot. It asks first: **Delete it?**
3. Go home. In build mode, press X for the Build Library and open
   **Blueprints**. Put your blueprint on a slot of the bar (drag it, click
   it and then a slot, or point at it and press 1 to 8). Close the Library
   and pick that slot with its number, the mouse wheel, or a click on it
   (hold Left Alt).
4. Aim at the ground. A see-through ghost of the copy, in its own colours,
   shows where it goes: the middle of its bottom sits on the block before
   the face you aim at. Press G to turn it a quarter turn. The **arrow
   keys** move it one block at a time, away, back, left or right as you
   look; **Page Up** and **Page Down** move it up and down.
5. Right mouse places the copy. Like any place, it fills only empty
   cells on your own land, keeps the blocks already there, and puts no
   solid block where anyone stands. Small cubes are copied too, and turn
   with their block. Nothing solid, not even one small cube, goes where
   anyone stands.
6. Placed it in the wrong spot? Press **Ctrl+Z**. It takes back your last
   building steps on your land, one at a time, copies too. **Ctrl+Y** does
   them again.

**To change a blueprint:** in your workshop, press Tab, click its slot, and
click **Load**. It is put back in the workshop where you built it, in
place of what is there. Over a build, the button asks **Replace your
build?** first. Change it, then save it again, to the same slot or
another, with the same name or a new one. It does not load while it would
be where you are: move out of the way first.

- Blueprints are saved with the world, for each player. They are yours
  alone: they cannot be shared yet.
- **Blueprints** in the Game Guide is your blueprint library, from
  anywhere: Rename, Duplicate and Delete. In your workshop it has Save and
  Load too.
- You can place a blueprint in your workshop too, to build with copies.
- A blueprint is at most the whole workshop room: 16 m on each side.

### The training grounds

![A character with a sword and a shield in a round arena of sand with a brick wall, facing a target dummy with its health above it](docs/images/training-grounds.png)

The training grounds are a small arena with a target dummy to practise
on. They are the first place of the game that is not the land.

1. Press Tab, anywhere. The Game Guide opens. (Beside your hearth, where a
   game starts, the **F Hearth** hint is for the Hearth.)
2. Click **Training grounds**, then **Go to the training grounds**.
3. Walk up to the dummy and hit it. Its health shows above it, and each
   hit shows the health it took.
4. Press Tab and click **Go home** to return to where you left your land.

- The dummy has 100 health. When a blow takes the last of it, the dummy
  is whole again.
- You are in fighting mode in the grounds. Nothing can be built or broken
  there.
- On a server, every player who goes is in the same grounds, and sees the
  others and their blows. Players on the land do not see players in the
  grounds.
- The grounds are made new when a server starts. They are not saved.
- `-grounds` starts a game and goes to the grounds as soon as the land is
  drawn.
- **Sparring:** a gold ring is drawn on the sand round the dummy. Inside
  it, the hint says **F Spar**. F opens the Game Guide at
  **Sparring**, and its **Ready to spar?** button opens "Ready to spar?". Sparring
  needs a server that runs it; see "How to try Sparring" in
  [Playtesting](docs/playtest.md).
- **Friendly duels:** with a friend on the sand, the same page asks them for a
  duel, 1 v 1 or 2 v 2. They press **F** to accept or **N** to refuse. A duel
  costs nothing. See [Friendly duels](docs/server.md#friendly-duels).

## What makes it different

- **Half-metre blocks.** Blocks are 0.5 m, each with a 32×32 texture, so the
  world is clearly made of blocks but hills roll and roofs slope.
- **One small world.** A compact cluster of hexagons with seasons and weather,
  not an endless map of biomes.
- **Dungeons feed the base.** Rare building materials only come from dungeon
  runs, so fighting and building depend on each other.
- **Light matters.** Lanterns keep dark things away. Lighting is planned to be
  ray traced through the block grid.
- **Client and server.** The server owns the world; clients connect to it.
  Single player runs the same server inside the client.

## Documentation

Start at the [documentation index](docs/README.md).

- [Game design](docs/design.md): the world, the story, and how the game plays.
- [Making a character](docs/models.md): make or change a character in a voxel editor.
- [The playground](docs/playground.md): see a character on its own, and save sheets of pictures.
- [Architecture](docs/architecture.md): technical decisions and the reasons for them.
- [A playtest for a family](docs/playtest-family.md): one page, for an evening.
- [Balance](docs/balance.md): how the weapons, parties and quests compare.
- [Roadmap](docs/roadmap.md): milestones in build order.

## Licence

MIT. See [LICENSE](LICENSE). The fonts and libraries in the programs have their
own licences: see [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt).

Emberkeep is an original game. It borrows genre ideas from voxel sandbox games
and dungeon RPGs, and uses none of their names, characters, art, or text.
