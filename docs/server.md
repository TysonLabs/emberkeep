# Hosting a server

A server is one shared game for a family or a group of friends: the land
and the training grounds beside it. One computer runs `emberkeep-server`.
It has no window, so it can be a computer nobody plays on. Everyone's game
connects to it.

**Status.** Built and tested on one Mac: a server program, and games that
join it, build, see each other and each other's buildings, leave and come
back. It has not been tried between two computers, or on Windows.

There are two ways to host. **From the launcher:** press HOST A GAME; the
server runs while the launcher's window is open. See
[The launcher and releases](launcher.md). **By itself,** as below: for a
computer that hosts all day, such as a Mac mini or a Linux box with no
screen. A release has the server program for Windows, for a Mac with an
Apple chip, and for Linux (`emberkeep-server-linux-amd64`,
`emberkeep-server-linux-arm64`).

## Start it

```sh
make build
./bin/emberkeep-server -dir ~/emberkeep-world
```

It prints the addresses that players on the same network join at:

```text
emberkeep-server 0.0.0, protocol 37
made a new world with seed 2917884501: 12 places (3.4s)
a day takes 20 minutes; it is 08:00 on the land
listening on [::]:27400
players on this network join at 192.168.1.20:27400
no password is set: anyone who can reach this address can join
```

Stop it with Ctrl-C. It saves the world before it ends.

