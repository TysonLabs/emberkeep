# The Creative Build Library

Design spec for the **Creative Build Library**: every block and decoration the game
already has, plus a starter **Cozy Furniture & Doors/Windows** pack, all placeable on a
player's own Home Keep plot. Written for ages 6+, from a request by Tyson's daughter
(25 December 2026): *more creative things, like decorating, and more blocks, windows,
doors, tables, chairs*, and a **library of preset items she can place**. Tyson added:
*use anything and everything we have in the game, like the bog biome decorations*.

Epic: filed on `TysonLabs/emberkeep` as **Epic: Creative Build Library (All Biome Props + Cozy Furniture & Decor Pack)**.

Related: #459 (building in fine detail, Small Things), #311 (Build Bar & Build Library),
#400 (torches, lanterns, lit windows), #247 (Creature Workshop, open from minute 1),
#525 (give furniture and rooms useful interactions), #604 (loot & gear; trophies and
armor stands).

---

## 1. What the game has today (inventory, `main` @ `31883117`)

The Build Library (**X** in build mode) has four tabs: **Blocks**, **My Blocks**,
**Blueprints** and **Small Things** (`docs/ui.md`, "Build Library").

### 1.1 Blocks a player can pick today: 11
`build.Palette` (`internal/build/build.go`): **planks, brick, stone, dirt, grass,
sand, log, leaves**, then **torch, lantern, lit window** (#400).

Every other block type says in its own docs that *no menu offers it to a player*:
the Keep's blocks (`docs/keep.md`), the bog's (`docs/bog.md`), the meadow's
(`docs/meadow.md`), the crags' (`docs/crags.md`), the Amberwood's (`docs/amberwood.md`)
and the mountain's (`docs/mountain.md`). `build.Placeable` already accepts any known
block that is not air or liquid, so the blocks exist and draw; they are only missing
from the Library.

### 1.2 Small Things a player can pick today: 112 fittings
`data/fittings/fittings.json`, shown under the headings Lights, Doors, Garden, Signs,
Home, Friends and Gifts. 103 are free; the 9 **Gifts** are earned by quests (`earned`).

| Group | Count | What is there |
|---|---|---|
| Lights | 12 | Wall Lantern, Iron Lantern, Fairy Lights, Hanging Lamp, Chain Lamp, Paper Lantern, Paper Star, Planets and Sun, Table Lamp, Candle, Firefly Jar, Glowing Mushrooms |
| Doors | 15 | Wooden Door, Red / Yellow / Green / Teal / Blue / Purple Door, Narrow Door, Door with a Window, Mouse Door, Red / Yellow / Green / Teal / Blue Shutter |
| Garden | 25 | Flower Box, Meadow Box, Trailing Flowers, Ivy, Hanging Ivy, Climbing Roses, 8 Flower Pots (red to white), Hanging Basket, Tulips, Sunflowers, Red Mushrooms, Smiling Pumpkin, White Fence, Letter Box, Watering Can, Pinwheel, Bird House, Duck Bath |
| Signs | 14 | Welcome, Heart, Star and Paw signs, Bread, Honey, Anvil, Book, Moon and Candle signs, Owl and Whale badges, Blue Banner, Little Flags |
| Home | 22 | Red Bed, Blue Bed, Table, Chair, Stool, Bench, Armchair, Fireplace, Bookshelf, Pile of Books, Plate Shelf, Coat Pegs, Red and Blue Curtains, Stripy Rug, Big Red Rug, Door Mat, Trunk, Barrel, Apple Basket, Birthday Cake, Log Pile |
| Friends | 15 | Sleeping Cat, Puppy, Rabbit, Sleeping Hedgehog, Owl, Blue Bird, Frog, Mouse, Rag Bear, Toy Dragon, Rocking Horse, Toy Box, Letter Blocks, Toy Castle, Kite |
| Gifts (earned) | 9 | Giant's Marble, Paper Boat, Rag Mouse, The Child's Drawing, Giant Daisy, Giant Tulip, Sunflower Lamp, First Prize Ribbon, Trophy Stand |

So the game already has tables, chairs and beds. What is missing for her is
**windows you can see through a wall as a decoration**, **more blocks**, and the
**biome decorations**, plus one place that shows all of it in tabs a 6-year-old can read.

### 1.3 Blocks by place (`internal/world/block.go`)
Names below are the game's own block names.

| Place | Blocks (code name → name) |
|---|---|
| **Home & building** (in the Library today) | Planks, Brick, Stone, Dirt, Grass, Sand, Log, Leaves, Torch, Lantern, Lit Window |
| **Home Keep & the Keep** | Keep Stone, Pale Keep Stone, Dark Keep Stone, Mossy Keep Stone, Cracked Keep Stone, Slate, Roof Tile, Ivy, Iron, Banner, Blue Banner, Crag Rock, Dark Crag Rock, Flagstone, Plaster, Timber, Crate, Barrel, Chest, Iron Bars (and Iron Bars Z), Bookshelf, Stained Glass (glows), Embers (glows) |
| **Mossy Meadowlands** | Clover, Meadow Grass, Golden Wildflower, Pink Wildflower, Blue Wildflower, Reeds, Aqua Glass, Lavender Glass, Pale Gold Glass (the three glasses glow softly) |
| **Goblin Crags** | Crag Earth, Terracotta Rock, Pale Terracotta Rock, Dark Terracotta Rock, Slate Scree, Quarry Slate, Dark Quarry Slate, Crystal Vein (glows), Cyan Crystal (glows), Crystal Shards (glows), Scrap Metal, Scrap Plate, Tent Hide, Dark Tent Hide, Campfire Embers (glows), Dry Scrub, Sharpened Stake |
| **The Bubbling Bog** | Peat, Mossy Peat, Swamp-Slate, Bog Pool (glows, wade-through), Cypress, Cypress Leaves, Hanging Vine, Weathered Planks, Bog Lantern (glows), Teal Glowcap (glows), Lime Glowcap (glows), Glowcap Stem, Small Glowcaps (glows), Lily Pad |
| **Whispering Amberwood** | Leaf Litter, Amberwood Moss, Amberwood Earth, Amberwood Trunk, Golden Leaves, Honey Leaves, Russet Leaves, Mossy Shrine Stone, Carved Shrine Stone (glows), Old Bridge Stone, Lantern Mushroom Cap, Lantern Mushroom Gills (glows), Small Lantern Mushrooms (glows), Fallen Leaves, Bronze Fern |
| **Dragon's Mountain Keep** | Basalt, Pale Basalt, Ash, Slate Brick, Worn Slate Brick, Courtyard Paving, Carved Scales, Carved Horn, Dragon's Eye (glows), Ember Vent (glows), Ember Crack (glows), Fire Bowl (glows), Summit Door, Ash Tuft |
| **Not offered** | Water and flowing water (liquid); Lever, Pulled Lever, Gold Key, Gold Lock (the Keep's secrets, moved only by the server); Ember Ore (cavern rock, may be added later) |

### 1.4 Preset builds of the Keep: 20 blueprints
`data/keep/pieces/*.bp`: anvil forge, **armour stand**, banner stand, banquet table,
barrel stack, bell, bookshelf wall, bunk bed, cauldron, chandelier, chest pile, crate
stack, fireplace, giant throne, keeper bust, map table, tall brazier, torch post,
weapon rack, writing desk. These are ready-made decorations built of blocks.

### 1.5 Quest props: 60 models
`models/props/*.vox` (quest props, `docs/quests/props.md`), for example the bookcase,
wardrobe, giant barrel, toy box, telescope and candlesticks. They belong to quest
scenes. They are **not** in v1 of the Library; a later pass can pick the ones that make
good decorations.

---

## 2. Locked decisions

1. **Open from minute 1 (zero friction).** Like the Creature Workshop (#247) and like
   building today ("What it costs: nothing", `docs/fine-building.md`), every block,
   biome decoration and cozy furniture item in the Library is free to place on the
   player's **own plot** from the first minute. Nothing is earned, paid for or used up.
2. **Adventure bragging rights stay special.** Boss trophies, the Trophy Stand and
   armour stands are **not** free. The 9 earned **Gifts** keep their `earned` rule.
   The Keep's armour stand blueprint stays out of the free Library.
3. **Only on your own land.** Placing keeps today's rule: "Only on your own land, and
   not over the road". Zones stay no-build.
4. **Extend the Build Library, do not add a second one.** The Creative Build Library is
   the existing Build Library (X) with new tabs. **My Blocks** and **Blueprints** stay.
5. **Existing items keep their IDs.** Fitting IDs are "for good, because it is in
   saves: only add entries". New furniture gets new IDs. No existing fitting is renamed
   or renumbered.
6. **Keep today's mouse buttons.** Right click places, and left click on a placed small
   thing takes it away ("Nothing behind it breaks"). Ctrl+Z undoes. This spec does not
   swap them.
7. **Rotate.** A small thing in hand turns 90° with **G** today. **R** also turns it 90°
   while a small thing is in hand (R still changes the brush size while a block is in
   hand). The bar's hint shows `[R] turn`.
8. **Ghost colours.** A valid ghost is a soft cream/gold see-through preview. The
   blocked ghost keeps today's orange with its one short line ("Try a wall", "Something
   is there", ...). Orange and red are never used for a valid placement.
9. **Shaped plants are decorations, not walls.** Flowers, grass, reeds, vines, ferns,
   leaf piles, lily pads, scrub, stakes, crystal shards, small mushrooms and ash tufts
   are placed as **floor or wall decorations** (fittings that use the block's look), so a
   child never trips on an invisible full block. Solid biome blocks (stone, wood, leaves,
   glass, crystal, planks) are normal blocks.
10. **Bog Pool** is offered as a block. It glows and keepers wade through it, as in the bog.
11. **Doors open.** A placed door swings open and shut when a keeper uses it (Interact).
    It still stops nobody, as today, so a shut door never traps a small child.
12. **Glowing things glow cream, gold, teal, lime or sky blue.** No new decoration
    gives orange or red light (`#FF8A24`, `#FF5A1F` are danger colours).

---

## 3. Tabbed Build Library UI

Emberkeep brand look: dark slate panel (`#14161C` / `#161820`), 1px muted-gold hairline
border, 10–12px rounded corners, clean sans-serif, big readable icons and names.

Tabs, left to right, each with a picture and a short name:

| Tab | Holds |
|---|---|
| **Favorites** | Items the player starred, then the most recently placed items. Empty state: "Star things you like and they show up here." |
| **Furniture** | Tables, chairs, beds, shelves, rugs, fireplaces, lights that stand on the floor, toys and friends (today's Home, Friends and floor Lights), plus the new cozy furniture |
| **Doors & Windows** | Today's doors and shutters, the lit window and stained glass blocks, the meadow's coloured glass, and the new doors and windows |
| **Building Blocks** | Today's 11 blocks, plus the general building blocks of the Keep: plaster, timber, slate, roof tile, flagstone, crate, barrel, chest, bookshelf, iron, iron bars, banners |
| **Meadow** | Mossy Meadowlands blocks and plants, meadow flowers and garden things |
| **Crags** | Goblin Crags rock, slate, crystal, scrap, hides, campfire embers, stakes |
| **Bog** | Peat, swamp-slate, cypress, vines, glowcaps, lily pads, bog lantern, bog pool, glowing mushrooms |
| **Amberwood** | Amberwood earth, trunks and leaves, shrine stones, bridge stone, lantern mushrooms, ferns, fallen leaves |
| **Keep** | Keep stone in its shades, mossy and cracked stone, ivy, carved mountain stone, dragon carvings, fire bowls, ember vents, and the free Keep blueprints (banquet table, bunk bed, fireplace, chandelier, and so on) |
| My Blocks | Unchanged |
| Blueprints | Unchanged |

- An item may appear in more than one tab (for example the Bookshelf block in Building
  Blocks and Furniture). It is the same item.
- Today's Small Things headings (Lights, Doors, Garden, Signs, Home, Friends, Gifts) stay
  as small headings inside the new tabs, so nothing a child knows moves far.
- Pictures are 88 px a side as today, 6 to a row, with the name under each. Tabs scroll
  with the wheel.
- A small **star** in the corner of a picture adds it to Favorites.
- Search stays as it is today (`Catalogue.Search`).

---

## 4. Kid-friendly placement controls

1. Pick an item: click its picture, or drag it onto the bar.
2. A **snap-to-grid ghost** shows where it will go, in soft cream/gold. Blocked places
   show the orange ghost and one short line, as today.
3. **R** (or **G**) turns it 90°.
4. **Right click** places it with a small pop.
5. **Left click** on a placed small thing takes it away. **Ctrl+Z** undoes.
6. The **Favorites / Recent strip** sits along the bottom of the Library, above the bar,
   so a child can grab the last thing again without searching.
7. **Doors:** in play (not build mode), Interact on a placed door swings it open or shut.
8. **Lanterns and candles** glow as they do today.

---

## 5. Starter Cozy Furniture & Doors/Windows pack (12 props, by Design)

Preview models are built at 16 voxels to a block, Z up in the `.vox` file, front facing
−Y, like `models/props`. They are **for review only** and are delivered on
`design/ui-pass-1` after Tyson and his daughter approve them. Engineering then turns
each into a Small Thing (`data/pieces` + a new `fittings.json` entry).

| # | File | Name in the Library | Tab | Mount | Notes |
|---|---|---|---|---|---|
| 1 | `cottage_door.vox` | Cottage Door | Doors & Windows | doorway | Warm oak door, iron handle and hinges, small 4-pane window. Opens and shuts |
| 2 | `arched_keep_door.vox` | Arched Keep Door | Doors & Windows | doorway | Rounded stone frame, plank door with iron bands and a ring handle. Opens and shuts |
| 3 | `shuttered_window.vox` | Shuttered Window | Doors & Windows | wall | Timber window, 4 warm panes, teal shutters with a little heart cut out |
| 4 | `flowerbox_window.vox` | Flower Box Window | Doors & Windows | wall | Cream-framed window with a wooden box of pink, gold, white and purple meadow flowers |
| 5 | `stained_glass_window.vox` | Stained Glass Window | Doors & Windows | wall | Arched stone window, jewel-toned glass (teal, gold, rose, blue, green) with a gold star. Soft glow |
| 6 | `round_table.vox` | Round Table | Furniture | floor | Round wooden top on a turned pedestal |
| 7 | `feast_table.vox` | Feast Table | Furniture | floor | Long wooden dining table with a cream runner |
| 8 | `cozy_chair.vox` | Cozy Chair | Furniture | floor | Wooden dining chair with a red cushion, matches the tables |
| 9 | `quilt_bed.vox` | Quilt Bed | Furniture | floor | Wooden bed, patchwork quilt, cream pillow |
| 10 | `bookshelf.vox` | Tall Bookshelf | Furniture | floor | Wooden shelf packed with colourful books |
| 11 | `woven_rug.vox` | Woven Rug | Furniture | floor | Oval rug with warm rings and a gold edge |
| 12 | `potted_flowers.vox` | Potted Flowers | Furniture | floor | Terracotta pot with bright meadow flowers |

Mounts are proposals; Design confirms them on the review.

---

## 6. Saving and joining

- Blocks are stored by their block ID, and fittings by their fitting ID. Both are
  already saved, so offering existing blocks and adding new fittings **should not** need
  a new save form or protocol. Engineering checks this (stop condition below).
- Favorites are a personal UI choice. Keep them on the player's own machine if possible,
  not in the world save.
- A door's open or shut state: if it is saved, that is new state. Engineering checks it.

## 7. Out of scope for v1
- Quest props (`models/props`) and creature models as decorations.
- Sitting, sleeping or cooking interactions (#525).
- Whole landmark buildings (stone circles, shrines, conservatory domes) as single stamps.
