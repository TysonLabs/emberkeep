# Balance

How the 16 weapons, the parties, the Twists and the quests compare (#475, #488), and what was
tuned for 2.5 and 2.6. **Robots played all of it, not people.** A robot steps out of what it sees, never
gets bored and never forgets a key. So this page can say that two weapons are as quick as each other. It cannot
say which one is fun, or whether a child sees what is going on. [A playtest for a family](playtest-family.md) asks that.

## The rules

| Rule | Held by |
|---|---|
| Alone, a weapon is within 15% of the first weapon of its family, in the dungeons and at the Nature Elemental | `TestEveryWeaponDoesItsJob` |
| Every party of four different families calms the Elemental, the slowest in at most a quarter more time than the quickest | `TestNoPartyIsTheOnlyOne` |
| The two Twists of a pair are within 10% of each other at their skill's job, for each of the 16 weapons | `TestTwistPairsAreBalanced` and each weapon's own balance test |
| All 25 quests give at most a third of the XP to level 10 | `TestQuestsAreNotTheMainRoad` |
| Robots play all 25 quests in order from a new keeper to the feast, one alone and four together, in one world | `TestWholeCareer` |
| Who only plays quests does not beat the Elemental | `TestQuestsAloneDoNotBeatTheElemental` |
| The harm the Codex tells is the harm in the weapon's file | `TestTheCodexTellsTheWeaponsHarm` |

They are in `internal/server`: `whole_balance_test.go`, `whole_career_test.go`, `whole_codex_test.go`. The numbers they
play with are those of `data/weapons`. To print the tables again (5 minutes, then a few seconds):

```sh
EMBERKEEP_WHOLE_TABLE=1 go test ./internal/server -run TestWholeTable -v
go test ./internal/server -run TestWholeCareer -v
```

## Alone

Minutes from the first door to the last foe, the mean of five runs; the test takes 24, with dice of its own. The levels are those a player has there: 1 in the
Cellar, 4 in the Glasshouse, 6 in the Hollow, and 9 with an uncommon weapon at the Elemental. Only the four starters
can be had at level 1; the others' times in the Cellar are to compare. **Careless** robots miss every fourth
shape under them. "Down" counts falls in all five runs; "lost" means that at least one run was not won.

| Weapon | Cellar | Glasshouse | Hollow | Elemental | Hollow, careless | Elemental, careless |
|---|---|---|---|---|---|---|
| Sword & Shield | 0:24 | 0:47 | 1:11 | 2:29 | 1:13 | 2:30 |
| Great Axe | 0:25 | 0:44 | 1:20 | 2:21 | 1:18 | 2:29 |
| Twin Daggers | 0:29 | 0:47 | 1:21 | 2:30 | 1:16 (1 down) | 2:25 |
| Spear | 0:23 | 0:44 | 1:09 | 2:32 | 1:13 | 2:34 |
| Bow | 0:46 | 1:12 | 1:34 | 3:06 | 1:41 (3 down) | 3:05 (4 down) |
| Sling | 0:35 | 1:13 | 1:53 | 3:08 | 1:55 (3 down) | 3:10 (5 down) |
| Throwing Axes | 0:37 | 1:12 | 1:52 | 3:06 | 1:55 (8 down) | 3:11 (5 down) |
| Crossbow | 0:40 | 1:06 | 1:59 | 2:41 | 1:58 (6 down) | 2:41 |
| Fire Staff | 0:44 | 1:07 | 1:33 | 2:21 | 1:29 (3 down) | 2:20 |
| Frost Staff | 0:31 | 1:00 | 1:32 | 2:27 | 1:32 (3 down) | 2:27 |
| Stone Wand | 0:38 | 1:04 | 1:21 | 2:09 | 1:21 | 2:08 |
| Storm Rod | 0:31 | 0:56 | 1:23 | 2:32 | 1:20 (2 down) | 2:38 |
| Ember Censer | 0:44 | 1:20 | 1:56 | 4:37 | 1:57 | 4:46 |
| Herb Satchel | 0:43 | 1:14 | 2:26 | 4:05 | 2:33 | 4:08 |
| Warding Bell | 0:39 | 1:15 | 2:22 | 4:59 | 2:22 | 4:58 |
| War Drum | 0:33 | 1:05 | 1:53 | 3:58 | 1:55 (5 down) | lost 3:33 (5 down) |

Families differ on purpose. Melee is quick and stands in harm's way, ranged takes longer from afar, magic is
quickest at the boss, and support is slowest alone because its worth is in friends.

## In twos

Each weapon with each of the 12 of the other families, both careless. The mean, and the quickest to the slowest.

| Weapon | Glasshouse | Hollow | Elemental |
|---|---|---|---|
| Sword & Shield | 0:46 (0:40–0:51) | 1:08 (0:54–1:16) | 2:05 (1:44–2:25) |
| Great Axe | 0:43 (0:35–0:51) | 1:11 (1:01–1:20) | 2:05 (1:42–2:28) |
| Twin Daggers | 0:46 (0:37–0:54) | 1:15 (1:05–1:25) | 2:04 (1:46–2:24) |
| Spear | 0:43 (0:34–0:51) | 1:12 (1:00–1:21) | 2:07 (1:47–2:36) |
| Bow | 0:55 (0:40–1:09) | 1:15 (0:32–1:46) | 2:12 (1:53–2:43) |
| Sling | 0:54 (0:41–1:16) | 1:17 (0:33–1:37) | 2:14 (1:52–2:46) |
| Throwing Axes | 0:55 (0:42–1:08) | 1:18 (0:37–1:46) | 2:14 (1:54–2:46) |
| Crossbow | 0:54 (0:40–1:12) | 1:27 (1:11–1:44) | 2:07 (1:47–2:38) |
| Fire Staff | 0:57 (0:43–1:17) | 1:10 (0:33–1:32) | 2:03 (1:50–2:22) |
| Frost Staff | 0:51 (0:38–1:04) | 1:17 (1:04–1:29) | 2:05 (1:51–2:33) |
| Stone Wand | 0:55 (0:41–1:07) | 1:23 (1:01–1:41) | 1:56 (1:42–2:21) |
| Storm Rod | 0:46 (0:34–0:55) | 1:12 (0:32–1:33) | 2:07 (1:53–2:29) |
| Ember Censer | 0:59 (0:43–1:08) | 1:23 (1:11–1:46) | 2:29 (2:09–2:46) |
| Herb Satchel | 0:56 (0:41–1:09) | 1:30 (1:14–1:46) | 2:24 (2:07–2:38) |
| Warding Bell | 0:54 (0:44–1:03) | 1:28 (1:13–1:44) | 2:28 (2:09–2:44) |
| War Drum | 1:00 (0:43–1:17) | 1:23 (0:52–1:43) | 2:30 (2:16–2:44) |

Of these 288 runs, 6 were lost, 2 of them with a War Drum. **Known and left as it is:** played 144
times for 2.5, a careless melee weapon with a War Drum lost 14, most of them in the Hollow; with any other support weapon it lost none
of 72. The drum neither mends nor wards, and it stands close. More haste, a longer Stomp and a stronger March did not change that much, and made
it too quick alone. A clean dodge makes up for it, and a lost room starts again. Watch for it with people.

## In fours

Sixteen parties, in which every two weapons of different families meet once, all careless. All win everywhere.

| Party | Cellar | Glasshouse | Hollow | Elemental |
|---|---|---|---|---|
| Sword & Shield, Bow, Fire Staff, Ember Censer | 0:25 | 0:48 | 1:05 | 1:50 |
| Sword & Shield, Sling, Frost Staff, Warding Bell | 0:23 | 0:41 | 1:01 | 1:53 |
| Sword & Shield, Throwing Axes, Stone Wand, War Drum | 0:23 | 0:46 | 1:11 (3 down) | 1:46 |
| Sword & Shield, Crossbow, Storm Rod, Herb Satchel | 0:24 | 0:42 | 1:12 | 1:52 |
| Great Axe, Bow, Frost Staff, Herb Satchel | 0:22 | 0:40 | 1:09 | 1:54 |
| Great Axe, Sling, Fire Staff, War Drum | 0:22 | 0:43 | 1:08 (1 down) | 1:47 |
| Great Axe, Throwing Axes, Storm Rod, Warding Bell | 0:22 | 0:40 | 1:08 | 1:53 |
| Great Axe, Crossbow, Stone Wand, Ember Censer | 0:22 | 0:45 | 1:11 | 1:43 |
| Twin Daggers, Bow, Stone Wand, Warding Bell | 0:26 | 0:47 | 1:11 | 1:48 |
| Twin Daggers, Sling, Storm Rod, Ember Censer | 0:24 | 0:40 | 1:14 | 1:53 |
| Twin Daggers, Throwing Axes, Fire Staff, Herb Satchel | 0:30 | 0:47 | 1:23 | 1:53 |
| Twin Daggers, Crossbow, Frost Staff, War Drum | 0:23 | 0:43 | 1:12 (2 down) | 1:48 |
| Spear, Bow, Storm Rod, War Drum | 0:22 | 0:42 | 1:03 | 1:54 |
| Spear, Sling, Stone Wand, Herb Satchel | 0:25 | 0:45 | 1:15 | 1:48 |
| Spear, Throwing Axes, Frost Staff, Ember Censer | 0:23 | 0:42 | 1:09 | 1:54 |
| Spear, Crossbow, Fire Staff, Warding Bell | 0:26 | 0:46 | 1:16 | 1:48 |

## What was tuned

| Weapon | What | Was | Is | Why |
|---|---|---|---|---|
| Crossbow | Big Wind-Up, three clicks | 14, 28, 48 | 14, 26, 42 | 19% quicker than the Bow at the boss |
| Crossbow (2.6) | Big Wind-Up, at the third click; Back in Stock | 42; 23 | 40; 19 | 16% quicker than the Bow at the boss; worth a fifth more than Washing Line |
| Sling (2.6) | Sticky Jam; Giant Marble; Help from a Friend | 12; 40; 48 | 14; 44; 52 | 18% slower than the Bow at the boss at level 9 |
| Fire Staff (2.6) | Snowball Effect | 34 | 31 | Worth 15% more than Three Little Fires |
| Stone Wand | Brick; Up You Go | 10; 34 | 9; 35 | 19% quicker than the Fire Staff in the dungeons |
| Storm Rod | Spark; Leapfrog; its hops; Static Socks, a star; how far it reaches | 10; 24; 5 blocks; 8; 3 blocks | 9; 20; 4 blocks; 7; 2.5 blocks | 28% quicker in the dungeons |
| | Pass the Spark, a star; Hair-Raising floats for | 7; 1.5 s | 8; 1.3 s | 18% behind Hair-Raising with the smaller circle |
| War Drum | Grand Parade | 40 | 34 | 20% quicker than the Ember Censer at the boss |
| Throwing Axes | Dinner Gong | 3 harm | 1 harm | Worth more than the other of its pair |
| Twin Daggers | One More Thing; Moth Coat | 11 harm; 2 s | 8 harm; 1.5 s | The same |
| Sling | Sticky Jam, once | 6 | 12 | 17% slower than the Bow in the dungeons |
| Spear | Perch, its thump; Walking Fence | 11; 10 | 10; 11 | 10 to 14% from the other of its pair, over 72 fights |
| Great Axe | Third Helping mends | 10 | 12 | The same |
| Fire Staff | Popcorn, at its end | 11 | 10 | The same |
| Herb Satchel | Walking Teapot, its circle | 2.5 | 4.5 | Worth a third of One for the Road |
| | Two Straws, each half second | 4 | 3 for each of two | Worth three times Hiccups |
| | Hiccups | 2.5 round, 1 block | 3 round, 2 blocks, and a wait of 9 s, not 14 | The same |
| | It Clings | 3 s | 1.5 s | Worth half as much again as Aaa-choo! |
| | Aaa-choo! | 3 harm | 12 harm | The same |
| | Group Hug | no harm more | 5 harm | Worth less than After You |

Two Straws is the better with a friend near, and Hiccups alone.

**2.6: shots go to the place under the reticle (#505).** The robots aim at the middle of their foe, and the aim help no longer pulls
a shot off to a seedling beside the boss. That made some shots worth more, and the four lines marked 2.6 bring them back. Two tests
of the Bow's family changed too. They took one fight from one place, and at that place the numbers were kind: from six other
places the Crossbow was 17 to 25% behind the Bow at level 10. Now they take the mean of three places, and the robot with the Crossbow has its
four strongest skills on the bar, as the one with the Sling had.

## Quests and XP

Level 10 takes 4070 XP. Quests may give a third, 1356. They gave 4640 for the first 17 alone, so a keeper could reach
level 10 without a dungeon. Now the 17 give **1010** and 18 to 25 give **345**, 1355 in all:

| Quest | XP |
|---|---|
| 18 A Playhouse, Please; 19 Window Box Wars; 20 A Chair for Someone Large | 25 each |
| 21 Who Took the Blankets?; 22 The Careful Scratches; 23 The Lullaby | 40 each |
| 24 The Warm Thing Under the Mountain; 25 A Seat at the Table | 75 each |

A robot played all 25 in order with the Sword & Shield, and went into a dungeon whenever a quest wanted a level it did
not have. XP, level, runs and Power are measured, those of the keeper alone. **The time is a guess** in hours: the robot's own time, the
time a new reader takes for the words, and 12 minutes for a dungeon.

| After | Quests' XP | All XP | Level | Runs | Weapons | Power | Guess, alone | Guess, as four |
|---|---|---|---|---|---|---|---|---|
| 4. Pip's lessons | 160 | 160 | 1 | 0 | 4 | 100 | 0:11 | 0:11 |
| 5. Better Together | 210 | 210 | 1 | 0 | 4 | 100 | 0:14 | 0:14 |
| 6. The Very Polite Weeds | 290 | 290 | 2 | 0 | 5 | 116 | 0:22 | 0:21 |
| 7. Slightly Overdue | 350 | 1135 | 4 | 2 | 6 | 166 | 0:51 | 0:50 |
| 8. Hit It Until It's a Spoon | 410 | 1275 | 4 | 2 | 7 | 166 | 0:57 | 0:56 |
| 9. Nobody Said Stop | 470 | 1335 | 4 | 2 | 8 | 166 | 1:04 | 1:03 |
| 10. Hide and Seek Champion | 540 | 1705 | 5 | 3 | 9 | 196 | 1:21 | 1:08 |
| 11. The Bell That Forgot Its Song | 640 | 3105 | 8 | 7 | 10 | 270 | 2:17 | 1:51 |
| 12. The House That Went Boo | 700 | 3165 | 8 | 7 | 11 | 270 | 2:23 | 1:57 |
| 13. Soup of the Century | 750 | 3215 | 8 | 7 | 12 | 270 | 2:28 | 2:03 |
| 14. One Boot | 800 | 3265 | 8 | 7 | 13 | 270 | 2:34 | 2:08 |
| 15. The Last Brick | 860 | 3325 | 8 | 7 | 14 | 270 | 2:38 | 2:12 |
| 16. Somebody Moved the Moon | 930 | 3395 | 8 | 7 | 15 | 270 | 2:43 | 2:17 |
| 17. The Statue Who Blinked | 1010 | 3475 | 9 | 7 | 16 | 297 | 2:47 | 2:22 |
| 18. A Playhouse, Please | 1035 | 3500 | 9 | 7 | 16 | 297 | 2:52 | 2:26 |
| 19. Window Box Wars | 1060 | 3525 | 9 | 7 | 16 | 297 | 2:55 | 2:29 |
| 20. A Chair for Someone Large | 1085 | 3550 | 9 | 7 | 16 | 297 | 2:58 | 2:33 |
| 21. Who Took the Blankets? | 1125 | 3590 | 9 | 7 | 16 | 297 | 3:07 | 2:42 |
| 22. The Careful Scratches | 1165 | 3630 | 9 | 7 | 16 | 297 | 3:11 | 2:46 |
| 23. The Lullaby | 1205 | 3670 | 9 | 7 | 16 | 297 | 3:16 | 2:52 |
| 24. The Warm Thing Under the Mountain | 1280 | 3745 | 9 | 7 | 16 | 297 | 3:21 | 2:57 |
| 25. A Seat at the Table | 1355 | 3820 | 9 | 7 | 16 | 297 | 3:26 | 3:02 |
| Level 10 | 1355 | 4070 | 10 | 8 | 16 | 325 | 3:38 | 3:14 |

- As four, two dungeon runs fewer do, for each clear gives more.
- **The long way is from quest 10 to 11:** level 8 asks for four runs, most of an hour. The Odd Jobs (12 to 17) are open
  from level 3 to 7 and fill it. Does a child know that? Ask in the playtest.
- A keeper who never enters a dungeon is level 5 at most after all 25, and cannot calm the Elemental in ten minutes (#422).
- Memories: 24 after quest 17, and 37 after quest 25.
- From quest 11 on no quest asks for a dungeon again. The last 14 are 70 minutes of story, by the guess.

## The bog's pockets (#567)

They are in new worlds only ([The Bubbling Bog](bog.md#which-worlds-have-it)). Pockets come back in 3 to 5 minutes, so each gives little: a Barf Blob 2 XP, a Bog Goblin Mage 5, a
Mossback Swamp Bear 10 and the Three-Headed Barf Hound 20 (`xp_share` in `data/world/encounters.json`). A pocket is 15
to 30 XP; a dungeon run is about 350. By that count a keeper who beats a pocket every two minutes, and never waits,
gets about 700 XP an hour, less than half of what dungeons give. Blobs drop nothing. No robot has fought there, so
all of this is counted, not measured.

## The meadow's pockets (#570)

Not in the game yet, and every number is a proposal for Design. The zone is for levels 1 to 3, so each creature gives
as little as the bog's: a Sproutling 2 XP, an Acorn Slinger 4, a Meadow Snake 3, a Glasswing Moth or a Vine Lash 4, the
Brambleback 8 and the Mossy Ruin Golem 20. A pocket is 14 to 24 XP. Level 2 takes 250, so about 13 pockets, or one
dungeon run of about 350. The two pockets nearest the ways in are gentler: 5 or 6 Sproutlings and 1 Acorn Slinger, all of
level 1, with 0.8 of their health and 0.7 of their harm. The conservatory's creatures do 0.8 of theirs. Sproutlings,
snakes and vines drop nothing. No kind comes only by night, and there are no more of any by night. All of it is counted,
not measured.

## The crags' pockets (#575)

Not in the game yet, and every number is a first value for Design. The zone is for levels 4 to 6: a Goblin Scavenger
gives 2 XP, a Goblin Sapper 4, a Goblin Shaman 5, a Crag Troll 10 and the Crystal Troll Boss 20. A pack of 5 to 10
goblins is 15 to 27 XP. Level 5 takes 400 from level 4, so about 19 packs, or a little more than one dungeon run of about
350. A keeper who beats a pack every two minutes gets about 630 XP an hour, near the bog's 700. Scavengers drop nothing.
A keeper of level 4 does 15% less harm to a Sapper or a Shaman of level 5, and 30% less to the boss of level 6. All of it
is counted, not measured: no robot has fought a whole pack, so how hard ten goblins are for one keeper is for a playtest.

## The wood's pockets (#576)

Not in the game yet, and every number is a first value for Design. The zone is for levels 7 to 9, and gives what the bog
does: a Lantern-Cap Myconid 2 XP, a Hollow-Gourd Scarecrow and a Shrine-Bound Will-o'-Wisp 5 each, an Amber Treant 10 and
the Elder Owlbear 20. A pocket is 5 to 8 myconids and 1 or 2 leaders, each a scarecrow or a wisp: 15 to 26 XP. By night it has two more myconids,
never past 8, so the most it gives is the same. Myconids drop nothing, and the owlbear drops as a strong enemy does. All of it is counted, not measured: no robot has fought there, so how hard
ten creatures are for one keeper is for a playtest.

## The mountain's packs (#578)

Not in the game yet, and every number is a first value for Design. The zone is for levels 9 and 10. A Skeleton Warrior
gives 4 XP, a Skeleton Mage and a Keep Phantom 5, a Cinder-Scale Hatchling 2, the Obsidian Gargoyle 10 and the Ashen
Dread-Knight 20. The guard on the bridge is 18 to 31 XP, and a vent 8 to 14. By night a guard has one more warrior and a
vent one more hatchling, never past the most, so the most they give is the same. Warriors and hatchlings drop nothing,
and the knight drops as a strong enemy does. All of it is counted, not measured: no robot has fought there, so how hard a
guard of seven is for one keeper is for a playtest.

## The new loot (#604)

Not in the game yet, and every number is a placeholder in `data/gear/catalogue.json`. All of it is counted, not
measured. `go test ./internal/loot -v -run 'Strength|Hour'` prints it again.

**How strong a full set is**, in Power ([Architecture](architecture.md), "Season 1 gear"), without levels: a keeper with
no gear has 100. Attack counts as a weapon's damage percent, defense as armour and health as health. The best gear of
`gear.json` (every piece ember-forged, with its best rolls) has 284, and 350 fully gilded. At level 10, with the weapon at
level 10, that is 700 and 843, and no gear is 280.

| Tier | Common | Uncommon (crafted) | Rare | Epic | Crafted, at level 10 | Crafted: attack, defense, health |
|---|---|---|---|---|---|---|
| Meadow Copper | 139 | 154 | 171 | 188 | 405 | 8, 21, 18 |
| Crag Iron | 182 | 200 | 220 | 240 | 506 | 15, 33, 31 |
| Bog-Hide | 233 | 255 | 277 | 301 | 623 | 22, 45, 44 |
| Amber-Gilt | 293 | 318 | 344 | 372 | 756 | 29, 57, 57 |
| Ashen Obsidian | 362 | 391 | 421 | 452 | 907 | 36, 69, 70 |
| Heartfire Dragonscale | 441 | 474 | 508 | 544 | 1076 | 43, 81, 83 |

The table is for a one-handed weapon and an off-hand piece. A two-handed weapon is within 2% of it. So crafted Amber-Gilt
stands between today's best gear plain and gilded, and the last two tiers go past it: their bosses need more
strength than today's end boss when they are built.

**What an hour gives one keeper.** A pack is 7 ordinary enemies and 1.5 leaders, back 60 to 90 seconds after it falls. A keeper who
waits by one pack beats 34 an hour (75 seconds to come back and 30 to fight), and one who always has the next pack ready
beats 60. Both also beat 4 bosses. The packs of `encounters.json` still take 3 to 5 minutes to come back.

| In an hour | 34 packs | 60 packs |
|---|---|---|
| Materials that drop | 70 | 112 |
| Pieces that drop | 24 | 36 |
| of them Common, Uncommon | 8.0, 8.4 | 14, 12 |
| of them Rare, Epic, Legendary | 5.4, 1.3, 1.3 | 6.9, 1.5, 1.7 |
| Materials if every piece is salvaged | 58 more | 80 more |
| A whole crafted set (150 materials) | 70 minutes; 128 with no salvage | 47 minutes; 80 with no salvage |

A raid boss gives each keeper 17.5 materials, 3 pieces (Rare or Epic) and a unique. The last tier's material comes from the raid
alone, so its crafted set is about 9 wins, or 4 with every piece salvaged.

## Not measured

- Anything with people: fun, whether it is clear, whether a child can name what helped them.
- The Old Keeper and mixes in these tables: the robots do neither. Their own tests hold their strength.
- Any party with two weapons of one family: the game does not let one into a dungeon.
- Join size with quests running.

**Frame time** (24 December 2026, one Mac, 1920x1080, High, a still view, one run each; median / slowest 1%): the feast with everybody 1.9 / 2.3 ms,
the way over the roofs 1.1 / 1.5 ms, the well with the wool 8.7 / 11.8 ms. By the hearth it is 10.3 / 11.5 ms with no quest and 10.5 / 12.9 ms with a
large chair and the Captain.
