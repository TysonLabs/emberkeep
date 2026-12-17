# Action bar v2 and Shield Slam icon (16 December 2026)

Status: **approved by Tyson on 16 December 2026 ("good to send")**, with the decisions in section 14. Handed to engineering.

Asked for by Tyson (16 December 2026): "re-designing the action bar to be more modern and minimal, as well as updating the shield slam icon", for a minimal playtest. The playtest is HearthKeeper's "Sparring" slice: the bottom HUD also carries player health, wave progress as three dots that fill (no text), and a small clean-dodge counter that pops on each clean dodge.

Checked against `main` at 28b74cb (docs/ui.md, docs/design.md, `cmd/emberkeep/fightbar.go`, `hud.go`, `buildbar.go`, `cmd/internal/ui`). `design/ui-pass-1` is older than main; its docs/ui.md still says the fighting bar "does not exist yet". **Main is the current state.**

All sizes are design units: pixels at 1280 x 720, UI scale 100%. Colours are the kit tokens in `cmd/internal/ui/tokens.go` unless marked new.

## 1. What is there today

From a capture of main in the training grounds (`review/current_hud_main_28b74cb.png`):

- **Fighting bar:** one dark panel, about 304 x 136, bottom centre, 16 px above the bottom. Top line: an orange "FIGHTING MODE" tag, `[LMB] Swing`, and `[B] Build mode` at the right. Below: four 64 x 64 slots with 8 px gaps, key numbers 1–4 in 13 px gold on a dark chip at the top left of each slot. Slot 1 holds Shield slam; slots 2–4 are empty. The name "Shield slam" sits under slot 1 in 13 px dim text.
- **Shield Slam icon today:** drawn in code (`shieldIcon`, `fightbar.go`), not a texture. A round blue shield (#3E5F8A) with a silver ring (#B8BCC2) and a gold boss, with three short orange lines to its right. It reads as a round target, not as a shield being driven forward.
- **Dodge:** a separate 64 x 64 slot 16 px to the right of the panel, gold ring when ready, "Dodge" above it, `[Shift]` inside at the bottom. Its wait is a radial sweep (`Kit.Sweep`).
- **Cooldown on a skill slot:** a dark cover that drains from the top (vertical), with the seconds left in 20 px. A refused press shakes the slot 3 px twice over 200 ms and flashes the countdown white for 150 ms.
- **Health:** top left, 280 x 20 bar in a gold-cornered frame, "n / most" beside it.
- **Icons:** there is no icon atlas or icon file format. Ability icons are drawn with raylib shapes. The kit draws a skill's icon in the slot inset by 8 px, so the icon area is **48 x 48**.
- **What exists as actions (code):** the sword and shield has the basic attack **Swing** (LMB, the Slash pose) and one skill, **Shield slam** (key 1, 6 s wait, aimed with the key then used with LMB). The **Dodge** roll is on Shift. Chop and Thrust exist only as poses (`docs/design.md`: "No skill uses them yet"). So the playtest slots that exist today are **Swing, Shield slam and Dodge**, not four sword attacks.
- No skill has a resource cost, and there is no resource bar. No gamepad support.

## 2. Design goals

Modern and minimal: no big panel behind the bar, no ornate frames, flat fills, one thin edge, clear silhouettes. Still warm: warm brown slot bodies, gold accents, rounded 6 px corners, the ember orange of the game. Readability first for children: large key labels, large icons, every state told by shape or mark as well as colour.

## 3. Base resolution and scaling

- Laid out at 1280 x 720, as the rest of the HUD.
- Uses the kit's scale (`AutoScale`: window over 1280 x 720, snapped down to quarters, 100% to 300%, plus the player's Small/Large offset). All sizes below multiply by that scale.
- Pixel-art icons are drawn at whole-number scales only where possible; at 1.25x, 1.5x and 1.75x a 48 px icon is scaled by the GPU. Design recommends point filtering, with icons scaled in whole-number steps only, so pixels stay square. Not checked in the engine yet.

## 4. Layout (Sparring bottom HUD)

Positions at 1280 x 720. The three slots are centred on the screen (centre x 640).

