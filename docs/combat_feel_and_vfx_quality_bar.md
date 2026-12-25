# Combat Feel & VFX Quality Bar

**Status:** Draft for Tyson to review (25 December 2026). Written after the request to compare Emberkeep's models, animations and effects with **Path of Exile 2**, then check whether our current engine can reach that bar.
**Audience:** Design, Engineering and Content workers tuning creature rigs, combat animation, hit feedback and visual effects.
**Engine audited:** `origin/main` @ `473976a0` (Go + raylib).
**Builds on:** [Animation](animation.md), [Models](models.md) (creature `looks`), [Audio & Game Feel](audio_game_feel.md) (#607: hit-stop), the rig pilot in #627 (raise `MaxBones`), dodge-roll i-frames (#202, #635), late-recovery cancels and input buffering (#235), and the skill-shot rules (#121).

> **Why this exists.** Path of Exile 2 is the gold standard for weighty ARPG combat: every heavy attack has a readable wind-up, a snap, and a recovery, hits land with real impact, and effects are built in layers. It is also a dark, realistic game for adults, and its endgame is known for visual clutter where player spells hide enemy danger on the floor. This document takes the **weight and layering** from PoE 2 and leaves the **realism and clutter** behind, so Emberkeep keeps its chunky, bright, readable voxel look for ages 6+.

---

## Part 1: The Emberkeep Combat Feel & VFX Quality Bar

### 1.1 Models & Silhouettes

| | Path of Exile 2 | Emberkeep target |
|---|---|---|
| Look | High-poly, dark gothic, physically based materials, cloth and chain physics | Chunky, readable voxel models with clear shapes and bright colours |
| Life | Subtle secondary motion everywhere (cloth, hair, chains, tails) | **Secondary motion on dedicated bones**: cloaks, capes, tails, jaws, ears, dangling chains, and glowing weak spots |
| Damage | Armour cracks, parts break off, bosses change look between phases | **Damage states** through creature `looks`: cracked armour, a broken plate, an exposed glowing core |

**Borrow:** not realism, but **secondary motion and damage states**. A voxel creature reads as "alive" when its tail lags behind a turn, its jaw snaps open on a roar, and its crystal armour cracks when it is staggered.

**Rules:**
- Every elite and boss has at least one secondary-motion part (tail, cloak, chain, jaw, ears or dangling bits).
- Every boss has at least two looks: its normal look and a **damaged / staggered** look (cracked armour, exposed weak spot).
- Weak spots glow in the boss's own colours (for example the garden boss's gold `weak_glow`), never in the danger orange/red unless the weak spot is itself an attack warning.
- Silhouettes stay readable at gameplay camera distance: big shapes first, small details second.

### 1.2 Animations & Combat Feel

PoE 2's combat weight comes from timing and reaction more than from polygon count.

