# Melee animation v2: a more human sword swing with a wrist

Design, 17 December 2026. Status: **proposal for Tyson's review**. Nothing here is built in the game. It revises the sword Swing (and the Ready stance) from [melee_animation.md](melee_animation.md), which stays as the v1 record.

Tyson asked for the blocky art to stay, but to feel more human, with wrist movement and a sword attack closer to how a real sword fighter slashes (17 December 2026).

## Review material

All in `design/animation/review/v2/`. Every picture is rendered by the game's own playground (`cmd/playground`) with the Ironbound model, from main d3f003a (0.4.0), plus the local design wrist prototype (`clips/wrist_v2_prototype.patch`).

| File | What it shows |
|---|---|
| `swing_v2_third_person_keys.png` | Third-person key poses, 8 panels with labels and ms, gold ghosted blade path (sword tip) |
| `swing_v2_first_person_keys.png` | First-person key poses at the same keys |
| `swing_v1_vs_v2.png` | v1 (in the game now) against v2 at matching times, third and first person |
| `slash_back_phase2_contact_sheet.png` | Phase 2 slash-back, third person, first draft |
| `swing_v2_{third,first}_person_{real_speed,slow_4x}.{mp4,gif}` | The v2 swing on its own |
| `swing_v1_vs_v2_{third,first}_person_{real_speed,slow_4x}.{mp4,gif}` | v1 and v2 side by side |
| `clips/slash_v2.json`, `clips/ready_v2.json` | The v2 clip drafts (need the wrist prototype to load) |
| `clips/slash-back_phase2_draft.json` | Phase 2 draft, third person only |
| `clips/wrist_v2_prototype.patch` | The wrist prototype for engineering, against main d3f003a |

The videos are 1280x720. MP4 real speed is 60 fps, slow is the same frames at 15 fps (4x slow). GIFs are 960x540: real speed 25 fps, slow about 14 fps. Each clip runs from 0 to 660 ms plus a short hold, about 0.87 s at real speed. A timeline bar marks the hit at 332 ms.

## 1. What changes, in short

- **A diagonal forehand cut, high right to low left**, instead of v1's sweep from beside the shoulder across to the left.
- **The body leads**: the hips start to turn toward the target before the shoulders, the shoulders before the arm, and the wrist is last. That is overlapping action, the way a real cut works.
- **The wrist cocks back in the chamber, then snaps and rolls through the cut**, so the edge leads and the blade turns over in the follow-through.
- **A small weight shift**: the knees bend a little and the weight moves onto the front foot through the cut.
- **The shield stays in guard** and moves only a little, as a counter to the sword arm.
- **Ready gets a slow blade tilt** (a 2.4 s loop) from the wrist and forearm, while standing still only.
- **Timing is unchanged.** Wind-up 220 ms, strike 140 ms, recovery 300 ms, **hit at 332 ms**, back to Ready at 660 ms. Swing stays 10 damage, 4.5 blocks reach, 130 degree sector. The hit frame did not need to move.

## 2. The new wrist

### What the rig has today

- `hand_r` exists, a child of `forearm_r`, but it carries no mesh of its own: the fist is the bottom of `forearm.vox`. So turning `hand_r` today turns the sword but not the fist.
- `Wrist` turns `hand_r` on one axis only (pitch: positive raises the blade). There is no forearm or wrist roll, so the blade's flat cannot turn on its own.
- `hand_r`'s pivot is at the grip, 1.5/16 block above the end of the forearm.
- The left hand (`hand_l`) holds the shield. **Decision: the left hand gets no wrist.** It keeps holding the shield as today.

### Proposed right-hand wrist (as in the prototype)

