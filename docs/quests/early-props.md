# Props and icons of quests 1 to 6

The things that the scripts of [Pip's Lessons and the Gardener's quest](scripts/00-read-me-first.md) need (#460, #467,
#468): 126 pieces in `data/pieces` (`lesson_`, `weeds_`) and 41 icons. They are drawn, and nothing in the game places
them or shows them yet.

A prop's `model` in a quest file ([Quests](../quests.md)) can be a piece's name. **Size** and **anchor** are in voxels, 16 to
a block, as in [The pieces](../pieces.md); **faces** and **half** are what one costs at level Full and at level Fine. A front
faces south. Places below are in voxels from the thing's own foot, at turn 0. Every piece is passable.

A thing that changes is two or more pieces with the same anchor: take one away and put the other at its place.

To draw them all: `go test ./internal/detail -run TestThePiecesContactSheet -sheet /tmp/p.png -sheet-only lesson_log,weeds_polite`.

## The racks (every lesson)

Put the weapon's rack down first. When the keeper takes it, change it for the empty one at the same place. A sign has its own post: put it 32 west of the rack's foot.

| Piece | What it is, and where | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `lesson_rack_empty` | A rack with two gold hooks and nothing on them | 39 x 31 x 12 | 19, 0, 6 | 70 | 69 |
| `lesson_rack_sword` | With the Sword & Shield | 39 x 35 x 12 | 19, 0, 6 | 200 | 143 |
| `lesson_rack_bow` | With the bow and a quiver | 39 x 38 x 12 | 19, 0, 6 | 273 | 167 |
| `lesson_rack_staff` | With the Fire Staff | 39 x 45 x 13 | 19, 0, 6 | 181 | 129 |
| `lesson_hook_empty` | The censer's post | 19 x 43 x 9 | 14, 0, 4 | 55 | 51 |
| `lesson_hook_censer` | With the Ember Censer | 24 x 43 x 13 | 14, 0, 6 | 355 | 201 |
| `lesson_sign_shield` | The guard's sign | 21 x 42 x 8 | 10, 0, 4 | 84 | 72 |
| `lesson_sign_arrow` | The archer's | 21 x 42 x 8 | 10, 0, 4 | 116 | 80 |
| `lesson_sign_flame` | The fire job's | 21 x 42 x 8 | 10, 0, 4 | 81 | 74 |
| `lesson_sign_plus` | The kind job's | 21 x 42 x 8 | 10, 0, 4 | 65 | 77 |

## 1. A Very Small Fire

| Piece | What it is, and where | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `lesson_fire_small` | Pip's fire in its ring of pebbles | 28 x 24 x 27 | 14, 0, 13 | 552 | 258 |
| `lesson_fire_tiny` | The same after a few twigs are gone. It never goes out | 28 x 12 x 27 | 14, 0, 13 | 316 | 178 |
| `lesson_fire_out` | Embers only, for the moment before Pip wakes | 28 x 4 x 27 | 14, 0, 13 | 237 | 158 |
| `lesson_twig` | One twig, to carry or to drop | 16 x 6 x 3 | 8, 0, 1 | 42 | 22 |
| `lesson_twig_burning` | The twig of step 8 | 19 x 12 x 5 | 8, 0, 2 | 137 | 65 |
| `lesson_twig_stack` | The firewood: a stack of 12 | 19 x 14 x 19 | 9, 0, 9 | 236 | 84 |
| `lesson_log` | The big log, as long as a keeper is tall | 59 x 19 x 15 | 29, 0, 6 | 241 | 167 |
| `lesson_nest_cold` | The nest, with the littlest sproutling, shivering | 27 x 18 x 28 | 14, 0, 13 | 453 | 285 |
| `lesson_nest_warm` | The same with a very small fire. Leaves up | 27 x 20 x 28 | 14, 0, 13 | 554 | 325 |
| `lesson_best_leaf` | The best leaf. Also what the sproutling of quest 6 keeps for a hat | 13 x 13 x 1 | 6, 0, 0 | 110 | 41 |
| `lesson_bush` | In front of the nest | 36 x 20 x 27 | 16, 0, 12 | 159 | 158 |

## 2. Hats Off

A hat's anchor is the middle of its brim: put it 43 voxels over a scarecrow's foot. A mouse's hat goes 16 over the mouse's.

| Piece | What it is, and where | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `lesson_scarecrow` | Five of the six, and the one on the cart (5 voxels over the cart's foot) | 45 x 42 x 17 | 22, 0, 8 | 469 | 289 |
| `lesson_scarecrow_hold` | Holds on to its hat with one hand, after a quick tap | 37 x 44 x 17 | 14, 0, 8 | 478 | 300 |
| `lesson_hat_straw` | For a man who talks about his boat. Somebody has bitten it | 27 x 9 x 27 | 13, 0, 13 | 276 | 153 |
| `lesson_hat_pot` | A soup pot, with soup | 30 x 12 x 19 | 11, 0, 9 | 193 | 124 |
| `lesson_hat_bobble` | The bobble hat | 19 x 21 x 19 | 9, 0, 9 | 560 | 228 |
| `lesson_hat_paper` | Folded from paper | 29 x 14 x 11 | 14, 0, 5 | 119 | 70 |
| `lesson_paper_boat` | What it is when it lands | 33 x 20 x 11 | 16, 0, 5 | 110 | 82 |
| `lesson_hat_double` | A hat with a smaller hat on it | 25 x 19 x 25 | 12, 0, 12 | 352 | 187 |
| `lesson_hat_runner` | The running one's, with a feather blown back | 31 x 14 x 21 | 20, 0, 10 | 478 | 208 |
| `lesson_hat_nightcap` | For the sixth, which the script gives no hat. It got up late | 25 x 15 x 19 | 9, 0, 9 | 428 | 194 |
| `lesson_hat_mouse_a` | Three each of a, b and c on the fence | 9 x 6 x 9 | 4, 0, 4 | 60 | 36 |
| `lesson_hat_mouse_b` | The same, the next one | 9 x 6 x 9 | 4, 0, 4 | 68 | 43 |
| `lesson_hat_mouse_c` | The same, the next one | 9 x 6 x 9 | 4, 0, 4 | 72 | 40 |
| `lesson_mouse_clap` | Stands up behind the fence and claps. Raise it 3 | 13 x 18 x 14 | 6, 0, 7 | 378 | 119 |
| `lesson_mouse_cheer` | Paws up. Change between the two | 13 x 18 x 14 | 6, 0, 7 | 348 | 120 |
| `lesson_fence` | Four blocks, a post for each hat | 64 x 19 x 3 | 32, 0, 1 | 156 | 96 |
| `lesson_cart` | The running scarecrow's cart | 25 x 10 x 19 | 10, 0, 9 | 195 | 119 |
| `lesson_rail` | Four blocks of rail | 64 x 4 x 25 | 32, 0, 12 | 72 | 72 |
| `lesson_hat_giant_quarter` | The enormous hat: put it four times at one place, with turns 0, 1, 2 and 3. 8 blocks wide | 64 x 30 x 64 | 0, 0, 0 | 151 | 151 |
| `lesson_hat_giant_bow` | Its ribbon's bow: 10 up and 36 south of the hat's middle | 36 x 28 x 7 | 18, 12, 2 | 210 | 161 |
| `lesson_hat_giant_daisy` | A daisy in the ribbon: 22 east, 20 up, 34 south | 25 x 25 x 4 | 12, 12, 1 | 502 | 163 |
| `lesson_trowel_giant` | As long as a door | 17 x 45 x 5 | 8, 0, 2 | 118 | 96 |
| `lesson_note` | "Back in a minute", in marks that nobody has to read | 23 x 18 x 2 | 11, 0, 0 | 78 | 27 |
| `lesson_pip_hat_acorn` | Pip's three hats fit the figure of `data/castmodel` | 11 x 9 x 11 | 5, 0, 5 | 138 | 75 |
| `lesson_pip_hat_thimble` | The same, the next one | 11 x 10 x 11 | 5, 0, 5 | 169 | 65 |
| `lesson_pip_hat_crown` | The same, the next one | 11 x 8 x 11 | 5, 0, 5 | 134 | 81 |
| `lesson_arrow_soft` | The lesson's arrow. Its point is to the east | 29 x 5 x 5 | 14, 0, 0 | 56 | 45 |

## 3. Do Not Burn the Soup

All fires here are the keepers' gold, never the orange of danger.

| Piece | What it is, and where | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `lesson_pot_small` | A pot on three legs. The wood goes at the same place | 28 x 42 x 26 | 14, 0, 10 | 450 | 346 |
| `lesson_pot_small_bubbling` | The same, lit | 28 x 42 x 26 | 14, 0, 10 | 448 | 349 |
| `lesson_wood_cold` | Cold wood, for a small pot | 19 x 5 x 21 | 9, 0, 10 | 168 | 120 |
| `lesson_wood_lit` | Burning | 19 x 13 x 21 | 9, 0, 10 | 464 | 193 |
| `lesson_bucket_giant_quarter` | The big bucket: four times at one place, turns 0 to 3, 8 up, on the stones | 28 x 44 x 28 | 0, 0, 0 | 213 | 213 |
| `lesson_bucket_giant_handle` | Two: 29 east (turn 3) and 29 west (turn 1), 36 up | 12 x 16 x 4 | 6, 0, 0 | 16 | 16 |
| `lesson_soup_good` | In the bucket, 42 up | 46 x 4 x 46 | 23, 0, 23 | 149 | 98 |
| `lesson_soup_burnt` | Change to this on *bloop* | 46 x 6 x 46 | 23, 0, 23 | 160 | 111 |
| `lesson_wood_ring_quarter_cold` | The wide ring of wood: four times, turns 0 to 3 | 40 x 8 x 40 | 0, 0, 0 | 237 | 182 |
| `lesson_wood_ring_quarter_lit` | Burning, all at once | 40 x 23 x 40 | 0, 0, 0 | 411 | 331 |
| `lesson_stone` | Four under the bucket, 16 east or west and 16 north or south | 14 x 8 x 14 | 6, 0, 6 | 65 | 65 |
| `lesson_recipe_card` | Soup, fire, and one burnt pot crossed out | 27 x 48 x 6 | 13, 0, 1 | 246 | 115 |
| `lesson_newt_towel` | Over a mire newt's back | 17 x 7 x 19 | 8, 0, 9 | 208 | 128 |
| `lesson_newt_towel_hat` | On its head, as at a spa | 13 x 10 x 11 | 5, 0, 5 | 106 | 77 |
| `lesson_smoke_spoon` | The smoke ring: a sad spoon | 31 x 31 x 3 | 15, 15, 0 | 314 | 160 |
| `lesson_spoon` | Everybody gets one | 9 x 24 x 3 | 4, 0, 1 | 78 | 36 |
| `lesson_bowl` | "Here is a big bowl" | 18 x 12 x 17 | 8, 0, 8 | 363 | 146 |

## 4. The Dummy Is Not Feeling Well

The bed is `hearthfolk_cot` and a chair is `home_chair`. A dummy that sits goes 12 over the chair's foot and 7 south.

| Piece | What it is, and where | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `lesson_dummy_in_bed` | In bed, with a quilt, a bandage and a thermometer. 14 east, 11 up and 20 south of the cot's place | 21 x 22 x 56 | 9, 0, 17 | 289 | 240 |
| `lesson_dummy_standing` | After the warm ring | 39 x 44 x 15 | 19, 0, 7 | 345 | 274 |
| `lesson_dummy_no_arm` | Its arm has fallen off. That is how it laughs | 27 x 44 x 15 | 19, 0, 7 | 352 | 270 |
| `lesson_dummy_arm` | The arm | 18 x 9 x 4 | 9, 0, 2 | 24 | 21 |
| `lesson_dummy_thumb` | One thumb up | 36 x 44 x 15 | 19, 0, 7 | 376 | 284 |
| `lesson_dummy_waiting` | Waiting since spring | 19 x 44 x 21 | 9, 10, 6 | 351 | 303 |
| `lesson_dummy_reading` | The same, with a very old magazine | 19 x 44 x 21 | 9, 10, 6 | 404 | 348 |
| `lesson_magazine` | Put down on the floor | 17 x 12 x 3 | 8, 0, 1 | 68 | 36 |
| `lesson_sign_waiting` | A chair and a snail: the waiting room | 27 x 32 x 8 | 13, 0, 4 | 109 | 43 |
| `lesson_hot_water_bottle` | Smiles | 13 x 21 x 6 | 6, 0, 2 | 178 | 76 |
| `lesson_card_get_well` | Signed with one straw | 19 x 20 x 8 | 9, 0, 6 | 115 | 49 |
| `lesson_dust_puff` | Asleep. Grey, never orange | 25 x 15 x 13 | 12, 0, 6 | 630 | 224 |

## 5. Better Together

The bramble is made of parts. One that is 12 blocks wide is 9 tangles in two rows, with turns, and the face in front of them, 24 up. Each part has a place of its own, so each can move.

| Piece | What it is, and where | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `lesson_bramble_tangle_a` | Stems, thorns and leaves | 45 x 48 x 36 | 16, 0, 16 | 314 | 313 |
| `lesson_bramble_tangle_b` | A lower one | 49 x 36 x 36 | 24, 0, 16 | 283 | 282 |
| `lesson_bramble_face` | Grumpy, with one eyebrow | 48 x 38 x 22 | 24, 0, 8 | 435 | 340 |
| `lesson_bramble_face_glad` | The eyebrow is up | 48 x 44 x 20 | 24, 0, 8 | 417 | 330 |
| `lesson_bramble_branch` | The big branch. It has eyes too | 64 x 42 x 14 | 4, 0, 6 | 301 | 270 |
| `lesson_bramble_bud` | A round bud, up high | 18 x 20 x 18 | 9, 10, 9 | 536 | 228 |
| `lesson_bramble_bud_open` | After the pop | 23 x 13 x 21 | 11, 10, 10 | 632 | 182 |
| `lesson_butterfly` | One comes out of each bud | 17 x 12 x 1 | 8, 0, 0 | 190 | 79 |
| `lesson_bramble_knot` | A dry knot | 27 x 18 x 17 | 13, 0, 8 | 659 | 237 |
| `lesson_bramble_flower_droopy` | Before the warm ring | 26 x 22 x 8 | 7, 0, 1 | 362 | 150 |
| `lesson_bramble_flower_glad` | After it | 17 x 37 x 7 | 8, 0, 1 | 338 | 153 |
| `lesson_lantern_0` | The old lantern with no pane lit | 19 x 36 x 20 | 9, 0, 9 | 287 | 169 |
| `lesson_lantern_1` | The south pane first | 19 x 36 x 20 | 9, 0, 9 | 257 | 157 |
| `lesson_lantern_2` | The same, the next one | 19 x 36 x 20 | 9, 0, 9 | 227 | 145 |
| `lesson_lantern_3` | The same, the next one | 19 x 36 x 20 | 9, 0, 9 | 197 | 133 |
| `lesson_lantern_4` | Full | 19 x 36 x 20 | 9, 0, 9 | 167 | 121 |
| `lesson_thorn` | The last thorn, which the Old Keeper picks off | 7 x 11 x 7 | 3, 0, 3 | 30 | 29 |
| `lesson_party_banner` | The party banner, its four signs grey | 30 x 62 x 8 | 15, 0, 4 | 303 | 141 |
| `lesson_banner_mark_shield` | Bright, for a sign that the party has. 7 west, 42 up and 4 south of the banner's foot | 9 x 10 x 1 | 4, 0, 0 | 64 | 38 |
| `lesson_banner_mark_arrow` | 5 east, 39 up, 4 south | 9 x 13 x 1 | 4, 0, 0 | 80 | 42 |
| `lesson_banner_mark_flame` | 7 west, 26 up, 4 south | 7 x 10 x 1 | 3, 0, 0 | 50 | 35 |
| `lesson_banner_mark_plus` | 5 east, 27 up, 4 south | 9 x 9 x 1 | 4, 0, 0 | 42 | 38 |

## 6. The Very Polite Weeds

Which piece stands where in the quest is in [props/weeds.json](props/weeds.json), in the format of `data/questprops` (#467). Move it there once
that reader is merged; until then the quest shows pictures in their place.

The Very Rude Weed is 5 blocks tall and is four parts at one place: the body, the arms 16 up, the head 42 up and the leaves 64 up.

| Piece | What it is, and where | Size | Anchor | Faces | Half |
|---|---|---|---|---|---|
| `weeds_stair_lantern` | At the foot of the great stair, for every quest that uses it. Steps are carved on its foot | 18 x 64 x 18 | 9, 0, 9 | 125 | 123 |
| `weeds_ember_pot` | The Ember Pot. Not `hearthyard_ember_pot`, which is a pot of flowers | 18 x 24 x 17 | 8, 0, 8 | 617 | 250 |
| `weeds_brazier_cold` | The Gardener's brazier, a leaf on its post. A bird has moved in | 48 x 44 x 48 | 24, 0, 24 | 368 | 343 |
| `weeds_brazier_lit` | Lit, cream and gold | 48 x 44 x 48 | 24, 0, 24 | 330 | 303 |
| `weeds_brazier_flames` | 40 up, on the lit brazier | 36 x 36 x 36 | 20, 0, 20 | 233 | 233 |
| `weeds_flower_sun` | The three blue flowers, a face in each | 29 x 45 x 8 | 14, 0, 2 | 402 | 249 |
| `weeds_flower_moon` | The same, the next one | 26 x 44 x 8 | 13, 0, 2 | 214 | 143 |
| `weeds_flower_drop` | The same, the next one | 23 x 47 x 8 | 11, 0, 2 | 218 | 145 |
| `weeds_bed_sun` | Their beds, the shape on the front. A planted flower goes 13 up | 48 x 20 x 31 | 24, 0, 14 | 126 | 87 |
| `weeds_bed_moon` | The same, the next one | 48 x 20 x 31 | 24, 0, 14 | 110 | 97 |
| `weeds_bed_drop` | The same, the next one | 48 x 20 x 31 | 24, 0, 14 | 98 | 93 |
| `weeds_runnel_straight_dry` | Two blocks, north to south | 16 x 8 x 32 | 8, 0, 16 | 18 | 18 |
| `weeds_runnel_straight_wet` | The same, the next one | 16 x 8 x 32 | 8, 0, 16 | 34 | 32 |
| `weeds_runnel_bend_dry` | Joins south and east. Turn it with the wheel | 24 x 8 x 24 | 8, 0, 8 | 28 | 28 |
| `weeds_runnel_bend_wet` | The same, the next one | 24 x 8 x 24 | 8, 0, 8 | 44 | 44 |
| `weeds_wheel` | One of three | 29 x 27 x 29 | 14, 0, 14 | 281 | 239 |
| `weeds_polite` | The Polite Weed, with its bow tie | 22 x 31 x 13 | 10, 0, 6 | 340 | 251 |
| `weeds_polite_bowing` | "No, after you" | 17 x 28 x 16 | 8, 0, 4 | 382 | 243 |
| `weeds_rude_body` | The Very Rude Weed | 40 x 44 x 36 | 20, 0, 16 | 258 | 258 |
| `weeds_rude_arms` | Folded | 54 x 22 x 23 | 28, 0, 0 | 117 | 115 |
| `weeds_rude_head` | Cross | 36 x 28 x 30 | 16, 0, 12 | 281 | 219 |
| `weeds_rude_head_unsure` | "I do not know what to do with my face!" | 36 x 28 x 30 | 16, 0, 12 | 284 | 222 |
| `weeds_rude_leaves` | Its hair | 42 x 30 x 6 | 20, 0, 4 | 96 | 96 |
| `weeds_rude_small` | After the tea, as high as your knee | 19 x 31 x 15 | 9, 0, 6 | 431 | 291 |
| `weeds_thirsty` | One of the four thirsty flowers | 26 x 22 x 8 | 7, 0, 1 | 362 | 150 |
| `weeds_thirsty_glad` | After its tea | 17 x 37 x 7 | 8, 0, 1 | 338 | 153 |
| `weeds_teapot` | For *Tea Time* | 32 x 19 x 16 | 14, 0, 8 | 347 | 265 |

## Icons

`cmd/emberkeep/art/quest/<icon>_48.png`, 48 x 48, for each **Icon** that the six scripts name. They are drawn by
`cmd/skillicons/questicons_early.go`, in the palette and the outline of the skills' icons. To write them again, and a sheet:

`go test ./cmd/skillicons -run TestTheEarlyQuestIcons -write-early-icons -early-sheet /tmp/icons.png`

Four steps show a skill, and use the picture it has in `cmd/emberkeep/art`: `shield_slam`, `rain_of_arrows`,
`burning_ground` and `ring_of_embers`. The four pictures of "Which lesson first?" are `sword_and_shield`, `bow`,
`fire_staff` and `ember_censer`. A test checks that each icon a script names has its picture, and that no picture is left over.
Only `dodge_roll` has an orange shape: it is the danger to roll out of.