| Element | PoE 2 | Emberkeep target |
|---|---|---|
| Attack cadence | Clear **wind-up → hold → snap → recovery** on big attacks | Same four beats on every heavy player and enemy attack. Enemy wind-ups stay at least 600 ms in spring (#121) |
| Movement while attacking | Attacks blend with movement | Upper/lower-body layers: legs keep walking or turning while the upper body attacks or aims (#235) |
| Cancels | Dodge-rolls cancel recovery cleanly | Dodge roll cancels a blow before its hit (#202); late-recovery cancel window on combos and slams (#235); early presses are buffered |
| Reactions | Heavy **hit-react, stagger and guard-break** states, brief hit-stop on impact | Every creature **flinches** when hit, flashes briefly, and elites/bosses **stagger** when their poise breaks, opening a punish window |

**Rules:**
- **Hit reaction:** every creature that takes a hit plays a short flinch (about 100–250 ms) that never interrupts a telegraphed enemy attack already in its wind-up, so dodging stays fair.
- **Hit flash:** a hit creature flashes briefly toward white on the impact frame, together with the hit-stop.
- **Hit-stop:** light hits short, heavy hits and finishers longer, scaled by `data/effects/impact.json` and `feel.json`.
- **Stagger / guard-break:** elites and bosses have a poise value. Breaking it plays a stagger clip and shows the damaged look, and the boss stays open to bonus damage for a short, clearly signalled punish window.
- **Knockback:** small creatures and light hits can push targets back a little; bosses resist knockback but can still stagger.
- **Death:** a defeated creature plays its death clip (or the existing defeat shrink) instead of just disappearing.
- **Kid-friendly:** reactions are bouncy and readable, never gory. No blood; debris, puffs, sparks and stars instead.

### 1.3 Effects (VFX) & Readability

**3-beat layered VFX.** Every meaningful attack or ability is built in three beats:

1. **Telegraph (buildup):** the ground shape fills over the wind-up, charge particles gather, and the sound rises in pitch. Enemy telegraphs are always visible.
2. **Impact:** a bright flash, **directional** voxel debris thrown away from the blow, a camera punch and hit-stop, and the hit sound on the same frame.
3. **Aftermath:** fading weapon ribbons or trails, ground scorch / frost / crack marks, rising embers or dust that settle and fade.

**Strict Emberkeep colour rule (this is where we beat PoE 2 on co-op readability):**
- Orange `#FF8A24` and red `#FF5A1F` are **reserved strictly for danger**: enemy telegraphs, enemy projectiles, hazards.
- Player and friendly effects use **cream, gold and sky blue** (`#5CC8FF` for friendly and helpful effects such as healing and revives).
- In 4-player co-op, a player must always be able to see enemy floor danger through friendly effects. Friendly effects never use the danger colours, and never fully cover a telegraph.

**Rules:**
- Impact debris flies **away from the blow** (directional), not in a random puff, for heavy hits and slams.
- The impact sound, flash, hit-stop and debris all start on the same frame.
- Aftermath marks fade within a few seconds and never hide a new telegraph.
- Particle counts are capped per effect and on screen so 4-player co-op stays readable and smooth.

### 1.4 Quality Bar Checklist

A zone's combat passes the bar when:
- [ ] Every creature flinches and flashes when hit, and plays a death when defeated.
- [ ] Every elite/boss has a stagger or guard-break with a visible punish window.
- [ ] Every heavy attack reads as wind-up → hold → snap → recovery.
- [ ] Dodge and late-recovery cancels work, and early presses are buffered.
- [ ] Every elite/boss has secondary motion on at least one part.
- [ ] Every boss has a damaged look that gameplay turns on.
- [ ] Every signature attack or ability has all three VFX beats.
- [ ] No friendly effect uses `#FF8A24` / `#FF5A1F`, and enemy telegraphs stay visible in 4-player co-op.

### 1.5 Soulslike Mini-Boss & Raid Boss Design Pillars (Demon's Souls DNA, Ages 6+ Friendly)

Tyson is a fan of Soulslike games, starting with **Demon's Souls**. Every mini-boss and raid boss from here on is built to these four pillars: the mastery and rhythm of Soulslike boss fights, kept fair and rewarding for ages 6+ and for family co-op.

**1. Learnable Movesets & Punish Windows**
- Each boss has a small set of distinct, telegraphed **2–3 hit combos** that players can learn by watching and retrying.
- Include deliberate **delayed attacks** (for example a delayed overhead slam) that catch panic-rolling, so timing beats mashing.
- Every combo ends in an **explicit recovery window** where players can safely step in to punish. The window is readable: the boss holds its recovery pose, and the end of the window is signalled before the next wind-up.
- Combos and delays stay within the telegraph rules in 1.2 (enemy wind-ups at least 600 ms in spring, #121).

**2. Dodge I-Frames, Perfect Parry & Poise-Break**
- Builds on the dodge-roll i-frames and Perfect Parry in #635 and the poise / stagger / guard-break work in #639.
- Rolling **through** a sweep, or landing a **Perfect Parry**, drains the boss's poise. When poise breaks, the boss guard-breaks into a **glowing weak-spot stagger window** where players deal bonus damage.
- **No punishing stamina bar** that locks young players out of basic swings or dodges. Mastery comes from **timing and positioning**, not from managing a resource.

**3. Demon's Souls Set-Piece & Weak-Point Mechanics**
- Every mini-boss and raid boss has **at least one readable arena or weak-point gimmick**, so bosses feel like memorable encounters rather than HP sponges. Examples:
  - Breaking armour or legs to topple a giant.
  - Using destructible pillars for cover from a signature attack.
  - A **50% HP phase shift** that turns on the boss's `damaged` look (see 1.1) and adds a new signature attack.
- The gimmick is shown, not hidden: the weak point glows in the boss's own colours (1.1), and arena objects that matter read clearly at gameplay camera distance.
- Phase shifts and gimmicks follow the colour rule in 1.3: danger stays orange/red, weak spots and friendly effects do not.

**4. Zero-Friction Retry (Family-Friendly Bonfire)**
- A **Waystone / fog-gate** sits right outside the boss arena and offers an **instant retry** after a defeat.
- **Zero gear loss and no corpse-run penalty.** Learning a boss's rhythm should feel rewarding, not punishing, for families and solo challengers alike.
- Retry returns players quickly to the arena entrance so each attempt starts the fight, not a long walk back.

**Boss Pillars Checklist** (in addition to 1.4), a mini-boss or raid boss passes when:
- [ ] It has distinct, telegraphed 2–3 hit combos, including at least one delayed attack.
- [ ] Every combo ends in a clearly readable recovery / punish window.
- [ ] Dodging through sweeps and Perfect Parries drain poise, and a poise break opens a glowing weak-spot stagger window.
- [ ] No stamina cost prevents basic swings or dodges.
- [ ] It has at least one readable arena or weak-point gimmick (for example armour/leg break, cover pillars, or a 50% HP phase shift with a `damaged` look and a new signature attack).
- [ ] A Waystone / fog-gate outside the arena gives an instant retry with no gear loss or corpse run.

---

## Part 2: Go + raylib Engine Feasibility & Gap Assessment

Audited on `origin/main` @ `473976a0`.

### 2.1 Verdict

**Yes — our Go + raylib engine can hit this quality bar.** Surprisingly, **most of the plumbing is already built** (roughly 70% or more): the animation blending, cancels, hit-stop, telegraphs and layered effect beats all exist. What is missing is mostly **wiring** (authored clips and systems the game never starts) plus a few targeted **Small/Medium** upgrades. We do not need a new engine, and we should not chase realistic rendering.

### 2.2 Tier A — Already Built & Ready Today

| Area | What exists on `main` |
|---|---|
| Easing | `internal/pose/keys.go` supports `in-out`, `linear`, `in`, `out`, `hold` and `cubic-bezier` easing, enough for wind-up, hold, snap and recovery timing |
| Blending | `internal/pose/blend.go` uses quaternion slerp for chest and wrists; `data/blending/blending.json` has upper/lower-body layer masks and crossfades, including an 80 ms fade into the dodge roll |
| Cancels | Dodge roll cancels a blow before its hit (#202); sword combo and shield slam have a late-recovery cancel window (#235, `combat.CancelOpen` in `internal/combat/chain.go`); input buffering keeps early presses |
| Hit-stop & shake | `impact.Felt` in `cmd/internal/impact/feel.go` holds the body and shakes the view, driven by `data/effects/impact.json` and `feel.json` |
| Telegraphs | `cmd/internal/telegraph` draws a ground shape that fills over the wind-up, flashes before the hit, and fades if cancelled |
| Particles | `data/effects/emitters.json` has debris, dust, blade, spark (additive), splinter, ember and sparkle. Emitters have an `aim` (`away`, `back`, `facing`, `out`, `up`, `around` and others), so **directional debris is already possible in data** |
| Layered beats | `data/effects/abilities.json` adds mote, flame, ribbon, decal, ring_wave and sparkle, with beats `gather`, `release`, `hit`, `leave` and `after`: already close to the 3-beat structure |
| Marks & aftermath | `data/effects/marks.json` has swing trail, crack ring, ground ripple, Cinderhound scorch with embers, and defeat shrink |
| Lighting | `cmd/internal/glow` adds up to 4 point lights in shaders |
| Secondary motion (partial) | Tails sway procedurally in walk (`internal/creature/creature.go`); the Ember Censer chain is simulated (`internal/pose/chain.go`); the cape lifts on a hinge (`cmd/internal/figure/cape.go`) |
| Clip timing for sound & effects | Clips carry timed `events` (sounds, and for creatures effects and cues at a bone), which gives a base for syncing sound to animation |

### 2.3 Tier B — High-Leverage Engine Upgrades (Small/Medium Effort)

| # | Upgrade | Effort | Why it matters |
|---|---|---|---|
| 1 | **Wire hit reactions and the hit flash.** 16 creatures already have authored `hurt.json` and `death.json` clips (`data/animation/<creature>/`), **but the game never plays them**: the creature animator plays a walk and gallop by code and the attack clip over them (`docs/architecture.md`). Start `hurt` when a blow lands and `death` at health 0. Also extend the white hit flash `impact.Flashed` (`cmd/internal/impact/dummy.go`), which today is only wired to the training dummy, to all creatures. | Small | The single biggest combat-feel win for the least work: hits will finally look like they land |
| 2 | **Wire creature `looks` to gameplay.** Creature `looks` (part swaps, hide/show) are parsed and validated, but `docs/models.md` says "Nothing in the game changes a creature's look yet." Trigger looks on staggered, below 50% health, and armour break. The garden boss already has a gold `weak_glow` and `double_spark` to build on. | Small | Damage states and boss phases without new art systems |
| 3 | **Add knockback and poise / stagger / guard-break.** `internal/fluidity/fluidity.go` already has `knockback_blocks` and `stagger_ms` fields and says "Not used yet: the game has no knockback or stagger." Apply them, add poise to elites and bosses, and add a clearly signalled boss punish window. | Medium | Gives heavy hits weight and rewards good play |
| 4 | **Land #627 (`MaxBones = 256`).** `MaxBones = 64` in `internal/creature/file.go`; creature rigs on `main` have 3–20 bones. Raising the limit leaves room for secondary-motion bones: cloaks, tails, jaws, ears, chains and weak spots. | Small–Medium | Lets the #627 rig pilot and later zone rigs carry secondary motion |
| 5 | **Optional polish.** A lightweight fake bloom (additive glow halo) or a 2-pass bloom for weak spots and rare drops (`cmd/internal/glow` notes "There is no bloom"), plus a lightweight spring-bone helper for dangling parts (there is no general spring-bone solver today). | Medium | Extra shine and life; nice to have, not required to pass the bar |

**Also worth wiring (Small):** `docs/audio.md` says the sounds in a creature's clip are read and checked, but "the game does not play them". Playing those sound marks would put creature wind-ups, snaps and roars in sync with their animation, which supports the 3-beat VFX timing.

**Suggested order:** 1 → 2 → 4 (#627) → 3 → sound marks → 5.

### 2.4 Tier C — Not Worth Chasing in Go + raylib / Voxel Art

- **High-poly cloth and hair simulation.** Voxel parts are rigid; secondary-motion bones, the chain simulation and a small spring helper give the look we want at a fraction of the cost.
- **Heavy volumetric fog.** Expensive, and it hurts readability for young players and co-op.
- **Deferred physically based rendering and global illumination.** Fights the chunky voxel style and is a large renderer rewrite for little gain.

### 2.5 Summary

| Tier | Items | Effort |
|---|---|---|
| A — Ready today | Easing, slerp, upper/lower masks, dodge and recovery cancels, hit-stop and shake, filling telegraphs, additive sparks, directional emitter aim, 5-beat `abilities.json`, scorch and trail marks, 4 point lights | None |
| B — Targeted upgrades | Hurt/death playback + hit flash; `looks` triggers; knockback + stagger; #627 bone limit; creature clip sounds; optional bloom and spring bones | Small to Medium |
| C — Skip | Cloth/hair sim, volumetric fog, deferred PBR / GI | Not worth it |

With Tier B items 1–4, Emberkeep can meet the Combat Feel & VFX Quality Bar in Part 1 while keeping its bright, readable, kid-friendly voxel style.
