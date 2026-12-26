# Game design

This is the first draft of the world and the game. Everything here is original
to Emberkeep and everything can change. Open questions are listed at the end.

## The pitch

Emberkeep is a co-op dungeon RPG in a small voxel world, played alone or
in a party of up to four. It is meant to be a friendly first dungeon RPG: it teaches group
roles, ability use, loot, quests, and boss fights at a gentle pace.

## The world

**One valley, ringed by mountains.** The valley is the whole world: a lake,
forest, hills, and a peak at the far end. Nobody remembers what lies beyond.

**The Heartfire.** A great fire once burned under the mountain. It kept the
valley warm and the seasons gentle and regular.

**The dragon.** A dragon came, burrowed into the mountain, and curled around
the Heartfire to keep its warmth. Since then each winter has been longer and
darker than the last, and things have crept up from the deep places. The keepers
of that time said that it stole the fire, and that is what everybody tells.

**What really happened** is what the quests find out (quests 21 to 25,
[The Warm Thing Under the Mountain](quests/scripts/24-the_warm_thing.md)). The
dragon has an egg, and the egg was cold. It is big and very shy, and did not dare to ask.
It keeps the egg warm in forty blankets that it borrowed from the Keep, with a
note for each. Nobody ever went down to ask it either. Nobody is to blame, and
nobody fights it.

**The embers.** When the dragon took the fire, burning fragments scattered into
the caves and ruins below the valley. Each ember still gives light and heat.
The creatures of the deep gather around them.

## Who the players are

The players are the last keepers of an old ruined keep by the lake. Its hearth
is nearly out. Their job is to bring embers home, rebuild the keep, and one day
take the Heartfire back. Since 2.5 they know why it is gone. How the valley gets
its warmth back, with the egg kept warm too, is open (question 1 below).

## The core loop

1. Run dungeons, alone or with a party, for levels, gear and ember
   essence.
2. Complete the tier's challenges to unlock new decorations, and build
   with them on your land.
3. Defeat the tier's elemental and bring its ember home to your hearth.
4. The upgraded hearth opens the next tier.

Building on your own land is free. Dungeons supply gear, and the
decorations that show where you have been.

**Places are reached from anywhere** (decided by the owner, 18 December
2026; before, the hearth was the door). The training grounds, an arena
with a target dummy to practise on, and the workshop are entered from the
Game Guide wherever the player is: anywhere on the land, or straight from
one to the other. Going home returns the player to where they left the
land. The hearth stays the place a game starts and the Guide's hint.

