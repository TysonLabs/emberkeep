# 1-2-3 sword and shield combo with shield finisher: approved review (17 December 2026)

Status: **approved by Tyson on 17 December 2026** ("i like it!"). Tyson also approved putting these clips on `design/ui-pass-1` and writing the engineering issue for the combo.
Made with the game's own playground (`cmd/playground`), model Ironbound, data only. No engine or tooling code was changed. The approved slash v2, slam v2 and Ready clips in `../v2-final/clips/final/` are not changed.

The combo is one continuous motion on the single attack button: **slash down, slash up (slash-back), then a shield finisher**, with no seam or hold between the blows.

## Timing

| Moment | Time from combo start |
|---|---|
| Ready | 0 ms |
| Hit 1: slash down | **332 ms** |
| Hit 2: slash up (slash-back) | **832 ms** (500 ms after hit 1) |
| Hit 3: shield finisher | **1410 ms** (578 ms after hit 2) |
| Back to Ready | **1880 ms** |
| Broken after hit 2: slash up back to Ready | 1160 ms |

The finisher lands a little later than the sword rhythm so the spin has time to read.

## What it looks like

- **Third person:** after the slash up, the character spins a full **360° clockwise** circle, turning to the character's right as seen from above. At 1100 ms the back is turned, which shows it is a full circle. The spin ends at 1410 ms with a square-forward shield slam: the blue-and-gold shield face is squarely forward, and the fist stays behind the shield.
- **First person:** the sword drops out of the way to the lower right, and the shield pulls back to the left (coil at 1140 ms, cocked at 1270 ms) and then drives forward. At 1410 ms it fills the lower middle of the view, bigger and closer to the centre than the normal Shield slam.
- **Broken combo:** if the combo breaks, the next attack is the slash down again. If it breaks after hit 2, the slash up recovers to Ready on its own (`clips/combo_12_broken_after_hit2.json`, back to Ready at 1160 ms).

## Finisher and Shield slam

The shield finisher is part of the combo, a lighter combo shield smack. It is **separate from the Shield slam skill on key 1** (25 damage, 6 x 3 blocks, 6 s cooldown). The finisher's **damage and reach are left open as balance questions** for Tyson, and so is knockback or stagger.

## Note for playback: 1 ms ease "hold" wrap

`HipTwist` and `Twist` are clamped to [-180, 180], so a full turn cannot be keyed past +180. In `clips/combo_123_slash_slashback_shield_finisher.json` (third person) both joints reach **+180 at 1100 ms** with ease **"hold"**, then jump to **-180 at 1101 ms**. +180 and -180 are the same orientation, so the body does not move during that 1 ms; the 1 ms hold stops the ease from sweeping the long way back through 0. Any playback or blending code must keep this wrap, or the spin will unwind.

## Files

| File | What it shows |
|---|---|
| `clips/combo_123_slash_slashback_shield_finisher.json` | The full 1-2-3 combo, third-person keys and the authored `first_person` block, 0-1880 ms |
| `clips/combo_12_broken_after_hit2.json` | Slash down and slash up, then recovery to Ready at 1160 ms, with its `first_person` block |
| `combo_finisher_first_person.mp4` | First person, 60 fps real speed, 1100 x 800 |
| `combo_finisher_third_person.mp4` | Third person, 60 fps real speed, 1100 x 800 |
| `side_by_side_fp_tp.mp4` | First and third person side by side, 60 fps real speed |
| `keyposes_first_person.png` | First person at 0, 332, 410, 565, 832, 910, 1140, 1270, 1410 and 1510 ms |
| `keyposes_third_person.png` | Third person at 332, 832, 910, 1010, 1100, 1210, 1310, 1410, 1470 and 1650 ms |
| `keyposes_third_person_top_spin.png` | Third person from above at 910, 1010, 1100, 1210, 1310 and 1410 ms, showing the clockwise spin |
| `checks/checks_summary.json` | Timeline, spin direction, validator results and first-person, third-person and broken-combo checks |

Both clips carry `"action": "slash"` because they were reviewed as the slash in a copied data folder. To play one, copy `data/` to a folder, put the clip in its `animation/` as `slash.json`, and run `playground -model Ironbound -data DIR -motion slash -view both`.

## Checks

- Validator (`playground -validate`): both clips pass ("OK: 25 data files checked"), re-checked for this commit.
- First person: the fist never shows through the shield (0 fist points in all 113 frames of the combo, and in all 70 frames of the broken combo).
- First person, blade edge vs path: hit 1 max 3.19° over 320-400 ms (1.27° at 333 ms); hit 2 max 7.4° over 820-900 ms (7.4° at 833 ms). Target is 10° or less. **Pass.**
- First person: the shield covers 43.7% of the view at the finisher hit.
- Third person, for reference: edge vs path 10.71° at hit 1 and 10.42° at hit 2. The first-person 10° target is the acceptance check.
