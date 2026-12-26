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

The Ember Censer's rows on this page are from before Hearth-Mend and Sanctuary Pulse (#606). After them it takes 3:25 for
the dungeons and 4:34 for the end boss alone (`TestEveryWeaponDoesItsJob`).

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

## The zones' pace (#549)

**A report, not a gate, since 25 December 2026.** Tyson tunes health and harm by how a fight feels, and there is no set time to
the end of the game yet. The zones' creatures then got twice the health, elites and bosses one and a half times, with the same XP
and loot, so the table below is from before that. `EMBERKEEP_ZONE_PACE=1 go test ./internal/server -v -run 'TestZonePaceTable|TestTheZonesKeepTheirPace'` counts it anew.

Tyson wants the zones fast and full of fights, and nobody at the end of the game in an evening. So a cleared pack or
elite is back in 60 to 90 seconds with nobody near, and gives little. The target: the zones alone take a casual keeper
alone about 7 hours from level 1 to 10, and a fast party of four no less than 3.5. `TestTheZonesKeepTheirPace`
(`internal/server/zonepace_test.go`) counts it from the data files, so an edit that breaks it fails there. Before → now:

| Zone | Who | Fighting | Nothing to fight | XP an hour | Hours, level 1 to 10 | Gear an hour (of it from bosses) | Materials an hour | Essence an hour |
|---|---|---|---|---|---|---|---|---|
| Mossy Meadowlands | one, casual | 49% → 66% | 17% → 0% | 1590 → 644 | 2.6 → 6.3 | 6.0 (1.9) → 4.9 (3.7) | 64 → 60 | 269 → 255 |
| Mossy Meadowlands | one, fast | 26% → 50% | 36% → 0% | 1703 → 930 | 2.4 → 4.4 | 6.4 (2.0) → 5.9 (3.9) | 69 → 87 | 289 → 376 |
| Mossy Meadowlands | four, casual | 32% → 56% | 29% → 0% | 1687 → 835 | 2.4 → 4.9 | 6.3 (1.9) → 5.3 (3.6) | 68 → 78 | 284 → 341 |
| Mossy Meadowlands | four, fast | 17% → 34% | 43% → 2% | 1740 → 1019 | 2.3 → 4.0 | 6.4 (2.0) → 6.3 (4.1) | 68 → 96 | 289 → 418 |
| Goblin Crags | one, casual | 81% → 82% | 0% → 0% | 2022 → 490 | 2.0 → 8.3 | 13.0 (1.5) → 6.0 (0.3) | 167 → 82 | 611 → 561 |
| Goblin Crags | one, fast | 60% → 69% | 0% → 0% | 3025 → 834 | 1.3 → 4.9 | 19.9 (3.2) → 10.9 (1.5) | 252 → 136 | 915 → 928 |
| Goblin Crags | four, casual | 70% → 73% | 0% → 0% | 2818 → 724 | 1.4 → 5.6 | 18.6 (3.0) → 10.2 (2.1) | 236 → 117 | 857 → 798 |
| Goblin Crags | four, fast | 41% → 57% | 8% → 0% | 3284 → 1146 | 1.2 → 3.6 | 21.8 (3.6) → 17.7 (5.4) | 275 → 183 | 998 → 1236 |
| The Bubbling Bog | one, casual | 79% → 84% | 1% → 0% | 1899 → 526 | 2.1 → 7.7 | 10.7 (3.6) → 6.8 (3.4) | 68 → 54 | 445 → 423 |
| The Bubbling Bog | one, fast | 45% → 67% | 24% → 0% | 2182 → 875 | 1.9 → 4.7 | 12.2 (3.8) → 13.5 (8.3) | 76 → 89 | 517 → 686 |
| The Bubbling Bog | four, casual | 55% → 75% | 18% → 0% | 2146 → 759 | 1.9 → 5.4 | 12.1 (3.7) → 10.4 (5.8) | 75 → 76 | 513 → 590 |
| The Bubbling Bog | four, fast | 29% → 54% | 38% → 0% | 2253 → 1116 | 1.8 → 3.6 | 12.8 (4.0) → 16.0 (9.3) | 78 → 113 | 540 → 880 |
| Whispering Amberwood | one, casual | 84% → 84% | 0% → 0% | 1717 → 495 | 2.4 → 8.2 | 12.0 (3.1) → 7.5 (4.5) | 41 → 51 | 514 → 473 |
| Whispering Amberwood | one, fast | 68% → 72% | 0% → 0% | 2791 → 818 | 1.5 → 5.0 | 19.6 (5.2) → 10.5 (5.3) | 67 → 83 | 828 → 783 |
| Whispering Amberwood | four, casual | 74% → 77% | 0% → 0% | 2440 → 717 | 1.7 → 5.7 | 17.3 (4.5) → 10.6 (6.2) | 59 → 73 | 736 → 682 |
| Whispering Amberwood | four, fast | 49% → 62% | 5% → 0% | 3172 → 1093 | 1.3 → 3.7 | 22.3 (6.1) → 12.5 (5.3) | 77 → 111 | 936 → 1053 |
| Dragon's Mountain Keep | one, casual | 35% → 83% | 54% → 0% | 922 → 592 | 4.4 → 6.9 | 10.2 (5.9) → 10.6 (9.3) | 42 → 37 | 338 → 382 |
| Dragon's Mountain Keep | one, fast | 18% → 67% | 70% → 0% | 958 → 881 | 4.2 → 4.6 | 10.8 (6.2) → 11.2 (9.3) | 45 → 45 | 364 → 493 |
| Dragon's Mountain Keep | four, casual | 23% → 76% | 66% → 0% | 955 → 799 | 4.3 → 5.1 | 10.8 (6.2) → 11.1 (9.1) | 45 → 45 | 359 → 488 |
| Dragon's Mountain Keep | four, fast | 12% → 55% | 77% → 2% | 973 → 1117 | 4.2 → 3.6 | 11.0 (6.4) → 13.4 (10.6) | 46 → 59 | 365 → 662 |

