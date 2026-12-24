# Echoes

An Echo is a keeper-sized, silly copy of a creature's move (#486): dodge the
move three times, win, and you may do it at home to make your friends laugh.
**It is flavour, never power.** An Echo harms, heals, pushes and moves
nobody, and gives nothing. The pictures and the ideas behind each are on the
[storyboard](storyboards/echoes.md).

## Learning one

- A **clean dodge** is the server's own rule (`Dodged`): you were in the
  shape as it appeared and out of it as it hit. A step, a roll or a hop.
- Each clean dodge of a kind of creature lights one of **three leaves**, over
  your head or, in first person, at the top of the view. Only you see yours.
  An attack is one leaf, however many places it hits.
- The leaves last for the **whole run**: all waves of the training grounds,
  all rooms of a dungeon, or as long as you stay in a ward of the Keep. So a
  strong party that beats the first Sproutling fast still learns.
- With three leaves lit, the next **win** teaches the Echo: a wave cleared, a
  room beaten, or in a ward one creature of that kind beaten. A keeper who is
  down when the party wins learns too.
- A blow you take puts no leaf out. Losing or leaving the run puts out all;
  the most you had lit is kept ("best try").
- The **Seedling** has no attack. Its Echo's leaves light on the Nature
  Elemental's moves, while a Seedling stands within `seedling_blocks` of you.
- An Echo you have learned lights no more leaves.

What a keeper learned and tried is saved with them (`codex.Known`, save
form 19), and the world keeps who learned each first (`codex.Firsts`).

Learning one is told once: a banner with its name, and a toast that says it is
in the Codex and which key does it. It has one sound, and each leaf has a note
([Sound](audio.md#mixes-the-lantern-and-echoes)).

## Doing one

- **Y** opens the wheel: ten tiles, those you have not learned dark, with your
  best try and a riddle that says how to learn it. Click a tile, press its number, or use
  the left and right arrow keys and Enter. Y or Esc closes it.
- **Do it now**, on a learned Echo's page of the [Codex](codex.md), closes the
  Codex and asks for it like a tile of the wheel.
- An Echo lasts 2.6 to 3.6 seconds. In first person the view goes outside
  for it and comes back. What you hold is put away until it ends.
- Walking, a roll, a blow, a guard, or being hit stops it.
- There is none in a fight: not in a wave, in a dungeon room that is not
  beaten, or with creatures after you in a ward. The game says so.
- **Join in:** for `join_seconds` after a friend within `reach_blocks` starts
  one, Y does it with them, learned or not. The whole group starts again
  on the next beat, each `wave_ms` after the one before, so a row of Sprout
  Hops is a wave. Petal Twirls together lay one big flower; Granny Hugs go
  round everybody.
- Its flowers and mud are pictures. They go after `fade_seconds`.

## The data: `data/echoes/echoes.json`

Version 1, read strictly by `internal/echo`: an unknown field, a clip that
does not exist or a number out of its range is refused, with its place.

| Field | What |
|---|---|
| `reach_blocks` | How near a friend must be to join in |
| `join_seconds` | How long after its start a friend may join in |
| `again_seconds` | The least time between two asks of one keeper |
| `fade_seconds` | How long flowers and mud stay |
| `seedling_blocks` | How near the Seedling must be |
| `echoes` | The ten, in the wheel's order. A new one goes at the end |

| Field of an Echo | What |
|---|---|
| `id` | Its name in saves and messages. **Never change one**: the Codex uses the same id |
| `name`, `does`, `hint` | The words of the wheel. A hint is a riddle and blames nobody |
| `creature` | The kind whose move it copies |
| `clip` | Its movement, `data/animation/<clip>.json` |
| `word` | The small word over the head, as "Boing!" |
| `pop_ms` | When its funny moment is: the word, the sound, the flowers and the mud come then |
| `beat_ms` | The beat a group starts on |
| `wave_ms` | How much later each of a group starts than the one before, 0 for together |

### Its movement

An Echo's clip is an ordinary [clip](animation.md) on the layer `full`, with
`hold` and no `phases` or `hit_ms`. Its last key is its length: 2 to 4 seconds.
End on a held silly pose of half a second: that is where friends laugh.
The body alone hops and rolls; the keeper's place never changes.

The small things round the body (a sprout, a tail, petals) are code:
`cmd/emberkeep/echoesdraw.go`, by the Echo's id. Its sound is
`echoes.<id>` in `data/audio`. An id it does not know shows
its movement and its word only. They are cream, green, pink and mud, never
the orange of danger nor the blue of healing.

## Messages (protocol 29)

| Message | Says |
|---|---|
| `Emote{Echo, With}` | Asks for an Echo, to join in with a friend, or, empty, to stop |
| `Emoted{Who, Echo, With, At}` | Who does which, from when, and with whose group; empty when it stops early |
| `CodexNote` `CodexLeaf` | A leaf lit, or with 0 all out. Only to its keeper |
| `CodexNote` `CodexTry`, `CodexFound`, and `Firsts` | A best try, an Echo learned, and who was first |

`At` may lie a little ahead: the next beat. Every game draws the movement
from `At` alone, so all see it in step.

## Looking at one

The movement alone, as a sheet with no window:

```
go run ./cmd/playground -motion echo-puppy-pounce -hold none -at 0,700,1500 -out pounce.png
```

In the game, with friends:

```
go run ./cmd/emberkeep -screenshot hug.png -hour 11 -fight -grounds -menu echo-granny_hug
```

`-menu echo-ID:1` shows one friend alone, `echo-ID:2300` a moment 2.3 s in,
`echo-ID:1:2300` both, `echo-wheel` the wheel and `echo-leaves` two leaves
lit. The wheel's pictures are cut from the storyboards by
`tools/echo_pictures.py`.
