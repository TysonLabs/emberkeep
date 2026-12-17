# Ember ground telegraphs v1: Sparring playtest (EMB-16)

Status: **approved by Tyson, 2026-12-16** ("love it"). Nothing here is built yet.

**Change note, 16 December 2026 (head of design review):** the flash got hotter, not paler. The old flash (#FFD27A fill, #FFF1C2 edge) was pale cream and had less contrast on sand than the 50% frame, so the most dangerous moment read the weakest. Now the flash fill is #FF5A1F at 75%, the pale inner line doubles to 0.10 blocks during the flash, the ember line and spikes turn #FF5A1F, and the 100% hit frame is the same as the flash. The pale leading edge is removed from the rectangles. See section 4a for the contrast check.

Sources: `docs/design.md` (Combat), `design/combat/skillshot_rules.md` (units, shapes, telegraph rules), the ground-shape decision of 15 December 2026 (#69, #80), `design/ui/action_bar_v2.md` (palette), and HearthKeeper's `/workspace/emberkeep-notes/spring-enemy-attack-specs.md` section 1 (creature attacks). The game code on main (28b74cb) has no enemies and no enemy telegraphs yet. Its ground shapes are plain 0.5-block squares (`groundShape`, `cmd/emberkeep/fight.go`).

## 1. Shapes

Sizes are tied to each attack's real reach. 1 block = 0.5 m = 8 small cubes (voxels). Pixel sizes are at 1280 x 720 from the default third-person camera (FOV 70 vertical, 8 blocks behind, pitch -14.0 degrees). "Across" is left-right on screen; "deep" is toward or away from the camera, which foreshortens.

| Creature, attack | Shape | Size, blocks (small cubes) | Wind-up | Px at the player's feet | Px about 4-5 blocks ahead |
|---|---|---|---|---|---|
| Sproutling, Seedling Hop | Circle at a point, under where the player stood | radius 1.5 (12); 3.0 across | 1,000 ms | 172 across x 115 deep | 122 x 57 (3.8 ahead) |
| Cinderhound, Ember Lunge | Rectangle from the hound's middle, along the lunge | 6 long x 1.5 wide (48 x 12) | 800 ms | 345 long x 56 wide (across view) | 215 long x 22 wide (5.6 ahead) |
| Brambleback, Bramble Roll (wave 4, stretch) | Rectangle from its middle, along the roll | 8 long x 2 wide (64 x 16) | 1,000 ms | 460 long x 75 wide (across view) | 286 long x 29 wide (5.6 ahead) |

All sizes and wind-ups: **content proposal, per spring-enemy-attack-specs.md**. Active, recovery and cooldown times are TBD there and are not invented here.

- The circle is fixed where it was drawn. Both rectangles lock their aim at the start of the wind-up, so the shape never moves once shown.
- Rectangles start at the creature's middle (rule: range is measured from the middle of the body).
- No Sparring creature uses a cone or a ring. The same edge, fill and flash rules apply to those shapes when they are needed later (the generator already draws them).
- Fill origin: the circle fills from its centre outward. A rectangle fills from the creature's end toward the far end, at full width, so the fill shows the direction of the attack.

## 2. Look: outline, wash, fill

Built as the 15 December decision says: double edge first. **Stripes are not used.** On the sand sheet the double edge plus the ember line and the inward spikes read clearly, and the striped version looked almost the same.

From the true edge of the shape, outward:

| Band | Width, blocks | Colour | Alpha |
|---|---|---|---|
| Dark outer line | 0.06 | `#14110F` | 92% |
| Pale line | 0.05 (0.10 during the flash) | `#FFF4DC` | 95% |
| Ember line | 0.05 outside the edge + 0.03 inside | `#FF8A24` | 95% |

The whole edge is about 0.19 blocks thick: about 11 px at the player's feet and about 7 px 4-5 blocks ahead.

- **Inward spikes** (enemy mark): ember triangles pointing into the shape, 0.30 blocks long, 0.26 blocks at the base, one every 0.75 blocks around the edge. On a rectangle they sit on both long sides and the far end. They have **no** dark outer line of their own: the spikes are plain ember triangles (as drawn on the approved sand and stone sheets). Corrected 16 December 2026 after engineering asked on #163; the approved sheets are right.
- **Wash:** the whole shape is filled with `#FF8A24` at 18% from the moment it appears, so the full danger area is visible from the start.
- **Growing fill:** `#FF8A24` at 47%. On the **circle**, a leading edge of `#FFF4DC` at 86%, 0.07 blocks wide, marks the front of the fill; it goes away at 100%. **Rectangles have no leading edge** (review, 16 Dec): at 0.05 blocks it barely showed, and without it the fill front reads cleanly against the wash.

## 3. Fill timing

- The outline, spikes and wash appear at the start of the wind-up.
- Fill progress = time since the wind-up started / wind-up length. **Linear**, so the fill position tells how much time is left and reaches the edge exactly when the hit lands (skill-shot rules 5.2).
- Sproutling and Brambleback: full in 1,000 ms. Cinderhound: full in 800 ms.

## 4. "About to hit" flash: the final 150 ms

- Starts 150 ms before the hit: at 850 ms for a 1,000 ms wind-up (85%), and at 650 ms for the 800 ms lunge (81%).
- The fill turns hot red-orange `#FF5A1F` at 75% alpha. The wash goes to 32% (still `#FF8A24`).
- Edge during the flash: the `#14110F` outer line stays; the inner `#FFF4DC` line thickens from 0.05 to **0.10 blocks**; the ember line and the spikes turn `#FF5A1F`. The thicker pale line makes the flash readable by shape, not only by colour, for colour-blind players.
- The 100% hit frame looks the same as the flash.
- It changes over 40 ms and then holds. It does not blink, which keeps it safe for photosensitive players and calm for children.
- The hit lands at 100%.

## 4a. Contrast check (review, 16 December 2026)

WCAG relative-luminance contrast of the fill blended over the ground. "Direct" blends the fill straight over the ground; "as drawn" puts the 18% (flash: 32%) wash under the fill first, as the renderer does.

| Fill | Over sand (206, 187, 126), direct | Sand, as drawn | Over stone `#26262B`, direct | Stone, as drawn |
|---|---|---|---|---|
| 50% fill: `#FF8A24` at 47% | 1.13:1 | 1.15:1 | 2.47:1 | 2.98:1 |
| Old flash: `#FFD27A` at 72% | 1.24:1 | 1.21:1 | 6.20:1 | 7.06:1 |
| **New flash: `#FF5A1F` at 75%** | **1.52:1** | **1.53:1** | **3.27:1** | **3.81:1** |
| New flash at 85% (not used) | 1.57:1 | 1.58:1 | 3.84:1 | 4.19:1 |

- **Sand:** by eye, the 90% and 100% frames now have clearly more contrast than the 50% frame: a deeper, hotter red-orange against the pale fill of the 50% frame. So the alpha stays at 75%. Luminance ratios on sand are all low, because ember and sand are close in brightness; the difference is carried by hue and saturation, plus the thicker pale line.
- **Stone:** the new flash is 3.27:1, above the 50% fill at 2.47:1. The old cream flash scored higher on luminance (6.20:1) because it was much lighter than dark stone, but it failed on sand, which is where the playtest happens. On stone the hot fill still stands out clearly by colour on `review/telegraphs_stone_sheet.png`.

## 5. Fade on hit or cancel (proposal)

- **Hit:** the shape holds the flash look for 80 ms, then fades to nothing over **120 ms**.
- **Cancel** (the creature is interrupted or defeated during its wind-up): no flash. The shape fades over **120 ms** from whatever it showed.
- Reduced motion: the same. The fill still grows, because it carries the timing.

## 6. States

| State | Look |
|---|---|
| Wind-up, 0% | outline, spikes, 18% wash |
| Filling | fill grows from the origin; pale leading edge on the circle only |
| Final 150 ms | hot `#FF5A1F` fill 75%, pale line 0.10 blocks, `#FF5A1F` spikes |
| Hit | same look as the flash; hold 80 ms, fade 120 ms |
| Cancelled | fade 120 ms, no flash |

## 7. Overlaps (wave 3: a Cinderhound and two Sproutlings)

- Fills and washes that overlap take the **highest** alpha, not the sum, so overlaps never turn into a bright blob.
- If any overlapping shape is in its flash, the overlap shows the flash colour.
- Every outline, with its spikes, is drawn on top of all fills, so each shape keeps its own edge where they cross.
- Where two outlines cross, both stay visible: the later shape in the list does not cut the earlier one.

## 8. Readability on sand and on dark stone

- **Sand** (training grounds, about `#CEBB7E`): ember is close to sand in warmth, so the dark outer line and pale line carry the edge. Checked on `review/telegraphs_sand_sheet.png`.
- **Dark stone:** no dungeon exists yet. `review/telegraphs_stone_sheet.png` uses the training-grounds stone ring, darkened to about `#26262B`, labelled "stand-in, no dungeon yet". On it the ember and pale lines carry the edge, and the dark line matters less.
- Shapes follow steps the way today's squares do. On chipped ground they float a little, as engineering noted in #69.

## 9. Colour-blind safety

- Meaning comes from **shape, edge and motion**, not colour: the inward spikes mark an enemy shape, the fill grows toward the edge as time runs out, and the colour change in the final 150 ms comes with the fill reaching the edge.
- Ember `#FF8A24` and friendly gold `#D9A441` are close in hue, and closer for some colour-blind players (engineering, #69). The spikes and the growing fill tell them apart.

## 10. Enemy shapes vs player and ally shapes

Yes, they look different, as decided on 15 December:

- **Enemy:** ember `#FF8A24`, spiked edge, growing fill, flash at the end.
- **Player and allies:** gold `#D9A441`, solid edge, plain fill. Aiming: fill 35%. Blow under way: 50%. Hit: 80% for 100 ms, then fade over 150 ms.
- **Healing:** sky `#58C4FF`, dashed edge, plus mark. Not in the Sparring playtest.

## 11. Draw order

1. Ground, cracks and decals
2. Telegraph washes and fills (overlaps use the highest alpha)
3. Telegraph outlines and spikes
4. Character and creature shadows (may draw under the telegraph, as the ground shader does: decided 16 December 2026, #163. The telegraph then stays fully readable on top, which design prefers.)
5. Characters and creatures
6. Impact particles (debris, dust)
7. HUD

Bodies draw over the shapes, so a kid sees where they stand against the edge. The outline around a body stays visible.

## 12. Pictures and scripts

| File | What |
|---|---|
| `review/telegraphs_sand_sheet.png` | 3 shapes x 0%, 50%, 90% (flash), 100%, top-down on training-grounds sand, 44 px per block |
| `review/telegraphs_stone_sheet.png` | the same on the dark stone stand-in |
| `review/telegraphs_ingame_1280x720.png` | Cinderhound lunge at 60% and Sproutling circle at 90% (flash), projected onto the real capture `src/capture_grounds_main_28b74cb.png` (main 28b74cb, `-screenshot -grounds -third -fight`). Creature markers are drawn dots: no creature is in the game yet |
| `src/telegraph.py` | shape drawing |
| `src/sheets.py` | the two sheets |
| `src/ingame.py` | the in-game mockup and the camera projection |

**Mockup note:** in the default third-person view the player's feet project to about (640, 577), behind the action bar and the "T Leave" prompt. The shapes are placed ahead of the player so they can be seen. The end of the lunge passes behind the character's left side.

## 13. Open questions for engineering

1. Can the server send the start of each enemy wind-up and its length, plus a cancel event, so the fill, flash and fades stay in sync in co-op?
2. Are outlines drawn along the true shape (smooth) or along the 0.5-block squares (stepped)? Smooth is preferred for circles.
3. Can the inward spikes be drawn as small triangles along the edge without a shader?
4. Is "highest alpha wins" for overlaps possible, or does the engine add alphas together?
5. Do the shapes need the low wall on the outline for first person (raised in #69)? Sparring is designed for third person.
6. Does the action bar or the "T Leave" prompt hide shapes near the player's feet? Should the prompt be hidden during Sparring?
