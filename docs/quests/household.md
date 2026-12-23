# The Household Wakes: quests 7 to 11 as data

The five giants' quests of #470, from their [scripts](scripts/00-read-me-first.md) to the format of [Quests](../quests.md).
**The files read and are checked. Nothing plays them yet.** This page is for whoever builds the rules (#462), the characters
(#463) and the screens (#464): what the quests need that a quest file cannot say.

| Quest | File | Needs |
|---|---|---|
| 7. Slightly Overdue | `data/quests/slightly_overdue.json` | Quest 6 (see below), level 4 |
| 8. Hit It Until It's a Spoon | `data/quests/until_a_spoon.json` | Quest 7, level 4 |
| 9. Nobody Said Stop | `data/quests/nobody_said_stop.json` | Quest 6 (see below), level 3 |
| 10. Hide and Seek Champion | `data/quests/hide_and_seek.json` | Quest 6 (see below), level 5 |
| 11. The Bell That Forgot Its Song | `data/quests/forgotten_song.json` | Quests 7, 8 and 10, level 8 |

**Quest 6 is missing from `needs` for now.** Its file, `polite_weeds.json`, is #468's, and the reader refuses a need that is not
there. Once it is, `TestTheHouseholdComesAfterTheGardener` fails until quests 7, 9 and 10 need it.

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
- **Chosen here, not in the scripts, for the playtest and #475:** the XP; where the last two books, the shelves, the painted hands, the stone statues
  and the sling's parts are; who is on the Spire's stair; the places inside a scene.

## What the engine must do that the format cannot say

Each has the quests that need it. A quest can be finished without those marked *looks only*.

### Talk

1. **Say a talk in the middle of a step.** The file has these talks, and no step names them:

   | Quest | Talk | When |
   |---|---|---|
   | 7 | `shelves_wrong` | A book is put on a wrong shelf |
   | 8 | `more_spoons_second` | After the third of the 6 hits |
   | 9 | `note_gardener`, `note_librarian`, `note_smith`, `note_giant_child`, `note_bell_ringer`, `note_cook`, `note_quartermaster`, `note_mason`, `note_stargazer` | The note reaches that giant |

   Some others are at a step's start or end, and are better in the middle: `runaways_before` (7), `spoon_one_before` (8, "NOW!" as the ring closes),
   `drum_after` and `parade_after` (9), `splat_after` (10), and `seat_after` (all five).
2. **Keep a talk inside the scene it belongs to.** `seat_after` and `bell_rings_after` are said before the scene lets the keeper go.
3. **A pause before a line.** Two seconds before "SHOULD I HAVE?" (8) and before Pip's line after "Found you." (10).
4. **Hint 2 does something**, besides its words: the thing glows; the next book lands and waits (7); the metal stays bright until the key is pressed (8);
   Pip jumps on the beat and every press counts (9); the Child finds a keeper who does not hide (10); no more creatures come to the ropes (11).

### Things and places

5. **Use the Keep's own keys, locks, doors and levers.** `gold_key`, `gold_lock`, the push doors, the lever of the Cold Furnace Room and the bars of the
   Smith's Vault are there already. Draw no second one. A keeper who has the key, or finds the door open, has done the step (7, 8).
6. **Mark the way in first.** The third furnace (8) is behind a lever, and the big iron behind bars: the mark is on the lever or the lock until it is open.
7. **Take turns at one thing.** Only one of the glowing spots or gold squares shows at a time (8, 9).
8. **Press in time.** A ring closes on the iron, or a square on the feet. A press at the wrong moment is a "clonk" and costs nothing; after three the glow waits (8).
   A drum beat off time still counts (9). It works with the sound off.
9. **Hold the key** to pull the sock (11). A press must do too, for a small child.
10. **Each runaway book flies its own way** (7): the ship goes furthest, the pie is slow, the moon comes down when nobody looks, the frog hops, the crown waits.
    `chase` has one prop, one path and no manner. In `runaway_book`, spots 1 to 5 are ship, pie, moon, frog and crown.
11. **A wrong guess does something small**: a book falls off its shelf (7), a stone statue does nothing, very well (10).
12. **Things that are only there to be seen**, which no step names: the shelves (7), the anvil (8), the stair lantern and the flags (9), the stone statues and the painted hands (10).
    A step also shows things that no prop is: the pipes to the anvil (8), the gold giggles between hiding places (10), the card with three shapes (11). *Looks only*, but for the card: it shows the order of the ropes.
13. **Go to any one of several places** (10: three painted hands). `go` has one, so it is a circle round all three.
14. **Go through several places in a row** (9: three flags). `go` has one, so it is the last flag.
15. **A `defeat` in two places** (8: two cinderhounds in each of two furnaces). It has one, so it is a circle round both.
16. **A different look for each spot of a prop**: the five books (7), and the shoelace, sock and button of `sling_part`, of which the bear wants a hug first (10).

### People

17. **Wake a giant.** Lighting `cold_brazier` wakes the giver, who was not there before. Until then Pip offers the quest. In quest 10 the Child runs off, and wakes for good at the end of `found`.
18. **Move one of the cast for some steps.** The Child is at the statue stone for `found`, and at the brazier again from `toy_box` (10). The Captain, and nobody else, is in the parade (9).
    The Smith is at the anvil from `spoon_one` to `an_axe` (8). The Bell-Ringer and the Child are heard from far away (10, 11).
19. **Ask the journal who is awake** (9). The note goes to each giant this keeper has helped, then to the Old Keeper, then to Pip: 3 stops or more, and a count to match.
    The file has the last stop but one, the Old Keeper. As written, quest 9 needs only quest 6.
20. **A line that follows** (9): the marchers, who come for each beat, then walk behind the keeper, bow and roll over. *Looks only.*

### Scenes

21. **Say which scene a step is in, and take the keeper there and back.** `in: scene` does not name one, and only a `scene` step has an id. These need it:

    | Quest | Steps | Scene | Its lowest corner, from the Keep's middle |
    |---|---|---|---|
    | 9 | `round_the_table`, `sign` | The Hall at supper, by the stair lantern | (-50, 64, -66) |
    | 9 | `drum`, `parade` | The parade ground, a copy of the Barracks Ward | (130, 0, -78) |
    | 11 | `spire` to `bell_rings` | The Spire's inside, with a stair | (-24, 64, -114) |

    A closed game puts the keeper back in the scene, at that step.
22. **One scene for every seat.** `hall_supper` is the same set piece in all five. Who sits down is the quest's own `rewards.seats`, and what they do is theirs. It seats the giants this keeper has already helped.
23. **Creatures in turns in a scene** (11): three landings, and two or three at the ropes between the notes of the `order` step, which has no foes of its own. One hit and they let go.
24. **A fight that is won by covering, not by harm** (10): *Splat Pot* counts, once for each spitter.
25. **A wrong rope starts again from the wrong note**, not from the first (11). `order` starts the whole row again.
26. **Tell the whole server** (11): the ring of light, the three notes and the line "The Spire's bell has its song back.", once for each party. From then on the Spire's bell can be heard.

### Order, friends and rewards

27. **Steps in any order** (11). The three notes may be found in any order, and friends may split up. The steps are in a row, so for now it is blue, gold, white.
28. **More for more friends**: a cinderhound more for each friend (8), a spitter more (10), marchers twice as fast (9), a rope each (11). Hits on the anvil stay the same.
29. **Each friend does their own** `sign` and `egg_book`; other counts are shared.
30. **What `opens` means**: `map_librarians_key` and `map_smiths_key` put that key on the map; `house_bell` is a decoration that rings the three notes.
    Quest 11 also opens quest 21 with a line in the log, which is quest 21's own `needs`.
31. **The first weapon keeps a mark of its quest** (*looks only*): a little bowl on the axe, a letter under the drum's cords, a sock on the bell.
