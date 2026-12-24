# The caverns in fine detail (#459)

What the client draws over the blocks of the great hall under the Keep
([The Keep](keep.md), "The caverns"), of its tunnels and wells, and of the
caverns under the players' land. [Fine detail](detail.md) is the contract.
No block, height, light or save changes, and `-detail off` is the game of
before.

**The idea.** This is the warm room under the world, and somebody looks
after it. At every place where a keeper would stop, a small hand was there
first.

## What stands there

| Where | What is drawn |
|---|---|
| Rock | Beds of four tones, five blocks high and then again, with a shadow line under two of them, cracks between great stones, and the small cubes taken off every edge where two sides show. The hall's rock is warm; the rock under the land is cool |
| The hall's floor | The land's own stone, in the hall's warm tones, with patches of lighter rock; pebbles, and lampcaps in the corners |
| Ember in a wall | Upright ribs, a lit one beside a shaded one, that stand proud of the rock. Each ends at its own height |
| Ember on the ground | Eight-sided crystal with a lit and a shaded side and a point. One place in twelve grows **dawn crystal**, in rose: a find |
| Stalactites and stalagmites | Cream tips, drips under them, worn cups on top. Blunt, never needles |
| The Ember Root | Strands of bark that wind up into the dark, with sap that glows behind them, six toes on its island, and the **rope of the wishes** round it with ribbons, and three cups at its foot. People came here to hope |
| The tunnels | A timbered gallery 12 blocks high: posts, a beam, and a jar of ember on every second post; over it wild rock. A way worn by feet. Dressed inside 258 blocks of the Keep's middle; past that is the Chasm's side |
| The nook (east tunnel) | A kettle on its stones, a stool, a mug, a satchel, a ladder. In the west tunnel, the ring of another day's fire |
| The causeway | A coping stone on the parapet, stones set round each lantern, and an oil can somebody left |
| The wells | Worn steps, and a rope rail on the open side |

**The snails.** Snails with a lamp for a shell are painted at a child's
height, block 162, on the hall's walls and the tunnels'. **Each crawls
towards the nearest way out**, and nothing in the game says so. A snail
never lies (`TestTheCavernsPaintAndTheirWays` asks each one), so there is
none in the caverns under the land, where the recipe cannot know the way
out. Hands, families and boats are painted too, near the ways in and the
falls.

## How it is made

`internal/detail/dress/caverns.go` registers the places and what each
claims; `caverns_rock.go`, `caverns_ember.go` and `caverns_life.go` draw.

| Recipe | Claims | At 12 cm |
|---|---|---|
| `caverns_hall` | `CragRock` in the hall up to 64 blocks over its floor, and the ends of the stalactites over that; the parapet | Plain |
| `caverns_floor` | `Stone` that is the floor of the hall or a tunnel | Drawn: the floor would turn from warm to grey 96 blocks away |
| `caverns_root` | `CragRockDark` and `EmberOre` within 17 of the Root's middle | Drawn: it still winds |
| `caverns_tunnel`, `caverns_well` | Their own rock; a well's steps | Plain |
| `caverns_deep` | `Stone` under block 156, farther than 330 from the Keep's middle | Plain |
| `ember_ore` | The block type `EmberOre`, everywhere else: the Chasm's seams, the land's caverns, what players build | Drawn: ribs of light across the hall |

- Blocks that touch water are never dressed (the contract), so the rim of
  the lake, the pools' beds and the falls' cores are as before.
- The hall's high rock is plain: from the floor it is more than 64 blocks
  away, and its tile has the same colour.
- A wall of `Stone` that a player builds under block 156 is drawn as
  natural rock: nothing in the block tells the two apart.
- An ember block a player stands alone gets a crystal's point over it. A
  body passes through the point.

## What it costs

Counted by `TestTheCavernsHoldTheirShareOfTheQuads`, under one even light;
the client's own lamp light breaks some joins, so it holds more.

| From | Low (320,000) | Medium (1,000,000) | High (2,400,000) |
|---|---|---|---|
| The causeway | 84,088 (26%) | 433,471 (43%) | 796,119 (33%) |
| Before the Root | 107,562 (33%) | 378,410 (37%) | 704,854 (29%) |
| The east shore | 153,085 (47%) | 399,996 (39%) | 720,122 (30%) |
| The tunnel's outer end | 17,399 (5%) | 73,115 (7%) | 277,587 (11%) |
| The nook | 37,342 (11%) | 150,956 (15%) | 423,730 (17%) |
| The well's foot | 146,279 (45%) | 396,366 (39%) | 691,467 (28%) |
| A player's cavern | 60,657 (18%) | 188,564 (18%) | 431,372 (17%) |
| Over that cavern | 18,847 (5%) | 93,568 (9%) | 246,859 (10%) |
| The Hearthyard's middle | 16,305 (5%) | 115,345 (11%) | 313,089 (13%) |
| The baker's street | 6,277 (1%) | 80,579 (8%) | 275,077 (11%) |
| The north ward | 2,532 (0%) | 78,520 (7%) | 270,713 (11%) |

- **In the caverns** the limit is 60 hundredths of `MaxQuads`: hardly
  anything else is near.
- **Over them** it is 14. Nobody can see the hall from the Hearthyard, but
  the client makes every cell within reach, seen or not. The caverns would
  cost nothing there if it left out the cells that rock hides
  (`keepRock.hides`, `underRock` already do so for far chunks). That is
  the client's to change.
- `caverns_deep` has a box as wide as the world. Meshing 64 chunks of a
  player's land took the same time with it and without it (3.2 to 3.9 ms a
  chunk either way, M3 Max, one goroutine, three runs).
