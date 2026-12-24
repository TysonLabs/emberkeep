# Pip's jokes

Pip tells jokes by himself, in quiet moments: a riddle, a thought, or a remark
about what is going on. What he says in the quests is in
[Quests](quests.md) and in the [scripts](quests/scripts/00-read-me-first.md).

- The jokes: `data/jokes/pip.json`, read strictly by `internal/jokebook`.
- When he tells one: `cmd/emberkeep/pip_jokes.go`.

## Who sees them

A joke is the small caption that [small talk](ui.md#quests) is, with Pip's
face, and over Pip when he is in view. Only the keeper's own game shows it.
Nothing about it goes over the network, and the server does not know of it.
Pip tells none until the keeper has met him: a new keeper by the hearth first,
and one from before the lessons after his hello.

## How often

The setting **Pip's jokes** is on the Pip page of Settings. It works at once.

| | Next joke, in calm play | After something happened | When there is something to see |
|---|---|---|---|
| **Lots** (the default) | 60 to 90 s after the last | 12 s after the last, or later | 35 s after the last, or later |
| **Some** | 180 to 300 s | 60 s | 150 s |
| **Off** | never | never | never |

It counts from the end of the last joke, and by the game's own clock. After a
fight, a talk or a menu the next plain joke waits 15 s more.

He never tells one:

- in a fight, and for 5 s after the last blow near the keeper;
- in a dungeon, in Sparring, while the Old Keeper helps, or while the keeper is down;
- in a talk, a scene, a menu, the end of a quest, or on tiptoe;
- while a hint or small talk shows, and for 6 s after it;
- in the first 10 s of a new objective;
- while flying, or on the way to another world.

If one of these begins during a joke, the caption goes at once. That joke does
not count as told, and may come again from its start.

## What about

Something that happened goes first, then something to see, then what the keeper
is doing, then a riddle or a plain joke. After one joke of a group, that group
rests: 8 minutes for most (`jokeRests`).

| `when` | It is told | `of` |
|---|---|---|
| `riddle` | Any time. A question, 1.2 s of nothing, and the `answer` | |
| `plain` | Any time | |
| `day` | After the first steps of the game, and of each new day | |
| `walk` | After 220 blocks on foot | |
| `night` | While it is night on the land | |
| `hearth` | By the keeper's own hearth | |
| `build` | In build mode, after 6 blocks | |
| `fall` | After a fall of 12 blocks or more | |
| `won` | When the keeper beat a creature and all is calm | |
| `up` | When the keeper is up again | |
| `weapon`, `level` | A new weapon, a level up | |
| `treasure` | A chest, a piece of gear, a hidden room | |
| `idle` | Nobody has moved for 30 s | |
| `friend` | A friend comes, once each time the game runs | |
| `giant` | A giant who is awake, and was met before, is within 14 blocks | A cast id, or left out for any giant |
| `animal` | An animal is within 9 blocks | Its id in `data/wildlife`. Must be there |
| `ward` | The keeper comes into a ward of the Keep | Its name in `data/keep/wards.json`. Must be there |

There is no group for rain: it does not rain in the game yet.

## No joke twice

None is told again before all of its group were told. The `riddle` and `plain`
groups count as one, and so do a giant's own and those for any giant. Then the
round starts again, but not with the joke told last. What was told is in
`pip_jokes.json`, beside `settings.json`, on this computer only. Without the
file, or with a broken one, the rounds start again. A picture or a bench reads
and writes none.

## Write one

```json
{"id": "riddle_stick", "text": "What is brown and sticky?", "answer": "A stick. I ate it before I could finish the joke."}
```

1. Put it in the group it belongs to. A new group needs two jokes or more.
2. Give it an `id` of its own: small letters, digits and `_`, 64 at most. Begin with the group's name.
3. Write at most 160 letters and two sentences. Write numbers as words.
4. Read it aloud. It must be funny when it is only heard.
5. Run `go run ./cmd/playground -validate data` and `go test ./internal/jokebook`.
6. Look at it: `-joke riddle_stick` (below).

Pip is brave, cheeky and three hundred years old. He is never mean, and never
talks of anybody's body. Do not tell the story: no joke says what is asleep
under the mountain. Take nothing from another game, film or book.

**The ids are the names of recordings.** Line 1 is `joke-ID-1`, and an answer
`joke-ID-2` (`quest.Line.Speech`). If you change the words, record them again. Never
give an id to another joke.

## See one at once

- In play: start the game with `-joke any`, or `-joke riddle_stick`. Pip tells
  it first, about 2 s after it is calm.
- In a picture: `-screenshot joke.png -fight -hour 11 -joke riddle_stick`, and
  `-joke riddle_stick:answer` for the answer. `-menu pip` draws the setting.
