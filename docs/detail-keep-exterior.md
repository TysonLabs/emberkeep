# Fine detail: the Keep's outside

How the walls, towers, gates, guardians, Spire and Great Hall of the Keep
are dressed (#459). [Fine detail](detail.md) has the rules every place
follows, and [the pieces](pieces.md#the-keeps-outside) lists the models.

The code is `internal/detail/dress/keep_exterior*.go`, one place named
`keep_exterior`. The plain stone between the trim stays with the block type's
own recipe, `stone.go`, and the roofs with `rooftile.go`.

## What a keeper sees

- **The two guardians** at the Causeway: a hood with a gold hem, closed eyes
  in a smile, a robe in folds with a row of flames at its foot, seven glowing
  runes on each sword, and a house in a flame on each cloak. The west one
  wears a red and white scarf, and the east one has a beard. The first giant in
  the Hearthyard has the same smile with fewer lines, since it is half as tall.
- **The gates**: a flat arch of leaning stones, an iron grille with teeth,
  leaves of oak standing open, and shoulders in the great gates. The three
  great gates have a keystone with a flame. The great gate's east leaf has a
  small door of the keepers' own.
- **The walls**: a pale step at the foot, a belt under the windows, little
  stones under the top, a cap on every merlon, arrow loops in some, and a worn
  way down the middle of the wall-walk. The two outer rings fly pennons.
- **The towers**: a belt at every floor, frames round the windows, flower
  boxes under some of the lowest, copper on the tip of each roof, a vane, and
  a badge over the yard ("meet me at the Bell Tower"). The great towers have a
  row of diamonds.
- **The Spire**: a line of embers climbs between its windows, with belts of
  pictures: a flame, a hand, a loaf, a hammer, a star and a tree.
- **The Great Hall**: a row of blind arches under the eaves, a hood over each
  window, copper on the ridge, and small windows in the roof.
- **What the keepers left**: a broom, a stool with a mug and a bun, a
  spyglass, geraniums, a basket of cake on a hoist, a ladder and a paint tin,
  a mop, and a kite that got away.
- **Nine Two Hands**, a keeper's hand in a giant's. They do nothing. By the
  great gate is a height chart, with one mark far up for the giants' child.

## How it knows what a block is for

`keepExtMake` works the plan's shapes out once, when the client makes its
`Set`: for every column, a short list of what stands in it and from which
height to which. The shapes are **copies** of `internal/keep`'s
(`shape.go`, `look.go`, `ground.go`), which that package does not export. A
change of a shape there must be made in `keep_exterior_plan.go` too.
`TestTheKeepsOutsideKnowsItsBlocks` and the test of the pieces find a copy
that no longer fits.

A block is claimed only where the list and the block's own type agree. So an
edited block is its new type's, a chipped or carved one is today's drawing,
and what hung on either is gone.

Each part of the world is two places over the same list:

- **Far** (`keepExtFar`): bands, copings, keystones, copper caps, the
  Spire's embers, the Hall's arches, the figures and the hands. They are drawn
  as far as detail goes, 192 blocks at High.
- **Near**: all the rest. It is the plain block at 12 cm.

The stone between them is plain at 12 cm too. So the far curtain wall costs
only its lines, and those lines are what makes it look built.

## Not claimed, on purpose

The decks of the bridges and their parapets, the lit windows, stained glass,
banners, embers and lanterns, and the first giant's pedestal. **Cracked stone
is never claimed**, and no piece stands within four blocks of a hidden room's
door: the look must not give a secret away.
The ivy over a hidden room's way in is this place's like the ivy beside it,
and not the room's, for the same reason.

Where the outside meets the insides and the ward buildings: the slate over a
tower's top room is that room's ceiling, so the eaves end at the wall; and the
blocks of the library and the chapel that stand in the middle ward's wall are
the halls' (`maskHalls`).

## The quads it takes

Its share is 12 hundredths of `MaxQuads` with the ward buildings. The outside
keeps to 10, and `TestTheKeepsOutsideFitsItsShareOfTheQuads` holds it. What it
adds at the six fixed views (2026-12-23, one even light):

| View | Low (320,000) | Medium (1,000,000) | High (2,400,000) |
|---|---|---|---|
| The baker's street | 7,357 (2.3%) | 33,250 (3.3%) | 119,597 (5.0%) |
| The weaver's door | 5,390 (1.7%) | 41,744 (4.2%) | 108,641 (4.5%) |
| The Hearthyard's middle | 4,129 (1.3%) | 28,836 (2.9%) | 116,879 (4.9%) |
| The smith's row | 12,637 (3.9%) | 36,793 (3.7%) | 90,168 (3.8%) |
| Before the great gate | 28,682 (9.0%) | 65,679 (6.6%) | 57,996 (2.4%) |
| The north ward | 4,392 (1.4%) | 48,789 (4.9%) | 137,946 (5.7%) |

What was learnt about cost:

- A groove round a tower costs more than the band over it, since the tower
  turns at every block or two. On towers the shadow is a dark line, not a cut.
- One worn stone in a row breaks the row in three. Only walls have worn ones.
- If it must be cheaper, cut in this order: ivy sprays, dormers, corbels,
  arrow loops, window reveals. Never cut the bands, the faces, the gate leaves
  or the hands.

## To look at it

`EMBERKEEP_KEEP_SHOTS=/tmp/keep go test ./internal/detail/dress -run TestDrawTheKeepsOutside`
draws parts of it to pictures with no window. `EMBERKEEP_KEEP_ONLY=face,gate`
draws only those. The light and the grain are the game's alone, so look there
before you call it right.