| Item | Proposal |
|---|---|
| Bone | `hand_r`, unchanged name and parent (`forearm_r`) |
| Pivot | Moved to the wrist, the top of the fist: 3/16 block above the end of the forearm (10/32 block below the elbow). The fist is split off the forearm mesh at that line and drawn on `hand_r`, so the fist turns with the wrist |
| Held items | The sword grip stays where it is: held items are shifted 1.5/16 block down from the new pivot |
| Joint `Wrist` | Existing pitch, −180 to 180, unchanged |
| New joint `WristRoll` | Rolls `hand_r` about the forearm's long axis. Range −90 to 90. Positive turns the blade's tip to the right. Only keys set it |

The blocky look is kept: the cut is at a voxel boundary, so no new shapes are drawn. At rest the arm looks exactly as it does today.

### Old wrist auto-bend

Today the wrist also bends on its own with the elbow: past `wristFree` (0.35 rad) of elbow bend it takes up `wristGive` (0.8) of the rest, so a runner's bent arm does not point the sword at the sky (`internal/pose/bones.go`). **Decision: the old auto-bend stays for now.** Engineering should test it together with the new wrist and drop it if it fights the snap. See open question 1.

## 3. Swing v2, third person

Angles are in degrees, in the joints of `docs/animation.md`. A dot means the key leaves the joint out, so it follows Ready. Leg values are shifts added on top of the walk or stand, as the layer is `upper`. Easing is the easing out of that key.

| ms | key | ease | Twist | Lean | HipTwist | ArmR | ArmOutR | ElbowR | Wrist | WristRoll | ArmL | ArmOutL | ElbowL | HipR | KneeR | HipL | KneeL |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 0 | Ready | in-out | · | · | · | · | · | · | · | · | · | · | · | · | · | · | · |
| 150 | chamber | in-out | 45 | -3 | 10 | 110 | -30 | 70 | -24 | 10 | 65 | 10 | 80 | -5 | 12 | · | · |
| 220 | hips lead | in | 38 | -1 | -8 | 115 | -30 | 75 | -20 | 10 | 60 | 12 | 85 | -3 | 8 | · | 4 |
| 290 | arm extends | linear | 10 | 4 | -16 | 105 | -32 | 40 | -33 | 0 | 50 | 18 | 95 | · | · | · | 10 |
| 332 | hit: wrist snaps | out | -12 | 8 | -18 | 72 | -35 | 10 | -119 | -20 | 45 | 20 | 100 | 4 | · | 5 | 14 |
| 410 | follow-through | out | -40 | 10 | -24 | 30 | -40 | 25 | -130 | -65 | 55 | 15 | 85 | 6 | · | 6 | 14 |
| 480 | settle | in-out | -34 | 8 | -20 | 34 | -38 | 30 | -125 | -55 | 55 | 15 | 85 | 4 | · | 4 | 10 |
| 660 | back to Ready |  | · | · | · | · | · | · | · | · | · | · | · | · | · | · | · |

No third-person key uses a position offset; the whole motion is joint turns plus the small leg shifts.

### Blade path, third person

1. **Ready (0 ms).** Sword up in front, shield in guard.
2. **Chamber (150 ms).** The blade is cocked back over the right shoulder, the wrist bent back, the shoulders turned right (Twist 45). The knees bend a little. Slow in.
3. **Hips lead (220 ms, end of wind-up).** The hips have started to turn toward the target (HipTwist 10 to −8) while the blade is still back. This is the anticipation before the cut.
4. **Arm extends (290 ms).** The shoulders follow, the arm straightens (ElbowR 75 to 40) and the blade lags behind the hand, wrist still bent back (Wrist −33). Fast.
5. **Hit: wrist snaps (332 ms).** The arm is nearly straight (ElbowR 10), the wrist snaps forward (Wrist −119) and rolls (WristRoll −20), so the edge leads. The blade crosses the front on a downward diagonal. Damage lands here.
6. **Follow-through (410 ms).** The blade carries past to low left; the wrist turns over (WristRoll −65). Ease out.
7. **Settle (480 ms).** A short settle, blade low left.
8. **Back to Ready (660 ms).** A controlled return, the blade coming back up.

