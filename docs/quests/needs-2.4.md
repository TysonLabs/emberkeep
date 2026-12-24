# What the engine must still learn for quests 7 to 17

**All eleven are in the game.** `quest.Waiting` (`internal/quest/waiting.go`) is empty, and the robots of `internal/questbot` play each
of them to its end, alone and as four. What is still missing, by quest, is [at the end](#what-is-left-by-quest). The rest of this page is
how the three workers of 2.4 shared the work ([scripts](scripts/00-read-me-first.md)). Start a quest at any step with `go run ./cmd/emberkeep -quest one_boot -quest-step 4`.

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

**Built** on the server, in the game and in the robots: [Talk and people](../quests.md#talk-and-people) says how each part works. `peopleLacks` is empty.
`internal/server/testdata/quests/people_day.json` is a small quest with all of it, and the robots play it alone and by four.

What B and C can use, and what A still wants of them:

- B: a wrong `match` calls `wrongOne`, as `putDown` does: it says the `says` on `wrong` and names the thing in the `QuestNote`. `parade_after` (9) is said as the first
  flag of `go.through` counts, so each flag must raise the entry's count. "The Child finds a bad hider" is done (`finds` on a person): do not build it again.
- C: a set piece's floor must be at the places in `people` of its steps, for the ghost, the burglar, the lamplighter (12) and Pip (`hall_supper`, 9). Do not also put them in the stage's cast.
- The marchers bow and roll over (9, *looks only*): they are C's creatures.
- The ghost has a voice since 2.6. The burglar, the lamplighter, the onion, the weeds and the guardian with the beard wait for the owner's ear ([Spoken lines](../speech.md)).

## B. Steps, things and places

Built: the steps, the looks of all things and the robots that play them
([Quests](../quests.md), "What a thing does by itself", "The key" and "How a thing looks").

Left to A and C, as it is in their files:

| What | Whose | Quests |
|---|---|---|
| The friends' own drum squares: a press counts for the party, and each could have one | C (`own`) | 9 |

## C. Scenes, fights, order and rewards

**Built** (`scenesLacks` is empty): [Quests](../quests.md#order-turns-and-friends) says how each works. Still open:

| What | Field | Quests |
|---|---|---|
| The house bell and the star map stand by the hearth. To carry them into one's own house they must become things to build with | `opens` | 11, 16 |
| The wind on the Causeway rustles and its word is on the screen: no voice says "Psst" yet | `opens` | 17 |

## What is left, by quest

No robot stops in any quest. Robots walk through walls, see no pictures and hear nothing, so all of this wants eyes, ears or play.

| Quest | Left |
|---|---|
| 7. Slightly Overdue | Nothing known |
| 8. Hit It Until It's a Spoon | Nothing known |
| 9. Nobody Said Stop | A press on a drum square counts for the party, not for each friend |
| 10. Hide and Seek Champion | Nothing known |
| 11. The Bell That Forgot Its Song | The house bell stands by the hearth and cannot be carried into one's own house. The Spire's bell is mute in a world until somebody gives its song back |
| 12. The House That Went Boo | The doors stand one behind the other, and the front one shows whose lever is next. A wrong lever shuts the one opened last, which stands beside it (`order.back`) |
| 13. Soup of the Century | A sneeze blows the creatures near it back three blocks; they do not fall over, for want of a fall |
| 14. One Boot | Friends do not see the giant boot that another one wears hop |
| 15. The Last Brick | Nothing known |
| 16. Somebody Moved the Moon | The star map stands by the hearth and cannot be carried into one's own house. Two stars that stand one over the other are lit together |
| 17. The Statue Who Blinked | The wind rustles as leaves do, and its "Psst" is on the screen only. A hood cannot be seen from the star, so the warm light of who talks is on their robe; the birds come to the bread, and not to the nose |

**The marks of the quests on their weapons** (8, 9, 11, 14) are in the weapons' own models, so every one has them and not only the first: the bowl
between the axe's blades, the sealed letter under the drum's cords, the sock on the bell's clapper, and the boot that is the crossbow's stock.

In all of them: the burglar, the lamplighter, the onion and the guardian with the beard have no voice, which needs the owner's ear
([Spoken lines](../speech.md)); nobody has listened to the `far.` sounds; and nobody has played the quests by hand, so the guesses of how
long they take are the robots'.
