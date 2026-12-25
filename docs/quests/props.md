# Props and icons of quests 7 to 25

<!-- Written by "go run ./cmd/questart". Change cmd/questart, not this file. -->

The things that the scripts of [quests 7 to 25](scripts/00-read-me-first.md) need: 275 pieces of 3 cm voxels in
`data/pieces`, 61 models that are too large or too round for a piece in `models/props`, and 136 icons in `cmd/emberkeep/art/quest`. They are
drawn by code. A quest's things are in the game as the quest is: `data/questprops` says where each is used.

- A prop's `model` in a quest file ([Quests](../quests.md)) can be a name from this table. Every one starts with `quest_`.
- **Size** and **anchor** are in voxels, 16 to a block unless the table says other. A front faces south. Every piece is passable.
- A thing that changes is two or more props: take one away and put the other at its place. The anchor is the middle of the
  thing's foot (of its back's foot, for a thing on a wall), so it moves a little when a leg is out or a door is open.
- **Faces** are what a piece costs at level Full, and **half** at level Fine, as in [The pieces](../pieces.md).
- A model's size and anchor for the program are in `models/props/props.json`. In the .vox file Z is up and the front looks along -Y.
  A glowing colour has the material `_emit`, as a creature's has.
- Light here is cream, gold or sky blue. Orange and red light is danger, so no prop has any.

```sh
go run ./cmd/questart                       # writes the props, the icons and this file
go run ./cmd/questart -sheet DIR            # draws them all on sheets; opens no window
go run ./cmd/questart -sheet DIR -only boot # only what has "boot" in its name
go test ./cmd/questart                      # the files are what it draws, and every icon a script names is there
```

The giants, Pip, the ghost, the burglar, the stone guardians and the dragon are bodies that move, and are not here. Nor are
the weapons.

## 7. Slightly Overdue

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_book_weeding` | *Weeding for Beginners*, which sits on the Librarian's cold brazier | 13 x 22 x 19 | 6, 0, 9 | 125 | 31 |
| `quest_book_ship` | The ship book, shut: carried, and on its shelf | 15 x 24 x 20 | 7, 0, 10 | 128 | 31 |
| `quest_book_ship_fly_up` | The ship book, wings up; goes furthest | 49 x 26 x 18 | 24, 13, 9 | 370 | 208 |
| `quest_book_ship_fly_down` | The ship book, wings down | 49 x 17 x 18 | 24, 8, 9 | 358 | 222 |
| `quest_shelf_ship` | The place on the shelf for the ship book | 25 x 47 x 17 | 12, 0, 0 | 133 | 51 |
| `quest_book_pie` | The pie book, shut: carried, and on its shelf | 15 x 24 x 20 | 7, 0, 10 | 127 | 31 |
| `quest_book_pie_fly_up` | The pie book, wings up; slow and heavy | 49 x 26 x 18 | 24, 13, 9 | 369 | 210 |
| `quest_book_pie_fly_down` | The pie book, wings down | 49 x 17 x 18 | 24, 8, 9 | 357 | 222 |
| `quest_shelf_pie` | The place on the shelf for the pie book | 25 x 47 x 17 | 12, 0, 0 | 132 | 51 |
| `quest_book_moon` | The moon book, shut: carried, and on its shelf | 15 x 24 x 20 | 7, 0, 10 | 115 | 31 |
| `quest_book_moon_fly_up` | The moon book, wings up; comes down when you look away | 49 x 26 x 18 | 24, 13, 9 | 357 | 212 |
| `quest_book_moon_fly_down` | The moon book, wings down | 49 x 17 x 18 | 24, 8, 9 | 345 | 219 |
| `quest_shelf_moon` | The place on the shelf for the moon book | 25 x 47 x 17 | 12, 0, 0 | 120 | 51 |
| `quest_book_frog` | The frog book, shut: carried, and on its shelf | 15 x 24 x 20 | 7, 0, 10 | 121 | 31 |
| `quest_book_frog_fly_up` | The frog book, wings up; hops | 49 x 26 x 18 | 24, 13, 9 | 363 | 209 |
| `quest_book_frog_fly_down` | The frog book, wings down | 49 x 17 x 18 | 24, 8, 9 | 351 | 227 |
| `quest_shelf_frog` | The place on the shelf for the frog book | 25 x 47 x 17 | 12, 0, 0 | 126 | 51 |
| `quest_book_crown` | The crown book, shut: carried, and on its shelf | 15 x 24 x 20 | 7, 0, 10 | 103 | 31 |
| `quest_book_crown_fly_up` | The crown book, wings up; waits to be asked | 49 x 26 x 18 | 24, 13, 9 | 345 | 205 |
| `quest_book_crown_fly_down` | The crown book, wings down | 49 x 17 x 18 | 24, 8, 9 | 333 | 209 |
| `quest_shelf_crown` | The place on the shelf for the crown book | 25 x 47 x 17 | 12, 0, 0 | 108 | 51 |
| `quest_book_cat` | The cat book, as big as a door, on end | 26 x 52 x 34 | 13, 0, 17 | 124 | 103 |
| `quest_book_cat_asleep_in` | The cat book asleep on its side, breathed out | 52 x 26 x 37 | 26, 0, 18 | 146 | 97 |
| `quest_book_cat_asleep_out` | The cat book asleep on its side, its cover lifted by a snore | 52 x 29 x 37 | 26, 0, 18 | model | - |
| `quest_shelf_cat` | The place for the cat book | 36 x 86 x 25 | 18, 0, 0 | model | - |
| `quest_book_eggs` | The book that glows: a very large egg in a very small scarf, one corner burnt | 30 x 36 x 10 | 15, 0, 5 | 157 | 133 |
| `quest_book_eggs_open` | The egg book open: the egg, and the card with one name on it | 54 x 7 x 34 | 27, 0, 17 | 197 | 65 |
| `quest_library_card` | The library card: one line of names, and a claw print pressed very lightly | 20 x 26 x 3 | 10, 13, 1 | 91 | 14 |
| `quest_date_stamp` | The Librarian's date stamp | 14 x 18 x 10 | 7, 0, 5 | 118 | 68 |
| `quest_sign_shh` | The Librarian's small table sign: a finger on lips | 18 x 17 x 9 | 9, 0, 4 | 80 | 59 |

## 8. A Fork Until It Is a Spoon

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_furnace_cold` | A furnace of the forge, cold, with the bed two cinderhounds made in it | 48 x 62 x 34 | 24, 0, 17 | model | - |
| `quest_pipe_cold` | Four blocks of pipe from a furnace to the anvil, cold | 64 x 10 x 10 | 32, 5, 5 | 214 | 134 |
| `quest_furnace_lit` | A furnace of the forge, lit | 48 x 62 x 34 | 24, 0, 17 | model | - |
| `quest_pipe_lit` | Four blocks of pipe from a furnace to the anvil, lit | 64 x 10 x 10 | 32, 5, 5 | 214 | 134 |
| `quest_anvil_great` | The great anvil, with a small stair for keepers | 136 x 48 x 40 | 68, 0, 20 | model | - |
| `quest_hammer_rope` | The great hammer on its rope: one key swings it | 44 x 64 x 26 | 22, 63, 13 | 200 | 170 |
| `quest_metal_grey` | The metal on the anvil, still grey | 40 x 9 x 16 | 20, 0, 8 | 38 | 28 |
| `quest_metal_warm` | The metal on the anvil, half way to gold | 40 x 9 x 16 | 20, 0, 8 | 38 | 28 |
| `quest_metal_gold` | The metal on the anvil, bright gold: hit it now | 40 x 10 x 16 | 20, 0, 8 | 46 | 28 |
| `quest_spoon_one` | Spoon one, as long as a door | 60 x 8 x 20 | 30, 0, 10 | 241 | 241 |
| `quest_spoon_two` | Spoon two, as long as a boat | 129 x 20 x 44 | 64, 0, 22 | model | - |
| `quest_spoon_three` | Spoon three, which is an axe, with a little bowl between its blades | 130 x 15 x 92 | 65, 0, 46 | model | - |
| `quest_iron_sledge` | The big iron on its sledge, which slides after a keeper by its rope | 38 x 32 x 61 | 19, 0, 30 | model | - |
| `quest_order_spike` | A spike full of old order slips | 18 x 34 x 18 | 9, 0, 9 | 150 | 107 |
| `quest_order_slip` | The old order: one pan, and one egg larger than the pan. A light claw print for a name | 30 x 34 x 3 | 15, 17, 1 | 112 | 18 |
| `quest_trough_tsss` | The water trough that says tsss, with its steam | 56 x 40 x 32 | 28, 0, 16 | 254 | 248 |
| `quest_hound_bone` | The bone a cinderhound picks up when it goes to find another bed | 20 x 5 x 9 | 10, 0, 4 | 188 | 86 |