## 4. Swing v2, first person

The first-person block uses the viewmodel placement (`forward`, `up`, `out` in blocks; `pitch`, `roll` in degrees; `scale`). The same clock as third person, same hit at 332 ms.

| ms | key | ease | ElbowR | Wrist | WristRoll | ElbowL | right arm placement | left arm placement |
|---|---|---|---|---|---|---|---|
| 0 | Ready | in-out | 75 | -40 | 0 | 75 | · | · |
| 150 | chamber | in-out | 80 | -20 | 15 | 78 | forward -0.05, up 0.35, out 0.08, pitch -12, roll 30 | out 0.05 |
| 220 | hips lead | in | 82 | -15 | 15 | 80 | forward -0.08, up 0.4, out 0.06, pitch -16, roll 36 | out 0.1, forward -0.05 |
| 290 | arm extends | linear | 75 | -25 | 0 | 80 | forward 0.05, up 0.3, out -0.05, pitch -5, roll -30 | out 0.12, forward -0.05 |
| 332 | hit: wrist snaps | out | 75 | -70 | -25 | 80 | forward 0.12, up 0.02, out -0.3, pitch -16, roll -98, scale 0.7 | out 0.12, forward -0.05 |
| 410 | follow-through | out | 75 | -80 | -60 | 75 | forward 0.05, up -0.32, out -0.25, pitch -20, roll -135, scale 0.8 | · |
| 480 | settle low | in-out | 75 | -60 | -40 | 75 | up -0.95, out 0.7, roll -100 | · |
| 570 | rise at the right | in-out | 75 | -45 | -10 | 75 | up -0.4, out 0.3, roll -20 | · |
| 660 | back to Ready |  | 75 | -40 | 0 | 75 | · | · |

- The blade starts at the right edge. It rises at the right edge and cocks back (150–220 ms), comes up and over (290 ms), then sweeps down across the lower middle, edge leading (332 ms), and carries low left (410 ms).
- At the hit the sword is drawn smaller (scale 0.7) so the blade tip stays visible, as v1 does (0.65).
- Recovery drops the sword low (480 ms), brings it back up at the right edge (570 ms), and is back at Ready at 660 ms. v1's return turns the blade back below the screen; v2 rises at the right instead.
- The shield at the left moves out only 0.05–0.12 blocks: it stays in guard. The approved first-person shield rule still holds: **the fist never shows through the shield**.

## 5. Ready v2: a slow blade tilt

A 2.4 s loop, in-out easing, small moves only.

Third person:

| ms | key | ease | Twist | Lean | HipTwist | ArmR | ArmOutR | ElbowR | Wrist | WristRoll | ArmL | ArmOutL | ElbowL | HipR | KneeR | HipL | KneeL |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 0 | Ready, blade out | in-out | 15 | 5 | · | 30 | 25 | 60 | 7 | 5 | 50 | 15 | 75 | -10 | 10 | 15 | 8 |
| 1200 | Ready, blade in | in-out | 16.5 | 5 | · | 30 | 25 | 63 | 14 | -5 | 50 | 15 | 76.5 | -10 | 10 | 15 | 8 |
| 2400 | Ready, blade out |  | 15 | 5 | · | 30 | 25 | 60 | 7 | 5 | 50 | 15 | 75 | -10 | 10 | 15 | 8 |

First person:

| ms | key | ease | ElbowR | Wrist | WristRoll | ElbowL | right arm placement | left arm placement |
|---|---|---|---|---|---|---|---|
| 0 | Ready | in-out | 75 | -42 | 3 | 75 | · | · |
| 1200 | Ready, blade in | in-out | 75 | -37 | -3 | 75 | · | · |
| 2400 | Ready |  | 75 | -42 | 3 | 75 | · | · |

