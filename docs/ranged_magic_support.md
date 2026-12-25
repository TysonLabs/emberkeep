# Emberkeep Ranged, Magic & Support Combat Parity

**Status:** Design spec, written **December 25, 2026**, for Tyson's review.
**Audience:** Engineering, Design and Content workers building bows, staves, two-handed weapons and the co-op healing staff.
**Tracked by:** the GitHub Epic "Epic: Ranged, Magic & Support Combat Parity (Bows, Staves, 2H Weapons & Co-op Healer)" on `TysonLabs/emberkeep`.

> **Why this exists.** Today only the sword and shield fights well: the 1-2-3 combo (slash down, slash up, shield finisher, #243) with the Shield slam on key `1`. `docs/loot_and_gear.md` (#604) promises **"you are what you equip"**: a player can pick up a bow, a staff, a maul or a greatsword and play it. This spec gives the other three families the same crisp, kid-friendly feel, so every Main Hand item is a real choice.

> **Relationship to earlier weapon design.** `docs/design.md` ("The player and their weapons") describes sixteen weapon types, six skills per type with four in use, weapon levels, and dungeon rules (weapons fixed inside a dungeon; a dungeon cannot start while two members hold the same family). **This spec does not change those rules.** It defines the **basic attack and the key `1` skill** for four weapon families, which is the part every player uses all the time. The other skills of each type stay as `docs/design.md` describes them and are designed later. Where this spec gives a rule for the basic attack or key `1`, it wins for those two actions.

---

## 1. Design Pillars

1. **One control scheme for every weapon.** Left click (`LMB`) is always the basic attack. Key `1` is always the weapon's signature skill. `Shift` is always the dodge. A 6-year-old who learned the sword already knows every other weapon.
2. **You are what you equip (#604).** The Main Hand item decides the moveset. No class lock, no menu to pick a role.
3. **Every family feels different in the hands.** The sword is quick and rhythmic, the bow is aimed and snappy, the staff is glowing and flowing, the two-hander is slow and heavy, the healing staff is gentle and automatic.
4. **Zero aim stress for support.** A parent or younger child playing healer never has to aim at a friend. The game picks the friend who needs help.
5. **Readable colours.** Player effects are cream, gold, cool white or sky blue. Orange and red belong to danger and enemies only.

---

## 2. Shared Controls and Rules (all weapons)

| Input | Does | Fighting bar slot |
|---|---|---|
| `LMB` | Basic attack of the equipped Main Hand | First slot, key cap `LMB` |
| Hold `LMB` | Charge, **only for weapons that have a charge** (the bow's power shot). Other weapons repeat or continue their combo | — |
| `1` | The weapon's signature skill | Second slot, key cap `1` |
| `Shift` | Dodge roll (unchanged) | Last slot |

- **Fighting bar.** The approved action bar v2 (#162, `docs/ui.md`) stays as it is: attack, then the weapon's skills, then Dodge. When the Main Hand changes, the attack slot and the `1` slot change their **icon and name** to the new weapon's moves (for example "Quick Shot" and "Volley"). Slot positions, states, cooldown sweep and key caps do not change.
- **Shapes.** Every move uses one of the five allowed shapes (circle, sector, rectangle, ring, projectile), the range bands (Melee 0–6, Mid 6–16, Long 16–32 blocks), and the size floors (projectile and rectangle at least 1.0 block wide, circle radius at least 1.5, sector at least 25°). See "Combat shapes" in `docs/design.md` and `design/combat/skillshot_rules.md`.
- **Player projectiles travel 30 blocks/s** and stop on solid blocks (existing rule 8).
- **Moving.** Players can always move during these moves. No move holds the player in place for more than 300 ms (existing rule 7).
- **Dodge cancels.** A roll that starts **before** a move's hit or release cancels it, exactly as for the sword (#235, `docs/design.md` "A roll cancels the player's own blow before its hit"). A cancelled key `1` skill gives its cooldown back. A roll after the hit changes nothing.
- **No friendly fire** (existing rule 9). Healing affects allies only.
- **Server decides hits.** As today, the server times each hit from the move's authored hit time, so other players see the same motion.
- **Hit feedback** reuses the built hit-stop and camera shake (`docs/ui.md` "Combat impact"): light hit 50 ms hit-stop and 2 px shake; heavy hit 80 ms hit-stop and 5 px shake. Reduced motion turns both off.
- **Knockback and stagger** exist today only as unused data fields (set to 0, see #243). The moves below that knock back need those fields to work. Until then the moves still land their damage and effects.

All timings below are **design targets in ms from the input**, for both views. They are starting values for tuning in playtests, not locked numbers. Damage values are **relative to the sword's swing** (placeholder damage 10 in #243) so tuning stays simple.

---

## 3. Colour and VFX Palette (locked)

| Use | Colour | Hex |
|---|---|---|
| Player effect core, arrow and bolt trails, hit sparks | Cream | `#FFF4DC` |
| Player effect glow, charge ring, heavy-weapon arcs | Gold / Hearth-Gold | `#F5C451` |
| Swing-trail outer edge (existing sword trail) | Gold | `#D9A441` |
| Bright cores and flashes | Cool white | `#FFFFFF` / `#F4F8FF` |
| **Player healing** (orbs, pulses, `+n` heal numbers' glow) | Sky blue | `#5CC8FF` |
| Healing ground shapes (existing) | Sky, dashed edge and a plus | `#58C4FF` |

- **Orange `#FF8A24` and red `#FF5A1F` are strictly reserved for danger and enemies** (enemy telegraphs, enemy hits). No player weapon effect, trail, charge ring, shockwave or healing effect may use them. This includes fire-looking effects: a "fire" staff bolt is **gold and cream**, never orange.
- Friendly ground outlines stay gold `#D9A441` with a solid edge; healing outlines stay sky with a dashed edge and a plus (existing rule 5).
- Colour is never the only signal: healing also shows a **plus** mark and a sky-blue `+n`; damage shows the usual white `-n`.

---

## 4. Bows (Ranged)

**Feel:** snappy, light, satisfying "thwip". Easy to hit with, rewarding to charge.

### 4.1 Quick shot — tap `LMB`
- A tap (released before 200 ms) fires one arrow straight along the aim.
- **Timing:** arrow leaves at **120 ms**; back to ready at **380 ms**. A held rhythm of taps fires about 2.5 shots a second.
- **Shape:** projectile, **1.25 blocks wide** (above the 1.0 floor, for kids), Long band, up to **24 blocks**.
- **Damage target:** about **0.8×** a sword swing per arrow.
- **VFX:** a thin cream `#FFF4DC` trail with a soft gold `#F5C451` glow, fading over 150 ms. Hit spark in cream and cool white.

### 4.2 Power shot — hold `LMB`
- Holding `LMB` past **200 ms** starts the charge. Full charge at **800 ms** held. Releasing fires.
- **Charge ring:** a **gentle golden ring** (`#F5C451`, thin, soft) closes around the crosshair (first person) or around the bow hand (third person). At full charge it gives one small cream pulse and a soft chime, then holds. No flashing.
- **Full power shot:** arrow leaves **100 ms** after release; **1.6×** quick-shot damage; pierces up to **2** extra enemies in a line; slightly thicker trail.
- **Partial charge** scales smoothly between quick shot and full power.
- **Moving while charging:** allowed at full speed (charge is under the 500 ms slow rule only briefly; keep full speed for simplicity).
- **Cancel:** a right click, `Esc` or a dodge while charging cancels with no shot.

### 4.3 Volley / Multi-Arrow Fan — key `1`
- Fires **3 arrows** in a fan: centre, **−15°** and **+15°**.
- **Timing:** arrows leave at **220 ms**; back to ready at **600 ms**. **Cooldown target 6 s** (same as the Shield slam's 6 s).
- **Shape:** three projectiles, each 1.25 blocks wide, Mid band, up to **16 blocks**.
- **Damage target:** each arrow about **0.7×** a sword swing, so a close pack takes a big hit and a single far enemy takes less than a power shot.
- **VFX:** three cream/gold trails opening like a fan; a small gold ring puff at the bow.

### 4.4 Kid-friendly hitbox assist
- Arrows use the forgiving "any part of the width" rule, plus **aim assist**: if an enemy is within **±6°** of the aim and within range, the arrow bends gently toward the nearest such enemy (at most 6°). Assist never picks a target behind the player or through walls.
- Assist strength is a data value so it can be tuned or turned down later.

### 4.5 Animation targets
| | First person | Third person |
|---|---|---|
| Quick shot | Bow rises from lower right, string snaps at 120 ms, small recoil | Side-on draw, release at 120 ms, upper body only so legs keep walking |
| Power shot | Bow held steady at centre-right, string pulled back as the ring closes | Full draw pose held, slight lean back at full charge |
| Volley | Bow tilts, three quick string snaps read as one flourish | Wide draw, release with a small hop of the bow arm |

---

## 5. Offensive Staves (Magic) — e.g. Amber Lantern Staff

**Feel:** glowing, flowing, magical. Steady damage at range, with a panic button when swarmed.

### 5.1 Lantern bolt — `LMB`
- Fires a glowing **lantern-gold** bolt (`#F5C451` core glow, `#FFF4DC` centre, cool-white sparkle).
- **Timing:** bolt leaves at **180 ms**; back to ready at **520 ms** (about 2 bolts a second).
- **Shape:** projectile, **1.5 blocks wide**, Long band, up to **22 blocks**.
- **Damage target:** about **1.0×** a sword swing.
- **Hit:** soft gold burst, light hit-stop (50 ms).
- Same **aim assist** as the bow (±6°).

### 5.2 Arcane Nova / Lantern Burst — key `1`
- A short-range **golden/cream shockwave** bursts out from the caster and **knocks back** swarming pack enemies.
- **Timing:** wind-up glow **0–260 ms**, burst at **300 ms**, back to ready at **750 ms**. **Cooldown target 8 s**.
- **Shape:** circle around the caster, radius **4.5 blocks** (Melee band).
- **Damage target:** about **1.2×** a sword swing, plus knockback of about **3 blocks** on normal pack enemies (bosses and large creatures are pushed less or not at all).
- **VFX:** a ring of gold light expanding on the ground with cream sparks rising; the lantern on the staff flares cool white for 120 ms. Ground outline is the friendly gold solid edge.
- **Survival role:** this is the staff's way to get out of a swarm, matching "every weapon has a survival skill".

### 5.3 Animation targets
| | First person | Third person |
|---|---|---|
| Lantern bolt | Staff held lower right, lantern brightens 0–180 ms, small forward push at release | Staff raised forward, lantern flare at 180 ms |
| Nova | Staff lifted, then tapped down toward the bottom of the view at 300 ms; ring expands from below the view | Staff raised overhead, tapped to the ground or thrust out at 300 ms, robe and cape sway |

---

## 6. Two-Handed Mauls & Greatswords (Heavy Melee) — e.g. Crystal Troll Maul, Heartfire Greatsword

**Feel:** slow, weighty, crunchy. Fewer hits, bigger hits, big knockback. The opposite rhythm to the quick 1-2-3 sword.

### 6.1 Two-step cleave combo — `LMB`, `LMB`
| Step | Blow | Hit | Back to ready |
|---|---|---|---|
| 1 | Overhead / diagonal cleave | **480 ms** | 900 ms if not continued |
| 2 | Wide returning sweep | **1040 ms** | **1560 ms** |

- Each continued press moves to the next step, like the sword combo (#243). After step 2 the next attack starts at step 1 again.
- **Combo window:** the next press can come from the hit until **350 ms** after it; a late press starts a new step 1.
- **Shape:** sector, **5.0 blocks**, **110°** (Melee band). Wider than the sword's reach feels because of the big arc, but still melee.
- **Damage target:** step 1 about **1.6×** a sword swing; step 2 about **1.8×**. Slower, so damage per second is close to the sword, not far above it.
- **Hit feedback:** heavy hit-stop (**80 ms**) and 5 px shake on each hit; a small cream/gold ground puff where the weapon lands. Step 2 pushes normal enemies back about **1 block**.
- **Broken combos:** a roll, leaving fighting mode or going down breaks the combo, as for the sword.
- **VFX:** a broad cream-and-gold swing arc, thicker than the sword's trail (outer `#F5C451` at 50%, inner `#FFF4DC` at 85%).

### 6.2 Crag Slam / Hearth Slam — key `1`
- The weapon is raised and slammed into the ground, sending a **wide front-arc shockwave**.
- **Name:** "Crag Slam" for mauls, "Hearth Slam" for greatswords. Same move.
- **Timing:** raise **0–520 ms**, slam lands at **600 ms**, back to ready at **1250 ms**. **Cooldown target 8 s**.
- **Shape:** sector in front, **6.0 blocks**, **120°** (Melee band). Clearly wider than the Shield slam's 6 × 3 rectangle, so the two read differently.
- **Damage target:** about **2.5×** a sword swing (the Shield slam placeholder is 25 against a swing's 10).
- **Impact:** heavy hit-stop **80 ms**, 6 px / 200 ms shake (the existing "heavy on the ground" values), the slam crack ring and dust reused from the Shield slam, and knockback of about **3 blocks** on normal enemies.
- **Ground carving:** follows the existing slam carving rules (training grounds only for now; never players' builds, the hearth or roads).

### 6.3 Two-handed and the Off-Hand
- A two-handed weapon occupies the Main Hand and leaves the **Off-Hand empty** (#604). The Shield slam is not available without a shield; key `1` becomes the Crag/Hearth Slam.
- Two-handers have **no block**. Their survival comes from knockback and the dodge.

### 6.4 Animation targets
| | First person | Third person |
|---|---|---|
| Cleave 1 | Weapon enters from upper right, heavy drop, lands at 480 ms, visible weight settle | Full-body wind-up, step forward about 0.4 blocks, lands at 480 ms |
| Cleave 2 | Low returning sweep across the view, lands at 1040 ms | Hip and chest twist through the sweep, lands at 1040 ms |
| Slam | Weapon lifts out of the top of the view, crashes down at 600 ms, camera dips slightly | Overhead raise with both hands, crash at 600 ms, knees bend on impact |

The first-person view must keep the weapon from covering the middle of the screen at the hit, as the sword combo does.

---

## 7. Co-op Healing Staff (Family Support)

**Feel:** gentle, warm, automatic. **Zero aim stress** for parents or younger kids playing healer. The support player always contributes, even alone.

### 7.1 Hearth-Mend orb — `LMB`
- Fires a soft **sky-blue `#5CC8FF`** orb with a cream core and a small **plus** sparkle.
- **Timing:** orb leaves at **200 ms**; back to ready at **650 ms**.
- **Who it goes to (automatic):**
  1. The **nearest injured ally** within **16 blocks** (Mid band) who is not at full health. "Injured" means below full health.
  2. If no ally needs healing, the orb goes to the **enemy nearest the aim** within 16 blocks and **damages it lightly**, so a support player alone or with a healthy family always has something to do.
  3. If there is neither, the orb flies straight ahead and fades at 16 blocks.
- **Homing:** the orb curves gently to its chosen target (turn rate generous enough that moving targets are still reached). Allies are never missed because of aim.
- **Heal target:** about **12%** of the ally's full health per orb (about 12 of 100). **Damage target** against enemies: about **0.5×** a sword swing.
- **Shape:** projectile, **1.5 blocks wide**, homing.
- **VFX on heal:** a soft sky-blue ring rises around the healed ally with a plus, and a sky-blue `+n`. **VFX on enemy hit:** a small sky-blue and cream puff (still no orange or red).
- A downed ally is **not** healed by the orb (see 7.3).

### 7.2 Hearth Sanctuary Pulse — key `1`
- A **sky-blue healing ring** spreads around the caster and tops up nearby family members.
- **Timing:** ring starts at **250 ms**, expands to full size by **600 ms**, back to ready at **900 ms**. **Cooldown target 12 s**.
- **Shape:** circle around the caster, radius **6 blocks** (Melee band). Ground outline: healing sky, dashed edge and a plus.
- **Heal target:** about **20%** of full health to each ally inside, including the caster.
- **Speeds up revives:** a **downed** ally inside the ring gets up **twice as fast** (their remaining down time is halved). This builds on the existing downed rule ("Up you get!", about 3000 ms down in `docs/design.md`) and on the planned co-op pick-me-up; it does not add a new revive system.
- **VFX:** sky-blue ring with cream sparkles and small plus marks rising from each healed player.

### 7.3 Revives
- The healing staff does not replace getting back up. Downed players still get up on their own as today; the Sanctuary only makes it faster.
- Zero gear loss on knockout (#604) is unchanged.

### 7.4 Animation targets
| | First person | Third person |
|---|---|---|
| Hearth-Mend orb | Staff held lower left or centre, tip glows sky blue 0–200 ms, gentle forward bob | Staff raised, tip glow, soft release at 200 ms |
| Sanctuary Pulse | Staff lifted, sky-blue ring spreads out from the bottom of the view | Staff planted or raised overhead, ring spreads on the ground around the feet |

---

## 8. Weapon Swapping from the 10-Slot Equipment (#604)

- **The Main Hand decides everything.** Equipping a Main Hand item sets the basic attack, the key `1` skill, the fighting bar icons and names, and the held model, all at once. The Off-Hand matters only for sword-and-shield (the Shield slam needs the shield).
- **Where:** from the 10-slot character paperdoll (#604) or the inventory. Equipping is one click/press on the item, as gear is equipped today.
- **When:** the existing rule stays: **weapons are swapped outside combat and outside the dungeon** (`docs/design.md`). Trying to swap during a fight is refused with the usual refused-press feedback, and the item stays in the bag.
- **Swap feel:** the new weapon is in hand within **250 ms**, with a short crossfade from the old stance to the new weapon's ready stance, in both views. Cooldowns belong to each weapon's skill and are kept while it is unequipped (no cooldown reset by swapping).
- **Two-handed:** equipping a two-handed weapon moves the Off-Hand item back to the bag (never dropped or lost). Equipping a one-handed weapon again does not auto-equip the old shield; the player picks it.
- **Held models:** each gear tier and unique already has voxel models on `design/ui-pass-1` (`models/gear/tiers/*`, `models/gear/uniques/*`). Bows, tier staves and a healing staff model are still to be made (Section 10).

### 8.1 Which item uses which moveset
| Main Hand item | Family | Basic attack (`LMB`) | Key `1` |
|---|---|---|---|
| Sword (with shield) | Melee | 1-2-3 combo (#243) | Shield slam |
| Sword (no shield) | Melee | 1-2-3 combo, finisher becomes a sword spin or stays a sword strike (engineering keeps current behaviour) | none unless a shield is worn |
| Maul, greatsword, two-handed blade (e.g. Crystal Troll Maul, Heartfire Greatsword) | Heavy melee | 2-step cleave | Crag / Hearth Slam |
| Bow | Ranged | Quick shot / power shot | Volley |
| Offensive staff (e.g. Amber Lantern Staff) | Magic | Lantern bolt | Arcane Nova |
| Healing staff | Support | Hearth-Mend orb | Hearth Sanctuary Pulse |

Each weapon item carries a **moveset** field (sword, heavy, bow, staff, healing staff). Design sets it per item.

---

## 9. Summary Table

| Family | `LMB` | Hit / release | `LMB` hold | Key `1` | Key `1` hit | Key `1` cooldown |
|---|---|---|---|---|---|---|
| Sword & shield (existing) | 1-2-3 combo | 332 / 832 / 1410 ms | — | Shield slam | existing | 6 s |
| Bow | Quick shot | 120 ms | Power shot, full at 800 ms | Volley (3 arrows, ±15°) | 220 ms | 6 s |
| Offensive staff | Lantern bolt | 180 ms | — | Arcane Nova (r 4.5) | 300 ms | 8 s |
| Two-handed | 2-step cleave | 480 / 1040 ms | — | Crag / Hearth Slam (6 blocks, 120°) | 600 ms | 8 s |
| Healing staff | Hearth-Mend orb | 200 ms | — | Hearth Sanctuary Pulse (r 6) | 250–600 ms | 12 s |

---

## 10. Design Asset Checklist

- [ ] **Animation clips** (third person + authored `first_person` block) for: bow quick shot, bow charge hold and power shot, Volley; staff bolt, Arcane Nova; two-handed cleave 1, cleave 2, broken-combo recoveries, Crag/Hearth Slam; Hearth-Mend orb, Sanctuary Pulse; ready stances for bow, staff, two-handed and healing staff.
- [ ] **Voxel models:** bows for the six tiers, tier staves, a **Co-op Healing Staff**, and two-handed tier weapons (uniques Crystal Troll Maul, Amber Lantern Staff and Heartfire Greatsword already exist).
- [ ] **Fighting bar icons:** Quick Shot, Volley, Lantern Bolt, Arcane Nova, Cleave, Crag/Hearth Slam, Hearth-Mend, Sanctuary Pulse.
- [ ] **VFX:** arrow trails, golden charge ring, lantern bolt, gold/cream nova ring, heavy swing arc, slam shockwave, sky-blue mend orb, sky-blue sanctuary ring, plus sparkles.
- [ ] **Audio** (handed to the Audio & Game Feel work): bowstring release, charge-full chime, volley, bolt cast, nova burst, heavy cleave impacts, slam boom, soft heal chime, sanctuary swell.

---

## 11. Open Details (placeholders; do not block the build)

- Final damage, heal amounts, cooldowns and knockback distances (targets above are starting values).
- Whether aim assist strength is a setting.
- Knockback needs the unused knockback/stagger fields from #243 to be made to work.
- How weapon levels and the other skills of each type (`docs/design.md`) attach to these basic attacks.
- Whether the sword without a shield keeps a finisher.
- Whether arrows or bolts use ammunition (proposed: **no ammunition**, family-friendly).
