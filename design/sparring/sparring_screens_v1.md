# EMB-18: Sparring playtest screens and HUD states (v1)

Design review, 16 December 2026, by Emberkeeper (design). For Tyson to review first. Nothing here is posted to GitHub or Slack.
All sizes are px at 1280 × 720 design units, the kit's scale. Positions are (x, y) of the top-left corner unless marked "centre".
Backgrounds: the real training-grounds capture (`design/telegraphs/src/capture_grounds_main_28b74cb.png`), with the approved EMB-15 bottom HUD.

Pictures:
- `review/sparring_ready_1280x720.png`: "Ready to spar?", first visit.
- `review/sparring_ready_later_1280x720.png`: later visits, with "How to play".
- `review/sparring_teaching_1280x720.png`: teaching card.
- `review/sparring_hud_states_sheet.png`: in-run HUD states A to J.
- `review/sparring_hud_friend_view_1280x720.png`: co-op friend view, full size.
- `review/sparring_end_sheet.png`: end screen at 1, 2 and 3 embers.
- `review/sparring_end_3_embers_1280x720.png`: end screen, 3 embers, full size.

Sources: `src/screens.py`, `src/teaching.py`, `src/hud_states.py`, `src/end_screen.py`, shared parts in `src/parts.py`.

## Decisions applied (head of design, 16 December 2026)
- The start screen's back button stays "Back to hearth".
- The crossed-swords icon is used only at 48 px or larger (on the Start button). Where it would be smaller, it is dropped and the text stays. So no small swords icon appears on any Sparring screen or banner.
- A roll out of a shape counts as a clean dodge (HearthKeeper question 1: accepted).
- In co-op, each player has their own dodge count and embers (question 3: accepted).
- The teaching card shows the first time only. Later visits show the Start screen with a small "How to play" text button instead of Skip (question 4: accepted).
- The clean-dodge icon is the existing roll arrow from the Dodge slot, not a boot. This is a design change for HearthKeeper, whose copy lists a boot.
- Co-op friend view of a downed player: proposed, head of design (see section 4.6).

## Colours and type
Kit tokens (docs/ui.md): panel #1C1814 at 86% (0xDB), raised #2A241E, border #6B5A3A, gold #D9A441, copper #C8742C, ember #FF8A24, text #ECE4D6, dim #A69E93, on-light text #1A120A, ground #14110F, well #1A1512. Cream #FFF4DC is used for result words.
Titles: Cinzel Bold. Everything else: Barlow Semi Condensed SemiBold. Both OFL.
Scrim behind modal screens: black #000000 at 45% (0x73).
Panel: radius 6, 1 px border #6B5A3A, drop shadow.

## 1. "Ready to spar?" (start screen)
Scrim over the grounds. Panel (380, 200), 520 × 296.
- Title "Ready to spar?" (HearthKeeper), 40 px gold, centre (640, 256).
- Row of three creature portraits, 48 px each, at x 560, 616, 672, y 276 (decorative: Sproutling, Cinderhound, Brambleback).
- Start button (500, 356), 280 × 64, primary copper, label "Start" (HearthKeeper) 24 px, crossed swords 48 px to the left of the label. Focused by default.
- Back button (530, 432), 220 × 48, quiet, "Back to hearth" 20 px. Returns to the dummy in the grounds.

Later visits (teaching card already seen): panel (380, 160), 520 × 392. Title centre (640, 224), portraits y 276, Start (500, 324), Back to hearth (530, 400).
- "How to play" text button: 20 px gold, underlined with a 1 px gold line, centre (640, 480). Hit area 160 × 48, centred on the text. Opens the teaching card, whose button still reads "Go!".
- First visit: Start leads to the teaching card. Later visits: Start begins wave 1.