| All zones, each level in its own | Before | Now |
|---|---|---|
| One, casual | 2.5 h | 7.6 h |
| One, fast | 1.9 h | 4.7 h |
| Four, casual | 2.0 h | 5.4 h |
| Four, fast | 1.8 h | 3.7 h |

**Counted, not measured.** Nobody has played it. In the count keepers walk from the site they are at to the nearest that
is ready and beat its creatures one after another, in 12 worlds for half an hour each, by day. A fast keeper does the harm of the
robots' fights (12 a second in the meadow to 23 on the mountain), a casual one half. It leaves out sprinting, blows that hit several creatures,
resting, and the harm lost against a higher level. A fast party that sprints everywhere is level 10 in 3.3 hours, and one
that does twice the harm in 3.0: up to 1550 XP an hour in the crags. If a playtest shows that, lower `xp_share`. "From
bosses" is low for the slow, for they take the nearest site first and seldom reach the boss.

- **What gives how much.** `xp_share` times 10: a common creature 0.4 to 0.6 XP, a leader 0.8 to 1.2, an elite 2.5 to 3,
  a boss 15. An ordinary pocket gives 3 to 7 XP and a vent 2 to 4, all of it as its last creature falls. A keeper who leaves
  sooner has the XP of those beaten while they were there.
- **Above the zone.** In the meadow, the crags and the bog a keeper two levels above the zone's highest has 75% of its XP, three 50%, and
  four or more 25% (`above_band`). A friend with them has all of theirs.
