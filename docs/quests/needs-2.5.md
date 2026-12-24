# What the engine must still learn for quests 18 to 25

The eight files are in `data/quests` and say what their [scripts](scripts/00-read-me-first.md) say (`TestTheFinaleSaysWhatItsScriptsSay`). `quest.Waiting`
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
| `scene.at`: a film in the world, with no set piece | Read and checked. The step never ends | A | |
| `Entry.At` in the journal: where a build is | Saved and sent. Nobody sets it | A | |
| `CastAt.Size`, from `people.size` | On the wire. Nobody sets or draws it | A | |
| `QuestProp.Look`: which of its looks a thing has that grows | On the wire. Nobody sets or draws it | B | C, if the egg needs it |
| `UseLasting`: a keeper uses a lasting thing | On the wire; the server refuses who has not earned it (`quest_lasting.go`) and calls `useHighLantern` or `goToSupper`, which do nothing | B and C, each its own | |
| Six `talk` steps in any order in `hall_supper` | **Built** (`any_order`, as quest 11). Robots have not played one in the hall | B (21) | C (23) |

## A. Builds

| What | Field | Quests |
|---|---|---|
| A room with a way in of any shape, a bed or a flat place of 2 by 4 at knee height, flowers within 3 blocks of a window (a box is three), a giant's seat, and its back. The tests of each script's "Notes for the builder" | `build.checks`: `way_in`, `bed`, `flowers`, `giant_seat`, `giant_back` | 18, 19, 20 |
| The count is the things of the one check: 3 of 6, and the `says` on `count` go by it | `build.counts` | 19 |
| Keep where the build was found, and find its door, light, bed, window or seat near there; what is gone is passed, so a tour with no window ends | `Entry.At`, a place in `build` | 18, 19, 20 |
| The film in the world: who is in it, the bar at the foot of the screen, and its end | `scene.at` | 18, 19, 20 |
| The Child comes over the hill and shrinks with each step; the size of one of the cast, on the server and drawn | `people.size` | 18 |
| `follow` in a build: the Child tries the light, the bed and the window | `follow.path` | 18 |
| The Gardener lies behind the hill, only head and hands above it; the finger and the nose; the bee | | 19 |
| The Captain sits (15 seconds, no music, no joke), the helmet comes off and the bird flies out; a keeper sits beside | | 20 |
| Pictures of what is still empty; six flowers; the chalk line on open ground; the outline as the Show hint | `quest_count_flower_*`, `quest_chalk_knee` | 18, 19, 20 |
| Things to build with: marble, paper boat, rag mouse, daisy, tulip, sunflower, ribbon, the drawing in the keeper's own colours, the trophy stand with their keepsakes | `opens`; `quest_toy_*`, `quest_giant_*`, `quest_trophy_stand` | 18, 19, 20 |
| The Child and the Captain come by now and then | `opens`: `child_visits`, `captain_visits` | 18, 20 |

## B. The trail and the marks

| What | Field | Quests |
|---|---|---|
| The ball leads down the well and grows: apple, pumpkin, chin (the pumpkin is not in `trail.json` yet); its thread glows ahead. The path has the well's 21 corners | `follow.prop`, `QuestProp.Look` | 21 |
| The mire newts in the wool, which spin and sit down: only their clothes are there | `use.hold` | 21 |
| The six empty letters, the labels, Pip's notebook and the thread out of the hall's door | made, no step has them | 21 |
| The cape as a look for the wardrobe, each friend's with another button | `opens`: `blanket_cape` | 21 |
| The card that glows near a mark; the bow on the banner's pole; the wrong chimney | made, no step has them | 22 |
| **The set piece**: washing that bounces, a roof to slide, a sky bridge, the nest, the stone lion, the last arch, in the evening. No jump of more than two blocks. The places of lamps, door and lantern are a plan: move them with it | `dragons_way` | 22 |
| A lamp is lit as its place is passed, and stays | `go.lights` | 22 |
| Who falls is back at the last lamp in a bubble of light, and Pip says so | `go.back`, `says` on `slip` | 22 |
| The two lanterns, at the foot of the great stair and at (0, 76), height 72, and the way between them | `opens`: `high_lantern`, `UseLasting` | 22 |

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
- The third newt is at (165, 44) and the letters are a row at (160 to 168, 56): the old places were in the rock. The pictures of the song hang along the well's west rim.

## What needs the owner

The new speakers' voices, and every line said by who has none ([Spoken lines](../speech.md)). The hum from the well. The dragon's look.