**Decision: the Ready blade tilt plays only while standing still. Walking keeps the walk cycle's arms.** Today `docs/animation.md` says the body takes Ready in fighting mode standing or walking, so this needs a small rule: while walking, hold the loop's first key (the still Ready) instead of running the loop. See open question 3.

## 6. Phase 2 (after the Sparring playtest): slash-back, the second swing

**Not for the Sparring playtest.** A rising cut back the other way, low left to high right, so two swings in a row read as a figure eight. Same timing as the Swing: wind-up 220 ms, hit 332 ms, end 660 ms. Third person only so far; first-person keys are not made yet.

| ms | key | ease | Twist | Lean | HipTwist | ArmR | ArmOutR | ElbowR | Wrist | WristRoll | ArmL | ArmOutL | ElbowL | HipR | KneeR | HipL | KneeL |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 0 | Ready | in-out | · | · | · | · | · | · | · | · | · | · | · | · | · | · | · |
| 150 | low chamber, left | in-out | -40 | 6 | -12 | 25 | -50 | 70 | -115 | 75 | 45 | 20 | 95 | · | · | · | 10 |
| 220 | hips lead | in | -34 | 5 | 6 | 22 | -50 | 75 | -118 | 80 | 45 | 20 | 95 | · | · | · | 8 |
| 290 | arm extends | linear | -5 | 3 | 14 | 55 | -40 | 40 | -135 | 45 | 50 | 18 | 90 | · | · | · | · |
| 332 | hit: rising cut | out | 12 | 2 | 16 | 95 | -30 | 15 | -118 | 20 | 55 | 15 | 85 | · | 8 | · | · |
| 410 | follow-through, high right | out | 40 | -2 | 18 | 150 | -25 | 40 | -60 | 20 | 60 | 12 | 80 | · | 6 | · | · |
| 480 | settle | in-out | 35 | -1 | 15 | 140 | -25 | 50 | -50 | 15 | 60 | 12 | 80 | · | · | · | · |
| 660 | back to Ready |  | · | · | · | · | · | · | · | · | · | · | · | · | · | · | · |

**Combo window (proposal for engineering).** A second click during **400–660 ms** of the first swing queues slash-back, which starts at the first swing's end (660 ms). A click before 400 ms or after 660 ms does nothing new: after 660 ms it starts a normal Swing. Today a new swing can only start after the previous one ends (`cmd/emberkeep/fight.go`), so this needs an input queue. slash-back would be a new action, so it needs a clip registered for it; the damage and reach are proposed to be the same as the Swing until tested.

Contact sheet: `review/v2/slash_back_phase2_contact_sheet.png`.

## 7. Shield slam: direction only

Shield slam should follow the same ideas, without keys yet: the shield arm draws back a little with the body coiling, the hips and shoulder lead, the shield punches straight forward with the arm extending and the body stepping into it, then a short settle and a controlled return to guard. The left hand has no wrist, so the shield stays square to the forearm; the life comes from the shoulder, elbow and body. The sword hand can counter a little. Timing stays as today (wind-up 260 ms, hit 362 ms, end 800 ms).

## 8. Changes from v1

| | v1 (in the game now) | v2 (proposed) |
|---|---|---|
| Path | Sword drawn back beside the shoulder, sweeps across right to left | Diagonal forehand cut, high right to low left |
| Wrist | One axis, follows the arm; fist does not turn | Cocks back, snaps at the hit, rolls over in the follow-through; fist turns with it |
| Body | Shoulders turn with the arm | Hips lead, then shoulders, then arm, then wrist |
| Legs | None | Small knee bend and weight shift |
| Shield arm | Still | Small counter-move, stays in guard |
| Keys (third person) | 5 | 8 |
| Ready | Still pose | Slow 2.4 s blade tilt while standing still |
| Timing, hit, damage, reach | 220 / 140 / 300 ms, hit 332 ms, 10 damage, 4.5 blocks | Unchanged |

v1 third-person keys, for reference:

