# Slash v2 and Shield slam v2: final review (17 December 2026)

Status: **final candidate for Tyson's review.** Nothing here has been handed to engineering.
Made with the game's own playground (`cmd/playground`), model Ironbound, data only. No engine or tooling code was changed.

- **Previous** = the v2 re-key draft in `../v2-rekey/clips/rekey/` (copied to `clips/previous/`).
- **Final** = `clips/final/`. The final slash is the chosen candidate `clamp.json`: third person as tuned in this pass (the only third-person change from the previous draft is `BladeEdgeR` at 290 / 332 / 410 / 480 ms: 0 / −20 / −80 / −20), plus the candidate's first-person values.
- The slam and Ready are byte-identical to the previous draft. The slam was not re-keyed.

## Files

| File | What it shows |
|---|---|
| `slash_fp_previous_vs_final.png` | **First person, slash:** previous (left of each pair) vs final (right) at 220, 290, 320, 332 (hit), 370 and 410 ms. Cropped to the view; warning lines removed |
| `slash_tp_previous_vs_final.png` | **Third person, slash:** previous vs final at 150, 290, 332 (hit), 370, 410 and 660 ms, camera pulled back to 12 blocks so the whole body shows |
| `slam_tp_final.png` | **Third person, slam:** final (= previous draft) at 0, 160, 260, 362 (hit), 540 and 800 ms |
| `slash_fp_previous_vs_final_real_speed.mp4` | First person, previous vs final, side by side, 60 fps real speed, cropped clean with a time counter |
| `slash_tp_previous_vs_final_real_speed.mp4` | Third person, previous vs final, side by side, 60 fps real speed |
| `slam_tp_final_real_speed.mp4` | Third person slam, 60 fps real speed |
| `clips/previous/`, `clips/final/` | `slash.json`, `slam.json`, `ready.json` for each version. To play, copy `data/` to a folder, drop the three files into its `animation/`, and run `playground -model Ironbound -data DIR -motion slash -view both` |
| `checks/*.json` | Raw `-check` output: slash previous and final at 300, 320, 332, 370, 400 ms and every frame; slam every frame (previous and final are the same clip) |

## Result at a glance

- **First person, edge vs path, contact window 320–400 ms:** previous max **61.5°**, final max **3.2°**. Target was ≤ 10°. **Pass.**
- Third person, same window: previous max 77.4°, final max 10.7° (10.7° is at the 333 ms frame; 10.0° at the 332 ms hit).
- The slash fist stays hidden by the shield at every frame, and no foot slides, in both versions.

## Changed first-person values (slash, previous → final)

Only these first-person values changed. Every other first-person key and value is the same as the previous draft.

| Key (ms) | Value | Previous | Final |
|---|---|---|---|
| 290 arm extends | `right.forward` | 0.05 | 0.0 |
| 290 arm extends | `right.up` | 0.3 | 0.25 |
| 290 arm extends | `right.out` | −0.1 | −0.05 |
| 290 arm extends | `right.pitch` | −8 | −1 |
| 290 arm extends | `BladeEdgeR` | (not set) | −30 |
| 332 hit: wrist snaps | `right.forward` | 0.12 | 0.22 |
| 332 hit: wrist snaps | `right.up` | −0.05 | 0.05 |
| 332 hit: wrist snaps | `right.out` | −0.4 | −0.5 |
| 332 hit: wrist snaps | `right.roll` | 0 | −4 |
| 332 hit: wrist snaps | `ElbowR` | 55 | 65 |
| 332 hit: wrist snaps | `BladeEdgeR` | (not set) | −60 |
| 410 follow-through | `right.up` | −0.3 | −0.275 |
| 410 follow-through | `right.pitch` | −12 | −22 |
| 410 follow-through | `BladeEdgeR` | (not set) | −60 |

Third person, for completeness: `BladeEdgeR` added at 290 (0), 332 (−20), 410 (−80) and 480 (−20). Nothing else in third person changed.