## 2. Teaching card (first time only)
Scrim. Panel (96, 96), 1088 × 520. Three pictures, each 320 × 220, at x 128, 480, 832, y 128, radius 6, 1 px #6B5A3A frame.
Number badges: 32 px circles, centre (x + 22, 150), fill #14110F at 94%, 2 px gold ring, gold digit 20 px.
Captions, 28 px text #ECE4D6, centre y 380, under each picture (all HearthKeeper):
1. "Step out of orange!" Picture: Sproutling Seedling Hop at the flash (850 ms), three-quarter view, orange circle on the ground. Crop of `sproutling_sparring_sheet.png` (1346, 492)–(1786, 784).
2. "Hit after it attacks!" Picture: Sproutling open wobble (1450 ms) with the three pale stars. Crop (454, 1258)–(894, 1550).
3. "Roll to safety!" Picture: drawn icon on the sheet background: top-down ember circle at flash (telegraph circle, radius 1.5 blocks), the player dot inside, a cream #FFF4DC arrow with a #14110F outline leaving the circle, the Dodge slot roll arrow (60 px) and a Shift key cap (32 px tall).
Button "Go!" (HearthKeeper), (520, 520), 240 × 64, primary, 28 px. Focused by default. HearthKeeper's play-arrow icon is not drawn: no small icon is needed, and the word is clear.
Note: HearthKeeper described picture 1 as a player stepping off a circle and picture 3 as a player rolling from an ember line. Pictures 1 and 2 use the Sproutling crops instead, and picture 3 is a top-down circle. This is a design choice; see open questions.

## 3. Button states (all Sparring buttons)
Kit Button look (docs/ui.md Interaction). Minimum height 48.
| State | Primary (Start, Go!, Again) | Quiet (Back to hearth) | Text button (How to play) |
|---|---|---|---|
| Normal | fill #C8742C, 1 px edge #D9A441, text #1A120A | fill #2A241E, 1 px edge #6B5A3A, text #ECE4D6 | gold #D9A441, underlined |
| Hover | fill lightened 14%, edge #D9A441 | fill lightened 14%, edge #D9A441 | text lightened, underline stays |
| Pressed | fill lightened 6%, edge #D9A441, moved down 1 px | same as hover, moved down 1 px | moved down 1 px |
| Keyboard focus | 2 px gold ring, 3 px outside the button, radius 9 | same | 2 px gold ring around the 160 × 48 hit area |
| Disabled | fill #2A241E, edge #6B5A3A at 45%, text #A69E93, icon at 60% | same | dim #A69E93 |
Default focus: Start on the start screen, Go! on the teaching card, Again on the end screen. Enter or click confirms, Esc goes back (Back to hearth).

## 4. In-run HUD states
### 4.1 Wave banner
Panel, height 64, radius 6, fill #1C1814 at 86%, 1 px #6B5A3A, centred horizontally, centre y 104 (top y 72). Padding 24 each side. Portraits 40 px, 8 px apart, then 16 px before the text. Title 40 px gold.
| Banner | Portraits | Width | Left x |
|---|---|---|---|
| "Wave 1" | two Sproutlings | 283 | 499 |
| "Wave 2" | one Cinderhound | 244 | 518 |
| "Wave 3" | Cinderhound, two Sproutlings | 337 | 471 |
| "Wave 4" + tag "Bonus!" | Brambleback | 331 | 475 |
"Bonus!" tag: 75 × 28, radius 6, fill ember #FF8A24, text #1A120A 20 px, 12 px after the title, vertically centred.
All wave words: HearthKeeper.

### 4.2 Wave clear
Same banner, no portraits, title 40 px cream #FFF4DC.
- "Wave clear!" (HearthKeeper), after waves 1 to 3, with the three pale stars (the EMB-17 open cue) 40 px at the left. Width 349, left x 465.
- "You did it!" (HearthKeeper), after the last wave, with a lit ember 40 px at the left. Width 326, left x 477.
HearthKeeper also listed a trophy for "You did it!"; the ember is used instead because it is the reward shown on the end screen.

### 4.3 Wave dots
Approved EMB-15 HUD: dots 16 px, gap 8, row starts at (784, 624). Three dots, four when the stretch wave is on.
- Done: filled gold #D9A441, 2 px #14110F outline.
- Current: dark fill #14110F at 69%, 2 px cream-text ring #ECE4D6.
- To come: same dark fill, 2 px dim ring #A69E93.
Progression (sheet J): wave 1 = current, empty, empty; wave 2 = filled, current, empty; wave 3 = filled, filled, current; wave 4 = three filled plus current; all done = all filled.