| Option | What it does |
|---|---|
| `-dir <folder>` | The folder the world is saved in. Default: the folder it is started in |
| `-capacity <n>` | How many players may have land, from 1 to 18. Default: as the saved world has, or 12 for a new one |
| `-password <word>` | A password every player must give. The environment variable `EMBERKEEP_PASSWORD` does the same and is not seen in the list of running programs |
| `-addr <address>` | The address to listen on. Default `:27400`: port 27400 on every address of the computer |
| `-seed <n>` | The seed of a new world. Default: one picked at random. A saved world keeps its own |
| `-save-every <time>` | How often the world is saved if it changed. Default `1m` |
| `-day-minutes <n>` | How long a whole day and night takes on the land, in real minutes, from 2 to 240. Default 20. The night is about a quarter of it. Every player sees the same hour (#400) |
| `-log <file>` | The file the log is kept in, as well as being printed. Default: `logs/server.log` in the world's folder. `none` keeps no file. See [Logs](logs.md) |
| `-playtest` | Keep a [playtest journal](playtest-journal.md) of fights, falls, XP, loot and quests, in the folder `playtest` of the world's folder. Off by default. The environment variable `EMBERKEEP_PLAYTEST=1` does the same |
| `-stop-with-stdin` | Save and stop when standard input ends. The launcher uses it, so that a server it started never runs on after the launcher has gone. Do not use it for a server started in the background with no input: it stops at once |

## The zones need a new world

Every new world has the Home Hex in the middle, the players' land round it, and five zones to
explore: the Mossy Meadowlands, the Goblin Crags, the Bubbling Bog, the Whispering Amberwood and
Dragon's Mountain Keep ([The world hex map](world_hex_map.md#the-home-layout-in-the-code)). A world
from before opens as it was: its land, its Keep, builds and keepers are the same, and it gets no
new zone. To play in the zones, start a server in a new, empty folder (`-dir`). Keep the old folder: its world still
opens. Keepers, their levels and gear, and blueprints belong to a world, so they do not
come along ([Which worlds have it](bog.md#which-worlds-have-it)).

## Fast travel

The server lights the waystones and moves keepers between them (#633, `internal/server/waystones.go`).
Where they stand is `Land.Waystones` ([Where](world_hex_map.md#waystones)).

- **Lighting.** At each tick, a keeper on the land who is not down lights each waystone within 6 blocks of
  them, no more than 4 up or down. Everyone gets `Waystones`, and the save keeps its zone. A game gets the list when it joins.
- **Travel.** `Warp` names a zone, or nothing for home. The keeper is put on free ground within 5 blocks of the
  arrival place: no block, raised wall or pillar, no creature and no other keeper is in it, so two who arrive at once stand side by side.
  They are safe for as long as after getting up. Everyone gets `Up`. The game has the whole land already.
- **To a friend** (#609, `warpfriend.go`). `Warp` with `Who` takes the keeper beside a friend of their party who is on the
  land, wherever the friend is as the server hears of it, also when the friend fights or is knocked out. The place is on the friend's
  floor or up to 8 blocks under it, on firm and dry ground, 1 block or more from every danger mark, and with no wall
  or floor between the two. With no such place it is by the friend's last safe ground, if that is within 40 blocks: it may be outside the room the friend is in now.
- **Quiet ground.** No pack fights a keeper within 6 blocks of the arrival place, and none can be hurt from there (`waystoneQuiet`), as on a plot.
- **Refused**, with a `WarpNote`, and nothing changes:

| Note | When |
|---|---|
| `WarpDanger` | The keeper is down, has a blow under way, is fighting quest foes, has a creature after them, or is within 4 blocks of a danger mark |
| `WarpNoPlace` | They are not on the land (a dungeon, a workshop, the training grounds, a scene), the world has no such zone, or no free ground is there. Or the friend is not on the land |
| `WarpUnlit` | Nobody has lit it |
| `WarpNobody` | It is to a friend (`Who`) who is not here or not in their party, or to themselves |

## Heroic challenges

`HeroicAct` asks to turn a boss's banner on or off (#635, [the rules](architecture.md#heroic-challenges-and-best-times-635)).
The keeper must stand on the land, not down, within 5 blocks of the banner. Everyone gets `Heroic` when it changes:
`Who` is who turned it, or 0 when it turned itself off. While a fight with that boss goes on nothing changes, and
the one who asked alone gets `Heroic` with how it is. One who joins gets a `Heroic` for each banner that is on.
`BestTimes` has every best time: on joining, and to everyone when one is beaten.

## Friendly duels

Two keepers, or two against two, fight a friendly duel in the sparring ring of
the training grounds (#635; `internal/server/duel.go`).

- **Who has the ring.** One duel or one Sparring run at a time. A round
  or its wait for a rematch refuses `SparStart`; a run refuses a challenge. A
  start of Sparring ends a challenge that not everyone has answered.
- **Consent.** `DuelAct{DuelAsk}` names another keeper on the sand. For two
  against two the server takes the nearest others there for the other places.
  Everyone in the round must accept within 15 s. A keeper asks at most once in
  10 s. One who did not accept is left alone by them for 60 s.
- **The round.** Everyone is put in place with full health. After 3 s the fight
  starts. A keeper with no health is out and takes no more harm. The last side
  standing wins. After `round_s` the side with the larger share of health wins.
  Then all have full health again.
- **Who can hurt whom.** Only `Server.rivals` allows harm between keepers: both
  are in the round, on different sides, not out, inside the ring, and the fight
  has begun and not ended. At both ends the server also drops what is in the
  air or on the ground. Watchers, teammates and pets take nothing. Watchers
  cannot strike the dummy during a round.
- **What reaches a rival.** Nothing in the untouchable middle of their dodge roll.
  Half the harm of a blow through a held block or a Perfect Parry; a parry also
  slows the striker for a moment (#635).
  Else harm, times `harm_share`; a hit in the fall of a jump counts as against
  creatures, but no crit shows. A push, stun, freeze, pull
  or slow becomes one short slow, with a rest before the next. The server has no
  message that moves a player, so nothing pushes a keeper.
- **What it costs.** Nothing: no XP, loot, quest, challenge or diary credit, and
  no down state. Nothing of a duel is saved.
- **Equal gear.** The server counts both sides as level 1 with nothing worn. The
  real gear is not touched.
- **The end.** A step out of the ring puts that keeper out. Leaving, a lost
  connection or going home ends the round for everyone: the other side wins, if
  the fight had begun. A waystone's warp is refused during a round.
- **Rematch.** The ring waits 15 s; all must say yes. Wins and streaks
  (`DuelScores`) last until the server stops.

`Duel.Phase` 3 (`DuelAsked`) is a challenge. A `DuelOver` with `Until` 0 is the
last word: the ring is free. The numbers are in
[duel/duel.json](tooling.md#dueldueljson).

## Update it

A server and the games that join it must be the same version. The first
line the server prints gives its protocol: the messages it speaks. This
version is protocol 37: the messages for potions (`Drink`, `Potions`), health orbs (`Orb`, `OrbGone`) and
sealed boss arenas (`Arena`), and three states (`StatusAlert`, `StatusEvading`, `StatusDrinks`), for #670.
**The potions, the orbs and the states work.** No feature uses `Arena` yet: this server sends none
([what each is for](architecture.md#potions-orbs-and-sealed-arenas-protocol-37-670)). Protocol 36: the messages for blocking and parrying (`Block`, `Parried`), duels
(`DuelAct`, `Duel`, `DuelScores`), Heroic fights and best times (`HeroicAct`, `Heroic`, `BestTimes`),
waystones (`Warp`, `Waystones`, `WarpNote`), pings (`Ping`, `Pinged`), a new keeper's arrival
(`ArrivalAct`, `Arrival`) and doors (`UseFitting`). **Pings work** (#609), and so do the
waystones' messages, to travel ([Fast travel](#fast-travel)), the duels' ([Friendly duels](#friendly-duels)),
and the Heroic fights and best times ([Heroic challenges](#heroic-challenges)).
`Block`, `Parried`, `StatusCounter` and `CritCounter` work (#635, [the rules](movement.md#the-held-block-and-the-perfect-parry)).
`Hurt.Crit` says that a blow landed in the fall of a jump (`CritJump`, #635). `ArrivalAct` `ArrivalTake` takes a new keeper's first weapon from the
[Starter Weapon Rack](quests.md#a-new-keepers-first-weapon) (#609); its other acts and `Arrival` wait. **No feature uses the others yet**: this server ignores
those requests and sends none of those events (#609, #637, #639). Protocol 35: Loot & Gear (#604), with gear of ten slots, tiers, perks and signature pieces
(`Gear`, `Found`, `DungeonHaul`, `Craft`, `Forge`, `Outfit`), loot on the ground (`LootDropped`, `TakeLoot`,
`LootNote`), `TakeOff`, and armour stands (`StandAct`, `Stand`). Protocol 34: `Welcome` says which layout of the hexagons this world has, and the stage of
its Home Keep (`Layout`, `KeepStage`, #549), and the message `KeepStage` tells of a later one. Protocol 33: The Bubbling Bog (#567), with its blocks and creatures, and in `Welcome`
where this world has it (`Zones`). Protocol 32: where a shot is aimed (`Strike.Target`, `Moved.Rise`, #505). Protocol 31: what the quests that end the story send and keep (#472, #473). Protocol 30: sixteen weapon types in each keeper's record (#469) and the
quests that come after the Gardener's (#470). Protocol 29: what quests, new weapon types, Twists, keepsakes, made
looks, the Codex and sounds send ([Quests: the formats](quests.md#messages)),
all at once (#461). A server refuses a weapon type its keeper has not unlocked,
and a new keeper still starts with the four basic ones ([the switch](quests.md#a-new-keepers-first-weapon)). Protocol 28: building in fine detail (#459), with new messages
`PlaceFitting`, `TakeFitting`, `Paint`, `Cell` and `StepAside`, `Mirror` on
`Stamp`, `Undo` and `Redo` on a player's own land, and chunk forms 5 and 6,
which an older game cannot read. The server tells an edit of one block as that
block (`Cell`) and not as its chunk. Protocol 27: the Keep's chests, drops and daily bounties
(#451): `OpenChest` and `BountyAct` ask, `KeepChests`, `KeepLedger` and
`KeepNote` tell. Protocol 26: the Keep's secrets (#444), with new messages
(`UseSecret`, `Secrets`, `SecretNote`) and new blocks (cracked stone,
levers, gold keys and gold locks), which an older game cannot read.
Protocol 25: `WardState` tells a keeper the Keep's ward they
stand in, whose monsters they fight on the land (#443). Protocol 24: busy chunks are sent packed, in chunk form 4,
and the Keep's Hearthyard and insides have new blocks (#429): plaster,
timber, crates, barrels, chests, iron bars, mossy stone, blue banners,
bookshelves and stained glass.
Protocol 23: the Keep is built of its own blocks (#420):
cut stone in three shades, slate, roof tile, ivy, iron, banner cloth, the
Crag's rock and flagstones, which an older game does not know. Protocol
22: chunks are sent in chunk form 3, each in the
order that takes the fewest runs (#423), which an older game cannot
read. Protocol 21: a `Shot` says which skill fired it (`Skill`),
and `Pinned` tells of an enemy a Snare Arrow holds (#371 S5), so every
game shows each skill's own effect. Protocol 20 added `Clock`, the time
of day on the land (#400). Protocol 19: water flows (#388), and its new block types (flowing
and falling water) are in the chunks the server sends, which an older
game does not know. Protocol 18 added `Guarded` and `Warded` (#371 S3): a
keeper's raised shield and ward, so every game shows them. Protocol 17:
the world is 1792 blocks (896 m) across, with
hexagons of 1.25 acres, a Heart of 37 of them and players' land round it
(#368), so a game and a server that disagree on the world's layout cannot
play together. Protocol 16 added `For` and `At` on `Progress` (#367 part
4): what gave the XP and where, so "+XP" rises from it; the gear record
form 2 (the end boss's Ember-Forged count) in `Gear` (the gear record is form 4 since #604); and the deeds record
form 3 (the day's dungeon clears) in `Deeds`. It also adds `PickLoadout` (#371): the skills on a keeper's
fighting bar, kept with their progress (`Progress` carries them, in
character record form 2); the server refuses a skill that is not
unlocked or not on the bar. Protocol 15 added `Level` on
`Thing` (#367): each enemy's level, shown by its health bar. Protocol 14 made the world 512 blocks (256 m) tall, with the
land lifted onto deep rock (#368), so a game and a server that disagree on
the world's height cannot play together. Protocol 13 added `Weak` on `Hurt` (#340): a blow in the end
boss's glow did double harm. It adds `Draw` on `Strike` (#341): how long,
in ms, the Bow's arrow was drawn; the server sets the arrow's harm,
speed and how many enemies it goes through from it (`combat.Drawn`) and looses it at the end of the clip's
wind-up. And it adds `Patch` on `Spot`: a bare circle on the ground, drawn
with no rain of arrows. Protocol 12 added `Progress`, `PickPerk` and `PickMastery`
(#322): the server keeps each keeper's Season 1 levels, XP and picks,
and tells them when they join, after a pick and after each gain. The two picks
are answered and keep nothing since the Twists (`PickTwist`, #477).
It also adds the starter weapon families (#321): `SetWeapon` and
`Wielded`, the weapon on `Player`, `Family` and `Point` on `Blow`, `Point`
on `Strike`, and `Shot`, `ShotEnded`, `Spot` and `Mended` for arrows and
bolts, placed circles and healing. And it adds each keeper's gear (#323):
`Gear` and `Found` from the server, and `Equip`, `Craft`,
`UpgradePiece`, `Forge`, `BreakDown` and `Gild` from the game. And it
adds dungeon runs (#324): `DungeonAct` from the game, and
`DungeonState`, `DungeonNote`, `DungeonHaul`, `Deeds` and `Prop` from the
server. And it adds the Elemental's Garden (#325): `Boss` from the
server, `UpgradeHearth` from the game, and `WindUp` grows `Arc`,
`Inner` and `Lob`. And it adds parties, downed and revive (#326):
`PartyAct` from the game, `Party` and `Revive` from the server, the
`DungeonFell` phase and second winds on `DungeonState`, and the party
notes on `DungeonNote`. Up to four keepers on one server go into a
dungeon together; see "Parties" in [architecture.md](architecture.md).
Protocol 11 added `SetBar` and `Bar` (#311): the server
keeps each player's 8-slot build bar and tells it when they join.
Protocol 10 added `DeleteBlueprint`: an empty workshop no
longer empties a blueprint slot when saved. It also adds `EditStep`,
`Undo` and `Redo` for the workshop (away from it, until protocol 28, `Undo`
took back the player's last placed copy, once), `RenameBlueprint` and
`DuplicateBlueprint`, `ClearRoom`, `MirrorRoom`, `FillBox`, `ReplaceBox`
and `CopyBox`, Stamp's `build.Clipboard` slot (-1: the player's copy of a
box), and 100 blueprint slots instead of 8. Blocks are 16-bit, for each
player's own blocks (#297): `Place`, `PlacePiece`, `FillBox` and
`ReplaceBox` send blocks as uvarints, and introduced chunk form 2.
Chunks are now written in form 3; saves and blueprints in forms 1 and 2
still load. Protocol 9 added `Size` to `PlacePiece` and `BreakPiece`
(the 1/4 and 1/2 brushes), brushes up to 8 blocks, and travel to the
training grounds and the workshop from anywhere; bodies now stand on
small cubes one by one. Every game and server must update. Protocol 8
added the Workshop world (`Travel` and
`Entered` with world 2), each player's own place to build, and blueprints: `SaveBlueprint`,
`LoadBlueprint`, `Stamp` and `Blueprint`. It also added `PlacePiece` and `BreakPiece`: small cubes,
1/8 of a block, added or taken. The server checks them against the land
and the players' bodies as it does `Place`. Protocol 7 (#243) added the combo time to `Strike` and
`Blow`: `At`, the time in ms on the combo's clock at which the step
starts. The combo step is now 0 (slash down), 1 (slash up) or 2 (the
shield finisher). The server lands a step's hit at the step's moment on
the combo's clock (`combo.slash_back_hit_ms` and
`combo.finisher_hit_ms` of `movement/fluidity.json`, or the slash's hit
for step 0), counted from `At`. An `At` before the combo's start counts
as 0, and one after the hit lands it at once. A step that starts late,
after a click after the split, so lands sooner after its `Strike`.
Slash up has the slash's harm, reach and shape. The finisher has the
`finisher` block's harm and its rectangle, 3 blocks long and 3 wide, and
it carves nothing yet. Other games play the step on the same clip and
clock. The server still judges a blow from where the player stands at
the hit, facing the yaw of its `Strike`. 0.5.4 needs every game and
server to update. Protocol 6 (#235) added the combo step to `Strike`
and `Blow`, and the aim to `Moved` and `Player`: the server stores the
aim and passes it on. In fighting mode it is the way
the player's camera looks (#284), and otherwise the way the body faces; other
games turn that player's upper body toward it. Protocol 5 added the seed that makes every game show the
same debris from a blow, and the carving of the training grounds' floor
(`Carved` and `Healed`), and the dodge roll that cancels a blow before
its hit (`Roll` from a game, `BlowCancelled` to the others): the server
lands nothing for a cancelled blow, so it harms and carves nothing.
The server also sends `BlowCancelled` when a player puts the weapon
away, or goes down in Sparring, before a blow's hit (#246). That needed
no new protocol: games of protocol 7 already end the blow on it.
Protocol 4 added Sparring. A game with another
protocol is refused when it joins, with "the game and the server are
different versions: update both".

1. Stop the server: Ctrl-C in its window. It saves the world.
2. Get the newest `emberkeep-server` for the computer: from the
   [newest release](https://github.com/TysonLabs/emberkeep/releases/latest),
   or from the launcher's folder, in `versions/<newest>/`, on a computer
   where the launcher has run.
3. Start it again with the same `-dir`. The saved world is loaded.

A game that is newer than the server is told "the server is older than
this game", and is not let in until the server is updated.

A server hosted from the launcher needs none of these steps. The launcher
gets the new server program, and copies the world before the new version
opens it: see "A copy before each new version".

## Join it

On each player's computer:

```sh
./bin/emberkeep -join 192.168.1.20 -name Ann
```

- `-join` is the address the server printed. The port may be left out when
  it is 27400.
- `-name` is what the other players see.
- `-password` is needed if the server has one.

The first time, the game makes the player's key and saves it as
`player.key` in the `Emberkeep` folder (`%AppData%\Emberkeep` on Windows,
`~/Library/Application Support/Emberkeep` on a Mac). **That file is the
player.** Copy it to another computer to be the same player there. Keep a
copy: if it is lost, the server no longer knows whose land it was.

Two people on one computer each need a key of their own: start the game
with `-key` and a file for each.

What a player sees of the others: where they stand and walk, and every
block they place or break, as it happens. Every player looks the same for
now, and no names are shown above them; the top left of the screen lists
who is here.

In the training grounds, hits carve the top of the floor: every player
there sees the same carves, and a player who arrives later sees those
already made. The floor grows back by itself and is never saved. At most
20 carves a second, about 4 KB, are sent to the players there. See
"Carving" in the [architecture](architecture.md).

## Who the players are

A player is known by a key that their game makes the first time it runs,
not by their name. A player who changes their name keeps their land. See
"Server and client" in the [architecture](architecture.md).

- The first time a player joins, they get the next hexagon of land that has
  no owner. It is theirs for good.
- Two players may not use the same name at once.
- When every place is taken, a new player is refused. Players who have
  land can always come back.

**More places.** Stop the server and start it with a bigger `-capacity`.
The land for the new places is added at that start, which takes some
seconds for each. Nothing that was built is lost. A smaller capacity takes
no land away.

## The saved world

The world is one file, `world.emberkeep`, in the server's folder.

- It is saved every minute if something changed, and when the server is
  stopped.
- A save is written under another name and put in place in one step. A
  power cut during a save leaves the file that was there.
- The file from the save before is kept as `world.emberkeep.bak`.
- It holds the time of day (#400), so the land goes on at the same hour
  after a restart.
- It holds each player's blueprints, with their names, what each player
  has built in their workshop, and each player's own painted blocks (My
  Blocks), each player's build bar, and each keeper's Season 1 progress:
  keeper and weapon levels, XP, Twists and mastery (#322, #477), and each
  keeper's gear: what they wear, their backpack, materials, ember
  essence, fragments and embers (#323), and the dungeons each keeper has
  cleared and the challenges they have done (#324), and whether their
  hearth holds the Spring Ember (#325, inside the same record, so the
  file is still form 8; a record saved before reads as not upgraded).
  From form 19 (#461) it also holds each keeper's journal of the quests,
  what they found of the Codex and their made looks, and who in the world
  found each mix and Echo first ([Quests: the formats](quests.md#what-is-saved)).
  The file is form 25: it adds the lit waystones, the best time against each boss, how far each
  keeper's arrival is, and which doors are open. No feature changes these yet. A build bar in it may
  hold the blocks of the Keep and the zones and the Keep's free pieces (#637). From form 24 on (#604) a keeper's gear is in ten slots, with tiers, perks,
  the zones' materials and what is on their armour stands; loot that lay on the ground is in their
  pack. If the kit already holds 2000 pieces, further ground loot is broken down instead.
  From form 23 (#549) it says which layout of the hexagons the world has,
  and the stage of its Home Keep ([The Home layout](world_hex_map.md#the-home-layout-in-the-code)). From form 22 (#567) it says which zones have land in the world,
  and where ([The Bubbling Bog](bog.md#which-worlds-have-it)). From form 21 (#472) a journal says where a keeper built what a
  quest asked for. From form 20 (#469) a keeper's record has all sixteen weapon types. Form 18 (#459) brought the land in fine detail, with blocks of
  several materials and the small things players put on their builds, the
  water still to flow, the time of day, the Keep's Rev, its open secret
  doors, and each keeper's keys, finds and ledger.
- **This server opens worlds of form 18 to 25, and every later version opens
  them too** (#441). It upgrades an older one as it loads, with everything
  in it kept, and first copies the file as it was to
  `world.emberkeep.bak-form18` (`19`, `20`) beside it, once.
  When a world's Keep is not this version's, the server makes the Heart
  again with this version's Keep as it starts, and saves the world at once.
  Nobody can build in the Heart, so nothing is lost; a keeper who stood in
  the Heart is moved to beside their own hearth.
- **A world saved by an older Emberkeep is not opened**, one of 1.0 too
  (forms 1 to 17). The world is now built in fine detail, and an older one
  cannot become it. The server does not start, says so, and leaves
  `world.emberkeep` and its `.bak` as they are. Start a new world: in the
  launcher, make a New world on Worlds; for `emberkeep-server`, move
  `world.emberkeep` and `world.emberkeep.bak` out of its folder and start
  it again. The Emberkeep that saved the old files still opens them.
- **A world saved by a newer Emberkeep is not opened.** The server does
  not start, says to update Emberkeep, and leaves the file as it is. Do
  not go back to an older version with a world a newer one has saved:
  use the `.bak-formN` copy, or the launcher's copy from before the
  update.
- **To back up:** copy `world.emberkeep` anywhere, at any time.
- **To go back:** stop the server, put a copy in place of
  `world.emberkeep`, and start it.

Dungeon runs are never saved. Each run is a small world of its own, made
when a keeper starts it and dropped when the last keeper leaves it.
Several can go on at once. A keeper in a run when the server stops comes
back on their land, where they left it.

If `world.emberkeep` cannot be read, the server does not start, and does
not make a new world over it. It names the `.bak` file to use.

### A copy before each new version (the launcher)

When the launcher opens your world with a version that has not opened it
before (HOST A GAME or PLAY), it copies the world first.

- The copy is a folder in the launcher's folder:
  `backups/world-<date>-<time>-before-<version>`. The date and time are
  UTC. It holds `world.emberkeep` and `world.emberkeep.bak`.
- If the copy cannot be made, the world is not opened and the launcher
  says why. Free room on the disk, then try again.
- A server program that you run by hand makes no such copy. Copy
  `world.emberkeep` yourself before you update it.

### WORLD BACKUPS: see the copies and put one back (the launcher)

**BACKUPS** under the chosen world on **Worlds** lists that world's
copies, the newest first. Each world
has its own copies: the first world's are in `backups`, another world's in
`worlds/<id>/backups`. Each line says when the copy was made
and why:

| The line says | The copy was made |
|---|---|
| before version x.y.z | by itself, before that version first opened the world |
| you made it | when you pressed BACK UP NOW |
| before a copy was put back | by itself, before a restore |

- **BACK UP NOW** copies the world as it is. It works while you play.
- **PUT BACK** restores a copy:
  1. Close the game and stop the server.
  2. Press PUT BACK on the line of the copy.
  3. Press YES, PUT IT BACK.
- The world as it is now is copied first, so a restore can be undone: put
  back the copy that says "before a copy was put back".
- The copy that is put back stays in the list.
- PUT BACK is off while the game or your server has that world open, and
  while any other server runs on this computer. The screen says what to
  stop. A world that is not open can be put back while you host another.
- The launcher keeps the 5 newest copies made before a version, and the 5
  newest of the other two kinds. Older ones are removed.
- The screen lists the 5 newest copies. OPEN FOLDER shows all of them.

## The log

The server prints what happens and keeps the same lines in
`logs/server.log` in the world's folder: each join with the address it
came from, each connection turned away with the reason, each leave, each
save, and once a minute how busy it was. The logs of the five runs before
are kept beside it. [Logs](logs.md) lists every line and what is never
written.

## Players outside your home

Players on the same network join at the address the server prints. The
launcher finds only games that a launcher hosts, not a server run by hand. For
players elsewhere, the home router must send port 27400 (TCP) to the
computer that runs the server, and those players join at the home's public
address. Set a password if you do this.

**What a password does and does not do.** Nobody joins without it, and it
is never sent over the network: the game proves it knows the password. But
the connection is not encrypted. Someone who can read the traffic between
a player and the server can see what is built. They cannot join as a
player, and cannot work out the password from what they see, even a short
one. Someone who can also change the traffic on its way could: for a
server on the open internet, use a long password.

## What the server does not do yet

- Hand a player's land to a new key, for a player who lost their key file.
- Remove a player, or give their land to someone else.
- Show Sparring in the game. The server runs Sparring runs in the training
  grounds: waves, creatures that move and attack, player health, downed
  and up, clean dodges and embers (see "Sparring" in the
  [game design](design.md)). The bonus wave is off: there is no option
  for it yet.
