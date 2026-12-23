# The Hearthyard's detail

How the middle of the Keep's yard is dressed in 6 cm cubes and 3 cm pieces
(#459). The recipe is `hearthyard`, a place recipe
(`internal/detail/dress/hearthyard*.go`). [Fine detail](detail.md) has the
contract that every recipe keeps, and [The pieces](pieces.md) lists the
models. No block, plan, save or message changes: this is only how the
client draws the blocks that `data/keep/keep.json` lays.

## What is dressed

| Part | File | What it gets |
|---|---|---|
| Paving | `hearthyard_paving.go` | Slabs of 18 x 12 cubes in broken rows, worn stones, a kerb, moss in some joints, tufts, leaves and what fell from the stalls. Within 26 blocks of the plaza's middle the joints are cut one cube deep; further out they are lines on a flat stone |
| Trail | `hearthyard_emblem.go`, `hearthyard_paving.go` | 24 stones with four pictures, one for each dungeon arch. Each leads from the fountain to its arch |
| Fountain | `hearthyard_fountain.go` | Coping, a frieze of waves, four animal heads that spout, water that falls to a runnel, lilies, a boat, coins, a towel, a bucket and birds |
| Stalls | `hearthyard_stall.go` | Squared posts with a foot and a collar, a boarded counter with a scalloped cloth, rails, brackets, pennants, a lantern, a picture of the trade, and its goods |
| Quest board | `hearthyard_board.go` | Boards, posts, a lip under the roof, and papers with pictures only |
| Dungeon arches | `hearthyard_arch.go` | A frame of dressed stones, the picture on the keystone and on both doors, a lit line between the doors, stone teeth, and a few things at the feet that tell whose arch it is. One arch glows with embers |
| Props | `hearthyard_props.go` | Crates, barrels, benches, lamps with flower baskets, the cart, garden beds and braziers |

The stalls sell bread, herbs and vegetables, rope and lanterns, and honey,
in the order of the plan's stalls.

`hearthyard_pieces.go` is a table of the sizes of the pieces that the
recipe places. `TestTheHearthyardKnowsItsPieces` fails when a piece's file
and the table differ.

## Rules it keeps

- Each part is one place with its own tight box. It claims a block only
  while it is the block that the plan laid. Take a post away, or carve it,
  and it draws plain or as its new shape.
- A pile that stands before a hidden room is the yard's, not the room's
  (`great_hall` takes only the crates and barrels inside a room), so that
  it looks like every other pile and does not show where the room is.
- Nothing stands in an open doorway: not of a house, not of an arch.
- No paper has a letter, a number or a tick on it.
- Banner cloth is not dressed, and nothing hangs from it: it blows about.
- A block that touches water is not dressed.
- At level Coarse the yard draws plain (`PlainWhenCoarse`).

## Not dressed

- The plan's fifth stall stands inside the stone of the gate's west tower.
  The recipe leaves it out. It is dressed when the plan moves it.
- Bushes belong to the leaves recipe.
- Crates and barrels that players build, or that stand inside the Keep,
  are plain. Only the plan's props in the yard are dressed.
- The spouts' water stands still.

## Quads

The Hearthyard, the roads and the bridges share 12% of the quads of each
quality. The yard's test holds it to 10%. These are the most that one of
the kit's six views holds:

| Quality | Most quads | Part of the quality's limit | View |
|---|---|---|---|
| Low | 31,400 | 9.8% of 320,000 | The Hearthyard's middle |
| Medium | 84,138 | 8.4% of 1,000,000 | The Hearthyard's middle |
| High | 93,254 | 3.9% of 2,400,000 | The Hearthyard's middle |

Counted together with the roads and every other flagstone, in the land's
own light (one count at the merge, 2026-12-23, no test holds it), the
Hearthyard's middle holds 42,269 at Low (13.2%), 112,809 at Medium (11.3%)
and 149,703 at High (6.2%). **Low is over the shared 12%**: it is still to
be brought down, or given room from what is kept free.

The shell is 5.0 quads a side that can be seen, over the whole yard; the
budget is 8. Single cells go over it (the worst is 33.5): a cell that holds
only a few props has few sides.

To save quads, first lower `hearthyardDeepJoints`, then thin the tufts and
leaves. Keep the emblems: they show the way to the dungeons.

## Tests and pictures

`go test ./internal/detail/dress -run 'Hearthyard|Paving|Yard|Rim|Trail|Papers'`
runs the yard's tests. To draw the yard without the game:

    EMBERKEEP_YARD_SHOTS=/tmp/yard go test ./internal/detail/dress -run TestDrawTheHearthyard