### 4.4 Clean-dodge counter, "+1" and "Nice moves!"
- Counter (approved HUD): pill at (784, 652), 72 × 32, fill panel, 1 px #6B5A3A; roll arrow 22 px at left, count 24 px. On a clean dodge it pops to 78 × 36 with a 2 px gold edge and the count at 28 px gold.
- "+1" float: roll arrow 28 px gold at (800, 582), "+1" 28 px gold with 3 px #14110F outline at x 832, centre y 596. No words otherwise (HearthKeeper: "No words").
- "Nice moves!" (HearthKeeper), every 3 clean dodges in a row: panel about 149 × 40, radius 6, fill #1C1814 at 86%, 1 px gold, text 24 px gold, centre (824, 540). HearthKeeper's "three boots" icon is dropped with the boot change.
- Icon: the roll arrow, not a boot (design change for HearthKeeper).

### 4.5 Downed player: "Up you get!"
Panel centred, top y 236, height 96, width about 410 (text 250 + 80 padding), radius 6, fill #1C1814 at 86%, 2 px gold edge. "Up you get!" (HearthKeeper) 56 px cream #FFF4DC, centre (640, 284).
No count, no timer, nothing lost. No scrim, so the player sees themselves pop back up.

### 4.6 Co-op friend view of a downed player (proposed, head of design)
Over the downed player's head: a 32 px heart, cream #FFF4DC, 2 px #14110F outline, and below it the player's name, 18 px cream #FFF4DC with 2 px #14110F outline. In the mock-up the heart is centred at (640, 340) and the name at (640, 370); in game both follow the downed player's head, 8 px gap between heart and name.
No timer, no countdown text. The friend's own HUD is unchanged. The sample name "Keeper" is a placeholder.

## 5. End screen
Scrim. Panel (360, 112), 560 × 480.
- Title "Sparring done!" (HearthKeeper), 40 px gold, centre (640, 164).
- Three embers, 96 px each, gap 24, at x 472, 592, 712, y 204. Lit: gold body, ember-orange core, cream flame. Unlit: dark well #1A1512 with #6B5A3A edge.
- Clean-dodge total: roll arrow 40 px and the number 36 px #ECE4D6, 10 px apart, the pair centred at y 340 (no words, HearthKeeper).
- Goal row, only when the next ember is not yet earned: small roll arrows 24 px, 4 px apart, one per dodge needed for the next ember, the first ones (equal to the count) gold, the rest dim; then "have / need" 24 px #ECE4D6, 12 px after. Row top y 372. Not shown at 3 embers.
- Line by ember count, 28 px cream #FFF4DC, centre (640, 432) (HearthKeeper):
  - 1 ember: "Well done, keeper!"
  - 2 embers: "Great dodging!"
  - 3 embers: "Amazing! All three embers!"
- Again (500, 464), 280 × 64, primary, 24 px, focused by default. Back to hearth (530, 540), 220 × 48, quiet, 20 px. Both words HearthKeeper. Their loop-arrow and hearth icons are not drawn (text only).
Mock-up values: 1 ember with 2 dodges (goal 2 / 4), 2 embers with 6 dodges (goal 6 / 8), 3 embers with 9 dodges.

## 6. Ember thresholds (HearthKeeper's proposal, not yet tuned)
| Embers | 3 waves | 4 waves |
|---|---|---|
| 1 | Finish Sparring | Finish Sparring |
| 2 | 4 clean dodges | 5 clean dodges |
| 3 | 8 clean dodges | 10 clean dodges |
1 ember comes from finishing, so there is no failure state. HearthKeeper asks to retune after the playtest shows real dodge counts.

## 7. Motion
Reduced motion (Settings) removes movement and scaling; fades stay as simple opacity changes.
| Moment | Motion | Time | Easing |
|---|---|---|---|
| Modal panels (start, teaching, end) | fade in | 120 ms (kit `fade`) | linear |
| Wave banner slide-in | slides in from 40 px above its place while fading 0 to 100%, holds about 2000 ms (HearthKeeper: about 2 seconds), then fades out in place | in 240 ms, hold 2000 ms, out 200 ms | in: ease-out cubic; out: ease-in |
| Wave dots | the newly filled dot scales 1.0 to 1.25 and back | 200 ms | ease-out |
| Counter pop | pill grows to 78 × 36 and back | 180 ms | ease-out |
| "+1" float | rises 32 px from the counter while fading in over the first 80 ms, holds, fades out over the last 200 ms | 900 ms total | ease-out |
| "Nice moves!" | fades in, stays, fades out | 120 ms in, 1200 ms hold, 200 ms out | linear |
| "Up you get!" | fades in, stays while the player pops up, fades out | 120 ms in, 1500 ms hold, 200 ms out | linear |
| End-screen ember pop | each lit ember scales 0.6 to 1.15 to 1.0 while fading in, one after another, 180 ms apart | 320 ms each | ease-out back (slight overshoot) |
| Goal row and line | fade in after the last ember lands | 120 ms | linear |
| Hover | kit hover, up to 1.04 scale | 120 ms | ease-out |
All timings except the kit fade and HearthKeeper's 2-second banner hold are design proposals for review.

