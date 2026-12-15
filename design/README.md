# Emberkeep design: UI pass 1

Design assets and playtest captures for the first UI/UX pass, made from a playtest of release v0.1.1 and checked against the code on `main` (0b147ce).

These are **proposals** for the owner to decide on. Nothing here changes the game. Every picture was drawn for Emberkeep with Python and Pillow from the UI kit's tokens in `cmd/internal/ui/tokens.go`, with no third-party art. Licence: made for Emberkeep, released as CC0 / MIT, so it is compatible with the project's licence.

Sizes marked "2x" are drawn at twice the size the game shows them, so they stay sharp on high-density screens. Pixel sizes in the specs are at 1280x720, the window size the game uses today (`cmd/emberkeep/main.go:36-37`).

## Colours used (kit tokens)

| Token | Hex | Used for |
|---|---|---|
| Panel | #1C1814 at 86% | panel and label bodies |
| Panel raised | #2A241E | slots |
| Border | #6B5A3A | outlines |
| Gold | #D9A441 | titles, selected outline, friendly shapes, own hits |
| Ember | #FF8A24 | enemy warning shapes |
| Text | #ECE4D6 | main text |
| Text dim | #A69E93 | secondary text |
| Danger | #EB7365 | low health, damage taken |
| Good | #6CC46C | health fill, healing numbers |
| Ground | #14110F | dark outline |
| Sky (proposal, from #69) | #58C4FF | healing shapes |

## Assets

### Panels and slots
| File | What it is |
|---|---|
| `panel_frame_9slice.png` | Nine-slice panel frame, 96x96, alpha. Slice insets: left 20, top 20, right 20, bottom 20. Corners carry gold brackets; edges between them are plain and stretch. Centre stretches both ways. |
| `panel_frame_9slice_guide.png` | The same frame with the slice lines drawn and the insets written out. |
| `slot_normal.png`, `slot_hover.png`, `slot_pressed.png`, `slot_selected.png`, `slot_disabled.png`, `slot_cooldown.png` | Slot frames for each state, 80x80 at 2x (slot 64x64, 8 px padding for the selected glow), alpha. |
| `slot_states_sheet.png` | All six slot states side by side, labelled. |

### Cooldowns
| File | What it is |
|---|---|
| `cooldown_radial_025.png` ... `cooldown_radial_100.png` | Radial sweep overlay at 25, 50, 75 and 100% left, 80x80 (slot 64x64 plus 8 px padding), black at 67% opacity. The game draws the seconds number on top. |
| `cooldown_vertical_025.png` ... `cooldown_vertical_100.png` | Vertical drain overlay, the kit's style today, same sizes, for comparison. |
| `cooldown_sweep_sheet.png` | Both kinds at four steps. |

### Player health
| File | What it is |
|---|---|
| `healthbar_frame.png` | Frame, 296x32 including padding, alpha. In the mock-up the bar is shown 280x20 inside this frame. |
| `healthbar_fill.png` | Green fill, 276x16. |
| `healthbar_fill_low.png` | Fill for health under 25%, Danger #EB7365. |
| `healthbar_trail.png` | Damage-trail fill: pale, shown behind the fill after a hit; it holds 600 ms, then eases out over 250 ms. |
| `healthbar_sheet.png` | Composed examples: full, just hit, trail easing out, low health, each with "n / 100". |

### Ground shapes
| File | What it is |
|---|---|
| `ground_{circle,cone,line}_{friendly,enemy,healing}.png` | Nine top-down textures, 256x256, alpha, one per shape and kind. |
| `ground_shapes_sheet.png` | All nine on sand-coloured ground, labelled. |

The scheme follows the proposal in #69, which the owner has not decided: friendly is gold #D9A441 with a solid edge and plain fill; enemy is ember #FF8A24 with diagonal stripes; healing is sky #58C4FF with a dashed edge and a plus mark. Every shape has a double outline, dark outside and pale inside, so it reads on bright ground. The colours and patterns are proposals, not a decision.

### Hit feedback
| File | What it is |
|---|---|
| `damage_numbers_sheet.png` | Damage-number style sheet. Today the harm number is small (heading size 20 px, gold for your own hits) and fades over 0.9 s, with no flash on the target. Proposed: 36 px bold white with a dark outline, pops in at 140% over 120 ms, rises 48 px, holds, fades from 650 ms, gone at 900 ms; the target flashes white for 80 ms when hit. Colour variants: your hit white, critical gold #D9A441 at 44 px, you were hit #EB7365, healing +#6CC46C. Each variant also differs by sign or size, not colour alone. |

### Land border
| File | What it is |
|---|---|
| `land_border_label.png` | Label "Your land border" with an H key cap and a "hide" hint, shown size. |
| `land_border_label_2x.png` | The same at 2x. |
| `land_border_label_sheet.png` | The label placed in a playtest capture, with its spec. Shown while the border is shown (H). |

### HUD mock-up
| File | What it is |
|---|---|
| `hud_mockup_1280x720.png` | Proposed HUD at 1280x720, annotated with anchors and pixel sizes. |
| `hud_mockup_1280x720_clean.png` | The same without annotations. |
| `hud_mockup_1920x1080.png` | Proposed HUD at 1920x1080 (the 1280x720 layout at 150%), annotated. |
| `hud_mockup_1920x1080_clean.png` | The same without annotations. |

The mock-ups are painted over a playtest capture with the always-on debug text removed, since the proposal moves it behind F3. Changes shown: player health top-left; fighting bar bottom-centre with the B mode key; dodge indicator beside the bar; bigger damage number; small "F3 debug" hint. New skill and item icons were not made in this pass.

### Playtest captures
`playtest/` holds captures from the v0.1.1 playtest, cropped to the 1280x720 game window:

| File | Shows |
|---|---|
| `01_build_mode_debug_text.png` | Build mode with the debug help text always on at the top left. |
| `02_build_slot_hover_no_feedback.png` | Pointer over a build-bar slot: no hover change, and a click does not pick the slot. |
| `04_land_border_shown_no_label.png` | H shows the border fence with no label saying what it is. |
| `05_fighting_bar.png` | Fighting bar. |
| `06_slam_aiming_shape.png` | Shield slam aimed: the ground shape is gold and faint on sand. |
| `07_slam_key_during_cooldown.png` | Pressing the slam key while it cools down (unconfirmed, see the issue). |
| `08_swing_at_feet.png`, `09_swing_forward.png` | The swing's ground shape, drawn red. |
| `10_shift_roll.png` | After a Shift roll; no clear roll feedback seen (unconfirmed). |
| `11_hearth_menu.png` | Hearth travel menu. |
| `12_training_grounds_arrival.png` | Arrival at the training grounds. |
| `13_dummy_hit_feedback.png`, `14_dummy_after_slam.png` | Hitting the training dummy. |
| `15_first_person.png` | First-person view. |
