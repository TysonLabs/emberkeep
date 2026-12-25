# The pieces

Every 3 cm model in `data/pieces` (#459): 879 pieces, 96,287 faces at every
voxel and 69,354 at half fineness. [Fine detail](detail.md) has the file
format and how a piece is placed. Look here before you draw a new piece: a
thing that several places need is one file, whichever place's prefix it has.

- **Size** and **anchor** are in voxels, x (east), y (up), z (south). A block
  is 16. The anchor is the voxel that a placement puts at its place.
- **Faces** are what one placement adds to its cell at level Full; **half** is
  the same at level Fine (`Piece.Quads`). Where two colours tie in a 6 cm cube,
  the one that comes first in the piece's own palette wins: to change which
  colour a half shows, change the order of the palette's lines.
- **Notes**: *solid* stops a body, and every other piece is passable; *sways*
  has voxels that move in the wind; *glows* has voxels lit by themselves.

`go test ./internal/detail -run TestTheFaceBudgetOfTheShippedPieces -v` prints
the size and the faces of every piece. To see pieces, draw a sheet:
`go test ./internal/detail -run TestThePiecesContactSheet -sheet /tmp/pieces.png -sheet-only barrel,bench`.
A change of a piece updates its row here in the same pull request.

| Place | Prefix | Pieces | Faces | Half |
|---|---|---|---|---|
| [First pieces and the first houses](#first-pieces-and-the-first-houses) | none, `house_` | 50 | 8,572 | 3,946 |
| [Timber houses](#timber-houses) | `hearthfolk_` | 160 | 21,939 | 17,163 |
| [Ward buildings](#ward-buildings) | `fourhalls_` | 56 | 6,667 | 5,674 |
| [The Keep's outside](#the-keeps-outside) | `keepext_` | 43 | 4,445 | 3,636 |
| [The Great Hall](#the-great-hall) | `great_hall_` | 178 | 20,886 | 16,301 |
| [The Hearthyard](#the-hearthyard) | `hearthyard_` | 95 | 9,104 | 5,840 |
| [Roads and bridges](#roads-and-bridges) | `road_` | 62 | 4,618 | 2,948 |
| [Trees and the forest](#trees-and-the-forest) | `trees_` | 44 | 2,471 | 2,026 |
| [Ground and water](#ground-and-water) | `ground_`, `shore_`, `fall_` | 34 | 2,122 | 1,469 |
| [Caverns](#caverns) | `caverns_` | 29 | 2,033 | 1,404 |
| [Dungeons and grounds](#dungeons-and-grounds) | `halls_` | 35 | 4,437 | 3,305 |
| [Life and light](#life-and-light) | `life_` | 60 | 4,322 | 2,639 |
| [Players' builds](#players-builds) | `builds_` | 9 | 545 | 334 |
| [Small things for players](#small-things-for-players) | `home_` | 24 | 4,126 | 2,669 |
| All | | 879 | 96,287 | 69,354 |

[Old names](#old-names) lists the pieces that were taken out, and what to use instead.

## First pieces and the first houses

Shared by every place, and the `house_` pieces of the recipe that wave 1 built.

| Piece | Size | Anchor | Faces | Half | Notes |
|---|---|---|---|---|---|
| `barrel` | 16 x 18 x 17 | 8, 0, 8 | 348 | 166 |  |
| `basket` | 12 x 14 x 10 | 6, 0, 5 | 324 | 132 |  |
| `bench` | 44 x 10 x 11 | 22, 0, 0 | 121 | 54 |  |
| `bird_house` | 12 x 17 x 12 | 5, 0, 0 | 114 | 87 |  |
| `broom` | 8 x 44 x 8 | 3, 0, 0 | 86 | 50 |  |
| `bucket` | 10 x 14 x 10 | 5, 0, 5 | 310 | 104 |  |
| `cat_sleeping` | 16 x 9 x 14 | 7, 0, 5 | 180 | 66 |  |
| `crate_loaves` | 20 x 12 x 15 | 10, 0, 7 | 413 | 96 |  |
| `door_leaf` | 28 x 58 x 5 | 0, 0, 1 | 395 | 123 |  |
| `door_mat` | 28 x 1 x 8 | 14, 0, 0 | 94 | 22 | solid |
| `fern` | 18 x 10 x 17 | 8, 0, 7 | 447 | 129 | sways |
| `flower_box_geranium` | 28 x 16 x 9 | 1, 3, 0 | 223 | 94 | sways |
| `flower_box_meadow` | 28 x 22 x 9 | 1, 3, 0 | 395 | 182 | sways |
| `flower_box_trailing` | 28 x 14 x 11 | 1, 4, 0 | 424 | 175 | sways |
| `hearth_signpost` | 28 x 43 x 6 | 13, 0, 2 | 130 | 58 |  |
| `house_bracket` | 4 x 14 x 14 | 0, 0, 0 | 22 | 18 |  |
| `house_chimney_cap` | 36 x 14 x 36 | 0, 0, 0 | 84 | 37 |  |
| `house_door_a` | 2 x 16 x 14 | 0, 0, 0 | 32 | 36 |  |
| `house_door_b` | 2 x 16 x 14 | 0, 0, 0 | 32 | 24 |  |
| `house_doorstep` | 16 x 2 x 12 | 0, 0, 0 | 13 | 14 | solid |
| `house_flowerbox_a` | 20 x 12 x 6 | 0, 0, 0 | 159 | 61 |  |
| `house_flowerbox_b` | 20 x 12 x 6 | 0, 0, 0 | 154 | 60 |  |
| `house_flowerbox_c` | 20 x 12 x 6 | 0, 0, 0 | 152 | 66 |  |
| `house_ivy_a` | 14 x 14 x 2 | 0, 0, 0 | 65 | 49 |  |
| `house_ivy_b` | 10 x 16 x 2 | 0, 0, 0 | 47 | 32 |  |
| `house_lantern` | 4 x 10 x 6 | 0, 0, 0 | 42 | 18 | glows |
| `house_shutter_blue` | 10 x 28 x 3 | 0, 0, 0 | 34 | 19 | solid |
| `house_shutter_green` | 10 x 28 x 3 | 0, 0, 0 | 34 | 19 | solid |
| `house_shutter_ochre` | 10 x 28 x 3 | 0, 0, 0 | 34 | 19 | solid |
| `house_shutter_red` | 10 x 28 x 3 | 0, 0, 0 | 34 | 19 | solid |
| `house_shutter_teal` | 10 x 28 x 3 | 0, 0, 0 | 34 | 19 | solid |
| `house_sign_a` | 2 x 18 x 16 | 0, 0, 0 | 84 | 56 |  |
| `house_sign_b` | 2 x 18 x 16 | 0, 0, 0 | 74 | 44 |  |
| `house_sign_c` | 2 x 18 x 16 | 0, 0, 0 | 104 | 48 |  |
| `house_sign_d` | 2 x 18 x 16 | 0, 0, 0 | 76 | 44 |  |
| `house_window_bars` | 12 x 28 x 1 | 0, 0, 0 | 30 | 30 | solid |
| `ivy_climb` | 13 x 47 x 3 | 5, 0, 0 | 329 | 195 | sways |
| `ivy_drape` | 36 x 16 x 3 | 18, 15, 0 | 351 | 183 | sways |
| `ivy_patch` | 21 x 20 x 3 | 9, 0, 0 | 262 | 146 | sways |
| `lantern_bracket` | 8 x 14 x 12 | 3, 12, 0 | 126 | 75 | glows |
| `log_pile` | 25 x 13 x 16 | 12, 0, 0 | 250 | 123 |  |
| `milk_cans` | 19 x 18 x 9 | 10, 0, 4 | 294 | 121 |  |
| `mushrooms` | 17 x 9 x 14 | 8, 0, 6 | 313 | 128 | sways |
| `shutter` | 6 x 30 x 1 | 0, 0, 0 | 54 | 26 | solid |
| `sign_anvil` | 4 x 25 x 31 | 1, 21, 0 | 220 | 129 | sways |
| `sign_bread` | 4 x 25 x 31 | 1, 21, 0 | 248 | 119 | sways |
| `sign_candle` | 4 x 25 x 31 | 1, 21, 0 | 220 | 117 | sways, glows |
| `sign_honey` | 4 x 25 x 31 | 1, 21, 0 | 238 | 155 | sways |
| `stepping_stone` | 14 x 2 x 12 | 7, 0, 6 | 82 | 18 | solid |
| `weather_vane` | 26 x 41 x 24 | 13, 0, 12 | 241 | 141 |  |

## Timber houses

The Keep's timber houses and who lives in them. What stands where is in
[The timber houses](timber-houses.md).

| Piece | Size | Anchor | Faces | Half | Notes |
|---|---|---|---|---|---|
| `hearthfolk_anvil` | 18 x 22 x 12 | 0, 0, 0 | 76 | 57 |  |
| `hearthfolk_arrowbin` | 18 x 34 x 16 | 0, 0, 0 | 389 | 267 |  |
| `hearthfolk_barge` | 16 x 40 x 4 | 0, 0, 0 | 58 | 58 |  |
| `hearthfolk_barrelgarden` | 60 x 24 x 18 | 0, 0, 0 | 356 | 347 | sways |
| `hearthfolk_barrelstack` | 56 x 48 x 18 | 0, 0, 0 | 369 | 297 |  |
| `hearthfolk_bed_cabbage` | 48 x 16 x 20 | 0, 0, 0 | 217 | 213 | sways |
| `hearthfolk_bed_daisy` | 48 x 16 x 20 | 0, 0, 0 | 270 | 225 | sways |
| `hearthfolk_bed_dye` | 48 x 16 x 20 | 0, 0, 0 | 241 | 170 | sways |
| `hearthfolk_bed_flax` | 48 x 16 x 20 | 0, 0, 0 | 238 | 180 | sways |
| `hearthfolk_bed_herb` | 48 x 16 x 20 | 0, 0, 0 | 230 | 198 | sways |
| `hearthfolk_bed_lavender` | 48 x 16 x 20 | 0, 0, 0 | 219 | 192 | sways |
| `hearthfolk_bed_marigold` | 48 x 16 x 20 | 0, 0, 0 | 243 | 150 | sways |
| `hearthfolk_bed_sunflower` | 48 x 46 x 20 | 0, 0, 0 | 296 | 286 | sways |
| `hearthfolk_bed_tulip` | 48 x 16 x 20 | 0, 0, 0 | 249 | 230 | sways |
| `hearthfolk_bed_wheat` | 48 x 16 x 20 | 0, 0, 0 | 277 | 237 | sways |
| `hearthfolk_beehat` | 16 x 12 x 12 | 0, 0, 0 | 44 | 28 |  |
| `hearthfolk_bees` | 20 x 16 x 12 | 0, 0, 0 | 70 | 30 |  |
| `hearthfolk_beltrail` | 24 x 30 x 4 | 0, 0, 0 | 132 | 65 |  |
| `hearthfolk_birdhouses` | 36 x 64 x 20 | 0, 0, 0 | 312 | 300 |  |
| `hearthfolk_bookstack` | 40 x 40 x 16 | 0, 0, 0 | 280 | 175 |  |
| `hearthfolk_bootrow` | 60 x 24 x 12 | 0, 0, 0 | 198 | 77 |  |
| `hearthfolk_bowrack` | 34 x 30 x 4 | 0, 0, 0 | 166 | 144 |  |
| `hearthfolk_box_daisy` | 26 x 20 x 8 | 0, 0, 0 | 266 | 131 | sways |
| `hearthfolk_box_herb` | 26 x 20 x 8 | 0, 0, 0 | 164 | 60 | sways |
| `hearthfolk_box_lavender` | 26 x 20 x 8 | 0, 0, 0 | 219 | 103 | sways |
| `hearthfolk_box_marigold` | 26 x 20 x 8 | 0, 0, 0 | 266 | 135 | sways |
| `hearthfolk_box_tulip` | 26 x 20 x 8 | 0, 0, 0 | 196 | 114 | sways |
| `hearthfolk_breadrack` | 44 x 40 x 12 | 0, 0, 0 | 332 | 274 |  |
| `hearthfolk_catbarrel` | 22 x 20 x 26 | 0, 0, 0 | 265 | 197 |  |
| `hearthfolk_coils` | 24 x 26 x 24 | 0, 0, 0 | 281 | 261 |  |
| `hearthfolk_cot` | 28 x 18 x 60 | 0, 0, 0 | 49 | 34 |  |
| `hearthfolk_diprack` | 44 x 40 x 14 | 0, 0, 0 | 315 | 208 |  |
| `hearthfolk_door_chalk` | 30 x 62 x 5 | 0, 0, 0 | 116 | 85 |  |
| `hearthfolk_door_madder` | 30 x 62 x 5 | 0, 0, 0 | 116 | 85 |  |
| `hearthfolk_door_moss` | 30 x 62 x 5 | 0, 0, 0 | 116 | 85 |  |
| `hearthfolk_door_oak` | 30 x 62 x 5 | 0, 0, 0 | 116 | 85 |  |
| `hearthfolk_door_plum` | 30 x 62 x 5 | 0, 0, 0 | 116 | 85 |  |
| `hearthfolk_door_teal` | 30 x 62 x 5 | 0, 0, 0 | 116 | 85 |  |
| `hearthfolk_door_weld` | 30 x 62 x 5 | 0, 0, 0 | 116 | 85 |  |
| `hearthfolk_door_woad` | 30 x 62 x 5 | 0, 0, 0 | 116 | 85 |  |
| `hearthfolk_dryingherbs` | 40 x 24 x 6 | 0, 0, 0 | 159 | 142 | sways |
| `hearthfolk_duckbath` | 26 x 16 x 26 | 0, 0, 0 | 192 | 121 |  |
| `hearthfolk_dyepots` | 44 x 16 x 14 | 0, 0, 0 | 195 | 174 |  |
| `hearthfolk_eave_slate_one` | 16 x 24 x 24 | 0, 0, 0 | 28 | 28 |  |
| `hearthfolk_eave_slate` | 48 x 24 x 24 | 0, 0, 0 | 66 | 66 |  |
| `hearthfolk_eave_tile_one` | 16 x 24 x 24 | 0, 0, 0 | 36 | 36 |  |
| `hearthfolk_eave_tile` | 48 x 24 x 24 | 0, 0, 0 | 78 | 78 |  |
| `hearthfolk_finial` | 8 x 30 x 8 | 0, 0, 0 | 26 | 26 |  |
| `hearthfolk_forge` | 34 x 34 x 6 | 0, 0, 0 | 87 | 74 | glows |
| `hearthfolk_gardenmill` | 40 x 60 x 24 | 0, 0, 0 | 328 | 321 | glows |
| `hearthfolk_giantboot` | 30 x 60 x 48 | 0, 0, 0 | 264 | 252 | sways |
| `hearthfolk_giantkey` | 62 x 18 x 8 | 0, 0, 0 | 123 | 114 |  |
| `hearthfolk_gift_candles` | 10 x 14 x 6 | 0, 0, 0 | 128 | 57 |  |
| `hearthfolk_gift_crate` | 16 x 12 x 14 | 0, 0, 0 | 136 | 72 |  |
| `hearthfolk_gift_honey` | 7 x 9 x 7 | 0, 0, 0 | 40 | 29 |  |
| `hearthfolk_gift_jug` | 8 x 12 x 8 | 0, 0, 0 | 59 | 32 |  |
| `hearthfolk_gift_loaf` | 14 x 8 x 10 | 0, 0, 0 | 78 | 37 |  |
| `hearthfolk_gift_pots` | 18 x 10 x 10 | 0, 0, 0 | 59 | 57 |  |
| `hearthfolk_gift_skeins` | 14 x 10 x 12 | 0, 0, 0 | 69 | 49 |  |
| `hearthfolk_gift_wax` | 12 x 8 x 8 | 0, 0, 0 | 30 | 14 |  |
| `hearthfolk_hoops` | 38 x 20 x 4 | 0, 0, 0 | 150 | 150 |  |
| `hearthfolk_kettle` | 30 x 30 x 5 | 0, 0, 0 | 129 | 95 | glows |
| `hearthfolk_keyrack` | 18 x 30 x 4 | 0, 0, 0 | 116 | 93 |  |
| `hearthfolk_kiln` | 36 x 40 x 30 | 0, 0, 0 | 142 | 110 | glows |
| `hearthfolk_ladder` | 14 x 64 x 12 | 0, 0, 0 | 122 | 120 |  |
| `hearthfolk_lamprack` | 44 x 34 x 10 | 0, 0, 0 | 310 | 246 | glows |
| `hearthfolk_leanshutter` | 12 x 32 x 8 | 0, 0, 0 | 68 | 40 |  |
| `hearthfolk_loom` | 40 x 44 x 20 | 0, 0, 0 | 223 | 122 |  |
| `hearthfolk_mouse` | 16 x 10 x 6 | 0, 0, 0 | 98 | 41 |  |
| `hearthfolk_mouse_bandaged` | 16 x 10 x 6 | 0, 0, 0 | 102 | 49 |  |
| `hearthfolk_mousestatue` | 24 x 38 x 22 | 0, 0, 0 | 164 | 149 |  |
| `hearthfolk_oven` | 32 x 30 x 5 | 0, 0, 0 | 88 | 58 | glows |
| `hearthfolk_pageline` | 48 x 20 x 3 | 0, 0, 0 | 270 | 120 | sways |
| `hearthfolk_panes_round` | 12 x 28 x 1 | 0, 0, 0 | 78 | 22 |  |
| `hearthfolk_picket` | 48 x 18 x 3 | 0, 0, 0 | 202 | 117 |  |
| `hearthfolk_plankstack` | 60 x 18 x 24 | 0, 0, 0 | 173 | 132 |  |
| `hearthfolk_potgarden` | 60 x 26 x 14 | 0, 0, 0 | 320 | 269 | sways |
| `hearthfolk_potshelf` | 48 x 44 x 12 | 0, 0, 0 | 382 | 299 |  |
| `hearthfolk_ridge_rope` | 16 x 10 x 16 | 0, 0, 0 | 153 | 153 |  |
| `hearthfolk_ridge_slate` | 16 x 10 x 16 | 0, 0, 0 | 34 | 34 |  |
| `hearthfolk_ridge_tile` | 16 x 10 x 16 | 0, 0, 0 | 34 | 34 |  |
| `hearthfolk_ridgepot` | 14 x 20 x 14 | 0, 0, 0 | 87 | 66 |  |
| `hearthfolk_roof_band` | 64 x 10 x 4 | 0, 0, 0 | 10 | 10 |  |
| `hearthfolk_roof_boards` | 48 x 34 x 20 | 0, 0, 0 | 218 | 218 |  |
| `hearthfolk_roof_chevron` | 56 x 40 x 24 | 0, 0, 0 | 110 | 110 |  |
| `hearthfolk_roof_comb` | 48 x 46 x 28 | 0, 0, 0 | 120 | 120 |  |
| `hearthfolk_roof_comb_full` | 40 x 34 x 20 | 0, 0, 0 | 56 | 56 |  |
| `hearthfolk_roof_course` | 64 x 10 x 4 | 0, 0, 0 | 10 | 10 |  |
| `hearthfolk_roof_flour` | 64 x 28 x 16 | 0, 0, 0 | 162 | 162 |  |
| `hearthfolk_roof_glaze` | 64 x 28 x 16 | 0, 0, 0 | 70 | 70 |  |
| `hearthfolk_roof_heart` | 48 x 46 x 28 | 0, 0, 0 | 98 | 98 |  |
| `hearthfolk_roof_hem` | 64 x 10 x 4 | 0, 0, 0 | 10 | 10 |  |
| `hearthfolk_roof_hoop` | 64 x 16 x 8 | 0, 0, 0 | 18 | 18 |  |
| `hearthfolk_roof_moss` | 64 x 28 x 16 | 0, 0, 0 | 118 | 118 |  |
| `hearthfolk_roof_patch` | 48 x 34 x 20 | 0, 0, 0 | 70 | 70 |  |
| `hearthfolk_roof_script` | 64 x 28 x 16 | 0, 0, 0 | 60 | 60 |  |
| `hearthfolk_roof_slate_a` | 48 x 28 x 16 | 0, 0, 0 | 64 | 64 |  |
| `hearthfolk_roof_slate_b` | 48 x 28 x 16 | 0, 0, 0 | 52 | 52 |  |
| `hearthfolk_roof_slate_c` | 48 x 28 x 16 | 0, 0, 0 | 56 | 56 |  |
| `hearthfolk_roof_slate_one` | 16 x 28 x 16 | 0, 0, 0 | 24 | 24 |  |
| `hearthfolk_roof_soot` | 32 x 34 x 20 | 0, 0, 0 | 105 | 105 |  |
| `hearthfolk_roof_spark` | 4 x 10 x 4 | 0, 0, 0 | 10 | 10 |  |
| `hearthfolk_roof_star` | 12 x 22 x 12 | 0, 0, 0 | 33 | 33 |  |
| `hearthfolk_roof_tile_a` | 48 x 28 x 16 | 0, 0, 0 | 75 | 75 |  |
| `hearthfolk_roof_tile_b` | 48 x 28 x 16 | 0, 0, 0 | 76 | 76 |  |
| `hearthfolk_roof_tile_c` | 48 x 28 x 16 | 0, 0, 0 | 78 | 78 |  |
| `hearthfolk_roof_tile_one` | 16 x 28 x 16 | 0, 0, 0 | 38 | 38 |  |
| `hearthfolk_roof_wax` | 48 x 40 x 24 | 0, 0, 0 | 166 | 166 |  |
| `hearthfolk_roof_weave` | 64 x 22 x 12 | 0, 0, 0 | 120 | 120 |  |
| `hearthfolk_ropewalk` | 48 x 30 x 8 | 0, 0, 0 | 186 | 138 |  |
| `hearthfolk_ropewalk_post` | 8 x 32 x 8 | 0, 0, 0 | 44 | 32 |  |
| `hearthfolk_roseclimb` | 20 x 64 x 6 | 0, 0, 0 | 314 | 181 | sways |
| `hearthfolk_rug` | 40 x 1 x 28 | 0, 0, 0 | 142 | 42 |  |
| `hearthfolk_sackhoist` | 14 x 62 x 26 | 0, 0, 0 | 82 | 75 |  |
| `hearthfolk_sawhorse` | 48 x 24 x 20 | 0, 0, 0 | 156 | 147 |  |
| `hearthfolk_shards` | 48 x 12 x 8 | 0, 0, 0 | 149 | 143 |  |
| `hearthfolk_sign_carpenter` | 5 x 34 x 34 | 0, 0, 0 | 274 | 201 | sways |
| `hearthfolk_sign_cooper` | 5 x 34 x 34 | 0, 0, 0 | 196 | 148 | sways |
| `hearthfolk_sign_fletcher` | 5 x 34 x 34 | 0, 0, 0 | 190 | 140 | sways |
| `hearthfolk_sign_gatekeeper` | 5 x 34 x 34 | 0, 0, 0 | 188 | 136 | sways |
| `hearthfolk_sign_healer` | 5 x 34 x 34 | 0, 0, 0 | 234 | 178 | sways |
| `hearthfolk_sign_herbalist` | 5 x 34 x 34 | 0, 0, 0 | 244 | 184 | sways |
| `hearthfolk_sign_lamplighter` | 5 x 34 x 34 | 0, 0, 0 | 192 | 144 | sways |
| `hearthfolk_sign_mason` | 5 x 34 x 34 | 0, 0, 0 | 184 | 142 | sways |
| `hearthfolk_sign_miller` | 5 x 34 x 34 | 0, 0, 0 | 158 | 122 | sways |
| `hearthfolk_sign_potter` | 5 x 34 x 34 | 0, 0, 0 | 240 | 179 | sways |
| `hearthfolk_sign_roper` | 5 x 34 x 34 | 0, 0, 0 | 190 | 152 | sways |
| `hearthfolk_sign_scribe` | 5 x 34 x 34 | 0, 0, 0 | 248 | 186 | sways |
| `hearthfolk_sign_tanner` | 5 x 34 x 34 | 0, 0, 0 | 138 | 102 | sways |
| `hearthfolk_sign_weaver` | 5 x 34 x 34 | 0, 0, 0 | 160 | 114 | sways |
| `hearthfolk_skeps` | 56 x 36 x 18 | 0, 0, 0 | 311 | 299 |  |
| `hearthfolk_still` | 26 x 30 x 18 | 0, 0, 0 | 155 | 157 | glows |
| `hearthfolk_stoneblocks` | 44 x 28 x 20 | 0, 0, 0 | 110 | 43 |  |
| `hearthfolk_stool` | 10 x 10 x 10 | 0, 0, 0 | 39 | 23 |  |
| `hearthfolk_swing_ropes` | 30 x 42 x 10 | 0, 0, 0 | 138 | 130 |  |
| `hearthfolk_swing_seat` | 30 x 42 x 10 | 0, 0, 0 | 158 | 152 | sways |
| `hearthfolk_table` | 34 x 18 x 18 | 0, 0, 0 | 53 | 44 |  |
| `hearthfolk_target` | 42 x 48 x 14 | 0, 0, 0 | 170 | 143 |  |
| `hearthfolk_tilestack` | 14 x 10 x 12 | 0, 0, 0 | 31 | 25 |  |
| `hearthfolk_toolrail` | 14 x 30 x 3 | 0, 0, 0 | 89 | 85 |  |
| `hearthfolk_trough` | 40 x 12 x 14 | 0, 0, 0 | 53 | 29 |  |
| `hearthfolk_verge_butter` | 16 x 64 x 2 | 0, 0, 0 | 34 | 34 |  |
| `hearthfolk_verge_cream` | 16 x 64 x 2 | 0, 0, 0 | 34 | 34 |  |
| `hearthfolk_verge_foot_a_butter` | 16 x 26 x 2 | 0, 0, 0 | 22 | 22 |  |
| `hearthfolk_verge_foot_a_cream` | 16 x 26 x 2 | 0, 0, 0 | 22 | 22 |  |
| `hearthfolk_verge_foot_a_mist` | 16 x 26 x 2 | 0, 0, 0 | 22 | 22 |  |
| `hearthfolk_verge_foot_a_rose` | 16 x 26 x 2 | 0, 0, 0 | 22 | 22 |  |
| `hearthfolk_verge_foot_a_sage` | 16 x 26 x 2 | 0, 0, 0 | 22 | 22 |  |
| `hearthfolk_verge_foot_b_butter` | 16 x 50 x 2 | 0, 0, 0 | 26 | 26 |  |
| `hearthfolk_verge_foot_b_cream` | 16 x 50 x 2 | 0, 0, 0 | 26 | 26 |  |
| `hearthfolk_verge_foot_b_mist` | 16 x 50 x 2 | 0, 0, 0 | 26 | 26 |  |
| `hearthfolk_verge_foot_b_rose` | 16 x 50 x 2 | 0, 0, 0 | 26 | 26 |  |
| `hearthfolk_verge_foot_b_sage` | 16 x 50 x 2 | 0, 0, 0 | 26 | 26 |  |
| `hearthfolk_verge_mist` | 16 x 64 x 2 | 0, 0, 0 | 34 | 34 |  |
| `hearthfolk_verge_rose` | 16 x 64 x 2 | 0, 0, 0 | 34 | 34 |  |
| `hearthfolk_verge_sage` | 16 x 64 x 2 | 0, 0, 0 | 34 | 34 |  |
| `hearthfolk_waitbench` | 42 x 20 x 14 | 0, 0, 0 | 90 | 92 |  |
| `hearthfolk_windowcandle` | 5 x 10 x 5 | 0, 0, 0 | 43 | 31 | glows |
| `hearthfolk_writingdesk` | 34 x 32 x 18 | 0, 0, 0 | 150 | 107 |  |
| `hearthfolk_yarnline` | 48 x 26 x 5 | 0, 0, 0 | 166 | 59 |  |

## Ward buildings

The four halls: barracks, armoury, library and chapel.

| Piece | Size | Anchor | Faces | Half | Notes |
|---|---|---|---|---|---|
| `fourhalls_armchair` | 28 x 32 x 26 | 14, 0, 0 | 86 | 80 |  |
| `fourhalls_bellcote` | 40 x 64 x 40 | 20, 0, 20 | 182 | 200 |  |
| `fourhalls_bellows` | 20 x 28 x 46 | 10, 0, 22 | 232 | 232 |  |
| `fourhalls_book_cart` | 35 x 27 x 21 | 17, 0, 0 | 112 | 133 |  |
| `fourhalls_book_ladder` | 18 x 56 x 6 | 9, 0, 0 | 60 | 48 |  |
| `fourhalls_book_stack` | 17 x 22 x 14 | 9, 0, 7 | 75 | 91 |  |
| `fourhalls_boots` | 31 x 24 x 22 | 16, 0, 6 | 68 | 69 |  |
| `fourhalls_bust_elder` | 52 x 40 x 26 | 26, 16, 10 | 208 | 191 | glows |
| `fourhalls_bust_scout` | 52 x 38 x 26 | 26, 16, 10 | 277 | 212 |  |
| `fourhalls_candle_rack` | 44 x 29 x 20 | 22, 0, 0 | 185 | 181 | glows |
| `fourhalls_card_table` | 28 x 30 x 28 | 14, 0, 14 | 110 | 124 | glows |
| `fourhalls_chain_hoist` | 16 x 62 x 16 | 8, 61, 8 | 97 | 67 |  |
| `fourhalls_chimney_cap` | 44 x 20 x 44 | 22, 0, 22 | 53 | 53 |  |
| `fourhalls_coal_heap` | 44 x 16 x 28 | 22, 0, 0 | 64 | 65 |  |
| `fourhalls_corbel` | 12 x 14 x 16 | 6, 13, 0 | 28 | 34 |  |
| `fourhalls_door_leaf` | 16 x 62 x 5 | 0, 0, 0 | 65 | 44 |  |
| `fourhalls_dormer` | 36 x 40 x 30 | 18, 0, 29 | 93 | 73 | glows |
| `fourhalls_duty_board` | 40 x 44 x 4 | 20, 22, 0 | 157 | 95 |  |
| `fourhalls_footlocker` | 28 x 18 x 16 | 14, 0, 0 | 91 | 55 |  |
| `fourhalls_giant_hammer` | 28 x 64 x 14 | 14, 0, 0 | 50 | 42 |  |
| `fourhalls_globe` | 28 x 40 x 23 | 14, 0, 11 | 102 | 80 |  |
| `fourhalls_grindstone` | 28 x 30 x 20 | 14, 0, 10 | 190 | 171 |  |
| `fourhalls_hammer_vane` | 30 x 35 x 4 | 15, 0, 2 | 32 | 26 |  |
| `fourhalls_hearth` | 46 x 55 x 12 | 23, 0, 0 | 120 | 133 | glows |
| `fourhalls_height_post` | 12 x 64 x 4 | 6, 0, 0 | 106 | 83 |  |
| `fourhalls_helm_planter` | 40 x 37 x 40 | 20, 0, 0 | 165 | 165 | sways |
| `fourhalls_helmet` | 20 x 30 x 20 | 10, 0, 10 | 71 | 60 |  |
| `fourhalls_ingots` | 24 x 12 x 14 | 12, 0, 7 | 47 | 20 |  |
| `fourhalls_keep_model` | 30 x 46 x 30 | 15, 0, 15 | 193 | 152 | glows |
| `fourhalls_offerings` | 44 x 18 x 12 | 22, 0, 0 | 265 | 197 | sways, glows |
| `fourhalls_open_book` | 34 x 6 x 18 | 17, 0, 9 | 97 | 45 |  |
| `fourhalls_orrery` | 44 x 54 x 44 | 22, 0, 22 | 333 | 333 | glows |
| `fourhalls_owl` | 10 x 15 x 10 | 5, 0, 5 | 78 | 53 |  |
| `fourhalls_pegs_cloaks` | 64 x 38 x 8 | 32, 36, 0 | 110 | 98 |  |
| `fourhalls_pew` | 48 x 24 x 18 | 24, 0, 0 | 50 | 38 |  |
| `fourhalls_practice_sword` | 12 x 49 x 4 | 6, 46, 0 | 24 | 22 |  |
| `fourhalls_quilt_green` | 36 x 18 x 64 | 2, 0, 2 | 244 | 126 |  |
| `fourhalls_quilt_plum` | 36 x 18 x 64 | 2, 0, 2 | 244 | 126 |  |
| `fourhalls_quilt_red` | 36 x 18 x 64 | 2, 0, 2 | 243 | 125 |  |
| `fourhalls_ribbons` | 48 x 42 x 48 | 24, 31, 24 | 326 | 330 | sways |
| `fourhalls_rope_ladder` | 16 x 64 x 3 | 8, 60, 0 | 166 | 138 |  |
| `fourhalls_shield_ember` | 24 x 24 x 5 | 12, 12, 0 | 99 | 81 |  |
| `fourhalls_shield_oak` | 24 x 24 x 5 | 12, 12, 0 | 96 | 84 |  |
| `fourhalls_shield_wave` | 24 x 24 x 4 | 12, 12, 0 | 114 | 82 |  |
| `fourhalls_sign_bell` | 4 x 28 x 30 | 1, 27, 0 | 70 | 68 | sways, glows |
| `fourhalls_sign_book` | 4 x 28 x 30 | 1, 27, 0 | 72 | 68 | sways |
| `fourhalls_sign_moon` | 4 x 28 x 30 | 1, 26, 0 | 128 | 92 | sways |
| `fourhalls_sign_shield` | 4 x 28 x 30 | 1, 26, 0 | 80 | 80 | sways |
| `fourhalls_sock_line` | 60 x 15 x 3 | 30, 14, 0 | 66 | 76 | sways |
| `fourhalls_spear` | 4 x 64 x 4 | 2, 60, 0 | 26 | 14 |  |
| `fourhalls_sword` | 16 x 56 x 4 | 8, 54, 0 | 35 | 32 |  |
| `fourhalls_tool_board` | 56 x 36 x 5 | 28, 18, 0 | 114 | 104 |  |
| `fourhalls_trough` | 52 x 21 x 16 | 26, 0, 0 | 158 | 187 | sways |
| `fourhalls_vane_sword` | 34 x 42 x 4 | 17, 0, 2 | 72 | 70 |  |
| `fourhalls_window_hood` | 20 x 6 x 4 | 10, 0, 0 | 25 | 14 |  |
| `fourhalls_window_sill` | 16 x 3 x 4 | 8, 2, 0 | 13 | 12 |  |

## The Keep's outside

Walls, towers, gates and roofs.

| Piece | Size | Anchor | Faces | Half | Notes |
|---|---|---|---|---|---|
| `keepext_badge_bee` | 40 x 40 x 2 | 20, 20, 0 | 147 | 124 |  |
| `keepext_badge_bell` | 40 x 40 x 2 | 20, 20, 0 | 129 | 104 |  |
| `keepext_badge_book` | 40 x 40 x 2 | 20, 20, 0 | 125 | 116 |  |
| `keepext_badge_fish` | 40 x 40 x 2 | 20, 20, 0 | 147 | 128 |  |
| `keepext_badge_hammer` | 40 x 40 x 2 | 20, 20, 0 | 112 | 90 |  |
| `keepext_badge_hare` | 40 x 40 x 2 | 20, 20, 0 | 156 | 130 |  |
| `keepext_badge_ladle` | 40 x 40 x 2 | 20, 20, 0 | 122 | 100 |  |
| `keepext_badge_leaf` | 40 x 40 x 2 | 20, 20, 0 | 144 | 132 |  |
| `keepext_badge_owl` | 40 x 40 x 2 | 20, 20, 0 | 149 | 140 |  |
| `keepext_badge_shield` | 40 x 40 x 2 | 20, 20, 0 | 147 | 120 |  |
| `keepext_badge_snail` | 40 x 40 x 2 | 20, 20, 0 | 162 | 150 |  |
| `keepext_badge_whale` | 40 x 40 x 2 | 20, 20, 0 | 151 | 132 |  |
| `keepext_bridge_lamp` | 16 x 40 x 16 | 8, 39, 8 | 151 | 105 | glows |
| `keepext_bun` | 8 x 6 x 6 | 4, 0, 2 | 22 | 22 |  |
| `keepext_cake_basket` | 16 x 20 x 12 | 8, 18, 4 | 59 | 59 |  |
| `keepext_chain` | 6 x 48 x 6 | 3, 47, 3 | 106 | 78 |  |
| `keepext_crest` | 32 x 14 x 4 | 0, 0, 2 | 54 | 54 |  |
| `keepext_dormer` | 40 x 48 x 40 | 20, 0, 0 | 180 | 171 | glows |
| `keepext_dormer_red` | 40 x 48 x 40 | 20, 0, 0 | 198 | 171 | glows |
| `keepext_finial` | 6 x 20 x 6 | 2, 0, 2 | 54 | 54 |  |
| `keepext_fork` | 14 x 40 x 4 | 6, 0, 0 | 70 | 70 |  |
| `keepext_geranium` | 20 x 22 x 14 | 10, 0, 0 | 114 | 109 | sways |
| `keepext_haunch` | 64 x 64 x 16 | 0, 63, 0 | 171 | 157 |  |
| `keepext_ivy_spray` | 16 x 18 x 4 | 8, 8, 0 | 62 | 62 | sways |
| `keepext_leaf` | 64 x 64 x 4 | 0, 0, 0 | 76 | 47 |  |
| `keepext_leaf_foot` | 64 x 64 x 4 | 0, 0, 0 | 98 | 52 |  |
| `keepext_leaf_foot_half` | 32 x 64 x 4 | 0, 0, 0 | 84 | 54 |  |
| `keepext_leaf_half` | 32 x 64 x 4 | 0, 0, 0 | 72 | 50 |  |
| `keepext_leaf_top` | 64 x 48 x 4 | 0, 0, 0 | 77 | 48 |  |
| `keepext_leaf_top_half` | 32 x 48 x 4 | 0, 0, 0 | 73 | 51 |  |
| `keepext_mop` | 14 x 38 x 12 | 7, 0, 0 | 94 | 62 |  |
| `keepext_mug` | 10 x 8 x 6 | 2, 0, 2 | 32 | 32 |  |
| `keepext_paint_tin` | 12 x 14 x 8 | 4, 0, 4 | 33 | 33 |  |
| `keepext_pennon_blue` | 30 x 56 x 3 | 0, 0, 0 | 91 | 54 | sways |
| `keepext_pennon_gold` | 30 x 56 x 3 | 0, 0, 0 | 91 | 54 | sways |
| `keepext_pennon_red` | 30 x 56 x 3 | 0, 0, 0 | 91 | 54 | sways |
| `keepext_ring` | 14 x 18 x 6 | 7, 16, 0 | 65 | 62 |  |
| `keepext_scarf_end` | 20 x 64 x 5 | 10, 63, 0 | 110 | 79 |  |
| `keepext_spyglass` | 12 x 40 x 26 | 6, 0, 12 | 119 | 103 |  |
| `keepext_tine` | 12 x 16 x 4 | 6, 0, 2 | 38 | 38 |  |
| `keepext_tooth` | 8 x 20 x 6 | 4, 19, 3 | 30 | 30 |  |
| `keepext_vane` | 28 x 40 x 6 | 5, 0, 2 | 120 | 104 |  |
| `keepext_wicket` | 26 x 56 x 6 | 0, 0, 0 | 119 | 51 | glows |

## The Great Hall

The hall, the rooms off it and the towers' rooms.

| Piece | Size | Anchor | Faces | Half | Notes |
|---|---|---|---|---|---|
| `great_hall_alcove_books` | 30 x 26 x 2 | 14, 0, 0 | 96 | 92 |  |
| `great_hall_alcove_jars` | 30 x 25 x 2 | 14, 0, 0 | 75 | 74 |  |
| `great_hall_alcove_tools` | 30 x 27 x 2 | 14, 0, 0 | 74 | 64 |  |
| `great_hall_apple` | 8 x 9 x 8 | 4, 0, 4 | 37 | 25 |  |
| `great_hall_bedroll` | 14 x 4 x 34 | 6, 0, 16 | 51 | 44 |  |
| `great_hall_bellows` | 16 x 41 x 10 | 8, 40, 4 | 108 | 106 |  |
| `great_hall_blanket_fort` | 48 x 40 x 29 | 24, 39, 14 | 132 | 129 | glows |
| `great_hall_blanket_knit` | 31 x 41 x 18 | 15, 39, 13 | 126 | 116 |  |
| `great_hall_board_game` | 40 x 6 x 34 | 17, 0, 17 | 210 | 184 |  |
| `great_hall_book_glow` | 6 x 13 x 11 | 2, 0, 0 | 30 | 25 | glows |
| `great_hall_book_open` | 36 x 4 x 30 | 18, 0, 14 | 74 | 32 |  |
| `great_hall_book_small` | 8 x 3 x 12 | 4, 0, 6 | 24 | 17 |  |
| `great_hall_boots_small` | 8 x 8 x 7 | 4, 0, 2 | 44 | 38 |  |
| `great_hall_bowl_stack` | 18 x 15 x 18 | 8, 0, 8 | 190 | 117 |  |
| `great_hall_bread_board` | 40 x 3 x 20 | 20, 0, 10 | 69 | 55 |  |
| `great_hall_bread_slice` | 14 x 14 x 3 | 6, 0, 1 | 34 | 18 |  |
| `great_hall_bun_heap` | 19 x 12 x 19 | 8, 0, 8 | 205 | 96 |  |
| `great_hall_button_giant` | 20 x 20 x 3 | 10, 0, 0 | 84 | 50 |  |
| `great_hall_cake_bell` | 30 x 30 x 30 | 14, 0, 14 | 167 | 166 | glows |
| `great_hall_cake_tier` | 30 x 35 x 30 | 14, 0, 14 | 269 | 207 |  |
| `great_hall_candle_stub_a` | 7 x 9 x 7 | 2, 0, 2 | 74 | 48 | glows |
| `great_hall_candle_stub_b` | 7 x 13 x 7 | 2, 0, 2 | 76 | 53 | glows |
| `great_hall_candle_stub_c` | 7 x 17 x 7 | 2, 0, 2 | 76 | 53 | glows |
| `great_hall_carpet_fringe` | 4 x 1 x 16 | 2, 0, 8 | 30 | 10 |  |
| `great_hall_carrot_giant` | 63 x 14 x 14 | 30, 0, 6 | 114 | 120 |  |
| `great_hall_cheese_wedge` | 18 x 14 x 12 | 8, 0, 6 | 82 | 39 |  |
| `great_hall_cheese_wheel` | 32 x 14 x 32 | 16, 0, 16 | 149 | 30 |  |
| `great_hall_chime_giant` | 28 x 53 x 28 | 14, 52, 14 | 173 | 149 |  |
| `great_hall_cloak_giant` | 40 x 29 x 16 | 20, 26, 11 | 73 | 41 |  |
| `great_hall_clock_giant` | 26 x 36 x 18 | 12, 0, 8 | 140 | 136 |  |
| `great_hall_crane_pot` | 34 x 34 x 18 | 16, 33, 8 | 214 | 182 |  |
| `great_hall_crumb_trail` | 36 x 2 x 6 | 18, 0, 2 | 55 | 28 |  |
| `great_hall_crumbs` | 15 x 2 x 12 | 6, 0, 6 | 43 | 30 |  |
| `great_hall_cushion_giant_mustard` | 30 x 4 x 14 | 14, 0, 6 | 74 | 38 |  |
| `great_hall_cushion_giant_plum` | 30 x 4 x 14 | 14, 0, 6 | 74 | 38 |  |
| `great_hall_cushion_giant_red` | 30 x 4 x 14 | 14, 0, 6 | 74 | 38 |  |
| `great_hall_cushion_giant_teal` | 30 x 4 x 14 | 14, 0, 6 | 74 | 38 |  |
| `great_hall_cushion_heap` | 40 x 9 x 30 | 20, 0, 14 | 92 | 83 |  |
| `great_hall_dice_giant` | 10 x 10 x 10 | 4, 0, 4 | 45 | 6 |  |
| `great_hall_dove_box` | 24 x 24 x 12 | 12, 0, 0 | 83 | 53 |  |
| `great_hall_drawer_wall` | 50 x 50 x 16 | 24, 0, 0 | 299 | 299 |  |
| `great_hall_drum` | 26 x 25 x 27 | 12, 0, 12 | 171 | 157 |  |
| `great_hall_ear_muffs` | 18 x 17 x 7 | 8, 16, 2 | 100 | 82 |  |
| `great_hall_egg` | 15 x 18 x 15 | 6, 0, 6 | 98 | 79 |  |
| `great_hall_fire_dogs` | 32 x 16 x 22 | 16, 0, 10 | 116 | 56 |  |
| `great_hall_fork_giant` | 6 x 1 x 24 | 2, 0, 12 | 32 | 20 |  |
| `great_hall_fringe` | 64 x 9 x 1 | 32, 8, 0 | 54 | 54 |  |
| `great_hall_frog_china` | 12 x 10 x 14 | 6, 0, 6 | 98 | 59 |  |
| `great_hall_fruit_bowl` | 28 x 23 x 32 | 14, 6, 14 | 304 | 283 |  |
| `great_hall_gear_large` | 40 x 40 x 5 | 20, 0, 0 | 162 | 154 |  |
| `great_hall_gift_1` | 14 x 2 x 11 | 6, 0, 4 | 116 | 62 |  |
| `great_hall_gift_3` | 10 x 13 x 10 | 4, 0, 4 | 90 | 84 |  |
| `great_hall_gift_6` | 16 x 14 x 6 | 8, 0, 2 | 36 | 33 |  |
| `great_hall_gift_7` | 9 x 15 x 7 | 4, 0, 2 | 121 | 75 |  |
| `great_hall_gift_8` | 14 x 9 x 5 | 6, 0, 2 | 45 | 26 |  |
| `great_hall_ham` | 14 x 30 x 14 | 6, 29, 6 | 94 | 75 |  |
| `great_hall_hammock` | 64 x 31 x 22 | 32, 30, 10 | 275 | 271 |  |
| `great_hall_handbell_row` | 61 x 17 x 6 | 30, 16, 2 | 185 | 176 |  |
| `great_hall_hang_basket` | 25 x 40 x 26 | 12, 39, 12 | 237 | 228 | sways |
| `great_hall_hay_net` | 26 x 47 x 26 | 12, 46, 12 | 265 | 261 |  |
| `great_hall_hedgehog_asleep` | 22 x 12 x 18 | 10, 0, 8 | 169 | 125 |  |
| `great_hall_helmet_giant` | 21 x 24 x 22 | 10, 0, 10 | 110 | 90 |  |
| `great_hall_herb_bunch` | 12 x 26 x 10 | 6, 25, 4 | 85 | 78 | sways |
| `great_hall_honey_pot` | 16 x 26 x 18 | 8, 0, 8 | 133 | 85 |  |
| `great_hall_horseshoe_giant` | 24 x 26 x 3 | 12, 25, 1 | 77 | 42 |  |
| `great_hall_ingot_castle` | 32 x 28 x 11 | 16, 0, 4 | 124 | 75 |  |
| `great_hall_jar_firefly` | 8 x 11 x 8 | 4, 0, 4 | 75 | 36 | glows |
| `great_hall_jar_herbs` | 14 x 16 x 16 | 6, 0, 8 | 94 | 60 |  |
| `great_hall_jar_row_a` | 46 x 12 x 7 | 22, 0, 2 | 108 | 108 |  |
| `great_hall_jar_row_b` | 46 x 12 x 7 | 22, 0, 2 | 108 | 108 |  |
| `great_hall_jug` | 18 x 20 x 15 | 8, 0, 6 | 144 | 81 |  |
| `great_hall_key_board` | 50 x 40 x 6 | 24, 0, 0 | 285 | 285 |  |
| `great_hall_kite` | 30 x 47 x 2 | 14, 46, 1 | 157 | 138 |  |
| `great_hall_knife_giant` | 3 x 3 x 24 | 1, 0, 12 | 29 | 10 |  |
| `great_hall_ladle_and_sword` | 44 x 46 x 8 | 22, 0, 0 | 304 | 300 |  |
| `great_hall_ladle_giant` | 8 x 7 x 30 | 4, 0, 14 | 69 | 35 |  |
| `great_hall_lamp_small` | 8 x 12 x 8 | 4, 0, 4 | 54 | 30 | glows |
| `great_hall_lantern_paper` | 14 x 21 x 14 | 6, 20, 6 | 210 | 138 | glows |
| `great_hall_larder_shelf` | 48 x 40 x 14 | 24, 0, 0 | 78 | 78 |  |
| `great_hall_larder_sign_1` | 20 x 20 x 2 | 10, 0, 0 | 54 | 44 |  |
| `great_hall_larder_sign_10` | 20 x 20 x 2 | 10, 0, 0 | 76 | 58 |  |
| `great_hall_larder_sign_11` | 20 x 20 x 2 | 10, 0, 0 | 88 | 60 |  |
| `great_hall_larder_sign_12` | 20 x 20 x 2 | 10, 0, 0 | 107 | 78 |  |
| `great_hall_larder_sign_13` | 20 x 20 x 2 | 10, 0, 0 | 96 | 64 |  |
| `great_hall_larder_sign_14` | 20 x 20 x 2 | 10, 0, 0 | 65 | 42 |  |
| `great_hall_larder_sign_15` | 20 x 20 x 2 | 10, 0, 0 | 70 | 60 |  |
| `great_hall_larder_sign_16` | 20 x 20 x 2 | 10, 0, 0 | 79 | 62 |  |
| `great_hall_larder_sign_2` | 20 x 20 x 2 | 10, 0, 0 | 68 | 58 |  |
| `great_hall_larder_sign_3` | 20 x 20 x 2 | 10, 0, 0 | 93 | 60 |  |
| `great_hall_larder_sign_4` | 20 x 20 x 2 | 10, 0, 0 | 83 | 66 |  |
| `great_hall_larder_sign_5` | 20 x 20 x 2 | 10, 0, 0 | 90 | 64 |  |
| `great_hall_larder_sign_6` | 20 x 20 x 2 | 10, 0, 0 | 72 | 58 |  |
| `great_hall_larder_sign_7` | 20 x 20 x 2 | 10, 0, 0 | 74 | 54 |  |
| `great_hall_larder_sign_8` | 20 x 20 x 2 | 10, 0, 0 | 90 | 62 |  |
| `great_hall_larder_sign_9` | 20 x 20 x 2 | 10, 0, 0 | 58 | 50 |  |
| `great_hall_letter` | 22 x 2 x 14 | 10, 0, 6 | 58 | 6 |  |
| `great_hall_letter_blocks` | 29 x 26 x 14 | 14, 0, 6 | 127 | 48 |  |
| `great_hall_loaf_giant` | 40 x 16 x 18 | 20, 0, 8 | 162 | 85 |  |
| `great_hall_loaf_plait` | 36 x 12 x 14 | 18, 0, 6 | 254 | 162 |  |
| `great_hall_log_burning` | 41 x 11 x 8 | 20, 0, 4 | 116 | 90 | glows |
| `great_hall_lost_things` | 40 x 13 x 19 | 20, 0, 8 | 81 | 89 |  |
| `great_hall_lute` | 20 x 50 x 7 | 10, 0, 0 | 122 | 82 |  |
| `great_hall_mask_string` | 60 x 20 x 3 | 30, 19, 1 | 197 | 144 |  |
| `great_hall_model_ship` | 60 x 48 x 13 | 30, 47, 6 | 160 | 152 | glows |
| `great_hall_mouse_door_1` | 16 x 14 x 5 | 8, 0, 0 | 88 | 39 | glows |
| `great_hall_mouse_door_10` | 15 x 14 x 5 | 8, 0, 0 | 95 | 38 | glows |
| `great_hall_mouse_door_11` | 16 x 14 x 5 | 8, 0, 0 | 83 | 40 | glows |
| `great_hall_mouse_door_12` | 16 x 14 x 5 | 8, 0, 0 | 93 | 54 | glows |
| `great_hall_mouse_door_13` | 16 x 14 x 5 | 8, 0, 0 | 93 | 42 | glows |
| `great_hall_mouse_door_14` | 16 x 14 x 5 | 8, 0, 0 | 84 | 40 | glows |
| `great_hall_mouse_door_15` | 16 x 14 x 5 | 8, 0, 0 | 107 | 47 | glows |
| `great_hall_mouse_door_16` | 16 x 14 x 5 | 8, 0, 0 | 81 | 34 | glows |
| `great_hall_mouse_door_17` | 15 x 14 x 5 | 8, 0, 0 | 81 | 36 | glows |
| `great_hall_mouse_door_18` | 16 x 14 x 5 | 8, 0, 0 | 79 | 46 | glows |
| `great_hall_mouse_door_19` | 15 x 14 x 5 | 8, 0, 0 | 73 | 42 | glows |
| `great_hall_mouse_door_2` | 16 x 14 x 5 | 8, 0, 0 | 74 | 49 | glows |
| `great_hall_mouse_door_20` | 16 x 14 x 5 | 8, 0, 0 | 96 | 48 | glows |
| `great_hall_mouse_door_3` | 16 x 14 x 5 | 8, 0, 0 | 109 | 40 | glows |
| `great_hall_mouse_door_4` | 16 x 14 x 5 | 8, 0, 0 | 86 | 39 | glows |
| `great_hall_mouse_door_5` | 16 x 14 x 5 | 8, 0, 0 | 79 | 40 | glows |
| `great_hall_mouse_door_6` | 16 x 14 x 5 | 8, 0, 0 | 85 | 39 | glows |
| `great_hall_mouse_door_7` | 16 x 14 x 5 | 8, 0, 0 | 89 | 43 | glows |
| `great_hall_mouse_door_8` | 16 x 14 x 5 | 8, 0, 0 | 85 | 49 | glows |
| `great_hall_mouse_door_9` | 16 x 14 x 5 | 8, 0, 0 | 91 | 47 | glows |
| `great_hall_mug_giant` | 20 x 20 x 17 | 10, 0, 8 | 155 | 84 |  |
| `great_hall_mushroom` | 24 x 19 x 21 | 12, 0, 10 | 144 | 126 |  |
| `great_hall_napkin` | 20 x 2 x 16 | 10, 0, 8 | 42 | 6 |  |
| `great_hall_nut_heap` | 22 x 9 x 19 | 10, 0, 8 | 232 | 162 |  |
| `great_hall_onion_string` | 18 x 51 x 8 | 8, 50, 4 | 228 | 216 |  |
| `great_hall_pan_rack` | 64 x 44 x 19 | 32, 43, 8 | 214 | 228 |  |
| `great_hall_paper_star` | 14 x 19 x 2 | 6, 18, 1 | 72 | 71 | glows |
| `great_hall_pear` | 8 x 13 x 8 | 4, 0, 4 | 61 | 37 |  |
| `great_hall_pendulum` | 12 x 59 x 5 | 6, 58, 2 | 55 | 36 |  |
| `great_hall_pie_cut` | 28 x 8 x 28 | 14, 0, 14 | 198 | 109 |  |
| `great_hall_pie_small` | 14 x 8 x 14 | 6, 0, 6 | 76 | 50 |  |
| `great_hall_pie_tower` | 28 x 28 x 28 | 14, 0, 14 | 238 | 218 |  |
| `great_hall_plane_giant` | 40 x 16 x 12 | 20, 0, 6 | 86 | 67 |  |
| `great_hall_planet_mobile` | 62 x 36 x 56 | 30, 35, 28 | 269 | 264 | glows |
| `great_hall_plate_giant` | 18 x 2 x 18 | 8, 0, 8 | 66 | 58 |  |
| `great_hall_plate_shelf` | 48 x 19 x 10 | 24, 0, 0 | 164 | 150 |  |
| `great_hall_pumpkin` | 26 x 22 x 27 | 12, 0, 12 | 170 | 133 |  |
| `great_hall_puppet_theatre` | 48 x 48 x 16 | 24, 0, 8 | 230 | 188 |  |
| `great_hall_quill_giant` | 17 x 42 x 16 | 8, 0, 8 | 110 | 92 |  |
| `great_hall_rag_bear` | 16 x 22 x 15 | 8, 0, 6 | 177 | 134 |  |
| `great_hall_rag_mouse` | 7 x 9 x 6 | 2, 0, 2 | 77 | 35 |  |
| `great_hall_rod_long` | 64 x 6 x 4 | 32, 0, 0 | 118 | 90 |  |
| `great_hall_rope_long` | 2 x 64 x 2 | 0, 63, 0 | 18 | 18 |  |
| `great_hall_rug_hearth` | 64 x 1 x 46 | 32, 0, 22 | 136 | 132 |  |
| `great_hall_runner_drop_mustard` | 64 x 22 x 1 | 32, 21, 0 | 154 | 170 |  |
| `great_hall_runner_drop_plum` | 64 x 22 x 1 | 32, 21, 0 | 154 | 170 |  |
| `great_hall_runner_drop_red` | 64 x 22 x 1 | 32, 21, 0 | 154 | 170 |  |
| `great_hall_runner_drop_teal` | 64 x 22 x 1 | 32, 21, 0 | 154 | 170 |  |
| `great_hall_saw_giant` | 62 x 18 x 2 | 30, 0, 0 | 131 | 121 |  |
| `great_hall_sled` | 23 x 14 x 48 | 10, 0, 24 | 100 | 97 |  |
| `great_hall_soup_pot` | 36 x 20 x 32 | 18, 0, 16 | 299 | 172 |  |
| `great_hall_spectacles` | 21 x 2 x 17 | 10, 0, 8 | 72 | 54 |  |
| `great_hall_spinning_top` | 18 x 22 x 18 | 8, 0, 8 | 132 | 150 |  |
| `great_hall_spoon_giant` | 6 x 2 x 27 | 2, 0, 12 | 34 | 20 |  |
| `great_hall_throne_tassel` | 8 x 40 x 4 | 4, 39, 0 | 45 | 21 |  |
| `great_hall_toy_horse` | 26 x 26 x 9 | 12, 0, 4 | 138 | 79 |  |
| `great_hall_toy_keep` | 40 x 46 x 16 | 20, 0, 8 | 432 | 305 | glows |
| `great_hall_tray_fruit` | 44 x 10 x 24 | 22, 0, 12 | 155 | 110 |  |
| `great_hall_truss_brace` | 10 x 40 x 40 | 5, 39, 0 | 116 | 116 |  |
| `great_hall_turnip` | 20 x 24 x 20 | 10, 0, 10 | 129 | 157 |  |
| `great_hall_umbrella_giant` | 40 x 48 x 40 | 20, 47, 20 | 218 | 266 |  |
| `great_hall_wash_line` | 64 x 40 x 4 | 32, 39, 2 | 185 | 98 |  |
| `great_hall_wax_drip` | 6 x 12 x 6 | 2, 11, 2 | 20 | 12 |  |
| `great_hall_wool_ball` | 20 x 13 x 16 | 10, 0, 8 | 103 | 94 |  |
| `great_hall_yarn_heap` | 30 x 40 x 32 | 14, 0, 16 | 326 | 326 |  |
| `great_hall_yarn_skein_blue` | 12 x 29 x 4 | 6, 28, 2 | 87 | 85 |  |
| `great_hall_yarn_skein_green` | 12 x 29 x 4 | 6, 28, 2 | 87 | 85 |  |
| `great_hall_yarn_skein_lime` | 12 x 29 x 4 | 6, 28, 2 | 87 | 85 |  |
| `great_hall_yarn_skein_orange` | 12 x 29 x 4 | 6, 28, 2 | 87 | 85 |  |
| `great_hall_yarn_skein_pink` | 12 x 29 x 4 | 6, 28, 2 | 87 | 85 |  |
| `great_hall_yarn_skein_plum` | 12 x 29 x 4 | 6, 28, 2 | 87 | 85 |  |
| `great_hall_yarn_skein_red` | 12 x 29 x 4 | 6, 28, 2 | 87 | 85 |  |
| `great_hall_yarn_skein_teal` | 12 x 29 x 4 | 6, 28, 2 | 87 | 85 |  |
| `great_hall_yarn_skein_yellow` | 12 x 29 x 4 | 6, 28, 2 | 87 | 85 |  |

## The Hearthyard

The fountain, the market stalls and the gardens.

| Piece | Size | Anchor | Faces | Half | Notes |
|---|---|---|---|---|---|
| `hearthyard_acorns` | 24 x 16 x 16 | 12, 0, 8 | 181 | 152 | glows |
| `hearthyard_bench_book` | 20 x 3 x 12 | 10, 0, 6 | 76 | 35 |  |
| `hearthyard_bench_bun` | 20 x 7 x 12 | 10, 0, 6 | 120 | 94 |  |
| `hearthyard_bench_cushion` | 30 x 7 x 14 | 14, 0, 6 | 96 | 42 |  |
| `hearthyard_bench_sword` | 30 x 4 x 14 | 14, 0, 6 | 113 | 58 |  |
| `hearthyard_bird_blue` | 6 x 8 x 12 | 2, 0, 4 | 61 | 35 |  |
| `hearthyard_bird_red` | 6 x 8 x 12 | 2, 0, 4 | 61 | 35 |  |
| `hearthyard_blooms_gold` | 16 x 8 x 16 | 0, 0, 0 | 166 | 117 | sways |
| `hearthyard_blooms_red` | 16 x 8 x 16 | 0, 0, 0 | 166 | 117 | sways |
| `hearthyard_blooms_violet` | 16 x 8 x 16 | 0, 0, 0 | 138 | 105 | sways |
| `hearthyard_blooms_white` | 16 x 8 x 16 | 0, 0, 0 | 166 | 117 | sways |
| `hearthyard_board_eave` | 16 x 8 x 26 | 0, 0, 0 | 54 | 62 |  |
| `hearthyard_boat` | 14 x 9 x 7 | 6, 0, 2 | 48 | 32 |  |
| `hearthyard_bread_basket` | 14 x 20 x 12 | 6, 0, 6 | 133 | 52 |  |
| `hearthyard_buns` | 16 x 12 x 14 | 8, 0, 6 | 169 | 34 |  |
| `hearthyard_cabbages` | 24 x 8 x 14 | 12, 0, 6 | 105 | 74 |  |
| `hearthyard_candle_bundles` | 22 x 14 x 5 | 10, 0, 0 | 142 | 72 |  |
| `hearthyard_candle_row` | 24 x 14 x 8 | 12, 0, 4 | 114 | 69 | glows |
| `hearthyard_carrots` | 20 x 11 x 14 | 10, 0, 6 | 196 | 110 | sways |
| `hearthyard_coins_a` | 14 x 2 x 14 | 6, 0, 6 | 42 | 42 | glows |
| `hearthyard_coins_b` | 14 x 2 x 14 | 6, 0, 6 | 30 | 30 | glows |
| `hearthyard_comb_dish` | 14 x 5 x 12 | 6, 0, 6 | 80 | 22 |  |
| `hearthyard_coping_a` | 16 x 2 x 16 | 0, 0, 0 | 6 | 6 |  |
| `hearthyard_coping_b` | 16 x 2 x 16 | 0, 0, 0 | 6 | 6 |  |
| `hearthyard_coping_lip` | 16 x 4 x 2 | 0, 0, 0 | 11 | 10 |  |
| `hearthyard_ember_pot` | 14 x 24 x 14 | 6, 0, 6 | 158 | 118 | sways, glows |
| `hearthyard_ember_pot_small` | 10 x 16 x 10 | 4, 0, 4 | 101 | 74 | glows |
| `hearthyard_emblem_acorn` | 28 x 28 x 2 | 14, 0, 0 | 102 | 98 |  |
| `hearthyard_emblem_ember` | 28 x 28 x 2 | 14, 0, 0 | 142 | 138 | glows |
| `hearthyard_emblem_pane` | 28 x 28 x 2 | 14, 0, 0 | 96 | 92 |  |
| `hearthyard_emblem_turnip` | 28 x 28 x 2 | 14, 0, 0 | 96 | 92 |  |
| `hearthyard_flour_sack` | 14 x 18 x 12 | 6, 0, 6 | 80 | 45 |  |
| `hearthyard_frond` | 18 x 16 x 10 | 8, 0, 0 | 124 | 122 | sways |
| `hearthyard_glass_pane` | 20 x 26 x 6 | 10, 0, 0 | 116 | 86 |  |
| `hearthyard_herb_bunches` | 40 x 14 x 6 | 20, 0, 0 | 214 | 181 | sways |
| `hearthyard_herb_pots` | 24 x 14 x 10 | 12, 0, 4 | 115 | 78 | sways |
| `hearthyard_honey_crate` | 16 x 14 x 14 | 8, 0, 6 | 75 | 52 |  |
| `hearthyard_hung_lanterns` | 34 x 14 x 8 | 16, 0, 0 | 162 | 117 | glows |
| `hearthyard_lamp_basket_a` | 14 x 24 x 16 | 0, 0, 0 | 204 | 130 | sways |
| `hearthyard_lamp_basket_b` | 14 x 24 x 16 | 0, 0, 0 | 204 | 130 | sways |
| `hearthyard_lamp_cap` | 16 x 12 x 16 | 0, 0, 0 | 46 | 34 |  |
| `hearthyard_lantern_pair` | 20 x 13 x 9 | 10, 0, 4 | 112 | 96 | glows |
| `hearthyard_leaves` | 14 x 1 x 14 | 6, 0, 6 | 36 | 36 |  |
| `hearthyard_loaves` | 22 x 8 x 14 | 10, 0, 6 | 106 | 55 |  |
| `hearthyard_map` | 18 x 2 x 14 | 8, 0, 6 | 66 | 32 |  |
| `hearthyard_notice_flame` | 28 x 34 x 2 | 14, 0, 0 | 135 | 34 |  |
| `hearthyard_notice_leaf` | 28 x 34 x 2 | 14, 0, 0 | 162 | 48 |  |
| `hearthyard_notice_tower` | 28 x 34 x 2 | 14, 0, 0 | 138 | 38 |  |
| `hearthyard_owl_asleep` | 12 x 16 x 12 | 6, 0, 6 | 89 | 55 |  |
| `hearthyard_pack` | 14 x 18 x 12 | 6, 0, 6 | 95 | 63 |  |
| `hearthyard_paper_blank` | 14 x 15 x 1 | 6, 0, 0 | 14 | 6 |  |
| `hearthyard_paper_flower` | 14 x 15 x 1 | 6, 0, 0 | 74 | 30 |  |
| `hearthyard_paper_kite` | 14 x 15 x 1 | 6, 0, 0 | 82 | 20 |  |
| `hearthyard_paper_kitten` | 14 x 15 x 1 | 6, 0, 0 | 88 | 34 |  |
| `hearthyard_paper_map` | 14 x 15 x 1 | 6, 0, 0 | 92 | 20 |  |
| `hearthyard_paper_torn` | 14 x 15 x 1 | 6, 0, 0 | 46 | 14 |  |
| `hearthyard_pencil_crock` | 8 x 14 x 8 | 4, 0, 4 | 71 | 41 |  |
| `hearthyard_pennants_amber` | 40 x 8 x 1 | 0, 0, 0 | 110 | 70 | sways |
| `hearthyard_pennants_blue` | 40 x 8 x 1 | 0, 0, 0 | 110 | 70 | sways |
| `hearthyard_pennants_gold` | 40 x 8 x 1 | 0, 0, 0 | 110 | 70 | sways |
| `hearthyard_pennants_green` | 40 x 8 x 1 | 0, 0, 0 | 110 | 70 | sways |
| `hearthyard_petals` | 12 x 1 x 12 | 6, 0, 6 | 42 | 42 |  |
| `hearthyard_pie` | 14 x 6 x 14 | 6, 0, 6 | 114 | 77 |  |
| `hearthyard_pie_slice` | 8 x 4 x 8 | 4, 0, 4 | 46 | 24 |  |
| `hearthyard_pots` | 24 x 18 x 14 | 12, 0, 6 | 75 | 62 | sways |
| `hearthyard_puddle` | 24 x 1 x 16 | 12, 0, 8 | 38 | 38 |  |
| `hearthyard_pumpkin` | 16 x 13 x 16 | 8, 0, 8 | 118 | 86 |  |
| `hearthyard_rabbit_carrot` | 12 x 16 x 10 | 6, 0, 4 | 104 | 75 |  |
| `hearthyard_rail` | 40 x 4 x 3 | 0, 0, 0 | 6 | 6 |  |
| `hearthyard_ring_handle` | 12 x 14 x 4 | 6, 0, 0 | 32 | 31 |  |
| `hearthyard_ring_loaves` | 30 x 12 x 5 | 14, 0, 0 | 144 | 101 |  |
| `hearthyard_root` | 14 x 48 x 6 | 6, 0, 0 | 65 | 63 |  |
| `hearthyard_rope_coils` | 22 x 9 x 14 | 10, 0, 6 | 173 | 90 |  |
| `hearthyard_runnel` | 10 x 5 x 32 | 4, 0, 0 | 39 | 22 |  |
| `hearthyard_shop_carrot` | 14 x 14 x 2 | 6, 0, 0 | 94 | 34 |  |
| `hearthyard_shop_hive` | 14 x 14 x 2 | 6, 0, 0 | 66 | 36 |  |
| `hearthyard_shop_lantern` | 14 x 14 x 2 | 6, 0, 0 | 62 | 30 | glows |
| `hearthyard_shop_loaf` | 14 x 14 x 2 | 6, 0, 0 | 72 | 24 |  |
| `hearthyard_skep` | 16 x 16 x 16 | 8, 0, 8 | 162 | 114 |  |
| `hearthyard_spade_boots` | 24 x 40 x 10 | 12, 0, 4 | 78 | 52 |  |
| `hearthyard_spout_fall` | 4 x 30 x 4 | 2, 0, 0 | 38 | 13 |  |
| `hearthyard_spout_fish` | 20 x 20 x 12 | 10, 0, 0 | 120 | 114 |  |
| `hearthyard_spout_frog` | 16 x 14 x 10 | 8, 0, 0 | 64 | 31 |  |
| `hearthyard_spout_owl` | 16 x 18 x 10 | 8, 0, 0 | 109 | 76 |  |
| `hearthyard_spout_rabbit` | 16 x 22 x 10 | 8, 0, 0 | 67 | 49 |  |
| `hearthyard_step_stool` | 24 x 14 x 16 | 12, 0, 8 | 43 | 28 |  |
| `hearthyard_strap` | 12 x 10 x 1 | 6, 0, 0 | 20 | 20 |  |
| `hearthyard_straw` | 12 x 1 x 12 | 6, 0, 6 | 36 | 33 |  |
| `hearthyard_tent_rolls` | 24 x 12 x 12 | 12, 0, 6 | 136 | 35 |  |
| `hearthyard_tooth` | 12 x 6 x 12 | 6, 0, 6 | 22 | 22 |  |
| `hearthyard_towel` | 14 x 3 x 8 | 6, 0, 4 | 32 | 22 |  |
| `hearthyard_tuft` | 7 x 4 x 5 | 2, 0, 2 | 35 | 19 | sways |
| `hearthyard_turnip_crate` | 22 x 14 x 16 | 10, 0, 8 | 182 | 102 | sways |
| `hearthyard_watering_can` | 18 x 14 x 9 | 8, 0, 4 | 103 | 66 |  |
| `hearthyard_wheel` | 36 x 36 x 4 | 0, 0, 0 | 206 | 186 |  |

## Roads and bridges

Signposts, waymarks, lamps, bridges and what travellers leave.

| Piece | Size | Anchor | Faces | Half | Notes |
|---|---|---|---|---|---|
| `road_arm` | 36 x 16 x 2 | 0, 8, 0 | 44 | 44 |  |
| `road_arm_keep` | 32 x 9 x 2 | 0, 4, 0 | 60 | 26 |  |
| `road_arm_ring` | 24 x 7 x 2 | 0, 3, 0 | 38 | 24 |  |
| `road_arrow` | 7 x 5 x 1 | 4, 2, 0 | 24 | 10 |  |
| `road_barrow` | 28 x 16 x 14 | 13, 0, 7 | 135 | 81 |  |
| `road_bootjack` | 22 x 14 x 14 | 10, 0, 6 | 87 | 83 |  |
| `road_border` | 20 x 26 x 10 | 10, 0, 4 | 40 | 40 |  |
| `road_carved_01` | 16 x 16 x 2 | 8, 8, 0 | 107 | 54 |  |
| `road_carved_02` | 16 x 16 x 2 | 8, 8, 0 | 100 | 62 |  |
| `road_carved_03` | 16 x 16 x 2 | 8, 8, 0 | 88 | 40 |  |
| `road_carved_04` | 16 x 16 x 2 | 8, 8, 0 | 80 | 44 |  |
| `road_carved_05` | 16 x 16 x 2 | 8, 8, 0 | 90 | 48 |  |
| `road_carved_06` | 16 x 16 x 2 | 8, 8, 0 | 111 | 55 |  |
| `road_carved_07` | 16 x 16 x 2 | 8, 8, 0 | 100 | 64 |  |
| `road_carved_08` | 16 x 16 x 2 | 8, 8, 0 | 94 | 46 |  |
| `road_carved_09` | 16 x 16 x 2 | 8, 8, 0 | 68 | 42 |  |
| `road_carved_10` | 16 x 16 x 2 | 8, 8, 0 | 88 | 54 |  |
| `road_carved_11` | 16 x 16 x 2 | 8, 8, 0 | 98 | 48 |  |
| `road_carved_12` | 16 x 16 x 2 | 8, 8, 0 | 76 | 42 |  |
| `road_carved_13` | 16 x 16 x 2 | 8, 8, 0 | 103 | 62 |  |
| `road_carved_14` | 16 x 16 x 2 | 8, 8, 0 | 46 | 30 |  |
| `road_carved_15` | 16 x 16 x 2 | 8, 8, 0 | 58 | 32 |  |
| `road_carved_16` | 16 x 16 x 2 | 8, 8, 0 | 116 | 60 |  |
| `road_carved_17` | 16 x 16 x 2 | 8, 8, 0 | 76 | 44 |  |
| `road_carved_18` | 16 x 16 x 2 | 8, 8, 0 | 78 | 78 |  |
| `road_emberdot` | 2 x 2 x 1 | 0, 0, 0 | 6 | 6 | glows |
| `road_lamp` | 6 x 12 x 6 | 2, 11, 2 | 54 | 42 | glows |
| `road_mallet` | 4 x 16 x 8 | 2, 0, 4 | 22 | 18 |  |
| `road_newel` | 12 x 20 x 12 | 6, 0, 6 | 79 | 58 | glows |
| `road_pile` | 6 x 48 x 6 | 3, 34, 3 | 36 | 30 |  |
| `road_pile_rope` | 8 x 6 x 8 | 4, 2, 4 | 75 | 22 |  |
| `road_pinwheel` | 14 x 28 x 6 | 6, 0, 0 | 86 | 86 | sways |
| `road_planter` | 16 x 15 x 16 | 8, 0, 8 | 145 | 89 | sways |
| `road_post` | 10 x 56 x 10 | 5, 0, 5 | 60 | 69 |  |
| `road_ribbons_a` | 10 x 18 x 3 | 4, 16, 0 | 51 | 25 | sways |
| `road_ribbons_b` | 10 x 18 x 3 | 4, 16, 0 | 51 | 25 | sways |
| `road_ribbons_c` | 10 x 18 x 3 | 4, 16, 0 | 51 | 25 | sways |
| `road_ringstone` | 12 x 30 x 8 | 5, 0, 3 | 81 | 43 |  |
| `road_rod` | 40 x 26 x 2 | 0, 18, 0 | 64 | 37 |  |
| `road_roundel` | 20 x 20 x 2 | 10, 10, 0 | 54 | 54 |  |
| `road_settpile` | 18 x 11 x 14 | 9, 0, 7 | 51 | 63 |  |
| `road_sign_01` | 16 x 16 x 2 | 8, 8, 0 | 94 | 54 |  |
| `road_sign_02` | 16 x 16 x 2 | 8, 8, 0 | 94 | 66 |  |
| `road_sign_03` | 16 x 16 x 2 | 8, 8, 0 | 90 | 42 |  |
| `road_sign_04` | 16 x 16 x 2 | 8, 8, 0 | 77 | 51 |  |
| `road_sign_05` | 16 x 16 x 2 | 8, 8, 0 | 92 | 50 |  |
| `road_sign_06` | 16 x 16 x 2 | 8, 8, 0 | 105 | 57 |  |
| `road_sign_07` | 16 x 16 x 2 | 8, 8, 0 | 100 | 64 |  |
| `road_sign_08` | 16 x 16 x 2 | 8, 8, 0 | 80 | 48 |  |
| `road_sign_09` | 16 x 16 x 2 | 8, 8, 0 | 68 | 42 |  |
| `road_sign_10` | 16 x 16 x 2 | 8, 8, 0 | 100 | 66 |  |
| `road_sign_11` | 16 x 16 x 2 | 8, 8, 0 | 90 | 54 |  |
| `road_sign_12` | 16 x 16 x 2 | 8, 8, 0 | 68 | 42 |  |
| `road_sign_13` | 16 x 16 x 2 | 8, 8, 0 | 106 | 70 |  |
| `road_sign_14` | 16 x 16 x 2 | 8, 8, 0 | 46 | 30 |  |
| `road_sign_15` | 16 x 16 x 2 | 8, 8, 0 | 64 | 36 |  |
| `road_sign_16` | 16 x 16 x 2 | 8, 8, 0 | 94 | 60 |  |
| `road_sign_17` | 16 x 16 x 2 | 8, 8, 0 | 76 | 44 |  |
| `road_sign_18` | 16 x 16 x 2 | 8, 8, 0 | 78 | 78 |  |
| `road_tally` | 14 x 6 x 1 | 6, 2, 0 | 38 | 26 |  |
| `road_toe` | 16 x 2 x 2 | 0, 0, 0 | 14 | 14 |  |
| `road_trough` | 26 x 14 x 12 | 13, 0, 6 | 73 | 49 |  |

## Trees and the forest

Leaves, roots, and what grows and lives round a trunk.

| Piece | Size | Anchor | Faces | Half | Notes |
|---|---|---|---|---|---|
| `trees_acorns` | 6 x 3 x 5 | 3, 0, 2 | 28 | 22 |  |
| `trees_apples` | 8 x 10 x 8 | 4, 8, 4 | 70 | 52 | sways |
| `trees_basket` | 14 x 10 x 12 | 6, 0, 6 | 77 | 42 |  |
| `trees_bluebells` | 9 x 9 x 9 | 4, 0, 4 | 68 | 54 | sways |
| `trees_bough` | 4 x 16 x 16 | 2, 0, 0 | 24 | 24 |  |
| `trees_fallen_log` | 64 x 10 x 14 | 32, 0, 7 | 138 | 93 |  |
| `trees_fern` | 16 x 9 x 16 | 8, 0, 8 | 128 | 102 | sways |
| `trees_flare` | 16 x 8 x 4 | 8, 0, 0 | 23 | 23 |  |
| `trees_glowcaps` | 9 x 7 x 7 | 4, 0, 3 | 51 | 50 | glows |
| `trees_hang_beech` | 8 x 10 x 8 | 4, 8, 4 | 35 | 35 | sways |
| `trees_hang_lime` | 8 x 10 x 8 | 4, 8, 4 | 35 | 35 | sways |
| `trees_hang_oak` | 8 x 10 x 8 | 4, 8, 4 | 35 | 35 | sways |
| `trees_heart` | 9 x 8 x 1 | 4, 0, 0 | 50 | 28 |  |
| `trees_ladder` | 12 x 64 x 2 | 6, 0, 0 | 58 | 58 |  |
| `trees_lantern` | 10 x 16 x 10 | 5, 14, 5 | 58 | 58 | glows |
| `trees_lantern_jar` | 5 x 9 x 5 | 2, 8, 2 | 34 | 23 | glows |
| `trees_mouse_door` | 16 x 16 x 9 | 7, 0, 0 | 110 | 71 | glows |
| `trees_mouse_window` | 6 x 7 x 3 | 3, 0, 0 | 44 | 24 | glows |
| `trees_oak_door` | 20 x 36 x 3 | 9, 0, 0 | 179 | 94 | glows |
| `trees_root_a` | 7 x 11 x 15 | 3, 0, 0 | 55 | 38 |  |
| `trees_root_b` | 13 x 9 x 14 | 6, 0, 0 | 64 | 58 |  |
| `trees_root_bridge` | 28 x 16 x 28 | 14, 0, 14 | 267 | 267 |  |
| `trees_root_drop` | 8 x 20 x 6 | 4, 14, 0 | 47 | 47 |  |
| `trees_root_link` | 18 x 8 x 18 | 8, 0, 8 | 43 | 45 |  |
| `trees_rope` | 1 x 64 x 1 | 0, 63, 0 | 6 | 6 |  |
| `trees_rope_short` | 1 x 16 x 1 | 0, 15, 0 | 6 | 6 |  |
| `trees_sapling` | 12 x 20 x 10 | 4, 0, 4 | 82 | 82 | sways |
| `trees_shelf` | 9 x 12 x 5 | 4, 0, 0 | 42 | 38 |  |
| `trees_spray_a_beech` | 12 x 6 x 8 | 6, 2, 0 | 36 | 36 | sways |
| `trees_spray_a_lime` | 12 x 6 x 8 | 6, 2, 0 | 36 | 36 | sways |
| `trees_spray_a_oak` | 12 x 6 x 8 | 6, 2, 0 | 36 | 36 | sways |
| `trees_spray_b_beech` | 10 x 10 x 6 | 4, 6, 0 | 39 | 39 | sways |
| `trees_spray_b_lime` | 10 x 10 x 6 | 4, 6, 0 | 39 | 39 | sways |
| `trees_spray_b_oak` | 10 x 10 x 6 | 4, 6, 0 | 39 | 39 | sways |
| `trees_sprig_beech` | 10 x 8 x 6 | 4, 4, 0 | 13 | 13 | sways |
| `trees_sprig_lime` | 10 x 8 x 6 | 4, 4, 0 | 13 | 13 | sways |
| `trees_sprig_oak` | 10 x 8 x 6 | 4, 4, 0 | 13 | 13 | sways |
| `trees_stump` | 20 x 9 x 20 | 10, 0, 10 | 90 | 57 |  |
| `trees_swing` | 21 x 2 x 7 | 10, 0, 3 | 30 | 10 |  |
| `trees_toadstools` | 14 x 8 x 8 | 6, 0, 0 | 78 | 43 |  |
| `trees_tuft_beech` | 12 x 4 x 12 | 6, 0, 6 | 38 | 38 | sways |
| `trees_tuft_lime` | 12 x 4 x 12 | 6, 0, 6 | 38 | 38 | sways |
| `trees_tuft_oak` | 12 x 4 x 12 | 6, 0, 6 | 38 | 38 | sways |
| `trees_twigs` | 14 x 2 x 10 | 7, 0, 5 | 38 | 28 |  |

## Ground and water

Open ground (`ground_`), pond shores (`shore_`) and the waterfall (`fall_`).

| Piece | Size | Anchor | Faces | Half | Notes |
|---|---|---|---|---|---|
| `fall_cup` | 7 x 17 x 5 | 2, 16, 0 | 48 | 31 |  |
| `fall_moss_a` | 16 x 14 x 2 | 0, 13, 0 | 36 | 31 | sways |
| `fall_nest` | 14 x 5 x 12 | 7, 0, 6 | 63 | 49 |  |
| `fall_splitter` | 20 x 14 x 18 | 10, 4, 8 | 117 | 103 |  |
| `ground_bead` | 3 x 3 x 1 | 1, 1, 0 | 14 | 10 | glows |
| `ground_blades_a` | 16 x 6 x 1 | 0, 5, 0 | 33 | 37 | sways |
| `ground_blades_b` | 16 x 6 x 1 | 0, 5, 0 | 27 | 27 | sways |
| `ground_blades_c` | 16 x 8 x 2 | 0, 5, 0 | 30 | 22 | sways |
| `ground_roots_a` | 12 x 7 x 1 | 0, 6, 0 | 28 | 18 |  |
| `ground_roots_b` | 14 x 7 x 1 | 0, 6, 0 | 19 | 18 |  |
| `ground_shard` | 5 x 5 x 1 | 0, 0, 0 | 26 | 10 |  |
| `ground_snail` | 7 x 6 x 3 | 2, 0, 1 | 55 | 30 |  |
| `ground_stones` | 12 x 4 x 2 | 0, 0, 0 | 25 | 12 |  |
| `shore_boat` | 8 x 16 x 16 | 4, 0, 8 | 82 | 51 |  |
| `shore_creel` | 20 x 18 x 14 | 8, 0, 6 | 205 | 202 |  |
| `shore_dragonfly` | 14 x 4 x 16 | 6, 0, 6 | 110 | 18 |  |
| `shore_drift` | 34 x 7 x 9 | 17, 0, 4 | 50 | 38 |  |
| `shore_lily_a` | 10 x 1 x 10 | 5, 0, 5 | 28 | 26 |  |
| `shore_lily_b` | 26 x 1 x 22 | 13, 0, 11 | 82 | 62 |  |
| `shore_lily_pink` | 12 x 7 x 12 | 6, 0, 6 | 66 | 40 |  |
| `shore_lily_white` | 12 x 7 x 12 | 6, 0, 6 | 57 | 44 |  |
| `shore_marram_a` | 14 x 16 x 12 | 6, 0, 6 | 150 | 90 | sways |
| `shore_marram_b` | 12 x 11 x 10 | 6, 0, 4 | 102 | 54 | sways |
| `shore_reed_a` | 12 x 42 x 12 | 6, 0, 6 | 100 | 88 | sways |
| `shore_reed_b` | 10 x 34 x 10 | 5, 0, 5 | 59 | 49 | sways |
| `shore_reed_c` | 12 x 20 x 10 | 6, 0, 5 | 44 | 35 | sways |
| `shore_seat` | 14 x 8 x 14 | 7, 0, 7 | 82 | 34 |  |
| `shore_shells` | 12 x 3 x 10 | 6, 0, 5 | 51 | 25 |  |
| `shore_shoal_a` | 16 x 3 x 10 | 0, 2, 0 | 28 | 23 |  |
| `shore_shoal_b` | 16 x 3 x 12 | 0, 2, 0 | 29 | 33 |  |
| `shore_shoal_c` | 16 x 3 x 7 | 0, 2, 0 | 16 | 15 |  |
| `shore_stones_a` | 14 x 5 x 12 | 7, 0, 6 | 28 | 35 |  |
| `shore_weed_a` | 12 x 18 x 12 | 6, 0, 6 | 136 | 67 | sways |
| `shore_weed_b` | 12 x 9 x 12 | 6, 0, 6 | 96 | 42 | sways |

## Caverns

The caverns under the land, and what the lamplighter left there.

| Piece | Size | Anchor | Faces | Half | Notes |
|---|---|---|---|---|---|
| `caverns_boat` | 16 x 12 x 1 | 0, 0, 0 | 64 | 40 |  |
| `caverns_collar` | 16 x 4 x 16 | 8, 0, 8 | 86 | 62 | glows |
| `caverns_crumbs` | 14 x 3 x 14 | 7, 0, 7 | 48 | 45 | glows |
| `caverns_cup` | 12 x 5 x 12 | 6, 0, 6 | 42 | 38 |  |
| `caverns_drip_a` | 10 x 18 x 10 | 4, 16, 4 | 84 | 56 |  |
| `caverns_drip_b` | 8 x 12 x 8 | 4, 10, 4 | 67 | 39 |  |
| `caverns_drip_ember` | 10 x 16 x 10 | 4, 14, 4 | 69 | 44 | glows |
| `caverns_drip_twin` | 14 x 16 x 10 | 6, 14, 4 | 103 | 67 |  |
| `caverns_family` | 16 x 16 x 1 | 0, 0, 0 | 138 | 71 | glows |
| `caverns_hands` | 16 x 16 x 1 | 0, 0, 0 | 140 | 55 |  |
| `caverns_jar` | 8 x 15 x 8 | 4, 14, 4 | 54 | 50 | glows |
| `caverns_jar_arm` | 8 x 19 x 14 | 4, 18, 0 | 70 | 65 | glows |
| `caverns_kettle` | 16 x 14 x 16 | 8, 0, 8 | 99 | 75 | glows |
| `caverns_knee` | 3 x 16 x 16 | 1, 15, 0 | 38 | 43 |  |
| `caverns_oilcan` | 12 x 12 x 6 | 3, 0, 3 | 63 | 35 |  |
| `caverns_pebbles_a` | 14 x 4 x 12 | 6, 0, 6 | 31 | 30 |  |
| `caverns_pebbles_b` | 12 x 3 x 10 | 6, 0, 5 | 18 | 17 |  |
| `caverns_pup` | 8 x 15 x 8 | 4, 0, 4 | 51 | 55 | glows |
| `caverns_rail` | 16 x 32 x 2 | 0, 0, 0 | 55 | 55 |  |
| `caverns_satchel` | 10 x 11 x 5 | 5, 0, 0 | 49 | 34 |  |
| `caverns_snail` | 16 x 11 x 1 | 0, 0, 0 | 96 | 35 | glows |
| `caverns_straws` | 16 x 16 x 14 | 8, 14, 6 | 173 | 110 |  |
| `caverns_tip_a` | 12 x 14 x 12 | 6, 0, 6 | 53 | 44 | glows |
| `caverns_tip_b` | 10 x 10 x 10 | 4, 0, 4 | 33 | 33 | glows |
| `caverns_tip_c` | 12 x 12 x 8 | 6, 0, 4 | 57 | 30 | glows |
| `caverns_tip_dawn` | 12 x 14 x 12 | 6, 0, 6 | 53 | 44 | glows |
| `caverns_toe` | 48 x 6 x 12 | 0, 0, 6 | 71 | 54 |  |
| `caverns_wish_cup` | 8 x 7 x 8 | 4, 0, 4 | 64 | 36 | glows |
| `caverns_wish_cup_tipped` | 8 x 8 x 10 | 4, 0, 4 | 64 | 42 | glows |

## Dungeons and grounds

The dungeons' rooms and the training grounds. Most pieces here are thin: they hang on a wall beside a fight.

| Piece | Size | Anchor | Faces | Half | Notes |
|---|---|---|---|---|---|
| `halls_banner_blue` | 32 x 50 x 3 | 16, 0, 0 | 91 | 81 |  |
| `halls_basket` | 14 x 18 x 13 | 7, 17, 7 | 99 | 100 | sways |
| `halls_bird_box` | 14 x 19 x 8 | 7, 0, 0 | 44 | 38 |  |
| `halls_blossom_bud` | 8 x 8 x 3 | 4, 3, 0 | 43 | 28 | sways |
| `halls_blossom_full` | 12 x 12 x 3 | 6, 6, 0 | 60 | 49 | sways |
| `halls_blossom_half` | 10 x 9 x 3 | 4, 4, 0 | 58 | 37 | sways |
| `halls_boots` | 14 x 14 x 3 | 7, 0, 0 | 66 | 34 |  |
| `halls_burrow_door` | 22 x 24 x 3 | 10, 0, 0 | 117 | 117 | glows |
| `halls_burrow_window` | 14 x 16 x 3 | 7, 0, 0 | 65 | 49 | glows |
| `halls_cold_frame` | 26 x 13 x 16 | 13, 0, 8 | 567 | 217 |  |
| `halls_cold_frame_broken` | 26 x 13 x 16 | 13, 0, 8 | 373 | 149 |  |
| `halls_crest_cellar` | 24 x 18 x 3 | 12, 0, 0 | 67 | 43 |  |
| `halls_crest_garden` | 24 x 18 x 3 | 12, 0, 0 | 64 | 66 |  |
| `halls_crest_glasshouse` | 24 x 18 x 3 | 12, 0, 0 | 68 | 56 |  |
| `halls_crest_hollow` | 24 x 18 x 3 | 12, 0, 0 | 67 | 54 |  |
| `halls_glowcap` | 12 x 10 x 12 | 5, 0, 5 | 174 | 63 | glows |
| `halls_jar_shelf` | 32 x 18 x 3 | 16, 0, 0 | 110 | 82 |  |
| `halls_keeper_door` | 16 x 54 x 3 | 8, 0, 0 | 86 | 62 |  |
| `halls_mouse_bench` | 26 x 9 x 9 | 13, 0, 5 | 52 | 49 |  |
| `halls_mouse_cup` | 10 x 10 x 7 | 5, 0, 4 | 42 | 34 |  |
| `halls_pantry` | 28 x 22 x 3 | 14, 0, 0 | 143 | 130 |  |
| `halls_pegs` | 28 x 19 x 3 | 14, 0, 0 | 83 | 66 |  |
| `halls_pennant` | 3 x 30 x 18 | 1, 0, 0 | 35 | 37 | sways |
| `halls_pot_shelf` | 32 x 26 x 3 | 16, 0, 0 | 169 | 160 |  |
| `halls_rake_nook` | 15 x 48 x 4 | 8, 0, 0 | 59 | 42 |  |
| `halls_root_curl` | 30 x 30 x 3 | 14, 0, 0 | 123 | 115 |  |
| `halls_score_board` | 60 x 40 x 3 | 30, 0, 0 | 245 | 181 |  |
| `halls_seed_line` | 40 x 12 x 3 | 20, 0, 0 | 119 | 106 |  |
| `halls_shield_nook` | 16 x 36 x 3 | 8, 0, 0 | 115 | 93 |  |
| `halls_sword_rack` | 44 x 28 x 3 | 22, 0, 0 | 126 | 118 |  |
| `halls_tool_rack` | 32 x 33 x 2 | 16, 0, 0 | 106 | 88 |  |
| `halls_trellis` | 42 x 48 x 1 | 20, 0, 0 | 291 | 291 |  |
| `halls_vine` | 20 x 40 x 3 | 10, 8, 0 | 211 | 211 | sways |
| `halls_wall_mat` | 44 x 40 x 2 | 22, 0, 0 | 201 | 201 |  |
| `halls_water_nook` | 15 x 25 x 13 | 8, 0, 0 | 98 | 58 |  |

## Life and light

The client's own (`cmd/emberkeep/life.go`, [Signs of life](life.md)): no recipe
places them. The parts of a hen or a cat turn about their anchor. A
`life_wash_` piece hangs by the middle of its top row, and each of its rows
sways on its own.

| Piece | Size | Anchor | Faces | Half | Notes |
|---|---|---|---|---|---|
| `life_cat_biscuit_body` | 7 x 7 x 17 | 3, 0, 8 | 48 | 38 |  |
| `life_cat_biscuit_head` | 9 x 10 x 8 | 4, 0, 2 | 91 | 49 |  |
| `life_cat_biscuit_head_shut` | 9 x 10 x 8 | 4, 0, 2 | 89 | 49 |  |
| `life_cat_biscuit_leg` | 2 x 6 x 3 | 0, 5, 1 | 11 | 10 |  |
| `life_cat_biscuit_loaf` | 11 x 10 x 17 | 5, 0, 7 | 103 | 78 |  |
| `life_cat_biscuit_sit` | 9 x 11 x 14 | 4, 0, 6 | 88 | 58 |  |
| `life_cat_biscuit_tail` | 2 x 12 x 3 | 0, 0, 1 | 18 | 14 |  |
| `life_cat_grey_body` | 7 x 7 x 17 | 3, 0, 8 | 75 | 59 |  |
| `life_cat_grey_head` | 9 x 10 x 8 | 4, 0, 2 | 91 | 45 |  |
| `life_cat_grey_head_shut` | 9 x 10 x 8 | 4, 0, 2 | 85 | 44 |  |
| `life_cat_grey_leg` | 2 x 6 x 3 | 0, 5, 1 | 10 | 6 |  |
| `life_cat_grey_loaf` | 11 x 10 x 17 | 5, 0, 7 | 126 | 84 |  |
| `life_cat_grey_sit` | 9 x 11 x 14 | 4, 0, 6 | 86 | 54 |  |
| `life_cat_grey_tail` | 2 x 12 x 3 | 0, 0, 1 | 18 | 14 |  |
| `life_cat_moggy_body` | 7 x 7 x 17 | 3, 0, 8 | 22 | 22 |  |
| `life_cat_moggy_head` | 9 x 10 x 8 | 4, 0, 2 | 84 | 39 |  |
| `life_cat_moggy_head_shut` | 9 x 10 x 8 | 4, 0, 2 | 82 | 39 |  |
| `life_cat_moggy_leg` | 2 x 6 x 3 | 0, 5, 1 | 11 | 10 |  |
| `life_cat_moggy_loaf` | 11 x 10 x 17 | 5, 0, 7 | 80 | 64 |  |
| `life_cat_moggy_sit` | 9 x 11 x 14 | 4, 0, 6 | 66 | 46 |  |
| `life_cat_moggy_tail` | 2 x 12 x 3 | 0, 0, 1 | 18 | 14 |  |
| `life_chick` | 5 x 8 x 7 | 2, 0, 3 | 51 | 31 |  |
| `life_coop` | 40 x 42 x 32 | 19, 0, 16 | 307 | 229 | glows |
| `life_coop_ramp` | 12 x 10 x 26 | 6, 0, 0 | 88 | 72 |  |
| `life_hen_body_brown` | 9 x 10 x 14 | 4, 3, 6 | 57 | 52 |  |
| `life_hen_body_speckled` | 9 x 10 x 14 | 4, 3, 6 | 193 | 53 |  |
| `life_hen_body_white` | 9 x 10 x 14 | 4, 3, 6 | 57 | 52 |  |
| `life_hen_head_brown` | 5 x 9 x 7 | 2, 0, 1 | 60 | 26 |  |
| `life_hen_head_speckled` | 5 x 9 x 7 | 2, 0, 1 | 94 | 26 |  |
| `life_hen_head_white` | 5 x 9 x 7 | 2, 0, 1 | 60 | 26 |  |
| `life_hen_leg` | 3 x 4 x 3 | 1, 3, 0 | 19 | 6 |  |
| `life_plane` | 12 x 6 x 5 | 6, 0, 2 | 28 | 20 |  |
| `life_print_giant_foot` | 56 x 1 x 64 | 28, 0, 16 | 287 | 197 |  |
| `life_print_giant_toes` | 64 x 1 x 30 | 32, 0, 15 | 192 | 124 |  |
| `life_straw` | 40 x 1 x 40 | 20, 0, 20 | 490 | 298 |  |
| `life_trough` | 30 x 6 x 10 | 15, 0, 5 | 123 | 61 |  |
| `life_wash_apron` | 14 x 18 x 1 | 7, 17, 0 | 62 | 48 |  |
| `life_wash_apron_tiny` | 14 x 18 x 1 | 7, 17, 0 | 56 | 48 |  |
| `life_wash_hankie_chalk` | 8 x 8 x 1 | 4, 7, 0 | 14 | 14 |  |
| `life_wash_hankie_madder` | 8 x 8 x 1 | 4, 7, 0 | 14 | 6 |  |
| `life_wash_hankie_moss` | 8 x 8 x 1 | 4, 7, 0 | 14 | 6 |  |
| `life_wash_hankie_plum` | 8 x 8 x 1 | 4, 7, 0 | 14 | 6 |  |
| `life_wash_hankie_teal` | 8 x 8 x 1 | 4, 7, 0 | 14 | 6 |  |
| `life_wash_hankie_weld` | 8 x 8 x 1 | 4, 7, 0 | 14 | 6 |  |
| `life_wash_hankie_woad` | 8 x 8 x 1 | 4, 7, 0 | 14 | 6 |  |
| `life_wash_hat_cook` | 10 x 10 x 1 | 5, 9, 0 | 36 | 34 |  |
| `life_wash_jersey` | 22 x 16 x 1 | 11, 15, 0 | 44 | 38 |  |
| `life_wash_mouse_shirt` | 6 x 5 x 1 | 3, 4, 0 | 14 | 6 |  |
| `life_wash_mouse_sock` | 3 x 4 x 1 | 1, 3, 0 | 10 | 10 |  |
| `life_wash_mouse_trousers` | 4 x 5 x 1 | 2, 4, 0 | 14 | 6 |  |
| `life_wash_nightshirt` | 20 x 22 x 1 | 10, 21, 0 | 22 | 22 |  |
| `life_wash_overalls` | 14 x 28 x 1 | 7, 27, 0 | 56 | 46 |  |
| `life_wash_petticoat` | 20 x 14 x 1 | 10, 13, 0 | 44 | 36 |  |
| `life_wash_quilt` | 24 x 24 x 1 | 12, 23, 0 | 96 | 96 |  |
| `life_wash_sheet` | 28 x 28 x 1 | 14, 27, 0 | 22 | 22 |  |
| `life_wash_sock_cream` | 5 x 9 x 1 | 2, 8, 0 | 18 | 19 |  |
| `life_wash_sock_madder` | 5 x 9 x 1 | 2, 8, 0 | 18 | 19 |  |
| `life_wash_stocking` | 4 x 18 x 1 | 2, 17, 0 | 38 | 6 |  |
| `life_wash_towel` | 12 x 14 x 1 | 6, 13, 0 | 30 | 6 |  |
| `life_wash_veil` | 14 x 14 x 1 | 7, 13, 0 | 236 | 18 |  |

## Players' builds

The hearth of each plot, and the arms that hold a torch or a lantern hung by a
wall ([What players build with](player-builds.md)).

| Piece | Size | Anchor | Faces | Half | Notes |
|---|---|---|---|---|---|
| `builds_hearth_cushion_gold` | 12 x 3 x 12 | 6, 0, 6 | 36 | 24 |  |
| `builds_hearth_cushion_plum` | 12 x 3 x 12 | 6, 0, 6 | 36 | 24 |  |
| `builds_hearth_cushion_red` | 12 x 3 x 12 | 6, 0, 6 | 36 | 24 |  |
| `builds_hearth_cushion_teal` | 12 x 3 x 12 | 6, 0, 6 | 36 | 24 |  |
| `builds_hearth_kettle` | 12 x 38 x 42 | 6, 0, 36 | 99 | 78 |  |
| `builds_hearth_mugs` | 12 x 5 x 12 | 6, 0, 6 | 71 | 51 |  |
| `builds_hearth_woodpile` | 28 x 12 x 14 | 14, 0, 7 | 176 | 67 |  |
| `builds_lantern_arm` | 8 x 12 x 12 | 4, 0, 0 | 21 | 14 |  |
| `builds_torch_arm` | 8 x 8 x 12 | 4, 0, 0 | 34 | 28 |  |

## Small things for players

Drawn for what players put on their builds (`data/fittings`), where no other
piece was right. A player may also place pieces from the tables above:
`data/fittings/fittings.json` has the whole list
([Tooling](tooling.md), "fittings/fittings.json").

| Piece | Size | Anchor | Faces | Half | Notes |
|---|---|---|---|---|---|
| `home_armour_stand` | 25 x 50 x 19 | 12, 0, 9 | 329 | 247 |  |
| `home_bed_blue` | 24 x 24 x 46 | 12, 0, 0 | 163 | 144 |  |
| `home_bed_red` | 24 x 24 x 46 | 12, 0, 0 | 163 | 144 |  |
| `home_bookshelf` | 34 x 46 x 11 | 17, 0, 0 | 219 | 150 |  |
| `home_chair` | 13 x 26 x 13 | 6, 0, 0 | 106 | 79 |  |
| `home_curtains_blue` | 38 x 36 x 4 | 19, 33, 0 | 164 | 104 | sways |
| `home_curtains_red` | 38 x 36 x 4 | 19, 33, 0 | 164 | 104 | sways |
| `home_fairy_lights` | 64 x 11 x 3 | 32, 10, 0 | 257 | 160 | glows |
| `home_letter_box` | 14 x 34 x 16 | 7, 0, 8 | 84 | 61 |  |
| `home_pot_blue` | 12 x 19 x 12 | 6, 0, 6 | 150 | 95 | sways |
| `home_pot_green` | 12 x 19 x 12 | 6, 0, 6 | 150 | 95 | sways |
| `home_pot_orange` | 12 x 19 x 12 | 6, 0, 6 | 150 | 95 | sways |
| `home_pot_pink` | 12 x 19 x 12 | 6, 0, 6 | 150 | 95 | sways |
| `home_pot_purple` | 12 x 19 x 12 | 6, 0, 6 | 150 | 95 | sways |
| `home_pot_red` | 12 x 19 x 12 | 6, 0, 6 | 150 | 95 | sways |
| `home_pot_white` | 12 x 19 x 12 | 6, 0, 6 | 150 | 95 | sways |
| `home_pot_yellow` | 12 x 19 x 12 | 6, 0, 6 | 150 | 95 | sways |
| `home_puppy` | 14 x 20 x 17 | 7, 0, 8 | 149 | 93 |  |
| `home_sign_heart` | 17 x 21 x 3 | 8, 10, 0 | 140 | 58 |  |
| `home_sign_paw` | 17 x 21 x 3 | 8, 10, 0 | 129 | 55 |  |
| `home_sign_star` | 17 x 21 x 3 | 8, 10, 0 | 124 | 57 |  |
| `home_sign_welcome` | 39 x 17 x 3 | 19, 8, 0 | 243 | 131 |  |
| `home_toy_box` | 28 x 28 x 19 | 14, 0, 0 | 192 | 124 |  |
| `home_toy_dragon` | 22 x 24 x 19 | 11, 0, 9 | 300 | 198 |  |

## Old names

These 48 pieces were drawn for one place and taken out, because another place's
piece shows the same thing. The specs of the places (kept outside this
repository) may still say the old name. A recipe uses the name on the right.
The replacement's size and anchor are usually different: take them from the
tables above, not from the spec. `great_hall_flame_low` went too, with no piece in
its place: a fire's flames move now ([Signs of life](life.md)).

| Old name | Use instead | What to know |
|---|---|---|
| `hearthfolk_panes_diamond` | `house_window_bars` |  |
| `hearthfolk_gift_sack` | `hearthyard_flour_sack` |  |
| `hearthfolk_gift_rope` | `hearthyard_rope_coils` | Larger: leave more room |
| `fourhalls_stool` | `hearthfolk_stool` |  |
| `fourhalls_mobile` | `great_hall_planet_mobile` |  |
| `fourhalls_quill` | `great_hall_quill_giant` | Larger: check that it fits beside the open book |
| `fourhalls_washing` | `great_hall_wash_line` |  |
| `keepext_kite` | `great_hall_kite` | Red and gold, not red and cream |
| `keepext_ladder` | `hearthfolk_ladder` + `keepext_paint_tin` | The tin goes at the ladder's foot |
| `keepext_stool` | `hearthfolk_stool` + `keepext_mug` + `keepext_bun` | The mug and the bun go on the seat |
| `keepext_hoist` | `hearthfolk_sackhoist` + `keepext_cake_basket` | The basket hangs on the hook |
| `great_hall_skep` | `hearthyard_skep` |  |
| `great_hall_sack` | `hearthyard_flour_sack` |  |
| `great_hall_rope_loop` | `hearthyard_rope_coils` | Lies on the floor; the old one hung |
| `great_hall_gift_2` | `shore_boat` |  |
| `great_hall_gift_4` | `great_hall_jar_firefly` |  |
| `great_hall_gift_5` | `hearthfolk_gift_loaf` |  |
| `great_hall_nest` | `fall_nest` |  |
| `great_hall_boot_giant` | `fourhalls_boots` | A pair, wider than one crate |
| `great_hall_peg_rail` | `fourhalls_pegs_cloaks` | Anchored near its top; the old one at the bottom of its back |
| `great_hall_plate_crumbs` | `great_hall_plate_giant` + `great_hall_crumbs` | The crumbs go on the plate |
| `hearthyard_lily_a` | `shore_lily_a` |  |
| `hearthyard_lily_b` | `shore_lily_b` |  |
| `hearthyard_lily_flower` | `shore_lily_pink` | Or `shore_lily_white` |
| `hearthyard_stool` | `hearthfolk_stool` |  |
| `hearthyard_crumbs` | `great_hall_crumbs` |  |
| `hearthyard_honey_jars` | `hearthfolk_gift_honey` | One jar: place it several times |
| `hearthyard_dipper_jar` | `hearthfolk_gift_honey` | Or `great_hall_honey_pot` where a jar 26 voxels high fits |
| `road_telescope` | `keepext_spyglass` | Taller |
| `trees_nest` | `fall_nest` |  |
| `trees_litter_a` | `hearthyard_leaves` |  |
| `trees_litter_b` | `hearthyard_leaves` |  |
| `trees_toadstools_honey` | `mushrooms` | `great_hall_mushroom` for one giant toadstool |
| `shore_rod` | `road_rod` | At turn 0 the line points east, not north; its anchor is the handle's end; it has no forked sticks |
| `fall_fern_a` | `trees_fern` | Stands on the ground; the old one grew out of a wall |
| `fall_root_a` | `trees_root_drop` | Hangs from its anchor, and has voxels above it |
| `caverns_ladder` | `fourhalls_book_ladder` |  |
| `caverns_stool` | `hearthfolk_stool` | No mug on it: add `keepext_mug` |
| `caverns_lampcaps` | `trees_glowcaps` |  |
| `caverns_ribbons_a` | `road_ribbons_a` | Hangs from an iron ring, not a rope |
| `caverns_ribbons_b` | `road_ribbons_b` | The same, and it has no wooden wish tag |
| `caverns_rootlet` | `trees_root_drop` | Hangs from its anchor, and has voxels above it |
| `halls_onions` | `great_hall_onion_string` | Too deep for a wall bay: hang it from the ceiling |
| `halls_lily` | `shore_lily_a` | Or `shore_lily_b` |
| `halls_boat` | `shore_boat` |  |
| `halls_nest` | `fall_nest` | Its anchor is in the middle |
| `halls_watering_can` | `hearthyard_watering_can` | Too deep for a glasshouse wall bay |
| `halls_root_hair` | `trees_root_drop` | Hangs from its anchor, and has voxels above it |
