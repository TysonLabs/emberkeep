# The Household Wakes: quests 7 to 11 as data

The five giants' quests of #470, from their [scripts](scripts/00-read-me-first.md) to the format of [Quests](../quests.md).
The game offers them all. [What is left](needs-2.4.md#what-is-left-by-quest) says what is still missing in each. This page is for how the files were made.

| Quest | File | Needs |
|---|---|---|
| 7. Slightly Overdue | `data/quests/slightly_overdue.json` | Quest 6, level 4 |
| 8. Hit It Until It's a Spoon | `data/quests/until_a_spoon.json` | Quest 7, level 4 |
| 9. Nobody Said Stop | `data/quests/nobody_said_stop.json` | Quest 7, level 4 |
| 10. Hide and Seek Champion | `data/quests/hide_and_seek.json` | Quest 6, level 5 |
| 11. The Bell That Forgot Its Song | `data/quests/forgotten_song.json` | Quests 7, 8 and 10, level 8 |

Tests keep the files true to the scripts, word for word (`internal/quest/household_test.go`), and walk to every place in the Keep
they name (`internal/worldgen/household_test.go`).

## How a script became a file

- **A talk with answers is up to four kinds of talk.** `x_talk` ends with the answers, each answer leads to its own reply, and the step's
  `after`, `x_after`, joins them up again. So the reply is heard first and `after` second, also for a step of kind `talk` or `choose`.
- **A talk must open with a bubble.** Three scripts open with the keeper's answers. There the last line of the step before opens the talk:
  "It is sharp. Both sides are sharp." (8), "Oh no, what if I am wrong? You do it." (9) and "Look up. That is the bell" (11).
- **"Hit it three times" is three spots.** A `use` step counts different things. So the glowing iron has 3 spots on the anvil, then 6,
  and the drum has 8 gold squares.
- **A thing carried on is a new prop**, put where the keeper has it: the note at the Hall's table (`passed_note`), the signed note at the
  stair lantern (`signed_note`), the mouse in its hammock (`found_mouse`). The books are caught as `runaway_book`, then wait by
  the shelves as six props, one for each picture.
- **Chosen here, not in the scripts, for the playtest:** where the last two books, the shelves, the painted hands, the stone statues
  and the sling's parts are; who is on the Spire's stair; the places inside a scene.
  The XP is chosen by the budget of all quests ([Balance](../balance.md), #475).

## The set pieces

| Quest | Steps | Scene | Its lowest corner, from the Keep's middle |
|---|---|---|---|
| 9 | `round_the_table`, `sign` | `hall_supper`, by the stair lantern | (-54, 60, -70) |
| 9 | `drum`, `parade` | `parade_ground`, a copy of the Barracks Ward | (130, 0, -78) |
| 10 | `splat` | `splat_game`, the Child's game | The scene's own |
| 11 | `spire` to `bell_rings` | `spire_climb`, the Spire's inside, with a stair. Its floors are at 30, 60, 86 and 120 | (-24, 66, -114) |
| 12 | `pictures` to `two_presents` | `house_went_boo`, bigger inside than out: 7 doors, 3 odd stairs, a lantern over every picture and the lamplighter's own things | The scene's own |
| 16 | `star_keeper` to `telescope` | `moved_the_moon`, the wall-walk outside the Stargazer's tower, at 22:00 | (-110, 40, 180) |
| 17 | `barking` | `statue_blinked`, the star on the Causeway, on a wider floor | (-40, -114, 260) |
| 7 to 11, 13 to 16 | The last | `hall_supper`: who takes a seat comes in and sits down, and those helped before are there | (-54, 60, -70) |

In quest 11 there are three landings. The stair above each is boarded up until its creatures are calm (`turn` on a door). There are two or three creatures at the ropes between the notes. One hit and they let go.
A closed game puts the keeper back in the scene, at that step.

## What is there to see

Each step has a mark, and besides it something in the world that shows the way without words:

- **7.** The shelves and the books look at the keeper. The Weeding book lies on the cold brazier, then beside it, until the books fly.
- **8.** A pipe runs from each furnace to the anvil: cold and grey, then lit, so the last dark pipe leads to the last furnace. The furnace room's lever may
  be pulled by two friends at once: the second pull does not shut the door again.
- **9.** With each beat on a gold square one more comes out of the grass: four sproutlings, a newt, two cinderhounds and a brambleback. They march on the
  spot, then behind the keeper two by two, with the Captain last. At each flag they bow, and the brambleback rolls over. They are no foes and only pictures:
  each game draws them itself (`cmd/emberkeep/quest_march.go`), at the places the server gives.
- **10.** Gold bubbles of giggling hang over the banner, the barrel and the statue. The three places to hide are a barrel, a banner and a statue, each with
  its hand sign. Pots of paint stand in the splat game.
- **11.** A rope as thick as a tree runs up the middle of the Spire, with lanterns on the stair, pillows on the landings and a sign with a sleeping moon. Only the next
  rope to ring has the mark. Mister Cheese sleeps under a night light: the bell tower is dark.
- **All.** As the table's scene starts, the camera turns to the seat of who comes.

## Robots

`internal/questbot/household_test.go` plays each of the five with two friends, with four of whom one leaves for good in the middle, and alone and with two over a
game that is closed and opened from its save in every step.
