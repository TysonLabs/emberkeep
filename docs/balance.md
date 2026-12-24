# Balance

How the 16 weapons, the parties, the Twists and the quests compare (#475, #488), and what was
tuned for 2.5. **Robots played all of it, not people.** A robot steps out of what it sees, never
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
| Sword & Shield | 0:22 | 0:48 | 1:09 | 2:29 | 1:13 | 2:30 |
| Great Axe | 0:24 | 0:42 | 1:10 | 2:21 | 1:17 | 2:29 |
| Twin Daggers | 0:29 | 0:47 | 1:16 | 2:30 | 1:20 (1 down) | 2:25 |
| Spear | 0:22 | 0:43 | 1:07 | 2:32 | 1:16 (1 down) | 2:34 |
| Bow | 0:46 | 1:16 | 1:40 | 3:00 | 1:39 (5 down) | 3:01 (4 down) |
| Sling | 0:35 | 1:12 | 2:01 | 3:14 | 2:02 (3 down) | 3:16 (5 down) |
| Throwing Axes | 0:40 | 1:08 | 1:51 | 3:06 | lost 1:50 (8 down) | 3:10 (5 down) |
| Crossbow | 0:42 | 1:12 | 1:59 | 2:35 | 2:00 (6 down) | 2:35 |
| Fire Staff | 0:45 | 1:07 | 1:33 | 2:21 | 1:31 (4 down) | 2:20 |
| Frost Staff | 0:34 | 1:01 | 1:29 | 2:27 | 1:34 | 2:27 |
| Stone Wand | 0:38 | 1:01 | 1:27 | 2:09 | 1:25 (1 down) | 2:08 |
| Storm Rod | 0:29 | 0:57 | 1:19 | 2:32 | 1:22 (3 down) | 2:38 |
| Ember Censer | 0:41 | 1:21 | 1:58 | 4:37 | 2:04 | 4:46 |
| Herb Satchel | 0:46 | 1:15 | 2:17 | 4:06 | 2:32 | 4:08 |
| Warding Bell | 0:38 | 1:19 | 2:21 | 4:59 | 2:22 | 4:58 |
| War Drum | 0:33 | 1:07 | 1:46 | 3:58 | 1:59 (4 down) | lost 3:33 (5 down) |

Families differ on purpose. Melee is quick and stands in harm's way, ranged takes longer from afar, magic is
quickest at the boss, and support is slowest alone because its worth is in friends.

## In twos

Each weapon with each of the 12 of the other families, both careless. The mean, and the quickest to the slowest.

| Weapon | Glasshouse | Hollow | Elemental |
|---|---|---|---|
| Sword & Shield | 0:45 (0:34–0:54) | 1:10 (0:59–1:22) | 2:05 (1:44–2:25) |
| Great Axe | 0:45 (0:37–0:51) | 1:09 (0:34–1:28) | 2:05 (1:42–2:28) |
| Twin Daggers | 0:49 (0:41–0:53) | 1:19 (1:05–1:31) | 2:04 (1:46–2:24) |
| Spear | 0:45 (0:39–0:52) | 1:17 (1:05–1:28) | 2:08 (1:47–2:36) |
| Bow | 0:55 (0:43–1:14) | 1:20 (1:01–1:43) | 2:15 (1:53–2:45) |
| Sling | 0:54 (0:39–1:03) | 1:23 (0:52–1:59) | 2:17 (1:53–2:49) |
| Throwing Axes | 0:55 (0:40–1:12) | 1:27 (1:10–1:52) | 2:15 (1:55–2:47) |
| Crossbow | 0:55 (0:45–1:06) | 1:32 (1:16–2:00) | 2:06 (1:45–2:39) |
| Fire Staff | 0:55 (0:42–1:12) | 1:17 (0:52–1:42) | 2:03 (1:50–2:22) |
| Frost Staff | 0:50 (0:40–0:57) | 1:19 (1:05–1:34) | 2:06 (1:51–2:33) |
| Stone Wand | 0:53 (0:41–1:01) | 1:19 (0:58–1:30) | 1:56 (1:42–2:21) |
| Storm Rod | 0:46 (0:37–0:55) | 1:17 (1:02–1:31) | 2:08 (1:53–2:29) |
| Ember Censer | 0:56 (0:46–1:08) | 1:24 (1:14–1:42) | 2:29 (2:09–2:49) |
| Herb Satchel | 0:56 (0:48–1:04) | 1:35 (1:21–2:00) | 2:25 (2:07–2:45) |
| Warding Bell | 0:54 (0:42–1:03) | 1:32 (1:16–1:52) | 2:28 (2:09–2:48) |
| War Drum | 0:59 (0:34–1:14) | 1:28 (0:34–1:50) | 2:30 (2:16–2:45) |

Of these 288 runs, 4 were lost, 3 of them with a War Drum. **Known and left as it is:** played again 144
times, a careless melee weapon with a War Drum lost 14, most of them in the Hollow; with any other support weapon it lost none
of 72. The drum neither mends nor wards, and it stands close. More haste, a longer Stomp and a stronger March did not change that much, and made
it too quick alone. A clean dodge makes up for it, and a lost room starts again. Watch for it with people.

## In fours

Sixteen parties, in which every two weapons of different families meet once, all careless. All win everywhere.

| Party | Cellar | Glasshouse | Hollow | Elemental |
|---|---|---|---|---|
| Sword & Shield, Bow, Fire Staff, Ember Censer | 0:27 | 0:46 | 1:02 | 1:51 |
| Sword & Shield, Sling, Frost Staff, Warding Bell | 0:24 | 0:40 | 1:10 | 1:53 |
| Sword & Shield, Throwing Axes, Stone Wand, War Drum | 0:21 | 0:44 | 1:05 | 1:46 |
| Sword & Shield, Crossbow, Storm Rod, Herb Satchel | 0:24 | 0:42 | 1:06 | 1:52 |
| Great Axe, Bow, Frost Staff, Herb Satchel | 0:22 | 0:42 | 1:05 | 1:54 |
| Great Axe, Sling, Fire Staff, War Drum | 0:20 | 0:43 | 1:11 (1 down) | 1:48 |
| Great Axe, Throwing Axes, Storm Rod, Warding Bell | 0:19 | 0:36 | 1:07 | 1:53 |
| Great Axe, Crossbow, Stone Wand, Ember Censer | 0:21 | 0:43 | 1:02 | 1:42 |
| Twin Daggers, Bow, Stone Wand, Warding Bell | 0:26 | 0:46 | 1:18 | 1:48 |
| Twin Daggers, Sling, Storm Rod, Ember Censer | 0:23 | 0:40 | 1:10 | 1:54 |
| Twin Daggers, Throwing Axes, Fire Staff, Herb Satchel | 0:28 | 0:47 (1 down) | 1:19 | 1:53 |
| Twin Daggers, Crossbow, Frost Staff, War Drum | 0:24 | 0:43 | 1:12 (4 down) | 1:47 |
| Spear, Bow, Storm Rod, War Drum | 0:22 | 0:36 | 1:11 | 1:53 |
| Spear, Sling, Stone Wand, Herb Satchel | 0:25 | 0:44 | 1:14 | 1:49 |
| Spear, Throwing Axes, Frost Staff, Ember Censer | 0:24 | 0:43 | 1:07 | 1:54 |
| Spear, Crossbow, Fire Staff, Warding Bell | 0:25 | 0:47 | 1:13 | 1:47 |

## What was tuned

| Weapon | What | Was | Is | Why |
|---|---|---|---|---|
| Crossbow | Big Wind-Up, three clicks | 14, 28, 48 | 14, 26, 42 | 19% quicker than the Bow at the boss |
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

## Not measured

- Anything with people: fun, whether it is clear, whether a child can name what helped them.
- The Old Keeper and mixes in these tables: the robots do neither. Their own tests hold their strength.
- Any party with two weapons of one family: the game does not let one into a dungeon.
- Join size with quests running.

**Frame time** (24 December 2026, one Mac, 1920x1080, High, a still view, one run each; median / slowest 1%): the feast with everybody 1.9 / 2.3 ms,
the way over the roofs 1.1 / 1.5 ms, the well with the wool 8.7 / 11.8 ms. By the hearth it is 10.3 / 11.5 ms with no quest and 10.5 / 12.9 ms with a
large chair and the Captain.
