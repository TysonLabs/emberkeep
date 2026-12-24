# Roadmap

Milestones in build order. Each one ends with something you can run.

## Where we are

As of 20 December 2026:

- **Released:** 0.1.0, the first release. Players get it with the
  launcher. See [The launcher and releases](launcher.md).
- **Works:** a world of hexagons with a place for each player; walking,
  flying and building on your own land; a server a family hosts; joining
  it from another computer by address; the world saved on the server; the
  launcher, which updates the game and itself.
- **Tried between two computers:** a Windows PC joined a server on a Mac
  on the same network, and a block placed there was kept.
- **The server split is finished** (the table below).
- **Built, not yet in a release:** log files for the game, the server and
  the launcher. See [Logs](logs.md).
- **Started:** combat and Season 1 character progression and gear, and
  the Spring dungeons. Four starter weapon families, Sparring, levels,
  Twists (#477; some still to be built), the Character, Inventory and Talents & Abilities menus (#337), the Hearth, the three Spring solo dungeons
  (#324), and the Elemental's Garden with the Nature Elemental, the Spring
  Ember and the hearth's upgrade (#325), and parties of up to four with
  downed and revive (#326) are built.
- **Not started:** seasons. General world monsters and voxel item and
  armour assets are not built yet.

**What is next is not chosen.** The two candidates are milestone 6 (a
monster that chases and can be hit) and foundation steps E and F (weapons
and armour made in a voxel editor). The screens of the game and the new
look of the launcher are a third track, which can run beside either: see
"The user interface" below.

## Milestones

| # | Milestone | Status |
|---|---|---|
| 1 | One textured chunk and a fly camera | Done |
| 2 | Generated valley terrain across many chunks | Done |
| 3 | Walking with collision; placing and breaking blocks | Done |
| 4 | The world as hexagons, in one program: the heart, a player's hexagon, roads and the fogged ring | Done |
| 5 | Saving the world to disk | Done on a server: see step 4 of the server split. A world of your own, played alone, is not saved |
| 6 | Entities: a simple monster that chases and can be hit | Not started. Creatures exist in Sparring and dungeons; open-world monsters are planned in the Keep's wards ([keep.md](keep.md), part K9) |
| 7 | Characters: health, stats, inventory, and gear, stored in a database | Started for Season 1: each keeper's gear, backpack, materials, ember essence and fragments are saved with the world (#323), not in a database. The Spring dungeons' enemies drop materials and ember essence, and their chests can drop gear (#324); the mini-bosses and the Nature Elemental give boss loot, and the Nature Elemental gives each keeper the Spring Ember, which upgrades the hearth once and is saved (#325) |
| 8 | A generated dungeon instance with a boss and a loot chest | Started for Season 1 (#324): three Spring solo dungeons, each run a world of its own laid out from data with randomized eligible rooms, props and enemy positions, rooms with doors, a mini-boss in each last room and chests. The Elemental's Garden and its three-phase Nature Elemental are built (#325), and parties of up to four, stronger for more keepers, with downed and revive (#326) |
| 9 | Seasons and weather | Not started |
| 10 | Weapons with their own skills and levels, and quests | Started for Season 1 (#327): keeper and weapon levels 1 to 10, XP, Twists (#477) and the mastery are kept on the server, and Talents & Abilities (K, formerly Skills & Perks) is built (#322, #337). All four starter weapon families are built (#321); later skills and quests remain. The skills of levels 2, 4, 6 and 8 are specified in [skills.md](skills.md) (#371), the Keep's daily bounties in [keep.md](keep.md) |
| 11 | Ray traced lighting | Not started (baked sun light and shadows are in) |
| 12 | The dragon | Not started |

**Loading only the land near a player is put off too.** It was part of
milestone 4, and moves to the server split, where it belongs: the server
decides which hexagons are in memory. Until then the whole land is loaded
at the start.

**The server split has started.** Three families will test the game, on a
server that one of them hosts, so the split is being built now. In order:

| Step | What | Status |
|---|---|---|
| 1 | The server as a package: it owns the world and decides every change | Done. See "Server and client" in the [architecture](architecture.md) |
| 2 | The game talks to that server through messages, in one program | Done |
| 3 | Messages as bytes over a network, and a server program with no window | Done. A Windows PC joined a server on a Mac across a home network. See [Hosting a server](server.md) |
| 4 | Saving and backups on the server | Done: saved every minute, with the save before kept |
| 5 | Builds for Windows, Mac and Linux, checked on every pull request | Done |
| 6 | The launcher: gets the newest game, checks it, starts it | Done |
| 7 | Releases published on a version tag | Done: 0.1.0 is the first. See [The launcher and releases](launcher.md) |
| 8 | Host and Join in the launcher, and the launcher updating itself | Done. Join was tried from a Windows PC to a Mac. Host on Windows, and a launcher of a release updating itself, have not been tried |

A world of your own still runs both sides in one program; a server program runs the server side alone.

## The user interface

The standards, the pictures they came from, the open decisions and the
full list of work packages are in
[User interface standards](ui.md). In short:

| Step | What | Status |
|---|---|---|
| U0 | The UI kit: colours, fonts, panels, buttons, slots, tooltips, scale, shared by the game and the launcher | Built. The fonts in use still wait for the owner's confirmation |
| L1–L4 | The launcher's new look, recent hosts, Settings, changelog and Discord | Not started. Recent hosts can start now |
| G1 | The action bar, drawn with the kit | Built: a build bar and a fighting bar |
| G2 | The HUD: the player's health, the dodge, the debug text behind F3, and the small map at the top right (#165) | Built. The old text is still plain text, hidden until F3 |
| G3, G6 | The full-screen map and a small Settings, drawn with the kit | Not started. The small map at the top right is built (G2) |
| G4, G5, G7, G8 | Inventory, character pane, skills menu, cooldowns | Started: Character (P, the seven slots, the stats and the weapons), Inventory (I, the Backpack) and the Hearth (#323, #337), and Talents & Abilities (K, #322), are built, with a bar of buttons beside the action bar. Waits (cooldowns) show on the fighting bar |

## Asked for, not built

Smaller things that have been asked for or promised, in no order:

- A command for the host to hand a player's land to a new key, for a
  player who lost their key file.
- A way for the host to remove a player.
- More than one player on one computer.
- A Mac program that is started with a double click.
- Saving a world of your own, played alone.
- Choices for a server hosted from the launcher: its port and its size.
- Removing old versions of the game from disk.

## The foundation for gear, enemies and combat

Milestones 6, 7 and 10 need things the game cannot yet make or show. These
are built first, in this order. Each step can be seen in
[the playground](playground.md).

| # | Step | Status |
|---|---|---|
| A | The playground: see a character on its own, in a window or as sheets of pictures | Done |
| B | A general skeleton, so that a body is a list of bones and not fixed code | Done |
| C | Weapons and shields as items that any character can hold | Done |
| D | Actions on top of movement: a swing, a thrust, a block, a cast, each with a wind-up, a hit moment and a recovery. The playground shows the hit moment and the reach | Done in the playground: first drafts of six actions. The game starts two of them in fighting mode, the slash and the shield slam; they hit nothing yet |
| E | Items from files, so a weapon can be made in a voxel editor | Not started |
| F | Armour as items: a helmet or a chest piece that moves between characters | Not started |
| G | A creature that is not a person, with its skeleton described in a file | Done: the Cinderhound and Sproutling have skeletons, voxel parts and attack clips in files built into the programs, and the game draws them in sparring runs |
| H | Effects: particles, glow, light cast on the land, and things that fly. The playground gets a dark stage and a target | Not started |
| I | Sound | Built: the synth, the [sound tool](soundtool.md), the mixer, the sounds of everything the game has, music by place and mood, and the director that plays them ([Sound](audio.md)). Not yet: spoken lines in the game, and the owner's ear on most sounds |

## The look of the world

Decided after milestone 3, by trying mock-ups, and built before milestone 4:

- The world stays blocky, with 0.5 m blocks.
- A sun, shadows and darker nooks, worked out when chunks are meshed.
- Ground cover sculpted from small voxels: grass tufts, flowers, bushes and
  stones.
- Blocks can lose pieces: each is a grid of 8 by 8 by 8 small cubes, and the
  C key makes the left mouse button knock pieces out.

Still to do for these: movement and aiming that know about missing pieces,
saving them, a sun that moves, and shadows from the character.

## Milestone 1 in detail

- A window opens and shows one 32×32×32 chunk of generated terrain.
- Every block face has a 32×32 texture from a generated atlas.
- Only faces next to air are drawn.
- A fly camera moves with the keyboard and looks with the mouse.

Not in this milestone: more than one chunk, collision, editing blocks, saving,
and the server.

## Milestone 2 in detail

- A fixed-size world of 16 × 4 × 16 chunks (256 m × 64 m × 256 m).
- Valley terrain: a lake basin, a ring of mountains, and a peak at the far end.
- Water, sand at the water line, bare stone on high ground, and trees.
- A mesher that hides faces across chunk borders and puts water in its own
  see-through mesh.
- Meshing on background workers, nearest chunks first.
- The client draws every chunk and loads them without freezing the camera.
- Mipmaps on the texture atlas, so distant textures do not shimmer.

Not in this milestone: collision, editing blocks, saving, and the server.

The valley of this milestone has since been replaced by land in hexagons
(milestone 4); see the [architecture notes](architecture.md).

## Milestone 3 in detail

Done (3a, walking):

- You start on foot, in first person, on the south shore.
- Gravity, jumping, and collision with blocks.
- Half-metre steps are walked up without a jump.
- Swimming, and climbing out of the water onto a bank.
- Sprinting, and a dodge roll on Left Shift.
- The F key switches between walking and the fly camera.
- The V key switches between first person and third person. A human
  character sculpted from small voxels is shown in third person, in one of
  three sets of gear. It turns to the way you
  move and runs there with a bounce, rolls, jumps, lands and swims, and
  turns its head to where you look. There is an aiming
  reticule. The right mouse button turns the character, the left looks round
  it, and both together run forward.
- Distance fog, and an underwater view.
- Taller trees with headroom under every canopy.

Done (3b, building):

- A frame shows the blocks you aim at: with the middle of the screen in first
  person, and with the cursor in third person.
- Break blocks, and place blocks against them.
- A brush of 2 × 2 × 2 blocks, which R changes to 4 × 4 × 4 or a single block.
- Only the chunks that changed are meshed again.
- A hotbar of eight blocks, with planks and brick as the first building
  blocks.

Not in this milestone: saving, the server, health, fall damage, and a limit
on how many blocks you have.
