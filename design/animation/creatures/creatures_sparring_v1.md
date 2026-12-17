# Creature wind-up and "open" poses v1: Sparring playtest (EMB-17)

Status: **approved by Tyson, 2026-12-16** ("good enough"). Nothing here is built yet.

**Change note, 16 December 2026 (after review):** two Brambleback fixes. (A) The roll now reaches the far end of the 8-block strip exactly at the 1000 ms hit: its middle moves from 0 to 8 blocks over 600–1000 ms, speeding up as it goes (before, it stopped about 60% along, at 5.8 blocks). (B) The open belly-up window is now 1000–3000 ms (2000 ms), so there is time for two swings, as HearthKeeper's attack spec asks; recovery is 3000–3500 ms. The Brambleback sheet was re-rendered with frames at 0, 200, 600, 800, 1000, 1600, 2600 and 3200 ms.

Design, 16 December 2026. Head of design for Emberkeep.

- `review/cinderhound_sparring_sheet.png`: Cinderhound, real model.
- `review/sproutling_sparring_sheet.png`: Sproutling, **stand-in model**.
- `review/brambleback_sparring_sheet.png`: Brambleback, **stand-in model**.
- `src/`: the design renderer used to draw the sheets (see section 9).

Sources: HearthKeeper's attack specs (`spring-enemy-attack-specs.md`, section 1), `design/telegraphs/telegraphs_v1.md` (approved by Tyson, 16 December 2026), the creature code on main at 28b74cb (`internal/creature/hound.go`, `internal/creature/creature.go`, `cmd/internal/figure/creatures.go`), and the head of design's timing decisions of 16 December 2026.

## 1. What exists, and what does not

| Creature | Model and rig | Where |
|---|---|---|
| Cinderhound | **Exists.** 14 bones: root, body, head, jaw, tail, tail_tip, and fore/hind upper/lower on each side | main 28b74cb |
| Sproutling | **Does not exist** on main or on `design/ui-pass-1`. The sheets use a simple voxel stand-in made for this review (round green body, sprout, two feet) | — |
| Brambleback | **Does not exist** on main or on `design/ui-pass-1`. The sheets use a simple voxel stand-in (round brown shell, pale belly, head, four legs) | — |

**No creature animation format.** The clip files in `data/animation/*.json` use the humanoid joints only (Arm, Elbow, Twist, Lean and so on). Creature movement is written in code (`internal/creature/creature.go`: stand, walk, run, turn and a bite), and the playground cannot pose a creature by hand (`docs/playground.md`). So **no animation JSON is delivered**: there is no format to write it in. The motion is specified here as key lists, to be written in code, or in a creature clip format if engineering adds one (section 8).

## 2. Conventions

