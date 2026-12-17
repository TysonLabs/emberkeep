# Swing v2 re-key and Shield slam v2 draft on rig v2 (17 December 2026)

Status: **draft for Tyson's review. Not final. Not handed to engineering.**
Made on main 7233cd0 (rig v2 #210, #211, #213) with the game's own playground (\`cmd/playground\`), model Ironbound, data only (no engine or tooling code changed).

## Files

| File | What it shows |
|---|---|
| \`swing_fp_draft_vs_rekey.png\` | First person, v2 draft (top) vs re-keyed (bottom) at 0, 150, 220, 290, 332, 410, 480, 570, 660 ms, with onion paths (blue blade tip, purple fist, red edge ticks) |
| \`swing_tp_draft_vs_rekey.png\` | Third person, draft vs re-keyed, same moments |
| \`swing_v2rekey_third_person_front.png\`, \`..._back.png\` | Third-person re-key, front-right and behind |
| \`swing_v2rekey_over_walk.png\` | The re-keyed swing laid over a walk (\`-base walk\`) |
| \`swing_v2rekey_first_person_real_speed.mp4\` / \`..._slow_4x.mp4\` | First person, 60 fps; slow is 4x with labels and onion paths |
| \`swing_v2rekey_third_person_real_speed.mp4\` | Third person, from behind |
| \`ready_v2rekey_both_views.png\` | Ready v2 at 0 and 1200 ms, third and first person |
| \`slam_fp_v1_vs_v2draft.png\`, \`slam_tp_v1_vs_v2draft.png\` | Shield slam, shipped v1 vs v2 draft, first and third person |
| \`slam_v2rekey_first_person_keys.png\`, \`slam_v2rekey_third_person_side.png\` | Shield slam v2 draft sheets |
| \`slam_v2draft_first_person_real_speed.mp4\` / \`..._slow_4x.mp4\`, \`slam_v2draft_third_person_real_speed.mp4\` | Shield slam v2 draft clips |
| \`clips/rekey/slash.json\`, \`ready.json\`, \`slam.json\` | The re-keyed clips. Use as a \`-data\` folder's \`animation/\` files (each must be named after its action) |
| \`clips/draft/\` | The v2 draft (\`slash\`, \`ready\`) and shipped v1 \`slam\`, for comparison |

To play: copy \`data/\` to a folder, drop the three \`clips/rekey/*.json\` into its \`animation/\`, then
\`playground -model Ironbound -data DIR -motion slash -view both -onion paths\`.

## Swing (timing unchanged: wind-up 220, strike 140, recover 300, hit 332, back to Ready 660)

### Third person (key: what changed from the draft)
- **Wrist split** (rig v2 renamed the joints): the draft's \`Wrist\` (old prototype wrist pitch) is now \`WristBend\` up to its ±70 limit, and the rest stays on the grip turn \`Wrist\`: hit −119 → WristBend −65 + Wrist −54; follow-through −130 → −70 + −60; settle −125 → −65 + −60. Chamber −24, hips-lead −20, extend −33 go wholly to WristBend.
- **Small snap with roll**: WristRoll 10 / 10 / 0 / −10 / −30 / −25 and ForearmRoll 10 / 10 / 0 / −10 / −35 / −30 at 150 / 220 / 290 / 332 / 410 / 480 (draft WristRoll was 10 / 10 / 0 / −20 / −65 / −55, now shared between forearm and wrist).
- **Hips → belly → chest chain**: the draft's Twist 45 / 38 / 10 / −12 / −40 / −34 becomes Twist 33 / 30 / 12 / −4 / −26 / −22 plus ChestTwist 12 / 10 / −2 / −8 / −14 / −12, so the chest turns a beat after the belly. HipTwist unchanged (10 / −8 / −16 / −18 / −24 / −20). ChestLean −2 / 0 / 2 / 4 / 4 / 3.
- **Shoulder blade carries the arm**: ShoulderUpR 15 / 18 / 10 / 0 / −5 / −3 (lifted into the chamber, drops through the cut), ShoulderFwdR −10 / −12 / 10 / 22 / 20 / 12 (drawn back, then reaches into the hit).
- **AutoBendOff 1** on every key from 150 to 480; 0 at the start and end keys so it blends back for Ready.
- Left arm, legs and every other value as in the draft. Left hand: no wrist keys.

### First person (the pinwheel fix)
- The draft spun the whole arm with the placement \`roll\` (+36 → −98 → −135 in 190 ms), so the blade turned about the grip. The re-key keeps placement roll small (28 → 12 → 0 → −15) and moves the **fist** along the diagonal instead: right-arm placement up/out 0.32/0.05 (150) → 0.36/0.03 (220) → 0.30/−0.10 (290) → −0.05/−0.40 (332) → −0.30/−0.80 (410) → −0.40/−0.55 (480) → −0.15/0.10 (570).
- Blade aimed away from the eye through the cut so the edge leads and the flat is not shown: grip Wrist −25 / −30 / −60 / −80 / −90 / −80 / −55; WristBend 15 / 12 / 0 / −30 / −45 / −35 / −10; WristRoll 10 / 10 / −20 / −35 / −30 / −25 / −5; ForearmRoll · / · / −5 / −20 / −25 / −20 / · (· follows the third-person key); ElbowR 85 / 85 / 70 / 55 / 55 / 60 / 70; ShoulderUpR 12 / 15 at the chamber, ShoulderFwdR 10 / 20 / 15 through the cut; AutoBendOff 1 (0.5 at 570). Scale 0.75 at the hit (draft 0.7).
- First-person keys do not set the chest or shoulder joints after 290 ms except as listed, so they follow the third-person chest; that is deliberate here (see tooling log item 6).

### Check results
- **No pinwheel.** The fist now travels about 450 px across the screen with the tip; the blade turns about 45° on screen through the cut (draft: about 170° about a still fist).
- **Edge leads and the flat is hidden at the hit** (thin blade from 300 to 340 ms).
- **Edge ticks:** they run along the tip path on the upper two-thirds of the cut (150 to about 310 ms). From about 320 to 410 ms they still turn 25–45° off the path (the edge faces down while the blade moves down-left), and at the low end of the follow-through they turn across it. **Not yet a full pass.** Rolls and the grip twist did not fix it (all three joints re-aim the blade rather than spin it about its length); steepening the path moved the hand off-screen at the hit. Next step: a key at about 360 ms and a less leftward follow-through, or a blade-aim control (#201 nice-to-have).
- Third person: reads as a diagonal forehand cut with the hips leading and the chest following; edge ticks follow the path.
- Over a walk: the legs keep the stride, the upper body cuts cleanly.

## Ready v2 (2.4 s loop)
- Third person: grip \`Wrist\` 10 (as shipped) both keys; WristBend −3 → 4, WristRoll 5 → −5, ForearmRoll 3 → −3, ChestTwist 0 → 1.5 (replaces the draft's Twist 15 → 16.5), ElbowR 60 → 62, ElbowL 75 → 76.5. No AutoBendOff, so the stance matches shipped Ready.
- First person: grip Wrist −40 both keys; WristBend −2 → 3, WristRoll 3 → −3.
- **Walking:** the layer mask keeps the arms (weight 1) while walking, so the tilt keeps playing; it is ±5° of roll and ±3.5° of bend, which is hardly visible. Not a problem for now. If it shows in review, the ask for #202 would be: "a per-clip option, for example \`\"still_only\": true\`, so a looping stance holds its first key while the body moves (walk, run, sprint)". Not filed.

## Shield slam v2 draft (timing unchanged: wind-up 260, strike 120, recover 420, hit 362, end 800)
Third person: wind up, plant, slam, recover.

| ms | key | HipTwist | Twist | ChestTwist | Lean | ChestLean | ShoulderFwdL | ShoulderUpL | ArmL | ArmOutL | ElbowL | ArmR | ElbowR | legs (upper-layer shifts) |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 0 | start | · | · | · | · | · | · | · | · | · | · | · | · | · |
| 160 | coil | −8 | −22 | −10 | −4 | −3 | −12 | 8 | 35 | −15 | 130 | 20 | · | KneeL 6, KneeR 8 |
| 260 | plant: hips lead | 6 | −28 | −14 | −2 | −2 | −15 | 6 | 30 | −20 | 140 | 15 | · | HipL 8, KneeL 12, KneeR 10 |
| 362 | hit: slam | 14 | 14 | 10 | 14 | 6 | 25 | 0 | 90 | 0 | 0 | −20 | 90 | HipL 10, KneeL 18, HipR −6, KneeR 4 |
| 380 | strike ends | 14 | 15 | 12 | 15 | 8 | 25 | 0 | 90 | 0 | 0 | −20 | 90 | as hit |
| 540 | settle | 8 | 8 | 4 | 8 | 3 | 10 | · | 75 | 0 | 25 | 0 | 80 | HipL 5, KneeL 10 |
| 800 | end | · | · | · | · | · | · | · | · | · | · | · | · | · |

(ShoulderFwdR 8 / 10 / −10 / −10 at 160 / 260 / 362 / 380, ArmOutR 10 at the hit, as the shipped counter.) The left hand gets no wrist.

First person: the shipped block plus a coil key at 150 ms (left placement forward −0.16, up 0.05, out 0.24; right up −0.3, out 0.2, roll 15) and a stronger punch at the hit (left forward 0.20, was 0.15; ShoulderFwdL 6). Every first-person key sets the chest and shoulder-blade joints to 0 so the third-person chest does not turn the viewmodel.

**Fist check:** "fist hidden by the shield" at every sampled frame (13 frames across the 4x slow export, plus 150, 260, 362 and 480 ms). Shield on screen at the hit: 40% (shipped 43%).

## Tooling friction log (for the tooling comparison)

| # | Wanted | Had to do instead | Time | Blocked? |
|---|---|---|---|---|
| 1 | A number for "edge vs path" per frame (angle off the tip path) | Judge 1-px red ticks by eye; render single full-size frames and crop them side by side | ~25 min | No, but it is why the swing's 320–410 ms segment is not proven |
| 2 | Pose and key in the editor (P, K, easing graph) | The box has no interactive display (xvfb only), and the CLI has no "set joint / add key" flags, so every change was a JSON edit by script plus a re-render (10–20 s each) | ~30 min | No (environment limit, not the tool) |
| 3 | Keep \`slash_v2.json\` beside \`slash.json\` to A/B | Clip files must be named after their action, and a \`-data\` folder must hold every clip, so each version needs a full copy of \`data/\` | ~5 min | No |
| 4 | A clean first-person sheet with \`-out -cam first\` | \`-out\` refuses \`-cam first\`; use \`-snap -at\` | ~2 min | No |
| 5 | Clean third-person snaps | \`-snap\` in third person draws the key-help panel over the character; used \`-out\` sheets instead | ~5 min | No |
| 6 | First-person keys that only set what they list | First-person keys inherit the new chest and shoulder-blade joints from the third-person keys without warning; the slam's shield dropped to 9% on screen at the hit until every first-person key set them to 0 | ~10 min | No, but it could have shipped a broken first-person slam |
| 7 | One control that turns the blade about its own length (edge direction) | \`WristRoll\`, \`ForearmRoll\` and \`GripTwistR\` all re-aim the blade; no doc says which axis each uses in the viewmodel; trial and error | ~15 min | Partly: it is why the edge ticks do not fully line up |
| 8 | Onion paths for a time range (just the cut, 220–410 ms) | The path covers the whole action, recovery included, so two arcs cross and it is hard to tell which is the cut | ~5 min | No |
| 9 | Machine-readable checks (fist readout, shield %, edge angle) as text or JSON | Read the readout from cropped frames by eye | ~5 min | No |
| 10 | A warning when the chosen model has no shield | The default model (Wayfarer) has none; the fist check just says "no shield in the left hand", easy to miss; early swing renders used it | ~5 min | No |

Total friction: about 1 h 45 min. Hard blockers: none. Items 1 and 7 are the reasons the swing is not a full pass yet.
