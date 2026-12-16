# Skill-shot rules v1 (2026-12-15)

The basic rules that every future attack is built from, player and enemy. Design lead decision, at the owner's request. New reach values come from issue #120: https://github.com/TysonLabs/emberkeep/issues/120

Note: WildStar was studied for principles only (mobile melee, a "budget" trade-off between range, mobility and damage, and telegraphs that exist so players can move). Nothing is copied. See issue #120.

## 1. Units and measuring

1. Distances are in **blocks**. 1 block = 0.5 m.
2. Range is measured from the **middle of the caster's body**.
3. Vertical reach is **±3 blocks**.
4. A target is hit if **any part of its width** is inside the shape (the forgiving rule).

## 2. Shapes

Only five shapes are allowed. Any other shape needs a design decision.

1. **Circle**: around the caster, or at a point.
2. **Sector** (cone).
3. **Rectangle**: a line from the body.
4. **Ring**: a donut with a safe middle.
5. **Projectile**: a moving shot with a width.

## 3. Range bands

Every skill names its band.

| Band | Reach from the body's middle |
|---|---|
| Melee | 0–6 blocks |
| Mid | 6–16 blocks |
| Long | 16–32 blocks |

Examples from issue #120 (all melee):

| Attack | Shape | Size |
|---|---|---|
| Slash | Sector | 4.5 blocks, 130° |
| Chop | Sector | 4.0 blocks, 50° |
| Thrust | Sector | 5.0 blocks, 30° |
| Shield Slam | Rectangle | 6 blocks long × 3 blocks wide |

## 4. Size floors for readability

1. Circle radius: at least **1.5 blocks**.
2. Rectangle width and projectile width: at least **1.0 block**.
3. Sector: at least **25°**.
4. Enemy shapes always leave a **reachable safe spot**.

## 5. Telegraphs

1. Every shape draws its ground outline in the D1 style: a double edge, #14110F outside and #FFF4DC inside.
   - **Friendly:** gold #D9A441, solid edge.
   - **Enemy:** ember #FF8A24, spiked edge and stripes.
   - **Healing:** sky #58C4FF, dashed edge and a plus.
2. **Enemy telegraphs** appear at the start of the wind-up. The fill grows from the middle out, and the hit lands when the fill is full.
3. **Enemy wind-up:** at least **600 ms** in the spring tier, and never under **400 ms** in any tier.
4. **Player skills** show the outline while aiming and flash it on release.

## 6. Aiming

1. Clicking a skill slot or pressing its key **aims** it. Releasing or confirming fires it (issue #81).
2. Directional shapes face the mouse or stick.
3. Point circles follow the cursor, held to the skill's maximum range.
4. Right-click or Esc **cancels** aiming, with no cooldown spent.

## 7. Moving while attacking

1. Players can **always move** during melee skills.
2. A wind-up longer than **500 ms** slows the player to **50%** instead of stopping them.
3. No player skill holds the player in place for more than **300 ms**.

## 8. Projectiles

1. Enemy projectiles travel **10–14 blocks/s**, so they can be dodged.
2. Player projectiles travel **30 blocks/s**.
3. Projectiles stop on solid blocks.
4. Ground shapes are **not blocked by walls** in v1.

## 9. Friendly fire

1. There is **no friendly fire**.
2. Healing shapes affect **allies only**.

## 10. Trade-offs

1. A longer range, a bigger shape or a shorter wind-up must be paid for with **less damage, a longer cooldown or a longer recovery**.
2. No skill is best at everything.
3. Enemy melee is at most **3.5 blocks**, shorter than the player's swing.

## 11. Dodge

1. A dodge roll gets you out of shapes.
2. The existing dodge rules are unchanged. This document does not define invulnerability frames.

## 12. Spec template

Every new skill or enemy attack fills in this table. Mark unknown fields **TBD**; do not invent timings.

| Field | Example: Shield Slam |
|---|---|
| Name | Shield Slam |
| Who uses it | Player |
| Shape | Rectangle, from the body's middle |
| Size | 6 blocks long × 3 blocks wide |
| Range band | Melee |
| Wind-up ms | TBD |
| Active ms | TBD |
| Recovery ms | TBD |
| Cooldown | TBD |
| Moving while casting | TBD |
| Damage tier | TBD |
| Telegraph colour | Friendly: gold #D9A441, solid edge |
| Sound cue | TBD |
| Age-6 readability notes | Straight strip, clearly different from the swing's sector (issue #120) |

Blank template:

| Field | Value |
|---|---|
| Name | |
| Who uses it | |
| Shape | |
| Size | |
| Range band | |
| Wind-up ms | |
| Active ms | |
| Recovery ms | |
| Cooldown | |
| Moving while casting | |
| Damage tier | |
| Telegraph colour | |
| Sound cue | |
| Age-6 readability notes | |