## 9. Nobody Said Stop

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_note_big` | The Captain's note, as big as a door: two boxes, a tick and a cross, both still pale | 40 x 56 x 3 | 20, 0, 0 | 111 | 94 |
| `quest_note_signed_tick` | The note signed with a tick: you may stop | 40 x 56 x 4 | 20, 0, 0 | 141 | 116 |
| `quest_note_signed_smile` | The note signed with a tick and a big smile | 40 x 56 x 4 | 20, 0, 0 | 194 | 172 |
| `quest_note_signed_thanks` | The note signed with a tick and thank you, which is a heart | 40 x 56 x 4 | 20, 0, 0 | 202 | 183 |
| `quest_note_mark_leaf` | What is added to the note: the Gardener's leaf | 5 x 6 x 1 | 2, 3, 0 | 44 | 12 |
| `quest_note_mark_stamp` | What is added to the note: the Librarian's stamp | 8 x 8 x 1 | 4, 4, 0 | 46 | 6 |
| `quest_note_mark_dent` | What is added to the note: the Smith's dent | 8 x 6 x 1 | 4, 3, 0 | 42 | 22 |
| `quest_note_mark_jam` | What is added to the note: the Giant Child's jam thumb | 5 x 6 x 1 | 2, 3, 0 | 32 | 22 |
| `quest_note_folded` | The note folded, to carry | 28 x 20 x 5 | 14, 10, 2 | 65 | 42 |
| `quest_ink_pot` | The ink pot and a goose quill | 19 x 31 x 14 | 9, 0, 7 | 158 | 79 |
| `quest_war_drum` | The square drum, with a letter tucked under its cords | 44 x 30 x 45 | 22, 0, 22 | 346 | 157 |
| `quest_drum_square` | The gold square on the grass of the parade ground: drum when the ring meets it | 40 x 3 x 40 | 20, 0, 20 | 101 | 75 |
| `quest_letter_sealed` | The letter under the cords, sealed for three hundred years | 26 x 18 x 5 | 13, 9, 2 | 138 | 42 |
| `quest_letter_captain` | The letter open: a giant sitting down, a bowl of soup, and a small flame for a name | 34 x 40 x 3 | 17, 20, 1 | 115 | 6 |
| `quest_guard_log` | The guard log on its chain, open at the night the dragon came | 46 x 58 x 6 | 23, 0, 0 | 203 | 65 |
| `quest_parade_flag_one` | The first flag of the parade, with one spot | 38 x 64 x 10 | 19, 0, 5 | 178 | 114 |
| `quest_parade_flag_two` | The second flag, with two spots | 38 x 64 x 10 | 19, 0, 5 | 198 | 121 |
| `quest_parade_flag_three` | The last flag, with three spots | 38 x 64 x 10 | 19, 0, 5 | 214 | 130 |

## 10. Hide and Seek

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_banner_empty` | The long blue banner, with nobody behind it | 62 x 50 x 4 | 31, 0, 0 | 125 | 80 |
| `quest_banner_lifted` | The banner lifted: nobody | 62 x 24 x 4 | 31, 0, 0 | 111 | 68 |
| `quest_banner_feet_a` | The banner with two very large feet under it | 62 x 64 x 34 | 31, 0, 0 | model | - |
| `quest_banner_feet_b` | The same, the toes wiggled | 62 x 64 x 34 | 31, 0, 0 | model | - |
| `quest_barrel_giant` | The barrel, as high as a keeper, empty: a place to hide | 46 x 47 x 46 | 23, 0, 23 | model | - |
| `quest_barrel_giggle` | The barrel with the Giant Child's bottom stuck in it | 46 x 65 x 46 | 23, 0, 23 | model | - |
| `quest_statue_child_up` | A stone child with its arms up | 32 x 50 x 24 | 16, 0, 12 | 270 | 270 |
| `quest_statue_child_hide` | A stone child with its hands on its eyes | 28 x 52 x 24 | 14, 0, 12 | 276 | 276 |
| `quest_statue_giggle_a` | The statue that breathes: a bucket on its head and a grin | 28 x 56 x 24 | 14, 0, 12 | 358 | 335 |
| `quest_statue_giggle_b` | The same, wobbled | 28 x 56 x 24 | 14, 0, 12 | 356 | 333 |
| `quest_toy_box_giant` | The Giant Child's toy box, open | 60 x 56 x 46 | 30, 0, 23 | model | - |
| `quest_shoelace` | One shoelace, as long as a scarf | 44 x 2 x 14 | 22, 0, 7 | 174 | 106 |
| `quest_sock_toe` | The toe of a sock | 18 x 14 x 16 | 9, 0, 8 | 250 | 118 |
| `quest_coat_button` | One coat button | 16 x 16 x 4 | 8, 0, 2 | 168 | 18 |
| `quest_sign_hide_hand` | The mark of a place to hide: a small painted hand | 18 x 26 x 4 | 9, 0, 2 | 72 | 16 |
| `quest_splat_pot_mud` | A paint pot for the splat game: mud | 18 x 16 x 20 | 9, 0, 10 | 345 | 147 |
| `quest_splat_pot_blue` | A paint pot for the splat game: blue | 18 x 16 x 20 | 9, 0, 10 | 345 | 147 |
| `quest_splat_pot_pink` | A paint pot for the splat game: pink | 18 x 16 x 20 | 9, 0, 10 | 345 | 147 |
| `quest_milk_cup` | A small cup of milk. The Old Keeper put one out every evening | 10 x 8 x 8 | 5, 0, 4 | 116 | 26 |
| `quest_milk_cups` | Three hundred years of small cups of milk, or the first rows of them | 62 x 8 x 30 | 31, 0, 15 | model | - |
| `quest_giggle` | A giggle: a small gold bubble in the air | 10 x 10 x 2 | 5, 5, 1 | 52 | 40 |

