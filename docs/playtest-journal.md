# The playtest journal

For tuning a fight or a quest we need to know what happened, and where. The game can keep
that, on your own computers (#622). It is off until you turn it on. Only a
[playtest scene](playtest-scenes.md) always has it on: marks, slow moments and journal need no
setting there. Nothing is sent
anywhere. There is no chat, no voice, no password and no key in it.

There are three parts: the marks, which a player makes; the slow moments, which their game
writes; and the world's journal, which its server writes.

## Marks

Turn on **Playtest marks**: Esc, Settings, Playtest. Then press **F9** when something is worth
a word. The game keeps the moment of the press at once: a picture of the screen, the place,
the time, your level, weapon and health, your quest step, and the creatures within 40 blocks
with their levels and health. In a [playtest scene](playtest-scenes.md) it keeps the scene's
name, level and weapon too.

Then a small box asks what happened. Enter saves your note. Esc keeps the mark with no note.
A mark is written before the box opens, so it is not lost when you close the box, or the
game. The world does not stop while you type.

In a fight the box waits until 5 seconds after the last blow. The words "Mark kept" show
until then. You can mark up to 12 moments in one fight and write about each of them after it;
more are kept too, but not asked about.

It works in every world, also on a friend's server: the server is told nothing.

### Where it is

In the folder `playtest` of the game's own folder, beside `settings.json`:

| System | Folder |
|---|---|
| macOS | `~/Library/Application Support/Emberkeep/playtest` |
| Windows | `%AppData%\Emberkeep\playtest` |
| Linux | `~/.config/Emberkeep/playtest` |

`marks.jsonl` has one JSON line for each mark (`"event":"mark"`) and one for each note
(`"event":"note"`, with the `id` of its mark). The pictures are beside it, at most 1600
pixels wide. To delete all of it, delete the folder, or see [The page](#the-page). The game makes a new one.

**The limits:** 300 pictures, the oldest removable ones go first, and their words stay. `marks.jsonl` grows
to 8 MB, then becomes `marks.older.jsonl`, and a new one starts.

A goroutine of its own writes (`internal/journal`): the game never waits for the disk. When
the disk refuses, the game says so and goes on.

## Slow moments

With Playtest marks on, or in a playtest scene, the game also looks at every 5 seconds of play. It writes one line
to `moments.jsonl`, beside the marks, when they had a frame of 100 ms or more, or fewer than
30 frames a second: the place, the frames a second and the longest frame. The first 5 seconds
in a world, or after the window was behind another, do not count.

## The world's journal

The server of a world writes it, in the folder `playtest` of the world's folder, as
`journal.jsonl`. To turn it on:

- **A world the launcher opens:** turn on Playtest marks in the game. The launcher tells the
  server at the world's next start.
- **A server started by hand:** `emberkeep-server -playtest`, or `EMBERKEEP_PLAYTEST=1`.
- **The game alone, with no server** (`go run ./cmd/emberkeep`): with Playtest marks on when
  it starts, and always in a playtest scene. Such a world has no folder, so the journal is beside the marks.

A friend's server keeps one only if its host turned it on. To delete it, delete the folder
while the server is stopped.

Each line has `event`, the time `at`, and `t`, the server's clock in seconds since it started:

| `event` | What it tells |
|---|---|
| `start`, `stop` | The server opened or closed the world: seed, version, places |
| `join`, `leave` | A keeper came or went |
| `fight` | A fight that is over: the place, how long it was, how it ended (`won`, `fell`, `left`, or `away` when the last of them got away), each keeper and each kind of creature |
| `scene` | A [playtest scene](playtest-scenes.md) started, or started again: its name, level, weapon and questions. What follows was played in it |
| `fall` | A keeper's health was gone: what did it, its level, where |
| `xp` | XP, what it was for, and whether it brought a level |
| `loot` | What a keeper got: each piece by its name with its rarity, and the counts of the rest. A piece on the ground is told when it is theirs, picked up or left lying |
| `quest` | A step: where they were when they came (`on`), a quest taken, a step begun, a hint (`nudge`, `show`), a quest done |

**What is one fight:** a keeper and a creature that hit or dodge one another are in a fight
together, and everybody who joins in is in the same one. It is over after 8 seconds with no
hit, dodge or attack, or 3 seconds after the last creature is beaten. Its length is from the
first of them to the last.

For each keeper a fight has the health they took and lost, their lowest health, the hits both
ways, dodges, blocks and falls, the skills they started, and how far from the creature and how
far above it they stood on average when they hit it. That tells of a fight won from a rock.
For each kind of creature it has the level, the number, the number beaten, the health left,
and how many attacks landed on somebody. The training dummies are no creatures.

The file has the same limit as the marks: 8 MB, and one older file. The server never waits
for the disk: when the disk refuses, it says so once in its log, and the game goes on.

## The page

```text
go run ./cmd/playtest page
```

It reads what this computer kept: the player's own folder and each world of the launcher. It
writes `playtest.html`, one file with the pictures in it, which opens in any browser and asks
for nothing from elsewhere. Look through it before you send it to somebody: it has the
players' names, their notes and the pictures.

| Option | What it does |
|---|---|
| `-o <file>` | The page to write. Default `playtest.html` |
| `-days <n>` | How many days back it goes. Default 7. 0 takes everything |
| `-delete` | Deletes what is kept, after a list of the folders and a question. It writes no page |
| folders | Read these instead: a world's folder, or a `playtest` folder a friend sent |

The page skips linked journal files, duplicate mark IDs and lines longer than 64 KiB.
It checks limits before filtering by date. One page accepts up to 250,000 records,
128 MiB of JSON and 192 MiB of encoded pictures. For larger collections, read fewer
folders at a time. Stop the game and server before using `-delete`. The command
checks for changed files after confirmation and removes only regular journal files
and pictures with the game's timestamp names.

For each time the server ran, the page has:

- the playtest scenes played: the tries, how they ended, and the questions for the tester,
- each win over a creature 3 levels or more above the keepers, and how it was done: how far
  away and how high they stood, their dodges and blocks, the attacks made and how many hit,
- each fight of 10 seconds or more in which no creature attacked,
- the marks, with the picture, the note, and up to six journal entries from the minute before,
- the fights by the keepers' levels and weapons against the creature, and each fight,
- falls, and for each keeper the XP an hour and the time between fights,
- quest steps that were open for 5 minutes or more, or needed the answer,
- quiet stretches: 2 minutes or more with no fight, XP, loot or quest step,
- slow places, and everything in order.

A mark finds its world by the world's seed, and its moment by the server's clock, which the
game knows. So two computers may differ by up to 10 minutes. A mark of a world whose journal
is not here is at the end of the page.

The code: `internal/playtestpage` makes the page, `internal/journal` has the lines and the writer, `internal/server/diary.go` what the
server notes, and `cmd/emberkeep/slow.go` and `marks.go` what the game does.
