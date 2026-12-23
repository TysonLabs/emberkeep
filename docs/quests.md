# Quests: the formats

The contract of #461, for the quest epic (#460): the quest file, the cast
file, a keeper's journal, the messages, and what version 2.2 saves and sends
besides. The formats are built (`internal/quest`, protocol 29, save form 19).
The rules that play a quest (#462), the characters (#463), the screens (#464)
and the whole-set checker, robot player and writer's guide (#465) are not
built yet: until then the game has a cast and no quests.

## Files

`data/quests/cast.json` is everyone who talks. Every other
`data/quests/<id>.json` is one quest, named by its id. `internal/quest` reads
them (`Read`, `ReadCast`, `Load`, `Built`), strictly: a field missing or
unknown, or a value out of range, stops the read with a message that says
where, for example `quests/late_book.json: steps[2].objective: 9 words, and
the most is 8`. `Load` also checks the files against each other: each speaker
is in the cast, each quest needed is there, no quest needs itself through
others, no Memory is given twice. `go run ./cmd/playground -validate <folder>`
runs the same reader.

An **id** is 1 to 40 of `a` to `z`, `0` to `9` and `_`, starting with a
letter. Ids are saved: never change one that was released.

Two whole examples, which the tests read, are in
`internal/quest/testdata/quests`: `late_book.json` is a small quest, and
`every_kind.json` has every kind of step and every field.

### A quest

| Field | What it is |
|---|---|
| `$schema_version` | 1 |
| `id`, `name` | The file's name, and the title (at most 48 characters) |
| `chapter` | `lessons`, `household`, `odd_jobs`, `room` or `warm_thing` |
| `order` | Its place in its chapter in the quest log, from 1; no two alike |
| `giver` | Who gives it, by their id in the cast |
| `icon` | Its picture, by an id |
| `needs` | What comes first: `quests` done, the least keeper `level`, a `weapon` type unlocked. `{}` for nothing |
| `props` | Its things: `id`, `name`, `model` and `spots`. The id may not end in `_` and a number |
| `talks` | What is said |
| `steps` | 1 to 40 steps, done in order |
| `rewards` | `xp`, and optional `essence`, `weapon` (a type it unlocks), `keepsake`, `opens` (ids of lasting things: a shortcut, a look), `seats` (who takes their seat in the Great Hall) |
| `memories` | 1 to 3 Memories: `id`, `name`, `text` |

A prop's **spot** has a `place` and, if it does something, `does`:
`hops_away` hops off as a keeper comes near, until it is caught. A step counts
spots from 1, and the journal calls the thing at spot 2 of `lantern`
`lantern_2`.

### A place

A place is `near` one of the cast, or `in` somewhere. `within` is how near
counts, in blocks (4 when left out, at most 64).

| `in` | What it needs | Where |
|---|---|---|
| `keep` | `at`, or the `id` of a hidden room | `at` is from the Keep's middle at the Crag's top, as in `data/keep/keep.json` |
| `hearth` | `at`, or nothing | From the keeper's own hearth |
| `land` | nothing | Anywhere on the keeper's own land |
| `grounds` | `at` | The training grounds |
| `dungeon` | `id` | The start of that dungeon |
| `scene` | `at` | From the lowest corner of the quest's set piece |

### A talk

A talk is its `id`, 1 to 30 `lines` and no `choices`, or 2 to 6. A line is a
bubble: `who` (one of the cast, or `you`), `text` (at most 160 characters: two
short sentences), and optional `clip` (a movement: `laugh`, `think`, `point`),
`more` (only "Tell me more" shows it) and `speech` (the spoken line's id, see
[Spoken lines](speech.md)). A choice is `id`, `text` (at most 48) and
optional `then`, the talk that follows. No answer is wrong.

### A step

Every step has `id`, `kind`, `objective` (at most 8 plain words), `icon` and
`hints`: `nudge` after 90 seconds without progress, `show` after 3 minutes.
Optional: `marker` (a place, when the mark is not where the step is), `before`
and `after` (talks), and `lend` (a weapon type to hold while the step lasts).
What its kind needs is in a field named as the kind, and no other kind's field
may be there:

| `kind` | Its field has | Done when |
|---|---|---|
| `talk` | `who`, `talk` | The talk is over |
| `go` | `to` | The keeper is there |
| `find` | `prop`, `count` | That many are found |
| `carry` | `prop`, `count`, `to` | That many are brought |
| `use` | `prop`, `count` | That many are pulled, lit or rung |
| `order` | `prop`, `spots` | They are used in that order. A wrong one starts the row again |
| `match` | `pairs` of `prop` and `to` | Each is in its place |
| `defeat` | `foes` (`kind`, `count`, optional `name`), `at` | They are calmed |
| `protect` | `who`, `at`, `waves` of foes | The waves are calmed. Whoever it is is never harmed |
| `follow` | `who`, `path` | The keeper walked with them to the end |
| `chase` | `who` or `prop`, `path`, `catches` | They are caught that often |
| `wear_or_hold` | `weapon` or `keepsake` | It is in hand, or worn |
| `build` | `checks`: `what` (`room`, `door`, `light`, `seat`, `blocks`, `fittings`), `count`, and `of` (names) for the last two | The keeper's land passes each |
| `choose` | `who`, `talk` | One of the talk's answers is given |
| `scene` | `id`, optional `foes` | The set piece is over |

### The cast

Each has `id`, `name`, `line` (one line for the Codex), `model` (their
figure), `seat` (their seat in the Great Hall from 1, or 0), and, once they
have one, `place` (where they are when no quest moves them) and `voice`.

## What is saved

Save form 19 (`internal/server/save.go`) has for each keeper, besides what
form 18 had, three records with a form of their own, and one for the world:

| Record | Package | Holds |
|---|---|---|
| Journal | `quest.Journal` | Each quest taken (its step by id, how much is done, which things, the answers), the quest followed, Memories, lasting things, who is awake, and "I know all this!" |
| Codex | `codex.Known` | Entries found, entries half seen (one skill of a mix), the best tries at Echoes (#483, #484, #486) |
| Made looks | `madelook.Shelf` | Up to 20 looks, the one worn over each weapon type, boss marks (#487) |
| Firsts (the world's) | `codex.Firsts` | Who found each mix and Echo first |

Two things are kept where they belong, not in the journal: the weapon types a
keeper has unlocked are in their progress, and keepsakes are pieces in their
gear. So nothing can disagree. All four records share `internal/record`.

An older world gets empty records, all four basic weapon types unlocked, and
everything else as it was.

### Weapon types and families

A **family** is a role: Melee, Ranged, Magic or Support (`progress.Family`).
A **type** is one weapon: the Bow (`progress.Type`). Until version 29 there was
one type to a family and one word for both. All sixteen planned types have
their numbers and ids in `internal/progress/types.go`; `progress.Types` counts
those that are built (four). To build one: raise `Types`, and give it its data,
its perks and Twists, and a box in `internal/madelook`. No save or message
format changes: a record with fewer types reads with the others new.

- `progress.Weapon.Unlocked` says a keeper has a type. `Character.Unlock`
  gives one, at half the keeper's level. `Character.Hand` may be `NoWeapon`.
- **The server refuses a type the keeper has not unlocked** (#466): to hold
  (`SetWeapon`), wear, make or forge one. `quest.Book.Opens` gives the quest
  whose `rewards.weapon` opens a type; the Weapons menu names it.
- A lent weapon (`lend`) is held unlocked or not. It gains no XP, only the
  skills of its level work, and the keeper cannot put it down.
- Gear keeps its `Line` (a family's, or cloth); a weapon also has a `Type`.
  `Craft` and `Forge` name the type wanted.
- `gear.Piece.Keepsake` is a keepsake's id: a keeper has one of each, and it
  is never broken down or given away. See "Keepsakes".

### A new keeper's first weapon

`LessonsFirst` in `internal/server/unlock.go` is the switch. **It is off
today**: a new keeper starts with the four basic types, as before. On, they
start with cloth, bare hands and nothing unlocked (`progress.Newcomer`,
`gear.StartBare`), and get their first weapon from Pip (#467). It changes no
keeper a world has. `server.Config.Lessons` does the same for one server.

- **Bare hands** strike nothing. A dungeon or Sparring start with them is
  answered with a `QuestNote` `NoteQuestRefused`, whose `Quest` is the first
  quest that gives a weapon ("" while there is none) and whose `Who` is the
  friend with bare hands, 0 for the keeper who asked. In Sparring a friend with
  bare hands looks on. The game opens Weapons with the offer.
- **"I know all this!"** is `QuestAct` `QuestKnowAll`: the four basic types and
  their first weapons at once, and `Journal.KnowsAll`. It asks nothing else. A
  second time gives nothing more, and it is refused in a dungeon or a fight.
- The quest rules give things through `giveWeapon`, `giveKeepsake`, `lend` and
  `takeBack` in `unlock.go`: each keeps, tells and wears what is needed.

### Keepsakes

`data/gear/keepsakes.json` has every keepsake: `id`, `name`, `slot` (armour or
`charm`), `line`, `words` (what it does, at most 60 letters), `effects`, and
`use` for one that works only when its keeper uses it:

| `use` | What it is |
|---|---|
| `button` | The words on its button, at most 12 letters |
| `seconds`, `wait` | How long it lasts, and how long after that it may be used again |
| `reach_blocks` | For one used at a place: how far away. Without it, it is used where the keeper is |
| `party` | Only the keeper's party is told |

An effect is one of five kinds, each with its own fields:

| `kind` | Fields | What happens |
|---|---|---|
| `look` | `show` (`flowers`, `ghost`, `warmth`, `mark`), `seconds` for what it leaves behind | Every game that can see the keeper draws it |
| `move` | `move` (`wobble`, `sway`) | The body moves so |
| `light` | `blocks` | It lights that far round the keeper in the dark |
| `sound` | `cue`, `listen_blocks` | The cue is heard; animals that near sit down to listen |
| `help` | `heal`, `every_seconds`, `blocks` | The server mends friends that near, hurt and not in a fight. Never the wearer |

A keepsake begins with the numbers of the lowest uncommon piece of its slot,
and Upgrade at the Hearth makes it as strong as the best uncommon one there is
(`Tuning.Renewable`). To add one, add it to the file: a new `show` or `move`
also needs its drawing in `cmd/emberkeep/charms.go`. **Cues are not played
yet**: the sound code is on another branch.

### Twists

`progress.Weapon.Twists` has a pick (1 or 2, 0 for none) for each of the four
Twist places of a type, and its mastery. `PickTwist` picks one when the weapon
has reached that place's level, or at once where the keeper had picked an old
15% perk or mastery: the free new pick. `Character.TwistsDue` counts the picks
that are open. The old perks stay saved and still work, until #477 takes them
away. What a Twist does is #477's.

## Messages

Protocol 29 is every change of 2.2 at once. `internal/proto/quests.go` and
`internal/proto/fight.go` say what each message means; the kinds on the wire
are 113 to 156 (`internal/wire/later.go`, where one function for each message
both writes and reads it).

| For | Asked by a game | Told by the server |
|---|---|---|
| Quests (#462, #464) | `QuestAct`, `TalkAct`, `PropAct` | `Journal`, `QuestNote`, `TalkOpened`, `QuestReward`, `QuestProp`, `CastAt`, `QuestMarker`, `SceneState`; the world `Scene` |
| Twists, keepsakes (#466, #477) | `PickTwist`, `UseCharm` | `Outfit`, `CharmUsed` |
| Made looks (#487) | `SaveLook`, `LookAct` | `MadeLook`, `Looks` |
| Shared skill code (#480) | `Hold`, `Touch`; `Press`, `Held` and `Points` on `Strike` | `Holding`, `SpotMoved`, `SpotEnded`, `ShotTurned`, `LobStopped`, `Status`, `Shoved`, `Laid`, `LaidGone`; more on `Blow`, `Shot` and `Spot` |
| Codex, mixes, Echoes (#483, #484, #486) | `CodexMet`, `Emote` | `Codex`, `CodexNote`, `Firsts`, `Mixed`, `Emoted` |
| The Old Keeper (#485) | `HoldKey` | `Lantern`, `KeyHeld`, `OldKeeper` |
| Sounds (#189, #474) | `Motion`, `Hold` | `Motioned`, `Built`; `Hit`, `Thing` and `Block` on `ShotEnded`, `Cause` on `Hurt`, `Place` on `DungeonNote` |

A quest's messages carry ids and never text: the game has the same files. A
game turns the bubbles of a talk itself, at its keeper's own speed, and says
only that a talk is over.

**Built today on the server:** it tells a keeper who joins their `Journal`,
`Codex`, `Firsts` and `Looks`; it keeps a `PickTwist`; it tells others the
`Outfit` (but no made look); and it does the whole row for sounds. The shared skill parts (#480) say what a
`Hurt` came of and what a `ShotEnded` hit, but none of their own messages. Every other
request, but `UseCharm` and `QuestKnowAll`, is read and ignored until its issue is built, and the game sends and
shows none of them yet.
