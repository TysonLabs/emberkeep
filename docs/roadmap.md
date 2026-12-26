# Roadmap

Milestones in build order. Each one ends with something you can run.

## Where we are

As of 26 December 2026:

- **Released:** 1.0.0, on 21 December. It is Season 1: three Spring
  dungeons, the Nature Elemental, four weapons, levels and gear, and the
  Keep.
- **Released:** 2.6.0, on 24 December, with all of 2.0 to 2.5, which were
  never published by themselves. A world of 1.0.0 does not open in it. Players
  get it with the launcher. See [The launcher and releases](launcher.md).
- **Released:** 2.7.0, on 25 December. Worlds of 2.6.0 open in it.
- **Released:** 2.8.0. Worlds of 2.6.0 and 2.7.0 open in it, but only a new world
  has the new land.
- **Released:** 2.9.0, on 25 December, with loot and gear (#604). Worlds of 2.6.0 to 2.8.1 open
  in it, and their gear is changed to the new kind.
- **Released:** 2.10.0, on 26 December. Worlds of 2.6.0 to 2.9.0 open in it.
- **Released:** 2.11.0, on 26 December. Worlds of 2.6.0 to 2.10.0 open in it.

| Release | What is in it |
|---|---|
| 2.0 | A world with detail down to 3 cm, for players' builds too ([Fine detail](detail.md)) |
| 2.1 | Sound and music ([Sound](audio.md)), and a body movement and an effect for each skill |
| 2.2 | Quests 1 to 6 with Pip, the Herb Satchel, and Twists |
| 2.3 | Mixes, the Old Keeper and Echoes |
| 2.4 | 16 weapons, 20 mixes, and quests 7 to 17: the giants and the Odd Jobs |
| 2.5 | Quests 18 to 25, which end the story ([notes](quests/needs-2.5.md)), and the balance of weapons and XP |
| 2.6 | What the first playtest of 2.5 asked for (#499 to #507): spoken lines and Pip's jokes, one place for a quest's information, a trail that stays, F as the action key, aiming up and down, shapes that lie on the ground, a hedgehog and a fox |
| 2.7 | The launcher's new look, updates while it is open and games found on the home network (#540), a small HUD and one look for the menus with a basic Map on M (#542), and a loading screen (#545) |
| 2.8 | New worlds have a new land (#549): the Home Hex with a Home Keep to rebuild ([home-keep.md](home-keep.md)), and five zones with their creatures: the [meadow](meadow.md), the [crags](crags.md), the [bog](bog.md), the [Amberwood](amberwood.md) and the [mountain](mountain.md). Also the full Map (#546), My Blocks on a turntable (#537) and answers read aloud (#560) |
| 2.9 | Loot on the ground, ten places for gear, making and salvage, perks and armour stands (#604, [Loot and gear](loot_and_gear.md)) |
| 2.10 | Waystones and a waypoint of your own (#633), the Build Library in tabs (#637), party bars, signs and warp to a friend (#609), friendly duels and Heroic bosses (#635), new moves for the Bow and the Fire Staff (#606), the Acorn Slinger's ways, and sounds for the five zones (#607) |
| 2.11 | Third person only (#641), Health Potions, health orbs and rest, packs that notice and give up, boss arenas that shut (#670), poise and staggers (#639), the held block, the Perfect Parry and boss combos (#635) |

- **Balanced by robots:** the weapons, the parties and the quests' XP
  ([Balance](balance.md)).
- **Not started:** seasons, and the dragon's fight.

**What is next:**

1. Play all of it with people: [a playtest for a family](playtest-family.md).
   Robots cannot say what is fun, or where a child is lost.
2. Release 2.x after that.
3. Then choose: seasons (milestone 9) or the dragon (milestone 12). Quests 21 to
   25 lead up to the dragon.

## Milestones

| # | Milestone | Status |
|---|---|---|
| 1 | One textured chunk and a fly camera | Done |
| 2 | Generated valley terrain across many chunks | Done |
| 3 | Walking with collision; placing and breaking blocks | Done |
| 4 | The world as hexagons, in one program: the heart, a player's hexagon, roads and the fogged ring | Done |
| 5 | Saving the world to disk | Done on a server: see step 4 of the server split. A world of your own, played alone, is not saved |
| 6 | Entities: a simple monster that chases and can be hit | Done: creatures in Sparring, in the dungeons, in the Keep's wards ([keep.md](keep.md), part K9) and in the five zones of a new world. None on the players' own land, on purpose |
| 7 | Characters: health, stats, inventory, and gear, stored in a database | Done for Season 1, but for the database: gear, backpack, materials, ember essence and fragments are saved with the world (#323). Chests give gear, the mini-bosses and the Nature Elemental give boss loot, and the Nature Elemental gives each keeper the Spring Ember (#325). Armour does not show on the body yet (#195) |
| 8 | A generated dungeon instance with a boss and a loot chest | Done for Season 1: three Spring dungeons laid out from data, with other rooms and props each run (#324), the Elemental's Garden with its three-phase boss (#325), and parties of up to four with downed and revive (#326) |
| 9 | Seasons and weather | Not started |
| 10 | Weapons with their own skills and levels, and quests | Weapons: done. 16 weapons with five skills each, eight Twists and a mastery ([skills.md](skills.md)), 20 mixes, the Old Keeper and Echoes. Quests: all 25 are in the game. The numbers are balanced by robots (#475, #488), not yet by people. The Keep's daily bounties are built |
| 11 | Ray traced lighting | Not started (baked sun light and shadows are in) |
| 12 | The dragon | Not started. Quests 21 to 25 tell why it took the fire |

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
| L1–L4 | The launcher's new look, recent hosts, Settings, changelog and Discord | Built: recent hosts, Settings, the changelog (What's New) and the pictures. Discord waits for a decision |
| G1 | The action bar, drawn with the kit | Built: a build bar and a fighting bar |
| G2 | The HUD: the player's health, the dodge, the debug text behind F3, the quest line, the level and the menus' buttons (#542) | Built. The old text is still plain text, hidden until F3 |
| G3, G6 | The full-screen map and a small Settings, drawn with the kit | Settings is built, with its Sound page. The full-screen Map is built (M, #542, #546); it draws the leveling zones once they are placed (#549). The HUD's small map (#165) is gone: the Map takes its place (#542) |
| G4, G5, G7, G8 | Inventory, character pane, skills menu, cooldowns | Built: Character (P), Weapons (U), Inventory (I), the Hearth, and Talents & Abilities (K), with a bar of buttons at the bottom right. Waits (cooldowns) show on the fighting bar. Armour on the body is open |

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

Milestones 6, 7 and 10 needed these. E and F are what is left: weapons and armour
come from code and data now, not from a voxel editor. Each step can be seen in
[the playground](playground.md).

| # | Step | Status |
|---|---|---|
| A | The playground: see a character on its own, in a window or as sheets of pictures | Done |
| B | A general skeleton, so that a body is a list of bones and not fixed code | Done |
| C | Weapons and shields as items that any character can hold | Done |
| D | Actions on top of movement: a swing, a thrust, a block, a cast, each with a wind-up, a hit moment and a recovery. The playground shows the hit moment and the reach | Done, for every weapon ([Clip files](animation.md)) |
| E | Items from files, so a weapon can be made in a voxel editor | Not started |
| F | Armour as items: a helmet or a chest piece that moves between characters | Not started |
| G | A creature that is not a person, with its skeleton described in a file | Done: the Cinderhound and Sproutling have skeletons, voxel parts and attack clips in files built into the programs, and the game draws them in sparring runs |
| H | Effects: particles, glow, light cast on the land, and things that fly. The playground gets a dark stage and a target | Done in the game: every skill, Twist and mix has its effect. The playground shows them with `-vfx` ([The playground](playground.md)) |
| I | Sound | Built: the synth, the [sound tool](soundtool.md), the mixer, the sounds of everything the game has, music by place and mood, and the director that plays them ([Sound](audio.md)). [Spoken lines](speech.md) are heard in the talks of the quests. Most sounds have not been judged by ear yet |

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

- You start on foot on the south shore.
- Gravity, jumping, and collision with blocks.
- Half-metre steps are walked up without a jump.
- Swimming, and climbing out of the water onto a bank.
- Sprinting, and a dodge roll on Left Shift.
- A key switches between walking and the fly camera (F then; Z now, only with
  the F3 debug text, #507).
- A human character sculpted from small voxels is shown from behind, in one of
  three sets of gear. It turns to the way you
  move and runs there with a bounce, rolls, jumps, lands and swims, and
  turns its head to where you look. There is an aiming
  reticule. The first-person view of that time is gone (#641).
- Distance fog, and an underwater view.
- Taller trees with headroom under every canopy.

Done (3b, building):

- A frame shows the blocks you aim at: with the middle of the screen.
- Break blocks, and place blocks against them.
- A brush of 2 × 2 × 2 blocks, which R changes to 4 × 4 × 4 or a single block.
- Only the chunks that changed are meshed again.
- A hotbar of eight blocks, with planks and brick as the first building
  blocks.

Not in this milestone: saving, the server, health, fall damage, and a limit
on how many blocks you have.
