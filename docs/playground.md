# The playground

The playground is a second program. It shows a character on its own, on a
plain stage, and saves a sheet of pictures. It does not load the world, so it
starts at once, and the light is the same every time. Two sheets made from
the same commands differ only by what changed in the character.

Use it to check a character you made in a voxel editor, to compare gear sets,
and to see a movement one moment at a time.

It does not show how movement feels in the world: stopping at a wall, or a
shadow across a step. Use the game for that.

## Build and run

```sh
make build
./bin/playground -list
./bin/playground -out views.png
```

`make build` builds `bin/playground` beside the game. `-list` prints the
characters, the movements and the parts that can be asked for.

## The three kinds of sheet

| Sheet | Command | What it shows |
|---|---|---|
| Views | `./bin/playground -out views.png` | One character from the front, three-quarter, right side, back and left three-quarter |
| Movement | `./bin/playground -motion run -out run.png` | One character at several moments of a movement |
| Line-up | `./bin/playground -lineup -out all.png` | Every character side by side |

![The starter character from five sides](images/playground-views.png)

![A run, twelve moments 0.05 seconds apart](images/playground-run.png)

## Options

| Option | Default | Meaning |
|---|---|---|
| `-out FILE` | none | The PNG file to save. Required, unless `-list` is given |
| `-model N` or `-model NAME` | `1` | The character: its number in `-list`, or its name |
| `-models DIR` | `models` | The folder of characters made in a voxel editor. See [Making a character](models.md) |
| `-pose NAME` | `stand` | For views and a line-up: the movement to hold the character in |
| `-motion NAME` | none | Make a movement sheet of this movement |
| `-frames N` | `12` | With `-motion`: how many moments to show, from 1 to 64 |
| `-every S` | `0.05` | With `-motion`: seconds between moments |
| `-angle D` | `90` | With `-motion` or `-lineup`: where the camera stands, in degrees round the character. 0 is in front, 90 is on its right, 180 is behind |
| `-focus PART` | `body` | The part to show: `body`, `head`, `torso`, `hands` or `legs` |
| `-light NAME` | `sun` | `sun` for full sun, or `shade` for no sun |
| `-cell WxH` | `360x480` | The size of one cell, in points, from 64 to 1024 each way |
| `-lineup` | off | Make a line-up |

The movements are the same ones the game's `-pose` option takes: `stand`,
`walk`, `run`, `sprint`, `back`, `strafe`, `jump`, `fall`, `land`, `roll`,
`swim` and `tread`.

A dodge roll is shown from its start to its end across the moments asked
for, so `-every` does not change it.

## Reading a sheet

- The ground has a line at every block. A block is half a metre.
- The character faces +X. In a view from 90 degrees it faces the right of the
  picture.
- The title along the top says what the sheet shows. The label under each
  cell names its side, its moment, or its character.

## Examples

```sh
# The face of the starter character, large.
./bin/playground -focus head -cell 400x400 -out face.png

# A sprint from the front, 16 moments.
./bin/playground -motion sprint -frames 16 -angle 0 -out sprint.png

# The second gear set, mid-jump, from every side, in shade.
./bin/playground -model 2 -pose jump -light shade -out jump.png

# A character from your own models folder.
./bin/playground -models my-models -model Ranger -out ranger.png
```

## Limits

- The light is the game's sun or its shade. The game has no sunset and no
  lamp light on a character yet, so the playground has none.
- It shows characters only. Blocks, decorations and monsters are not in it
  yet.
- It needs a graphics card and a desktop session, as the game does. It opens
  a window that is not shown.