## 11. The Forgotten Song

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_note_square` | A note of the Evening Song: low, a blue square | 22 x 22 x 6 | 10, 10, 2 | 18 | 18 |
| `quest_note_circle` | A note of the Evening Song: middle, a white circle | 28 x 28 x 6 | 14, 14, 2 | 42 | 42 |
| `quest_note_star` | A note of the Evening Song: high, a gold star | 28 x 28 x 6 | 14, 14, 2 | 70 | 70 |
| `quest_song_card` | The song card, with three empty shapes | 44 x 20 x 4 | 22, 0, 0 | 112 | 14 |
| `quest_song_card_low` | The song card, with the blue square | 44 x 20 x 4 | 22, 0, 0 | 118 | 14 |
| `quest_song_card_low_high` | The song card, with the blue square and the gold star | 44 x 20 x 4 | 22, 0, 0 | 122 | 14 |
| `quest_song_card_all` | The song card, with all three | 44 x 20 x 5 | 22, 0, 0 | 176 | 40 |
| `quest_book_pressed_note` | A very flat book, with the blue note pressed in it like a flower | 52 x 4 x 30 | 26, 0, 15 | 123 | 16 |
| `quest_mister_cheese` | Mister Cheese, the Giant Child's rag mouse | 20 x 30 x 13 | 10, 0, 6 | 548 | 279 |
| `quest_mister_cheese_asleep` | Mister Cheese asleep in a hammock, under a very small blanket made of a sock, with a night light | 64 x 35 x 18 | 32, 34, 9 | model | - |
| `quest_bell_great` | The Spire's great bell | 84 x 81 x 84 | 42, 80, 42 | model | - |
| `quest_bell_clapper` | Its clapper, bare | 24 x 64 x 24 | 12, 62, 12 | 222 | 222 |
| `quest_bell_clapper_sock` | Its clapper in the knitted sock that made it say fwump | 30 x 64 x 40 | 15, 63, 20 | model | - |
| `quest_sock_giant` | The sock on the floor, as big as a cart | 54 x 10 x 35 | 27, 0, 17 | 631 | 246 |
| `quest_bell_rope_square` | The bell rope with the square: low, a blue square | 14 x 64 x 10 | 7, 63, 5 | 252 | 159 |
| `quest_bell_rope_circle` | The bell rope with the circle: middle, a white circle | 18 x 64 x 10 | 9, 63, 5 | 298 | 200 |
| `quest_bell_rope_star` | The bell rope with the star: high, a gold star | 18 x 64 x 10 | 9, 63, 5 | 341 | 206 |
| `quest_spire_rope` | Eight blocks of the bell's rope, as thick as a tree. One stands on the next | 16 x 64 x 16 | 8, 0, 8 | model, 8 to a block | - |
| `quest_nap_corner` | Where the creatures of the Spire sleep: three pillows and a blanket | 52 x 16 x 38 | 26, 0, 18 | 252 | 210 |
| `quest_sign_asleep` | The creatures' sign on each landing: a sleeping moon | 24 x 28 x 4 | 12, 27, 2 | 183 | 59 |
| `quest_house_bell` | A reward: three small bells for a house, which ring the three notes | 48 x 34 x 12 | 24, 32, 6 | 368 | 280 |

## 12. The House Went Boo

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_portrait_aunt_left` | A portrait of an aunt with a bun, who looks to the left | 30 x 38 x 6 | 15, 0, 0 | 158 | 55 |
| `quest_portrait_aunt_ahead` | A portrait of an aunt with a bun, who looks ahead | 30 x 38 x 6 | 15, 0, 0 | 156 | 53 |
| `quest_portrait_aunt_right` | A portrait of an aunt with a bun, who looks to the right | 30 x 38 x 6 | 15, 0, 0 | 158 | 55 |
| `quest_portrait_sailor_left` | A portrait of a sailor with a beard, who looks to the left | 30 x 38 x 6 | 15, 0, 0 | 142 | 50 |
| `quest_portrait_sailor_ahead` | A portrait of a sailor with a beard, who looks ahead | 30 x 38 x 6 | 15, 0, 0 | 140 | 54 |
| `quest_portrait_sailor_right` | A portrait of a sailor with a beard, who looks to the right | 30 x 38 x 6 | 15, 0, 0 | 142 | 50 |
| `quest_portrait_baker_left` | A portrait of a baker, who looks to the left | 30 x 38 x 6 | 15, 0, 0 | 139 | 49 |
| `quest_portrait_baker_ahead` | A portrait of a baker, who looks ahead | 30 x 38 x 6 | 15, 0, 0 | 137 | 47 |
| `quest_portrait_baker_right` | A portrait of a baker, who looks to the right | 30 x 38 x 6 | 15, 0, 0 | 139 | 49 |
| `quest_portrait_uncle_left` | A portrait of an uncle with a very large moustache, who looks to the left | 30 x 38 x 6 | 15, 0, 0 | 149 | 75 |
| `quest_portrait_uncle_ahead` | A portrait of an uncle with a very large moustache, who looks ahead | 30 x 38 x 6 | 15, 0, 0 | 147 | 73 |
| `quest_portrait_uncle_right` | A portrait of an uncle with a very large moustache, who looks to the right | 30 x 38 x 6 | 15, 0, 0 | 149 | 75 |
| `quest_portrait_cat_left` | A portrait of a cat who owned the house, who looks to the left | 30 x 38 x 6 | 15, 0, 0 | 157 | 62 |
| `quest_portrait_cat_ahead` | A portrait of a cat who owned the house, who looks ahead | 30 x 38 x 6 | 15, 0, 0 | 155 | 60 |
| `quest_portrait_cat_right` | A portrait of a cat who owned the house, who looks to the right | 30 x 38 x 6 | 15, 0, 0 | 157 | 62 |
| `quest_stair_wrong` | The stair that goes the wrong way: the arrows on its carpet run down it | 46 x 63 x 57 | 23, 0, 28 | model | - |
| `quest_bookcase` | The bookcase with one book that sticks out. It swings open as a door | 50 x 63 x 22 | 25, 0, 0 | model | - |
| `quest_book_not_a_door` | The book that sticks out: *Not a Door*, with a door on it, crossed out | 22 x 28 x 9 | 11, 14, 4 | 238 | 124 |
| `quest_lever_round_up` | The lever of the round door, up | 18 x 30 x 15 | 9, 0, 0 | 142 | 75 |
| `quest_lever_round_down` | The lever of the round door, down | 18 x 33 x 15 | 9, 0, 0 | 147 | 105 |
| `quest_door_round` | The round door | 48 x 48 x 8 | 24, 0, 0 | 346 | 154 |
| `quest_lever_square_up` | The lever of the square door, up | 18 x 30 x 15 | 9, 0, 0 | 119 | 53 |
| `quest_lever_square_down` | The lever of the square door, down | 18 x 33 x 15 | 9, 0, 0 | 124 | 84 |
| `quest_door_square` | The square door | 44 x 49 x 8 | 22, 0, 0 | 52 | 18 |
| `quest_lever_pointed_up` | The lever of the pointed door, up | 18 x 30 x 15 | 9, 0, 0 | 137 | 64 |
| `quest_lever_pointed_down` | The lever of the pointed door, down | 18 x 33 x 15 | 9, 0, 0 | 142 | 98 |
| `quest_door_pointed` | The pointed door | 44 x 50 x 8 | 22, 0, 0 | 273 | 102 |
| `quest_lampshade` | The lampshade the ghost hides under, shut to the floor | 30 x 28 x 30 | 15, 0, 15 | model | - |
| `quest_lampshade_peek` | The lampshade lifted a little: a white hem, and the edge of a saucepan lid | 30 x 33 x 30 | 15, 0, 15 | model | - |
| `quest_saucepan_lid` | The ghost's shield, which is a saucepan lid | 16 x 16 x 7 | 8, 8, 3 | 149 | 56 |
| `quest_wardrobe_shut` | The wardrobe, shut | 48 x 62 x 25 | 24, 0, 0 | model | - |
| `quest_wardrobe_open` | The wardrobe open: two coats, and room for a burglar between them | 56 x 62 x 41 | 28, 0, 0 | model | - |
| `quest_coat_hanger` | The coat hanger he holds in front of his face | 26 x 17 x 2 | 13, 8, 1 | 120 | 66 |
| `quest_table_three` | The kitchen table for three, with a chair each: a small one, a tidy one, and one for whoever comes | 60 x 30 x 46 | 30, 0, 23 | 476 | 312 |
| `quest_teapot` | The kitchen's teapot | 35 x 21 x 18 | 17, 0, 9 | 625 | 216 |
| `quest_coin_jar` | A jar for a present, almost full of coins | 16 x 23 x 18 | 8, 0, 9 | 412 | 65 |
| `quest_biscuit_tin` | The biscuits in the cellar, for whoever tried the wrong way first | 22 x 13 x 16 | 11, 0, 8 | 284 | 80 |

