# Quests: the formats, and how to write one

The contract of #461, for the quest epic (#460): the quest file, the cast
file, a keeper's journal, the messages, and what version 2.2 saves and sends
besides. The formats are built (`internal/quest`, protocol 37, save form 25).
So are the tools (#465): the checker, the quest map, the robot player and
[the writer's guide](#writing-a-quest), and
[the rules on the server](#how-the-server-plays-a-quest) (#462). The screens
(#464) are in [the UI document](ui.md#quests).

## Files

`data/quests/cast.json` is everyone who talks. Every other
`data/quests/<id>.json` is one quest, named by its id. `internal/quest` reads
them (`Read`, `ReadCast`, `Load`; `Written` is every quest, and `Built` those
the game offers), strictly: a field missing or
unknown, or a value out of range, stops the read with a message that says
where, for example `quests/late_book.json: steps[2].objective: 9 words, and
the most is 8`. `Load` also checks the files against each other: each speaker
is in the cast, each quest needed is there, no quest needs itself through
others, no Memory is given twice. `go run ./cmd/playground -validate <folder>`
runs the same reader, and the checker but for the walk to each place.

`data/quests/scenes/<id>.json` is one [set piece](#a-set-piece).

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
| `icon` | Its picture, by an id. The book shows it from the first day, so it tells nothing of the end |
| `icon_done` | Optional. Its picture once it is done, when that would tell the end: the egg of quest 24 |
| `needs` | What comes first: `quests` done, `any` of these (2 or more) done, the least keeper `level`, a `weapon` type unlocked. `{}` for nothing |
| `props` | Its things: `id`, `name`, `model` and `spots`. The id may not end in `_` and a number |
| `talks` | What is said |
| `steps` | 1 to 40 steps, done in order |
| `leads_to` | Optional. The quest its keeper is on as soon as this one is done, if they followed it. That quest must need this one |
| `rewards` | `xp` (little: all quests share [one budget](balance.md#quests-and-xp)), and optional `essence`, `weapon` (a type it unlocks), `keepsake`, `surprise` (true: until the quest is done the book says "A surprise" in place of the keepsake's name), `opens` (ids of lasting things that are built: `quest.Lasting`, [what a quest gives for good](#what-a-quest-gives-for-good). The checker refuses any other), `seats` (who takes their seat in the Great Hall) |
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
| `build` | `id`, and perhaps `at` | A part of what the keeper built in a `build` step before: its `room`, `door`, `bed`, `light`, `window` or `seat`. `at` counts from it: z is straight out of the door, the window or the seat, and x is to its side. What is not there any more is passed; the door, the window or the seat is then where the build was |

### A talk

A talk is its `id`, 1 to 30 `lines` and no `choices`, or 2 to 6. A line is a
bubble: `who` (one of the cast, or `you`), `text` (at most 160 characters: two
short sentences), and optional `clip` (a movement: `laugh`, `think`, `point`),
`more` (only "Tell me more" shows it) and `speech` (the spoken
line's id, only when it is not the one worked out from the talk, see
[Spoken lines](speech.md)). A choice is `id`, `text` (at most 48) and
optional `then`, the talk that follows. No answer is wrong.

### Words for a Home world

A new world (the Home layout, #549) has no giant Keep. A text that names a place
of the Keep has other words for such a world, beside the old ones:

| Where | Field |
|---|---|
| A line of a talk | `home`: the other text |
| A prop | `home`: the other name |
| A step | `home`: `objective`, `nudge`, `show` and `marker`, each only when it is another |

They follow the same rules as the old words and may not be the same as them. A
recorded line's Home words are a line of their own, with `-home` at the end of
the id ([Spoken lines](speech.md)). The client picks by the world it is in
(`Book.Home` in `internal/quest/home.go`), and so does the server for the `marker`; an older world never sees them. All of
them are in [one table](quests/home-words.md): add a new one there too.
`TestAHomeWorldNamesNoGonePlace` fails when a text of a Home world names a place
that is not there. A step in a set piece is passed: it brings its place along.

### A step

Every step has `id`, `kind`, `objective` (at most 8 plain words), `icon` and
`hints`: `nudge` after 90 seconds without progress, `show` after 3 minutes.
Optional: `marker` (a place, when the mark is not where the step is; in an `order` step it is on what tells the answer, and after the Show hint the mark is on the next right thing), `before`
and `after` (talks), `lend` (a weapon type to hold while the step lasts, in its set piece only if it has one), and
`in` (the id of a set piece the step takes place in; not for a `scene` step,
which names its own).
What its kind needs is in a field named as the kind, and no other kind's field
may be there:

| `kind` | Its field has | Done when |
|---|---|---|
| `talk` | `who`, `talk` | The talk is over |
| `go` | `to` | The keeper is there |
| `find` | `prop`, `count` | That many are found |
| `carry` | `prop`, `count`, `to` | That many are brought |
| `use` | `prop`, `count`, optional `hit` | That many are pulled, lit or rung. With `hit` they want a blow and not the use key: `weapon` (a type), `skill` (0 the attack, 1 to 4 the skills), `draw` (0 to 1, how far a bow is drawn). Each may be left out: `{}` is any blow. An arrow counts only for the step it was loosed on. Optional `wakes` (one of the cast): they sleep in this brazier until it is lit. Optional `calls`: true for a lantern that calls the Old Keeper: a keeper holds the lantern's key (`G`) beside it. It is one thing in a set piece, wants no `hit`, and is there once in a quest. Each `use` step with a `hit` before it lights an equal part |
| `order` | `prop`, `spots` | They are used in that order. A wrong one starts the row again |
| `match` | `pairs` of `prop` and `to` | Each is in its place |
| `defeat` | `foes` (`kind`, `count`, optional `name`), `at`, optional `dodges` (1 to 9) | They are calmed. With `dodges`, the keeper was in an attack's shape and out of it as it landed that often; calmed foes come again until then |
| `protect` | `who`, `at`, `waves` of foes | The waves are calmed. Whoever it is is never harmed |
| `follow` | `who` or `prop`, `path` | The keeper walked with them to the end |
| `chase` | `who` or `prop`, `path`, `catches` | They are caught that often |
| `wear_or_hold` | `weapon` or `keepsake` | It is in hand, or worn |
| `build` | `checks`: `what` (`room`, `door`, `light`, `seat`, `blocks`, `fittings`, and [those of 2.5](#parts-that-are-new-in-25)), `count`, and `of` (names) for `blocks` and `fittings` | The keeper's land passes each |
| `choose` | `who`, `talk` | One of the talk's answers is given |
| `scene` | `id`, optional `foes`, and with foes optional `mends` | The set piece is over: its foes are calmed, or its film has played |

### Parts that are new in 2.5

Quests 18 to 25 use these. All eight are offered. A quest that needs something the engine lacks would wait in `quest.Waiting`, which is
empty now, and the game would not offer it. `questtool check` counts what a waiting quest lacks and stops nothing; `-waiting` shows it.
[Notes on 2.5](quests/needs-2.5.md) has what is smaller than its script.

| Where | Field | What it is | Built |
|---|---|---|---|
| A step, a line of a talk, a `says`, a prop's spot | `when` | For whom it is there: `done` or `not_done` a quest, `awake` one of the cast, `answer` given in the quest `of`. All that it names must be so. A step that is not for a keeper is passed; the last step is for everybody, and one line of each talk | Yes. A spot is there for whoever did it and for the friends with them |
| `scene` | `seconds` | How long this film is, 0 to 120, whatever its set piece's file says | Yes |
| `scene` | `at` | A film in the world at this place, with no set piece ([more](#what-a-keeper-builds)) | Yes |
| `build` | `way_in`, `bed`, `flowers`, `giant_seat`, `giant_back` in `checks` | A room with a gap or a door; a bed; flowers near a window; a flat top 7 to 13 blocks up, and what stands behind it | Yes |
| `build` | `counts` | The step counts the things of its one check: 3 of 6 flowers | Yes |
| `says` | `on` `gone` | Said once as a keeper comes to where they built, and it is not there any more | Yes |
| `people` | `size` | How many times as large as they are, 0 to 4 | Yes |
| `follow` | `prop` | A thing leads: it goes to the next place of `path` while a keeper of the quest is near, and shines. It has three looks (`look` of a part), one for each third of the way. Its thread lies before it | Yes |
| `go` | `lights`, `back` | A prop with a lamp for each place of `through` and one for `to`, lit in passing, in turn; it stays lit. With `back`, who is well off the way and below it is back at the last lamp they lit, and loses nothing. With `back` a `says` may be on `slip` | Yes |
| `go` | `quiet` | Everybody goes on tiptoe: no weapon is out in that set piece, and nobody jumps in the step. Who runs hears a pebble, and Pip says "Shh!". Nothing else happens | Yes |

### What a keeper builds

Quests 18 to 20 (#472) look at what a keeper built anywhere on their land. `internal/homecheck` does the looking,
`internal/server/quest_home.go` feeds it and `quest_film.go` plays the scenes.

- **It looks a little at a time.** Each keeper's land has one search, whoever asks. Ten times a second it asks for at most
  about 20,000 blocks (0.4 ms), and never starts over for a friend. It goes over what is round the keeper and what it
  found, and in turn over the rest of the land, the nearest first: something at the far end counts within a minute or
  so. A room of more than 40,000 blocks of air is gone over in parts, and the light and the bed of all its parts are its own.
- **It is forgiving.** A room is what has a roof and a way in: a hut of dirt, a cave with a lamp, a tree house, a palace. Half a
  wall of small cubes is a wall. A gap is a door, and a hole is a window. The shade of a tree is no room, but leaves on walls or on posts of logs in a wall are a roof.
  A roof may be of any height; under one more than 48 blocks up there must be walls round the place. A hole may be 8 blocks high and 12 wide. A block that shines counts in a room at any height, and a lamp of the Library too.
  How it looks is never judged, and nothing is ever changed, taken or used up.
- **A seat** is a square of 8 by 8, 5 to 14 blocks over the ground before it. A back and arms that stand on it are of the chair: 4 by 4 blocks that are free, open to the front,
  are enough. So one cube of the biggest brush is a seat, and what is built on it as a back or as arms never makes it none.
- **Pictures.** `Entry.Marks` has the `what` of each check that passes, and each has its own picture. They fill in any
  order, and are empty again when a wall is taken away. When a game is opened again nothing is lost while the land is looked over.
- **Where it is** is kept in the journal as the build is done (`Entry.At`). Its door, bed, light, window and seat are
  found again there every 2 seconds, so a wall that moved is no trouble. A step waits until they are known, a second or two after a restart.
- **A film in the world** begins as a keeper is within 26 blocks of `scene.at`, and `scene.seconds` later it is over. They may walk about in
  it. Who goes farther than 64 blocks sees it from the start again. Friends see one film. The game is told with `SceneState`.
- **What people do in it** follows from the file. One with a `size` below 1 comes from 40 blocks off as large as they are, and is
  small at the door. A giant with an `at` in a build lies behind the nearest hill, where nothing is built. One who is at the
  `seat` looks at it, turns round and sits down, with the boots on the ground: a chair that is too low for them has them a little smaller.
- **`follow` in a build** walks from part to part by the floors and the way in, while the keeper is within 20 blocks: they may stand in the room and look on. Whoever does not fit stays outside, waves in, and is happy.
- **They come again.** `child_visits` and `captain_visits` put who the quest's last step has in the build there again: the Child for 75
  seconds every 8 minutes, the Captain from 17:30 to 22:30. Only on the keeper's own land, only while it stands (`quest_visit.go`).
- **`-quest-step`** past such a build puts up a plain house or chair, for a playtest (`quest_sample.go`), and on the last step what the quest gives to build with stands before it. In the game nobody ever gets a block they did not place.

### Parts that are new in 2.4

Quests 7 to 17 use these, and the engine does them all:
[what is still missing in each quest](quests/needs-2.4.md#what-is-left-by-quest).

| Where | Field | What it is |
|---|---|---|
| A step | `says` | Talks in the middle of it: `talk`, and `on` `wrong`, `count` (with `n`), `thing` (with `prop`, `spot`) or `given` (with `who`) |
| | `people` | Who (`who`), or which prop that walks (`prop`), is `at` another place, `follows` the keeper, or is `gone`, while it lasts |
| | `look` | Up to 4 places the camera looks at as it starts. In a scene that is only to be seen they have the gold mark, when nobody comes |
| | `look_after`, `look_for` | Seconds into the step before it looks, and seconds for each place in place of 2.2; both at most 20 |
| | `picture` | An icon that hangs in the corner of the screen |
| | `own`, `any_order`, `tell_all` | Each friend does their own; steps in a row with one name are done in any order; the whole server hears of it |
| A line | `wait`, `cue`, `picture` | Seconds before it, a sound event with it, a small icon at the screen's edge |
| An answer | `if` | The quest that must be done for it to be offered |
| A prop | `keep` | It is the Keep's own `key`, `lock`, `lever` or `bars` |
| A spot | `behind` | The lever or lock to mark until the way is open |
| `go` | `any`, `through`, `jumps`, `still` | Places that do as well; places to pass first, in order; how many jumps; seconds without moving |
| `carry` | `round`, `how`, `turns`, `flip` | Those of the cast it goes to first; in the `arms` or `worn`; quarters to turn it; upside down |
| `use` | `one_by_one`, `beat`, `hold`, `aim`, `mirrors` | One thing shows at a time; seconds for a ring to close; seconds to hold the key; the prop of the mirrors that light the things, and how many |
| `follow` | `also` | More who walk along |
| `defeat`, a foe | `also`; `friends`, `barks` | More places the foes are shared out over; how many more for each friend, and how many seconds it only stands and barks first |
| `order` | `keeps`, `back`, `foes` | A wrong one starts again from there; a wrong one undoes only the last right one; foes between two right ones |
| `scene` | `waves`, `hit` | The foes come in turns; each is calmed by this hit, and none is harmed |
| A set piece's file | `hour`, `doors`, `links` | Its time of day; blocks that are air once a thing is done or a turn of foes is calm; boxes that put a keeper elsewhere |

### Talk and people

How the parts for talk and people work (`internal/quest/more_people.go`,
`internal/server/quest_people.go`, `cmd/emberkeep/quest_people.go`):

- **A talk in the middle of a step** (`says`) is said once, as what it is `on`
  comes. `count` is said as that many are done, also when two come at once. In
  a fight, a run, a beat or a set piece it is a small bubble that stops nobody;
  elsewhere it opens as any talk.
- **A line's `wait`** is a pause before its words, in seconds. The game shows
  dots; Space goes on at once. The line's `cue` is heard, and its `picture`
  shows for 4 seconds, 0.8 seconds into the pause: first nothing, then the crash.
- **From far off.** When who speaks is more than 48 blocks away, "from far off"
  stands beside their name. Nothing in the file says so.
- **`look`** turns the camera to each place for 2.2 seconds (or `look_for`) and back: as the
  talk opens in a `talk` or `choose` step, else as the step starts. Whoever
  walks away has seen enough. With Reduced motion it is a cut. The dragon hums for 7.5 seconds
  before its arms begin to open, and they take 4.2: so that look has `look_after` 7 and `look_for` 6.5.
- **An answer's `if`** hides it from who has not done that quest. Everyone must
  be left with 2. The server tells the friends on the quest what each answered
  (`TalkAnswered`), and the game shows the answers side by side.
- **The answer shown** (hint 2) makes the first answer of the step's talk glow.
- **`people`** are for one keeper and one step. `at` puts one of the cast
  there, `follows` has them walk behind that keeper, `gone` hides them. `wakes`
  says that this step wakes them, and not their brazier. `finds` is for a `go`
  step: once its answer is shown they come to the keeper, and the step is done.
  With `prop` in place of `who` it is a thing of the quest that walks. `yaw`
  is the way they face there, in degrees: 0 is east, 90 south.
- **`carry.round`** gives those the thing goes to before `to`, in order. Who is
  not awake for this keeper is left out, but for the last one. In a set piece
  with `seats` it is who already has a seat there (`Book.There`). The keeper walks
  up to each. The objective counts them. `says` `on` `given` is what each says.
- **`follow.also`** walk beside the one who leads. Everybody waits for the keeper.
- **A giant asleep** gives nothing: Pip offers their quest until the keeper has
  met them (`Quest.OfferedBy`), and the step that lights the brazier wakes them.
  Until a quest in the game wakes a giant, no brazier of theirs is there.

Friends on one step see the same, each from their own journal. Nobody can say a
wrong thing, and a game closed in the middle has the same step again.

### What a thing does by itself

A spot's `does`, one of these. Each has breath for a few runs, and after the
Show hint the nearest one waits to be taken.

| `does` | For | What it does |
|---|---|---|
| `hops_away` | `find`, `chase` | It hops off as a keeper comes near |
| `flies_far` | `chase` | It flies to the place of `path` farthest from the keeper |
| `flies_slow` | `chase` | It flies round its place, low |
| `lands_unseen` | `chase` | It is up in the air while somebody looks, and comes down when nobody does |
| `waits` | `chase` | It waits to be asked |
| `sneezes` | `chase` | An orange circle, a sneeze that hurts nobody, and it flies back and sits dizzy for 3 seconds: then it can be taken |
| `creeps_after` | `carry` | It backs off from who looks at it and follows who does not. It cannot be taken: it comes to its place behind the keeper |
| `any_beat` | `use` with `beat` | A press off the beat counts too |
| `does_nothing` | a prop no step uses | A wrong guess: it can be tried, shakes, and does nothing |

In a `chase` with these, each spot of the prop is a runaway, caught once.

### The key

F uses what is near. Some things want more of it:

- **In time (`beat`).** A ring closes on the thing and is gold while a press
  counts, so it works with the sound off. Too soon is a "clonk", costs nothing,
  and after three the thing waits: any press counts. So it does after the hint.
- **Held (`hold`).** A ring fills while the key is down. Pressing again and
  again does as well, and what was held stays when the key is let go.
- **Turned (`turns`, `flip`).** At its place each press turns the thing a
  quarter, and after each time round turns it over if it has a `flip`. The
  shape it must have shines behind it. It goes in by itself as it fits.
- **Mirrors (`aim`, `mirrors`).** The key held turns the first mirror that does
  not pass the ray on, slowly near its goal. What the ray passes over is lit.
  After the hint all mirrors but the last stand right. A friend who comes later
  finds them as they stand, and no press puts one out that is right for somebody.
- **A wrong try** in a `match` or on a `does_nothing` gives
  `NoteQuestAgain` with the thing's `Prop` and `Spot`: it shakes and
  `says` with `on` `wrong` is said.
- A press just after the last of many uses nothing else that is near.

What is of the Keep (`keep` on a prop) is used the Keep's own way. If it was
done before the quest, the step is done. The gold mark of a spot with
`behind`, or of a hidden room, is on the lever or the lock until it is open.
Each friend takes the key themselves, as it is in one keeper's pocket. An open
lock counts for all. A keeper at a shut lock who has not got its key has the
mark on the key, and the objective says "First take" and its name.

### A set piece

A set piece is a small world of its own (`data/quests/scenes/<id>.json`,
`quest.Stage`):

| Field | What it is |
|---|---|
| `$schema_version`, `id`, `note` | 1, the file's name, and a word for whoever reads the file |
| `copy` | Optional. The part of the `keep` or the `grounds` it starts as: `of` and `from`, its lowest corner. Without it the set piece starts empty |
| `size` | Its size in blocks: at most 160, 160 high, 160 |
| `under` | Optional. 0 to 16 blocks more under its lowest corner, for a floor or a cellar that is not in the copy. Places still count from the corner, so one down there has a height below 0 |
| `boxes` | Optional. Boxes laid over it in turn: `block` (a name, or `air`), `from` and `to`, both in the box, and `shape`: `round` is a disc, `dome` the upper half of a ball, which fill the box |
| `start` | Where keepers come in: `at`, and `yaw` in degrees |
| `starts` | Optional. The same, each with a `step`: who comes in at that step or a later one starts there, and who falls out comes back there |
| `cast` | Optional. Who is in it: `who`, `at`, `yaw`, and `after` (0 to 60): they come that many seconds after the step begins, and the mark is on their place |
| `foes` | Optional. Where its foes come up, in turn. Without it, in a ring round the middle |
| `hour` | Optional. Its time of day, 0 to 24, for the light and the sky. Without it, full day |
| `doors` | Optional. Boxes of blocks (`from`, `to`) that are air for a keeper once thing `spot` of `prop` is done in their journal, or with `turn` in place of both once the first so many turns of the scene's foes are calm |
| `bounces` | Optional. Boxes (`from`, `to`) that throw up a keeper who jumps in them, `up` blocks (1 to 12): washing on a line. A fall on one gives a little hop, but not with reduced motion |
| `slides` | Optional. Boxes (`from`, `to`) that carry who stands in them along `way`, [x, z] in blocks a second: a steep roof. Its foot must be out of the box |
| `links` | Optional. Who walks into the box `in` (its lowest and its highest block) is put at `to`, facing `yaw` |
| `seats` | Optional. True for the hall at supper: of its `cast`, a keeper sees those they have helped and whoever the quest's `rewards.seats` names, who comes in and sits down |
| `told` | Optional. What everybody on the server gets as a `tell_all` step in it is done: `line` (at most 80 characters), `cue` (a sound event), `lasts` (the sound that is heard for good since), `at` (a place in the Keep a ring of gold light goes out from) |
| `seconds` | How long a `scene` step with no foes plays: 0 to 120 |
| `stays` | Optional. Seconds that keepers stay after their last step in it, 0 to 20, to look about |
| `dragon` | Optional. [The dragon](dragon.md) lies in it: `at`, `yaw`, the props that are its `egg` and the loose `corner`, and `moves`: from a `step` on it does `move`, and as that step is done it does `done` once |

A set piece with a `copy` looks as the place it is a copy of: its blocks have
the same fine detail by the same recipes and the same Detail setting, and in a
copy of the Keep grass and flowers grow, chimneys smoke and the Keep's own
light falls (`cmd/emberkeep/quest_dress.go`,
[Fine detail](detail.md#recipes)). A block of `boxes` is dressed as one that a
player put there. Animals stay out of it.

A place `in` `scene` counts from its lowest corner. A step with such a place
is in the set piece it names with `in`, else in that of the last `scene` step
before it, else the next. **All places of a step are in one world**: nobody can
carry a thing out of a set piece. `Book.CheckStages` and a test hold that, and
that each set piece named has its file. These are there:

- `lesson_ground`: the training grounds as they are new. The middle is
  24.5, 8, 24.5.
- `bramble_ground`: the same ground for lesson 5: keepers come in at the middle and
  look at the bramble.
- `hall_supper`: the Great Hall at supper, with its doors shut and no creatures, for every
  quest that fills a seat. Each giant has their chair. Add 54, -60, 70 to a place in the Keep.
- `hall_seat`: the same hall, for the end of a giant's quest: keepers come in
  facing the tables, the Old Keeper is there, and the Gardener comes and sits
  down.
- `weed_garden`: the Gardener's corner of the Hearthyard, with nobody else in
  it. Add 200, 8, 30 to a place in the Keep.

- `parade_ground`, `splat_game`, `spire_climb`, `house_went_boo`, `moved_the_moon` and
  `statue_blinked`: the scenes of quests 9, 10, 11, 12, 16 and 17
  ([the set pieces](quests/household.md#the-set-pieces)). `internal/server/quest_walkable_test.go`
  walks to every place in them, and holds that each door is shut until its lever is pulled or its landing is calm.
- `warm_way`: under the Ember Root (quest 24): a passage, a stair, the round room with the dragon, and a dark way on.

### Order, turns and friends

What the parts of 2.4 about scenes and fights do. All of it goes by the quest's file, and `scene_tour.json`
in `internal/server/testdata/quests` has every one of them.

- **In any order** (`any_order`): a group of steps in a row with the same name. A step in it is a `talk`, `choose`, `go`, `find`, `carry`,
  `use` or `wear_or_hold`: a fight cannot be half done while something else is. All are open at once, with all their marks. A thing that
  lies where another step's thing still is waits for it: the mouse is found before it is carried. What is
  done out of turn is `did` in the journal. The entry's `step` stays the first that is open.
- **Turns** (`scene.waves`): as many kinds of foe as turns are a turn each; else they are shared out evenly. Each turn comes up at
  the next places of the set piece's `foes`, stays within 12 blocks of them, and waits until the one before is calm. The mark is on
  this turn's place. A closed game comes back to the turn it was in.
  A keeper can run past creatures: put a `door` with `turn` in the way on.
- **Time to read** (`barks` on a foe, 0 to 20 seconds): it stands where it came up and looks at the keeper so long before it may attack. While everybody in the fight reads a talk the time
  does not run, each next one of the turn waits 1.5 seconds longer, and one that is hit waits no more.
- **More for more friends** (`friends` on a foe): so many come with each friend who is in the fight. They must be calm too, and do not count.
- **Two places at once** (`defeat.also`): the foes are shared out over them, and each place has a mark.
- **Covered, and not harmed** (`scene.hit`): no blow takes any health. Each foe counts once, as that skill lands on it, stands there for 2.5 seconds
  and trots off. After the answer was shown any blow will do.
- **An `order` that `keeps`** loses nothing to a wrong one: what was right stays, and the next right one is asked for again from there. Only that one has the mark, from the start. Its `foes` come up between two right ones and hold on to the
  things until they are calm.
- **An `order` that goes `back`** loses one to a wrong one, and not the whole row: the door opened last shuts again (quest 12). After the answer was
  shown nothing shuts. `keeps` and `back` do not go together.
- **Each their own** (`own`): what a friend does does not count for the others.
- **The whole server** (`tell_all`): every keeper who is on gets `QuestTold` once for a party. Who joins later is told without a time: they
  see nothing, and what `lasts` is so for them. It is in no save: it is worked out from the journals.
- **The way in** to a set piece is the step's marker, or else the last place in the world before it. Who closes the game in a set piece is by that way in when they come back, on the same step.

### What a quest gives for good

`rewards.opens` names lasting things. Only those in `quest.Lasting` may be named, and each shows
in the keeper's own game, from their journal (`cmd/emberkeep/quest_lasting.go`, `quest_banner.go`):

| Id | What it does |
|---|---|
| `party_banner` | Stands by the hearth. A small one hangs over the party's cards |
| `map_librarians_key`, `map_smiths_key` | A gold keyhole on the Map (M), at the door that key opens. `map_` and any key of `data/keep/keep.json` would work |
| `house_bell` | Three small bells on a post by the hearth. They ring the three notes for a keeper who walks past |
| `star_map` | The roof of an arbour by the hearth. It glows at night |
| `two_shadows` | At night, two small shadows at the lamplighter's lit window |
| `teapot_family` | The sproutling family and their teapot in the Hearthyard, east of the fountain. One after another they hop for a keeper who is near |
| `psst_wind` | On the Causeway between the guardians a small wind says "Psst." |
| `toy_marble`, `toy_paper_boat`, `rag_mouse`, `childs_drawing` | Small things in the Library's group Gifts, free and as many as they like ([Fine building](fine-building.md)) |
| `giant_daisy`, `giant_tulip`, `giant_sunflower`, `first_prize_ribbon` | As those: flowers as high as a house, and a ribbon for a wall |
| `trophy_stand` | As those: a stand for the keeper's keepsakes |
| `child_visits`, `captain_visits` | The Child and the Captain drop in at what was built for them |
| `blanket_cape` | A cape of red wool over whatever the keeper wears, always. Friends see it (it comes with the keepsakes of `proto.Outfit`), each with another button (`cmd/emberkeep/quest_cape.go`) |
| `high_lantern` | Two lanterns, at the foot of the great stair and on the wall-walk over the middle gate (`quest.HighLanterns`). The use key at one goes to the other. Only who has it sees them (`quest_high_lantern.go`) |
| `true_page` | A page of the Codex, "The dragon and the fire", with the old line crossed out |
| `own_seat` | A chair at the head of the Great Hall with a cushion in the keeper's colours. Everybody on the server sees it, at supper and by day, also while its keeper is away |
| `supper_any_time` | "Go up to supper" at the stair lantern: the hall with all who were helped, and with friends of the party who are up there. "Go home" is at its doors. Who follows a quest whose step is in that hall is in the step as soon as they do, and stays where they stand |

A `weapon` is locked until the quest is done: the server refuses it. Then its type is unlocked for good, a first piece is in the pack, and the end of
the quest shows it and what it does (`TestAQuestUnlocksItsWeapon`).

### A foe that is somebody, and a fight won by being kind

A foe's `tough` (0 to 40) is how many times the health of its kind it has: 0 or nothing for once, and 0.01 for one that lets go at one hit.
Its `name` may be that of one of the cast: the game then draws them, about
five blocks tall and smaller as their bad mood goes, in place of the creature
(`cmd/emberkeep/quest_foe.go`). The cast member is not also standing there
while the fight goes on, and is after it.

A `scene` step's `mends` lets a healing circle win the fight (#468):

| Field | What it is |
|---|---|
| `prop` | The things to mend, one at each spot, in the set piece |
| `share` | How much of its whole health a foe loses for each, above 0 and at most 1. The foe with the most health left loses it |
| `half` | Optional. A talk said in small bubbles, that nobody has to answer, once half of the foes' health is gone |

A spot that heals (Tea Time, Ring of Embers, Warm Glow, Big Bloom) mends each
thing inside it once, whoever of the party laid it. Things still to mend have
the gold marks. Blows work as well. A fight that starts again has everything
thirsty again. Give the step `lend` with a weapon that heals, and it is in the
hands of everyone in the party for the step.

### How a thing looks

A prop's `model` is a name in `data/questprops/*.json`
(`internal/questprop`): a list of [pieces](pieces.md), each with `piece`, `at`
(voxels from the thing's own place, 16 to a block) and `turn` (quarter turns).
A model has `here`, how it looks while it is still to do, and `done`, how it
looks after: left out it stays the same, and an empty list has it gone. A part
may have `spot`, to be at that spot of the prop only, and `from` and `until`
(step ids), to be there from a step or up to it. A model with no such name
shows as a floating picture. A piece's name may also be one of `models/props`
([Props](quests/props.md)), for what is too large or too round for a piece.

What moves, turns or is of `models/props` is drawn by itself, and smoothly
between the places the server tells. A part may say more:

| Field | What it is |
|---|---|
| `when` | It is there in this state only: `held` (carried), `moves`, `warns` (about to sneeze), `dizzy` or `ready` (a press counts now). With no part for a state, those without `when` are shown |
| `frames` | More names, shown in turn with `piece`. With reduced motion only `piece` is |
| `nth` | It is there while the step is at its first, second, … thing: eyes that look at the next door |
| `look` | It is this one of the looks of a thing that leads the way (`follow.prop`), from 1: the ball of wool as an apple, a pumpkin and a chin |
| `times` | How many times as large it is; it is seen from farther then |
| `fixed`, `ray` | It stays as the thing turns; the mirrors' ray starts here |
| `layout` | It is there in worlds of this layout only: `old`, with the giant Keep, or `home` |
| `stands` | What the height in `at` counts from in a Home world, where the ground is not level: `ground` is the ground right under the part, `top` the higher side of a ledge that a low part lies astride of, and the id of another thing of the quest is that thing's floor. Left out it is the thing's own floor, as always in an old world |

A thing that is high on a wall of the Keep, or parts that lie far from their thing,
hang in the air or are stuck in a hill of a Home world: give them `layout` or
`stands`. `TestRobotsFinishEveryQuestAtHome` finds them, and a trail that does not
end at what its step wants (`stand_test.go` and `reach_test.go` in
`internal/questbot`, with what may be so and why). A model for a set piece has
neither: those look the same in every world.

And a model: `word`, what the key says before the thing's name ("Knock on");
`held` with `behind`, for what slides after its keeper on a rope; `within`,
with an empty `here`, for a part of another thing; `beasts`, one creature of
`models/creatures` for each spot, for a parade (quest 9,
`cmd/emberkeep/quest_march.go`): with each press of a step with a `beat` one
more comes, all of them walk behind the keeper of a step whose `people` has
them `follows`, and at each flag they bow. What is `worn` is round the
keeper's feet and hops, what is in the `arms` lies in them. `wearer` is a
creature that has the model on: it looks at the keeper, and spins while the key
is held on it (`use.hold`, `cmd/emberkeep/quest_newts.go`). `thread` is a list of
places of the Keep: a red thread lies on the floor along them to the thing while
a step wants it (`cmd/emberkeep/quest_thread.go`).

- A piece's front faces south. A keeper who enters `lesson_ground` looks
  north to south (+z), so `turn` 2 shows them the front, and +x is on their left.
- Stand a piece on the ground. Sunk into it, it gets no light and is black.
- A prop that no step uses only stands there. Its model has `"scenery": true`,
  or the checker asks whether a step forgot it. One that is not there at some
  steps, as the light by a talking statue, says `"sometimes": true` too: without it
  a step with nothing to show is a fault. A spot of it in a `scene` is in
  the set piece of every step that has one, so its parts say `from` and `until`.
- Never put a thing `near` a giant: it stands inside them. Give it its own place
  beside them. `near` is for where something is brought to.
- What a prop that only a later step wants shows is not there before that step. To have it
  seen on the way, let a scenery prop show it (the boot of quest 14 is `boot_home`).
- A thing of a quest is never quite dark: it has a little lamp light of its own
  (`thingLight`), so that a child finds it in a dim room.

A step's `icon` is a picture `art/quest/<icon>_48.png`
([the icons](quests/early-props.md)); without one a plain shape is drawn.

**What is seen and heard with a step.** Beside `models` a file of `data/questprops` may have `cues`, by the quest's id
(`internal/questprop/cues.go`). They change nothing in the quest. All that is heard there can be seen too.

| Field | What it is |
|---|---|
| `step`, `on`, `spot` | When: as the step begins, with `on` `done` as it is done, or as one thing of the prop `on` is done, or only the one at `spot`. For a talk step it is as the talk opens |
| `after` | Seconds after that |
| `sound` | A sound event |
| `who`, `at` | Over whose head, or at which place. A picture over a head hangs at most 7 blocks from the keeper, so that no other giant hides it |
| `piece`, `seconds`, `times` | A picture there, how long, and how large |
| `rings` | Rings of warm light that widen there, one after another: how wide each gets, in blocks |
| `look` | The camera looks there, if the keeper stands |
| `mood`, `until` | The music from this step until that one begins |

A model with `"own": true` is each keeper's own: a chair with the cushion of whoever it belongs to.

**How a thing sounds.** Picking a thing up, a lantern or a brazier that is lit
and one of the cast who wakes have sounds without any work. Another thing that
is done sounds by the end of its model's name (`propSounds` in
`cmd/emberkeep/audio_quests.go`); one with no line there is heard as the blow
that did it and the count that goes up. See [Sound](audio.md#quests).

### The cast

Each has `id`, `name`, `line` (one line for the Codex), `model` (their
figure), `seat` (their seat in the Great Hall from 1, or 0), and, once they
have one, `place` (where they are when no quest moves them) and `voice`. Optional
`yaw`: the way they face there, in degrees (0 is east, 90 south), so that a
giant looks at who comes.
Optional `rest`: `sit` or `kneel`, how they are at their place where the room is
low (the Cook, the Stargazer). Optional `carved`: they are a part of the Keep (the
two gate guardians), so they are there to talk to and no body is drawn (where no Keep stands, it is). Someone
with no `place`, as the ghost or the onion, is where a step's `people` puts them.
One with a seat is a cold brazier until a keeper lights it; one without, like
the weeds, is always awake. A step wakes
the one it is about, unless a step's `wakes` names them: they sleep in that
brazier until it is lit. Pip offers the quest until then, so the file names the
giant as its `giver`. The Great Hall and the quest book count a quest as that of the
first of its `seats`, and else as its giver's (`Quest.Teller`).

## Writing a quest

This is all you need to add a small quest. You write one file, and no code.

### From an idea to the game

1. **Say it in one line.** "The Cook needs his small spoon, which is as big as
   you are." If the line is not fun, the quest will not be.
2. **Copy the example** at the end of this page to
   `data/quests/<your_id>.json`, and give it your id, name and `order`. An id
   is for ever, so pick a plain one.
3. **Write the steps first**, then the talks. Three to six steps are a small
   quest. Use at least two kinds of step.
4. **Find your places** (below).
5. **Check it.** Run this until it says `OK`:

   ```sh
   go run ./cmd/questtool check
   ```

   A line `problem:` must be put right. A line `look at:` is advice: read the
   sentence again, and keep it if you still like it. `-quick` leaves out the
   walk to every place, which takes a few seconds. A new quest that needs what the
   engine lacks goes in `quest.Waiting`.
6. **Look at the whole set.** The map shows which quest opens which, and what
   each gives:

   ```sh
   go run ./cmd/questtool map -out /tmp/quests.svg
   ```

7. **Play it**, from any step, with every quest before it done:

   ```sh
   go run ./cmd/emberkeep -quest big_spoon -quest-step 2
   ```

   A step in a set piece begins by the way into it. `-quest-all` has every other quest done too, also the Odd Jobs that the
   story does not need: `-quest seat_at_the_table -quest-step 5 -quest-all` is the feast with everybody and everything.

   For a picture of one place, `-quest-view x,y,z,x2,y2,z2` stands the keeper at
   the first three and has them look at the last three: of the step's set piece, or
   else of the Keep. With `home:` before them they count from what the keeper built (`-quest-step` puts up a plain one), and `-quest-wait 12`
   stands there for 12 seconds first, for a moment of a scene in the world. Write it with `=` when it begins with a minus. `-quest-talk ID`
   opens that talk of the quest, `ID:2` its second line, and `none` opens no talk.
   Both are for `-screenshot` only:

   ```sh
   go run ./cmd/emberkeep -screenshot /tmp/ghost.png -hour 12 -quest house_went_boo \
     -quest-step 7 -quest-view=9,25,18,8,27,13 -quest-talk ghost
   ```

   `-fight -quest-screen weapon -quest-looks ID` shows the card with that quest's reward, and `keepsake` its second page.

8. **Let the robots play it:**

   ```sh
   go test ./internal/questbot -run 'TestRobotsFinishEveryQuest/big_spoon' -v
   ```

9. **Read it aloud** to someone, and have someone else play it who has not
   read the file. Then open a pull request. It checks and plays every quest
   again.

### Finding a place

A place in the Keep is counted from the Keep's middle at the Crag's top: x to
the east, y up, z to the south. Write it so for every world: a Home world has no
giant Keep, and the game finds the spot in the Home Hex by itself
(`Land.KeepPlace`, `internal/worldgen/keepplace.go`). A place outside every box of
`planSites` there has no spot, and `TestEveryPlaceOfTheQuestsIsInTheHomeHex` says so. The game's `-x`, `-y` and `-z` count from the
corner of the world, so add 896, 308 and 896. The Cook at `[20, 64, -40]` is:

```sh
go run ./cmd/emberkeep -x 916 -y 372 -z 856 -hour 12
```

Press F3, and walk or fly (Z, while the debug text shows) until you like a spot. The text ends with "in
the Keep's numbers: 20.0, 64.0, -40.0": those three go in `at`. In the training
grounds it shows the numbers for `{"in": "grounds"}`. Some to start from:

| Where | `at` |
|---|---|
| The Great Hall's floor | x -50 to 50, y 64, z -66 to -10 |
| The Garden Ward, by the west wall | `[-120, 0, 84]` |
| The Gardener, on the grass west of the beds | `[-196, 0, 18]` |

- Prefer `{"near": "cook"}` to a number. If the Cook moves, your quest does.
- `{"in": "hearth"}` and `{"in": "land"}` are the keeper's own. They build
  there, so put nothing there that must stand in one exact spot.
- The checker walks from the keeper's hearth to each place. "Nobody can walk
  there" means a wall, a drop or a closed room. "Inside a block" means the y
  is too low.
- Keep one step's place under a minute's walk from the last. A quest is
  not a walk.

### Writing for two readers at once

A child of six and the grown-up beside them read the same words. Give each
their own joke, in the same sentence. Never write one line for the child and
then one for the grown-up.

The way that works: **the words are plain, and the thing they say is odd.**

> My soup has gone lumpy. I turned my back for 300 years.

The child laughs at lumpy soup. The grown-up laughs at the 300 years. Nobody
had a word explained.

- **The objective is for the child.** It says what to do, in at most 8 words,
  with no joke in it: "Bring the spoon to the Cook." Someone who reads slowly
  must be able to play from the objectives and the icons alone.
- **The jokes are in the talks**, which nobody must read to go on.
- **Put the long version behind "Tell me more"** (`"more": true`): old tales,
  second jokes.
- **People are funny because they are serious.** The Cook does not know that
  he is funny. No winks, no puns explained, no "haha".
- **Nobody is mean, and nobody is stupid.** A joke is never on the reader, on
  how somebody looks, or on who did it wrong.
- **Nothing is scary.** Foes are cross, lost or in the way. They are calmed,
  never killed. Nobody dies, and nobody is left alone in the dark.
- **Nobody is blamed**, not even for the Old Keeper's hall.
- **No answer is wrong.** Each answer is what a different child would say, and
  each gets its own reply.
- **A Memory may be quiet.** It is the one place for something a little sad.
  It ends kindly.
- Take no names, characters or lines from other games, films or books.

### The reading rules

The checker holds these:

| Rule | If not |
|---|---|
| A bubble, a hint and a Memory have at most two sentences | `problem` |
| An objective is one sentence of at most 8 words | `problem` |
| Sentences of at most 14 words | `look at` |
| Words of at most 8 letters, but for names | `look at` |
| A plain word where there is one: "use", not "utilise" | `look at` |
| No dark words | `look at` |
| Fewer than ten of one foe in a step | `look at` |
| The two hints say different things | `look at` |

`nudge` is a push: "It lies in the garden, by the west wall." `show` is the
answer, whole: which mark, and which key. By their second hint nobody is ever
stuck.

### What goes wrong most

- **A prop with too few spots.** A step that finds three needs three spots.
- **A talk that nobody opens.** Every talk is in a step, or in the `then` of an
  answer.
- **A weapon the keeper does not have.** Lend it (`"lend": "bow"`), or put it
  in `needs`.
- **A reward given twice.** A weapon, a keepsake, a shortcut and a seat are
  each in one quest only.
- **A foe that is not there.** The checker lists a name near
  yours if there is one. The kinds are the `enemies` of
  `data/dungeons/spring.json`.
- **Two things in one spot**, so that the use key picks the wrong one.
- **A puzzle with its answer only in the talk.** Put it in the hint too.

### What the robots prove

The robot player (`internal/questbot`) joins a real server as a game does, and
sends only the messages a game sends. It finds its way by the gold marks, the
things and the cast that the server tells it of. From the file it takes only a
puzzle's answer. It plays each quest alone and as a party of four. In every
step one keeper leaves the game and comes back. Then it checks that nothing
was lost, that the quest never went back, that each reward came once, and that
every talk of `says` `on` `count` was said.

It does not prove everything. It walks through walls (that a place can be
walked to is the checker's part), it sees no pictures, and it cannot say
whether a quest is fun.

`internal/questbot` has a small stand-in for the quests' server rules, so that
the robot itself is tested. On the real rules it plays the small sample and
`internal/server/testdata/quests/grand_tour.json`, which has every kind of
step, and `scene_tour.json`, which has turns, covering, doors, stairs and steps in any order (`scene.go`). `TestRobotsFinishEveryQuest` plays the game's own quests on the
real rules, and `household_test.go` plays quests 7 to 11 over a game that is closed and opened from its save (`Config.Again`) and with a friend who leaves
for good (`Config.Gone`). `builds_test.go` does the same for quests 18 to 20, for which the robot builds its own house, window boxes and chair (`house.go`). With `Config.Each` every friend takes the quest themselves, which is all a real party can do so far. It also guesses how long a new reader takes alone, and fails when
for good (`Config.Gone`). `warm_thing_test.go` does both with quests 23 to 25, from the book of all that is written. With `Config.Each` every friend takes the quest themselves, which is all a real party can do so far. It also guesses how long a new reader takes alone, and fails when
the four lessons that give the basic weapons take over 15 minutes together.
Only play tells the real time.

`home_test.go` plays every quest again in a Home land, and the whole story in one
world, from the first quest to the last, in an Old and in a Home land.

At a `use` with `hit`, the robot holds the weapon, stands where its blow or
skill reaches, and strikes until the server counts it (`strike.go`).

### A finished example

"A Spoon for Someone Large" is a whole small quest: a talk, a thing to carry
and a bell to ring. It is a test's file
(`internal/questcheck/testdata/quests/big_spoon.json`) and not in the game. A
test holds that it is shown here as it is, and passes the checker without one
`look at`.

```json
{
  "$schema_version": 1,
  "note": "The finished example of the writer's guide (docs/quests.md). It is no quest for the game.",
  "id": "big_spoon",
  "name": "A Spoon for Someone Large",
  "chapter": "odd_jobs",
  "order": 1,
  "giver": "cook",
  "icon": "spoon",
  "needs": {},
  "props": [
    {"id": "spoon", "name": "the big spoon", "model": "big_spoon", "spots": [
      {"place": {"in": "keep", "at": [-120, 0, 84]}}
    ]},
    {"id": "bell", "name": "the soup bell", "model": "small_bell", "spots": [
      {"place": {"in": "keep", "at": [26, 64, -40], "within": 3}}
    ]}
  ],
  "talks": [
    {"id": "ask", "lines": [
      {"who": "cook", "text": "My soup has gone lumpy. I turned my back for 300 years.", "clip": "think"},
      {"who": "cook", "text": "I need my small spoon. You may need both arms."},
      {"who": "cook", "text": "The big spoon is out on loan. Somebody lives in it.", "more": true}
    ]},
    {"id": "thanks", "lines": [
      {"who": "cook", "text": "There it is! Did you wash it?", "clip": "laugh"}
    ], "choices": [
      {"id": "yes", "text": "Yes.", "then": "clean"},
      {"id": "sat", "text": "I sat in it.", "then": "sat_in"}
    ]},
    {"id": "clean", "lines": [
      {"who": "cook", "text": "Oh. That was where the taste was."}
    ]},
    {"id": "sat_in", "lines": [
      {"who": "cook", "text": "Everybody does. It is a very good spoon."}
    ]},
    {"id": "lunch", "lines": [
      {"who": "cook", "text": "Lunch! It is only 300 years late."}
    ]}
  ],
  "steps": [
    {"id": "hear", "kind": "talk", "objective": "Talk to the Cook.", "icon": "talk",
      "hints": {"nudge": "The Cook is in the Great Hall.", "show": "Follow the gold mark. Then press the talk key."},
      "talk": {"who": "cook", "talk": "ask"}},
    {"id": "bring", "kind": "carry", "objective": "Bring the spoon to the Cook.", "icon": "spoon", "after": "thanks",
      "hints": {"nudge": "It lies in the garden, by the west wall.", "show": "Pick up the spoon at the gold mark. Then go back to the Cook."},
      "carry": {"prop": "spoon", "count": 1, "to": {"near": "cook", "within": 6}}},
    {"id": "ring", "kind": "use", "objective": "Ring the soup bell.", "icon": "bell", "after": "lunch",
      "hints": {"nudge": "The bell is next to the Cook.", "show": "Go to the gold mark. Then press the use key."},
      "use": {"prop": "bell", "count": 1}}
  ],
  "rewards": {"xp": 60, "essence": 10, "opens": ["party_banner"]},
  "memories": [
    {"id": "twelve_bowls", "name": "Twelve Bowls", "text": "The Cook still sets out twelve bowls. Nobody has come home yet."}
  ]
}
```

Why it is so:

- `hear` says at once who wants what. Its third bubble is only for those who
  ask for more.
- `bring` ends by the Cook (`"near": "cook"`), so nobody walks back for the
  `after` talk.
- `thanks` asks a question. Both answers are right, and both are about the
  same bad idea.
- `ring` is a loud little end: the child does something, and lunch is served.
- The Memory is the quiet part: twelve bowls, and nobody home yet.

## How the server plays a quest

`internal/quest` has the rules of a step (`play.go`): what a keeper did goes
in, and their entry comes out. `internal/server/quest_*.go` feeds them. Only
the journal lasts. Everything else is of the moment and is made again from the
journal: after a restart a keeper is on the same step, as far on as they were,
with every loose thing back at its place. No quest changes a block of the
world, and a request that may not be done changes nothing.

- **One objective.** A keeper may take many quests and follows one. When it is
  done the next one they took is followed.
- **Things** are each keeper's own. What is in hand is brought by coming near
  where it goes. Put down, it waits there. Whoever leaves the game or the world
  with it finds it at its place again. A thing that `hops_away` is out of
  breath after three hops.
- **The cast.** Someone with no `place` waits by the keeper's hearth while a
  step wants them, so nobody is looked for in vain. Those of a step in a set
  piece are in there and nowhere else: outside it only the way in is marked, and
  nobody has its talk.
- **A party moves together.** What a keeper does counts for each friend on the
  same step within 32 blocks. A friend's wrong try never counts. Each friend
  takes the quest themselves. **Not offered by any screen yet:** the server also
  has `QuestJoin`, with which a friend joins at the step another is on (on the
  same step they keep what they did of it), and one who has done the quest helps,
  for no second reward. Only the robots send it.
- **Creatures** of a step are seen by the keepers in its fight and by nobody
  else. They are as strong as the lowest of those keepers can take, give no XP
  and drop nothing. Who is down gets up by themselves. What is calm stays calm.
- **Creatures wait for who reads** (`internal/server/quest_peace.go`, #501). A keeper reads while a talk is open, with its
  pauses and its answers, while the pages of a reward show, and for 1.5 seconds after either. While everybody in a quest's fight reads, no
  creature comes up, comes nearer or strikes, and an attack that was winding up is called off. While only some read, the fight goes
  on for the others: nobody goes for those who read, and nothing hurts them. In a ward of the Keep the creatures go
  on too, for the ward is everybody's and a talk may be about something else, and those who read are not gone for and not hurt.
  Nothing else on the land attacks anybody. A talk is no shield for ever: it holds a fight up for 5 minutes, and spares one keeper
  while others fight for 60 seconds. A second of it comes back for every 5 without a talk. The pages of a reward count for 60 seconds at most.
  Sparring and dungeons know nothing of it.
- **Walking and chasing.** Who walks with a keeper waits for them. Who runs
  from them has breath for three runs. Touching them is catching them.
- **Building** is looked at once a second, on the keeper's own land within 16
  blocks of them. A room is any closed place, a door counts as shut, and they
  may stand in it or beside its door. Light from the hearth does not count.
- **Set pieces.** Coming up to the gold mark takes a keeper in, to a friend's
  if one is in it. The game is told which one (`SceneState`) before its blocks
  come, so it dresses them as it first draws them. Travelling home leaves it. They are in again when they come
  back to the mark, or wait 10 seconds by it. Leaving one that is only to be
  seen counts as having seen it.
  Its blocks are one world for all in it; an open door is told only to those it is open for.
- **Hints** come by themselves: the nudge after 90 seconds without progress,
  the answer after 3 minutes. After the answer the engine helps: a wrong one of
  an `order` does no harm, any blow is right, nothing hops or runs away, and a
  weapon the keeper does not have is not waited for.
- **Talks** open one at a time, and the others wait. One that a game never ends
  is over after 5 minutes. A talk step's talk can always be asked for again.
- **Rewards** are given in the same moment as the quest is done in the
  journal, and saved with it: once, whatever the connection does.

A quest whose file changed is put right as the keeper joins (`Book.Mend`): a
step that is gone starts the quest again, and marks that are gone are left out.

`server.Config.Quests` plays other quests than the game's, for tests and tools.
`internal/server/quest_engine_test.go` plays all of it: alone, in a party, over
a restart in every step, and by keepers who do whatever comes to mind.

## What is saved

Save form 21 (`internal/server/save.go`) has for each keeper, besides what
form 18 had, three records with a form of their own, and one for the world:

| Record | Package | Holds |
|---|---|---|
| Journal | `quest.Journal` | Each quest taken (its step by id, how much is done, which things, the answers, steps done out of turn, where what was built for it is), the quest followed, Memories, lasting things, who is awake, and "I know all this!" |
| Codex | `codex.Known` | Entries found, the skills seen that go into a mix, the best tries at Echoes (#483, #484, #486) |
| Made looks | `madelook.Shelf` | Up to 20 looks, the one worn over each weapon type, boss marks (#487) |
| Firsts (the world's) | `codex.Firsts` | Who found each mix and Echo first |

Two things are kept where they belong, not in the journal: the weapon types a
keeper has unlocked are in their progress, and keepsakes are pieces in their
gear. So nothing can disagree. All four records share `internal/record`.

A form 18 world gets empty records, all four basic weapon types unlocked, and
everything else as it was. Form 20 (#469) changed only what is in the records: all
sixteen weapon types, and form 2 of the journal. A form 19 world loads with
the later types locked. Form 21 (#472) is form 3 of the journal, with where a build is
(`Entry.At`); a form 20 world loads with none.

### Weapon types and families

A **family** is a role: Melee, Ranged, Magic or Support (`progress.Family`).
A **type** is one weapon: the Bow (`progress.Type`). Until version 29 there was
one type to a family and one word for both. All sixteen planned types have
their numbers and ids in `internal/progress/types.go`. One is built when its file
`data/weapons/<id>.json` is there: [How to build a weapon](weapons.md). A
record holds all sixteen since #469, so building one changes no save and no
message; one with fewer types reads with the others new. A game from before #469
refuses the longer record, so 2.4 has protocol 30 and save form 20.

- `progress.Weapon.Unlocked` says a keeper has a type. `Character.Unlock`
  gives one, at half the keeper's level. `Character.Hand` may be `NoWeapon`.
- **The server refuses a type the keeper has not unlocked** (#466): to hold
  (`SetWeapon`), wear, make or forge one. `quest.Book.Opens` gives the quest
  whose `rewards.weapon` opens a type; the Weapons menu names it.
- **In the training grounds the Weapons menu has "Try it here!" on a locked type**
  (#469): the server lends it (`tryOut`) until the keeper picks another, starts
  Sparring or leaves the grounds. A weapon a quest lent stays.
- A lent weapon (`lend`) is held unlocked or not. It gains no XP, only the
  skills of its level work, and the keeper cannot put it down. That of a step
  in a set piece is in hand in there only.
- Gear keeps its `Line` (a family's, or cloth); a weapon also has a `Type`.
  `Craft` and `Forge` name the type wanted.
- `gear.Piece.Keepsake` is a keepsake's id: a keeper has one of each, and it
  is never broken down or given away. See "Keepsakes".

### A new keeper's first weapon

A new keeper starts with cloth, bare hands and nothing unlocked
(`progress.Newcomer`, `gear.StartBare`), and gets their first weapon from the
Starter Weapon Rack in the courtyard (#609). Pip's Lessons (#467) unlock the
others, and can give the first one too. A keeper that a world already has keeps every weapon they had.
`server.Config.Armed` starts new keepers with the four basic types: tests
and measurements use it, and so does the game for `-screenshot`, `-bench` and
`-fight` without `-quest`.

- **The rack** gives one weapon of `data/rack/rack.json` to a keeper who has
  none, with `ArrivalAct` `ArrivalTake` and the weapon's `Type`
  (`internal/server/rack.go`). The server checks that the weapon is on the
  rack, that the keeper is on their feet within 5 blocks of it
  (`server.RackNear`), and that they have no weapon yet: no weapon type is
  unlocked in their saved progress (`Character.Armed`). A type that is
  unlocked is never locked again, so nobody takes twice, and one who has
  played before is offered nothing. The answer is their `Gear` and
  `Progress`; a request that is refused gets none. Each keeper takes their
  own, also two at once. See [The Starter Weapon Rack](ui.md#the-starter-weapon-rack).
- **The rack and the lessons.** Pip offers the lessons for the weapons a keeper
  lacks first (`readyOf`). The lesson of the weapon from the rack comes after
  them: its steps lend that weapon, so it can be finished, and it gives its
  XP but no second weapon. What it says then is "You have this one already.
  Now you know how to use it!".
- **Pip wakes** when a new keeper stands by their hearth: a short hello, and
  the way to the rack. F by Pip shows
  four pictures, one for each lesson that gives a weapon and needs nothing.
  In a world of the Old layout, where the courtyard is about 400 blocks away,
  the pictures come at once after the hello; the rack stands there too.
  It is the game's own talk (`cmd/emberkeep/quest_first.go`), and only the
  choice goes to the server, as `QuestTake`. See [Quests in the
  interface](ui.md#quests). A keeper from before the lessons, with weapons
  and no quest, is greeted once on a computer, and the lessons are an offer.

- **Bare hands** strike nothing. A dungeon or Sparring start with them is
  answered with a `QuestNote` `NoteQuestRefused`, whose `Quest` is the first
  quest that gives a weapon ("" while there is none) and whose `Who` is the
  friend with bare hands, 0 for the keeper who asked. A weapon a step only lends
  counts as bare hands. In Sparring a friend with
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

**A keepsake has its own picture**, `cmd/emberkeep/art/quest/<id>_48.png`: the
end of its quest, the inventory and the slot it is worn in show it. They are
drawn in `cmd/skillicons/keepsakes.go`; `go test ./cmd/skillicons -run
TestTheKeepsakePictures -write-keepsakes` writes them.

A keepsake begins with the numbers of the lowest uncommon piece of its slot,
and Upgrade at the Hearth makes it as strong as the best uncommon one there is
(`Tuning.Renewable`). To add one, add it to the file: a new `show` or `move`
also needs its drawing in `cmd/emberkeep/charms.go`, and a new `cue` its sound
in `charmSounds` (`cmd/emberkeep/audio_quests.go`). Every game that is told of
the charm plays the cue where its keeper is.

### Twists

`progress.Weapon.Twists` has a pick (1 or 2, 0 for none) for each of the four
Twist places of a type, and its mastery. `PickTwist` picks one when the weapon
has reached that place's level, or at once where the keeper had picked an old
15% perk or mastery: the free new pick. `Character.TwistsDue` counts the picks
that are open; `combat.Weapon.Due` only those with something built to pick,
which is what the game asks for. `Character.TwistsOn` gives the picks that
count: a pick whose place is not open counts as none.

**What they do (#477).** Each weapon's
file in [data/weapons](../data/weapons) has two `twists` for each place,
both of one skill, and its `masteries`. A `change` holds the fields of the
skill that change; the changed skill goes through the skill's own reader, so
a Twist can use every shared part ([Weapon skills](skills.md#twists-477)), and
a mistake stops the file from loading. `combat.Weapon.Twisted` gives the
weapon with a keeper's picks: the server fights with it (`Server.held`), and
the game aims, waits and moves by it (`game.wield`). A Twist with no `change`
is not built yet: the screens show it as "Coming soon!", and the server
refuses it. #482 built the Fire Staff's and the Ember Censer's; #481 builds
the rest.

**The rules**, kept by the server (`Server.pickTwist`): a first pick is made
anywhere outside a fight; one in place of another is as free, beside any
hearth of the land (`server.HearthReach`). A friend is told of the picks by
`Outfit`, and which Twist a shot or a circle has by `Shot.Twist` and
`Spot.Twist` (`proto.TwistLook`).

**The old perks do nothing any more.** They stay in the record, as each
leaves its free pick. `PickPerk` and `PickMastery` stay in the format; the
server answers them with `Progress` and keeps nothing.

## Messages

Protocol 29 is every change of 2.2 at once, protocol 31 every change of 2.5 (`Entry.At` in the journal, `Look` on
`QuestProp`, `Size` on `CastAt`, and `UseLasting`), and protocol 30 every change of 2.4: `PropTurn` with `Turn` and `Flip` on
`PropAct`; `Prop` and `Spot` on `QuestNote`; `Flip`, `From` and `Until` on `QuestProp`; `TalkAnswered` and `QuestTold`. `internal/proto/quests.go` and
`internal/proto/fight.go` say what each message means; the kinds on the wire
are 113 to 159 (`internal/wire/later.go`, where one function for each message
both writes and reads it).

| For | Asked by a game | Told by the server |
|---|---|---|
| Quests (#462, #464) | `QuestAct`, `TalkAct`, `PropAct`, `UseLasting` | `Journal`, `QuestNote`, `TalkOpened`, `QuestReward`, `QuestProp`, `CastAt`, `QuestMarker`, `SceneState`, `TalkAnswered`, `QuestTold`; the world `Scene` |
| Twists, keepsakes (#466, #477) | `PickTwist`, `UseCharm` | `Outfit`, `CharmUsed` |
| Made looks (#487) | `SaveLook`, `LookAct` | `MadeLook`, `Looks` |
| Shared skill code (#480) | `Hold`, `Touch`; `Press`, `Held` and `Points` on `Strike` | `Holding`, `SpotMoved`, `SpotEnded`, `ShotTurned`, `LobStopped`, `Status`, `Shoved`, `Laid`, `LaidGone`; more on `Blow`, `Shot` and `Spot` |
| Codex, mixes, Echoes (#483, #484, #486) | `CodexMet`, `Emote` | `Codex`, `CodexNote`, `Firsts`, `Mixed`, `Emoted` |
| The Old Keeper (#485) | `HoldKey` | `Lantern`, `KeyHeld`, `OldKeeper` |
| Sounds (#189, #474) | `Motion`, `Hold` | `Motioned`, `Built`; `Hit`, `Thing` and `Block` on `ShotEnded`, `Cause` on `Hurt`, `Place` on `DungeonNote` |

The row of the Old Keeper is built (#485). Lesson 5 (#467) uses it through a
step's `calls` (`internal/server/quest_lantern.go`), with two calls:

- `arrival(p)` plays his short scene for one keeper: he comes, says hello,
  nods and goes. Nothing is harmed. It gives the seconds it takes, or 0 when
  he is with somebody else: then ask again later.
- `lessonLantern(p, share)` puts light in the keeper's lantern on the land,
  or in their set piece, where it does not fill by itself. When it is full, `HoldKey` calls him.

A quest's messages carry ids and never text: the game has the same files. A
game turns the bubbles of a talk itself, at its keeper's own speed, and says
only that a talk is over. A `TalkAct` with `TalkEnd`, a quest and no talk says that the pages of that quest's reward are over.

**Built today on the server:** it tells a keeper who joins their `Journal`,
`Codex`, `Firsts` and `Looks`; it plays the quests, with every message of
that row; it keeps a `PickTwist`; it tells others the `Outfit` (but no made
look); and it does the whole row for sounds. It tells
all of the shared skill parts (#480) but `Shoved`, and the game shows them,
but for `Holding` ([Weapon skills](skills.md), "What a game is told and
shows"). It keeps a `CodexMet` and tells the whole row of the Codex
([What is kept](codex.md#what-is-kept)), and it does the [Echoes](echoes.md)
(`Emote`, `Emoted`); the mixes themselves are #484's. Every other request, but `UseCharm` and `QuestKnowAll`, is read and
ignored until its issue is built, and the game sends and shows none of them
yet.

Added to protocol 29 as the skill parts were built, before its release:
`Thick` on `Spot` (a wave), `Ground` on `LobStopped`, `At` on `Status`, and
the state `StatusKeeps` (11). A game or a server of protocol 29 from before
that does not read these messages.
