# Aggro, Leashing & Survivability (Diablo 4 Model)

Decided by Tyson on 25 December 2026: Emberkeep's creature aggro, leashing and player survivability follow **Diablo 4's model**, not Path of Exile 2's. That means tight, pack-based aggro, a firm open-world leash that resets creatures cleanly, sealed boss arenas, and rechargeable **Health Potions** refilled by **Health Orbs** from defeated creatures and from **boss HP-bar notches** every 25% of boss HP, plus gentle out-of-combat regen.

This document is the tuning spec for the engineering Epic that builds it. Every number below is a **default to tune in playtests**, not a final balance value. Distances are in blocks across the ground.

## 0. Standing Rules This Spec Follows

- **Colour rule (critical).** Orange `#FF8A24` and red `#FF5A1F` are **strictly reserved for enemy danger and telegraphs**. Player healing, Health Potions and Health Orbs use Emberkeep's **player-healing palette**: **sky blue `#5CC8FF`**, warm cream `#FFF4DC`, and soft gold `#F5C451` accents. **Never red health globes**, even though Diablo 4 uses them. Healing ground shapes keep their existing sky-blue dashed edge and plus (`docs/design.md`, Telegraphs).
- **Third-person only** (locked 25 December 2026, #641). Every cue in this spec (alert marks, leash shimmer, orbs, potion HUD, boss HP notches) must read from the third-person gameplay camera. Nothing here depends on a first-person view.
- **Ages 6+ family co-op.** Pulls are readable before they happen, leashes stop one child from dragging a whole zone onto the family, retries cost nothing, and siblings never compete for healing pickups.
- **Soulslike mini-bosses and raid bosses** (`docs/combat_feel_and_vfx_quality_bar.md` §1.5, #635, #639). Boss survivability rewards dodging, Perfect Parries and co-op support, and a wipe resets the boss cleanly for an instant retry.
- **Knockout rules are unchanged by this spec.** Open-world knockout keeps the Hearth-Bubble rules in `docs/onboarding_and_coop.md` §4.2 (12 s bubble, 2 s teammate revive); dungeon and sparring downed rules stay as they are. Zero gear loss (#604) is unchanged.

## 1. Pack-Based Aggro Radius

Tight, readable, pack-based aggro, so a family can choose its fights and walk past what it does not want.

| Situation | Default aggro radius | Notes |
|---|---|---|
| Open-world pack, player walking | **14 blocks** (range 12–16) | Measured from the creature to the player, with line of sight |
| Player sprinting or moving fast past a pack | **10 blocks** (about 70%) | Passing through quickly is safer than lingering |
| Player mounted (only if mounts ship) | **10 blocks** | Same idea as Diablo 4's tighter mounted aggro |
| Dungeon pack | **12 blocks** | Corridors keep pulls naturally local |
| Creature is hit by a player from any distance | Aggro immediately | Ranged and magic pulls (#606) still alert only that creature's pack (§1.2) |

### 1.1 Line of sight
- A creature only notices a player it can see. Solid blocks block sight. Height differences of more than about 4 blocks do not aggro across ledges unless the creature has a clear view.

### 1.2 Packs, not zones
- Every open-world and dungeon creature belongs to a **pack** (a linked `pack_id` set at spawn).
- When one creature becomes alert or is hit, it alerts the other members of **its own pack** within an **8-block call-for-help radius**.
- A call for help **never chains** from pack to pack. Neighbouring packs stay idle unless a player enters their own aggro radius or hits them.
- A pack is small by default: about **3–6 creatures** in the open world.

### 1.3 The alert beat
Before a newly alerted creature lunges, it plays a short, readable **alert beat** so kids can see the pull coming:
- **Duration:** about **600 ms** (never under 400 ms), during which the creature turns its head/body toward the player and does not attack.
- **Visual:** a small **cream `#FFF4DC` exclamation mark** with a dark `#14110F` outline above the creature's head. It is **not** orange or red, because the alert is a notice, not an attack telegraph. The creature's normal orange/red attack telegraphs start only when it winds up an attack.
- **Audio:** a short creature bark/chirp, one per pack alert (not one per creature), so a pack does not make a wall of noise.
- If the player leaves the aggro radius during the alert beat, the creature returns to idle without chasing.

## 2. Open-World Leashing vs. Sealed Boss Arenas

### 2.1 Open world: firm leash

| Rule | Default |
|---|---|
| Home anchor | The creature's spawn point (or its pack's centre) |
| Leash distance | **27 blocks** from the home anchor (range 24–30) |
| Out-of-sight leash | About **6 s** without line of sight to any player it is chasing |
| Return speed | About **1.5×** its chase speed, straight back to the home anchor |
| Reset heal | Back to **full HP over about 1.5 s** once it reaches home |

When a creature leashes:
1. It **drops aggro** and stops attacking.
2. It turns **evading**: it cannot be damaged or staggered, and hits on it show no damage numbers. Evading is shown with a **subtle cool-white shimmer** (`#FFF4DC` at low opacity), never orange or red.
3. It **sprints back** to its home anchor, ignoring players on the way.
4. On arrival it **rapidly regenerates to full HP**, clears the evading shimmer, and returns to idle. Its pack returns together.

This makes kiting an open-world creature far from its home pointless, and lets a family disengage cleanly by running away.

### 2.2 Dungeons: looser leash
- Dungeon creatures leash at **40 blocks** from their home anchor (range 36–44), so corridor fights feel natural and players can pull a pack back a little.
- The same evade, return and reset behaviour applies, so players still cannot train-pull a whole dungeon into one room.
- Dungeon mini-bosses follow §2.3, not the dungeon leash.

### 2.3 Mini-bosses and raid bosses: sealed arenas
- Mini-bosses and raid bosses **do not leash**. They stay locked on the players inside their **dedicated arena**.
- The arena is **sealed** when the fight starts (a fog-gate / arena boundary in the boss's own look), so players cannot kite the boss out to cheese it. Players who try to leave are stopped at the boundary; the boundary reads clearly from the third-person camera and is not orange/red unless it is itself a hazard.
- **Reset:** if **every player in the arena is knocked out**, or **every player leaves** the arena, the boss **cleanly resets to full HP**, clears its phase state, damage looks and arena changes, and returns to its start position.
- **Retry:** players retry instantly from the **Waystone / fog-gate** right outside the arena, with **zero gear loss** and no corpse run (§1.5 of the Combat Feel & VFX Quality Bar).
- The Heartfire Dragon's arena, waystone and Heroic challenge depend on #579 and are not blocked by this spec.

## 3. Diablo 4-Style Health Potions & Health Orbs

### 3.1 Health Potions

| Property | Default |
|---|---|
| Charges | **4** at the start; upgradeable to **5**, then **6**, through progression / the hearth |
| Instant heal | **35% of Max HP** at once |
| Heal over time | **+15% of Max HP over 3 s** (smooth) |
| Cooldown | **1 s** between drinks, so panic-tapping cannot waste two charges |
| At full HP with full charges | Drinking is refused with the normal refused-press feedback; no charge is spent |
| Input | A dedicated **Potion slot** on the fighting bar, beside the player's health. **Key binding is not locked here**: `Q` is only an example, and `Q`/`E` already strafe in third person (`docs/architecture.md`). Engineering proposes a free key and reports it in the PR |
| Ownership | **Personal.** Each player has their own charges |

- Potion visuals use the healing palette: a sky-blue `#5CC8FF` drink flash and rising motes, a cream `#FFF4DC` core, and soft gold `#F5C451` sparkles. The HUD slot shows the remaining charges as pips in sky blue and cream.
- Drinking does not interrupt movement. Whether it can be used during a dodge roll follows the existing skill rules; it never grants i-frames.

### 3.2 Health Orbs

Health Orbs are **sky-blue `#5CC8FF` glowing droplets** with a cream core and a soft gold rim. **They are never red or orange.**

| Source | Drop rule |
|---|---|
| Defeated normal creature | **15%** chance |
| Defeated elite creature | **35%** chance |
| Any defeated creature while at least one player in the party is below **60% HP** | Chance **doubled** (normal 30%, elite 70%) |
| Boss HP-bar notches | **Guaranteed** (see below) |

- **Pickup:** walking within **2.5 blocks** pulls the orb to the player (magnet pickup). No button press is needed.
- **Effect:** an orb **refills 1 Potion charge**. If that player's charges are already full, it instead **instantly heals about 15% of Max HP**. If charges and HP are both full, the orb stays on the ground for someone who needs it (until it expires).
- **Lifetime:** orbs fade after about **30 s**, with a gentle blink in the last 5 s.
- **Readability:** a soft sky-blue glow and a small bob, visible from the third-person camera, and never bright enough to hide enemy ground telegraphs.

### 3.3 Boss HP-bar notches
- A mini-boss or raid boss HP bar shows **notches at 75%, 50% and 25%** of its HP.
- Each time the boss's HP crosses a notch, **2–3 sky-blue Health Orbs** pop out into the arena near the boss, spread so players can reach them without standing in a telegraph.
- Notches are drawn in the healing palette (sky blue / cream), not orange or red.
- A boss reset (§2.3) restores the notches, so each attempt gives the same chances.

### 3.4 Co-op fairness
- **Potion charges are personal.**
- **Health Orbs from boss notches are personal-instanced:** each player in the arena sees and picks up their own copy, so siblings never race or fight over them.
- Orbs from defeated creatures are also personal-instanced in co-op, for the same reason. In solo play this makes no difference.
- Picking up an orb never takes it from another player.

### 3.5 Waystone / Hearthyard refill
- Touching any **lit Waystone**, or returning to the **Hearthyard**, **refills all Potion charges to max**.
- Respawning or retrying after a knockout or a boss wipe refills charges to max as well, so a retry never starts with empty potions.

## 4. Out-of-Combat Regen & Survivability Balance

| Rule | Default |
|---|---|
| Out-of-combat delay | Regen starts after **5 s** of neither taking nor dealing damage |
| Regen rate | **8% of Max HP per second** |
| Interrupted by | Taking damage, dealing damage, or being knocked out |
| Visual | A faint sky-blue `#5CC8FF` shimmer on the health bar while regenerating; no big effect |

- Out-of-combat regen keeps families moving between packs instead of waiting or burning potions after every fight.
- **In combat, survival stays active.** Players rely on:
  - **Health Potions** and Health Orbs (this spec),
  - **#606 Support healing** (sky-blue healing shapes),
  - **#635 dodge-roll i-frames** (middle of the roll) and **Perfect Parry**,
  - **#639 poise / stagger / guard-break** windows, and the boss punish and stagger windows in §1.5.
- Regen never runs during a boss fight while the player is dealing or taking damage, so boss survival stays about timing and teamwork, not waiting.

## 5. Save & Protocol

- Potion charges and Health Orbs are **runtime state**. Charges refill to max when a world loads, so they need no saved field.
- The **maximum charges upgrade** (4 → 6) should be **derived** from progression the game already saves where possible.
- If a new saved field is truly needed (for example the potion upgrade level or lit-waystone state beyond what the v25 base PR already adds), **do not bump the save or protocol version independently**. Coordinate with the **save v25 / protocol 36 base PR**, which already covers lit waystones.

## 6. Tuning Defaults Summary

| Setting | Default |
|---|---|
| Open-world aggro radius | 14 blocks (12–16); 10 when sprinting past or mounted |
| Dungeon aggro radius | 12 blocks |
| Pack call-for-help radius | 8 blocks, same pack only, no chaining |
| Alert beat | ~600 ms, cream `#FFF4DC` exclamation, one bark per pack |
| Open-world leash | 27 blocks (24–30) from home anchor, or ~6 s out of sight |
| Dungeon leash | 40 blocks (36–44) |
| Leash return | Evading (cool-white shimmer), 1.5× speed, full HP over ~1.5 s at home |
| Boss arenas | Sealed; reset to full HP on party wipe or exit; instant retry |
| Potion charges | 4 (upgradeable to 6) |
| Potion heal | 35% instant + 15% over 3 s; 1 s cooldown |
| Orb drop chance | 15% normal, 35% elite; doubled if any party member < 60% HP |
| Boss notches | 75% / 50% / 25%, each pops 2–3 sky-blue orbs |
| Orb pickup | Magnet within 2.5 blocks; +1 charge, or ~15% HP if charges full; 30 s lifetime |
| Out-of-combat regen | After 5 s, 8% Max HP per second |

## 7. Checklist

- [ ] Open-world packs aggro within about 12–16 blocks with line of sight, tighter when players sprint past.
- [ ] Alerting one creature alerts only its own pack within about 8 blocks; pulls never chain across packs.
- [ ] Newly alerted creatures show the alert beat (cream exclamation, head turn, one bark) before attacking.
- [ ] Open-world creatures leash at about 24–30 blocks from home (or ~6 s out of sight), turn evading with a cool-white shimmer, sprint home, and reset to full HP.
- [ ] Dungeon creatures use the looser ~36–44 block leash with the same reset.
- [ ] Mini-boss and raid boss arenas are sealed; a party wipe or exit resets the boss to full HP, and retry is instant with zero gear loss.
- [ ] Health Potions start at 4 charges (upgradeable to 6), heal 35% instantly + 15% over 3 s, and have a 1 s cooldown.
- [ ] Health Orbs are sky blue `#5CC8FF` with cream and gold, never red or orange, and refill 1 charge (or heal ~15% HP if charges are full).
- [ ] Boss HP bars show notches at 75%, 50% and 25%, each dropping 2–3 sky-blue orbs.
- [ ] Co-op orbs are personal-instanced; potion charges are personal.
- [ ] Lit Waystones and the Hearthyard refill all Potion charges.
- [ ] Out-of-combat regen starts after 5 s at about 8% Max HP per second.
- [ ] No healing, potion, orb or regen visual uses `#FF8A24` or `#FF5A1F`, and enemy telegraphs stay readable in 4-player co-op.
- [ ] Every cue reads from the third-person camera (#641).