## 13. The Soup of the Century

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_carrot_run_a` | The carrot, as long as a keeper, on the run: step a | 28 x 56 x 17 | 14, 0, 8 | 373 | 238 |
| `quest_carrot_run_b` | The carrot, as long as a keeper, on the run: step b | 28 x 56 x 17 | 14, 0, 8 | 373 | 238 |
| `quest_carrot_stand` | The carrot, caught looking | 32 x 56 x 17 | 16, 0, 8 | 376 | 248 |
| `quest_carrot_towel` | The carrot after its swim, in a towel | 32 x 56 x 20 | 16, 0, 10 | 455 | 348 |
| `quest_onion_cry` | The onion, crying | 24 x 35 x 28 | 12, 0, 14 | 429 | 270 |
| `quest_onion_happy` | The onion cheered up, with a hand out to hold | 32 x 35 x 21 | 16, 0, 10 | 368 | 249 |
| `quest_onion_towel` | The onion in a towel | 24 x 35 x 21 | 12, 0, 10 | 459 | 350 |
| `quest_pepper_run_a` | The pepper with the red nose, on the run: step a | 20 x 32 x 23 | 10, 0, 11 | 290 | 135 |
| `quest_pepper_run_b` | The pepper with the red nose, on the run: step b | 20 x 32 x 23 | 10, 0, 11 | 290 | 135 |
| `quest_pepper_ahh` | The pepper about to sneeze: ah, ah | 20 x 32 x 24 | 10, 0, 12 | 321 | 104 |
| `quest_pepper_dizzy` | The pepper after its sneeze, sitting down, with stars. Now | 27 x 30 x 26 | 13, 0, 13 | 406 | 133 |
| `quest_pepper_towel` | The pepper in a towel | 20 x 27 x 24 | 10, 0, 12 | 336 | 131 |
| `quest_ladder_pot` | The small ladder to the big pot, with a plank to jump from | 22 x 50 x 42 | 10, 0, 20 | 228 | 228 |
| `quest_towel_rail` | Three towels on a rail: a long one, a round one, and one with a hole for a nose | 59 x 39 x 13 | 29, 0, 6 | 176 | 164 |
| `quest_spoon_wall` | The Cook's wall of spoons, and one very large empty hook with the shape of a pan | 64 x 48 x 9 | 32, 0, 0 | 424 | 181 |
| `quest_soup_bowl` | A bowl of the Cook's soup, a slightly different brown | 20 x 9 x 20 | 10, 0, 10 | 466 | 190 |
| `quest_spoon_tasting` | The long tasting spoon, with a taste in it | 41 x 7 x 8 | 20, 0, 4 | 187 | 50 |

## 14. One Boot, Hardly Used

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_footprint_left` | A very large footprint in the grass, of a left boot, six blocks long | 100 x 2 x 44 | 50, 0, 22 | model | - |
| `quest_boot_house` | The boot, six blocks long, with a door, a chimney and curtains | 96 x 88 x 51 | 48, 0, 25 | model | - |
| `quest_boot_giant` | The same boot moved out of: the Quartermaster's left one | 96 x 88 x 42 | 48, 0, 21 | model | - |
| `quest_boot_hop` | A boot for a keeper to hop home in, so that only the eyes show | 46 x 42 x 24 | 23, 0, 12 | 230 | 154 |
| `quest_sprout_father` | The sproutling family: the father, in a hat | 22 x 30 x 22 | 11, 0, 11 | 591 | 199 |
| `quest_sprout_mother` | The sproutling family: the mother, in a scarf | 20 x 27 x 19 | 10, 0, 9 | 464 | 183 |
| `quest_sprout_girl` | The sproutling family: the elder child, with a bow | 16 x 20 x 14 | 8, 0, 7 | 286 | 122 |
| `quest_sprout_boy` | The sproutling family: the younger child, in a cap | 12 x 17 x 13 | 6, 0, 6 | 201 | 105 |
| `quest_sprout_small` | The very small one, asleep on an arm under a leaf | 23 x 15 x 14 | 11, 0, 7 | 252 | 126 |
| `quest_picture_house` | The picture on a string: a round roof with a knob, a handle for a swing and a long window that pours | 38 x 43 x 4 | 19, 42, 2 | 269 | 93 |
| `quest_house_helmet` | House one, a giant's helmet: a roof, but no swing, and a snail lives there | 72 x 73 x 78 | 36, 0, 39 | model | - |
| `quest_house_bucket` | House two, a giant's bucket: a swing, but no roof | 74 x 94 x 70 | 37, 0, 35 | model | - |
| `quest_house_teapot` | House three, a cracked giant teapot: a roof with a knob, a handle for a swing and a long window that pours | 122 x 80 x 68 | 61, 0, 34 | model | - |
| `quest_move_thimble` | Furniture: a thimble, which is a bath | 14 x 12 x 14 | 7, 0, 7 | 311 | 88 |
| `quest_move_button` | Furniture: a button, which is a table | 18 x 3 x 18 | 9, 0, 9 | 166 | 99 |
| `quest_move_spoon` | Furniture: a spoon, which is a bed | 30 x 5 x 10 | 15, 0, 5 | 274 | 98 |