- **Time** is ms from the start of the wind-up, when the telegraph appears.
- **Angles** are degrees on the creature's bones, in the rig's own axes (`internal/rig/rig.go`): **pitch** turns about the creature's right axis (positive lifts what points forward; on the body, tests showed positive pitch lowers the nose, and on a leg positive swings it forward), **tilt** rolls about the forward axis (positive tips the top to the creature's right), **yaw** turns about the up axis (positive turns to the right).
- **Body height** is the height of the rig's root above the ground, in blocks. Rest: Cinderhound 1.3125, Sproutling stand-in 0.25, Brambleback stand-in 0.8125.
- **Forward** is how far the creature's middle has moved along its attack, in blocks, from where it stood at 0 ms.
- **Squash/stretch** is a vertical scale of the whole body about the ground (1 = normal). The rig has no scale today, so the Sproutling's squash needs engineering support (section 8).
- **Easing** is the ease from this key to the next, using the clip-file names: `in-out`, `in`, `out`, `linear`, `hold`.
- A part not listed in a key goes back to rest (the standing pose). "Rest" means the creature's standing pose, as the sheets show: for example, the Sproutling's sprout is upright in the open wobble. (Changed 16 December 2026 after engineering's question 5 on #177; before, it said the part keeps the value it had.)
- **Key heights** are relative to the creature's standing height (confirmed on #177, question 6).
- For the stand-ins, the bone names are the stand-in's own. They will change to the real rig's names when the models exist.

## 3. Timing, tied to the telegraphs

**Decided by the head of design, 16 December 2026:** the hit lands exactly when the telegraph is full, at the end of the wind-up. The travel (lunge, leap, roll) happens inside the final part of the wind-up, overlapping the flash, so kids see "ground full = hit".

Telegraph states from `telegraphs_v1.md`: appears at 0; fill grows in a straight line and is full at the end of the wind-up; hot flash `#FF5A1F` in the final 150 ms; on the hit, holds the flash look for 80 ms, then fades over 120 ms (gone 200 ms after the hit).

| Creature, attack | Telegraph | Wind-up (tell, then build) | Travel, inside the wind-up | Hit = fill full | Open window | Recover |
|---|---|---|---|---|---|---|
| Cinderhound, Ember Lunge | strip 6 × 1.5 blocks | 0–550 ms crouch (most of it by 200) | 550–800 ms, down the 6-block line | **800 ms** | 800–2200 ms, skid: **1400 ms** | 2200–2600 ms |
| Sproutling, Seedling Hop | circle radius 1.5 blocks | 0–600 ms squash (most of it by 200) | 600–1000 ms, leap onto the circle | **1000 ms** | 1000–2300 ms, wobble: **1300 ms** | 2300–2700 ms |
| Brambleback, Bramble Roll | strip 8 × 2 blocks | 0–600 ms tuck and wobble | 600–1000 ms, roll along the 8-block strip | **1000 ms** | 1000–3000 ms, belly up: **2000 ms** | 3000–3500 ms |

The wind-up lengths (800, 1000, 1000 ms) are HearthKeeper's content proposals. The split into tell, travel, open and recover is the head of design's decision above.

Flash overlap: the flash starts 150 ms before the hit (Cinderhound 650 ms, Sproutling and Brambleback 850 ms), while the creature is travelling.

### Why the open windows are 1300–2000 ms

A 6-year-old has to notice the change, walk into reach and swing.

- **Noticing and deciding:** a young child's reaction to a visual change is slower than an adult's. Allow about 400–600 ms (a design estimate, not measured with players).
- **Walking into reach:** the player's swing reaches 4.5 blocks. After dodging, a kid may be 1.5–3 blocks outside reach, which at walking speed (about 9 blocks a second, from the movement tuning quoted in the attack specs) takes about 200–350 ms.
- **One swing:** Slash takes 660 ms from start to back at Ready, and its hit lands at 332 ms.

Added up, one hit needs about 400 + 250 + 332 ≈ 1000 ms, and getting back to Ready about 1300 ms. So 1300 ms (Sproutling) gives a 6-year-old one clear swing; 1400 ms (Cinderhound) gives one swing with a little room; 2000 ms (Brambleback, changed 16 December 2026) is the longest: it is the toughest creature, its lesson is "wait for the opening", and its attack spec asks for time for two swings. Two swings need about 1900 ms or more, so the Sproutling and Cinderhound windows give one swing, and the Brambleback window gives two. Whether that is enough is a playtest question.

## 4. Open cue: stars

The same cue on all three creatures, so kids learn one sign for "safe to hit".

| Property | Value |
|---|---|
| Shape | 3 five-point stars circling over the head (or over the body, for the belly-up Brambleback) |
| Fill | `#FFF4DC` (pale cream), 100% |
| Outline | `#14110F`, about 90% |
| Size | each star about 0.56 blocks across (0.28 block radius) on the sheets; at least 20 px at the default third-person camera (proposed) |
| Path | circle of radius 0.7 blocks, about 1 turn per 700 ms |
| Appear | fade in over 150 ms from the start of the open window (proposed) |
| Disappear | fade out over 200 ms as recovery starts |
| Reduced motion | stars stay in place and fade in and out slowly, no circling (proposed) |

Why these colours: pale cream with a dark outline reads on sand and on the creatures, and is not ember `#FF8A24` or the flash `#FF5A1F`, so it cannot be mistaken for a warning. It is also not the gold `#D9A441` of friendly shapes. The telegraph has already faded 200 ms after the hit, so stars and telegraph overlap only briefly.

Silhouette of "safe", per creature:
- **Cinderhound:** sits back on its haunches, body sloping down toward the tail, head low, shaking side to side. The slope is the opposite of the crouch (nose down), so the two are easy to tell apart.
- **Sproutling:** sits squashed a little on the spot, rocking side to side by ±20–22°.
- **Brambleback:** on its back, pale belly up, legs in the air, rocking.

## 5. Key lists

### Cinderhound keys

| ms | Moment | Part | Values | Ease to next |
|---|---|---|---|---|
| 0 | stand, telegraph appears | body height | 1.312 blocks | out |
|  |  | forward | 0 blocks |  |
| 200 | tell: crouch (most of it) | body | pitch 16° | in-out |
|  |  | head | pitch -10° |  |
|  |  | jaw | pitch -14° |  |
|  |  | tail | pitch 8° |  |
|  |  | tail_tip | pitch 4° |  |
|  |  | fore_upper (both sides) | pitch 16° |  |
|  |  | fore_lower (both sides) | pitch -56° |  |
|  |  | hind_upper (both sides) | pitch -34° |  |
|  |  | hind_lower (both sides) | pitch 60° |  |
|  |  | body height | 1.16 blocks |  |
|  |  | forward | 0 blocks |  |
| 550 | crouch held: lunge starts | body | pitch 22° | out |
|  |  | head | pitch -14° |  |
|  |  | jaw | pitch -20° |  |
|  |  | tail | pitch 10° |  |
|  |  | tail_tip | pitch 5° |  |
|  |  | fore_upper (both sides) | pitch 22° |  |
|  |  | fore_lower (both sides) | pitch -75° |  |
|  |  | hind_upper (both sides) | pitch -45° |  |
|  |  | hind_lower (both sides) | pitch 80° |  |
|  |  | body height | 1.1 blocks |  |
|  |  | forward | -0.1 blocks |  |
| 680 | lunge: in the air, flash starts 650 | body | pitch -8° | in |
|  |  | head | pitch -5° |  |
|  |  | jaw | pitch -42° |  |
|  |  | tail | pitch 15° |  |
|  |  | tail_tip | pitch 8° |  |
|  |  | fore_upper (both sides) | pitch 60° |  |
|  |  | fore_lower (both sides) | pitch -10° |  |
|  |  | hind_upper (both sides) | pitch -60° |  |
|  |  | hind_lower (both sides) | pitch 20° |  |
|  |  | body height | 1.45 blocks |  |
|  |  | forward | 1.6 blocks |  |
| 800 | snap and hit: fill full | body | pitch 10° | out |
|  |  | head | pitch -8° |  |
|  |  | jaw | pitch -4° |  |
|  |  | tail | pitch 5° |  |
|  |  | fore_upper (both sides) | pitch 40° |  |
|  |  | fore_lower (both sides) | pitch -20° |  |
|  |  | hind_upper (both sides) | pitch -50° |  |
|  |  | hind_lower (both sides) | pitch 60° |  |
|  |  | body height | 1.1 blocks |  |
|  |  | forward | 4 blocks |  |
| 1000 | skid: slides, legs splay | body | pitch -14° | out |
|  |  | head | pitch -22°, yaw 10° |  |
|  |  | jaw | pitch -22° |  |
|  |  | tail | pitch -20° |  |
|  |  | fore_upper_r | pitch 45°, tilt 20° |  |
|  |  | fore_upper_l | pitch 45°, tilt -20° |  |
|  |  | fore_lower (both sides) | pitch -15° |  |
|  |  | hind_upper_r | pitch 45°, tilt 15° |  |
|  |  | hind_upper_l | pitch 45°, tilt -15° |  |
|  |  | hind_lower (both sides) | pitch 25° |  |
|  |  | body height | 1.12 blocks |  |
|  |  | forward | 4.5 blocks |  |
|  |  | dust | 0.8 |  |
| 1300 | open: sits back, head down | body | pitch -25° | linear |
|  |  | head | pitch -15°, yaw -28° |  |
|  |  | jaw | pitch -30° |  |
|  |  | tail | pitch -10° |  |
|  |  | fore_upper (both sides) | pitch 20° |  |
|  |  | hind_upper (both sides) | pitch -40° |  |
|  |  | hind_lower (both sides) | pitch 90° |  |
|  |  | body height | 1.2 blocks |  |
|  |  | forward | 4.5 blocks |  |
|  |  | stars opacity | 1 |  |
|  |  | stars turn | 0 |  |
|  |  | dust | 0.2 |  |
| 1650 | open: head shake right | body | pitch -23° | linear |
|  |  | head | pitch -13°, yaw 28° |  |
|  |  | jaw | pitch -30° |  |
|  |  | tail | pitch -10° |  |
|  |  | fore_upper (both sides) | pitch 20° |  |
|  |  | hind_upper (both sides) | pitch -40° |  |
|  |  | hind_lower (both sides) | pitch 90° |  |
|  |  | body height | 1.2 blocks |  |
|  |  | forward | 4.5 blocks |  |
|  |  | stars opacity | 1 |  |
|  |  | stars turn | 0.5 turns |  |
|  |  | dust | 0 |  |
| 2000 | open: head shake left | body | pitch -25° | linear |
|  |  | head | pitch -15°, yaw -28° |  |
|  |  | jaw | pitch -30° |  |
|  |  | tail | pitch -10° |  |
|  |  | fore_upper (both sides) | pitch 20° |  |
|  |  | hind_upper (both sides) | pitch -40° |  |
|  |  | hind_lower (both sides) | pitch 90° |  |
|  |  | body height | 1.2 blocks |  |
|  |  | forward | 4.5 blocks |  |
|  |  | stars opacity | 1 |  |
|  |  | stars turn | 1 turns |  |
|  |  | dust | 0 |  |
| 2200 | open ends | body | pitch -24° | in-out |
|  |  | head | pitch -13°, yaw 20° |  |
|  |  | jaw | pitch -30° |  |
|  |  | tail | pitch -10° |  |
|  |  | fore_upper (both sides) | pitch 20° |  |
|  |  | hind_upper (both sides) | pitch -40° |  |
|  |  | hind_lower (both sides) | pitch 90° |  |
|  |  | body height | 1.2 blocks |  |
|  |  | forward | 4.5 blocks |  |
|  |  | stars opacity | 1 |  |
|  |  | stars turn | 1.3 turns |  |
|  |  | dust | 0 |  |
| 2400 | recover: rising, stars gone | body | pitch -10° | in-out |
|  |  | head | pitch -6° |  |
|  |  | jaw | pitch -10° |  |
|  |  | tail | pitch -4° |  |
|  |  | fore_upper (both sides) | pitch 10° |  |
|  |  | hind_upper (both sides) | pitch -20° |  |
|  |  | hind_lower (both sides) | pitch 40° |  |
|  |  | body height | 1.26 blocks |  |
|  |  | forward | 4.5 blocks |  |
|  |  | stars opacity | 0 |  |
|  |  | stars turn | 2.2 turns |  |
| 2600 | stand | body height | 1.312 blocks | — |
|  |  | forward | 4.5 blocks |  |

### Sproutling keys

| ms | Moment | Part | Values | Ease to next |
|---|---|---|---|---|
| 0 | rest, circle appears | body height | 0.25 blocks | out |
|  |  | forward | 0 blocks |  |
|  |  | squash/stretch | 1× |  |
| 200 | tell: squash (most of it) | sprout | pitch -35° | in-out |
|  |  | body height | 0.25 blocks |  |
|  |  | forward | 0 blocks |  |
|  |  | squash/stretch | 0.72× |  |
| 600 | squash held: leap starts | sprout | pitch -60° | out |
|  |  | body height | 0.25 blocks |  |
|  |  | forward | 0 blocks |  |
|  |  | squash/stretch | 0.58× |  |
| 700 | leap: push off, stretched | sprout | pitch 20° | out |
|  |  | foot (both sides) | pitch 30° |  |
|  |  | body height | 0.45 blocks |  |
|  |  | forward | 0.45 blocks |  |
|  |  | squash/stretch | 1.25× |  |
| 850 | leap: top of the arc, flash | sprout | pitch 10° | in |
|  |  | root (whole body) | pitch -20° |  |
|  |  | body height | 1.9 blocks |  |
|  |  | forward | 1.7 blocks |  |
|  |  | squash/stretch | 1.05× |  |
| 1000 | land and HIT: fill full | sprout | pitch -55° | out |
|  |  | body height | 0.25 blocks |  |
|  |  | forward | 3 blocks |  |
|  |  | squash/stretch | 0.62× |  |
| 1150 | open: wobble right | sprout | tilt -35.2° | in-out |
|  |  | root (whole body) | tilt 22° |  |
|  |  | body height | 0.25 blocks |  |
|  |  | forward | 3 blocks |  |
|  |  | squash/stretch | 0.92× |  |
|  |  | stars opacity | 1 |  |
|  |  | stars turn | 0 |  |
| 1450 | open: wobble left | sprout | tilt 35.2° | in-out |
|  |  | root (whole body) | tilt -22° |  |
|  |  | body height | 0.25 blocks |  |
|  |  | forward | 3 blocks |  |
|  |  | squash/stretch | 0.92× |  |
|  |  | stars opacity | 1 |  |
|  |  | stars turn | 0.35 turns |  |
| 1750 | open: wobble right | sprout | tilt -32° | in-out |
|  |  | root (whole body) | tilt 20° |  |
|  |  | body height | 0.25 blocks |  |
|  |  | forward | 3 blocks |  |
|  |  | squash/stretch | 0.92× |  |
|  |  | stars opacity | 1 |  |
|  |  | stars turn | 0.7 turns |  |
| 2050 | open: wobble left | sprout | tilt 32° | in-out |
|  |  | root (whole body) | tilt -20° |  |
|  |  | body height | 0.25 blocks |  |
|  |  | forward | 3 blocks |  |
|  |  | squash/stretch | 0.92× |  |
|  |  | stars opacity | 1 |  |
|  |  | stars turn | 1.05 turns |  |
| 2300 | open ends: wobble settling | sprout | tilt -12.8° | in-out |
|  |  | root (whole body) | tilt 8° |  |
|  |  | body height | 0.25 blocks |  |
|  |  | forward | 3 blocks |  |
|  |  | squash/stretch | 0.96× |  |
|  |  | stars opacity | 0.6 |  |
|  |  | stars turn | 1.35 turns |  |
| 2500 | recover: stars gone | body height | 0.25 blocks | in-out |
|  |  | forward | 3 blocks |  |
|  |  | squash/stretch | 1× |  |
|  |  | stars opacity | 0 |  |
|  |  | stars turn | 2.6 turns |  |
| 2700 | rest | body height | 0.25 blocks | — |
|  |  | forward | 3 blocks |  |
|  |  | squash/stretch | 1× |  |

### Brambleback keys

| ms | Moment | Part | Values | Ease to next |
|---|---|---|---|---|
| 0 | rest, strip appears | body height | 0.812 blocks | out |
|  |  | forward | 0 blocks |  |
| 200 | tell: tucking (most of it) | leg_fr | pitch -75° | in-out |
|  |  | leg_fl | pitch -75° |  |
|  |  | leg_br | pitch 75° |  |
|  |  | leg_bl | pitch 75° |  |
|  |  | head | pitch -40° |  |
|  |  | body height | 0.66 blocks |  |
|  |  | forward | 0 blocks |  |
| 400 | tucked, wobble right | leg_fr | pitch -90° | in-out |
|  |  | leg_fl | pitch -90° |  |
|  |  | leg_br | pitch 90° |  |
|  |  | leg_bl | pitch 90° |  |
|  |  | head | pitch -50° |  |
|  |  | root (whole body) | tilt 12° |  |
|  |  | body height | 0.6 blocks |  |
|  |  | forward | 0 blocks |  |
| 600 | tucked, wobble left: roll starts | leg_fr | pitch -90° | linear |
|  |  | leg_fl | pitch -90° |  |
|  |  | leg_br | pitch 90° |  |
|  |  | leg_bl | pitch 90° |  |
|  |  | head | pitch -50° |  |
|  |  | root (whole body) | tilt -12° |  |
|  |  | body height | 0.6 blocks |  |
|  |  | forward | 0 blocks |  |
| 800 | rolling, flash starts 850 | leg_fr | pitch -90° | linear |
|  |  | leg_fl | pitch -90° |  |
|  |  | leg_br | pitch 90° |  |
|  |  | leg_bl | pitch 90° |  |
|  |  | head | pitch -50° |  |
|  |  | root (whole body) | pitch -360° |  |
|  |  | body height | 0.95 blocks |  |
|  |  | forward | 2 blocks |  |
| 1000 | roll ends and HIT: fill full | leg_fr | pitch -90° | out |
|  |  | leg_fl | pitch -90° |  |
|  |  | leg_br | pitch 90° |  |
|  |  | leg_bl | pitch 90° |  |
|  |  | head | pitch -50° |  |
|  |  | root (whole body) | pitch -720° |  |
|  |  | body height | 0.95 blocks |  |
|  |  | forward | 8 blocks |  |
| 1200 | tips over | leg_fr | pitch -50°, tilt 25° | out |
|  |  | leg_fl | pitch -50°, tilt -25° |  |
|  |  | leg_br | pitch 50°, tilt 25° |  |
|  |  | leg_bl | pitch 50°, tilt -25° |  |
|  |  | head | pitch -10° |  |
|  |  | root (whole body) | tilt 110°, pitch -720° |  |
|  |  | body height | 1 blocks |  |
|  |  | forward | 8 blocks |  |
| 1400 | open: belly up | leg_fr | pitch -20°, tilt 50° | in-out |
|  |  | leg_fl | pitch -20°, tilt -50° |  |
|  |  | leg_br | pitch 20°, tilt 50° |  |
|  |  | leg_bl | pitch 20°, tilt -50° |  |
|  |  | head | pitch 30° |  |
|  |  | root (whole body) | tilt 180°, pitch -720° |  |
|  |  | body height | 1 blocks |  |
|  |  | forward | 8 blocks |  |
|  |  | stars opacity | 1 |  |
|  |  | stars turn | 0 |  |
| 1800 | open: legs paddle, rock | leg_fr | pitch -5°, tilt 50° | in-out |
|  |  | leg_fl | pitch -5°, tilt -50° |  |
|  |  | leg_br | pitch 5°, tilt 50° |  |
|  |  | leg_bl | pitch 5°, tilt -50° |  |
|  |  | head | pitch 30° |  |
|  |  | root (whole body) | tilt 170°, pitch -720°, yaw 8° |  |
|  |  | body height | 1 blocks |  |
|  |  | forward | 8 blocks |  |
|  |  | stars opacity | 1 |  |
|  |  | stars turn | 0.55 turns |  |
| 2200 | open: legs paddle, rock | leg_fr | pitch -30°, tilt 50° | in-out |
|  |  | leg_fl | pitch -30°, tilt -50° |  |
|  |  | leg_br | pitch 30°, tilt 50° |  |
|  |  | leg_bl | pitch 30°, tilt -50° |  |
|  |  | head | pitch 30° |  |
|  |  | root (whole body) | tilt 190°, pitch -720°, yaw -8° |  |
|  |  | body height | 1 blocks |  |
|  |  | forward | 8 blocks |  |
|  |  | stars opacity | 1 |  |
|  |  | stars turn | 1.1 turns |  |
| 2600 | open: legs paddle, rock | leg_fr | pitch -5°, tilt 50° | in-out |
|  |  | leg_fl | pitch -5°, tilt -50° |  |
|  |  | leg_br | pitch 5°, tilt 50° |  |
|  |  | leg_bl | pitch 5°, tilt -50° |  |
|  |  | head | pitch 30° |  |
|  |  | root (whole body) | tilt 170°, pitch -720°, yaw 8° |  |
|  |  | body height | 1 blocks |  |
|  |  | forward | 8 blocks |  |
|  |  | stars opacity | 1 |  |
|  |  | stars turn | 1.65 turns |  |
| 3000 | open ends | leg_fr | pitch -20°, tilt 50° | in-out |
|  |  | leg_fl | pitch -20°, tilt -50° |  |
|  |  | leg_br | pitch 20°, tilt 50° |  |
|  |  | leg_bl | pitch 20°, tilt -50° |  |
|  |  | head | pitch 30° |  |
|  |  | root (whole body) | tilt 180°, pitch -720° |  |
|  |  | body height | 1 blocks |  |
|  |  | forward | 8 blocks |  |
|  |  | stars opacity | 0.5 |  |
|  |  | stars turn | 2.2 turns |  |
| 3250 | recover: rolling back onto its feet, stars gone | leg_fr | pitch -40° | in-out |
|  |  | leg_fl | pitch -40° |  |
|  |  | leg_br | pitch 40° |  |
|  |  | leg_bl | pitch 40° |  |
|  |  | root (whole body) | tilt 60°, pitch -720° |  |
|  |  | body height | 0.85 blocks |  |
|  |  | forward | 8 blocks |  |
|  |  | stars opacity | 0 |  |
|  |  | stars turn | 3 turns |  |
| 3500 | rest | root (whole body) | pitch -720° | — |
|  |  | body height | 0.812 blocks |  |
|  |  | forward | 8 blocks |  |

Notes on the keys:
- **Cinderhound travel:** the middle moves 4.0 blocks by 800 ms, then slides 0.5 more to 4.5 blocks by 1000 ms. The jaws are about 1.9 blocks ahead of the middle, so they reach the far end of the 6-block line at the hit. Proposed; check against the real reach.
- **Sproutling travel:** the circle in the sheet is 3 blocks ahead, a spot chosen for the picture. In play it is drawn under where the player stood, up to about 8 blocks away, so the leap distance changes.
- **Brambleback travel:** the middle moves from 0 to 8 blocks over 600–1000 ms, speeding up (ease-in), so it reaches the far end of the 8-block strip exactly at the 1000 ms hit. The keys are 0 blocks at 600 ms, 2 blocks at 800 ms and 8 blocks at 1000 ms, straight lines between them, so it speeds up from the first half of the roll to the second. At 800 ms it is 2 blocks along. The root turns −720° (two full forward turns) during the roll.
- **Brambleback roll pitch −720°** stays on the root afterwards; at 3500 ms the body is upright again because −720° is two full turns.

## 6. Review sheets

| Sheet | Frames (ms) | Views |
|---|---|---|
| `review/cinderhound_sparring_sheet.png` | 0, 200, 550, 700, 800, 1200, 2000, 2400 | three-quarter above, side below; fixed wide camera showing the whole strip |
| `review/sproutling_sparring_sheet.png` | 0, 200, 600, 850, 1000, 1450, 2050, 2500 | front three-quarter above (shows the wobble tilt), side three-quarter below; fixed camera |
| `review/brambleback_sparring_sheet.png` | 0, 200, 600, 800, 1000, 1600, 2600, 3200 | wide fixed view of the whole strip above, close view of the pose below |

The telegraphs on the sheets are drawn to `telegraphs_v1.md` (simplified for the mock-up). The ground is the playground-style stage, not the training grounds sand.

## 7. Dust and sound (proposed)

- Small dust puffs `#C9B98E` at the Cinderhound's paws during the skid (800–1300 ms) and where the Sproutling lands (1000 ms). Proposed.
- Sounds are EMB-19. The attack specs list: hound growl, snarl and snap; sproutling squeak, squash and plop; shell rattle, rolling rumble and dizzy wobble. A short "dizzy" sound when the stars appear would help (proposed).

## 8. Engineering work needed

To be filed as a GitHub issue after Tyson's sign-off, following Tyson's rule that engineering work is documented in an issue.

1. **Models and rigs for the Sproutling and Brambleback.** Neither exists. Needed: a Sproutling with at least body, sprout and feet, and whole-body squash/stretch; a Brambleback with shell, head and four legs, able to tuck, roll and tip onto its back.
2. **Whole-body squash/stretch and root turns for creatures.** The rig turns bones but does not scale them.
3. **Poseable creatures and creature motion data.** Creatures cannot be posed by hand in the playground, and there is no creature clip format. Either add creature clips (bone keys with ms and easing, plus travel and height), or write these key lists in code.
4. **Creature attack states and open-window hooks.** Events for: wind-up start (with length), travel start, hit (at fill full), open start, open end, recover end, and cancel. The telegraph, the stars, sounds and the Sparring scoring all need these.
5. **Travel inside the wind-up.** The creature moves during the last part of its wind-up and hits at fill full.
6. **Star cue** drawn over a creature while it is open.
7. **Playground support** to play and snap creature attack motions at given ms, for review.

## 9. Renderer

The sheets were drawn by a small design renderer built on main 28b74cb in a local worktree. It draws the real Cinderhound parts and the two stand-ins from JSON pose lists, with the telegraph, stars and dust. It is kept as `src/emb17_renderer.patch` and is not meant to be merged.

## 10. Open questions

For engineering:
1. Can creature motions be data (a creature clip format), or will these keys be written in code?
2. Can the rig support whole-body squash/stretch for the Sproutling? If not, the squash can be faked by lowering the body and widening it only if the model allows.
3. Can the server send wind-up start, hit, open start and open end for each creature, in co-op? (Same question as telegraph issue #163, question 1.)
4. Does the Cinderhound's existing bite motion stay as a separate move, or is it only the end of the lunge? (The attack specs say the bite is the end of the lunge.)

For content (HearthKeeper):
5. Are the Sproutling and Cinderhound open windows (1300 and 1400 ms) right for the lesson order, given they allow one swing? The Brambleback window is now 2000 ms, for two swings.
6. Cooldown after recovery: how long before the creature attacks again?
7. If a player hits a creature during its wind-up, is the attack cancelled? The telegraph spec has a cancel fade.

For Tyson:
8. ~~Are the stand-in Sproutling and Brambleback good enough to review the poses?~~ Answered: Tyson approved the poses, stand-ins included, on 16 December 2026 ("good enough").
9. Star cue: is pale cream right, or should the stars be a different colour?