### Every first-person value in the final slash

| ms | key | joints | right placement | left placement | ease |
|---|---|---|---|---|---|
| 0 | Ready | Twist 0, Lean 5, ArmR 60, ArmOutR 0, ElbowR 75, ArmL 60, ArmOutL 0, ElbowL 75, Wrist −40 | · | · | in-out |
| 150 | chamber | Twist 0, Lean 5, ArmR 60, ArmOutR 0, ElbowR 85, ArmL 60, ArmOutL 0, ElbowL 75, Wrist −25, WristBend 15, WristRoll 10, ShoulderUpR 12, AutoBendOff 1 | forward −0.05, up 0.32, out 0.05, pitch 0, roll 25 | out 0.05 | in-out |
| 220 | hips lead | Twist 0, Lean 5, ArmR 60, ArmOutR 0, ElbowR 85, ArmL 60, ArmOutL 0, ElbowL 75, Wrist −30, WristBend 12, WristRoll 10, ShoulderUpR 15, AutoBendOff 1 | forward −0.08, up 0.36, out 0.03, pitch −2, roll 28 | out 0.1, forward −0.05 | in |
| 290 | arm extends | Twist 0, Lean 5, ArmR 60, ArmOutR 0, ElbowR 70, ArmL 60, ArmOutL 0, ElbowL 75, Wrist −60, WristBend 0, WristRoll −20, ForearmRoll −5, ShoulderFwdR 10, AutoBendOff 1, **BladeEdgeR −30** | forward 0.0, up 0.25, out −0.05, pitch −1, roll 12 | out 0.12, forward −0.05 | linear |
| 332 | hit: wrist snaps | Twist 0, Lean 5, ArmR 60, ArmOutR 0, **ElbowR 65**, ArmL 60, ArmOutL 0, ElbowL 75, Wrist −80, WristBend −30, WristRoll −35, ForearmRoll −20, ShoulderFwdR 20, AutoBendOff 1, **BladeEdgeR −60** | forward 0.22, up 0.05, out −0.5, pitch −10, roll −4, scale 0.75 | out 0.12, forward −0.05 | out |
| 410 | follow-through | Twist 0, Lean 5, ArmR 60, ArmOutR 0, ElbowR 55, ArmL 60, ArmOutL 0, ElbowL 75, Wrist −90, WristBend −45, WristRoll −30, ForearmRoll −25, ShoulderFwdR 15, AutoBendOff 1, **BladeEdgeR −60** | forward 0.08, up −0.275, out −0.8, pitch −22, roll −15, scale 0.8 | · | out |
| 480 | settle low | Twist 0, Lean 5, ArmR 60, ArmOutR 0, ElbowR 60, ArmL 60, ArmOutL 0, ElbowL 75, Wrist −80, WristBend −35, WristRoll −25, ForearmRoll −20, AutoBendOff 1 | up −0.4, out −0.55, roll −12 | · | in-out |
| 570 | rise at the right | Twist 0, Lean 5, ArmR 60, ArmOutR 0, ElbowR 70, ArmL 60, ArmOutL 0, ElbowL 75, Wrist −55, WristBend −10, WristRoll −5, AutoBendOff 0.5 | up −0.15, out 0.1, roll −5 | · | in-out |
| 660 | back to Ready | Twist 0, Lean 5, ArmR 60, ArmOutR 0, ElbowR 75, ArmL 60, ArmOutL 0, ElbowL 75, Wrist −40 | · | · | · |

Timing is unchanged: wind-up 220, strike 140, recover 300, hit 332, back to Ready 660 ms.

## Edge-angle table (slash, edge vs path in degrees)

From `-check -at 300,320,332,370,400`. The limit in `data/checks/checks.json` is 15°; the design target for the cut is ≤ 10°.

