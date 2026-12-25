# The cast: bodies and movement

How the people who talk look and move (#463): Pip, the giants, who are
memories of warm cream-gold light, and the Old Keeper, who is really there
(#485). Who they are is in `data/quests/cast.json` ([Quests](quests.md)): its
`model` is the `id` of a figure here.

**Built:** the figures, their movement, the code that draws them, and
the game's answer to the server's `CastAt`, on the land and in the quests'
scenes. The giants a keeper helped sit in the Great Hall
([Quests](ui.md#quests)): the game places them itself, from the journal.

## Rules for the look

- Nobody is frightening. Faces are large, cheeks are warm, everyone smiles.
- A memory's light is cream to gold, never orange or red: those are danger.
- Each is known by the shape alone (`casttool -shape`): a hat, a load, a belly.
- A giant is about 24 blocks tall (12 m), the Giant Child half of that, Pip a
  hand high, the ghost and the burglar as tall as a keeper.
- A giant who talks to a keeper kneels and looks at them.
- A giant's cubes (12 cm) have a shade each and dark creases, and no line round
  them: a line looks like graph paper there. The small ones, with 16 cubes a
  block or more, have a fine line round each (`castLines`).
- The two gate guardians are the Keep's own statues: their figures are only for
  their faces in a talk. Their eyes are always shut and their mouths never move
  (`TestTheStatuesNeverOpenTheirEyes`), and `carved` in `cast.json` keeps them from
  being drawn in the world. A Home world has no Keep, so they are drawn there.
- Who walks is told ten times a second and drawn on the way between
  (`walked`); who is suddenly more than 6 blocks away is there at once.
- Nobody starts a step at a giant's boots: where a step or a set piece starts,
  a giant who is there for something else is 19 blocks away or more
  (`TestNobodyStartsAtAGiantsBoots`). The one whose quest it is may be nearer. From 45 blocks all of one is in view.

## The files

All are in `data/castmodel/`, version 1, and read strictly by
`internal/castmodel`. `playground -validate` checks the folder as a whole: a
data folder has all of it or none.

| File | What it holds |
|---|---|
| `skeletons.json` | The skeletons: bones with their parent and joint, and what touches the ground |
| `figures/<id>.json` | One body: its skeleton, colours and shapes |
| `clips/<skeleton>.json` | A skeleton's postures and clips |

### A figure

x is to the figure's own left, y is up and z is ahead, in voxels.

| Key | What it is |
|---|---|
| `voxels_per_block` | How fine it is: 4.25 for a giant, 40 for Pip |
| `solid` | true for someone who is there (Pip, the weeds); false for a memory, seen through a little, with embers rising |
| `palette`, `glow` | Its colours, and how much of each is its own light (0 to 1) |
| `joints`, `sizes` | Where this body's joints are when not the skeleton's; a bone made larger with all that hangs from it |
| `level` | Bones that stay upright whatever the hand does: a lantern, a hod |
| `extras` | Shapes shown only when asked for. The Old Keeper has `crook`, `shield`, `bow` and `heart` |
| `carries` | Shapes it has with it, by their `show`: the Captain's `drum` with its sticks. They show in every posture but `ease` |
| `shapes[]` | Strokes in order: `bone`, `kind` (`box`, `ball`, `tube_x`, `tube_y`, `tube_z`, `pebble`, `pillar`), its two corners and its colour; `none` cuts away. `show` is an extra, something it `carries` or a face: `eyes_open`, `eyes_shut`, `mouth_smile`, `mouth_open` |

### Movement

A **posture** is how one rests: `stand`, `kneel`, `sit` (on the ground), and
`seat` (on a bench), `lie` (a giant behind a hill, on the elbows, #472) and `ease` (sits down slowly and leans back with the hands on the knees, 6 seconds, and stays
so: a posture with `seconds` moves to its last key once). A **clip** is what they do over it: `idle`, `wake`,
`talk`, `laugh`, `think`, `point`, `wave`, and some of their own (the Old
Keeper's `tend`; Pip's `pleased` and `shy`; the giants' `sniff`, `skip` and `reach`). So each clip works standing,
kneeling and sitting. Turns are in degrees. The bones in a clip's `adds` are
added to the posture; its others replace it. The head looks at the keeper on
top of both, and the lowest contact always rests on the ground.

## In the game

`cmd/emberkeep/cast.go` draws them. `game.folk` is a list of `castSpot`: who is
where for **this** keeper. `game.castAt` fills it from the server's `CastAt`:

- `Clip` is a clip, or the name of a posture, which is then kept.
- `Size` is how many times as large as they are they stand there (0 is once): the Child in a playhouse is
  0.3. The game moves to a new size smoothly.
- `Awake` false hides them. When it turns true, light runs up from the ground
  and they stretch.
- `Sees` not 0 has a standing giant kneel.
- `castSpot.Show` and `Faint` are for the Old Keeper (#485): the extras he
  has, and how much of a bone is there. A key of `Faint` that starts with `:`
  is an extra (`:shield`). `cmd/emberkeep/giant.go` sets them from the
  server's `OldKeeper`.
- `Bare` draws only what `Faint` names, for a part of him that comes alone.
  `Pin` holds a place on a bone at a place in the world: his shield on the
  ground, his crook beside a keeper. `Veiled` draws a figure that is seen
  through without writing depth, so that danger drawn later is whole.
- While he is with a party, his place at home shows nobody: there is one Old
  Keeper. His clip `loose` (3.4 s) draws the bow and lets go.

They are drawn on the land only, to 220 blocks. With reduced motion the
embers and the pulse are still.

## Looking at them

```
go run ./cmd/casttool -out /tmp/cast.png                 # everyone, no window
go run ./cmd/casttool -out /tmp/c.png -who cook -rest kneel -clip talk -frames 6
go run ./cmd/emberkeep -screenshot /tmp/p.png -hour 20 -cast pip@hearth
go run ./cmd/emberkeep -screenshot /tmp/k.png -hour 12 -x 914 -z 846 -y 375 \
  -face 936,846 -pitch 12 -cast old_keeper,sit,tend,1@fireplace
```

`-cast` is `WHO[,posture[,clip[,seconds[,light]]]][@PLACE]`, with `;` between
several. `light` from 0 to 1 is how far the waking has come. `PLACE` is
`hearth`, `fireplace` or `x,z[,degrees]`; without one they stand ahead.

## What it costs

Six giants at once in the Great Hall at 20:00, 1920x1080, detail high, on the
development Mac (`-bench 8 -bench-still`, two runs each): the median frame went
from 6.3 and 6.7 ms to 8.7 and 9.2 ms, so about 2.5 ms for six. Moving one
giant takes about 0.016 ms of the processor. A figure may have at most 13,000
faces (a test); the Cook has the most, 12,414. Not measured on a slower
computer.