| Part | Box (x, y, w, h) | Notes |
|---|---|---|
| Mode pill | centred, y 580, h 24 | Hidden in Sparring (decided 16 December 2026). | "Fighting mode" with an ember dot, `[B]`, "Build mode". Pill, radius 12, `panel` 86% |
| Slot 1 Swing | 536, 616, 64, 64 | key `LMB` |
| Slot 2 Shield slam | 608, 616, 64, 64 | key `1` |
| Slot 3 Dodge | 680, 616, 64, 64 | key `Shift` |
| Key caps | centred on each slot, y 670, h 20 | overlap the slot's bottom edge by 10 |
| Names | centred under each slot, y 694, 14 px | Swing, Shield slam, Dodge. Outlined 2 px `ground` |
| Health | heart 214, 638, 24, 24; bar 246, 638, 200, 20; "n / most" from x 458, 18 px | moved from top left (see section 10) |
| Wave dots | 784, 624; three dots of 16 px diameter, 8 px apart | no text |
| Clean-dodge counter | 784, 652, 72, 32 | pill; roll mark 22 px and the count in 24 px |

- Slot gap 8, corner radius 6 (the kit's one radius).
- Bottom margin: names end at 711, 9 px above the bottom edge.
- Gaps: health text ends about 15 px before slot 1; the right group starts 40 px after slot 3 (744).
- **Growing the bar:** if more skills come (open decision 3 in docs/ui.md), slots are added to the row, keeping 64 px slots and 8 px gaps, and the side groups move out by 36 px per added slot on each side, because the row stays centred (corrected 16 December 2026; the spec first said 72 px, which is the whole growth of the row). Six slots (Swing, four skills, Dodge) span 424 px, from x 428 to 852; health and the right group still fit at 1280. **Locked slots are not drawn** in the playtest: empty slots 2–4 of today go away.
- The "T Leave" hint in the training grounds sits above the mode pill with about 20 px between them.

### Health

- Heart icon 24 px, `danger` #EB7365 with a `ground` outline, then the bar 200 x 20 in a flat frame (4 px padding, `panel` 86%, 1 px `border`), fill `good` #6CC46C, well `well` #1A1512.
- "n / most" in 18 px Barlow Semi Condensed SemiBold, `text`, outlined 2 px `ground`.
- Below 25%: fill turns `danger` and pulses as today (docs/ui.md HUD). The damage trail stays as today.

### Wave progress

- Three dots, 16 px across, 8 px apart.
- **Cleared:** filled `gold` #D9A441, 2 px `ground` outline.
- **Current wave:** dark fill (#14110F at 69%), 2 px `text` outline.
- **To come:** dark fill, 2 px `textDim` outline.
- A cleared dot fills with a 150 ms pop (scale 1 to 1.25 to 1). Reduced motion: it fills at once.
- HearthKeeper's waves are 3, plus a stretch wave 4. Decided 16 December 2026: three dots; a fourth dot shows only if stretch wave 4 is enabled.

### Clean-dodge counter

- Pill 72 x 32, radius 16, `panel` 86%, 1 px `border`. Roll mark 22 px in `gold`; count in 24 px `text`.
- On each clean dodge: the pill grows to 78 x 36 and gets a 2 px gold edge, the count turns gold, holds 250 ms, then eases back over 150 ms.
- Reduced motion: no growth; the count turns gold for 400 ms, then back to `text`.

### Type sizes in game (corrected 16 December 2026, #162)

Engineering reported that text in the game renders about 15% smaller than in these mock-ups, because the mock-up tool measures type size differently. Design wants the in-game look to match the mock-ups, so each in-game type size is the mock-up size divided by 0.85, rounded to a whole pixel. Slot, key cap, pill and counter sizes stay as they are.

| Text | Mock-up size | In-game size |
|---|---|---|
| Mode pill: "Fighting mode", [B], "Build mode" (hidden in Sparring) | 13 px | **15 px** |
| Slot names under the slots | 14 px | **16 px** |
| Key cap labels (LMB, 1, Shift) | 16 px | **19 px** |
| Health "n / most" | 18 px | **21 px** |
| Clean-dodge counter count | 24 px | **28 px** |
| Clean-dodge count while it pops | 28 px | **33 px** |
| Cooldown seconds on a slot | 28 px | **33 px** |

Fit check (Barlow Semi Condensed SemiBold, glyph bounds): Shift at 19 px is about 36 x 13 px, so it fits the 20 px key cap (width text + 12). The 33 px seconds are about 24 px tall and fit the 64 px slot.

## 5. Slots

| Property | Value |
|---|---|
| Size | 64 x 64 (above the kit's 44 px minimum target) |
| Body | `panelRaised` #2A241E |
| Edge | 1 px `border` #6B5A3A, plus a 1 px outer keyline `ground` #14110F so the slot separates from bright ground |
| Shadow | soft, 8 px, black 45%, 3 px down |
| Icon | 48 x 48, centred across, 4 px above centre so the key cap does not cover it |
| Key cap | height 20, width = text + 12, at least 24; radius 4; fill #14110F at 94%; 1 px `border`; text 16 px SemiBold `gold` |
| No panel behind the bar | each slot stands on its own |

### Keybind labels

- 16 px SemiBold (today 13 px), gold, on a near-opaque dark cap, so they read over any icon and any ground.
- Under the slot, centred, half in and half out: the icon stays clear and the key is next to the name.
- Labels: `LMB`, `1`, `Shift`. If Chop and Thrust become skills, they take `2` and `3`.

## 6. States

See `review/action_bar_v2_states.png`.

| State | Look | Also told by |
|---|---|---|
| Ready | body #2A241E, 1 px #6B5A3A edge, icon full colour, gold key | — |
| Hover (pointer) | body 10% lighter #393229, 1 px `gold` edge. No size change | gold edge |
| Pressed | body darker #211C17, 1 px gold edge, icon 1 px down | icon moves |
| Aimed (skill picked, waiting for LMB) | 2 px `gold` edge, small gold triangle pointer (12 x 7) 2 px above the slot, name turns gold | pointer, gold name |
| Cooldown | radial shade, black 67%, over the share still left, clearing clockwise from the top (the kit's `Sweep`, as the dodge uses today); icon at 80%; seconds left in **28 px** SemiBold `text`, outlined 3 px `ground`, centred 2 px above the middle | shade shape, number |
| Refused press (on cooldown) | as today: shake 3 px twice over 200 ms, countdown flashes white 150 ms | motion |
| Unavailable / not enough resource | icon grey and dimmed, small `danger` drop mark (12 px) at the top right | drop mark |
| Out of range | icon dimmed to 80% and greyed a little, small slashed ring mark (14 px) in `ember` at the top right | slashed ring |
| Locked / empty | no icon, padlock 24 px `textDim`, no key cap | padlock |
| Newly unlocked | 2 px gold edge and a soft gold glow (gold at 28%, 3 px outside), for 3 s; icon appears | glow |
| Dodge ready | 2 px gold ring (as today) | gold ring |
| Dodge waiting | radial shade as cooldown, no number | shade |
| Dodge waiting, reduced motion | ring dim #8A8178 until ready, then gold at once (as today) | ring colour |

- Seconds text: shown for the whole wait, rounded up, as today. On a 64 px slot the 28 px number is easy to read for children.
- Unavailable and out of range: **no skill has a cost or a range check on the bar today.** These are specified so the states exist; they are not needed for the Sparring playtest.
- Resource bar: none exists. If a resource is added later, it goes as a thin bar (200 x 8) directly under the health bar, same left edge.

## 7. Cooldown display

Radial sweep, clockwise from the top, as the dodge already uses, so skill and dodge waits look the same. This replaces the vertical drain on skill slots.

## 8. Gamepad

The game has no gamepad support (docs/ui.md, decision 12 open). When it comes, the key cap shows the pad button glyph in the same cap, same size; the layout does not change. Glyphs must be original or CC0.

## 9. Contrast (WCAG)

Computed ratios:

| Pair | Ratio | AA |
|---|---|---|
| `text` #ECE4D6 on slot #2A241E | 12.2 | pass |
| `textDim` names #A69E93 on slot | 5.8 | pass |
| gold key #D9A441 on cap #14110F | 8.4 | pass |
| seconds `text` on cooldown cover (~#0E0C0A) | 15.1 | pass |
| health fill `good` on well | 8.4 | pass |
| low health `danger` on well | 6.2 | pass |
| gold edge on slot | 6.8 | pass (3:1 for UI parts) |
| slot body on sand #CBB97C | 7.9 | pass |
| slot body on stone #343947 | 1.3 | fails on its own; the 1 px `border` edge is 1.7 against stone |
| slot body on dark dungeon #1E1A18 | 1.1 | fails on its own |

On dark ground the slot edge is weak. The soft shadow and the icon's own bright shapes carry it, but the boundary is under 3:1. Decided 16 December 2026: a lighter edge on dark ground is deferred until the dungeon. Text always passes because names and keys are outlined or on a dark cap.

## 10. Reduced motion

- No sweeps: a cooling slot shows a dim icon and the seconds, with no moving shade (same rule as the dodge today).
- No shake on a refused press: the edge flashes `danger` for 150 ms instead.
- No pop on wave dots, the counter or newly unlocked; colour change only.
- Hover never changes size.

## 11. Shield Slam icon

Files: `icons/shield_slam_48.png` (native), `icons/shield_slam_48_4x.png`, `icons/shield_slam_48_8x.png`, `review/shield_slam_silhouette.png`.

- 48 x 48 pixel art with alpha, the size of the icon area in a slot. Original, drawn for Emberkeep.
- A heater shield (flat top, pointed bottom) with a steel rim and a gold cross, three short speed streaks behind it on the left, and an ember eight-point impact star in front on the right: the shield driven forward into something.
- Palette: outline #14110F; rim #C9CDD3, light #EEF1F4, dark #8E949C; face #3E5F8A, dark #2E4A70; cross #D9A441, light #F6D98A, dark #A8782A; burst #FF8A24, light #FFD27A, core #FFF4DC.
- Silhouette test: the shield and burst stay separate shapes at 48 px and at 24 px (half size), on dark and light grounds.
- **For engineering:** the game draws icons in code today. Options: load this PNG as a texture, or redraw it as shapes. A texture is simpler and keeps the pixel look.
- Swing and Dodge icons in the mockups are **placeholders** in the same style. The Dodge keeps today's roll mark for now.
- **Final Swing icon** (approved by Tyson, 16 December 2026): `icons/swing_48.png` (48 x 48 pixel art with alpha; previews `icons/swing_48_4x.png`, `icons/swing_48_8x.png`). A steel sword angled up to the right, with a gold crossguard, a brown grip and gold pommel, and a cream-and-gold crescent swing arc with a dark #14110F outline. Palette as the Shield Slam icon. Source: `src/swing_icon.py`. Preview in the bar: `review/swing_icon_bar_preview.png`. It replaces the Swing placeholder.

## 12. Proposed changes to docs/ui.md

Approved with the spec on 16 December 2026. docs/ui.md itself is not edited here; engineering or the owner updates it when the bar is built.

1. **HUD, health:** "top left, 16 px from the edges" becomes "bottom, left of the fighting bar" in fighting mode. This supersedes the 15 December top-left decision. Build mode still shows no health.
2. **HUD, dodge:** "a 64 by 64 slot, 16 px to the right of the fighting bar" becomes "the last slot of the fighting bar row".
3. **Action bar:** the mode name moves from a tag inside the panel to a small pill above the slots; "[B] Build mode" stays beside it, as decided on 15 December. In Sparring the pill is hidden.
4. **Fighting bar slots:** empty slots are not drawn. The playtest bar has three slots: Swing, Shield slam, Dodge.
5. **Cooldown:** skill slots use the radial sweep instead of the vertical drain.

## 13. Pictures

| File | What |
|---|---|
| `review/current_hud_main_28b74cb.png` | the game today |
| `review/action_bar_v2_ingame_1280x720.png` | new bar and Sparring HUD over the game capture |
| `review/action_bar_v2_ingame_cooldown.png` | Shield slam cooling (4 s), dodge waiting, wave 2 cleared, counter just popped |
| `review/action_bar_old_vs_new.png` | old and new together |
| `review/action_bar_v2_states.png` | every slot state |
| `review/shield_slam_silhouette.png` | icon silhouette test |

In the mockups the old bar and the top-left health were removed from the capture and filled with nearby ground. Scripts: `src/`.

## 14. Decisions (16 December 2026)

Approved by Tyson with "good to send".

1. **Playtest slots:** Swing (LMB), Shield slam (1) and Dodge (Shift). Chop and Thrust stay swing variety, not skills.
2. **Swing stays a slot,** for teaching. **Names stay under the slots.**
3. **Health moves to the bottom left.** This supersedes the 15 December top-left HUD decision.
4. **Three wave dots.** A fourth dot shows only if stretch wave 4 is enabled.
5. **The mode pill is hidden in Sparring.**
6. **The lighter slot edge on dark ground is deferred** until the dungeon.

### Left for engineering to answer

1. Is Shield slam still aimed first (key, then LMB)? If so, the Aimed state is needed; if a press uses it at once, the Aimed state is dropped.
2. Should the icon be a PNG or drawn with shapes? Design recommends the PNG at 48 px, drawn with point filtering and scaled in whole-number steps only.