- **Bosses** still take 3 to 5 minutes (`boss_respawn_s`), and give 15 XP each, down from 20.
- **Loot.** The small creatures still drop nothing. Leaders and elites drop at 65% of their falls in the meadow, 90% in
  the crags, the bog and the wood, and 45% on the mountain (`loot_chance`); bosses always. That holds a casual keeper's essence
  within 20% of what an hour gave before. The pieces and the materials are of the new loot ([below](#the-new-loot-604)).
- **To tune it,** change `xp_share` for XP, `loot_chance` for loot and `respawn_s` for how full the zones are, in
  `data/world/encounters.json`.

## The zones' packs (#567, #570, #575, #576, #578)

Every number is a first value for Design, and no robot has fought a whole pack: how hard one is for one keeper is for a
playtest.

- **The bog** (levels 5 to 7) is in new worlds only ([The Bubbling Bog](bog.md#which-worlds-have-it)). So are the
  other four zones.
- **The meadow** (1 to 3). The two pockets nearest the ways in are gentler: 5 or 6 Sproutlings and 1 Acorn Slinger, all of
  level 1, with 0.8 of their health and 0.7 of their harm. The conservatory's creatures do 0.8 of theirs. There are no
  more of any kind by night.
- **The crags** (4 to 6). A keeper of level 4 does 15% less harm to a Sapper or a Shaman of level 5, and 30% less to the
  boss of level 6.
- **The wood** (7 to 9). A pocket is 5 to 8 myconids and 1 or 2 leaders, each a scarecrow or a wisp. By night it has two
  more myconids, never past 8.
- **The mountain** (9 and 10). Nine sites: the guard on the bridge, two packs in the chasm, four vents, the gargoyle and
  the knight. The guard is 4 creatures for one keeper, 5 for two, 6 for three and 7 for four or more.
  By night a guard or a pack has one more warrior and a vent one more hatchling, never past the most.

## The new loot (#604)

Every number is a placeholder in `data/gear/catalogue.json`. Its pieces and its drops are in the game. All of it is counted, not
measured. `go test ./internal/loot -v -run Strength` prints the strength again.

**How strong a full set is**, in Power ([Architecture](architecture.md), "Season 1 gear"), without levels: a keeper with
no gear has 100. Attack counts as a weapon's damage percent, defense as armour and health as health. The best gear of
`gear.json` (every piece Epic, with its best rolls) has 314, and 394 fully gilded. At level 10, with the weapon at
level 10, that is 749 and 915, and no gear is 280.

| Tier | Common | Uncommon (crafted) | Rare | Epic | Crafted, at level 10 | Crafted: attack, defense, health |
|---|---|---|---|---|---|---|
| Meadow Copper | 139 | 154 | 171 | 188 | 405 | 8, 21, 18 |
| Crag Crystal | 182 | 200 | 220 | 240 | 506 | 15, 33, 31 |
| Bog-Hide | 233 | 255 | 277 | 301 | 623 | 22, 45, 44 |
| Amber-Gilt | 293 | 318 | 344 | 372 | 756 | 29, 57, 57 |
| Ashen Obsidian | 362 | 391 | 421 | 452 | 907 | 36, 69, 70 |
| Heartfire Dragonscale | 441 | 474 | 508 | 544 | 1076 | 43, 81, 83 |

The table is for a one-handed weapon and an off-hand piece. A two-handed weapon is within 2% of it. So crafted Amber-Gilt
stands between today's best gear plain and gilded, and the last two tiers go past it: their bosses need more
strength than today's end boss when they are built.

**What an hour gives one keeper.** More action must not mean faster progress, so a zone gives no more pieces an hour than
`gear.json` gave there before this loot took its place. The table of [the zones' pace](#the-zones-pace-549) has the pieces and the
materials, and this one what a whole crafted set (150 materials) takes, with every piece that drops salvaged.
`TestTheZonesKeepTheirPace` counts both from the data files and holds them: at most the old pieces for each zone and party, and 36
minutes or more for a set. `EMBERKEEP_ZONE_PACE=1 go test ./internal/server -v -run TestZonePaceTable` prints it.

| Zone | Pieces, one casual (the most allowed) | Pieces, four fast (the most allowed) | A set: one casual | one fast | four casual | four fast |
|---|---|---|---|---|---|---|
| Mossy Meadowlands | 4.9 (5.7) | 6.3 (9.0) | 123 min | 88 min | 97 min | 80 min |
| Goblin Crags | 6.0 (11.3) | 17.7 (25.7) | 94 min | 56 min | 63 min | 39 min |
| The Bubbling Bog | 6.8 (9.1) | 16.0 (19.3) | 123 min | 70 min | 85 min | 56 min |
| Whispering Amberwood | 7.5 (11.1) | 12.5 (23.0) | 123 min | 79 min | 86 min | 62 min |
| Dragon's Mountain Keep | 10.6 (11.0) | 13.4 (17.1) | 125 min | 110 min | 112 min | 88 min |

- A leader or an elite drops a piece at 2.5% and a unique at 0.2% of the falls that drop at all, and 1 or 2 materials at 25%. A
  zone's boss drops a piece at 70%, a unique at 10%, and 1 or 2 materials always. In the meadow, where
  bosses fall so often that this gives more than the most allowed, 40% of the pieces drop (`piece_share`).
- A Heroic win (#635) rolls on its own rows, which the tables above do not count. For each keeper, a zone's boss gives an Epic piece in
  about 21% of the wins and a Legendary in 20%, for 9% and 10% normally. A Heroic elite (the Swamp Bear, the Amber Treant) drops a
  piece at 10% and a unique at 2%, for 2.5% and 0.2%, of the falls that drop at all.
  `TestHeroicWinsDropMoreEpicAndLegendary` counts it. The boss has 1.5 times the health and does 1.3 times the harm.
- The materials are now the tier's own, and no longer Spring ones: those come from the dungeons and the Keep. The crags gave more than twice the
  materials of the other zones, and now give about half of that, so that a fast party does not have a set in half an hour.
- The four dungeons' bosses drop as a zone's boss does, once each in a run, beside what `gear.json` gives. No table counts it.
- **Perks are not in these tables.** Lucky Finder gives 25% more of what drops, so the fastest set, of four fast keepers in the crags, takes
  about 33 minutes with it, by the table's own numbers. Big Shove, Warm Spark, Good Friend, Thorn Bounce and Second Wind are in no table of
  fights either: the robots wear no perk. [What each does](loot_and_gear.md#perks) is a placeholder, and none adds up with a second piece.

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
