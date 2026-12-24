# What the engine must still learn for quests 21 to 25

Quests 18 to 20 (group A) are built and offered. The eight files are in `data/quests` and say what their [scripts](scripts/00-read-me-first.md) say (`TestTheFinaleSaysWhatItsScriptsSay`). `quest.Waiting`
(`internal/quest/waiting.go`) holds them back until each can be finished. Start one at any step with `go run ./cmd/emberkeep -quest the_lullaby -quest-step 3`.

**The rules between A, B and C**

- **The format, the messages and the save are in already.** Nobody edits `quest.go`, `when.go`, `check.go`, `journal.go`, `internal/proto`, `internal/wire`, `save.go` or the version
  numbers (protocol 31, save form 21: one for all of 2.5). A field that is missing goes in your own `more_*.go`.
- Each group has its own file of types, checks and what is not built. **Built a thing? Take its line out of your list.** Whoever takes out a quest's last one takes the quest out of
  `Waiting`; `TestAnOfferedQuestCanBePlayed` says if it is too early. A lasting thing goes to the end of `quest.Lasting` when the game shows it.
- `go run ./cmd/questtool check -waiting` shows what is wrong in the files. The robots of `internal/questbot` play a quest that is offered: teach them your new parts.
- New server code goes in your own file, new drawing in a new `cmd/emberkeep/quest_*.go`, with one-line hooks in the files that are there.
- Props and icons are made ([the list](props.md)). How a thing looks is in your own file of `data/questprops`. The places and turns in it are a first guess: look at each.

| | A. Builds | B. The trail and the marks | C. The song, the dragon and the feast |
|---|---|---|---|
| Quests | 18, 19, 20 | 21, 22 | 23, 24, 25 |
| Format and list | `internal/quest/more_builds.go`, `buildsLacks` | `more_trail.go`, `trailLacks` | `more_feast.go`, `feastLacks` |
| Server | `quest_build.go`, `quest_place.go`, `quest_scene.go` | `quest_trail.go`, `quest_walk.go`, `quest_go.go` | `quest_feast.go`, `quest_seats.go`, `quest_props.go` |
| Looks | `data/questprops/builds.json` | `trail.json` | `feast.json` |
| Set pieces | none: the scenes play in the world | `data/quests/scenes/dragons_way.json` | `scenes/warm_way.json` |

## What is shared

| Shared | State | Owner | Who else needs it |
|---|---|---|---|
| `when` on a step, a line, a `says` (`internal/quest/when.go`) | **Built**, on the server and in the game | | A step that is not for a keeper is passed, a line is not heard |
| `when` on a prop's spot | Read and checked. The thing is there for everybody still | C | |
| `scene.seconds`: how long this film is, whatever its set piece says | **Built** | | B (21, 22), C (23, 24, 25): short films in `hall_supper` |
| `scene.at`: a film in the world, with no set piece | **Built** (`quest_film.go`) | | |
| `Entry.At` in the journal: where a build is | **Built** (`quest_home.go`) | | |
| `CastAt.Size`, from `people.size`, and `CastAt.Clip` for what they do there | **Built** | | |
| `QuestProp.Look`: which of its looks a thing has that grows | **Built** for a thing that leads the way; a part's `look` draws it | | C, if the egg needs it |
| `UseLasting`: a keeper uses a lasting thing | On the wire; the server refuses who has not earned it (`quest_lasting.go`) and calls `useHighLantern`, which is **built**, or `goToSupper`, which does nothing | C | |
| Six `talk` steps in any order in `hall_supper` | **Built** (`any_order`, as quest 11), and robots play it | | C (23) |

## A. Builds

**Built** (#472): the checks, the count, `Entry.At` and places in a build, films in the world, `people.size`, `follow` in a build, the visits and what the
three quests give. [How it works](../quests.md#what-a-keeper-builds).

## B. The trail and the marks

**All of it is built, and 21 and 22 are offered.** [Quests](../quests.md) says how each field works.

- The way over the roofs is walked by a test, step by step (`TestTheDragonsWayIsWalked`): no jump of more than one block, and the washing that bounces is only for fun.
- Its boxes are laid over a copy of the Keep. When the Keep changes there, that test says where the way is broken.
- The cape is always on. A way to take it off is not made.

## C. The song, the dragon and the feast

First merge `feat/dragon` (`internal/dragon`, `cmd/dragontool`, `docs/dragon.md`): the sleeping dragon is there and in no release branch yet. It adds files only.

| What | Field | Quests |
|---|---|---|
| Each line of the song as it is sung, and its picture on the sheet; the candles in the hands; the six sing together | `quest_song_sheet*` | 23 |
| After the sixth picture the lamps of the well flicker and something hums, with rings of warm light and the seventh picture. It must not frighten: the owner listens to it first | `order` of `song_picture` | 23 |
| **The set piece**: the passage, the round room, the dark way on. The places are a plan: move them with it | `warm_way` | 24 |
| The dragon in it: it breathes, stirs, hums and opens its arms. Nobody can wake it or be hurt | `feat/dragon` | 24 |
| Everybody on tiptoe: no weapon, no jump; who runs hears a pebble, and one ear turns | `go.quiet` | 24 |
| The Root opens as a curtain with three notes in its bark; the egg taps back as often as it is tapped | made, no step has them | 24 |
| The true page of the Codex, with the old line crossed out | `opens`: `true_page` | 24 |
| The tureen is pushed and sloshes; a drop makes a small flower | `held`: `behind` pulls it today | 25 |
| 23 things at the feast, each there for who did its quest, and hello said to five. They stand on the floor in two rows: put them on the table | `spots.when` | 25 |
| Scenes in the hall with nobody new at the table; the lantern goes to the middle; the hum in the soup; the otter | `hall_supper` | 23, 24, 25 |
| A chair in the hall for good, in the keeper's colours, one for each friend | `opens`: `own_seat` | 25 |
| Up to supper from the stair lantern at any time | `opens`: `supper_any_time`, `UseLasting` | 25 |

## What differs from the scripts

- The candles of quest 23 are a `match`, not an `order`: each has its own length and sign. The script says so now.
- Pip's reply to "shy" in quest 24 is one bubble more for who said it in quest 1, not another one.
- Two bubbles were cut in two, as three sentences are one too many (21, 25), and so was a line of the table.
- The third newt is at (165, 44) and the letters are in two rows at x 159 and 162, z 47 to 60, and the hole is at (167.5, 56.5): the old places were in the rock. The pictures of the song hang along the well's west rim.

## What needs the owner

The new speakers' voices, and every line said by who has none ([Spoken lines](../speech.md)). The hum from the well. The dragon's look.
