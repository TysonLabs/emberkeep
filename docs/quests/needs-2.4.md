# What the engine must still learn for quests 7 to 17

For the three workers of 2.4. The quests are written ([scripts](scripts/00-read-me-first.md)) and wait in `quest.Waiting`
(`internal/quest/waiting.go`). Start one all the same with `go run ./cmd/emberkeep -quest one_boot -quest-step 4`.

**The rules between A, B and C**

- **The format and the messages are in already**, and the quest files use them. Nobody edits `quest.go`, `journal.go`, `internal/proto/quests.go`,
  `internal/wire` or the version numbers (protocol 30, save form 20: one for all of 2.4). A field that is missing goes in your own `more_*.go`.
- Each group has its own file of types and checks, with a list of what is not built: `peopleLacks`, `thingsLacks`, `scenesLacks`. **Built a thing? Take its
  line out.** Whoever takes out a quest's last one takes the quest out of `Waiting`; `TestAnOfferedQuestCanBePlayed` says if it is too early.
- `go run ./cmd/questtool check -waiting` shows what is wrong in the files themselves.
- New server code goes in a new `internal/server/quest_*.go`, new drawing in a new `cmd/emberkeep/quest_*.go`, with one-line hooks in the files that are there.
- In `play.go` only the `case` of your own kind of step: A `talk`, `choose`, `follow`, `carry` with `round`; B `go`, `find`, `use`, `match`, other `carry`, `chase`; C `defeat`,
  `order`, `scene` and `Next`.

| Shared | Owner | Who else needs it |
|---|---|---|
| `Step.Says`: it is said already on `count`, on `thing` and on a wrong one of an `order` (`Step.SaysAt`) | A | B: a `match` must give `Again` for a wrong place |
| `Step.People`, `CastAt`, `cast.json` | A | B: a prop that walks (13, 14). C: who is in a scene (9) |
| `QuestNote.Prop`, `Spot`: the wrong one | B | A (`wrong`), C (`order`) |
| `QuestProp.From`, `Until`: its ring, or how long it is dizzy; `Flip` | B | C for what is in a scene |
| `PropTurn` with `PropAct.Turn`, `Flip` | B | |
| `Step.Picture` in the corner | B | C (11, the ropes) |
| `TalkAnswered` | A | |
| `QuestTold`, `Step.TellAll` | C | |
| `Entry.Did` in the journal, `Step.AnyOrder` | C | |
| `Hit` on `Scene` | C | B has it on `Use` already |
| `Stage.Hour`, `Doors`, `Links`, and `scenes/*.json` | C | B: the levers and mirrors stand in them |

## A. Talk and people

Files: `more_people.go`, `quest_talk.go`, `quest_walk.go`, `quest_view.go` in `internal/server`; `quest_talk.go`, `cast*.go` in `cmd/emberkeep`; `data/quests/cast.json`.

| What | Field | Quests |
|---|---|---|
| A talk as the note reaches somebody (`given`). Also earlier than now: `runaways_before` (7), "NOW!" (8), `drum_after`, `parade_after` (9), `splat_after` (10) | `says` | 7, 8, 9, 10 |
| A place in `cast.json` for each giant who wakes, the ghost, the burglar and the guardian | | 7 to 17 |
| Three new ones in the cast: the onion, the lamplighter, the guardian with the beard. Until then Pip passes on their words, and a test asks for the change | | 12, 13, 17 |
| Who is elsewhere, behind the keeper, or nowhere, for a step. The Child wakes at its end of `found`, not at its brazier. The marchers bow and roll over (*looks only*) | `people` | 8, 9, 10, 13, 14 |
| The note goes to each who is awake, then the Old Keeper, then Pip: 3 or more | `carry.round` | 9 |
| Two who walk along, one on each sleeve | `follow.also` | 12 |
| An answer only for who did a quest: "The Smith left it out for somebody." with its reply is still to go in the file | `if` on an answer | 13 |
| A pause before a line; a far crash with a small picture; the camera goes up to a face | `wait`, `cue`, `picture` on a line; `look` | 8, 10, 15, 17 |
| All answers side by side (*looks only*) | `TalkAnswered` | 13, 16, 17 |
| Bubbles of 3 and 4 sentences: split them, in the script too | | 7, 8, 9, 13 |

