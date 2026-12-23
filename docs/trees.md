# Trees and the forest floor

How the trees of #459 are drawn: bark, roots, leaves, the mice who live in
some of them, the Keep's five named trees, and what lies on the floor of a
wood. [Fine detail](detail.md) is the contract it keeps. No block, tree or
save changes: a felled, chipped or carved tree is drawn as before, at once.

| File | Holds |
|---|---|
| `internal/detail/dress/trees.go` | The recipe `trees` for every log and block of leaves: bark, leaves, the kinds of tree |
| `internal/detail/dress/trees_pieces.go` | The pieces of a wild tree, and how often each is placed |
| `internal/detail/dress/trees_named.go` | The place `trees_named`: the oak, the orchard and the lime of the Hearthyard |
| `cmd/emberkeep/props_forest.go` | The floor of the woods, as ground cover |
| `data/pieces/trees_*.json` | 44 pieces ([The pieces](pieces.md)) |

## The three kinds

`TreesKind` picks oak, lime or beech from a smooth field over the land with
a point every 44 blocks, so a wood is of one kind and a trunk always is. The
kinds differ in their browns and greens. The mean colour of each, by area, is
within 20 of 255 of the block's own tile, so a tree does not change colour
where detail ends. A season can swap the four leaf colours of a kind later.

## Bark and leaves

- **A log** lies up, east or south, by the logs beside it. Its long edges are
  taken off, it has two furrows a side that start and stop, strips of two
  browns, moss on the north side, and rings on an end that can be seen. So
  a player's beam reads as laid timber.
- **Leaves** are cut into plates of a few tones with a leafy grain from the
  shader. Every second edge of a crown and every corner is bitten off.
- **Past Fine's reach both are the plain block** (`PlainWhenCoarse`). A
  first try at 12 cm took 323,000 to 540,000 quads at High for that ring
  alone, to show three near greens.

## A wild tree

A trunk that stands free on grass or dirt has a flare and a root on each
side, or a root that hangs over the edge where the land falls away.
Toadstools stand by some roots; brackets and ivy grow on some trunks;
boughs reach into the leaves; sprigs break the crown's outline. **One tree
in nine is a mouse's home**: a teal door with a lit window, a step and a red
letterbox at its foot, and more lit windows up the same side.

A log with anything built beside it grows none of this, so a door post in a
wall stays clean and a doorway stays clear. A free post on grass does grow
roots: it cannot be told from a tree within one block.

## The named trees

The plan's five trees each have one kind and their own things. The loose
blocks of their roots are joined into great roots (`trees_root_bridge`).

- **The old oak**: the mice's town hall, a tall door in the south of its
  foot; their windows up the trunk; a heart cut in the bark; a swing on
  long ropes; six lanterns under the crown, 7 blocks or more over the
  ground. The lanterns light nothing: only a block gives light.
- **The orchard**: apples among the leaves, and at the first tree a ladder
  and a basket.
- **The west lime**: ivy up its trunk.

Some of these are far from the block that places them. The Keep is no
player's land, so nothing is built there, and
`TestWhatHangsFromANamedTreeHangsFree` holds that each hangs in free air. If
the plan's trees change, that test says what to move.

## The floor of a wood

A recipe reads one block round its own, so it cannot know what is overhead.
The floor is therefore ground cover: `forestAt` looks for leaves within 20
blocks over free grass and lays litter, ferns and bluebells in drifts,
twigs, toadstools, acorns under oaks, glowcaps under beeches, saplings, a
stump or a fallen log. Nothing lies where a tuft or flower of `props.go`
stands, on paving, in the mist, or once the wood is felled. Nothing
collides with it. It is drawn 32 to 64 blocks round the eye with Detail at
Medium or finer, one patch made a frame, and its faces are not in `MaxQuads`:
at most 12,000 a patch (a test holds it), nine patches.

## What it costs

`TestTheTreesFitTheirShareOfTheQuads` counts the quads a client holds for
the trees alone, under one even light. Of `MaxQuads`:

| View | Low | Medium | High |
|---|---|---|---|
| The foot of the old oak | 9% | 4% | 2% |
| Player 1's hearth | 7% | 8% | 11% |
| The Heartwood | 28% | 20% | 18% |
| The thickest wood found (881, 1405) | 33% | 27% | 19% |

The trees' part of the 26 hundredths of ground, water and trees is **16**,
and they keep it in the Keep and at a hearth. Deep in a wood they do not:
the test lets them hold 36 there, because no house, hall or street is near
to use its own 56. The real light breaks more joins, so the game holds
somewhat more.

Ultra has no shares, and logs and leaves are in detail to 192 blocks there.
The same count, 2026-12-23, of 6,000,000: 1% at the old oak, 24% at player
1's hearth, 19% in the Heartwood, 23% in the thickest wood.

If it must cost less, cut in this order: the dark leaf plates, tufts and
hanging sprigs, sprays, ivy and brackets. Never the doors, the roots or the
bitten edges.