## 15. The Last Brick

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_brick_corner` | A brick of the Mason's: a corner | 18 x 18 x 12 | 9, 9, 6 | 21 | 14 |
| `quest_brick_t` | A brick of the Mason's: a T | 27 x 18 x 12 | 13, 9, 6 | 26 | 18 |
| `quest_brick_zigzag` | A brick of the Mason's: a zigzag | 27 x 18 x 12 | 13, 9, 6 | 27 | 22 |
| `quest_brick_last` | A brick of the Mason's: two steps: the last brick | 27 x 27 x 12 | 13, 13, 6 | 34 | 29 |
| `quest_parapet_hole` | The parapet, with a hole in the shape of a brick with two steps | 62 x 50 x 16 | 31, 0, 8 | model | - |
| `quest_brick_pile` | The three bricks in their pile | 29 x 36 x 26 | 14, 0, 13 | 76 | 85 |
| `quest_wheelbarrow` | The Mason's wheelbarrow, with one bag in it | 58 x 28 x 24 | 28, 0, 12 | 412 | 312 |
| `quest_tea_mug` | A mug of cold tea, put down three hundred years ago | 19 x 12 x 12 | 9, 0, 6 | 173 | 76 |
| `quest_biscuit_plan` | A plan of the Keep, drawn on a biscuit | 26 x 4 x 22 | 13, 0, 11 | 175 | 81 |
| `quest_claw_mark` | The mark in the mortar: a claw as long as a keeper, no deeper than a thumb in cake | 40 x 56 x 2 | 20, 0, 0 | 113 | 6 |
| `quest_mason_pocket` | The Mason's apron pocket: a biscuit, a ball of string, and one brick with two steps | 52 x 56 x 12 | 26, 0, 0 | 457 | 109 |
| `quest_string_ball` | The Mason's ball of string | 12 x 12 x 12 | 6, 0, 6 | 394 | 114 |
| `quest_napkin_folded` | A napkin folded small, for the table leg that wobbles | 14 x 4 x 12 | 7, 0, 6 | 19 | 16 |
| `quest_fell_shelf` | The small picture of what fell: a shelf: crash, tinkle | 26 x 26 x 4 | 13, 13, 2 | 111 | 28 |
| `quest_fell_fountain` | The small picture of what fell: a fountain: a very long splash | 26 x 26 x 4 | 13, 13, 2 | 124 | 28 |
| `quest_fell_cow` | The small picture of what fell: a cow, who was in the way: moo | 28 x 28 x 4 | 14, 14, 2 | 94 | 14 |

## 16. Who Moved the Moon?

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_telescope` | The telescope, as long as a cart | 30 x 54 x 59 | 15, 0, 29 | model | - |
| `quest_mirror_foot` | A mirror's turning foot, with a wheel to turn it by | 48 x 62 x 36 | 24, 0, 18 | 604 | 319 |
| `quest_mirror_glass` | The mirror itself, which turns on its foot: together as tall as two keepers | 38 x 62 x 5 | 19, 31, 2 | 477 | 269 |
| `quest_ray_lamp` | The lamp that throws one thin ray | 18 x 41 x 23 | 9, 0, 11 | 140 | 123 |
| `quest_star_dark` | A star, not lit yet | 16 x 15 x 4 | 8, 7, 2 | 98 | 34 |
| `quest_star_lit` | A star, lit by the ray | 16 x 15 x 4 | 8, 7, 2 | 98 | 34 |
| `quest_star_warm` | A star, the small warm one in the dragon's arms | 12 x 11 x 4 | 6, 5, 2 | 64 | 34 |
| `quest_stars_keeper` | The star picture of a keeper, three stars, in the sky | 53 x 97 x 3 | 26, 48, 1 | model, 4 to a block | - |
| `quest_stars_spoon` | The star picture of a spoon, four stars | 88 x 64 x 3 | 44, 32, 1 | model, 4 to a block | - |
| `quest_stars_dragon` | The star picture of a dragon asleep, curled round one small warm star | 105 x 85 x 3 | 52, 42, 1 | model, 4 to a block | - |
| `quest_sleeping_cap` | The Stargazer's sleeping cap | 34 x 22 x 24 | 16, 0, 12 | 328 | 289 |
| `quest_star_map` | A reward: a star map for a ceiling, with the three pictures, which glows at night | 64 x 4 x 64 | 32, 3, 32 | 603 | 195 |

## 17. The Statue That Blinked

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_hood_glow` | The warm glow in a stone guardian's hood, when it talks | 32 x 22 x 7 | 16, 11, 3 | 480 | 132 |
| `quest_star_flagstone` | The flagstone with a painted star, half way between the two guardians | 40 x 3 x 40 | 20, 0, 20 | 176 | 78 |
| `quest_bread_bag` | A bag of bread for the birds | 20 x 25 x 18 | 10, 0, 9 | 575 | 192 |
| `quest_bird_sit` | One of the twelve small birds, sitting | 10 x 15 x 20 | 5, 0, 10 | 248 | 117 |
| `quest_bird_tiptoe` | One of the twelve small birds, on tiptoe, because the nose was full | 10 x 18 x 20 | 5, 0, 10 | 240 | 100 |
| `quest_bird_fly` | One of the twelve small birds, flying | 26 x 12 x 20 | 13, 0, 10 | 338 | 107 |
| `quest_feather` | The feather, as long as a keeper | 48 x 6 x 16 | 24, 0, 8 | 203 | 90 |
| `quest_blink_light` | One of the ten little lights of the staring match | 8 x 8 x 8 | 4, 4, 4 | 150 | 30 |
| `quest_stone_lamp_dark` | The stone lamp at the foot of the bridge, dark | 22 x 58 x 22 | 11, 0, 11 | 314 | 216 |
| `quest_stone_lamp_lit` | The stone lamp at the foot of the bridge, lit | 22 x 58 x 22 | 11, 0, 11 | 468 | 242 |

## 18. A Playhouse, Please

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_paper_boat` | The paper boat, as long as a bed, that comes over the grass | 60 x 37 x 24 | 30, 0, 12 | model | - |
| `quest_drawing_house` | The drawing in the boat: a very small house with a very big smile inside | 38 x 34 x 5 | 19, 17, 2 | 164 | 91 |
| `quest_childs_drawing` | A reward: the Child's drawing. The keeper's hat, coat and trousers take the keeper's own colours: teal, red and blue here | 44 x 32 x 3 | 22, 0, 0 | 156 | 144 |
| `quest_toy_marble` | A reward to build with: a giant's marble | 24 x 24 x 24 | 12, 0, 12 | 283 | 233 |
| `quest_toy_boat` | A reward to build with: a paper boat | 28 x 17 x 12 | 14, 0, 6 | 613 | 168 |
| `quest_toy_mouse` | A reward to build with: a rag mouse like Mister Cheese | 20 x 30 x 13 | 10, 0, 6 | 548 | 279 |

