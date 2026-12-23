# Fine detail: the dungeons and the training grounds (#459)

How the rooms people fight in are dressed: the four Spring dungeons and the
training grounds, which are the Sparring arena too. The contract every
recipe keeps is [Fine detail](detail.md). Code:
`internal/detail/dress/halls.go` (the walls and floors) and
`halls_pieces.go` (what hangs on them); tests in `halls_test.go`. No block,
layout, prop, save or message is changed by it.

## The floor belongs to the fight

A 6-year-old reads the floor and steps out of the orange. So:

| Rule | Why | Held by |
|---|---|---|
| A dungeon's floor is flush, has colour only and carries no piece | A warning lies 0.045 block over the floor; one voxel is 0.0625 | `TestTheFightFloorIsFlat` |
| The tones of one floor are within 15 of 255, flagstone joints within 28. The dark lines of the glasshouse's plank path are the one exception | The wash of a warning is thin | `TestTheFloorIsQuiet` |
| The grounds' floor is not dressed by anybody (`Plain`) | Every swing carves the sand | `TestTheGroundsFloorIsNotDressed` |
| No colour near a warning's orange or a friend's gold on a wall, or on a piece under 4.5 blocks | They mean something | `TestNoWarningColourInTheHalls` |
| The low 2.5 blocks of a dungeon's wall are calm, but for the painted trellis; a room's story hangs from 3 blocks up | Bodies are read against the low wall | |
| A piece under 4.5 blocks is at most 3 voxels thick; higher up at most 14 from the wall. Onion strings may hang down to 3 blocks, the grounds' nooks are a block deep | The camera is often at a wall | `TestTheFightFloorIsFlat` |
| Nothing looks like a chest, a lantern, a glowing mushroom, a pane or a loose flower | Those are the server's props, and can be used | `TestPiecesKeepOffTheProps` |

Lily pads and a paper-sail boat are the only low pieces. They lie on the
cellar's water, in the one column against a wall. The pads have no flower:
its heart is gold.

## What each place says

- **Training grounds: heroes practise here, and someone looks after it.**
  Cut stone with a pale coping. Before a keeper who arrives: a slate with
  somebody's tally and a crowned smile, wooden swords, the hearth's shield
  in its nook. Behind them the door of who keeps the place, always shut.
  West, a rake and a broom: that is why the sand is smooth again. East,
  water. Ivy grows
  where the ring bends. On the wall's top two mouse-sized benches and a cup wait for the
  evening's match. All of it is one table, `hallsArena`.
- **Root Cellar: a gardener kept his winter food here, until the water
  came.** Rubble, with a mossy line round every wall as high as the flood
  stood. Jam jars, green boots on a peg, tools, ivy, onions on strings
  from the beams.
- **Glasshouse: someone was potting this morning.** Lapped boards with
  ragged vines, trellis behind each pane (no glass in it, so a broken pane
  looks broken), seed packets on a string, flower baskets under the ribs.
- **Hollow: small folk live in these walls.** Round teal doors and windows
  that glow the mushrooms' teal and never a lantern's gold, a pantry, a
  scarf on a peg. No bay with a lantern in it has a story.
- **Elemental's Garden: it wakes up as we come closer.** Buds alone in the
  first room, then half open, then flowers, and the last room in full
  bloom (`TestTheGardenWakesUp`). A bird box here and there.
- **Every door between two rooms** has a timber frame, the dungeon's own
  sign over it (a drop, a sprout, a mushroom, a blossom) and, while shut,
  two leaves with iron straps. An open door's blocks are air, so the
  leaves are gone with them.

## How the rooms are found

The game is not told a run's layout. `hallsRead` finds the rooms and the
look in the blocks when the world has come (`detail.RegisterRealm`), along
the rooms' middle line, from blocks that stay for the whole run. It is held
against `internal/dungeon` for every dungeon and 20 seeds, with the doors
shut and open. The grounds' ring is written in the recipe and held against
the server's own world. If `internal/dungeon`'s builder moves its posts
(`hallsPosts`), panes (`panes`) or lanterns (`lantern`), change them here
too: the tests of props and of solid matter find most such moves.

Only what the inside of a room shows is dressed. Everything else in the box
is kept as before, so no other recipe's tuft or pebble gets into a fight.
The box goes down to the world's bottom: the rock under the floor is seen by
nobody, and the recipe of stone ([What players build with](player-builds.md))
would spend quads on it.
A chipped block, or one of a type the halls are not built from, is drawn as
before at once. Walls and floors are plain past Fine's reach
(`PlainWhenCoarse`).

## Quads

The most held from where a keeper comes into any room, as the test counts
it in one even light (2026-12-23, the worst of five
runs of each). The light of the real
game breaks more joins, so the game holds more.

| Place | Low (320,000) | Medium (1,000,000) | High (2,400,000) | Ultra (6,000,000) |
|---|---|---|---|---|
| The grounds | 11,735 (3.7%) | 12,774 (1.3%) | 12,774 (0.5%) | 12,774 (0.2%) |
| Cellar | 46,154 (14.4%) | 49,897 (5.0%) | 49,897 (2.1%) | 49,897 (0.8%) |
| Glasshouse | 51,989 (16.2%) | 58,713 (5.9%) | 58,769 (2.4%) | 58,769 (1.0%) |
| Hollow | 29,634 (9.3%) | 33,758 (3.4%) | 33,799 (1.4%) | 33,799 (0.6%) |
| Garden | 36,578 (11.4%) | 44,523 (4.5%) | 44,784 (1.9%) | 44,784 (0.7%) |

The limits are 64,000 for a dungeon, 16,000 for the grounds and 8,000 for
one cell (`TestHallsHoldTheBudget`). There is one such world at a time, and
the land's detail is freed on the way in.

## Known and not done

- **The arena's wall blinks at a swing** where it shares a cell with the
  sand (the four diagonals): a carve forgets the whole cell, though no
  dressed block changed. The client would have to refresh such a cell
  instead (`detailView.changed`).
- **These worlds have no night.** They keep the light of noon at every hour
  (`otherWorldHour`).
- The props (`drawProps`) are still flat boxes, and the garden's blossom
  trees are not drawn at all.
