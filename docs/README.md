# Emberkeep documentation

| Document | What it covers |
|---|---|
| [The playtest journal](playtest-journal.md) | How to mark a moment with a picture and a note (F9), the journal a world keeps of fights, falls, XP, loot and quests, the page that `go run ./cmd/playtest page` makes of both, where it all is, and its limits (#622) |
| [Game design](design.md) | The world, the story, the game loop, roles, combat, seasons, and open design questions |
| [The Keep](keep.md) | All its parts K1 to K11 are built: the giants' castle in the Heart, its scale in blocks and metres, the map of wards, towers and caverns, the reveal, the Heartfire, what is inside, how it is generated from data with authored pieces, the far view, performance limits and the build order |
| [Fine detail](detail.md) | The contract of #459, a world with detail down to 3 cm: how detail is derived from blocks by recipes, meshed, lit, drawn by distance, made again after an edit, freed, budgeted and configured; the piece format of `data/pieces`; who owns which file. Wave 1 is built: the game draws it, and the Keep's houses stand in it |
| [Building in fine detail](fine-building.md) | The contract of part 5 of #459: blocks of several materials and small 3 cm things on players' builds: how they are stored, sent, saved, drawn and edited, with measured sizes and the limits; the player's tools; why older worlds are refused; who owns which file. The base is built |
| [What players build with](player-builds.md) | How brick, stone and the hearth of a plot are dressed (#459): walls that finish themselves, the rules no build may break, the arm that holds a torch, what stands on a hearth, and the budget |
| [The insides of the Keep](great-hall.md) | How the Great Hall, the gallery, the climbable towers and the twelve hidden rooms are dressed (#459): what is where, the twenty mouse doors, the ceiling's map, how to change or add a thing, and the budget |
| [Trees and the forest floor](trees.md) | How the trees of #459 are drawn: bark, leaves, roots, the mice's doors, the Keep's five named trees and the floor of a wood, and what they cost |
| [Roads, lanes and bridges](roads.md) | How the Rim Road, the lanes, the Causeway, the climb and the sky bridges are dressed (#459): the ring stones that get warmer, the eighteen lanes' signs, the Ember Rose, and what stands where |
| [Fine detail: dungeons and grounds](detail-halls.md) | How the dungeons' rooms and the training grounds are dressed: the rules that keep a fight's floor readable, what each place says, how the rooms are found, and what it costs in quads |
| [The ward buildings, in fine detail](detail-ward-buildings.md) | What fine detail draws on the barracks, the armoury, the library and the chapel, inside and out; the recipe `fourhalls`, its rules, its cost in quads and its checks |
| [Fine detail: the Keep's outside](detail-keep-exterior.md) | How the walls, towers, gates, guardians, Spire and Great Hall of the Keep are dressed: what is claimed and what is not, how it is worked out from the plan, what is drawn from afar, the quads it takes, and how to change it |
| [The caverns in fine detail](detail-caverns.md) | What the client draws over the hall under the Keep, its tunnels and wells, the Ember Root and the caverns under the land (#459): beds of rock, ribs and points of ember, the snails that show the way out; which recipe claims what, and what it costs |
| [Ground and water in fine detail](ground-water.md) | The turf, earth and sand, the meadow, the ponds' shores and the three waterfalls of #459: what is drawn, where and what it costs |
| [The Hearthyard's detail](hearthyard-detail.md) | How the `hearthyard` recipe dresses the paving, the fountain, the stalls, the board, the dungeon arches and the props; what each trade sells; the trail of emblems; its part of the quads; its tests |
| [The timber houses](timber-houses.md) | How each of the Keep's 18 timber houses is its trade's at fine detail: badges, braces, dyes, roofs, what stands round it, how to change one, and what it costs |
| [The pieces](pieces.md) | Every 3 cm model in `data/pieces` by place, with its size, anchor and faces, and what to use instead of the 48 that were taken out as doubles |
| [The Bubbling Bog](bog.md) | The first leveling zone's land (#567): where it is and which worlds have it, how to look at it, its layout, encounter sites and boardwalks, its blocks and light |
| [Loot and gear](loot_and_gear.md) | Design's locked rules for the ten slots, five rarities, six material tiers, drops and salvage (#604); `internal/loot` and `data/gear/catalogue.json` have their rules, and what of them is in play |
| [The world hex map](world_hex_map.md) | Design's authority on which hexagons each zone, side zone and landmark gets |
| [The Home Keep's stages](home-keep.md) | The rules of the family's own keep, rebuilt in stages 0 to 4 (#549): what brings each stage, what opens at it, the Home Hex it stands in, and the file |
| [The Mossy Meadowlands](meadow.md) | The first wild land beside home (#570): how to look at it, its layout, encounter sites, trails and streams, its blocks and light, the tended grass round a hearth, and which worlds have it |
| [The Goblin Crags](crags.md) | The leveling zone for levels 4 to 6 (#575): how to look at it, its foothills, camp and quarry, encounter sites and paths, its creatures and packs, its blocks and light, and which worlds have it |
| [The Whispering Amberwood](amberwood.md) | The autumn lantern forest for levels 7 to 9 (#576): how to look at it, its layout, encounter sites, bridges and shrines, its blocks and light, what it costs, and which worlds have it |
| [Dragon's Mountain Keep](mountain.md) | The land for levels 9 and 10 (#578): how to look at it, its layout, encounter sites, bridge and gates, its creatures and packs, its blocks and light, and which worlds have it |
| [Signs of life and light](life.md) | Smoke, flames, fireflies, washing, blinds, hens and cats (#459): how they move without a mesh made again, what each quality draws, their hours, and the calls that draw them |
| [Weapon skills](skills.md) | Spec, parts S1 to S4 built: the sixteen skills of weapon levels 2, 4, 6 and 8 for the four starter weapons, their numbers, the four-slot loadout, the shared parts for Twists and new weapons (#480), the data format and the build order |
| [How to build a weapon](weapons.md) | File by file, for who builds one of the later weapons (#469): the data, the shared shapes, a part of its own, the look, icons, tests, how to try one that is locked, which board needs what, and a checklist |
| [Balance](balance.md) | How the 16 weapons, the parties, the Twists and the quests' XP compare, by robots: the tables, what was tuned, the tests that hold it, and what only people can say |
| [Echoes](echoes.md) | The funny copies of creatures' moves (#486): how a keeper learns one, does one and joins in with a friend, the data field by field, and how to look at one |
| [Quests](quests.md) | How to write a quest, with a finished example, the checker and the robot player; the quest file and the cast file field by field, the kinds of steps, what a keeper's journal saves, weapon types and Twists, and the messages of protocol 31; notes on [quests 18 to 25](quests/needs-2.5.md) and [quests 7 to 17](quests/needs-2.4.md) |
| [Pip's jokes](pip.md) | When Pip tells a joke by himself and when he never does, the joke file field by field, and how to write one and look at it |
| [Combat storyboards](storyboards/README.md) | Concept art: every weapon's skills in four beats, their Twists and masteries, mixes, the Old Keeper, [Echoes](echoes.md) and the effects language, and the kit that draws them |
| [User interface standards](ui.md) | How every screen looks and behaves, in the game and the launcher: colours, type, spacing, each menu, the launcher's new look, what is still to decide, and work packages for building it |
| [The Codex](codex.md) | The in-game book of what the player has met: where its entries live, the JSON format, what finds an entry, and what is checked |
| [The creature blueprint](creatures/README.md) | For Design: what a creature can be asked to do, the rules, who decides what, the [form for a spec](creatures/TEMPLATE.md), and the [Acorn Slinger](creatures/acorn_slinger.md) as a finished example |
| [Making a character](models.md) | How to make or change a character in a voxel editor, and the files a character or a creature is made of |
| [Clip files](animation.md) | Where each action and stance's timing and poses are kept, a person's and a creature's, and the layer masks and crossfades, the effect settings of a hit: the JSON formats, the joints, and what is checked |
| [Movement and combat fluidity](movement.md) | The 1-2-3 combo and shield finisher of #243, and the input buffer, late-recovery cancels, forward step, upper-body aim and leans of #235, and the slower walk while attacking of #339: every key of `data/movement/fluidity.json`, its unit, its range and what it controls |
| [The cast: bodies and movement](cast.md) | How Pip, the giants and the Old Keeper look and move (#463): the figure, skeleton and clip files, how the game puts them in the land, how to look at them, and what they cost |
| [Sound](audio.md) | The contract of how the game sounds: the recipe files that sounds are made from, the events, places, music and voices files, sounds in a clip, how the synth, the mixer, the library and the director fit together, the rules for every sound, and who owns which file. What the director hears from the game, and what it costs |
| [The synth and the sound tool](soundtool.md) | Making and checking a sound without the game: `cmd/soundtool` (render, spectrograms, the checks, compare, the listening page, scenes), what the synth does with a recipe, its cost, and the base recipes |
| [The sounds of places, the Keep, animals, and the music](audio-places.md) | What each place sounds like by the hour, the events the game asks for at the Keep and near animals, the pieces of music and when each plays, and the rules for changing them |
| [Spoken lines](speech.md) | How the people and bosses get their voices: the tool that makes each line, how a voice stays the same, how to add a line or a character, and the rules every line follows |
| [Tooling and data formats](tooling.md) | Every data file's format and version, what the design tools may import, checking a data folder with `playground -validate`, the design branch's check, what a format change needs, and how the server's tests run side by side |
| [The playground](playground.md) | A tool that shows a character on its own: a window that follows a voxel editor as you save, and sheets of pictures of every side or of a movement moment by moment |
| [The launcher and releases](launcher.md) | The program that gets the newest game and starts it, what a release is made of, and what is checked before a download is kept |
| [Hosting a server](server.md) | How to run a world for your family or friends, how players join it, where it is saved, how an update upgrades it, and how to back it up |
| [Playtest scenes](playtest-scenes.md) | Starting the game at an exact point, a boss at a level with a weapon (#624): the flags, a scene's file field by field, what applying one does, and why it can never touch a kept world |
| [Playtesting](playtest.md) | How playtesters report what they see (the Playtest report form), and what to try in the current build |
| [Playtest scenes: the commands](playtesting.md) | `make playtest SCENE="troll level=4"`: start at an exact fight, level, gear, quest step or Keep stage |
| [A playtest for a family](playtest-family.md) | One page for an evening: what to try, what to watch and what to ask |
| [Logs](logs.md) | The log each program keeps, where the files are, what is and is not written in them, and what to send when something goes wrong |
| [Architecture](architecture.md) | Technical decisions: language, client and server split, block and chunk sizes, rendering plan, and how saved worlds carry forward from one version to the next |
| [Roadmap](roadmap.md) | Milestones in build order, with the current status of each |

## Keeping these current

A change that adds, changes, or removes behaviour updates the matching document
in the same pull request. A decision that is still open is listed as open, not
written as if it were settled.