## 19. Window Box Wars

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_gardener_hat` | The Gardener's hat as it lands on the grass, as large as a tent | 124 x 41 x 124 | 62, 0, 62 | model | - |
| `quest_judge_board` | The Polite Weed's tiny clipboard: every box has a tick already | 14 x 18 x 4 | 7, 0, 2 | 61 | 23 |
| `quest_count_flower_red` | One of the six flowers of the counter: red | 16 x 15 x 3 | 8, 7, 1 | 106 | 38 |
| `quest_count_flower_yellow` | One of the six flowers of the counter: yellow | 16 x 15 x 3 | 8, 7, 1 | 106 | 42 |
| `quest_count_flower_blue` | One of the six flowers of the counter: blue | 16 x 15 x 3 | 8, 7, 1 | 106 | 38 |
| `quest_count_flower_pink` | One of the six flowers of the counter: pink | 16 x 15 x 3 | 8, 7, 1 | 106 | 42 |
| `quest_count_flower_violet` | One of the six flowers of the counter: violet | 16 x 15 x 3 | 8, 7, 1 | 106 | 38 |
| `quest_count_flower_white` | One of the six flowers of the counter: white | 16 x 15 x 3 | 8, 7, 1 | 106 | 42 |
| `quest_ribbon_first` | A reward: the first prize ribbon, as wide as a door. Everybody has the same one | 32 x 49 x 7 | 16, 0, 0 | 500 | 261 |
| `quest_ribbon_small` | The same ribbon, small: one at every place at the feast | 9 x 14 x 3 | 4, 0, 0 | 78 | 32 |
| `quest_giant_daisy` | A reward to build with: a daisy as high as a keeper | 34 x 60 x 10 | 16, 0, 4 | 286 | 252 |
| `quest_giant_tulip` | A reward to build with: a tulip a keeper can stand in | 41 x 61 x 32 | 20, 0, 16 | 419 | 251 |
| `quest_giant_sunflower` | A reward to build with: a sunflower like a street lamp. Its middle glows | 32 x 64 x 20 | 16, 0, 10 | 247 | 247 |

## 20. A Reasonably Large Chair

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_chalk_knee` | Four blocks of the chalk line on the grass that shows how long a giant's shin is | 64 x 1 x 9 | 32, 0, 4 | 96 | 98 |
| `quest_chalk_knee_post` | A pole with a chalk mark at the top: one sixth of a giant's knee, with a small knee drawn on it | 20 x 62 x 6 | 10, 0, 3 | 113 | 73 |
| `quest_captains_bird_sit` | The small bird from the Captain's helmet, sitting on the arm of the chair | 10 x 15 x 20 | 5, 0, 10 | 245 | 116 |
| `quest_captains_bird_fly` | The small bird from the Captain's helmet, flying out | 26 x 12 x 20 | 13, 0, 10 | 336 | 108 |
| `quest_trophy_stand` | A reward: a stand for the keepsakes this keeper has earned. Its three steps are empty | 56 x 29 x 24 | 28, 0, 12 | 391 | 204 |

## 21. Who Took the Blankets?

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_thread_straight` | Four blocks of the red thread, which glows a little: here and there a bead of light | 64 x 2 x 8 | 32, 0, 4 | 92 | 45 |
| `quest_thread_over` | The thread where it goes over the well's rim and down | 7 x 46 x 16 | 3, 0, 0 | 65 | 49 |
| `quest_wool_ball_apple` | The ball of wool, as large as an apple | 15 x 10 x 13 | 7, 0, 6 | 298 | 83 |
| `quest_wool_ball_pumpkin` | The ball of wool, as large as a pumpkin | 27 x 22 x 25 | 13, 0, 12 | model | - |
| `quest_wool_ball_chin` | The ball of wool, as high as a keeper's chin. It rolls along in front like a proud dog | 45 x 40 x 43 | 22, 0, 21 | model | - |
| `quest_blanket_label` | One of the forty labels: a blanket, and a hook to hang it on | 20 x 21 x 3 | 10, 10, 1 | 62 | 20 |
| `quest_labels_forty` | The empty shelf: forty labels, and no blankets | 64 x 50 x 13 | 32, 0, 0 | 329 | 329 |
| `quest_pips_notebook` | Pip's notebook: six faces, and a tick by each. One tick has a moustache | 34 x 28 x 5 | 17, 14, 2 | 395 | 26 |
| `quest_newt_jumper` | What a mire newt made of the wool: a jumper | 42 x 20 x 16 | 21, 0, 8 | model | - |
| `quest_newt_hat` | What a mire newt made of the wool: a hat | 20 x 22 x 20 | 10, 0, 10 | model | - |
| `quest_newt_sleeves` | What a mire newt made of the wool: something with nine sleeves | 41 x 23 x 42 | 20, 0, 21 | model | - |
| `quest_hole_woolly` | The woolly hole, as high as a barn door: swept, lined with wool, with a very large dent where somebody curled up small | 128 x 118 x 32 | 64, 0, 0 | model | - |
| `quest_letter_crumpled` | One of the eleven crumpled letters, in a tidy row | 14 x 10 x 10 | 7, 0, 5 | 291 | 84 |
| `quest_letter_one` | A letter that can be read: something very large hides behind a very small rock | 36 x 32 x 3 | 18, 16, 1 | 66 | 6 |
| `quest_letter_two` | A letter that can be read: one eye, over the rock | 36 x 32 x 3 | 18, 16, 1 | 77 | 6 |
| `quest_letter_three` | A letter that can be read: a face, and a big smudge | 36 x 32 x 3 | 18, 16, 1 | 86 | 6 |
| `quest_letter_four` | A letter that can be read: nearly all of it, and the rock is behind | 36 x 32 x 3 | 18, 16, 1 | 87 | 6 |
| `quest_letter_five` | A letter that can be read: one claw held out, and all of it crossed out | 36 x 32 x 3 | 18, 16, 1 | 154 | 6 |
| `quest_cape_blanket` | A reward, on a stand to be seen: the blanket cape, red wool with one large button | 40 x 50 x 28 | 20, 0, 14 | model | - |

## 22. The Careful Scratches

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_claw_card` | The Librarian's card with the claw print | 20 x 26 x 3 | 10, 13, 1 | 91 | 14 |
| `quest_claw_card_glow` | The same card near a mark: its edge glows | 20 x 26 x 3 | 10, 13, 1 | 91 | 14 |
| `quest_doormat_giant` | The giants' doormat, as large as a barge, with two footprints as large as carts, side by side | 160 x 4 x 84 | 80, 0, 42 | model | - |
| `quest_claw_high` | The mark high on an arch: three thin lines. It is only lines, to lie on any wall | 23 x 55 x 1 | 11, 0, 0 | 72 | 48 |
| `quest_claw_high_glow` | The same mark when the card is near | 23 x 55 x 1 | 11, 0, 0 | 72 | 48 |
| `quest_banner_pole_bow` | The banner's pole, bent, bent back, and tied up with a bow | 62 x 21 x 7 | 31, 10, 3 | 308 | 134 |
| `quest_claw_ground` | The mark on the ground of a Home world, to look down at: three long scratches with the earth thrown up beside them | 40 x 2 x 60 | 20, 0, 30 | 192 | 120 |
| `quest_claw_ground_glow` | The same mark when the card is near | 40 x 2 x 60 | 20, 0, 30 | 192 | 120 |
| `quest_banner_pole_tall` | The same pole as it stands in the grass of a Home world: tall, bent, bent back, and tied up with a bow | 26 x 81 x 10 | 13, 0, 5 | model | - |
| `quest_chimney_wrong` | A chimney pot, put back with great care, the wrong way up | 36 x 48 x 36 | 18, 0, 18 | model | - |
| `quest_ladder_book` | The very thin book that folds out into a ladder | 22 x 62 x 21 | 11, 0, 10 | 301 | 182 |
| `quest_roof_lamp_dark` | A lamp on the dragon's way over the roofs, dark | 14 x 37 x 14 | 7, 0, 7 | 137 | 110 |
| `quest_roof_lamp_lit` | A lamp on the dragon's way over the roofs, lit | 14 x 37 x 14 | 7, 0, 7 | 145 | 114 |
| `quest_door_latch` | The shut door with a latch as small as a thumb, and a smudge as large as a cartwheel round it | 52 x 64 x 8 | 26, 0, 0 | 339 | 132 |
| `quest_door_latch_open` | The same door, its latch up | 52 x 64 x 8 | 26, 0, 0 | 360 | 142 |
| `quest_lantern_high` | The high lantern, the pair of the stair lantern: a touch goes between them | 31 x 57 x 18 | 15, 0, 9 | 458 | 222 |
| `quest_chimney_nest` | The nest in a chimney on the way, with three blue eggs | 29 x 11 x 29 | 14, 0, 14 | model | - |