## B. Steps, things and places

Files: `more_things.go`, `quest_props.go`, `quest_place.go`, `quest_walk.go` (the chase) in `internal/server`; `quest_props*.go`, `quest_marks*.go` in `cmd/emberkeep`; `data/questprops`.

| What | Field | Quests |
|---|---|---|
| The Keep's own keys, locks, doors and levers: draw no second one, and one that is found or open is done | `keep` on a prop | 7, 8 |
| The mark is on the lever or the lock until the way is open | `behind` on a spot | 8 |
| One glowing spot at a time | `use.one_by_one` | 8, 9, 17 |
| A ring closes: a press as it closes counts. In 8 a wrong one is a "clonk" and after three the glow waits; in 9 it counts too. It works with the sound off | `use.beat` | 8, 9 |
| Hold the key, or press it again and again | `use.hold` | 11 |
| Mirrors that throw a ray on stars, slower near the right place | `use.aim`, `mirrors` | 16 |
| Each book flies its own way; a carrot that creeps after who does not look; a pepper that sneezes, then sits dizzy | `does` on a spot | 7, 13 |
| Any of some places; past some places in a row; 5 jumps; stand still | `go.any`, `through`, `jumps`, `still` | 9, 10, 17 |
| Turn a brick until it fits. Carried asleep on the arm; a boot that is worn, and hops | `carry.turns`, `flip`, `how` | 14, 15 |
| Hint 2 does something: the next book lands (7), the metal stays bright (8), every press counts (9), the Child finds a bad hider (10), all mirrors but one lock (16) | | 7 to 10, 16 |
| A wrong guess does something small: a book falls and `shelves_wrong` is said, a statue does nothing, very well | `NoteQuestAgain` | 7, 10, 12 |
| The lamp and the bread of the Causeway stand on its floor, which is not at one height in every land: put a thing on the floor under it | | 17 |
| How each thing looks, scenery too: `models/props` and 271 pieces are there ([Props](props.md)), and no file in `data/questprops` names them. The big models need a way to be drawn. A look for each spot is there (`spot`) | | 7 to 17 |

## C. Scenes, fights, order and rewards

Files: `more_scenes.go`, `scene.go`, `opens.go`; `quest_scene.go`, `quest_fight.go`, `quest_give.go`, `quest_engine.go` in `internal/server`; `quest_hall.go`, `quest_dress*.go` in `cmd/emberkeep`; `data/quests/scenes`.

| What | Field | Quests |
|---|---|---|
| Six set pieces: `parade_ground`, `splat_game`, `spire_climb`, `house_went_boo`, `moved_the_moon`, `statue_blinked`. Where each is cut from is in [the household](household.md) and the quests' notes | | 9, 10, 11, 12, 16, 17 |
| One hall for every seat: in `hall_supper` whoever is in the quest's `rewards.seats` comes in and sits, as the Gardener does in `hall_seat` | | 7 to 11, 13 to 16 |
| Doors that open by a lever, a stair that comes out elsewhere, a time of day | `doors`, `links`, `hour` of a scene | 12, 16 |
| Creatures in turns; some between the notes of an `order` | `scene.waves`, `order.foes` | 11 |
| Won by *Splat Pot*, each foe once | `scene.hit` | 10 |
| Foes shared out over two places; more for each friend | `defeat.also`, `friends` on a foe | 8, 10, 11 |
| A wrong rope starts again from there | `order.keeps` | 11 |
| Steps in any order | `any_order` | 11 |
| Each friend does their own | `own` | 9, 13, 16 |
| Tell the whole server; the Spire's bell can be heard from then on | `tell_all` | 11 |
| Lasting things, each in `quest.Lasting` once it shows: `map_librarians_key`, `map_smiths_key`, `house_bell`, `two_shadows`, `teapot_family`, `star_map`, `psst_wind` | `opens` | 7, 8, 11, 12, 14, 16, 17 |
| A first weapon with a mark of its quest (*looks only*) | | 8, 9, 11, 14 |

**Not the engine's:** quests 12, 13, 15, 16 and 17 also wait for their weapons (Twin Daggers, Throwing Axes, Stone Wand, Storm Rod, Spear), which are being built.
