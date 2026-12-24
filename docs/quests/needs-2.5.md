# Quests 18 to 25: how they were built

All eight are in the game, and `quest.Waiting` (`internal/quest/waiting.go`) is empty. The files are in `data/quests` and say what their
[scripts](scripts/00-read-me-first.md) say (`TestTheFinaleSaysWhatItsScriptsSay`). [Quests](../quests.md#parts-that-are-new-in-25) says how each field works.
Start one at any step with `go run ./cmd/emberkeep -quest the_lullaby -quest-step 3`.

| | A. Builds | B. The trail and the marks | C. The song, the dragon and the feast |
|---|---|---|---|
| Quests | 18, 19, 20 | 21, 22 | 23, 24, 25 |
| Format | `internal/quest/more_builds.go` | `more_trail.go` | `more_feast.go` |
| Server | `quest_home.go`, `quest_film.go`, `quest_visit.go` | `quest_trail.go`, `quest_go.go` | `quest_feast.go`, `quest_seats.go` |
| Looks | `data/questprops/builds.json` | `trail.json` | `feast.json` |
| Set pieces | none: the scenes play in the world | `data/quests/scenes/dragons_way.json` | `scenes/warm_way.json` |

## A. Builds

What is there (#472): the checks, the count, `Entry.At` and places in a build, films in the world, `people.size`, `follow` in a build, the visits and what the
three quests give. [How it works](../quests.md#what-a-keeper-builds).

## B. The trail and the marks

- The way over the roofs is walked by a test, step by step (`TestTheDragonsWayIsWalked`): no jump of more than one block, and the washing that bounces is only for fun.
- Its boxes are laid over a copy of the Keep. When the Keep changes there, that test says where the way is broken.
- The cape is always on. A way to take it off is not made.

## C. The song, the dragon and the feast

Robots finish 23, 24 and 25 alone, as two and four, with one who leaves for good, and over a closed game in every step.

Smaller than their scripts:

- The giants hold no sheet and no candle: the picture of the line shows over each head as it is sung.
- The dragon's ear does not turn for who runs. A pebble rolls, and Pip says "Shh!".
- The Root's bark opens at once, and does not slide.
- The tureen is pulled on a rope and slops nothing.
- The things of the quests at the feast stand on small tables along the carpet, not on the giants' tables, where no keeper could see them.
- A keeper has no sitting pose: they stand at their chair, and the cushion, the ring of light and the sound say that it is theirs.
- The chairs are at the head of the hall, in a row to both sides of the Old Keeper, who sits there from step 8 on: at the tables they were inside the giants.

## What differs from the scripts

- The candles of quest 23 are a `match`, not an `order`: each has its own length and sign. The script says so now.
- Pip's reply to "shy" in quest 24 is one bubble more for who said it in quest 1, not another one.
- Two bubbles were cut in two, as three sentences are one too many (21, 25), and so was a line of the table.
- The third newt is at (165, 44) and the letters are in two rows at x 159 and 162, z 47 to 60, and the hole is at (167.5, 56.5): the old places were in the rock. The pictures of the song hang along the well's west rim.

## What needs the owner

The voices of the six who have none: the guardian with the beard, the burglar, the onion, the two weeds and the lamplighter ([Spoken lines](../speech.md)). The hum from the well. The dragon's look.