## 23. The Lullaby

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_candle_shield` | The candle end of the Captain, in a dish with a shield. From tall to short it is number one | 18 x 41 x 19 | 9, 0, 9 | 266 | 107 |
| `quest_candle_spoon` | The candle end of the Smith, in a dish with a spoon. From tall to short it is number two | 18 x 35 x 19 | 9, 0, 9 | 259 | 107 |
| `quest_candle_flower` | The candle end of the Gardener, in a dish with a flower. From tall to short it is number three | 18 x 29 x 19 | 9, 0, 9 | 309 | 107 |
| `quest_candle_book` | The candle end of the Librarian, in a dish with a book. From tall to short it is number four | 18 x 23 x 19 | 9, 0, 9 | 254 | 107 |
| `quest_candle_hide` | The candle end of the Giant Child, in a dish with a hiding face. From tall to short it is number five | 18 x 17 x 19 | 9, 0, 9 | 280 | 107 |
| `quest_candle_bell` | The candle end of the Bell-Ringer, in a dish with a bell. From tall to short it is number six | 18 x 12 x 19 | 9, 0, 9 | 269 | 112 |
| `quest_candles_lit` | The six candles on their rack, tall to short, all lit | 64 x 52 x 20 | 32, 0, 10 | model | - |
| `quest_candle_rack` | The rack with six places that get lower like a stair, so that a candle that fits is right | 64 x 52 x 20 | 32, 0, 10 | 334 | 115 |
| `quest_song_sheet` | The song sheet, with seven empty places | 62 x 36 x 4 | 31, 0, 0 | 144 | 14 |
| `quest_song_sheet_six` | The song sheet with six pictures, and the last one blank | 62 x 36 x 5 | 31, 0, 0 | 443 | 152 |
| `quest_song_sheet_all` | The song sheet with all seven pictures | 62 x 36 x 5 | 31, 0, 0 | 530 | 184 |
| `quest_song_picture_gate` | A picture that hangs in the air over the well: Shut the gate, the day is done | 24 x 24 x 3 | 12, 12, 1 | 68 | 28 |
| `quest_song_picture_fire` | A picture that hangs in the air over the well: Let the fire burn low and deep | 24 x 24 x 3 | 12, 12, 1 | 84 | 28 |
| `quest_song_picture_flower` | A picture that hangs in the air over the well: Close the flowers, one by one | 24 x 24 x 3 | 12, 12, 1 | 113 | 28 |
| `quest_song_picture_book` | A picture that hangs in the air over the well: Close the book now. Not a peep | 24 x 24 x 3 | 12, 12, 1 | 58 | 28 |
| `quest_song_picture_feet` | A picture that hangs in the air over the well: Ready, steady, here I come | 24 x 24 x 3 | 12, 12, 1 | 82 | 28 |
| `quest_song_picture_bell` | A picture that hangs in the air over the well: Ring the bell. It's time for sleep | 24 x 24 x 3 | 12, 12, 1 | 74 | 28 |
| `quest_song_picture_hands` | A picture that hangs in the air over the well: Something small is yours to keep | 24 x 24 x 3 | 12, 12, 1 | 117 | 28 |
| `quest_music_box` | The Lullaby: a music box as large as an acorn, here twice as large so that a hand can be seen to hold it | 17 x 15 x 14 | 8, 7, 7 | 379 | 170 |
| `quest_music_box_open` | The music box open: a small light, and three small shapes | 17 x 20 x 15 | 8, 10, 7 | 392 | 160 |

## 24. The Warm Thing Under the Mountain

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_root_curtain` | One half of the Root's bark, which draws aside like a curtain. The other half is its mirror | 40 x 62 x 12 | 20, 0, 0 | 438 | 150 |
| `quest_ember_seam` | A seam of ember in the rock, low | 60 x 12 x 2 | 30, 0, 0 | 314 | 156 |
| `quest_ember_seam_bright` | The same seam when the song plays | 60 x 12 x 3 | 30, 0, 0 | 491 | 200 |
| `quest_root_note_square` | The note that lights up in the bark: low, a blue square | 21 x 21 x 2 | 10, 0, 0 | 6 | 6 |
| `quest_root_note_circle` | The note that lights up in the bark: middle, a white circle | 27 x 27 x 2 | 13, 0, 0 | 30 | 30 |
| `quest_root_note_star` | The note that lights up in the bark: high, a gold star | 27 x 27 x 2 | 13, 0, 0 | 54 | 58 |
| `quest_saucepan_big` | The Cook's largest saucepan, shining | 58 x 16 x 36 | 28, 0, 18 | 402 | 327 |
| `quest_borrowed_pile` | The tidy pile of borrowed things, all washed, with a note: all these, and an arrow back up | 71 x 36 x 36 | 35, 0, 18 | model | - |
| `quest_note_borrowed` | The note on the pile, near | 34 x 28 x 3 | 17, 14, 1 | 84 | 6 |
| `quest_song_page` | The page from the Librarian's song book: the last line | 28 x 34 x 3 | 14, 17, 1 | 101 | 10 |
| `quest_blanket_peg` | The peg from the Gardener's best blanket | 10 x 24 x 5 | 5, 12, 2 | 35 | 28 |
| `quest_egg` | The egg, as high as a keeper, speckled gold | 34 x 47 x 34 | 17, 0, 17 | model | - |
| `quest_egg_blankets` | The egg in forty blankets, wound round and round, with one enormous button | 54 x 51 x 55 | 27, 0, 27 | model | - |
| `quest_egg_blankets_slipped` | The same, with the one corner that has slipped | 57 x 51 x 55 | 28, 0, 27 | model | - |
| `quest_blanket_corner` | The corner a keeper tucks in | 22 x 9 x 24 | 11, 0, 12 | 136 | 84 |
| `quest_heartfire` | The Heartfire, burning quietly: nobody has taken any of it away | 43 x 60 x 38 | 21, 0, 19 | model | - |
| `quest_footprints_large` | Footprints that go on past the dragon: as long as a cart: a giant's pair of boots | 60 x 1 x 59 | 30, 0, 29 | 368 | 200 |
| `quest_footprints_loud` | Footprints that go on past the dragon: the loud one: deeper, and wider | 60 x 1 x 44 | 30, 0, 22 | 360 | 198 |
| `quest_footprints_child` | Footprints that go on past the dragon: a small bare pair, which runs round all the others | 40 x 1 x 34 | 20, 0, 17 | 200 | 112 |
| `quest_mitten_spare` | A reward: the Egg-Warmer, a very small knitted mitten with a glow in it, and its label | 29 x 19 x 9 | 14, 0, 4 | 253 | 106 |
| `quest_pebble_rolls` | The pebble that rolls if somebody runs | 8 x 6 x 8 | 4, 0, 4 | 82 | 6 |

