# Roads, lanes and bridges

The `roads` recipe dresses the ways of the world (#459): the Rim Road, the
lanes, the Causeway, the climb and the sky bridges. It changes no block.
[Fine detail](detail.md) has the contract of a recipe, and
[the Keep](keep.md) the blocks themselves.

This page is about the Old layout, of worlds from before #549 Phase 2. In a new
world, of the Home layout, the roads and
the trails to the zones are plain earth and planks with lanterns, and the
recipe dresses none of them
([The Home layout](world_hex_map.md#the-home-layout-in-the-code)).
A road keeps its lanterns where it crosses a plot's hexagon. Like the road,
they are no part of the plot: its keeper cannot take them away.

**The idea: the road knows where you are going.** A keeper aged six, who
cannot read, can find the Keep and find a friend, by the road alone.

- **Ring stones say "warmer".** 24 stones stand round the Rim Road, one each
  42 m. Each has twelve sockets. Beside the Causeway all twelve embers are
  lit, and at the far north one is. An arrow points the shorter way round.
- **Every lane has a sign.** Fox, owl, acorn, snail, fish, bee, moon, frog,
  pine, star, hare, mushroom, antlers, key, bell, leaf, boat, sun: lane 1 to
  lane 18. It is on the lane's signpost, on the two stones where the lane
  leaves the keeper's land, on the Causeway's parapet, and cut in the stone
  of the climb. The numbers are the order the plots are placed in.
- **The Ember Rose**, a flame 3 m across, is laid in the paving where the
  south lane, the Rim Road and the Causeway meet. It points at the Keep.

## What is where

| Way | What a player finds |
|---|---|
| Rim Road | Setts in courses across the walk, paler in two worn tracks, a kerb, a pale edge on every step. By the Rose a chalk hopscotch, 1 to 8. At bearing 18 a mender's corner: lifted setts, a barrow, spare setts, a mallet. Four rests over the Chasm, with a trough and flowers, and a bench where the road is level for its length. A cat asleep on the fourth ring stone |
| Decks over water | Boards across the walk, toe boards, piles, rope and lamps. On the long deck in the north somebody was fishing: a bench, a bucket, a rod |
| Lanes, in the Heart | Earth with two cart ruts, a log for each step of the hill. A signpost with three arms and a lamp at the mouth (to the Keep, to the plot, the other way round), a bench on the crest where the Keep appears (where the lane is level for its length), two sign stones and a doorstep at the edge of the plot |
| Lanes, on a keeper's land | Ruts and log steps only. **No piece stands there**: a keeper never finds a thing on their land that they cannot pick up |
| The Causeway | Giants' slabs, worn in the middle, an ember in every second step; two stone lamps at its foot; the eighteen signs, nine a side, in the order of the lanes round the ring |
| The climb | Slabs, a mossy gutter under the cliff, a coping. At each turn a bench, a trough, a barrel, and a plate with a light for each turn that is left (2, then 1) |
| Sky bridges | Small clean slabs, a coping, and ribbons tied by everybody who dared to cross |

A bearing is in degrees from due south, towards the east.

## How it is made

- Files: `internal/detail/dress/roads.go` (materials, places, what stands
  where), `roads_rim.go`, `roads_lane.go`, `roads_giants.go`, `roads_flag.go`.
- **Where a road runs is worked out from geometry** (`hexgrid`,
  `worldgen.RimRoad`), without the seed: `detail.Site` has none. **Whether a
  block is road is read from the block.** A lane to a plot nobody has yet
  has no earth, so it is not drawn and has no signpost.
  `TestTheRoadsAreWhereTheLandLaysThem` holds the copied sums to `worldgen`
  and `keep`: change `roadHalfWidth`, `roadSway`, a ledge or a bridge there
  and it fails here.
- **An edit:** another block in a road falls to its own type's drawing at
  once. The floor of a hole in a lane is plain earth. The recipe cannot tell
  dirt a player lays level with a lane, inside the lane, from the lane.
- **The row of grass** the land leaves between the Rim Road and the Causeway
  is drawn as a giants' step.
- **Flagstone anywhere else** is `roads_flag`: flags three blocks by two.
- Roads are plain from Fine's reach on, as stone is.
- **A slanting lane is simpler**: its ruts are painted, not cut, and its
  logs have no bark. A slanting edge is a stair of small cubes, and cut ruts
  cost eleven quads a side at 45 degrees, not five.
- Pieces may be walked through. The only ones over a way are signpost arms,
  above a keeper's head.
- The pieces are the `road_*` ones of [the pieces](pieces.md). `road_roundel`
  is not used: it is wider than a block, and the Causeway's steps cut it.

## What it costs

`TestTheQuadsOfTheRoadsFitTheirShare` counts what a client holds of the
roads and flagstones from twelve views, in the land's own light, at every
quality. The roads take half of the 12 hundredths of `MaxQuads` that the
Hearthyard, roads and bridges share.

| Quality | Most held at a view | Of `MaxQuads` | Where |
|---|---|---|---|
| Low | 18,163 | 5.7% | Half way up the climb |
| Medium | 49,808 | 5.0% | Half way up the climb |
| High | 82,686 | 3.4% | Half way up the climb |
| Ultra | 264,995 | 4.4% | The Hearthyard's middle |

A side of road is 3 to 7.5 quads in even light, under the ceiling of 8. In
the land's light it is 3 to 9: sun and shade break the joins, most of all on
a steep slanting lane under trees. Frame time was not measured.
