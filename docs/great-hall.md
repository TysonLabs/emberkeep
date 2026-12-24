# The insides of the Keep

The `great_hall` recipe dresses the rooms inside the Keep (#459): the Great
Hall, the gallery and its two ways in, the four towers a keeper can climb,
and the twelve hidden rooms. It changes no block. [Fine detail](detail.md)
has the contract of a recipe, and [the Keep](keep.md) the blocks themselves.

**The story.** The giants left in the middle of supper and mean to come back.
The keepers look after the place, and sleep under the tables. The mice have
moved in, each with a trade. Nothing here is broken or sad.

## What is where

| Place | What a player finds |
|---|---|
| The Great Hall | Fifteen windows, each its own story: Heartfire, the gate, the walk, the four seasons, six keepers. A map of the ward on the ceiling. Four laid tables: bread and cheese, pies and fruit, soup and stories, cake and games. A bed or a den under each. Two lit hearths, four tapestries, a gold beast on each pillar, and the keepers' gifts before the thrones |
| The gallery | Thirty larders behind bars, each a small shop with one kind of thing, 16 of them with a picture sign. The two cells that the ways in cut are left bare |
| South-east tower | The bell-ringers: hay, ropes, beds, kites, the bell |
| South-west tower | The cooks: plants, soup, larder, laundry, stars |
| Middle south-east tower | The collectors: coats, dressing up, music, clocks, birds |
| Middle south-west tower | The makers: workshop, yarn, paintings, maps, lamps |
| The hidden rooms | Somebody's own things in each, and its sign in gold on the back wall |

**The ceiling is a map.** It has the three rings of walls and a star for each
hidden room at one tenth of its real distance from the Keep's middle
(`greatMapScale`), north to the north. The sign beside a star is the sign on
that room's back wall. The map tells the ward and the side, not the door.

**There are exactly twenty mouse doors** (`great_hall_mouse_door_1` to `_20`):
two in the hall, two in the gallery, one at the foot of each tower, and one in
each hidden room. `TestThereAreTwentyMouseDoors` counts them.

## How it is made

- **A table a place** (`greatBuild` in `great_hall.go`), worked out once from
  the Keep's plan: which block carries what, and which type the plan laid
  there. `Claims` is a look in the table and a check of the type, so a changed
  block is plain at once, with what stood on it.
- **Two places a table.** `great_hall` has the pictures that are drawn at
  Coarse too. `great_hall_things` is plain when Coarse.
- **Pictures** are letters in Go (`greatArt`), four stitches a block, or eight
  in the windows. `greatCloth`, `greatGlass` and `greatDoorKey` say which
  material a letter is.
- **Where a thing stands** is in the plan's voxels, 16 a block: `stand` on a
  floor, `pile` on another thing, `hang` from a ceiling, `lean` on a wall,
  `drape` over an edge.

| File | What |
|---|---|
| `great_hall.go`, `_art.go`, `_shell.go` | The table and its helpers; the pictures and the materials; floors, walls, chests, books |
| `great_hall_glass.go`, `_pictures.go` | The fifteen windows; every other picture |
| `great_hall_hall.go`, `_gallery.go`, `_towers.go`, `_rooms.go` | What is in each place |

To add a thing: find its place's file, add a line, and run
`go test ./internal/detail/dress -run 'Great|Mouse'`. The tests tell you if it
stands in a wall, in another thing or in a way, or if the block that should
carry it is not there.

## The ways stay clear

Nothing stands in a doorway, in the hall's aisle, in the middle of a passage,
or between a hidden door and the first four blocks before the back wall, below
three blocks up. A thing two voxels high or less may lie there: a mat, the
carpet's tassels. No thing is on a block beside a hidden door, which moves.
Every piece but the door mats is passable.

## The budget

Quads at level Full, as `TestGreatHallHoldsItsBudget` counts them
(2026-12-23), and the most that the test lets pass:

| Place | Quads | Most |
|---|---|---|
| The Great Hall | 53,906 (10,648 at Coarse) | 60,000 |
| The gallery | 41,852 | 44,000 |
| A way in | 1,122 | 2,000 |
| A tower | 15,040 to 21,838 | 23,000 |
| A hidden room | 2,526 to 5,266 | 5,500 |

From the six fixed views the recipe holds at most 6 hundredths of `MaxQuads`
(5.4 at Medium from the north ward), and 20 for a player who stands inside.
The insides have no line of their own in "The quads, shared" of
[Fine detail](detail.md). Until the architect gives them one, they count in
the 32 hundredths of what is built, and **Medium in the north ward then holds
31.9 of the 32**.

## Not done

- No picture has been taken in the real game, by day or by night, and no frame
  time was measured. The look was checked in a plain software render, which
  has no lamps, no sun and no shadows.
- The towers and the hidden rooms have few lanterns. More are blocks, and
  so are the Keep's to add. The gallery has a torch between every two
  larders since the wave 2 fixes, and all of them have the Keep's light
  indoors ([The Keep's own light](detail.md#the-keeps-own-light)).