| View | Version | 300 ms (before window) | 320 ms | 332 ms (hit) | 370 ms | 400 ms | Max in 320–400 ms (every frame) |
|---|---|---|---|---|---|---|---|
| First person | previous | 48.0 | 52.5 | 54.6 | 60.8 | 61.5 | **61.5** (at 400) |
| First person | **final** | 14.6 | 7.7 | 3.1 | 2.1 | 2.6 | **3.2** (at 350) |
| Third person | previous | 14.5 | 18.8 | 28.6 | 67.1 | 77.4 | **77.4** (at 400) |
| Third person | **final** | 13.6 | 5.7 | 10.0 | 3.2 | 1.7 | **10.7** (at 333) |

Every-frame first-person final values in the window: 333 ms 1.3°, 350 ms 3.2°, 367 ms 2.2°, 383 ms 2.2°, 400 ms 2.6°.
The 300 ms frame (14.6°, first person) is just before the contact window and under the 15° limit.

### Contact window note

The measured contact window is **320–400 ms**. At the next frame, 417 ms, the first-person angle jumps from 2.6° to 26.0° (third person 1.7° to 164.3°). That jump comes **after the hit** (332 ms). It is **not confirmed** to be the pull-back direction flip, and it was not investigated further, as decided. Values after 400 ms are not part of the pass/fail window.

## Slam check results

The slam is the same clip as the previous draft (byte-identical), run through the same checks, every frame at 60 fps (49 frames, 0–800 ms):

| Check | Result |
|---|---|
| Fist never shows through the shield (first person) | **Pass.** "fist hidden by the shield" at all 49 frames |
| Shield on screen (first person) | 15.0% at the lowest (150 ms, coil) to 39.9% at the highest (367 ms, at the hit) |
| Foot sliding | **Pass.** 0 blocks on both feet at every frame |
| First-person keys inheriting third-person body joints | None (every slam first-person key sets the chest and shoulder-blade joints) |
| Warnings | None |

The slam's edge-vs-path numbers are for the sword in the right hand, not the shield, so they are not a slam pass/fail.

## Friction log (tooling)

| # | Problem | What happened | Effect |
|---|---|---|---|
| 1 | `BladeEdgeR` roll can't fix a path angle on its own | `BladeEdgeR` spins the blade about its length, but the angle that was off was mostly the hand's path and aim through the lower cut. Getting under 10° needed the `right` placement (forward, up, out, pitch, roll) and `ElbowR` changed together with `BladeEdgeR` | Tuning took many rounds; done with a script search because there is no interactive display |
| 2 | `-add-key` restarts easing | Adding a key between two existing keys changes the easing of the segment, so the motion around the new key shifts even when the new key copies the pose | Avoided adding keys; tuned existing keys only |
| 3 | `-data` and `-clip` give different numbers | The same clip checked through a `-data` folder and loaded with `-clip` reported different edge angles | All numbers in this README come from one route: a `-data` folder holding the clip as `animation/slash.json` |
| 4 | `-frames-out` isn't repeatable | Two runs with the same inputs give frames that differ slightly pixel by pixel | Could not prove "identical" by comparing pixels; compared clip data and `-check` numbers instead |
| 5 | `-snap` title bug | The title drawn on `-snap` output can name the wrong motion/version (for example "slash_v2" on a later version) and the snap also draws warning and readout lines over the view | Built the review sheets and videos from `-frames-out` frames with our own titles and captions, and removed the warning and readout lines |
| 6 | Inheritance warning left in place | `_check` reports 17 "first person follows third-person …" warnings on the slash (ChestTwist, ChestLean, ShoulderUpR and ShoulderFwdR from third-person keys 2–7), in both the previous draft and the final. Clearing them, either by setting those joints to 0 or by copying the third-person values into the first-person keys, changed the approved wind-up and recovery motion. **Decision: keep the warning and keep the approved wind-up and recovery as they are.** The warnings are listed in `checks/slash_final_every_frame.json` | None on the final motion; the first-person viewmodel keeps the approved wind-up and recovery |

Also noted earlier: `-out` refuses `-cam first`, so first-person frames come from `-frames-out`.