## 8. WCAG contrast
Text needs 4.5:1 (AA). Large text (24 px bold and up, or 19 px bold) needs 3:1. Ratios computed from the hex values; the panel is #1C1814 at 86% blended over the sand floor (about #342E22), and the banner over the sky (about #282C30).
| Use | Foreground | Background | Ratio | Result |
|---|---|---|---|---|
| Captions, body text | #ECE4D6 | panel over sand | 10.66:1 | pass |
| Titles (gold) | #D9A441 | panel over sand | 5.99:1 | pass |
| Result words, "Up you get!" | #FFF4DC | panel over sand | 12.32:1 | pass |
| Primary button label | #1A120A | #C8742C | 5.28:1 | pass |
| Quiet button label | #ECE4D6 | #2A241E | 12.15:1 | pass |
| "How to play" | #D9A441 | #2A241E (panel) | 6.82:1 | pass |
| Disabled label | #A69E93 | #2A241E | 5.79:1 | pass (disabled text is exempt, still readable) |
| "Bonus!" tag | #1A120A | #FF8A24 | 7.85:1 | pass |
| Wave banner title | #D9A441 | banner over sky | 6.25:1 | pass |
| "Wave clear!", "You did it!" | #FFF4DC | banner over sky | 12.88:1 | pass |
| "+1", counter count | #D9A441 | pill #14110F | 8.05:1 | pass |
| "Nice moves!" | #D9A441 | panel over sand | 5.99:1 | pass |
| Friend name / heart over world | #FFF4DC | #14110F outline | 17.21:1 | pass against its outline; cream on sand alone is 1.90:1, so the outline is required |
| Unlit goal arrows (non-text) | #A69E93 | #14110F | 7.10:1 | pass (3:1 for graphics) |

## 9. On-screen words and credit
HearthKeeper (content), `sparring-playtest-copy.md`: "Ready to spar?", "Start", "Step out of orange!", "Hit after it attacks!", "Roll to safety!", "Go!", "Wave 1" to "Wave 4", "Bonus!", "Wave clear!", "You did it!", "Up you get!", "+1", "Nice moves!", "Sparring done!", "Well done, keeper!", "Great dodging!", "Amazing! All three embers!", "Again", "Back to hearth", "How to play" (suggested in their question 4).
Design: the number badges 1, 2, 3 on the teaching card; the goal row numbers "2 / 4" and "6 / 8" (HearthKeeper's example format).

## 10. Open questions
For engineering:
1. Is the stretch wave (wave 4) on in the playtest? The dots row and the 4-wave thresholds depend on it.
2. Can the HUD draw a world-anchored marker (heart and name) over another player, and does it scale with distance?
3. Does the co-op friend see the downed player's "Up you get!" too, or only the heart and name? Proposed: only the heart and name.
4. Where is "seen the teaching card" stored (per player, per save)?
5. Are the embers saved rewards or a score for this session? (Same as HearthKeeper question 2.)
6. Confirm the motion timings in section 7, which are proposals.

For HearthKeeper:
1. Design change: the clean-dodge icon is the Dodge slot roll arrow, not a boot, in the counter, the "+1", "Nice moves!" and the end-screen total and goal row.
2. Teaching pictures: pictures 1 and 2 are Sproutling crops, and picture 3 is a top-down circle with the roll arrow and Shift, rather than the player pictures described in the copy. Is that fine for the words?
3. "You did it!" uses an ember instead of a trophy.
4. Thresholds still need retuning after the playtest (their question 5).