## 25. A Seat at the Table

| Prop | What it is | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `quest_tureen_wheels` | The soup tureen, like a bath, on wheels | 68 x 45 x 38 | 34, 0, 19 | model | - |
| `quest_chair_keeper` | One chair, just a keeper's size, on the giants' bench. The cushion and its flame take the keeper's colours: teal and gold here | 26 x 51 x 25 | 13, 0, 12 | 191 | 131 |
| `quest_chair_brick` | The Mason's leftover brick, as the step up to the chair | 26 x 18 x 18 | 13, 0, 9 | 17 | 20 |
| `quest_lantern_old_keeper` | The Old Keeper's lantern, which stays on the table, lit | 28 x 52 x 28 | 14, 0, 14 | 379 | 187 |
| `quest_bunting_flags` | Four blocks of bunting | 64 x 18 x 2 | 32, 17, 1 | 274 | 151 |
| `quest_bunting_letters` | The eleven letters on a string, like bunting. Nobody laughs at them | 64 x 18 x 3 | 32, 17, 1 | 261 | 136 |
| `quest_table_crumb_plate` | From quest one: a plate for the sproutlings, under the table | 20 x 11 x 20 | 10, 0, 10 | 319 | 107 |
| `quest_table_small_hat` | From quest two: one small hat, for a giant's head | 20 x 17 x 20 | 10, 0, 10 | 247 | 111 |
| `quest_table_burnt_pot` | From quest three: the pot of burnt soup, with a sad spoon in the smoke | 25 x 40 x 24 | 12, 0, 12 | 341 | 265 |
| `quest_table_propped_dish` | From quest seven: a library book that props up a dish | 28 x 16 x 28 | 14, 0, 14 | 524 | 228 |
| `quest_table_spoon_fork` | From quest eight: a fork that is a spoon, very large | 62 x 8 x 20 | 30, 0, 10 | 247 | 247 |
| `quest_table_milk` | From quest ten: milk, in a small cup and in a bucket | 38 x 34 x 24 | 19, 0, 12 | model | - |
| `quest_table_woolly_bread` | From quest eleven: a sock on the bread | 36 x 15 x 18 | 18, 0, 9 | 419 | 190 |
| `quest_table_cake` | From quest twelve: the ghost's cake. He paid for it | 26 x 23 x 26 | 13, 0, 13 | 439 | 217 |
| `quest_table_moss_teapot` | From quest fourteen: the sproutling family, in a teapot | 48 x 34 x 24 | 24, 0, 12 | model | - |
| `quest_guardian_face_scarf` | From quest seventeen: a small stone face by the door, in a scarf | 26 x 39 x 16 | 13, 0, 0 | model | - |
| `quest_guardian_face_beard` | The other small stone face, with a beard | 26 x 35 x 16 | 13, 0, 0 | model | - |
| `quest_table_flowers` | From quest nineteen: flowers for every place, with a ribbon | 22 x 30 x 13 | 11, 0, 6 | 454 | 204 |
| `quest_otter_seat` | The otter in the last chair by the door, with a napkin on | 28 x 49 x 29 | 14, 0, 14 | model | - |
| `quest_otter_seat_spoon` | The otter with its spoon up. It likes the soup | 28 x 50 x 29 | 14, 0, 14 | model | - |

## Icons

48 by 48, each file `<id>_48.png`. A step's `icon` is the id. `brazier_cold`, `seat_taken`, `spoon_soup`, `old_keeper` and `stair_lantern`
are drawn with the props of quests 1 to 6.

`key_gold`, `librarian`, `book_flying`, `book_asleep`, `book_shelf`, `lock_gold`,
`book_glowing`, `smith`, `cinderhound_asleep`, `furnace_lit`, `anvil_glow`, `iron_sledge`,
`anvil_glow_big`, `great_axe`, `order_slip`, `captain`, `note_tick`, `note_passing`,
`note_sign`, `war_drum`, `parade_flag`, `guard_log`, `letter_old`, `giant_child`,
`hide_hands`, `barrel_giggle`, `statue_giggle`, `banner_feet`, `sling_parts`, `splat`,
`bell_ringer`, `note_square_blue`, `note_star_gold`, `note_circle_white`, `rag_mouse`, `spire_climb`,
`bell_sock`, `three_ropes`, `bell_ringing`, `house_wobbly`, `door_knock`, `portrait_eyes`,
`stair_wrong`, `book_sticks_out`, `lever_door`, `ghost_small`, `wardrobe`, `two_shy`,
`teapot`, `twin_daggers`, `cook`, `saucepan_missing`, `carrot_running`, `onion_crying`,
`pepper_sneeze`, `cauldron_splash`, `quartermaster`, `footprint_left`, `boot_house`, `picture_house`,
`sproutling_boxes`, `boot_hop`, `boots_two`, `mason`, `brick_corner`, `brick_t`,
`brick_zigzag`, `brick_last`, `claw_print`, `mason_pocket`, `stargazer`, `stars_keeper`,
`stars_spoon`, `stars_dragon`, `star_small_warm`, `telescope_moon`, `storm_rod`, `lamp_stone`,
`guardian_scarf`, `silly_dance`, `bird_nose`, `joke`, `cinderhound_bark`, `eyes_closed`,
`eye_open`, `paper_boat`, `room_small`, `child_small`, `child_ceiling`, `drawing`,
`gardener_hat`, `flowers_window`, `gardener_nose`, `ribbon_first`, `chair_giant`, `captain_sits`,
`sit_beside`, `trophy_stand`, `blanket_missing`, `suspects`, `wool_thread`, `wool_ball`,
`newt_tangled`, `hole_woolly`, `letters_eleven`, `question_kind`, `cape_blanket`, `claw_card`,
`doormat_giant`, `claw_high`, `chimney_wrong`, `roof_lamps`, `door_latch`, `song_line`,
`candles_six`, `song_all`, `music_box`, `well_song`, `song_whole`, `giants_table`,
`ember_root`, `borrowed_pile`, `tiptoe`, `egg_blankets`, `egg_tap`, `blanket_tuck`,
`footprints_giant`, `old_keeper_lantern`, `soup_ready`, `tureen_wheels`, `feast_doors`, `table_round`,
`soup_bowl`, `lantern_table`, `chair_keeper`, `otter`.