| ms | key | ease | Twist | Lean | HipTwist | ArmR | ArmOutR | ElbowR | Wrist | WristRoll | ArmL | ArmOutL | ElbowL | HipR | KneeR | HipL | KneeL |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 0 | start | in-out | · | · | · | · | · | · | · | · | · | · | · | · | · | · | · |
| 220 | wind-up ends | in-out | 45 | -4 | · | 140 | 40 | 70 | -30 | · | · | · | · | · | · | · | · |
| 332 | hit | in-out | 0 | 6 | · | 60 | 60 | 90 | -90 | · | · | · | · | · | · | · | · |
| 360 | follow-through | in-out | -30 | 6 | · | 40 | -20 | 130 | -90 | · | · | · | · | · | · | · | · |
| 660 | end |  | · | · | · | · | · | · | · | · | · | · | · | · | · | · | · |

## 9. Decisions recorded (17 December 2026)

1. Second swing (slash-back): phase 2, after the Sparring playtest. Combo window proposal: a second click during 400–660 ms of the first swing queues slash-back, starting at the first swing's end. Proposal for engineering.
2. The left hand gets no wrist. It holds the shield.
3. The Ready blade tilt plays only while standing still. Walking keeps the walk cycle's arms.
4. The old wrist auto-bend stays for now; engineering tests it with the new wrist and drops it if it fights the snap.
5. Shield slam: direction only, no keys yet.
6. 2026-12-17: Dodge roll (Tyson approved): a roll tucks everything, arms included; an attack that is playing crossfades into the roll over 80 ms. Engineering work tracked on #202.
7. 2026-12-17: Dodge roll before the hit (Tyson approved, [#202](https://github.com/TysonLabs/emberkeep/issues/202#issuecomment-7808306310)): a roll started before the hit frame **cancels** the Swing (332 ms) or Shield slam (362 ms) hit: no damage, no impact effects, no hit-stop or shake. A roll after the hit does not undo it. The slam's 6 s cooldown starts only if the hit landed.
8. 2026-12-17: Swing v2 re-keyed on rig v2 (#210) and a Shield slam v2 draft made, for Tyson's review, not final: `review/v2-rekey/` (README there has every value and the tooling friction log).
9. 2026-12-17: Slam cooldown is a refund ([#202](https://github.com/TysonLabs/emberkeep/issues/202#issuecomment-7811975062)). The 6 s wait starts at release, a slam cancelled by a roll gives the whole wait back, and the slot snaps back to Ready with the normal ready pulse. Starting the wait at the hit was rejected. This replaces the last sentence of item 7 ("The slam's 6 s cooldown starts only if the hit landed").
10. 2026-12-17: The slash-back phase 2 review clip `review/v2/clips/slash-back_phase2_draft.json` now has `"action": "slash-back_phase2_draft"`, matching its file name, as the playground requires for a new movement (#221). The file name is unchanged. When slash-back becomes a real action, it gets its own clip named after that action.

## 10. Open questions

1. **Old wrist auto-bend.** Does it fight the new wrist snap, especially at the chamber where the elbow is bent (ElbowR 70–75)? Engineering to test with the prototype and drop it if so.
2. **Other characters.** The prototype splits the right forearm at 10/32 block below the elbow, measured on Ironbound. Do the other character models share that fist line? Not checked.
3. **Ready while walking.** How should the game tell standing from walking for the Ready loop, and does "walking keeps the walk cycle's arms" mean the walk's own arm swing or today's Ready arms held still? Design reads it as: no tilt while walking, arms as they are today while walking.
4. **slash-back.** Combo window 400–660 ms is a proposal; needs the input queue and a first-person version. After the Sparring playtest.
5. **Clip loading.** The v2 clips use `WristRoll`, which 0.4.0 does not know, so they load only with the wrist prototype applied.
6. **Readability at speed.** The cut is 112 ms from wind-up end to hit; the 4x slow videos are there to judge the wrist snap.