**F is the action key** (decided by the owner, 24 December 2026, #507): it
talks, uses, opens and takes what is near, and the prompt names it. Tab is only
the Game Guide. Flying is a debug tool, not something players do.

**Game Guide (Tab)** (decided by the owner, 18 December 2026). Tab opens
one all-in-one menu of what there is to do in the game: ideas of what to
try, Your land, the training grounds, Sparring, the workshop, Blueprints,
My Blocks (paint your own blocks, #297), the Creature Workshop, and
Dungeons. The three Spring solo dungeons and the Elemental's Garden are
built (#324, #325); the Creature Workshop is not.
Each entry says what the place is and how to go there. It replaces the
hearth's T menu; T makes the brush smaller now. The Guide's Go buttons
work from anywhere (protocol 9). The Guide is the home of dungeons and
other content away from the open hex land.

**The creation studio (#537).** What a player makes stands on a lit
turntable, with the pointer free: the left button makes, the right button
turns, the wheel zooms, and one click brings a lost view back. My Blocks is
the first part to use it; Blueprints, weapons and creatures come later.
Build Mode (B) stays as it is: the player walks and builds.

**The workshop** (first step of the build workshop idea). Each player has
a workshop of their own: a blank, private place with a stone floor 16 m
on each side, marked every 2 m, and room to build 16 m high. The player
arrives flying and builds with every brush, the 1/8 brush included.
Nobody else is there; it is not a place to fight. It is saved with the
world, so work there persists across server restarts (Tyson, 19 December
2026, #296).

**Blueprints.** A player saves the workshop's build to one of 100
blueprint slots (Tyson, 19 December 2026: a starting point, not a cap of
the design), and places copies of it on their own land or in the workshop.
The Build Library (X) puts a blueprint beside blocks and My Blocks on one
of the build bar's 8 slots; choosing that slot places its copy. A copy is
placed like any place: only into empty cells the player may change, never
a solid block, even a few small cubes, into a body. It can be turned in
quarter turns. Blueprints are kept with the world, per player. A player names
each blueprint (as a player's name is), and loads one back into the
workshop to change it and save it again. Saving over a filled slot asks
first, and only Delete, which also asks, empties a slot (#296). (Design answer, 2026-12-18:
"break the game open": creative freedom within reason). Not now:
sharing blueprints with friends.

**Every arrival fades in** (design answer on #84). When the player comes
into the training grounds or back home, the screen goes black while the
new world is drawn, then fades from black over 300 ms. The "Going home"
or "Going to the training grounds" panel stays on top. The black never
lasts more than 3 s: a slow computer sees the rest of the world come in.
Pictures taken with `-screenshot` leave the fade out.

## How the story drives the game

| Story | Mechanic |
|---|---|
| Embers are scattered in the deeps | Dungeon runs are the source of rare materials |
| The hearth needs embers | Each tier's end dungeon gives an ember. It upgrades the hearth, which opens the next tier and unlocks crafting |
| Dark things fear the light | Lanterns make an area safe, so lighting your land is part of play |
| The seasons are broken | Each season changes the land above. A dungeon keeps the climate of the elemental that rules it |
| Winters get worse each year | The game gets harder on a clock, so players prepare all year |
| The dragon sleeps under the peak | An early sketch: the final boss, reachable only at midwinter when the lake freezes. It needs another look, as quest 24 shows a shy parent ([open question 1](#open-questions)) |

## Seasons and weather

The world is small on purpose. Variety comes from time, not distance: the same
valley looks and plays differently in each season.

- One server clock drives the season. It changes leaf and grass colour, snow
  cover, frozen water, and day length.
- The server also picks the weather: clear, rain, snow, fog, or storm.
- A year is a full cycle of four seasons. Each winter is harsher than the last.

### Day and night (#400)

- **Every player sees the same hour.** The server keeps the time of day
  and tells each game. The sun and the moon go across the sky, the sky
  turns gold and pink at sunrise and sunset, and stars come out at night.
- **A short, gentle night for kids.** A whole day takes 20 minutes: 15 of
  day, and 5 for the evening, the night and the dawn, of which about 4
  are dark. The night is a deep blue, never black: the land stays easy to
  see and walk in. The host can make the day longer or shorter
  (`-day-minutes`, in [Hosting a server](server.md)).
- **Night is for the eye only, for now.** Fireflies and owls come out at
  night (#387). Monsters, building and fights do not change at night. The
  workshop, the training grounds and the dungeons keep the day's light.
- **Light to build with** (#400). The Build Library's Building Blocks hold a
  **torch** (a stick with a flame, about a block tall), a **lantern** (a
  small iron box of warm light) and a **lit window** (stone with warm
  glass, a whole block, for houses and the Keep). Each lights what is
  round it with a warm light, day and night: a torch and a lantern 9
  blocks out, a lit window 7. The light goes round walls and through
  doors, never through rock. A torch and a lantern are not solid: keepers
  walk through them, and they are put as a whole block whatever the brush.
  A new player's bar keeps the 8 building blocks; the lights go on it from
  the Library. One hung in the air beside a wall of brick or stone is
  held by an iron arm. Every **hearth** burns: its middle block is
  **embers**, which light the plot round it. With fine detail its ring of
  stones is a bench round the fire, with a pot on, two mugs and a bun, and
  two cushions, one for a friend, in colours that differ from plot to plot
  ([What players build with](player-builds.md)).

### A dungeon for each season

| Season | Dungeon |
|---|---|
| Spring | Flooded caves under the thawing hills |
| Summer | Sun-cracked ruins of the people who came before |
| Autumn | A rotting forest that has grown underground |
| Winter | Frozen deeps, and the road across the ice to the dragon |

This table is an early sketch, from when a season opened a dungeon. That
is no longer so: the seasons belong to the world above, and a dungeon's
climate belongs to its tier (see "Tiers"). Only spring is decided, as the
first tier. The others are ideas for later tiers.

## Tiers

Decided.

- **The game grows in tiers.** A tier is a set of dungeons with one end
  dungeon that closes it (see "The player and their weapons" for the two
  kinds of dungeon). The number of tiers is open ended: new tiers are
  added as new content is released.
- **A player moves on by completing the end dungeon.** Each player who
  completes a tier's end dungeon may enter the next tier. A player who
  was not in that run has not moved on.
- **The end dungeon always gives the item that opens the next tier.**
  Every player who completes it gets one, every time: there is no luck in
  it. The player upgrades their hearth with it, and the upgraded hearth
  opens the next tier. Progress through the tiers is never held back by
  a drop, and never costs ember essence.
- **The first tier is spring, and it is small and simple.** It takes one
  part of the season as its theme: flowers and growing things. Its
  dungeons are places of nature in spring.
- **An elemental rules each tier.** It waits at the end of the tier's end
  dungeon, and it sets the climate and biome of that tier's dungeons. The
  spring tier's dungeons are green and growing because a nature elemental
  rules them, whatever the season is above.
- **The world above turns on its own clock.** The seasons change the open
  world, where players build and shape their land. They do not change the
  dungeons. A player may be in the spring tier while it is winter above.
- **The elementals are malevolent.** Each is a monster that the party
  must defeat to close its tier. It is not a trial set by a friendly
  spirit.
- **The first end boss is a nature elemental.** Built (#325): the Nature
  Elemental in the Elemental's Garden, fought in three phases (Roots,
  Thorns, Blossom). On screen it is a grumpy, jealous guardian of its
  ember, and the defeat banner says it is "calmed".
- **Its weak window is a gold glow** (#340, after the v0.8.4 playtest).
  While its Bloom Blast charges, the whole boss glows gold and the banner
  says "Hit the Nature Elemental while it glows for ×2 damage!". Any
  blow on it then does double harm, from every weapon, and shows a
  large gold `×2!` with a gold spark. Gold is the chance; the orange
  ring is the danger. The ring's radius is 5.8 blocks (was 7): a keeper
  whose body is just outside it can still land a sword swing (6.7
  blocks to the boss's middle) and a Shield Slam (8.2). Design leaned to
  6.5, but the blast hits any part of a keeper (half a block round
  their middle), so at 6.5 a sword could not reach from outside; 5.8
  leaves a 0.4-block window.

Proposed, not yet decided:

- The nature elemental is a great body of roots, thorns and blossom that
  has grown round a lost ember and will not give it up. That fits the
  story: the creatures of the
  deep gather round the embers.
- "Dragon" is kept for the one under the mountain.
- The item is the ember the elemental grew round: a whole ember of the
  Heartfire. The story already says that embers were scattered into the
  deeps and that the hearth needs them. So there is one ember for each
  tier, it is certain, and it goes to the hearth. Ember essence is the
  common dust of the same fire, and is what players gather and spend.
- The first tier has two or three solo dungeons and one end dungeon: a
  flooded root cellar, an overgrown glasshouse, a hollow under an old
  tree, and then the elemental's garden.
- The first tier uses levels 1 to 10. A later tier may raise the cap
  toward the ceiling of 100.
- **Enemies have levels** (#367 part 2, built). Each dungeon's foes have
  a level within its band, and its mini-boss one higher: the Flooded Root
  Cellar's foes are level 1 and the Drowned Gardener 2, the Overgrown
  Glasshouse's 3 and the Bloomwarden 5, the Hollow's 6, its strong
  Brambleback 7 and the Old Rootmother 8, and the Elemental's Garden's 9,
  with the Nature Elemental at 10 and its seedlings at 9. Sparring
  creatures are level 1: Sparring is practice. The Keep's ward creatures
  (#443) have their ward's levels, from 1 by the Hearthyard to 10 on the
  citadel, and are as strong as the dungeon of their level's band. "Lv n" shows by each
  enemy's health bar and after the boss's name, in red when it is above
  the keeper's level. A keeper whose **keeper level** is below an
  enemy's does 15% less harm to it for each level between them, never
  less than 25% (`below_enemy` and `least_harm` in
  `data/progress/progress.json`): a level 1 party does a quarter of its
  harm to the Nature Elemental. It is a soft gate: nothing is locked, a
  keeper can always try, and the game says "come back stronger" through
  the red level and the smaller harm numbers. The keeper level is
  compared, not the weapon's (Codex tiebreak, #367: it is the level the
  screens show plainest, and comparing the weapon's would punish twice a
  keeper who plays a weapon they have levelled less, which swapping
  weapons and a party's mixed weapons ask for).
- **The end boss needs levelled keepers** (#367 part 5, #422). The Nature
  Elemental has 2800 health for one keeper (was 1500), times
  `party_health` for a bigger party, and Blossom Mending heals 30 plus 10
  for each seedling still growing (was 60 plus 40; `end.boss` in
  `data/dungeons/spring.json`). The numbers come from a deterministic fight
  on the real server (`internal/server/bossbalance_test.go`): scripted
  keepers dodge every telegraph at walking speed and attack at 70% of a
  perfect player's rate, so real kids are slower. With Keeper Level 9, a
  level 9 weapon and an uncommon weapon piece, two keepers calm it in
  about 2:10 and four in about 2:00; one keeper alone in about 2:40 (Sword
  & Shield) to 3:00 (Bow, Fire Staff), and the Ember Censer, the support
  weapon, alone in about 4:30. Fresh keepers (level 1) do a quarter of
  their harm: one or two cannot win in 10 minutes, and four who break the
  seedlings and never miss a dodge need about 12 to 13. A level 9 keeper
  with a weapon they never levelled takes about 1.7 times as long as with
  their levelled one: weapon levels and skills matter. A levelled keeper
  still carries three fresh ones (about 5 minutes), so a family with
  children who started later can win together. No attack downs a keeper
  at once: a fresh keeper takes at least four hits of the hardest
  (Bloom Blast, 30), and one at the level band at least five. Mending was
  cut because at 60 plus 40 it out-healed one levelled keeper who left
  the seedlings: they could never finish the Blossom phase. It stays a
  plain number, not made more for a bigger party, so a levelled parent
  with fresh children is not stalled by it (Codex tiebreak, #367: 2800
  over 3000 for margin, mend 30 plus 10 and not scaled by party).

## The player and their weapons

Decided. This replaces an earlier plan of four fixed roles (Warden, Kindler,
Delver, Wright).

- **There are no classes.** Everyone is simply a player. Nothing is chosen
  at the start that cannot be changed.
- **The weapon is the role.** Skills, abilities and Twists belong to the
  weapon in the player's hands. Swapping weapons changes what the player
  does for the group, or how they play alone.
- **Four families of weapon:** melee, ranged, magic and support. Each family
  has several weapon types, and each type plays in its own way.
- **A weapon type grows with use.** Using a weapon and its abilities levels
  that weapon type up. Levels unlock more of its skills and make the player
  stronger with it. The levels belong to the player, not to the item: a
  better sword found later starts at the player's sword level.
- **One of each family in a party.** A party has at most one melee player,
  one ranged, one magic and one support, whatever weapon type each uses. So
  every member has a different job, and players have a reason to level
  more than one family.
- **A party is one to four players.**
- **There are two kinds of dungeon.**
  - A **solo dungeon** is made for one player, and is where a player
    gains levels and gear. A party of up to four may enter it too. Its
    difficulty then rises with the size of the party, but by less than
    an end dungeon's does, so a party finds it easier than an end
    dungeon.
  - An **end dungeon** closes a tier of the game: completing it lets the
    party move on to the next tier. One player can finish it alone, but
    it is tuned hard, so a party has an easier time; a party is never
    required. Its difficulty is set by the size of the party that starts
    it, from one to four.
- **Weapons are swapped outside combat and outside dungeons.** A player can
  change weapon at any time in the open world when not in a fight. Inside
  a dungeon the weapon is fixed: the party chooses its jobs before it goes
  in. Built (#337): the Weapons menu (U) changes weapons anywhere. "In
  a fight" is a Sparring or dungeon run, being down, or a blow under way
  (`Server.mayPick`); holding the weapon out is not.
- **Players have a level too.** Besides weapon levels, the player has a
  level of their own, which is an overall gain in power whatever weapon
  they hold.
- **The party sorts out its jobs before a dungeon starts.** The members
  decide between themselves who plays which family, and swap weapons until
  they agree. Nothing is assigned for them.
- **A dungeon starts only when the rules are met.** The dungeon instance
  cannot be started while two members hold weapons of the same family.
- **Nobody joins a dungeon that has started.** The party that starts it is
  the party that finishes it.
- **If a player drops out, the rest choose.** They may try to go on
  without that player, or quit the dungeon. The player who left cannot
  come back into that run.
- **A dungeon is not changed after it starts.** Its difficulty is set by
  the size of the party when it starts and stays the same, whoever
  leaves.
- **Built (#326):** parties of one to four on one server, formed by
  invitation from the Game Guide's "Your Party" page; the one-of-each-
  family rule at the start; nobody joining a started run; the choice
  after a drop-out; and difficulty by the party's size at the start
  (`data/dungeons/spring.json` `party` and `party_health`: more foes and
  more health, a solo dungeon less than the end). See "Dungeon death and
  revive" below and "Parties" in architecture.md.
- **Dungeon death and revive** (decided on #326, built). In a dungeon a
  player whose health is gone is downed: they kneel, cannot act and
  cannot be hurt. A friend who stands close for about 3 s helps them up,
  with part of their health and a short safe time. A player alone has a
  few second winds a run (2 in a solo dungeon, 1 in the end dungeon;
  on screen a hearth ember and its count): going down uses one and they
  get up by themself. When everyone is down with no second wind left
  the run ends kindly, "So close! Try again?" ("The garden was too
  strong this time. Try again?" in the end dungeon), with Try again and
  Leave: Try again starts the room they fell in again, which in the end
  dungeon's arena is a whole new boss. Nothing earned is lost. The
  numbers are in data (`party.revive`). Sparring keeps its own getting
  up.
- **A knockout in the open world: the Hearth-Bubble** (decided 25 December
  2026, #609, built). In the Keep's wards and at the encounter sites of the
  land a keeper whose health is gone stays where they fell, in a sky-blue
  bubble. They cannot act and cannot be hurt. A friend who stands close for
  2 s helps them up there, with part of their health and a short safe time.
  With no help they get up by themself after about 12 s, whole; a ring
  shows the time left. When everyone there is down they all get up
  together. There is no "game over", and no gear, materials or quest
  progress is lost. Nobody gets up into the fight that felled them: alone,
  they get up where they fell only if no creature could reach them there,
  or else on the last safe ground they stood on, or else by the hearth.
  That order, what counts as safe ground and the whole health are
  placeholders until a playtest. The numbers are in `data/keep/wards.json`
  (`revive_s`, `bubble_s`). Dungeons and Sparring keep the rules above.
- **Enemies spread over a party** (built, #326): a creature in a
  dungeon prefers a player fewer others are after, and the end boss aims
  its attacks at each player in turn.
- **Levels are capped at 10 for now.** This holds for the player's level
  and for each weapon type. The proposed ceiling for the finished game is
  100. How long a level takes is not decided.
- **Every weapon has a survival skill.** Each weapon type has one skill or
  ability of its own that keeps its user alive: a block, a dodge, a ward,
  a way to mend. So every weapon is a sound choice for playing alone.
  For the four starter weapons it is the skill of weapon level 2 (#371,
  [Weapon skills](skills.md)): Raise Shield, Leap Back, Fire Ring and
  Warm Glow. All four are built: Fire Ring and Warm Glow (S2), Raise
  Shield (S3, with Fire Ring's push) and Leap Back (S4).
  Before level 2 the Dodge roll is every weapon's way out.
- **The sword and shield is the weapon for the front of a group.** It is
  the one built to hold enemies and take their hits, and the one a party
  wants its melee player to bring to a dungeon. The other melee weapons
  survive alone and are not built to guard others.
- **The game does not warn; players learn by trying.** A party may start a
  dungeon without a sword and shield, and nothing tells them it is
  unwise. They find out. Failure teaches, in the game as in life. The
  rule covers more than this case: the game does not stop or warn a
  player before a poor choice that the rules allow.
- **There are sixteen weapon types, four in each family** (the table
  below). Only the sword and shield has a skill that makes enemies attack
  its user.
- **Four are built first:** the sword and shield, the bow, the fire staff
  and the ember censer. The others come over time.
- **The bow has three moves** (#341, #606). A tap is a Quick Shot. A
  button held longer than 0.2 s draws a power shot, and let go it shoots:
  a tap shoots at 25% of the harm and 95% of the speed, and the draw grows
  both to the whole (harm 12, 30 blocks a second, 24 blocks) at 0.8 s. The
  harm grows slowly at first and fast at the end, and a full draw does
  1.25 times the whole (15), so a full draw is the best shot: tapping does
  about 6 harm a second, full draws about 12 (#366). A full draw also goes
  on through two more enemies, who take a smaller share. Holding longer
  adds nothing. A right click, Esc or a dodge puts the arrow back. Key 1 is
  Volley, three arrows in a fan. The walk slows while drawing, as in any
  attack. An arrow leans at most 6° toward an enemy. The
  numbers are in `data/weapons/bow.json` (`draw`), to tune in the
  playtest.
- **The fire staff's bolt is quick, and its key 1 makes room** (#606). The
  basic attack is Lantern Bolt: gold light, out 180 ms after the press and
  ready again after 520 ms, 1.5 blocks wide, 22 far, that leans at most 6°
  toward an enemy. Key 1 is Arcane Nova: a gold and cream ring, 300 ms after
  the press, that hits within 4.5 blocks and pushes the small ones 3 blocks
  back; big ones move a quarter of that, and bosses stay. Burning
  Ground is on key 2 until the keeper chooses. The numbers are in
  `data/weapons/fire_staff.json`.
- **The fire staff's Burning Ground is cast** (#342). After the spot is
  picked, the staff is lifted from the ground over a cast bar of 0.7 s (the `staff-cast`
  clip's hit), and the flames start when it is full: the server lands
  the spot at the same moment. The walk slows while casting. A dodge
  roll during the cast cancels it, and its wait is given back, as for a
  melee blow (#202). Moving does not cancel it. This was a judgement
  call (Codex tiebreak), for design to review.
- **The ember censer's Ember Wave travels** (#343). It is a wave of
  embers 3 blocks wide that flies 12 blocks ahead at 30 blocks a second
  and goes on through every enemy in its path, hitting each once (harm
  9). It stops on a wall. It reaches less far than the Lantern Bolt (22)
  and the Bow's arrow (24). It is swung, not a melee blow: no blade
  trail and no ground shape. Every hit goes through the server's hurt,
  so the end boss's glow still doubles it (#340).
- **A weapon type has six skills, and four are in use.** The player
  chooses the four outside combat. The survival skill is one of the six.
  The six are the basic attack, the signature skill and the four skills
  of levels 2, 4, 6 and 8 (#371, [Weapon skills](skills.md)). The basic
  attack is always on the left mouse button; the bar has four skill
  slots (keys 1 to 4). A new skill goes into the first empty slot by
  itself; from level 8, with five skills, the keeper picks four on
  Talents & Abilities ("Put on bar"), outside a fight. The server
  refuses a skill that is not unlocked or not on the bar. Built so far:
  the loadout and the bar (S1); Piercing Arrow (S1); Spin Slash, Fire
  Ring, Warm Glow, Flame Line, Triple Shot and Meteor (S2); Raise Shield,
  Shield Bang, Snare Arrow, Ember Shield and Drowsy Smoke, and Fire
  Ring's push (S3); Shield Charge, Leap Back, Fireball and Rekindle
  (S4). A skill that needs no aim (Spin Slash, Fire Ring, Warm Glow,
  Raise Shield, Shield Bang, Leap Back) is used at once by its key.
  Shield Charge dashes 8 blocks and hits everything on the way; Leap
  Back jumps 6 blocks back and ends the keeper's own blow, as a roll
  does; Fireball bursts on its first enemy; Rekindle gets fallen friends
  in a dungeon up at once. Every skill has its own icon and effect in the
  player's colours (S5, #415), and every starter skill has its own body
  movement (#478).
- **A weapon type's ten levels, to start with:** two skills at level 1 (the
  basic attack and the signature skill); a new skill at levels 2, 4, 6 and
  8 (the sixteen skills of [Weapon skills](skills.md); one not built yet
  says "Coming soon"); a **Twist**, picked from two, at levels 3, 5, 7
  and 9 (for the signature skill, then those of levels 2, 4 and 6); and at
  level 10 a mastery, which makes one skill grand (#477).
- Each weapon type has one job in its family that is clearest. A sword and
  shield guards, a great axe deals damage, twin daggers are fast and
  fragile.
- A Twist changes what a skill **does**, never only a number: the rain
  follows an enemy, or lands all at once. Neither of the two is the right
  one, so two players with the same weapon need not be the same. Twists
  took the place of the 15% perks of Season 1 (#476, #477); each old perk
  left its keeper a free pick.
- **A Twist is changed for free at a hearth** (#477). The first pick of a
  place is made anywhere outside a fight and outside a dungeon, the same
  rule as changing weapons (`Server.mayPick`: not down, no blow under way,
  not in a Sparring or dungeon run). Changing it costs nothing, as often as
  a keeper likes, beside any hearth: their own, a friend's or the
  Hearthyard's. The server checks both. The skills on the fighting bar
  (#371) change anywhere outside a fight.
- Gear found in dungeons gives the numbers (damage, armour). The weapon's
  level gives the skills and more damage. Both matter, and neither
  replaces the other.
- A support skill may still do two things with one shape where that fits
  the skill: a ring of embers that warms friends inside it and burns
  enemies that cross it. That is a choice for each skill, not a rule.
- A player's level gives health and a small bonus to everything. Weapon
  levels give skills, and stay the larger part of a player's power.
  Built (#367 part 1, `level_power` in `data/progress/progress.json`):
  each weapon level above 1 adds 6% harm to that weapon's blows (×1.54
  at 10), and each keeper level above 1 adds 8 most health (172 at 10)
  and 1% harm whatever the weapon. The two harms add (×1.63 at 10 and
  10) and multiply with the gear's damage: a level 10 keeper in the best
  gilded Epic weapon does about 2.2 times the harm of a new
  keeper. Every blow has it: hits, arrows, bolts and their burns, waves
  and placed skills. The weapon level makes heals and wards more by the
  same 6% a level (×1.54 at 10: Ring of Embers' 4 a tick becomes 6); the
  keeper level does not (#371 S3, decided on #367). A keeper level
  gained in a run adds its health at once.
- **Grinding is seen and felt** (#367 part 4, built). Each win's XP
  rises from what gave it: a small "+10 XP" from an enemy or a chest,
  and a bigger one from a dungeon's clear. The XP line at the bottom left
  fills while the keeper watches, and shines when it fills a level. A
  level gained bursts gold light round the keeper, with the banner and a
  sound. Character's first stat
  is **Power**: one number for how strong a keeper is, their harm times
  the harm they can take (health and armour), from the same sum the
  server plays by (`gear.Tuning.Might`). A new keeper has 100; each
  keeper level, weapon level and better piece raises it.
- **The first clear of the day gives more** (#367 part 4, built). Each
  dungeon's first clear on a day gives each keeper 100 XP more
  (`awards.daily_first_clear` in `data/progress/progress.json`), on top
  of the clear's 100: a reason to come back each day, and a second run
  the same day is still worth its usual XP. The day is the server
  computer's own day, as Sparring's daily cap is.
- **Quests are not the main road** (#475). All 25 together give at most a
  third of the XP to level 10 (1356 of 4070). The first 17 give 1010, and 18
  to 25 give 345. A keeper who only plays quests is level 5 at most, and
  the Nature Elemental does not yield to them. `internal/server/whole_career_test.go`
  holds this; [Balance](balance.md) has the tables.
- **All 16 weapons do their family's job** (#475): alone, each is within 15% of
  the first weapon of its family, in the dungeons and at the end boss, and
  every party of four calms the Elemental in about the same time
  ([Balance](balance.md)).
- **The Keep is a grind of its own** (#451, built, part K10 of
  [The Keep](keep.md)). Each ward's creatures drop loot by their level,
  for every keeper in the ward; two chests in each ward open once a day
  for each keeper, and a chest in each hidden room once for good; and the
  quest board in the Hearthyard offers three daily bounties, the same for
  everyone, taken and claimed there, which friends near count together.
  Every chest and reward is each keeper's own, so nobody takes a
  brother's or a sister's loot. The rewards are XP, ember essence, root
  fibre and bright sap, and pieces, uncommon the higher a keeper climbs;
  a high bounty gives a sure uncommon weapon. A family that comes back to
  the Keep for a few days reaches the end boss's band (keeper and weapon
  level 9 with an uncommon weapon). The day starts at 04:00 server time.
- Building and crafting are not a weapon. Every player can build on their
  own land. Tools level in the same way as weapons, later.

Open:

- Does a party in a solo dungeon gain levels as fast as a player alone?
- More than four players would play as more than one party. How do
  parties form on a server of twelve? (Built for now, #326: any keeper
  invites the others here, and each party is at most four.)
- How long does a level take, for a player and for a weapon type?

## Gear

### Decided

> **Since #604** the slots, qualities, material tiers and drops are those of
> [Loot and gear](loot_and_gear.md): ten slots and five rarities. Below,
> "ember-forged" is now Epic, the weapon is the Main Hand, arms are Boots, hands
> are Gloves, and a charm is an Amulet. Essence, fragments, forging and gilding
> work as before for the gear from before the tiers. Which of them stay is not
> decided. The tiers' gear is made, and all gear salvaged, in the Character menu.
> The new pieces of leaders and bosses lie on the ground, for their keeper alone,
> until F picks them up; nothing left lying is lost.

- **Getting gear is a grind, and it is random.** Players run dungeons
  many times for the pieces they want. What drops is a matter of luck.
- **There is a small amount of protection against bad luck.** Enough that
  a long run of poor luck ends; not so much that luck stops mattering.
- **The protection is fragments.** When the end boss of a tier does not
  drop a finished piece of ember-forged gear for a player, it drops a
  fragment for them. A set number of fragments forges, at the hearth, the
  piece the player is missing. The number is not set.
- **A finished piece from the end boss is rare.** It should be a thrill
  when it drops, not something a player expects. Fragments are the usual
  reward. How rare is set by play testing: 5% a defeat to start.
- **A long dry run ends in a finished piece** (#367 part 4, built). After
  10 end-boss defeats in a row without a finished Epic piece, the
  next one always gives one (`loot.end_boss.ember_forged_pity` in
  `data/gear/gear.json`). Each keeper's count is saved with their gear,
  and a lucky piece starts it again. Character shows how many wins, at
  most, are left. Codex tiebreak (#367): 10 rather than 7 or 14, so the
  10 fragments' chosen piece still comes first, the count still ends a
  dry run within a few sessions, and a lucky drop stays a thrill.
- **Loot is for the weapon the player is using.** A weapon that drops is
  of the weapon type in the player's hands, and armour that drops is of
  that weapon's family. Fragments are free of this: they forge any piece.
- **A second copy breaks down into a few fragments.** The end boss may
  drop a finished piece that the player already has. They can break it
  down, so a repeat is never wasted.
- **Ten slots** (the table below, #604).
- **You are what you equip** (#604). Any player may wear any armour, and it
  gives all it has with every weapon. The older lines of armour (melee,
  ranged, magic, support) are names and looks only.
- **Each player gets their own loot.** A chest or a boss gives every
  member of the party their own drop. Nobody rolls against a friend.
- **Gear can be given to a friend, but for ember-forged gear.** Each
  player earns their own ember-forged pieces.
- **There is no coin. The currency is ember essence.** Players gather it
  as they play. It is the limit on how fast things can be made.
- **Ember essence is for gear.** It crafts and gilds gear. It buys nothing
  on a player's land: building is free (see "Building"). An earlier
  decision, that players choose between spending essence on gear and on
  land, was replaced by this one.
- **Ember-forged gear is the best of a tier.** It comes from the end boss
  in two ways: as a finished piece, by luck, or forged at the hearth from
  fragments.
- **Gear has five rarities: Common, Uncommon, Rare, Epic and Legendary**
  (#604; there were three).
- **Enemies in dungeons drop common and uncommon materials.** They are
  used to craft gear and to gild it.
- **The boss drops the rare thing.** The end boss of a tier drops what
  ember-forged gear needs: a fragment, or by luck a finished piece.
- **Common and uncommon gear is the path to the end dungeon.** A player
  crafts common and then uncommon pieces from materials. Each is a small
  upgrade, and together they make the player strong enough to face the
  tier's end dungeon.
- **Everything is done at the hearth.** There are no separate stations
  and no traders who sell gear. The hearth crafts common gear for a little
  ember essence.
  A player crafts, forges from fragments, gilds, and breaks gear down at
  their own hearth, and upgrades it with each tier's ember.
- **Ember-forged gear can be gilded.** Gilding raises the power of an
  ember-forged piece further, in steps.
- **Gilding never fails, and it is very costly.** A step always works and
  never harms the piece. It costs fragments, materials and ember
  essence, a very large amount of each, and each further step on the same piece costs
  far more than the one before: the cost grows exponentially.
- **Gilding is a choice to weigh.** Fragments spent on gilding are not
  forging a missing piece, and essence spent on it is not going into
  other gear or the land. A player gilds because they judge it worth it,
  for power or for how the piece looks.
- **A new tier does not make old gear worthless.** The more a piece is
  gilded, the longer it stays worth wearing in later tiers. Each player
  decides how much time and effort to put into gear.
- **Keepsakes are extras.** A keepsake is a fun trinket with a side effect. No
  player needs a certain one. An amulet or a ring gives a little power (#604).

| Slot | What goes in it | What it gives |
|---|---|---|
| Main Hand | One weapon type, held in one or both hands | Damage, and the weapon's skills |
| Off-Hand | A shield, beside a sword only: every other weapon takes both hands | Defense and health |
| Helm | A hood, cap or helm | Defense and health |
| Chest | A tunic, coat or breastplate | Defense and health, the most of any piece |
| Legs | Trousers or greaves | Defense and health |
| Boots | Boots or shoes | Defense and health |
| Gloves | Gloves or gauntlets | Defense and health |
| Cape | A cape or cloak | Defense and health |
| Amulet | One small thing round the neck, or a keepsake | Health |
| Ring | A ring | Damage |

The five armour slots are meant to match parts of the character that are
sculpted apart, so each piece shows on the body. A piece of a zone's tier
does (#604). Gear from before the tiers does not: there a gear set is a
whole character. Decided, 15 December 2026: the
hands slot stays, and the hand becomes a part of its own. Built (#193):
the hand is its own part, `hand.vox`, on the hand bone, so the hands
slot can show its own piece; every gear set draws as it did. The playground's `-hands` shows one set's hands on
another (see "The hand" in [models.md](models.md)).

A character designer, with male and female variants, is a future
improvement. Decided, 15 December 2026: the female body has its own head,
limbs, hands, torso and hips, so it has a distinct look of its own. So
every armour piece is sculpted once for each body. Both bodies share the
same joints in name and order, the same moves, and the same size in play
(the space the player fills), so they play alike. Models made before the
designer should paint bare skin in one agreed colour and keep headwear
apart from the face, so they need not be made again.

### Proposed, not yet decided

The four lines of armour:

| Line | Made of | Its advantage for its own family |
|---|---|---|
| Melee | Plate | The most armour, and stronger blocks |
| Ranged | Leather | Faster movement, and longer range |
| Magic | Robes | Larger shapes, and skills ready sooner |
| Support | Vestments | Stronger mending and wards, with a wider reach |

- Every line gives armour and health to anyone. The advantage in the last
  column works only with a weapon of that family.

Where the luck is:

- **What drops.** A drop is random in its slot and its quality. Solo
  dungeons give common and uncommon pieces. The end boss gives each
  player a finished ember-forged piece, or a fragment.
- **How good it is.** The numbers on a piece fall within a range for its
  tier and quality. An uncommon or ember-forged piece also carries one or two
  traits drawn at random from a list, such as "burning ground lasts
  longer". Two helms of the same name are seldom equal.
- **Forging is a roll too.** With fragments, the hearth makes the slot and
  line the player chooses. The numbers and traits are rolled.

The protection against bad luck, kept small:

- A piece costs about ten fragments, so a player with no luck at all
  still forges one piece in about ten runs of the end dungeon.
- Fragments are for ember-forged gear only. Common and uncommon gear has no
  protection but crafting.
- Every run gives some ember essence, whatever else it gives.
- Gear that is not wanted can be broken down for ember essence.
- Crafting lets a player choose the slot and the line, so no slot stays
  empty for ever. It does not let them choose the roll.

How gear is got:

| Way | What it gives |
|---|---|
| Solo dungeons | From enemies: common and uncommon materials, and ember essence. From chests: now and then a common or uncommon piece. The main source |
| Crafting at the hearth | A piece of a chosen slot and line, for materials and ember essence. A common piece costs little, so a new player is never stuck |
| The end dungeon | For each player, a finished ember-forged piece or a fragment, and the piece for sure after a dry run (#367 part 4). The best of the tier |
| The start | A common set of cloth and one common weapon of each of the four first types |

Gilding:

- An ember-forged piece can be gilded five times. Each step raises its
  numbers and is shown on the piece: a little more gold on it each time.
- The cost about triples with each step. If the first step costs 1, the
  five steps cost 1, 3, 9, 27 and 81. The last step alone costs twice as
  much as the four before it together. Most players will stop at two or
  three; the fifth is for the most devoted.
- A second copy broken down gives about three fragments.
- How gilding carries into the next tier: a new ember-forged piece of the
  next tier is about as strong as a piece of this tier gilded three
  times. So a piece gilded four or five times is still better than new
  gear a tier later, and one gilded once or twice is replaced.
- Examples of charms: a lantern that burns a different colour in each
  tier; a ring that leaves flowers where its wearer walks; a token that
  makes a defeated enemy burst into embers; a bell that rings when a
  chest is near.
- A gilded piece keeps its traits. A player who wants other traits forges
  a new piece and gilds again.

Other:

- Looks are kept apart from numbers. Once a player has owned a piece,
  they may wear its look over whatever they have on.
- Gear does not wear out or break.
- The pack holds other weapons, spare armour, materials and embers.

- Common materials come from every enemy. Uncommon materials come from
  the stronger enemies and the bosses of solo dungeons.
- An uncommon piece is crafted from the common piece of the same slot,
  with uncommon materials: an upgrade, not a replacement.

### Open

- How many fragments make a piece? Set by play testing.
- Are lanterns a charm or a tool of their own?

## Combat

Combat is built in part: fighting mode (the body takes the Ready stance,
`data/animation/ready.json`), a basic swing and the shield
slam of the sword and shield, tried on a target dummy in the training
grounds. The ground shows each shape: a wide sector for the swing and a
straight strip for the slam. The swing, the slam and Ready play design's
melee v2 animations (#232): the swing's hit at 332 ms and back to Ready at
660 ms, the slam's hit at 362 ms and its end at 800 ms.
The body takes the Ready guard only for a blow (#270): between blows, on
the open world and in the training grounds, it rests relaxed, arms at
the sides with the sword and the shield hanging, breathing when it
stands and swinging its arms like a runner when it runs. In Build Mode
it rests the same way with empty hands. The body leans into each
start, stop and change of direction. In fighting mode the mouse is captured and turns the character and the camera
together, as in build mode; the chest and head turn toward the way the
camera looks while the legs follow the movement, and a blow goes that way
(#235, #284, see [movement.md](movement.md)). The first enemies are the creatures of
Sparring (below); the server runs them, and the game draws them and
their attack cues ("Creature cues" in docs/ui.md). The rest of this section is the decided direction. "Skill-shot rules v1"
below are the basic rules every attack is built from. It replaces an earlier
plan of tab targeting with some ground skills.

- **Every skill is an aimed shape.** A skill covers a shape on the ground: a
  cone, a line or a circle. The shape is shown before the skill lands, and
  whoever stands in it is hit. There is no selected target.
- **Enemies fight the same way.** A monster's attack shows its shape on the
  ground first. Reading the shape and stepping out of it is the first
  lesson the game teaches. The dragon's breath is a cone that sweeps.
- **Soft aim assist.** A shot goes to the place under the reticule, up,
  down or level (#505). It leans towards the enemy nearest the reticule's
  line, so a new or young player lands hits without exact aim. It never
  leans off an enemy the reticule is on, and never past a wall.
- **Few skills, big shapes.** Each weapon type has about six skills, and a
  player uses four at a time. Enemy shapes
  are slow and easy to read. This keeps the ground clear and long sessions
  comfortable.
- **Healing is a place, not an aim.** A heal is a circle on the ground or
  an object that heals those near it. Nobody chases a friend with a cursor.
- **Shapes can mark the world.** Decided, 15 December 2026 (issues #73
  and #87), and changed 17 December 2026 (#203: real digging, top layers
  only): a hit throws pieces out as an effect everywhere. In combat
  places, the training grounds' floor and (later) dungeon floors, hits
  also carve the floor: a light hit takes 1 layer (1/8 block), a heavy
  hit up to 2, and no spot is ever more than 2 layers (1/4 block) deep:
  never a whole block, never the block below, nothing dropped. Stone
  carves only on a heavy hit; brick, wood, leaves and water never. Carved
  ground grows back 20 s after the last carve on a block, never under an
  enemy telegraph, and all at once when a run starts or ends, so every
  run starts on clean ground; carves are never
  saved. Players' land, other players' builds, the hearth and 12 blocks
  round it, roads, the heart, fogged land and the grounds' arrival pad
  are never carved. Built so far: the hit-stop, the camera shake, the
  debris, dust and ground flash of a slam, a flash of light at big hits,
  the slam's crack ring, and real carving in the training grounds, with
  the material's tint on the cut faces, which grows back over 800 ms
  under a light-blue mend shimmer (see "Combat
  impact" in docs/ui.md). "Reduced motion" in Settings turns the hit-stop
  and the shake off; "Screen shake" turns the shake off alone. Not built
  yet: carving in dungeons.
- **A dodge.** Players have a quick move out of a shape. The roll that is
  already in the game is the start of it.

Why: aimed combat is active and its skill is easy to see, it suits a world
of blocks, and co-op fights against monsters forgive network delay. It
costs more to build than targeted skills: shapes to draw and test, a dodge,
and more care for each monster.

### Skill-shot rules v1

Decided by the design lead on 15 December 2026, at the owner's request
(issue #121). Every attack is built from these rules, for players and
enemies alike. The source is `design/combat/skillshot_rules.md` on the
design branch. New reach values come from issue #120. WildStar was
studied for principles only: mobile melee, a trade-off between range,
mobility and damage, and telegraphs that exist so players can move.
Nothing is copied.

**1. Units and measuring**

- Distances are in blocks. One block is 0.5 m.
- Range is measured from the middle of the caster's body.
- Vertical reach is ±3 blocks.
- A target is hit if any part of its width is inside the shape.

**2. Shapes.** Only six shapes are allowed: a circle (around the caster
or at a point), a sector (cone), a rectangle (a line from the body), a
ring (a donut with a safe middle), a projectile (a moving shot with a
width) and a triangle between three points (Join the Stars, #476). A strip
or a ring may travel (#480). Any other shape needs a design decision.

**3. Range bands.** Every skill names its band.

| Band | Reach from the body's middle |
|---|---|
| Melee | 0–6 blocks |
| Mid | 6–16 blocks |
| Long | 16–32 blocks |

Examples from issue #120, all melee:

| Attack | Shape | Size |
|---|---|---|
| Slash | Sector | 4.5 blocks, 130° |
| Chop | Sector | 4.0 blocks, 50° |
| Thrust | Sector | 5.0 blocks, 30° |
| Shield slam | Rectangle | 6 blocks long × 3 blocks wide |

**4. Size floors, so shapes stay readable**

- A circle's radius is at least 1.5 blocks.
- A rectangle or a projectile is at least 1.0 block wide.
- A sector is at least 25°.
- An enemy shape always leaves a safe spot the player can reach.

**5. Telegraphs**

- Every shape draws its ground outline with a double edge: #14110F
  outside and #FFF4DC inside (style D1).
  - Friendly: gold #D9A441, a solid edge.
  - Enemy: ember #FF8A24, a spiked edge and stripes.
  - Healing: sky #58C4FF, a dashed edge and a plus.
- An enemy telegraph appears at the start of the wind-up. Its fill grows
  from the middle out, and the hit lands when the fill is full.
- An enemy wind-up is at least 650 ms in the spring tier, and never under
  400 ms in any tier. Changed for #339 (Season 1 polish): a standard
  Spring enemy winds up for 0.7 to 1.0 s. The Mire Newt's Mud Lob and the
  Bloom Spitter's Thorn Lob went from 0.6 to 0.7 s; the Cinderhound winds
  up 0.8 s, the Sproutling and the Brambleback 1.0 s. Boss wind-ups
  (1.2 to 2.2 s) and every telegraph's look are unchanged. A test checks
  the 0.65 to 1.0 s range for the standard enemies. A boss in its Heroic
  challenge (#635) warns for 0.85 of its own time, and never for less than
  0.7 s; the reader of `world/heroic.json` refuses a least under 0.65 s.
  Without the challenge every warning is the boss's own.
- **Bosses fight in combos** (#635): two or three blows in a fixed order that a
  child can learn, one of them held up longer, then a long rest in which to hit back. At
  half health a boss roars once and makes another combo. The table of all
  bosses is in [Boss combos and half health](architecture.md#boss-combos-and-half-health-635).
- A player skill shows its outline while aimed, and flashes it on release.

**6. Aiming**

- A click on a skill's slot, or its key, aims the skill. Releasing or
  confirming fires it (issue #81).
- A directional shape faces the mouse or the stick.
- A point circle follows the cursor, held to the skill's maximum range.
- A right click or Esc cancels the aim. No cooldown is spent.
- Changed by the owner on 18 December 2026 (#284): the aim is the
  reticule in the middle of the screen. A
  directional shape faces the way the camera looks, and a point circle
  lands on the ground under the reticule, held to the skill's maximum
  range. The design source is still to be updated to say so.

**7. Moving while attacking**

- Players can always move during melee skills.
- A wind-up longer than 500 ms slows the player to 50%; it does not stop
  them.
- No player skill holds the player in place for more than 300 ms.
- Built for #339 (Season 1 polish): while an attack plays, the player
  moves at 45% of their speed (walk 9 blocks/s becomes about 4, sprint 14
  about 6.3). It counts for every attack clip of all four weapons: the
  basic attack's swing, shot or cast, the combo, and each signature
  skill once it fires. Aiming a skill without firing keeps full speed.
  Dodge (`Shift`) still cancels the attack and rolls at full speed (19
  blocks/s for 0.42 s), and full speed comes back as soon as the attack's
  clip ends or a move cancel stops it. The share is `attack.move_share`
  in `data/movement/fluidity.json` (design tunes it from 40% to 50%; 1
  turns it off). The body's ticks apply it in `internal/physics`, so the
  movement stays deterministic.

**8. Projectiles**

- Enemy projectiles travel 10–14 blocks/s, so they can be dodged.
- Player projectiles travel 30 blocks/s.
- Projectiles stop on solid blocks.
- Ground shapes are not blocked by walls in v1.

**9. Friendly fire.** There is no friendly fire. Healing shapes affect
allies only. The one case where keepers hurt each other is a friendly duel
(#635) that both sides accepted, inside the sparring ring, while its round is
fought: see "Friendly duels" in [the server](server.md).

**10. Trade-offs**

- A longer range, a bigger shape or a shorter wind-up is paid for with
  less damage, a longer cooldown or a longer recovery.
- No skill is best at everything.
- Enemy melee reaches at most 3.5 blocks, less than the player's swing.

**11. Dodge.** A dodge roll gets the player out of shapes. In the middle
of a roll no attack of a creature touches the player, telegraphed or not
(#635, decided by the owner): they may roll through a sweep. The start
and the end of the roll are open. A roll through an attack is a clean
dodge. The times are data: "The dodge roll" in [Movement](movement.md).

**Block and parry** (#635, decided by the owner). Holding the right mouse
button with the Sword & Shield raises the shield: half the harm from the
front 120°, at 45% of the walk. Raised just before a blow lands, it is a
Perfect Parry: no harm, and the next hit is a strong counter. A miss costs
nothing. See "The held block and the Perfect Parry" in
[Movement](movement.md).

**A hit in the fall of a jump** (#635). A melee hit that lands while the
player falls from a jump does a quarter more harm, and its number is
gold. A shot, a spot on the ground and a fall off a ledge get nothing.
See "The jump strike" in [Movement](movement.md).

**A roll cancels the player's own blow before its hit.** Decided 17
December 2026 (#202, option b, approved by the owner). A player cannot
start a blow during a roll, but can start a roll during a blow. A roll
that starts before the blow's hit (the swing's at 332 ms, the shield
slam's at 362 ms) cancels it: no harm, no effects, no hit-stop or shake,
no carve and no light. A cancelled shield slam costs no wait: its 6 s
wait is given back. A roll that starts after the hit changes nothing.
The roll takes the whole body, arms included, crossfading out of the
attack over 80 ms. The server decides: the game tells it when a roll
starts (`Roll`), and it tells the other players (`BlowCancelled`), so
every game shows the same fight. Putting the weapon away, or going down
in Sparring, before the hit gives the blow up in the same way (#246):
the server lands nothing and tells the others (`BlowCancelled`), the
striker's game stops the blow, and a shield slam's wait is given back.
**What is done is paid for.** A skill that does something before its clip's
hit keeps its wait from that moment (`combat.Skill.SpentAt`): Burglar's Dance
from its first tap, First One to Blink from its start. So does a skill whose
second press is rolled out of: its first has landed.

**The 1-2-3 combo, the next-blow buffer and late-recovery cancels
(#235, #243).** The attack button plays three blows of the sword and
shield on one clock: slash down (hits at 332 ms), slash up (hits at
832 ms) and the shield finisher (hits at 1410 ms). The hits are 500 ms
and 578 ms apart. The body is back in Ready at 1880 ms.

- A click from 260 to 660 ms of slash down continues to slash up, which
  starts at 500 ms. A click from 760 to 1160 ms continues to the
  finisher, which starts at 1000 ms. The windows are 400 to 660 ms of
  each step, with a 140 ms buffer before them. An earlier click is
  dropped.
- A click by the split (410 ms of a step) plays the combo exactly as
  authored. A later click starts the next step at the click: the body
  blends into the combo over 100 ms, and the hit stays at its time.
- With no click the combo breaks: after hit 1 the body plays slash v2
  to Ready at 660 ms, and after hit 2 the combo broken to Ready at
  1160 ms.
- After the finisher, and after a break, the next attack is slash down.
- Slash up has the slash's 10 harm, 4.5 blocks and 130°. The shield
  finisher does 10 harm in a rectangle 3 blocks long and 3 wide in front
  of the player, as the Shield slam's shape. It has no wait and no
  knockback, and it carves nothing yet. It drains more poise than a slash
  ([Pushes and poise](architecture.md#pushes-and-poise-639)). The Shield slam
  does not change and does not chain.
- Any other blow press in the last 140 ms before the next blow is
  allowed is kept, and starts the blow as soon as it is allowed.
- Only one press is kept. More presses do nothing. A kept press keeps
  the blow it chose: aiming the slam after a combo click does not turn
  the click into a slam.
- A roll, going down, leaving fighting mode and a late-recovery move
  cancel drop the kept press. A press during a roll is dropped: a player
  still cannot start a blow during a roll.
- A roll before a step's hit cancels that step, as above. The steps
  before it stay landed.
- After the hit, from 420 ms of slash down and slash up (from the step's
  start), from 1508 ms of the finisher and from 460 ms of the slam, a
  roll ends the blow (once the roll has taken it over, within 80 ms),
  and a movement key that starts moving or changes direction ends it
  with a 120 ms upper-body crossfade. Holding a key already held does
  not. Neither undoes the hit.
- Each blow steps the body forward into its hit: slash down 0.5 blocks,
  slash up 0.4, the finisher 0.6 and the slam 0.8, from 120 ms of the
  step (the finisher 1310 ms, the slam 150 ms) to the hit, quick at
  first and settling into the hit. The step goes the way the body faced
  as the blow began, stops at walls, slides along them, never climbs,
  and never carries the body off a drop over 1 block. A roll stops it.
- Every time, the finisher's values and the on switch are in
  `data/movement/fluidity.json`. See
  [Movement and combat fluidity](movement.md).

**12. Spec template.** Every new skill or enemy attack fills in this
table. Mark an unknown field TBD; do not invent timings.

| Field | Example: Shield slam |
|---|---|
| Name | Shield slam |
| Who uses it | Player |
| Shape | Rectangle, from the body's middle |
| Size | 6 blocks long × 3 blocks wide |
| Range band | Melee |
| Wind-up ms | TBD |
| Active ms | TBD |
| Recovery ms | TBD |
| Cooldown | TBD |
| Moving while casting | TBD |
| Damage tier | TBD |
| Telegraph colour | Friendly: gold #D9A441, solid edge |
| Sound cue | TBD |
| Age-6 readability notes | A straight strip, clearly different from the swing's sector (issue #120) |

#### Where the game stands against the rules

Checked against the code on 16 December 2026. Rows marked "Differs" are
work, not decisions to reopen.

| Rule | Today | |
|---|---|---|
| 1. Units, ±3 blocks, any part of the width | Blocks are 0.5 m. A blow lands within 3 blocks up or down (`combat.Tall`) of its ground under the body ("Shapes lie on the ground" in [ui.md](ui.md)), and reaches a body at its nearest part (`combat.Lands`) | Matches |
| 3. Swing (Slash) | A sector of 4.5 blocks (3.0 + the sword's 1.5), 130° | Matches |
| 3. Chop and Thrust | Exist as poses: 4.0 blocks, 50°; 5.0 blocks, 30°. No skill uses them yet | Matches |
| 3. Shield slam | A rectangle from the body's middle, 6 blocks long × 3 blocks wide (`pose.Action.Wide`). The sword adds nothing | Matches |
| 5. Friendly outline | Gold double edge while aimed (issue #80). On release the pale inner line doubles in width for 80 ms, then eases back over 120 ms (issue #167) | Matches |
| 6. Aim and fire | A key, or a click on the slot with the mouse free (Left Alt held), aims; a left click fires, and so does letting go of the key after holding it 0.25 s; a right click or Esc cancels, with no cooldown spent (#284) | Matches |
| 6. Facing | Shapes and blows face the way the camera looks, at the reticule (#284). A placed shape would land on the ground under the reticule, held to its range, or at its range the camera's way above the horizon (`placedAt`, tested). No skill is a placed shape yet | Matches the owner's rule of #284 |
| 7. Moving | Walking does not stop during a blow | Matches |
| 2, 4, 5 (enemy), 8, 9 | Enemy ground shapes are built for the Spring enemies and the Nature Elemental (#325): circles, strips, fans and rings with ember fill from the middle out, spiked edges and stripes; lobbed seeds; the boss's blossom-pink mending. Player projectiles and healing shapes are built too (#321) | Built in part (#321, #325) |
| 8.4 Walls | Ground shapes pass through walls | Matches v1 |

Each weapon gets shapes of its own. These are examples to show the shape;
the real lists are not decided.

| Weapon | A close shape | A placed shape |
|---|---|---|
| Sword and shield | A shield sweep in a cone that makes enemies it hits attack the player | A stand that slows enemies inside it |
| Bow | A fast shot along a narrow line | A rain of arrows on a circle |
| Fire staff | A line of flame | A patch of fire under a group of enemies |
| Ember censer | A wave of heat that travels ahead through enemies (built as Ember Wave, #343) | A ring of embers that warms friends inside it and burns enemies that cross it |
| Warding bell | A peal in a circle round the player that knocks enemies back | A ward on the ground that shields friends who stand in it |

### Sparring

Sparring is a short run of creature waves in the training grounds, to
teach the shapes of enemy attacks. The design is
`design/sparring/sparring_mode_v1.md` on the design branch. The server
runs it (`internal/server/spar.go`, the creatures in
`internal/server/brain.go`); the game draws the creatures and their
cues, and the Sparring screens are built separately. The
messages are in "Sparring (protocol 4)" in the
[architecture](architecture.md). Numbers marked *(estimate)* are to tune
in the playtest.

**Start and leave.**

- A player whose feet are within 3 blocks of the middle of the ring
  (96.5, 96.5) asks to start, when no run goes on. Every player in the
  training grounds joins the run. A player on the land does not.
- A player who comes into the grounds during a run watches. They join a
  run by the ring prompt once this one is over. They are told the health of the players in the
  run, and nothing else of it. Creatures cannot hurt them, and their blows
  do not hurt creatures.
- A player leaves the run when they ask to, go home, or leave the server
  (design's answer on #177). Only that player leaves; they are whole
  again and get no end screen and no embers. The run goes on for the
  others: the creatures of the wave stay as they are, and a wave is
  sized for the players in the run when its creatures appear (so a leave
  during a "Wave N" banner already counts for that wave). A downed player who leaves
  changes nothing for the others. A player who left may start or join a
  run again only when this one is over. When nobody is left, the run
  ends: its creatures go at once, and the dummy is back.
- The dummy is hidden for the whole run, so it is not in the way and
  cannot be hit.

**Waves.** Wave 1 is Sproutlings, wave 2 one Cinderhound, wave 3 one
Cinderhound and Sproutlings. Waves 1 and 3 have one Sproutling more for
each player past the first, at most two more. Creature health does not
grow: Sproutling 20, Cinderhound 30 *(estimates)*. A fourth, bonus wave
with one Brambleback (health 40) is behind `server.Config.SparBonus`,
off.

| Point | From the middle (x, z) | Used by |
|---|---|---|
| N | (0, +10) | the Cinderhound; the Brambleback |
| NE | (+7, +7) | the first Sproutling; the second player's extra one |
| NW | (−7, +7) | the second Sproutling; the third player's extra one |
| E | (+10, 0) | a creature whose own point cannot be used |

- Each creature faces the middle when it appears.
- A creature takes its own point if no other creature of the wave has it
  and every player in the run is 6 blocks or more from it. If not, it
  takes the free point farthest from the players, even a near one. If
  every point is taken, it shares the farthest one, 1.5 blocks nearer the
  middle for each creature already there.
- The spawn cue lasts 600 ms *(estimate)*. During it a creature cannot
  move, attack or be hurt.

**The timeline**, from the server's clock:

| Phase | Lasts |
|---|---|
| "Wave N" banner | 2440 ms: in 240, hold 2000, out 200 |
| Spawn cue | 600 ms |
| Fight | until the last creature of the wave is defeated |
| Clear | 4140 ms from that defeat: the fade (400 ms), the "Wave clear!" banner (2440 ms, to 2840 ms), and a breather of 1300 ms *(estimate)*. Then the next "Wave N" banner |
| "You did it!" | after the last wave: 2840 ms, the fade and then the banner |
| End screen | until a player asks for Again, every player has left, or 30 s pass. Again starts a new run from wave 1 for the players still on the end screen, all whole; others join by the ring. After 30 s the players still on it are back in the grounds, outside the run (`SparOff`), and the dummy is back |

A defeated creature fades out. A creature takes the usual damage from
swings and slams.

**Creatures** (`internal/server/brain.go`). Nothing in them is random:
the same moves of the players give the same run.

- **Target:** the nearest player in the run who is up. A creature keeps
  its target unless another player who is up is at least 2 blocks
  nearer, and looks again at most every 1000 ms *(estimates)*. It looks
  at once when its target is down or out of the run. With nobody up it
  stands still.
- **Moving:** a Sproutling hops towards its target at 4 blocks/s, and
  stops 2.5 blocks from it. A Cinderhound trots round its target at 5
  blocks/s, 5 to 7 blocks away, while its attack waits; when the attack
  is ready it goes straight in. A Brambleback walks in at 3 blocks/s
  *(estimates)*. Creatures keep 1.2 blocks between their middles, do not
  walk into players, and stay within 12.5 blocks of the middle. A
  Cinderhound that the edge stops turns round the other way.
- **Attacks:** a creature starts its wind-up when its target is in range
  and its cooldown is over. The ground is fixed then, at where the target
  stood, and never moves. Times, sizes, range, harm and cooldowns are in
  `creature.Attack` and the table in "Sparring (protocol 4)" in the
  [architecture](architecture.md). The creature's middle travels as the
  attack's path says: the Sproutling lands on the middle of its circle,
  the Cinderhound lunges 4 blocks and skids to 4.5.
- **Specials (#567):** a creature with a second clip of its own starts its
  special in place of an attack now and then: only after another attack,
  once the special's own cooldown is over, and with its target in the
  special's range. A special that is a leap also waits for a clear way
  (#578). No creature here has one yet. The rule is in
  [animation.md](animation.md#a-creatures-special).
- **The hit:** a player is hit if they are in the ground at both of their
  last two Moved reports. Out of it at either counts as out, which is
  fair to a game whose last report came late. A player who is down, or
  safe after getting up, is not hit.
- **Hits on a creature in its wind-up** hurt it and do not stop the
  attack. Only a defeat in the wind-up stops it (`Cancelled`). Hits on a
  Brambleback from the start of its wind-up to its hit take nothing: the
  server sends `Hurt` with 0 harm, for the clonk.
- **After all players were down** the creatures stand where they are, and
  wait 2000 ms after the players are up before they move or attack again.

**Clean dodges.** A player in the run dodges an attack cleanly when they
were in its ground at the start of the wind-up, are up then and at the
hit, and the hit does not hit them. A player hit by it gets no count for
it, and a player who was out of the ground when the wind-up started gets
none. Each attack counts on its own. Each player has their own count,
from 0 at each start and Again.

**Embers** are a score for the run, not saved. At the end screen each
player in the run hears what each earned: 1 for finishing, 2 at 4 clean
dodges, 3 at 8. With the bonus wave: 2 at 5, 3 at 10.

**Player health.** In a run a player has health: 100 when whole.

- A creature's hit takes health. A player whose health is gone is downed:
  they cannot move, strike or be hurt. The server ignores what their
  game says about moving or striking.
- After 3000 ms *(estimate)* they get up on the edge of the ring (2.5
  blocks from the middle), at the point nearest where they fell, facing
  the middle (towards the creatures), with 50 health. They cannot be hurt for 1500 ms *(estimates)*. The
  server moves them: until their game says it is near that point, or
  until the safe time is over, the server keeps them there.
- If every player in the run is down at once (alone, the one player),
  they all get up together, 3000 ms after the last one fell. The wave
  does not start again: its creatures keep their health, and wait 2000 ms
  *(estimate)* after the players are up before they attack.
- There is no lose screen. A run always goes on to the end screen.

## The land: one hexagon for each player

Decided. This replaces "the valley is the whole world" above: the story of
the Heartfire and the dragon stays. **The keep stands in the heart**
(decided 20 December 2026, #369): the Keep, a castle of giants about 250 m
across on a crag in the middle of the heart, with the Heartfire Beacon (a
flame lit from the Heartfire long ago; the Heartfire itself is still the
dragon's) burning on top of its highest tower, 161 m above the ground and
seen from every plot. Its courts climb in three rings to the Spire; a
Causeway crosses the Chasm round the crag between two giant guardians,
and two roads switch back up the cliff to the great gate. Each road from
a plot comes over a low ridge, the Rise, where the whole Keep appears at
once (K2, #419). It is built of its own dark grey cut stone under slate and
red tile cones with turrets, ivy low on its walls, banners on its towers
and lit windows that glow at night, on a mountain of rock with spurs,
overhangs and seams of ember, with three waterfalls into the Chasm (K3,
#420). From every plot it stands on the horizon, and the Heartfire
burns on the Spire day and night: smoke by day, and by night a bright
glow, a column of light and hundreds of lit windows (K4, #431). It is
alive (K11, #432): flocks of birds circle its towers and
never land, its banners move in the wind, its bell at dawn and dusk sends
the flocks wheeling, sun shafts fall through the Great Hall's windows and
spray rises where the waterfalls land. Inside the Crag, under the Keep, is a great natural cavern 64 m high and
lit by ember: the Underlake on its floor, three white waterfalls pouring
48 m from its roof into misty plunge pools, the Ember Root glowing under
the Spire across a lit causeway, rock arches, stalactites and bulging
pillars, and seams of ember winding across its walls. Keepers walk in from the Chasm's floor by two
tunnels, or climb down the two wells in the Hearthyard (K7, #433).
See [The Keep](keep.md). Where the dragon's mountain stands is still to be
settled.

- **The world belongs to the server.** It is always there, whoever is
  playing.
- **A hexagon for each player.** When a player joins the server for the
  first time, the next hexagon of land that has no owner becomes theirs. It
  is that player's own, for good.
- **A server has a capacity, which its host sets.** It is how many players
  may have land there. A world has room for 18 today. The land for every
  place is made when the server starts, so nobody waits for land while
  playing. A host who raises the capacity and starts the server again loses
  nothing: the land for the new places is added at that start.
- **A player is known by a key, not by a name.** The game makes the key the
  first time it runs. A player can change their name and keep their land
  and everything they have done.
- **Each family or group of friends hosts its own server.** It is not one
  world for everybody, always online. The players on a server know each
  other, so the game does not try to stop cheating.
- **A hexagon is 1.25 acres (Tyson, 20 December 2026, #368).** That is
  76 m from side to side, 153 blocks, and a run of about 13 seconds. It
  is land to be proud of, with room for a house, fields, a mine and
  gardens, and projects that take several sessions, and small enough that
  a child can fill it. Earning more land is decided later (see "Open
  questions"). The H key in the game shows the border on the ground.
- **The world is tall and deep (#368).** It is 256 m tall. The land's
  surface is about 96 m up, so there is about 160 m of sky over it, room
  for the Keep's towers in the heart, and about 96 m of ground under it:
  3 m of soil, then solid stone all the way down. An owner can dig deep
  into their own hexagon.
- **Caverns in the rock (#368).** Under every player's hexagon is a great
  cavern, 22 to 32 m across and about 12 m high, and in three hexagons of
  ten a giant hall 30 to 40 m across and about 28 m high. Smaller chambers and tunnels join them
  under the land, with lakes, waterfalls that pour from cracks in the
  roof into pools, and clusters of glowing ember ore, so a cave is dark but
  never black. Each hexagon has up to two ways in from the surface: a wide
  mouth with standing boulders by it, away from the hearth and the roads,
  and a tunnel a child can walk down and back up. The caverns run on under
  the fogged land, and stop short of the Heart, whose rock belongs to the
  Keep's own caverns (`docs/keep.md`). An owner can dig into the caverns
  of their own hexagon, as anywhere in it. Ember ore glows where it lies;
  it is not a building block yet.
- **The owner shapes it.** The owner builds and landscapes as they like, and
  chooses the hexagon's biome and environment. All of the hexagon is the
  owner's to edit, right up to every edge. There is no rim that is held
  back, and no mountain wall round the land.
- **Nobody else can change it.** Another player can walk through and look,
  and cannot build, break or chip there.
- **Water flows (#388).** Ponds, lakes and the caverns' water are still
  water that never runs dry. Dig beside one and the water runs in: a hole
  or a trench fills level with the pond in a few seconds, a level at a
  time. Cut a channel down a slope and the water runs down it, falls over
  steps and spreads out, shallower each block, until it stops, at most
  7 blocks (3.5 m) over flat ground. Water that loses what fed it dries up.
  Water only fills empty space: it never breaks a block, and a block built
  into water takes its place. Keepers swim in flowing water as in a pond;
  the current does not push yet. Water runs over a border onto a
  neighbour's land, or into the Heart where there is room, and the owner
  can build over it: no rule on who may change what is new (Codex
  tiebreak: soft guidance over a hidden rule on friends' servers).
- **Dirt roads join everything.** A road runs to the middle of every
  hexagon, and all the roads connect, so players can explore and travel to
  each other's land.

- **The Heart: 37 hexagons (#368).** The middle hexagon and the three
  rings round it are the server's own: shared ground for the Keep (see
  [The Keep](keep.md)) and the ways down to dungeons, about 535 m across
  (1070 blocks). Nobody can build, break or chip anywhere in the Heart,
  the host included. Players' hexagons are in the ring round the Heart
  (ring 4, 24 places), placed in order round it so the land stays
  compact. The first place is straight south of the Heart, facing the
  Keep's gate, and the places go on round towards the west. The 18
  places are the first 18 of ring 4. The Keep fills the Heart: its courtyard, the Hearthyard, will hold the ways
  down to dungeons, a quest board and the heart's hearth. Built so far
  (#383): the Keep's shell in plain stone on its Crag, a 60 m cliff in the
  middle of the Heart; the land round it, with the Rim Road, is natural
  land, and the heart's hearth comes back in the Hearthyard (K2). Since
  K5 (#429) the Hearthyard has its fountain and giant's statue, keepers'
  houses, an old oak, market stalls and lamps; four arches into the
  middle ward's terrace are the ways to the dungeons (walk in, then F),
  and the quest board stands at the great stair's foot (its bounties are
  K10). K6 (#430) opened the insides: the furnished Great Hall, four ward
  buildings, four towers to climb and the gallery under the middle ward.
  K8 (#444) hid 12 rooms in its walls: behind cracked stone a keeper
  pushes, doors a lever opens and closes, and iron bars three keys
  unlock. Each has a tell a child can see, and walking in finds it (XP and
  a Codex entry). Doors are shared by everyone in the world; keys and
  finds are each keeper's own.
- **The road rule.** From the middle of a player's hexagon a road runs to
  the middle of each neighbouring player's hexagon that exists, and is made
  when the neighbour is placed. It sways gently from side to side. Each
  player's hexagon also has a straight road in through the Heart to the
  **Rim Road**, a ring road inside the Heart, 161 m from its middle, where the
  Keep's Chasm will be. From the Rim Road a path runs north on the line of
  the Keep's Causeway to the foot of the Keep's Crag (the Causeway
  replaces it). The
  owner cannot block a road. A road is 3 m wide, follows the ground,
  bridges water, and the ground beside it is eased to meet it; the owner
  may later choose what it is paved with.
- **A ring of fogged land round the edge.** Past every outer edge of the
  players' land lies one more hexagon of generated terrain that nobody
  controls, covered in fog of war: ring 4 round the Heart before its
  places are taken, and ring 5 past the players' land. The land is really
  there, so the world
  fades into mist and does not end at an invisible wall. Players can look
  at it and cannot enter it: the border of the players' land stops them.
  Nobody can build, break or chip in it.
- **A new place's hexagon comes out of the fog.** When a host raises the
  capacity, a fogged hexagon becomes land for each new place: its fog lifts,
  a road goes through, and a new fogged hexagon is generated wherever the
  edge has moved out.

- **Wildlife (#387).** Harmless animals live all over the land, the
  heart included: rabbits and deer in the open, squirrels and deer in the
  woods, frogs on the shores of ponds, fish in them, songbirds and crows
  on trees, roofs and walls and in flocks crossing the sky, and
  butterflies over the grass. A hedgehog and a fox are out at dusk and in
  the early morning, often near a player's hearth (#504): the hedgehog rolls
  into a ball and peeks out again, and the fox sits, looks back and leaps on
  nothing in the grass. By night fireflies and owls come out and
  the day's animals rest. They react to keepers: a
  keeper who walks can come close, one who sprints sends them off, and
  birds take off together. They never block building, fighting or
  movement, and nothing can harm them: there is no defeat or blood. Each
  player's computer places them from the world seed, so friends see much
  the same animals. Later: Codex entries for spotting each animal,
  feeding or petting, pets, crows round the Keep's towers, and animals
  that follow the biome.

![Seven hexagons placed in order of joining, each with its own biome, and dirt roads between their middles](images/hex-plan.png)

The picture is a plan, not the game, and not to scale: a heart and six
players' hexagons on open land, with the fogged land round them in grey. It
is from before #368: today the Heart is the middle and three rings of
small hexagons, and the players' hexagons are in the ring round it.

Proposed, not yet decided:

- **Biome is climate, not ground.** Choosing a biome changes colours, ground
  cover, trees that grow, weather and creatures. It never reshapes the land,
  so it never damages what is built. Borders between biomes blend over a few
  metres.
- **Claiming.** A hexagon's middle is a hearth, lit with an ember. Its light
  is what keeps the dark off the land.

Open:

- Who plays on one server: family and friends, or strangers too?
- Can a player earn a second hexagon?
- Can an owner let named friends build on their land?
- Can monsters, weather or the dragon damage a player's land?
- Does anything live in the fogged land? Harmless wildlife (#387) does
  not: it lives only on placed land. Tyson's lean, 15 December 2026:
  no fighting is needed outside dungeons for now; monsters in the open
  world may be added later. See "Action bar" in
  [User interface standards](ui.md#action-bar) for what this means for
  the two modes. **Decided for the heart** (20 December 2026, #369): yes,
  monsters live in the Keep's wards, towers and caverns, with enemy levels
  that rise with height and depth; its courtyard, the Hearthyard, is
  always safe ([The Keep](keep.md), "What is inside"). **Built for the
  wards** (K9, #443): six wards on the land, from the Garden Ward (levels
  1 to 3) beside the Hearthyard to the Spire Court (8 to 10) on the
  citadel. A ward wakes as a keeper comes near and sleeps when nobody is
  there; at most 40 creatures are awake, 10 in a ward. A keeper who falls
  there waits in a Hearth-Bubble (above); nothing is lost.
- What happens to the hexagon of a player who stops playing?

## Goals

- **Each session:** run a dungeon, bring back embers and materials, improve something.
- **Each year:** get the keep ready before winter.
- **The long game:** grow strong enough to cross the ice and face the dragon.
- **After the dragon:** it returns stronger, which gives harder versions to chase.
  This and the line above are from before quest 24, and wait for open question 1.

## Building

Decided:

- **A player's land is for creative expression and freedom.** Building
  and landscaping cost nothing: no materials are used up, and no ember
  essence. Blocks are without limit on a player's own land.
- **Decorations are unlocked by challenges.** Each tier has challenges.
  Completing one unlocks something new to build with on the player's
  land: a patterned building block, a new kind of tree, a statue of an
  enemy they faced.
- **What a challenge unlocks is for show.** It gives no power in a fight.
  A player's land shows what they have done.
- **Challenges are known, and they are extras.** A player can see every
  challenge of a tier and what it unlocks. Nothing has to be chosen or
  declared before a run: a challenge is earned whenever its conditions
  are met. A party may earn more than one in the same run.
- **A challenge is a different and harder way to play.** Each one asks
  the player to tackle the tier in a way of its own: a "hard mode" of a
  fight, such as leaving a boss's lesser enemies alive and defeating the
  boss first. It is not a count of things done many times.
- **A decoration is placed only on the land of the player who unlocked
  it.** It cannot be given to a friend or placed on their land.
- **The spring tier's nine challenges are decided.** The content lead
  wrote them for players 6 and up
  (#90; the data is `data/challenges/spring.json`):

| Challenge | What to do | Unlocks |
|---|---|---|
| Let them grow | Beat the nature elemental without breaking any of its seedlings | A statue of the elemental |
| Root and branch | Break every seedling first, then beat the elemental | The statue in gold |
| Untouched garden | Finish the glasshouse without breaking any glass | A patterned glass block |
| Against the flood | Finish the root cellar before the water goes down | A water lily that grows on ponds |
| Lights out | Finish the hollow under the old tree without lighting a lantern | A lantern in the tier's colour |
| Two is plenty | Beat the elemental with just 2 players, while it is strong enough for 4 | Banners of the tier |
| Wrong tools | Beat the elemental with no fire staff in the party | A blossom tree |
| Brave and bold | Finish a dungeon alone without using your shield or dodge skill | A mosaic block of petals |
| Alone in the garden | Beat the nature elemental all by yourself | A lone-keeper's banner |


Proposed, not yet decided:

- A tier has about eight challenges. Each player completes their own.
  Once unlocked, a decoration can be used without limit.
- Every member of the party who was in the run earns the challenge.

Sizes and tools:

- Blocks are 0.5 m, so a player is about 3 blocks tall. Doors are 3 blocks
  high and 2 wide; 4 high for a grand one.
- Tools place or dig a 2×2×2 group at a time by default, so building is not slow.
  R makes the brush bigger and T smaller: 1/8, 1/4, 1/2, 1, 2, 3, 4, 6 and 8
  blocks a side (owner, 18 December 2026: more sizes between the smallest
  and the largest; #280: 2 stays the default).
- The brushes under a block place or break a cube of small cubes, 1/8 of a
  block on each side (about 6 cm): 1, 2 by 2 by 2, or 4 by 4 by 4 of them,
  lined up inside the block. A block holds small cubes of up to 16 block
  types (#459).
- Players put small things (lamps, signs, doors, plants, friends) on what
  they build, made of 3 cm pieces, and paint what is built without changing
  its shape (#459 part 5, [Fine building](fine-building.md)).
- Bodies stand on small cubes and bump into them one by one (owner, 18
  December 2026): on chipped or carved ground a body walks at the height
  of what is left.
- The brush is anchored to the face the player aims at, not to a world grid
  (#280). A place grows out from that face; a break digs into it from the
  aimed block. Across the face the brush is centred on the aimed block; a
  brush of 2 or 4 has no middle block, so it leans to the side of the aimed
  block the aim crossed (exactly half way leans to the higher side). A
  preview shows exactly what the next break and place change, in danger
  orange where it would be refused (see "Build mode aim and preview" in
  `ui.md`).
- Building aims from the middle of the screen.
  A press acts at once and a held button repeats 5 times a second. Chipping
  lasts while C is held.
- A player can edit their own hexagon only (see "The land"). Dungeon blocks
  cannot be built on or broken, so players cannot dig around a fight.
  Hits carve only the top 2/8 of a dungeon's floor, and never its paths,
  doorways, stairs or blocks flagged as important (see "Shapes can mark
  the world").

## Open questions

Questions about how the screens look and behave, and the choices still to
make there, are in [User interface standards](ui.md#open-decisions).

1. Decided and built in 2.5 (#473): the dragon is no villain. It took the fire to
   keep its egg warm, and was too shy to ask ([The story](#the-world)). It has no
   attack, and in quest 24 nobody can wake it or be hurt. **Still open:** how
   the fire, or its warmth, comes back upstairs, when the egg hatches, what the
   giants once went past the dragon for, and what then becomes of the final fight that
   this document sketches. No quest promises an answer.
2. What is the dragon's name? Its letters say only "D." What it looks like is
   built: huge, round and soft, in cream and gold ([The dragon](dragon.md)).
3. Who lived in the valley before, and what happened to them? Decided for the Keep: the
   giants of its household did, and they fell asleep as the fire went out.
   The quests wake them one after another, and in quest 25 all who were helped sit
   down to one supper with their keeper, who has a seat there for good. Open: the
   people of the ruins below, and why the giants' old footprints go on past the dragon.
4. Are there friendly characters in the keep? Yes: Pip, the Old Keeper and
   the household of giants ([the cast](cast.md)), who sing the dragon's lullaby
   with the keeper in quest 23. Decided: none of them sells
   or makes gear; the hearth does that. Whether traders of other things
   stand in the Keep's Hearthyard is open ([The Keep](keep.md), "Open").
5. Decided, 25 December 2026 (Tyson): Emberkeep is **third-person only**.
   Third person is the sole camera mode. First-person view, first-person
   viewmodels, and every camera-mode toggle (the V key and the Settings
   **Camera view** row) are removed. All combat (melee, bow and staff aiming,
   Perfect Parry and the dodge roll), building and block placement, and the
   camera in tight indoor and dungeon spaces (it pulls in smoothly at walls,
   without snapping or hiding the player) are designed 100% for third person,
   where the shapes on the ground are easy to see and players see their
   character, gear and capes. Decided: the character has human proportions in a
   heroic style (about six heads high, long legs, defined shoulders, a
   neck, and a face with sculpted brows, nose and mouth), and is
   sculpted from voxels large enough to read at a distance, with armour and weapons as the main thing to
   chase. Three gear sets are in the game to show the range (F6 switches
   between them). The gear slots are proposed in "Gear". Decided and built: parts can be sculpted
   in a voxel editor and loaded from files (see [Models](models.md)).
6. How long is a season in real time?
7. Closed: Tab is not needed to pick targets, because skills are aimed
   shapes. Holding Left Alt frees the mouse; Tab opens the Game Guide
   (18 December 2026).
8. Decided, 18 December 2026 (owner, #284; this replaces the 15 December
   rule "aimed toward the cursor"): every skill is aimed toward the
   centre of the screen. Aiming is always from the third-person view (see 5).
   In fighting mode the mouse is captured, as in build mode, and turns the
   character and the camera together; a reticule marks the middle of the
   screen. A cone or a line starts at the player and points the way the
   camera looks. A placed shape lands on the ground under the reticule,
   held to the skill's maximum range; aimed above the horizon or past the
   range, it lands at the maximum range the camera's way. Holding Left Alt
   frees the mouse, to click the fighting bar (Tab did this until
   18 December 2026). Built (#284): the swing's sector, the
   shield slam's strip and every step of the combo face the camera's way,
   as the skill is aimed and as the blow goes. The `Strike` carries the
   aim's way and the server judges the hit that way; `Moved` carries it
   too, so other games see the twist follow the camera (no protocol
   change). A blow turns the body to face the aim when it is more than
   20° off; the upper body turns toward the aim and the hips follow past
   45°, also when the mouse turns the camera while the player stands
   still (see [movement.md](movement.md), `aim`). No skill is a placed
   shape yet; the rule is built and tested (`placedAt`).
9. Decided: the world stays blocky. Blocks are 0.5 m cubes. A sun, shadows
   and sculpted voxel ground cover make it richer. A softened, sloped
   ground was tried and dropped.
10. Decided: damage can take part of a block. Every block is a grid of 8 by
    8 by 8 small cubes, and a hit knocks a piece out (C in the game today).
    Hits carve the top 2/8 of the floor in the training grounds and
    dungeons, carves drop nothing, and they grow back (see "Shapes can
    mark the world"). Creatures' attacks carve too. Still open: whether
    tools or the dragon chip blocks. Aiming treats a carved or chipped
    block as whole. Movement does not (owner, 18 December 2026): a body
    walks at the height of the small cubes that are left.
11. How does a player earn more land, for example a second hexagon?
    Decided later (Tyson, 20 December 2026, #368). Today each player has
    one hexagon of 1.25 acres.
