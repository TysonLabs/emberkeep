# Melee attack animation: sword and shield, first and third person

Design, 16 December 2026. Design lead for Emberkeep. Status: design for the engineer; nothing here is built yet.

- Third person: `design/animation/melee_third_person_sheet.png`
- First person: `design/animation/melee_first_person_sheet.png`

Both sheets are design mock-ups. They pose the real Ironbound voxel parts (arms, hands, sword, shield) with the game's joint rules, by design script. They are not rendered by the game. The first-person background is a real first-person game frame (training grounds, 1280x720, which draws no hands today).

This document covers sword and shield only. The reusable parts are pulled out in [Rules for future weapons](#rules-for-future-weapons), so the next weapon or ability can be specified from the template at the end.

## 1. Timing (unchanged from the code)

From `internal/pose/action.go`. No timing changes.

| Attack | Wind-up | Strike | Recovery | HitAt | Hit lands | Strike ends | Back to Ready |
|---|---|---|---|---|---|---|---|
| Slash | 220 ms | 140 ms | 300 ms | 0.8 | 332 ms | 360 ms | 660 ms |
| Chop | 300 ms | 130 ms | 380 ms | 0.9 | 417 ms | 430 ms | 810 ms |
| Thrust | 200 ms | 100 ms | 280 ms | 0.9 | 290 ms | 300 ms | 580 ms |
| Shield Slam | 260 ms | 120 ms | 420 ms | 0.85 | 362 ms | 380 ms | 800 ms |

The hit frame is the moment the hit lands. The follow-through is the pose at the end of the strike; it holds until the strike ends, then the recovery eases back to Ready.

Design reach (#120), from `design/combat/skillshot_rules.md` (main still has the old reach):

| Attack | Shape | Design reach (#120) |
|---|---|---|
| Slash | Sector | 4.5 blocks, 130° |
| Chop | Sector | 4.0 blocks, 50° |
| Thrust | Sector | 5.0 blocks, 30° |
| Shield Slam | Rectangle | 6 blocks long × 3 blocks wide |

## 2. Third person

### Angle conventions

Angles are in degrees, in the same joints as `pose.Grip` (Arm, ArmOut, Elbow, Wrist, Twist, Lean).

- **Arm**: swing of the upper arm forward (positive) or back (negative).
- **ArmOut**: swing of the upper arm out to the side (positive) or across the body (negative).
- **Elbow**: bend at the elbow; 0 is straight.
- **Wrist**: positive raises the blade.
- **Twist**: turn of the shoulders; positive turns the right shoulder back.
- **Lean**: forward lean of the body (positive), added on top of the normal lean.
- **HipTwist**: turn of the hips.
- **HipR / HipL**: swing of the hip forward (positive) or back. **HipOut**: out to the side.
- **Knee**: bend at the knee.

R is the right (sword) side, L the left (shield) side. A joint not listed keeps its Ready value. The legs carry on walking or standing under the action, as `action.go` already says; the leg values here are the small weight shifts added on top.

### Ready

| Joint | Value |
|---|---|
| Twist | 15 |
| Lean | 5 |
| ArmR / ArmOutR / ElbowR / Wrist | 30 / 25 / 60 / 10 |
| ArmL / ArmOutL / ElbowL | 50 / 15 / 75 |
| HipR / HipL | -10 / 15 |
| HipOutR / HipOutL | 8 / 10 |
| KneeR / KneeL | 10 / 8 |

### Slash (horizontal sweep, right to left)

| Joint | Wind-up end (220 ms) | Hit frame (332 ms) | Follow-through (360 ms) |
|---|---|---|---|
| Twist | 50 | 0 | 35 |
| Lean | -4 | 6 | 6 |
| HipTwist | -8 | 0 | -6 |
| ArmR | -20 | 50 | 50 |
| ArmOutR | 75 | 45 | -80 |
| ElbowR | 20 | 0 | 30 |
| Wrist | 0 | -70 | -100 |
| HipR / KneeR | -16 / 14 | Ready | Ready |
| HipL / KneeL | Ready | Ready | 18 / 12 |

- Wind-up: shoulders coil to the right, sword drawn back and out to the right, weight on the back foot.
- Hit frame: the blade is roughly level, sweeping across the front from right to left, arm nearly straight.
- Follow-through: the blade carries across to the left side of the body, so the sweep reads.

### Chop (overhead)

| Joint | Wind-up end (300 ms) | Hit frame (417 ms) | Follow-through (430 ms) |
|---|---|---|---|
| Twist | 10 | -5 | -8 |
| Lean | -12 | 16 | 18 |
| ArmR | 160 | 55 | 50 |
| ArmOutR | 10 | 5 | 5 |
| ElbowR | 0 | 15 | 15 |
| Wrist | -20 | -70 | -75 |
| HipR | -14 | Ready | Ready |
| HipL / KneeL | Ready | 20 / 14 | 20 / 14 |

- Wind-up: the sword is raised clearly overhead and behind, body leaning back, so the overhead reads.
- Hit frame: the blade comes down in front, body leaning in, front knee bent.

### Thrust (forward poke)

| Joint | Wind-up end (200 ms) | Hit frame (290 ms) | Follow-through (300 ms) |
|---|---|---|---|
| Twist | 30 | -15 | -20 |
| Lean | 0 | 12 | 14 |
| ArmR | -30 | 80 | 80 |
| ArmOutR | 15 | 5 | 5 |
| ElbowR | 110 | 5 | 5 |
| Wrist | 25 | -100 | -100 |
| HipR | -14 | Ready | Ready |
| HipL / KneeL | Ready | 22 / 12 | 22 / 12 |

- Wind-up: elbow pulled back, blade pointing forward beside the body.
- Hit frame: arm extended straight forward, blade level, front leg stepping in.

### Shield Slam (shield driven forward)

Drawn on the sheet from the left side (80° the other way), so the shield is visible.

| Joint | Wind-up end (260 ms) | Hit frame (362 ms) | Follow-through (380 ms) |
|---|---|---|---|
| Twist | -55 | -10 | -5 |
| Lean | -10 | 20 | 12 |
| HipTwist | -12 | 5 | 3 |
| ArmL | -10 | 85 | 75 |
| ArmOutL | 10 | 5 | 8 |
| ElbowL | 140 | 0 | 12 |
| ArmR / ArmOutR / ElbowR | 20 / 30 / 70 | 10 / 35 / 60 | 10 / 35 / 60 |
| HipR / KneeR | -16 / 14 | Ready | Ready |
| HipL / KneeL | Ready | 26 / 16 | 20 / 12 |

- Wind-up: shield pulled back to the chest and shoulder, body turned away, coiled.
- Hit frame: shield driven straight forward, arm extended, body leaning in.
- Follow-through: the shield stays out, with a small settle: the lean eases back toward Ready by about half (20 to 12), and the shield drops slightly (ArmL 85 to 75, elbow bends to 12).

The three poses now clearly differ, which the earlier draft did not.

## 3. First person (viewmodel)

**Layout decision (Tyson, 16 December 2026):** the hands and weapons sit off to the sides, not held in front of the view. This replaces the earlier "lower right / lower left, rising from the bottom centre" layout.

### 3.1 Ready

- The shield arm enters from the **left screen edge**, and the sword arm from the **right screen edge**. The elbows are off-screen at the sides. The forearms do not rise from the bottom centre.
- The forearms angle inward and down toward the bottom corners.
- The shield sits at the left edge, turned partly toward the side, so its face is seen at an angle.
- The sword sits at the right edge, blade tilted outward, up and to the right.
- The **centre third** of the screen (x 427 to 853 at 1280x720) and the safe centre stay fully clear.

Design placement used for the mock-up (viewmodel units, for the engineer to match by eye against the sheet):

| Item | Value |
|---|---|
| Camera-space placement | fwd 1.0, up -1.0, spread 1.0, scale 1.0 |
| Sword arm (right), about its elbow | rolled 35° outward, pitched 15° down, shifted 0.3 outward, yawed 45° so the blade's flat faces the camera |
| Shield arm (left), about its elbow | rolled 15° outward, pitched 15° down, yawed 90° so the shield face turns toward the camera, shifted 0.8 outward and 0.2 back |
| Rendering | fully opaque, model palette colours, same height shading as the third-person sheet with a light face shading (0.86 to 1.0) |
| Ready joints | ArmR 40, ArmOutR 10, ElbowR 50, Wrist 40; ArmL 45, ArmOutL 15, ElbowL 60 |

Measured bounds at 1280x720, Ready: shield x 213 to 370, y 549 to 705 (all of the shield on screen, its face toward the camera); sword x 925 to 1210, y 399 to 611 (grip, guard and blade on screen). Shield arm group x 91 to 370, y 515 to 705; sword arm group x 925 to 1243, y 399 to 639.

### 3.2 Safe areas

At 1280x720:

- **Safe centre:** x 448 to 832, y 150 to 480. Holds the crosshair and the target. Always clear in Ready and wind-ups; a strike may cross it only while the weapon is moving fast. For sword and shield, no key frame crosses it.
- **Centre third:** x 427 to 853, full height. Fully clear in Ready and during wind-ups.
- **Fighting bar** (about x 566 to 706, y 484 to 794) and **Leave prompt** (about x 522 to 560, y 590 to 690): never covered.

Pixel-mask check of every frame on the sheet (viewmodel pixels inside each area):

| Frame | Safe centre | Centre third | Fighting bar | Leave prompt |
|---|---|---|---|---|
| Slash, Ready | 0 | 0 | 0 | 0 |
| Slash, wind-up end | 0 | 0 | 0 | 0 |
| Slash, hit frame | 0 | 4222 (lower right of the centre third, below the safe centre) | 0 | 0 |
| Slam, Ready | 0 | 0 | 0 | 0 |
| Slam, wind-up end | 0 | 0 | 0 | 0 |
| Slam, hit frame | 0 | 0 | 0 | 0 |

The Slash hit sweep is in the lower right, from y 414 to 619. Its blade tip reaches x 700, inside the centre third but right of and below the safe centre. The fighting bar top (y 484) is not touched because the blade passes above it on the right.

### 3.3 Attacks

Attacks sweep inward from the side and return to the side.

| Attack | Wind-up | Hit frame | Return |
|---|---|---|---|
| Slash | The sword arm draws back out to the right edge (shift 0.55 outward, ArmR 10, ArmOutR 40, ElbowR 30, Wrist 70). The hand, guard and part of the blade stay visible at the right edge. | The blade sweeps inward from the right, turning flat (yaw 60°, roll -30, Wrist -80, raised 0.35), low across the lower right, above the fighting bar and clear of the safe centre. | Back out to the right side, to Ready. |
| Chop | The sword draws back and up at the right edge, blade raised behind. | The blade chops down inward from the right, ending low on the right, clear of the safe centre. | Back to the right side. |
| Thrust | The sword pulls back toward the right edge, point forward. | The sword pushes forward along the right side, point toward the target, staying right of the centre third. | Back to the right side. |
| Shield Slam | The shield draws back toward the left edge (shift 0.15 outward, ArmL 30, ArmOutL 25, ElbowL 80). | The shield drives forward from the left, toward the camera, growing about 18% (shield scale 1.18) and tilting forward 15°. It moves only a little inward: its right edge reaches x 402, left of the fighting bar (x 566) and the Leave prompt. Its top reaches y 527, below the safe centre (y 480). The sword pulls back slightly to the right (shift 0.45 outward). | Back to the left side. |

Chop and Thrust in first person follow the same side rules; only Slash and Shield Slam are drawn on the sheet.

Caption on the sheet for the Slam hit: "Shield drives forward toward the camera, growing, staying left of the fighting bar."

### 3.4 Bob and sway (gentle)

- **Idle sway:** slow figure-eight, at most 4 px sideways and 3 px up and down at 1280x720, period about 4 s. Each side moves on its own, mirrored.
- **Walk bob:** at most 6 px up and down and 4 px sideways at 1280x720, in step with the walk cycle.
- **Sprint:** bob up to 1.5 times the walk bob, still under 10 px.
- Attacks override the bob; the bob fades back in during recovery.
- Bob and sway never move a hand or weapon into the centre third in Ready.

### 3.5 Reduced motion

With Reduced motion on (Settings pane):

- Idle sway off; walk and sprint bob at most 2 px.
- Wind-ups and strikes still play, so the attack stays readable, but with smaller travel: at most 60% of the normal movement.
- The Slam growth is kept (it reads the bash), but capped at 10%.
- Hit-stop and camera shake follow the existing Reduced motion rule.

### 3.6 Camera view

- **V** switches between First person and Third person, as today.
- New setting **Camera view** in the Settings pane: First person (default) or Third person. V changes the same setting.
- The choice is saved with the other settings and restored on the next start.
- Switching during an attack keeps the attack's phase and timing; only the view changes.

## 4. Hit-frame sync

- Damage, hit-stop, the hit sound and the impact effect all happen on the hit frame, at `HitTime()` = wind-up + strike × HitAt.
- Both views use the same action clock, so the hit frame is the same moment in first and third person, and when watched on another player.
- The ground shape flash (`skillshot_rules.md` section 5) happens on the same frame.
- Hit-stop pauses both views together; the viewmodel freezes with the world.

## Rules for future weapons

1. **Phase structure.** Every attack has wind-up, strike and recovery, as `pose.Action` already does. The wind-up shows what is coming and lines up with the skill-shot wind-up rules: enemy wind-ups are at least 600 ms in spring and never under 400 ms. Player attacks may be shorter, as sword and shield are.
2. **Hit frame.** Damage lands on the hit frame only, once per attack, synced with hit-stop, sound, impact effect and the ground shape flash, in both views.
3. **Movement limits.** Players can always move during melee. A wind-up over 500 ms slows to 50%; no root over 300 ms (`skillshot_rules.md` section 7). The animation must not suggest the player is held in place longer than that.
4. **Viewmodel placement.** Hands and weapons sit off to the sides: the off hand enters from the left edge, the main hand from the right edge, elbows off-screen at the sides, forearms angled inward and down toward the bottom corners. Nothing rises from the bottom centre.
5. **Screen-safe centre.** The centre third and the safe centre stay fully clear in Ready and wind-ups. A strike may enter the centre third from its side and must leave it by the end of the strike; it crosses the safe centre only while moving fast. The fighting bar and prompts are never covered.
6. **Attack direction.** Attacks sweep inward from the side and return to the side. A forward bash (like the Shield Slam) drives toward the camera and grows, staying on its own side of the fighting bar.
7. **Bob and sway.** Gentle: idle at most 4 × 3 px, walk at most 6 × 4 px at 1280x720. Reduced motion turns sway off and cuts bob and attack travel.
8. **Two-handed and other grips.** A two-handed weapon keeps its main hand at the right edge; the off hand joins it on the right or rests out of view. A weapon with no off hand (staff, bow) leaves the left side empty or shows the free hand at the left edge. Either way the centre stays clear.
9. **Ground shape alignment.** The weapon on the hit frame points along the ground shape: the Slash blade sweeps across the sector, the Chop lands along the sector's centre line, the Thrust points down the narrow sector, and the Slam shield faces down the rectangle. The shape's direction is the aim direction (cursor, or the screen middle in first person).
10. **Third-person readability.** Each phase must look clearly different in silhouette. The wind-up shows the weapon drawn back, up or overhead; the follow-through carries the motion past the hit.

### Per-weapon spec template

Fill in one per weapon or ability. Mark unknown fields **TBD**; do not invent timings.

| Field | Example: Sword and shield |
|---|---|
| Weapon / ability | Sword and shield: Slash, Chop, Thrust, Shield Slam |
| Hands used | Right: sword. Left: shield |
| Timings (wind-up / strike / recovery / HitAt) | See section 1; from `action.go` |
| Ground shape and design reach | See section 1; design reach (#120) |
| Third person: wind-up pose | Weapon drawn back / overhead; body coiled |
| Third person: hit-frame pose | Weapon along the shape; body leaning in |
| Third person: follow-through | Motion carried past the hit, small settle |
| First person: Ready placement | Side layout, section 3.1 |
| First person: wind-up | Draws back to its own side edge |
| First person: hit frame | Sweeps inward from the side, or drives toward the camera (bash) |
| First person: return | Back to its own side |
| Centre third clear in Ready and wind-up | Yes (mask-checked) |
| Safe centre / fighting bar clear on hit frame | Yes (mask-checked) |
| Bob and sway | Section 3.4 |
| Reduced motion | Section 3.5 |
| Sound cues | TBD |
