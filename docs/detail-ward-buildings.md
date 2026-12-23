# The ward buildings, in fine detail

The barracks, the armoury, the library and the chapel stand on the Keep's
middle ward ([The Keep](keep.md), "The ward buildings"). This page says
what fine detail ([Fine detail](detail.md)) draws on them. No block, save
or message is changed by any of it: it is all made by the client from the
Keep's plan.

The recipe is `fourhalls`, in `internal/detail/dress`:

| File | What it holds |
|---|---|
| `fourhalls.go` | The place: which blocks are its own, and the outside of a hall |
| `fourhalls_inside.go` | The rooms: walls, ceilings, floors, furniture and the chapel's glass |
| `fourhalls_pieces.go` | A table a hall of the pieces and where each stands |
| `fourhalls_test.go` | The checks below |

## What each hall shows

| Hall | Outside | Inside |
|---|---|---|
| Barracks | A moon and a snore over a bed; a giant's sock on a washing line; attic windows; a sword for a vane | Three giants' bunk beds with quilts, pillows and ladders; two suits of armour; a fire with stools; chests |
| Armoury | A hammer and an anvil; a hammer for a vane; a log pile | The forge with its sooty hood and horseshoe, an anvil, bellows, a grindstone, a board of tools, racks |
| Library | A book with a flame over it, and ivy | Shelves of books to the ceiling with ladders, a map table with the Keep standing on it, a great map, an armchair by the fire and a cat |
| Chapel | A bell with a flame for its clapper; a small bell tower | The brazier, whose sparks fly up into a painted night sky; ribbons, candles, the Elder and the Scout in stone with gifts at their feet; a star in the floor |

All four are built alike: a dark plinth, pale stones at the corners, dark
posts, long stones between them, a jetty of thick joists on stone corbels,
a row of small blocks under the eaves, and a stone coping on the gables.
The chapel's windows are pictures: eight of them, and no two beside each
other are the same.

The middle of each room is left clear, for the fights of the ward. No
piece stands there or in the doorway.

## Rules of this place

- **A hall is known block by block.** `fourhalls` works out from the plan
  what each block should be. It dresses a block only while that block is
  still there. A block a player changed is drawn plain, and so is a piece
  whose block is gone.
- **The doors stand open**, because the doorways are open in the plan. A
  leaf is drawn only while the doorway beside it is open.
- **The sealed attic is flat**: no one can see it, so it costs nearly
  nothing.
- **From the reach of Fine on, a hall is drawn as plain blocks**
  (`PlainWhenCoarse`), like the Keep's other stone. Its pieces go with it.
- `house.go` leaves the four halls out of the `house` recipe by name, so
  that no block has two places.

## What it costs

The halls have half of the share the Keep's outside and the ward buildings
hold together ([Fine detail](detail.md), "The quads, shared"). Counted by
`TestAHallIsWithinItsBudget`, in quads at Full:

| Hall | Shell | Pieces | Together (limit 26,000) |
|---|---|---|---|
| Barracks | 14,114 | 7,124 | 21,238 |
| Armoury | 13,154 | 5,783 | 18,937 |
| Library | 14,096 | 6,039 | 20,135 |
| Chapel | 13,048 | 4,800 | 17,848 |

And by `TestTheHallsFitTheirShareAtEveryQuality`, the most at any of its
seven views:

| Quality | Most | Share |
|---|---|---|
| Low | 18,978, in the barracks | 19,200 |
| Medium | 39,767, between barracks and library | 60,000 |
| High | 56,031, in the barracks | 144,000 |

Low is close to its limit: something new in a hall must be paid for by
something taken out.

## The checks

`go test ./internal/detail/dress -run 'Halls|AHall|Chapel|Sealed'` checks
that a hall is the same every time, fits its share, keeps its doorway and
middle clear, and falls back to plain where it is edited; that no piece
stands in a wall or in another; and that every piece made for the halls is
placed. To see the halls without the game, set `EMBERKEEP_HOUSE_SHOTS` to
a folder and run `TestDrawTheHalls`.
