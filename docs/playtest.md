# Playtesting

How playtesters report what they see, and what to try in the current build.

## Reporting

- Open a new issue on GitHub and choose **Playtest report**. The form asks
  for the version (at the bottom of the launcher), the kind of thing,
  the computer and whether Reduced motion is on.
- One thing per report. A picture or a short video helps most; a phone
  photo of the screen is fine.
- When the game stopped or misbehaved, attach the log too: see "Where the logs
  are" in [Logs](logs.md).
- Reports get the `playtest` label. Engineering and design sort them, and
  ask on the issue if they need more.
- To catch a moment as you play, turn on Playtest marks in Settings and press F9 (after
  2.8.0): the game keeps a picture and your note on your computer. See
  [the playtest journal](playtest-journal.md).

## What to try in 2.11.0

2.11.0 is protocol 37 and save form 25: it does not play with 2.10.0. Every game
and server must update. A world of 2.10.0 opens in it, and still opens in 2.10.0 after.

- **Packs notice you, and give up (#670).** `make playtest SCENE="loot"` starts beside a goblin pack. Walk up to it: a
  cream "!" shows over those that saw you, one calls out, and they come a moment later. Do you see it in time to step back?
  Then run away. They must turn round, shimmer white, run home and be whole. Do they give up too soon, or too late?
  Sneak up behind a wall, sprint past at a distance, and shoot one with a bow: do only those near it come?
- **Bosses fight in combos (#635).** `make playtest SCENE="mossy_ruin_golem"`, then `ashen_dread_knight` and
  `old_rootmother`. Watch without hitting first. Can a child say what comes next? Does the slam that waits catch a roll
  that came too early, and is that fair? Is it plain when to hit back, and when to stop? At half its health the boss
  roars: did you see that the fight changed?
- **A boss's arena shuts (#670).** `make playtest SCENE="crystal_troll"`: walk to him. A low white mist closes round the
  ring as he sees you, and his bar shows at the top. Do you see that you cannot walk out? Try to roll and leap over it.
  Then lose. You must be up just outside after 3 seconds, and he must be whole. Is that quick enough to try again at once?
  With a friend: let one walk in late, and let one stay outside and shoot. Is it clear that the arrow does nothing?
- **Block and parry (#635).** `make playtest SCENE="crystal_troll"` with the Sword & Shield. Hold the right mouse
  button: is half the harm worth the slow walk? Raise the shield just before a claw lands: can a child do it in a few
  tries, and is it clear that it worked? Tap fast: does it feel fair that only the first tap parries?
- **Health Potions (#670).** `make playtest SCENE="health_potions"`: press Q to drink. Is Q easy to find in a fight, and
  do you miss it for running to the side? Do you see the blue drops?
  In `crystal_troll`: does he leave some at each mark of his bar?
- **One view (#641).** First person is gone. Stand with your back to a wall, go into a dungeon and run through a
  door: does the picture stay calm? Up against a
  wall your keeper fades: is that right?
- **A broken guard (#639).** Hit a big creature again and again. Is it plain when it stands dazed, and when that ends?

## What to try in 2.10.0

2.10.0 is protocol 36 and save form 25: it does not play with 2.9.0. Every game
and server must update. Worlds of 2.6.0 to 2.9.0 open in it, but a world that was opened
in it does not open in 2.9.0 again. Try a copy of a world.

- **Your world is as you left it.** Open a world of 2.9.0. Are your builds, your keeper and
  your gear all there, and is your build bar as it was?
- **The Build Library (#637).** On your own land press B, then X. Place a giant throne from the Keep tab and a
  glowing cap from the Bog tab, and turn a chair with R. One click on a picture puts the thing in your hand
  and closes the Library: is that good, or in the way?
- **Your friends at a glance (#609).** On one server, make a party on the Dungeons page (Invite friends, Join). Each
  friend has a bar at the top left with their health, in the open world too. Turn away from one: does the arrow at the
  edge of the screen lead you back? Let one be knocked out, and let one go into a dungeon alone.
- **Three signs (#609).** In a party press the comma key, then 1, 2 or 3: Follow me!, Look here! and Need heal!. Can
  you tell the three apart by shape and by ear? Is comma easy to reach? Is a wait of 3 seconds right, and 6 seconds to
  see a sign?
- **Waystones (#633).** Walk to the one in the meadow. Does its ember light, and does Fast Travel on the Map bring you
  back? Run or roll the moment you arrive: do your friends still see you move?
- **Friendly duels (#635).** On the sand of the training grounds, press Tab, Sparring, and ask a friend. Is the round of
  90 seconds right, and does nobody get hurt outside the duel?
- **A Heroic boss (#635).** `make playtest SCENE="heroic_crystal_troll"` starts before the banner. Is it a dare, or unfair?
- **New moves (#606).** Hold the Bow for a power shot, and use Volley. Click with the Fire Staff, then press 1 for Arcane
  Nova. Is your bar as you chose it?
- **The first weapon (#609).** Join as a new keeper. Can a child find the rack by the Hearth and choose?
- **To your friends at once (#609).** In a party, press M, click a friend and press Warp. Then let one player join late:
  does the box "Warp to Party" come, and is Backspace a good key? Try it while your friend swims, stands on a roof,
  fights or is knocked out. You must never land in a wall, a creature or a danger mark.
- **A fight that grows with you (#609).** Start on a pack or a boss alone, and let friends come and go. Its health bar
  must not jump, and nobody may heal or weaken it by a walk out and in. Is it too hard for one when the
  others have left? Harm does not grow.

One person can try what needs two keepers on one computer: start a server and two games in windows, each with its own key.

```sh
./bin/emberkeep-server -dir /tmp/two-keepers
./bin/emberkeep -join localhost -name Ann -key /tmp/ann.key
./bin/emberkeep -join localhost -name Bo -key /tmp/bo.key
```

## What to try in 2.9.0

2.9.0 is protocol 35: it does not play with 2.8.1. Every game and server must
update. Worlds of 2.6.0 to 2.8.1 open in it, but a world that was opened in it does not
open in 2.8.1 again.

- **Your old gear (#604).** Open a world of 2.8.0 and press P. Is every piece still
  there, and is your Power no lower? Each Sword & Shield now has a shield of its own.
- **Loot on the ground (#604).** Win a fight and pick up what drops. Leave one piece,
  quit, and open the world again: the piece must be in your pack.
- **A short way in (#604).** `make playtest SCENE="loot"` starts beside a goblin pack in tiered gear, with pieces to
  wear and to salvage. Can you tell which piece is better, and what salvage gives?
- **Armour stands (#604).** Put one on your land and dress it. Does a friend see it, and
  is it still dressed after you open the world again?

## What to try in 2.8.0

2.8.0 is protocol 34: it does not play with 2.7.0. Every game and server must
update. Worlds of 2.6.0 and 2.7.0 open in it, but a world that was opened in 2.8.0
does not open in 2.7.0 again. The new land is only in a **new** world.

### Try this before the release

Ten minutes for one person on a Windows PC, with a second computer for the last
step. Nobody has done this yet. Stop and report the first step that fails.

1. **Install.** Start the launcher and press UPDATE, or download it on a PC that never
   had it. Does the game start, with a sky that is not black (#539)?
2. **Open an old world**, one of 2.7.0. Are your builds, your keeper, your level and
   your gear as you left them? Is the giant Keep still there?
3. **Make a new world** in Worlds. Do you come in on your own land, near the ruined Home
   Keep? Press M: can you see five places with names and levels?
4. **Walk to the meadow**, south of the Home Keep, along the lanterns. Does the
   picture stay smooth, and can you walk all the way with no jump you cannot make?
5. **Beat a pack** in the meadow. Do the creatures come when you come near? Does the
   XP come when the last one falls? Go away for two minutes: is the pack back?
6. **Do one quest step with sound on.** Do you hear the voice, and do its words
   fit the place you are sent to?
7. **Join from a second computer** that has 2.8.0. Host the new world. Does the game
   show up in Friends, does JOIN work, and do both see the same pack?

### Then, with the family

- **The Home Keep (#549).** Beat the Flooded Root Cellar. Does the Home Keep change for
  everyone, and does the gold banner say so? Does the family want to build the rest?
- **The five zones (#549).** Go from the meadow to the crags, the bog, the Amberwood and
  the mountain. Is each one right for the levels on the Map? Where is a pack too hard
  for a child alone, or too easy for four?
- **Packs (#567).** Is it clear that the XP waits for the last creature? Do packs come
  back too soon, or too late?
- **The bosses.** Fight the Crystal Troll, the Three-Headed Barf Hound and the Elder
  Owlbear. Can you see each attack before it lands?
- **How long a level takes.** Write down your level after each hour. Does it feel like an
  adventure, or like work?
- **The Map (#546).** Drag it, zoom, and press Center on Me. Can a child find the way
  to the next quest with it?
- **The quests' words (#549).** Listen to the lines in a new world. Is there one that
  speaks of a place that is not there, or that sounds wrong?
- **Daily bounties (#549).** Take one from the board in the Home Keep. Can you find its
  creatures?
- **My Blocks on a turntable (#537).** Can a child paint all the sides of a block?
- **Read answers to me (#560).** Turn it on in Settings, Reading. Can a child who does
  not read choose an answer alone?

## What to try in 2.7.0

2.7.0 is protocol 32, the same as 2.6.0. Worlds and settings of 2.6.0 open in it.
Update every computer all the same, so that everyone sees the same screens.

- **Find a game at home (#554).** Host on one computer. Open Friends on another
  on the same network. Does "Dad's game" come up by itself, and does JOIN work,
  with and without a password? Say yes if Windows or macOS asks about the network.
  Press STOP HOSTING: the card must go away.
- **The launcher's new look (#547).** Can a child find PLAY, Friends and Worlds
  without help? Try a new name and picture, and a second world.
- **Updates while it is open (#547).** Leave the launcher open. When a version comes
  out, PLAY becomes UPDATE. Press it. Does the launcher come back by itself?
- **Full screen (#547).** Start the game, press Alt-Tab and come back, then F11 twice.
  Quit and start again: it must open as you left it.
- **The loading screen (#550).** Start, join a friend, and travel to a dungeon and back.
  Do you ever come into a land that is not there yet? Does the bar ever stop?
- **The Map (#548).** Press M on the land. Find your hearth, a friend and your quest.
  Is anything missing that the small map had?
- **The new screen (#551).** Can a child find the quest line, their health and the
  five buttons? Try every menu, and UI size small and extra large.
- **The sky (#539).** Is it black at the start on Windows? Send `game.log`.

## What to try in 2.6.0

2.6.0 is protocol 32: it does not play with 1.0.0. Every game and
server must update.

**A new world is needed.** 2.6.0 cannot open a world of 1.0.0 or older. It says
so, and leaves the old files as they are. In the launcher, make a New world on
Worlds. See [2.0.0](#what-to-try-in-200) for a server run by hand.

**2.0 to 2.5 were never published.** All that is in them comes with 2.6.0, so
their lists below are part of what to try. Where a list names an older key or
place, this one is right.

- **Shots go to the reticule (#505).** Shoot up at something on a tower, down
  from a wall, and level. Try each weapon that
  shoots. Does the shot go where you looked? Does the small help toward an enemy
  still help a young player, and does it ever pull a shot off what you aimed at?
- **Shapes lie on the ground (#506).** Aim a skill over a step, up a hill and at
  the edge of a pit. Is it clear what it will reach?
- **F does things, Tab opens the Guide (#507).** Talk to Pip, open a chest and pull a
  lever with F. Does the hint above the bar name the right thing? Does anyone still
  press Tab?
- **Space goes on in a talk (#500).** Press it twice fast. Do you miss a line?
- **Read slowly in a fight (#501).** Let a talk of a quest stay open. The creatures
  must wait for you.
- **One place for a quest (#503).** All of it is at the top right: one line, and what it needs under it. Does
  a child look there without being told?
- **The gold trail (#502).** It must stay while you follow a quest. Turn it off and on
  with the dot key, and track another quest in the Guide, Quests.
- **Voices (#499).** The people of the Keep say their lines aloud. Is anyone hard to
  understand, or too loud? The Voices slider is in Settings, Sound.
- **The hedgehog and the fox (#504).** Look near your hearth early in the
  morning and at dusk. Walk up to a hedgehog: it rolls into a ball. Stand
  still: it peeks out and goes on. Some have little ones behind them in a
  row. A fox sits and looks at you, and leaps on nothing in the grass; run
  at it, and it runs off, sits down and looks back. Tell us if ten minutes
  pass and you see neither, or if there are too many.
- **Numbers that changed:** Big Wind-Up, Back in Stock, Sticky Jam, Giant
  Marble, Help from a Friend and Snowball Effect ([Balance](balance.md)).

## What to try in 2.5.0

2.5.0 is protocol 31: it does not play with 2.4.0. Every game and server must
update. Worlds of 2.0.0 and later open in it and carry forward. An older game
does not open a world that 2.5.0 has saved, so the server keeps the file as it was
beside it (`world.emberkeep.bak-form20`).

For an evening with children and adults, take the one-page
[playtest for a family](playtest-family.md).

- **Play the first quests with a new keeper.** They give far less XP than in 2.4.0
  (1010 for the first 17, was 4640). Does a level still come often enough? Is there
  a time when you do not know what makes you stronger?
- **Take the weapon you like least into a dungeon.** The robots say that each does
  its job as well as its family's first ([Balance](balance.md)). Do you agree?
  Changed: Big Wind-Up, Up You Go, Leapfrog, Static Socks, Grand Parade, Sticky Jam, and all
  of the Herb Satchel's Twists but One for the Road.

Eight quests end the story, and this version offers them all.

- **Room for One More** ([what a keeper builds](quests.md#what-a-keeper-builds)). Build the playhouse, the window boxes and
  the large chair in your own way: a hut of dirt, a cave, a tree house, something of small cubes. Does each picture under the
  objective fill as you expect? If one stays grey, tell us what you built, with a picture of it.
- **Watch each scene at your own house.** Does the Child come in, and does it stand in a wall? Is the Gardener clear of what
  you built? Is the Captain's chair large enough? Take the house down before the scene and go back to it.
- **Build with what they give**: the Library's group Gifts. Put your keepsakes on the trophy stand. Is the Captain in the chair on some evening?
- **Follow the wool** (Who Took the Blankets?). Can a child who does not read follow
  the red thread to the well, and the ball down it? Hold the key on a tangled newt.
  Ask the giants in any order. Which excuse is the silliest?
- **Walk over the roofs** (The Careful Scratches). Jump on the washing, slide down the roof, and
  fall off on purpose. Are you back at the last lamp at once? Where did you not see the next one?
- **Try what you got.** Look at your cape from behind, and at a friend's. Use the high
  lantern at the foot of the great stair, and the one up on the wall.
- **The Lullaby** (`-quest the_lullaby`). Ask the giants in any order. Can a child see who sings, with the sound off? Does the hum
  from the well frighten anybody? It must not.
- **The Warm Thing Under the Mountain** (`-quest the_warm_thing`). Let a child play it with the text covered. At the dragon's arms: do they say "egg"?
  Tap on the egg three times, and wait. Run past the dragon once.
- **A Seat at the Table** (`-quest seat_at_the_table`). Who sits there? Find what your own quests put on the table. Sit down in your chair, then
  look for it by day in the Great Hall, and for your friend's. The lantern by the great stair takes you up to supper again.

## What to try in 2.4.0

2.4.0 is protocol 30: it does not play with 2.2.0 or 2.3.0. Every game and
server must update. Worlds of 2.0.0 and later open in it and carry forward.
An older game does not open a world that 2.4.0 has saved, so the server keeps the
file as it was beside it (`world.emberkeep.bak-form19`).

- **Try a new weapon.** In the training grounds open Weapons and pick "Try it
  here!" on a locked one: Great Axe, Spear, Twin Daggers, Crossbow, Throwing
  Axes, Sling, Frost Staff, Storm Rod, Stone Wand, Warding Bell, War Drum. Do you hear each skill begin, hit and end? Is one too loud?
- **Pick its Twists.** Open Talents & Abilities. Every weapon you have is in the
  list on the left. Can you find yours at once?
- **Find a new mix.** Ten are made with the later weapons, twenty in all. Ask the
  straw keepers of the training grounds, alone, or bring a friend.
- **Wake the giants, and do the six Odd Jobs** ([Quests](quests.md)). Can a child who does not read
  follow the gold mark through one? Where did you stop and look about? Play the
  parade with the drum by hand, and quests with a friend.

## What to try in 2.3.0

2.3.0 is protocol 29, as 2.2.0. Update every game and server all the same: an
older one does not know the mixes. Worlds of 2.0.0 and later open in it and
carry forward.

- **Mix two skills.** Put a Burning Ground down and have a friend shoot an
  arrow through it. There are ten mixes. Alone, ask the straw keepers of
  the training grounds (Tab). Do you know by its look and its sound that it
  worked? Can you still see where an enemy will hit?
- **Follow a hint.** Open the Codex, Mixes. Black pictures get their colours as
  you see each half. Can a 6-year-old find a mix from its riddle?
- **Call the Old Keeper.** Fight in a dungeon until the lantern by your health
  is full, then hold G. Each pane has a note. Try it alone and with friends,
  and have one friend join late. Can you always see where an enemy will hit?
  Is he warm, and never scary? Does the lantern fill too fast or too slowly?
- **Lesson five.** Do the four jobs and hold G by the old lantern. Do you
  understand that this is the same lantern as in a fight?
- **Learn an Echo.** Dodge a creature's move three times in one run, then win.
  Press Y at home. Let a friend press Y too, and do it together. Which one
  makes you laugh? Is any sound too loud, or not silly enough?
- **Join late.** Come while the Old Keeper is there. You must hear nothing
  that was over before you came.

## What to try in 2.2.0

2.2.0 is protocol 29: it does not play with 2.0.0 or 2.1.0. Every game and
server must update. Worlds made in 2.0.0 and 2.1.0 open in it and carry
forward, with every keeper, weapon, build and chest. 2.1.0 does not open
a world that 2.2.0 has saved, so the server keeps the file as it was beside it
(`world.emberkeep.bak-form18`).

- **A new keeper.** Make a new keeper and stand by the hearth. Pip wakes and
  shows four pictures. Can a 6-year-old pick one and do the lesson with no
  help? Do all four, then the fifth with Pip. "I know all this!" gives the four
  weapons at once.
- **The Very Polite Weeds.** After the lessons, take the Gardener's quest and
  follow the gold mark. It gives the Herb Satchel: a teapot, a sip, a smelly
  jar, a hug and a flower. Is any step hard to understand?
- **Pick a Twist.** At weapon levels 3, 5, 7 and 9, open Talents & Abilities
  and pick one of two pictures. At level 10, pick the mastery. Do you see and
  hear what is different? Old perks give you a free new pick.
- **A friend's Twist.** Use the same Twist side by side. Your own is brighter.
  When an enemy winds up, can you still see its red shape under it all?
- **Listen to a quest.** A step done, a thing picked up, a talk, a brazier that
  catches and the end of a quest each have a sound. Is any too loud, or does
  one come too often?
- **Use a charm.** Wear a keepsake with a button and press O. Your friends
  hear the boo, the hum and the whistle from where you are.
- **Join late.** Join a friend who is in the middle of a fight. You must not
  hear anything that was over before you came.

## What to try in 2.1.0

2.1.0 is protocol 28, as 2.0.0: it plays with 2.0.0, and worlds made in
2.0.0 open in it. The game has sound now. Nobody talks yet.

- **The Sound page.** Press Esc, open Settings, then Sound. Move each slider
  and listen. Is anything too loud or too quiet at the start?
- **Walk to the bell.** Walk from your hearth to the Keep and listen on the
  way. Be there at 6:00 or 18:00, when the bell rings. Can you tell where
  you are with your eyes closed?
- **A run in the training grounds.** A clean dodge has its own bright sound,
  and every third one a longer one. Each wave starts and ends with a sound.
- **Watch a friend's skills.** Each skill of the four weapons has its own body
  movement and its own effect. Let a friend use them one by one. Can you
  name each skill with no words on the screen? Then try them yourself.
- **Raise Shield.** The shield stays up for as long as it protects you.

## What to try in 2.0.0

2.0.0 is protocol 28 (#459, players build in fine detail): it does
not play with 1.0.0. Every game and server must update.

**A new world is needed.** 2.0.0 cannot open a world saved by 1.0.0
or older: the world is now built in fine detail. The server says so, stops,
and leaves the old files as they are. In the launcher, make a New world on
Worlds; for `emberkeep-server`, move `world.emberkeep` and
`world.emberkeep.bak` out of its folder. Keep the old files if you want
them: 1.0.0 still opens them. Worlds made in 2.0.0 carry forward
from then on.

- **Mix materials in one block.** Take a small brush (T), build with planks,
  then put brick beside them in the same block. Look at it close and from
  far. Save it as a blueprint and stamp it turned.
- **Put a lamp on your house.** Press X, open Furniture and click a
  lantern. Point at a wall and right click. Try a sign over a door (R turns
  it), a barrel, and a lamp on the barrel. Left click takes one away: does
  the wall ever break? Can a 6-year-old do it with no help?
- **Paint a wall.** Hold N and right click with brick in hand. Try the 1/8
  brush too. The shape must stay as it was.
- **Undo on your land.** Ctrl+Z takes back each click, Ctrl+Y does it again.
- **Undo from half a block.** In the workshop, stand on a block with its top
  half chipped off and press Ctrl+Z, or use Mirror and Fill. They work now.
  When a block would come into you, the game says to step out of the way.

## What to try in 1.0.0

1.0.0 is protocol 27 (#443 added the Keep's ward banner, #444 its secrets, #451 its chests and bounties): it does not play with 0.8.6. Every game and server must update.

**A new world is needed.** 1.0.0 cannot open a world saved by 0.8.6 or
older: the Heart is now where the first players' land was. The server
says so and stops. In the launcher, make a New world on Worlds; for
`emberkeep-server`, move `world.emberkeep` and `world.emberkeep.bak` out
of its folder. Keep the old files if you want them: 0.8.6 still opens
them.

**Worlds carry forward** (#441), but not into 2.0.0 (see above).
A world opens in later versions: the server upgrades it as it loads and
keeps the file as it was beside it (`world.emberkeep.bak-form16`, for
example). When the Keep changes, only the Heart is made again; your land,
builds, blueprints, chests and keeper are as you left them. Report any
world that does not open after an update, or anything on your land that
changed. A world saved by a newer version is not opened by an older one:
the server says to update.

A taller world with smaller hexagons and a big Heart (#368).

- **Smaller land.** Your hexagon is a quarter of what it was: 1.25 acres,
  76 m across. Tell us if it feels too small or just right.
- **A big Heart.** The middle of the world is now the Heart: 37 small
  hexagons, about 535 m across, where the Keep will stand. Nobody can
  build or dig in it. Your land is in the ring round it; the first
  player's is straight south. Walk your
  road in to the Rim Road, the paved ring road inside the Heart, and
  follow it round to the Keep's Causeway on the south side. Report a road
  that stops, a step you cannot walk up, or a road through water.
- **Taller.** The world is 256 m tall and 896 m across. The land stands
  about 96 m up on solid rock, with about 160 m of sky over it. Fog lies
  in the ring past the players' land.
- **Dig deep.** In your own hexagon, dig down: under 3 m of soil there is
  stone, about 96 m of it. Report anything odd at the bottom, at the
  edge of the land, or on the Map (M).
- **Caverns.** Look for a wide hole with standing boulders by it in your
  hexagon, most often on the side away from the Heart, and walk down it. It leads to a great cavern
  with a lake, waterfalls and glowing ember ore. Report a way in you cannot
  walk back up, water that hangs in the air or spills, a cave that is
  pitch black, a hole under a road or a hearth, or a cavern that ends in a
  flat wall.
- **Same speed.** Joining, loading and frame rate should feel as before.
  Report a slower start or lower frame rate, with your computer.
- **Less to send when you join (#423).** The land is sent in about a
  third fewer bytes. Join a server over Wi-Fi and report a join that
  takes longer than before, or land that comes in wrong.
- **The Keep's first stone (#383).** Look from your land towards the
  Heart: a 60 m cliff of plain stone rises in its middle, and on it stand
  the giants' Keep: the curtain wall, six corner towers, the gatehouse,
  the Great Hall and the Spire, its top 160 m over the land. Nobody can
  build on it or break it.
  A world saved before gets it when the server starts. Report how big it
  feels from your land, a slower start, or a lower frame rate looking at
  it.
- **Climb to the Keep (#419).** Walk your road in: it climbs a low ridge,
  the Rise, and the Keep appears over the trees. Go round the Rim Road to
  the south. Cross the Causeway over the misty Chasm between the two
  giant guardians, then climb the cliff on the road east or west, through
  three gatehouses, to the great gate. Inside, climb the stairs through
  the middle ward and the citadel to the Great Hall's door. The Heart's
  hearth burns in the yard inside the gate. Report a step you cannot walk
  up, a place you get stuck, or a fall into the Chasm you cannot get out
  of (Tab, then Go home, takes you back). Tell us how it feels the first
  time the Keep appears.
- **The Keep's own stone (#420).** The Keep is built of its own blocks:
  dark grey cut stone, slate and red tile roofs on tall cones with small
  turrets, ivy low on the walls, banners, iron gates and flagstone
  floors. The Crag is now a mountain of rock with spurs, overhangs,
  ledges and seams of glowing ember, rocks and trees on its edge, and
  three waterfalls into the misty Chasm. Look at it at night: lit windows glow in every tower, lanterns
  line the roads up, and embers burn in the Spire's crown. Report a part
  that looks wrong, a place it looks plain, or a lower frame rate near it.
- **The Keep is alive (#432).** Look up at the Spire and the big towers:
  flocks of dark birds circle them and never land. Be near the Keep at
  6:00 or 18:00 on the clock: the bell tolls and the birds wheel wider and
  higher. Watch the banners on the towers move in the wind. Go into the
  Great Hall by day and see the sun's beams through its windows. Look
  down into the Chasm where the three waterfalls land: spray rises from
  each. Report a bird inside a wall, a beam in the wrong place, banners
  that tear apart, or a lower frame rate near the Keep.
- **The Keep on the horizon and the Heartfire (#431).** Stand on your own
  land and look towards the Heart. By day the Keep stands on the horizon
  with its pointed roofs, turrets and banners, softened by the blue haze
  of distance like the land round it. On top of the Spire the Heartfire
  burns, with grey smoke rising by day. At night the Keep's windows glow
  from far away, the Heartfire is the brightest thing in the world, and a
  faint column of light rises from it into the sky; the Keep stands
  clearer on the night sky than the land. Report a dark or flat-looking
  Keep by day, a plot from
  which you cannot see the Keep or the Heartfire's glow, a seam or a jump
  in the Keep as you walk towards it, or a lower frame rate on your land.

- **Monsters in the Keep's wards (#443).** From the Hearthyard walk
  west or east along the ground inside the curtain: the Garden Ward
  (levels 1 to 3) and the Barracks Ward (3 to 5). Creatures come out as
  you come near. Further north are the Library and Forge Wards (4 to 7);
  up the great stair, the Middle Ward (5 to 8); and on the citadel round
  the Great Hall, the Spire Court (8 to 10). Fight them in fighting mode
  as in a dungeon. Fall alone and you wait in a blue bubble for 12 s, then
  get up on safe ground near by; with a friend, stand by their bubble for
  2 s to help them up. Check: you never get up beside the creatures that
  felled you, in water or in the air; no creature ever
  comes into the Hearthyard or climbs out of its ward; a fresh keeper
  finds the Spire Court far too strong; with friends, every attack's
  telegraph shows for everyone near. Report a creature stuck in a wall,
  one that walks in the air, a fall that sends you somewhere strange, or
  a lower frame rate in a ward.
- **Chests, drops and bounties in the Keep (#451).** Each ward has two
  chests on its ground, with a soft gold glow while they are yours to
  open. Stand beside one: the prompt says "F Open chest". F opens it,
  with XP and loot toasts; it then stays open for you ("Opened today")
  until 4:00 the next morning, while a friend still finds it shut. Ward
  creatures drop Ember Essence, materials and now and then a piece, for
  every keeper in the ward. In the Hearthyard, stand at the quest board:
  "F Bounties" opens the day's three bounties. Take one ("Take it!"),
  do it (its count shows at the right, under the quest line), and come back to press
  "Claim!". With a friend in your party near you, their defeats count for
  you too. Check: a family can reach weapon level 8 or 9 and an uncommon
  weapon by doing the Keep for two or three days; a chest never gives
  twice in a day; quitting and coming back keeps your bounties and opened
  chests. Report a chest in a wall or in the air, a bounty that does not
  count, or a reward that feels too small or too big.

- **The Hearthyard (#429).** Go in through the Keep's gate: the hearth,
  then a fountain with a giant holding up a brazier of embers, houses,
  an old oak, stalls and lamps, and the great stair of giant steps with
  small stairs at each side for keepers. Walk into one of the four
  arches in the wall either side of the stair: the prompt says "Enter"
  and the dungeon's name, and F opens its party page. Try the
  Elemental's Garden arch before and after you have cleared the other
  three. Come back at night. Report a part that looks wrong, a stair
  you cannot climb, an arch that does not offer its dungeon, or a lower
  frame rate in the yard.

- **Inside the Keep (#430).** Climb the great stair and the citadel's
  stair to the Great Hall: thrones, long tables, chandeliers and stained
  glass. Find the ward buildings on the middle ward (the barracks, the
  armoury, the library and the chapel). Climb a tower: the south-east and
  south-west corner towers and the middle ward's two south towers have
  stairs inside, and doors onto the wall-walks. Find the small doors
  either side of the great stair and walk the dark gallery with its
  cells. Report a stair you cannot climb, a place you get stuck, or a
  lower frame rate inside.
- **Secrets of the Keep (#444).** The Keep hides 12 rooms. A toast
  counts each one you find. Look for the
  tells: a wall of cracked stone, a lever under a blue banner or near a
  plain door, iron bars with a gold lock, mist drifting out of a wall.
  Stand close and press F: push the stone, pull the lever, take a gold
  key from its stone in a ward building, unlock the bars. Walk into a room
  to find it (a banner, 25 XP and a Codex entry). Play with a friend: you
  both see a door move and who moved it, and a lever will not shut a door
  on someone inside. Restart the server: open doors stay open, and your
  keys and finds stay yours. Report a secret you cannot reach, a tell you
  could not see, or a door that closed when it should not.

- **The caverns under the Keep (#433).** Walk down into the Chasm and
  find a lantern-lit tunnel on its north side, east or west of the
  north waterfall. Follow it into the great cavern: a lake far below a
  roof 64 m up, three white waterfalls pouring into it, rock arches
  across it, and the glowing Ember Root on its island. Look across: the
  far wall and the roof should show, by day and by night. Walk round the shore and over the causeway to the
  Root. Then find a well in the Hearthyard, by the east or the west orchard,
  and climb its stair down or up. Report a place you get stuck, a dark
  spot where you cannot see the way, water that spills, or a lower frame
  rate in the cavern.

Flowing water (#388). Report water that does something you did not
expect, a hole that does not fill, water that spills where it should not,
or the server slowing down while water runs.

- **Dig beside a pond.** On your land, dig a hole or a trench next to a
  pond: the water runs in and fills it, level with the pond, in a few
  seconds. A deeper hole fills a level at a time.
- **Cut a channel down a slope.** Dig a channel from a pond to lower
  ground: the water runs down it, falls over steps, and spreads out
  shallower until it stops, at most 7 blocks over flat ground.
- **Dam it.** Build blocks into the running water: they take its place,
  and the water past them dries up in a few seconds.
- **Swim.** Swim in flowing water as in a pond. Shallow flowing water only
  reaches your ankles.
- **Over the border.** Water runs onto a neighbour's land too. They can
  build over it.
- **Caverns.** The waterfalls in the caverns pour into their pools and
  stay as they are.

Wildlife (#387). Report where the land still feels empty, any animal
that looks wrong, stands in the air or inside a block, or is in your way,
and any drop in frame rate.

- **Look round.** Walk your land and the heart: rabbits and deer in the
  open, squirrels under trees, frogs by the ponds and fish in them, birds
  on trees, roofs and walls, butterflies over the grass. Now and then a
  flock crosses the sky.
- **Come close.** Walk slowly up to a rabbit: it lets you near. Sprint at
  it: it runs. Walk up to birds on a wall: they all take off together.
  Chase a frog to the water: it dives in.
- **Build round them.** Birds perch on walls and roofs you built: build
  some, walk far away (about 90 blocks) and come back. Break a block a
  bird stands on: it flies off.

Progression (#367 parts 1, 2, 4 and 5). Report whether levels feel like power
and grinding feels worth it, with your keeper level and weapon.

- **Levels give power.** Each weapon level makes that weapon hit 6% harder;
  each Keeper Level gives 8 more health and 1% more damage. Watch the
  level-up banners say so, and press P: Health and Damage include it.
- **Enemy levels.** Every enemy shows "Lv n" by its health bar, red when
  it is above your Keeper Level: your blows do 15% less for each level
  between you, down to a quarter. Try the Nature Elemental (Lv 10) with a
  new keeper, then again later.
- **See your XP.** Beat an enemy or open a chest in a dungeon: "+10 XP"
  rises from it, small. A clear's XP rises in the middle of the screen,
  and the gold XP line at the bottom left fills while you watch.
  Report a +XP you could not read, or one that got in the way of a fight.
- **Level up.** At a new level, gold light bursts round your keeper with the banner. There is no
  sound yet.
- **Power.** Press P: the first stat is Power, one number for how strong
  you are. It grows with your Keeper Level, your weapon's level and
  better gear. Report whether it moved when you expected it to.
- **A sure Epic piece.** The Nature Elemental gives an
  Epic piece 1 time in 20, and always on the 11th win in a row
  without one. The card at the bottom of Character's gear counts down.
- **First clear of the day.** Each dungeon's first clear of the day gives
  +100 XP more ("First clear today!"). Clear it again: no bonus until the
  next day (the server computer's day).
- **The end boss needs levels** (#367 part 5, #422). The Nature Elemental
  has 2800 health (was 1500), and Blossom Mending heals 30, plus 10 for
  each seedling still growing (was 60 plus 40). At Keeper Level 9 with a
  level 9 weapon, a party should calm it in about 2 to 3 minutes, and one
  keeper alone in about 3 (the Ember Censer alone in about 4 to 5). A new
  keeper's blows do a quarter of their harm to it: a level 1 party should
  not win within 10 minutes; even four who break the seedlings and never
  miss a dodge need about 12 to 13. Report your time, party size, Keeper
  Levels and weapon levels, and whether the fight felt too long or too
  short. Report if any one hit took more than about a third of your health.

Weapon skills, part S1 (#371, #381). Report whether the bar and the
Talents & Abilities tiles are easy to understand.

- **The skill bar.** The fighting bar has four skill slots, keys 1 to 4.
  At weapon level 1 the Bow starts with Volley and Rain of Arrows, and
  the Fire Staff with Arcane Nova and Burning Ground.
  Other weapons start with their signature skill alone.
- **Piercing Arrow.** Get the Bow to level 6: the level-up says "New
  skill: Piercing Arrow! Press K to put it on your bar" (Volley, Rain of
  Arrows, Leap Back and Triple Shot fill the four keys, #606). Put it on
  key 4. Press 4, then click: a cast
  bar fills, and the arrow flies 32 blocks through every enemy in a line.
- **Put on bar.** Press K, pick the Bow. Each skill tile says which slot
  it is on, or "Reach Level 6". At level 6, check that Volley
  says "On bar: 1", Rain of Arrows "On bar: 2", Leap Back "On bar: 3" and
  Triple Shot "On bar: 4". Piercing Arrow and, at level 8, Snare Arrow
  are not on the bar: "Put on bar" swaps one in for one you pick, outside
  a fight. Every weapon has five skills from level 8, and the Bow and
  the Fire Staff six.

Weapon skills, part S2 (#382). The new skills play stand-in moves until
design draws theirs.

- **No-aim skills.** Spin Slash (Sword & Shield level 6), Fire Ring (Fire
  Staff level 2) and Warm Glow (Ember Censer level 2) go at once when
  you press their key. Spin Slash and Fire Ring flash a gold circle round
  you: everything in it is hit. Warm Glow heals you and friends next to
  you.
- **Flame Line** (Fire Staff level 4): a gold strip from your feet the
  way you look; enemies on it burn.
- **Triple Shot** (Bow level 4): three arrows in a fan.
- **Meteor** (Fire Staff level 8): a cast, then a big hit where the
  circle is, then it burns.

Weapon skills, part S3 (#401). The new skills play stand-in moves and
shapes until design draws theirs. Report whether each one is easy to
understand and feels worth its wait.

- **Raise Shield** (Sword & Shield level 2, key 2): press it and a gold
  half-circle shows in front of you for 2.5 s. Hits from the front hurt
  much less (30%); from behind, as much as ever. You walk slower while it
  is up. A dodge roll drops it.
- **Shield Bang** (Sword & Shield level 4, key 3): a gold circle flashes
  round you. Every enemy in it comes after you for 4 s, even if a friend
  is nearer. Try it in a dungeon with a friend.
- **Fire Ring** (Fire Staff level 2) now pushes enemies 2 blocks away.
- **Snare Arrow** (Bow level 8; put it on the bar with K): the enemy it hits stands still
  for 2.5 s, but can still attack. The Nature Elemental is not stopped.
- **Ember Shield** (Ember Censer level 4, key 3): a sky-blue circle where
  you aim. You and every friend in it get a ward: a small sky circle at
  your feet, and "+n" after your health. It takes the next 25 harm (30
  at Censer level 4, more with each level), for 6 s.
- **Drowsy Smoke** (Ember Censer level 6, key 4): a gold circle; enemies
  in it walk at half speed for 5 s and take a little harm.
- **Heals grow with the weapon.** Each Ember Censer level makes Ring of
  Embers, Warm Glow and Ember Shield 6% stronger: at level 10, Ring of
  Embers heals 6 a tick instead of 4. The level-up says "Damage and
  Healing".

Weapon skills, part S4 (#402). The level-8 skills are each weapon's
fifth: press K and "Put on bar" to use one. The new skills play stand-in
moves and shapes until design draws theirs.

- **Leap Back** (Bow level 2, key 2): you jump 6 blocks back at once.
  Press it while an arrow is drawn or a shot has not flown yet: the shot
  is given up, as with a dodge roll. It stops at walls and at ledges.
- **Shield Charge** (Sword & Shield level 8): aim shows a gold strip 8
  blocks long. Click: you dash along it, and every enemy on the way is
  hit and pushed 2 blocks. A wall stops you, and the hit.
- **Fireball** (Fire Staff level 6, key 4): a big fire bolt that bursts
  on the first enemy, a wall or at 20 blocks. A gold circle flashes
  there; every enemy in it is hit and burns.
- **Rekindle** (Ember Censer level 8): a cast, then a sky circle. Every
  fallen friend in it gets up at once, and everyone in it is healed.
  Try it in a dungeon with a friend down. In Sparring it only heals.

Weapon skills, part S5 (#415): clips, icons and effects. Report
whether each icon says what its skill does, before you read its name,
and whether each effect shows what its skill did.

- **Sixteen new icons.** Press K and look at each weapon's five skill
  tiles, then the fighting bar. Each new skill has its own picture.
- **Four new moves.** Spin Slash turns you a whole way round with the
  sword out. Shield Bang bangs the sword on the shield. Shield Charge
  leans in behind the shield as you dash. Leap Back is a real hop back.
- **Every skill's own effect.** Use each skill of each weapon, in the
  day and at night (`-hour 21` on your plot). Spin Slash leaves a steel
  and gold ring; Shield Bang rings out in gold; a raised shield glints;
  Shield Charge and Leap Back throw up dust. Triple Shot's arrows have
  gold tips; Piercing Arrow leaves a long bright trail; Snare Arrow
  grows green vines round the enemy it holds. Fire Ring and Flame Line
  burn in gold; a Fireball bursts; Meteor's falling star comes down
  through the cast. Warm Glow, Ember Shield, Drowsy Smoke and Rekindle
  glow, flash and drift in their circles. Tell us any effect you cannot
  see, or that hides an enemy.
- **With friends.** Play with a friend: each of you should see the
  other's effects in the same places as your own but fainter (#479), and
  the vines on an enemy your friend snared. Their mending is bright when
  you stand near it. Tell us if a friend's effect is too faint to find,
  or ever hides an enemy's danger shape.
- **Growing.** With a weapon at level 5, then 10, its skills throw more
  of the ground and show its own shape of light. The circle stays as big.
- **Grounds.** Try a skill on sand, stone, grass and planks: each throws
  cubes of its own colour in its own way.
- **Frames.** `emberkeep -bench 30 -bench-skills -fight` fires
  every skill's effect round you at once and prints the frame times.
  Report the "slow 1%" line with your machine. `emberkeep -bench 30
  -fight -casters 4 -effects low -detail off` measures four
  players casting at the lowest settings (#479).

Day and night (#400).

- **A day passes.** A whole day takes 20 minutes. Stand on your plot and
  watch: the sun goes across the sky, the light turns gold, then pink
  and orange at sunset, then a deep blue night with stars and a moon.
  Tell us if any change of light jumps instead of fading.
- **The night is short and gentle.** About 4 minutes are dark. Check
  that you can still see the ground, the paths and your build, and that
  it never feels scary. Tell us if it is too dark or not dark enough.
- **Everyone sees the same hour.** With a friend on the same server,
  compare the sky: it should be the same.
- **Night animals.** At night fireflies blink over the grass, owls
  sit on the trees and hedgehogs snuffle about. At sunrise the rabbits and
  birds come back.
- **Other places stay light.** The workshop, the training grounds and
  the dungeons keep the day's light at any hour.
- **Torches, lanterns and lit windows.** Press X for the Build Library and
  open Building Blocks. Put a torch, a lantern and a lit window on your bar. Light up your plot
  before night falls. Check that the light goes round a wall and not
  through it, and that you can walk through a torch.
- **Light a cave.** Take torches down a way in to a cavern. Put them on
  the floor. Check that the cave round them turns warm and bright.
- **Hearths burn.** On a new world, the middle of each hearth is glowing
  embers. Check that it lights the ground round it at night.
- **For a host:** `-day-minutes 40` makes a day 40 minutes long.

The lists from here down are kept as they were. Some speak of a
first-person view and the V key: the game has had only the third-person view
since 25 December 2026 (#641), so skip those lines.

## What to try in 0.8.6

0.8.6 is protocol 13, as 0.8.5: it plays with 0.8.5.

Combat feel (#358): every skill's look and every attack's timing.
Report any effect that is hard to see, or hides an enemy's danger ring.

- **Attacks that land on time** (#356). With each weapon, watch your
  keeper: each attack winds up,
  meets its hit on the moment it lands, and follows through. An arrow's
  hit feels crisp, a Lantern Bolt a little heavier, and Burning Ground's
  and Rain of Arrows' ticks barely at all.
- **Friends' swings** (#356). Play with a friend who holds the Sword &
  Shield while you hold another weapon: their swing should leave its
  gold trail.
- **Magic you can see** (#353 to #355). Each weapon's skills now shine in
  their own way. The Bow's arrows trail a thin ribbon of white light, and
  a full draw twinkles at the string. Rain of Arrows falls as streaks of
  light that puff where they land. The Lantern Bolt trails glowing embers.
  Burning Ground has golden flames over a circle of runes. The Ember Wave
  is a sweeping crescent of gold. Ring of Embers has sky-blue runes and
  rising lights. The Nature Elemental glows gold when it is weak, and a
  ×2 blow bursts into gold stars. Try each on High and on Low effects,
  and with Reduced motion. Tell us if any effect hides an enemy's orange
  danger ring, or is hard to see on grass or sand.

## What to try in 0.8.5

0.8.5 is protocol 13: it does not play with 0.8.4. Every game and server must update.

Season 1 polish from the 0.8.4 playtest (#337 to #343). Report anything that
feels slow, unclear or hard to find, with your keeper level and weapon.

- **The Nature Elemental's glow** (#340). When it charges its Bloom
  Blast, the whole boss glows gold and the banner says "Hit the Nature
  Elemental while it glows for ×2 damage!". Hit it with any weapon: each
  hit shows a big gold "×2!" and a gold spark. Try a sword swing from
  just outside the orange ring (it is a little smaller now), and a
  Shield Slam from further out.
- **The new menus** (#337). Esc now has only Resume, Settings, Leave
  and Save and Exit. Press Tab for the Guide: Statistics, the Codex,
  Achievements and Challenges are there now. Press P for Character, U
  for Weapons, I for Inventory and K for Talents & Abilities; press the
  same key to close, or another to switch. Try the five buttons at
  the bottom right (hold Left Alt in a captured view), and click the level
  at the bottom left.
- **Change weapons anywhere.** On Your Land, press U and press Equip Weapon
  on another weapon (or Switch Weapon in Character). It should work away from the training grounds, and say "Not
  inside a dungeon!" in a dungeon.
- **Wear gear in one click.** Press I and click Wear it (or Hold it)
  on a piece. A gold dot on the Inventory button shows after you find gear,
  and on Talents when a Twist waits.
- **The Hearth.** Walk to the hearth on Your Land: it has a signpost.
  Press F there to open the Hearth, or press Visit Hearth in Inventory.
- **First play.** On a new computer, a line says "Your weapon is ready!
  Press U to see all of your weapons." once, when you have your first one.
- **The Bow's three moves** (#341, #606; `-scene bow_shots`). Pick the Bow.
  Tap left click for a quick arrow. Hold it: a soft gold ring closes, and
  you walk more slowly. When the ring is whole (0.8 s, one small pulse and
  a chime), let go: a mighty arrow flies through up to three enemies in a
  row. Hold again and right click, press Esc or dodge: no arrow. Press 1 and
  click for Volley, three arrows in a fan. Try Rain of Arrows too: it is on
  key 2 at first, and on the Abilities page (K) it can go on any key.
  Arrows fall from the sky into the gold circle with small cream puffs.
  The bow is in your left hand now, in both views.
- **The Fire Staff's moves** (#342, #606; `-scene staff_shots`). Pick the
  Fire Staff. It stands beside you when you stop, and you carry it forward
  when you run. Hold left click for Lantern Bolts, quick and gold, near and
  far. Let the Sproutlings come close and press 1 for Arcane Nova: a gold
  ring runs out and they fly back about 3 blocks, the bear less than one. Press 1
  and roll at once: no ring, and the Nova is ready again. Do it all in both
  views. Aim Burning Ground and click (it is on key 2 at first, and on the
  Abilities page (K) it can go on any key): you raise the staff while a bar
  fills, and the gold flames start when it is full. Try a dodge
  (Shift) while the bar fills: the cast stops, and the skill is ready
  again at once.
- **The Ember Censer's wave** (#343). Pick the Ember Censer. Left click
  swings it and sends a crescent of warm embers 12 blocks ahead. It goes
  through every enemy in its path. Line up two or three creatures and
  hit them all at once. Try it on the Nature Elemental while it glows:
  each hit still shows "×2!". Ring of Embers (1) now has embers rising
  inside its sky ring.

## What to try in 0.8.4

0.8.4 is protocol 12: it does not play with 0.8.3. Every game and server must update.

Season 1, the Spring tier (#327). Report anything that feels too hard,
too easy or unclear, with your keeper level and weapon.

- **Pick a weapon.** Press Tab, open Training grounds and pick the Sword
  & Shield, Hunter's bow, Fire staff or Ember censer. Try each one's
  signature skill on key 1 against the dummies. Hover the fighting bar
  for tooltips.
- **Levels and Twists.** Beat creatures in Sparring or a dungeon. Watch
  "+XP" and the level banners. Press K: at weapon level 3 of the
  Bow, click Choose! and pick Following Cloud or Downpour, then use Rain of
  Arrows. Change it at a hearth; away from one the button says so. Try
  Encore! at level 10. A friend sees what your Twist does.
- **Gear.** Press P. Wear a piece, take it off, and compare
  another (green up, rose down). Press Tab, Your land, Hearth: try
  Craft, Forge and Gild once you have loot. Salvage and Make are in Character (P).
- **Dungeons.** Press Tab, Dungeons. Play the Flooded Root Cellar, the
  Overgrown Glasshouse and the Hollow Under the Old Tree. Check that
  doors open when a room is beaten, chests give loot, and "Dungeon
  clear!" lists what you got. Try the challenges: Untouched garden,
  Lights out and Against the flood.
- **The Elemental's Garden.** After clearing each dungeon once, go in
  and calm the Nature Elemental. Watch its three phases, the weak spot
  in Bloom Blast and its pink mending. Bring the Spring Ember home and
  use Upgrade Hearth.
- **Together.** With friends on one server, make a party on the Dungeons
  page (Invite friends, Join, Start!). Go down on purpose and let a
  friend help you up. Alone, use your two second winds.

## What to try in 0.8.3

0.8.3 is protocol 11: it does not play with 0.8.2. Every game and server must update.

- **One build bar.** In build mode, keys 1 to 8 choose a slot. A slot
  can hold a building block, one of your painted blocks or a blueprint.
  A blueprint slot has a little house in its corner; choose it and its
  ghost shows, then right-click to place a copy. G turns it.
- **The Build Library.** Press X, or click Library at the end of the
  bar. Try the tabs: the wheel shows more. Click a picture: it is in your
  hand. Drag one onto a slot, or point at it and press 1 to 8. Star two
  things and find them in Favorites, also after you leave and join.
  Place a giant throne from the Keep tab.
  Reset bar puts back the 8 building blocks. X, Esc or a click outside
  closes it.
- **Put on bar.** In your workshop, save a blueprint with the toolbar:
  a Put on bar button shows over the bar (hold Left Alt to click it).
  In the Guide, Blueprints and My Blocks have a Put on bar button too.
- **Pick a block.** Aim at a block and press the middle mouse button.
  It is chosen on the bar, or put in the chosen slot.
- **It is kept.** Leave and join again: your bar is the same. Delete a
  blueprint or Forget a block that is on the bar: its slot empties.
- **The painter's colours.** Open the painter at different window
  sizes: the 32 colours sit in 2 rows of 16 or 4 rows of 8.

## What to try in 0.8.2

0.8.2 is protocol 10: it does not play with 0.8.1. Every game and server must update.

- **Paint a block.** Press Tab and open My Blocks. Choose a slot and
  click Paint it. Try the pencil, Fill, Line, Rectangle and Mirror, a
  stamp, Start from, the Look and the 32 by 32 size. Give it a name and
  click Save. Cancel or Esc with changes asks first.
- **Build with it.** In build mode press ] for My Blocks on the bar, and
  place your block. A friend joined to your world sees it.
- **Make a copy and Forget.** Make a copy of a block, then Forget one
  you placed: it asks first, and the placed blocks turn blank.
- **Ideas.** Open the Guide at "What should I do?" and try an idea.
- **The workshop toolbar.** In your workshop, try Undo and Redo, Save
  and Load a blueprint, Mirror, and Clear room.
- **Box tools.** In your workshop, Select box, then Fill, Replace, Copy
  and Paste. Hide layer and Show layer to build inside.
- **Place a copy.** On your land press X, pick a blueprint and look at
  its ghost in its own colours. Move it with the arrow keys, place it,
  then press Ctrl+Z to take it back.

## What to try in 0.8.1

0.8.1 is protocol 9: it does not play with 0.8.0. Every game and server must update.

- **Go from anywhere.** Walk far from your hearth and press Tab. Go to
  the training grounds, then straight to your workshop. Go home: you are
  back where you left your land.
- **More brush sizes.** In build mode press R for a bigger brush and T
  for a smaller one: 1/8, 1/4, 1/2, 1, 2, 3, 4, 6 and 8 blocks. The bar
  shows the size. Try 1/4 and 1/2 for detail: their cubes line up inside a
  block.
- **Blueprint copies.** This release's blueprint picker has since been
  replaced. Use the current Build Library instructions above when
  playtesting the current build.
- **Walk on chipped ground.** Hold C and chip the top of the ground, then
  walk over it: you walk down in the dip, at the height of what is left.
  Build a few small cubes on the ground: you step over them. In the
  training grounds, blows carve the sand: you walk in the furrows.

## What to try in 0.8.0

**The Game Guide.** Tab now opens the Game Guide; T does nothing.

- **Open it.** Press Tab on your land, in the training grounds and in
  your workshop. It opens at the place you are in, marked "Here". Tab,
  Esc or Close shuts it.
- **Go places.** Beside your hearth, click Training grounds or Your
  workshop, then the Go button. Away from the hearth the button is dim
  and says why. In the grounds or the workshop, use Go home.
- **Blueprints.** In your workshop, the Guide's Your workshop page has
  the blueprint slots that were in the T menu.
- **Free the mouse.** Hold Left Alt to free the mouse and click a slot
  of the bar. Let go of Alt to go back to aiming.
- **The prompt.** Above the bar, a Tab key shows with "Guide", or an F
  key with "Spar" in the gold ring.

## What to try in 0.7.0

**Fighting with the mark** (#284). Play in third person, in fighting
mode, on your land and in the training grounds.

- **Turn.** Move the mouse to turn the view. No button needs holding.
  The small mark in the middle of the screen is where you aim.
- **Swing.** Put the mark on the dummy and click. The swing starts at
  once, toward the mark.
- **The full combo.** Keep clicking: swing down, swing up, spin and
  shield smack, as before.
- **Shield slam.** Press 1 to aim it where the mark points, then click.
  Or hold 1 and let go. Right-click or Esc stops the aim, and you can
  use the slam again at once.
- **Tab.** Press Tab to free the mouse and click a skill on the bar.
  Press Tab again to go back to aiming. (After 0.7.0, hold Left Alt
  instead: see above.)

0.7.0 plays with 0.6.2 players and servers. The controls changed: in
third-person fighting mode the mouse is locked, and Tab frees it.

## What to try in 0.6.2

**Building in third person** (#280). Press B for build mode, in third
person.

- **Aim.** Move the mouse to turn the view. The small mark in the middle
  of the screen is where you build.
- **Click and hold.** A click places or breaks at once. Hold the button
  to keep going, 5 times a second.
- **Watch the preview.** A see-through block shows what will change
  before you click. Point at a road, or at the spot where you stand: it
  turns orange, and nothing is built there.
- **Brush sizes.** Press R to go from 2 (the start) to 4, then 1, then
  Tiny. Point at the side of a wall: the brush grows out from that side.
- **Chip.** Hold C to chip. Let go and you break the normal way again.
- **Feel.** Your hero swings an empty hand, in first person too.
  Breaking throws little bits, and new blocks pop in. With Reduced motion
  on, there is no pop.
- **A slow computer.** Quick taps still count. Tell us if a click is
  ever missed.

0.6.2 plays with 0.6.1 players and servers. Hosts: update the server too,
so that big brushes use less network.

## What to try in 0.6.1

**Relaxed rest and run** (#270). Play in third person.

- **Build mode.** Stand still: your hands are empty, your arms hang at
  your sides, and your hero breathes slowly. Run: your arms swing like a
  runner's.
- **Fighting mode.** Stand still: the sword hangs down at your right side
  and the shield at your left. Run: they swing with you. Swing: the guard
  comes up for the blow, then goes back down.
- **Press B** to switch modes. The body should blend, not snap.
- Damage, reach and hit timing are the same as in 0.6.0.

**Aim after a camera turn** (#271). In third person in fighting mode,
hold the right mouse button and turn the camera. Let go and move the
mouse. Your hero looks where the pointer is, not back at the old spot.

**The combo spin** (#274). Run and click for the 1-2-3 combo. On the
spin at the end, the legs turn with the body.

**The first-person shield** (#275). In first person, look at your shield
in Ready, Block, a swing, the Shield slam and the combo. Your hand holds
the back of the shield. No shoulder pokes in at the left edge of the
screen.

0.6.1 plays with 0.6.0 players and servers.

## What to try in 0.6.0

**World pictures** (#196). Open the launcher. Each card on Worlds, and
the CONTINUE card on Home, shows that world from above. Make a new world
and watch its picture come in. Tell us if a picture does not look like
your land.

**UI size** (#188). Open Settings. Under GRAPHICS, pick Small, Auto,
Large or Extra large. The menus and the HUD change size at once. In a
small window there is no room to grow, so the sizes can look the same.
Try it in a big window too.

**The menu fade** (#168). Press Esc, then close the menu. It fades out
quickly. With Reduced motion on, it closes at once. The big panels now
have gold corners.

**Also:** put your weapon away, or go down in Sparring, before a swing
lands. The swing stops on every screen, so no hit shows (#246).

0.6.0 plays with 0.5.4 players and servers.

## What to try in 0.5.4

**The 1-2-3 combo** (#243). Keep clicking the attack button in fighting
mode:

1. **Swing down.**
2. **Swing up.** It comes 500 ms after the first hit.
3. **Spin and shield smack.** In third person your hero spins a full
   circle to the right and smacks with the shield. In first person the
   shield drives forward into the middle of the view.

- **Stop after any hit.** Your hero goes back to Ready on its own. The
  next click starts at the swing down again.
- **Click late.** The combo still goes on, with a short blend.
- **Roll.** A roll before a hit stops that hit, and the next click starts
  over.
- **The Shield slam (key 1)** is the same as before, with its own
  cooldown.

The shield smack's damage and reach are starting values. Tell us how
they feel. Everyone, servers too, must update to 0.5.4 to play together.

## What to try in 0.5.3

**Turn and swing.** In third person in fighting mode, hold the right mouse
button to turn, then click the left button. Your hero swings at once, the
way the camera looks, and does not run forward. Hold W to walk while you
do it. Outside fighting mode, both buttons still run forward.

0.5.3 plays with 0.5.2 players and servers.

## What to try in 0.5.2

**Smoother fighting** (#235). All the timings are starting values that
design will tune, so tell us how they feel.

- **Combo.** Click, then click again late in the swing: your hero swings
  back the other way (slash-back), then forward again. In third person
  slash-back uses design's draft move. In first person it replays the
  swing for now.
- **Early clicks.** Click a little before the swing allows it. The game
  keeps the click and swings as soon as it can.
- **Forward step.** Each swing and Shield slam steps forward a little.
  Try it next to a wall and at the edge of a drop: it should stop, never
  push you into a wall or off a tall drop.
- **Finish early.** After a hit lands, start walking or roll. The move
  ends at once.
- **Aim.** In third person in fighting mode, move the mouse pointer while
  you walk. The chest and head turn toward it and the legs keep walking.
  Standing still, the whole body turns. A swing or slam goes toward the
  pointer.
- **Leans.** Start running, stop, turn, land a jump and come out of a
  roll. Your hero leans and bends a little. First person has no extra
  camera movement.
- **Rolls stay the same.** You cannot start a swing during a roll, a roll
  before the hit stops it, and a Shield slam you roll out of keeps its
  cooldown ready.

Everyone, servers too, must update to 0.5.2 to play together.

## What to try in 0.5.1

**The new melee moves** (#232). Damage, reach and timing are the same as
in 0.5.0; only the look changed.

- **Sword swing.** A diagonal cut: the hips turn first, the chest a beat
  later, and the wrist snaps on the hit. Watch the blade's edge follow
  its path, in first person and in third person.
- **Shield slam.** Coil, plant, slam, overshoot, settle. An enemy should
  never see your fist through the shield's front. In first person you see
  your hand on its back (since 0.6.1).
- **Standing still.** Your hero breathes and tilts the sword slowly. Walk,
  run or sprint: the arms swing with the steps instead.
- **Rolls still work the same.** A roll before the hit stops it, and a
  Shield slam you roll out of keeps its cooldown ready.

0.5.1 plays with 0.5.0 players and servers.

## What to try in 0.5.0

**Hits that leave marks**, in Sparring and on the dummy:

- **Digging.** A Shield slam leaves a small crater (a deeper middle and a
  shallow ring), a swing chips the floor near its tip, and the Sproutling
  and the Cinderhound leave their marks. Stone is dug only by a slam.
  Nothing is ever dug more than a quarter of a block deep. The ground
  grows back after about 20 seconds, with a blue shimmer, but never under
  a creature's orange warning shape. Everything grows back when a run
  starts or ends.
- **Shapes lie on the ground.** The orange warning shapes, the gold aimed
  shape and a skill's circles follow slopes, stairs and craters, and stay
  easy to read over flying bits and dust. No part is hidden in the ground
  or floats over it. A shape does not climb a wall or go up to a roof.
  What is inside it is hit, also up a stair.
- **Two players.** Both players should see the same craters and the same
  flying bits. A player who joins mid-run should see the craters already
  there.
- **Flying bits** match the ground: sand and dirt puffs, grass blades,
  stone and brick sparks, wood splinters. Also the swing trail, the slam's
  crack ring and ripple, the Cinderhound's scorch and embers, and a beaten
  creature's puff.
- **Movement.** Swing while walking or running: the legs keep going. A
  dodge roll during a swing tucks the whole body and cancels the hit if it
  has not landed yet (a cancelled slam keeps its cooldown). Moves blend into each
  other without snapping, and the feet stay put while you attack.
- **Settings.** Screen shake On and Off, and Effects High, Low and Off.
  Check that the game runs smoothly; on a slow computer, try Low.

**Sparring** is still the main mode: see "How to try Sparring" below.
Also check, from 0.3.1 and 0.4.0:

- **First person.** Settings, Camera view, First person; or press V. Check
  that the arms, the sword and the shield look right standing still,
  walking, running and sprinting, and that nothing covers the middle of
  the screen or the fighting bar.
- **The four sword and shield moves**, in both views: the slash, the chop,
  the thrust and the shield slam, on the training dummy. Does each one
  read clearly, and does the hit land where it looks like it should?
- **Hits.** The flying bits, dust, flash, shake and cracks, on different
  ground: grass, dirt, stone, sand, planks and brick. A swing on a
  creature, a slam and a creature's attack each light the ground near
  them for a moment.
- **Screen shake.** Turn it off in Settings: hits do not shake the view,
  and the body still pauses on a hit.
- **Reduced motion.** With it on: no shake, no pause on a hit, no sway in
  first person and only a small bob.
- **The view is kept.** Quit in one view and start again: the game should
  start in the view you used last.
- **The action bar.** Swing, Shield slam and Dodge at the bottom, with
  health beside them on the left. Check the key caps, the names, the
  cooldown sweep and the seconds left, and that a press of a waiting skill
  shakes its slot (with Reduced motion: its edge flashes red instead).
- **The flash on release.** When a swing or a Shield slam fires, its gold
  outline on the ground flashes once. Aiming and then cancelling (right
  click or Esc) gives no flash.

## How to try the mixes (#484)

- Go to the training grounds. Straw keepers with wide hats stand in an arc.
  Beside one the prompt says, for example, "F Ask for Burning Ground".
  Press F: it puts its fire down in front of itself.
- Shoot an arrow over the fire. It comes out gold, and "New mix! Golden
  Arrow" shows at the top, the first time only. The Codex has its page then.
- With a friend: one puts Burning Ground down, the other stands in it and
  uses Spin Slash. The fire winds up into a whirl. Both see the name.
- Ask any friend who plays without mixes: nothing asked them for one.

## How to try Sparring

Sparring needs version 0.5.0 or later (protocol 5), for the game and for
any server it joins. The screens can also be checked as pictures without
a server (see "Sparring" in [the UI standards](ui.md)).

- Go to the training grounds: press Tab, click
  Training grounds, then "Go to the training grounds".
- Walk into the gold ring round the dummy. The prompt says "F Spar".
  Outside the ring it says "Tab Guide".
- Press F. The Game Guide opens at Sparring. Click "Ready to spar?":
  the Guide closes and "Ready to spar?" opens. The first time, Start shows the
  teaching card, and Go! starts wave 1. Later, Start begins wave 1 at
  once, and "How to play" shows the card again. Back to hearth or Esc
  closes it.
- During the run: check the "Wave N" banners, the wave dots, the
  clean-dodge counter with its "+1" and "Nice moves!", and that no
  prompt shows and Tab does not open the Guide.
- The creatures: Sproutlings hop at you (a circle fills on the ground
  where they will land), and the Cinderhound circles, crouches and lunges
  (a long strip fills). Step out before the shape is full. When stars
  circle over a creature, it is open: hit it.
- Let a creature take all your health. "Up you get!" shows, you sit
  down (a placeholder pose), you cannot move or swing, and you get up on the edge of the ring with half health.
  In co-op, your friends see you sit, with a heart and your name over you.
- At the end: "Sparring done!" with 1 to 3 embers. Again starts a new run
  with one press. Back to hearth leaves the run, and you stay in the
  grounds.
- Esc during a run: the menu has "Leave sparring" above Save and Exit.
- Reduced motion: banners fade without sliding, and the embers do not
  grow.
