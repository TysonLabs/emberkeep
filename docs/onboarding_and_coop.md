# Emberkeep Onboarding & Co-op Play

**Status:** Locked design decisions, confirmed with Tyson on **December 25, 2026**: the **courtyard arrival + Heartfire Dragon flyover** cold open, and **LAN auto-discovery + 4-letter room codes** for joining.
**Audience:** Engineering, Design and Content workers building the first-session intro, the tutorial loop, family joining, and co-op play.
**Tracked by:** the GitHub Epic "Epic: Onboarding (Skyrim-Style Cold Open) & Family Co-op Play" on `TysonLabs/emberkeep`.
**Builds on:** [Loot & Gear](loot_and_gear.md) (#604: personal loot fountains, ground compare card, zero gear loss), [Ranged, Magic & Support Combat](ranged_magic_support.md) (#606: bows, staves, two-handed weapons, healing staff), [Audio & Game Feel](audio_game_feel.md) (#607: dragon roar and wing-beat, loot chimes, hit-stop), the Heartfire Dragon Raid (#579), the world layout in [World Hex Map](world_hex_map.md) and `design/world_zones_and_keeps_spec.md`, and the launcher family join flow (#540).

> **Why this exists.** Skyrim's opening works because you are dropped straight into the story, the endgame dragon appears in the first minutes, and you learn the controls while moving through a wide-open world. Emberkeep's version is the kid-friendly form of that beat: **Pip** greets you in the ruined Home Keep courtyard, the **Heartfire Dragon** swoops overhead and flies up to the Summit, and a **2-minute playable loop** teaches moving, fighting, loot and the Hearth before you walk out into the Mossy Meadowlands. Co-op makes sure a family can go from launching the game to playing together in under a minute.

> **Relationship to earlier rules.**
> - **Quest Board from Stage 0.** `design/world_zones_and_keeps_spec.md` opens the *Bounty & "What Next, Keeper?" Board* at Home Keep **Stage 1**. This spec's locked decision is that the **Home Hex Quest Board is open from Stage 0**, showing the first gold `!` card. **Daily / Family Bounties still unlock at Stage 1** as before. Where the two disagree about when the board itself appears, this document wins.
> - **Downed players.** `docs/design.md` ("Player health") and the training-grounds sparring rules down a player for about **3000 ms**, then they get up on their own. #606 builds the healing staff's Sanctuary Pulse on that rule. This spec adds the **Hearth-Bubble knockout and 2-second teammate revive** for open-world and co-op play (Section 4.3). It does not change the sparring-ring or dungeon downed rules by itself; see Stop Conditions in the Epic.
> - **Dungeon parties.** `docs/design.md` says nobody joins a dungeon that has started, and dungeon difficulty is set by the party size at the start. **Drop-in / drop-out scaling in this spec applies to the open world, zones, bosses and the raid terrace, not to dungeon runs**, unless Tyson decides otherwise.
> - **Launcher joining.** #540 designed "Play with Family" with home-network game cards, a short join code on Host, and typed addresses under "Grown-ups: type an address", and noted that v2.6.0 has no LAN discovery or join codes. This spec locks the player-facing choice (LAN auto-discovery + 4-letter room code) and describes the flow; it does not decide the network implementation.

---

## 1. Design Pillars

1. **Show, don't tell.** No walls of text. Every tutorial step is a short Pip line or a picture prompt, and the player learns by doing.
2. **The dragon in the first 30 seconds.** Every new player sees the Heartfire Dragon early, so they know *why* the Keep needs rebuilding and *who* is waiting on the mountain.
3. **Any playstyle from minute 1.** Sword and shield, bow, staff or healing staff, chosen at the Starter Weapon Rack (#606, "you are what you equip", #604).
4. **Together in under a minute.** Same-Wi-Fi family members join with one click; remote family members type four letters.
5. **Zero friction when things go wrong.** No game-over screen, no gear loss, no soft-locks. A knocked-out player is always back up within seconds, alone or with family.
6. **Readable colours.** Sky blue `#5CC8FF` is friendly and helpful (bubbles, revives, healing). Orange `#FF8A24` and red `#FF5A1F` stay **strictly reserved for danger**.

---

## 2. Skyrim-Style Kid-Friendly Cold Open (Ages 6+)

### 2.1 Courtyard arrival + Heartfire Dragon flyover

| Time (approx.) | Beat |
|---|---|
| 0:00 | Fade in on the **ruined Home Keep courtyard** on the Home Hex `[0, 0]` (Stage 0: crumbled walls, open sky, dim flickering Central Hearth). **Pip** is waiting and greets the player. |
| ~0:08–0:25 | **Within the first 30 seconds**, the 10× colossal **Heartfire Dragon** (#579: ~35–40 block wingspan) swoops overhead. Heavy wing-beats (`dragon_wing_beat.wav`, #607) and a **resonant roar** (`dragon_roar.wav`, #607) — huge and brassy, never a horror scream. |
| ~0:15 | The dragon **casts a giant shadow across the courtyard**. It **knocks loose an ember spark**, which drifts down and lands near the Hearth, glowing. |
| ~0:25 | The dragon banks away and **flies up to the Summit Basalt Terrace** on Dragon's Mountain Keep `[0, -5]`, visible on the northern horizon. |
| ~0:30 | Control returns to the player. Pip points to the ember spark and the Starter Weapon Rack. The 2-minute loop begins. |

- **Kid-safe tone.** The flyover is awe-inspiring, not frightening: the dragon never attacks, never hurts anyone and never damages builds (same rule as the ambient flyovers in `design/world_zones_and_keeps_spec.md`). No sudden loud stingers beyond the roar, and the roar swells in rather than cracking.
- **Camera.** The flyover may guide the camera briefly, but it never takes longer than about 25 seconds and can be skipped with one press after the first viewing (for example on a replayed new world). Skipping never skips the ember spark landing.
- **Sound.** Use the #607 dragon cues (`bosses.heartfire_roar`, `bosses.heartfire_wing_beat`) rebuilt as recipes; the prototype WAVs are listening targets only.

### 2.2 The 2-minute playable tutorial loop (zero walls of text)

| Step | What the player does | What it teaches | Target time |
|---|---|---|---|
| **1. Move & Look** | Follow Pip a few steps to the **Starter Weapon Rack** right beside the ruined Hearth. Choose one: **Meadow Copper Sword & Shield**, **Shortbow**, **Lantern Staff**, or **Healing Staff**. | Moving, looking, and picking a playstyle (#606). | ~20 s |
| **2. First Fight** | Defeat **2 playful meadow critters** that wandered into the courtyard. | Basic attack (`LMB`), secondary / block / ability (key `1`), dodge (`Shift`), and hit-stop + impact sound feedback (#607). | ~30 s |
| **3. First Loot Fountain** | The critters pop a **personal instanced loot fountain** (#604). Pick up a shiny **Meadow Copper** piece using the **1-second ground compare card**, then equip it. | Loot fountains, rarity beams and chimes, comparing and equipping. | ~25 s |
| **4. Wake the Hearth & Open World** | Pick up the ember spark and drop it into the Hearth to light it. Check the **Home Hex Quest Board** (open from Stage 0), which shows the first gold `!` card **"Trouble in the Meadow"**. Walk straight out the front gate into **Mossy Meadowlands**, with the Summit visible on the horizon. | The core loop: Hearth → Quest Board → Adventure → Craft. | ~30 s |

- **Starter Weapon Rack.** Each weapon sits on the rack with its picture and name. Taking one equips it in the Main Hand (sword brings its shield in the Off-Hand). Players can come back to the rack and swap later, outside combat (#606 §8). The Healing Staff is a real choice here, so a younger sibling or parent can start as the family healer.
- **Meadow critters.** Playful and harmless-looking (for example Sproutlings), tuned so a 6-year-old wins easily with any of the four weapons. They pop, they do not scream (#607).
- **Personal loot.** Each player gets their **own** fountain and their own Meadow Copper piece (#604 §4.4), so siblings never race for the tutorial drop.
- **Prompts.** One short prompt at a time, with the key or button picture (for example the `LMB` key cap). Prompts fade once the player does the action. No modal tutorial windows.
- **Quest Board.** Always shows **1 Main Story card** (gold `!` + big zone icon). The Optional Craft/Gear card and Daily/Family card follow the Quest Board rules from Content; Daily Bounties open at Stage 1.
- **Total length.** From fade-in to walking out the gate: about **2 minutes** for a first-time player.

### 2.3 Co-op intro behaviour

- **Starting together.** If a family starts a new world together (everyone in before the world opens, or joining within the arrival), **everyone experiences the Dragon flyover and the 2-minute loop together**. The flyover plays once for the group, timed to the same moment for all.
- **Each player** picks their own weapon from the rack and gets their own loot fountain.
- **Late joiners** (joining after the intro has started or finished) **skip the intro cutscene**, **spawn right at the lit Hearth beside the Starter Weapon Rack**, and see a one-button **"Warp to Party"** prompt that takes them to their family.
- If a late joiner arrives while the Hearth is not yet lit, they still spawn beside the rack and can join the loop in progress; the "Warp to Party" prompt appears as soon as the party is away from the courtyard.
- The intro plays **once per player per world**. A returning player loads in at their last place (or the Hearth) with no flyover.

---

## 3. Co-op Hosting & Joining (v1)

### 3.1 LAN auto-discovery (same Wi-Fi)

- When a family member hosts a world, other Emberkeep games **on the same Wi-Fi / home network** see it **automatically** on the **Join** screen ("Play with Family", #540).
- Each hosted world is a **named card** (for example `"Dad's game · Pine Hollow"`) with **one big JOIN** button. One click joins. No address, no code.
- Cards appear within a few seconds of opening the Join screen and disappear when the host stops.
- If nothing is found, the screen says so kindly and shows the room-code entry.

### 3.2 4-letter room code (remote family)

- For family members who are **not** on the same network (cousins, grandparents), the host screen shows a **large 4-letter Room Code** that a child can read out over a call.
- **Alphabet:** capital letters only, **excluding ambiguous characters**: no `O`, `I` or `L` (and no digits, so `0`/`1` never appear). Proposed set: `A B C D E F G H J K M N P Q R S T U V W X Y Z` (23 letters).
- Entry is **case-insensitive**; lower-case typing is shown as capitals. Letters are shown large and spaced.
- A wrong or expired code gets a kind message (for example "Hmm, no game with that code. Check the letters?") and lets the player try again. Never a harsh error.
- The code lasts while the host's world is open and changes when the world is hosted again.
- **Grown-ups path:** typing an address stays available under "Grown-ups: type an address" (#540), and existing passwords keep working as today (`docs/server.md`).

### 3.3 Network implementation (not decided here)

How room codes reach a host outside the home network (relay, rendezvous service, or router setup) is an **engineering proposal for Tyson to approve**. Discovery or codes must not weaken the existing join protections, and any protocol change or new network listener needs Tyson's sign-off (see Stop Conditions).

---

## 4. Drop-In Co-op Play

### 4.1 1–4 player drop-in / drop-out scaling

- A world holds a party of **1–4 players** (`docs/design.md`).
- Players can **join or leave mid-session** with **zero restarts**.
- **Enemy HP and boss toughness scale smoothly** with the number of players currently in the world (or in the fight, for bosses), easing to the new value over a few seconds rather than jumping. Enemies keep their current health percentage when the scale changes, so joining never heals or kills an enemy outright.
- A player who joins mid-fight appears safely (not inside an enemy telegraph) and can fight right away.
- A player who leaves mid-fight does not punish the rest: the fight scales down.
- Dungeon runs keep their existing party rules (Section "Relationship to earlier rules").

### 4.2 Knockout & Hearth-Bubble revive (zero friction)

- **No game-over screens. No gear loss** (#604 §6).
- When a player's health runs out, they are **knocked out** and enter a glowing **sky-blue `#5CC8FF` Hearth-Bubble**. They cannot move or fight, and cannot be hurt, while inside.
- **Teammate revive: 2 seconds.** Any teammate revives them by **standing near** the bubble or **holding Interact** for **2 seconds**. A clear **radial ring** fills around the bubble and a soft **chime** plays when the revive completes (reuse `hits.revive`, #607).
- The revived player gets up with partial health and a short safe moment, as downed players do today.
- **Automatic self-recovery fallback: about 12 seconds.** If nobody revives them, the bubble opens by itself after about **12 seconds**, so a solo player or a family of 6-year-olds never gets soft-locked. The bubble shows a gentle ring counting down so the player can see they will be up soon.
- **Healing staff synergy (#606):** a downed ally inside a **Hearth Sanctuary Pulse** recovers twice as fast (remaining time halved), for both the teammate revive and the fallback.
- **Everyone down at once:** if every player is in a bubble, all of them recover together when the fallback ends, back at a safe spot nearby (for example the last safe ground or the Hearth), with no penalty.
- Knocked-out players keep all gear, materials and quest progress.

### 4.3 Co-op HUD

Visual style follows the approved in-game slate look (#542): translucent dark slate `#14161C` / `#161820`, **1px muted-gold hairline borders**, clean **sans-serif** type, **zero filigree**.

- **Party bars (left side).** Compact health/status bars for each teammate: name, slim health bar, and a small sky-blue bubble icon when knocked out. Hidden in solo play.
- **Off-screen teammate arrows.** When a teammate is off screen, a small arrow at the screen edge points toward them, with their name or colour.
- **Warp to Teammate.** One button, available from the `[M]` map (on a teammate's marker) or as a **quick-warp prompt** when players are far apart. Warping lands beside the teammate on safe ground, never inside a boss telegraph. Not available while knocked out.
- Late joiners see **"Warp to Party"** (Section 2.3), which uses the same warp.

### 4.4 Non-typing pings & emotes

A **3-button quick emote/ping wheel** so a 6-year-old can coordinate without typing:

| Ping | Meaning | World icon |
|---|---|---|
| **"Follow me!"** | Come to me / let's go | Marker over the pinging player |
| **"Look here!"** | Look at this spot, creature or drop | Marker at the aimed spot |
| **"Need heal!"** | I need help | Sky-blue plus over the pinging player |

- Each ping shows a **world icon** and plays a short, distinct, friendly **chime**, and appears briefly on the party bars. Nothing depends on sound alone.
- Pings are visible to the whole party and fade after a few seconds. A short cooldown stops spam.
- The wheel opens with one button/key and picks with one more press or click; it never needs text input.
- Ping colours are friendly (gold, cream, sky blue), never danger orange or red.

---

## 5. Design Asset Checklist

- [ ] **Intro staging:** ruined courtyard arrival framing, dragon flyover path from the courtyard to the Summit, giant courtyard shadow, ember spark prop and landing.
- [ ] **Starter Weapon Rack** voxel model with Meadow Copper Sword & Shield, Shortbow, Lantern Staff and Healing Staff displayed.
- [ ] **Tutorial prompts:** one-at-a-time key-cap prompts for move, attack, ability, pickup, equip, light the Hearth.
- [ ] **Quest Board** model at Stage 0 with the gold `!` "Trouble in the Meadow" card.
- [ ] **Hearth-Bubble** VFX (sky blue `#5CC8FF`), revive radial ring, fallback countdown ring, revive chime.
- [ ] **Party bars, off-screen arrows, warp prompt** in the slate style.
- [ ] **Ping wheel** and three world icons + chimes.
- [ ] **Join screen** cards for LAN worlds and the large 4-letter room code display/entry (with #540).

---

## 6. Open Details (placeholders; do not block the build)

- Exact intro timings within the "first 30 seconds" and "about 2 minutes" targets.
- Which two meadow critters wander into the courtyard (proposed: Sproutlings).
- Scaling curve per extra player (starting proposal: smooth, less than linear, so a family of four still feels heroic).
- Health restored on revive (starting proposal: 50, as today) and safe time after revive (starting proposal: 1500 ms, as today).
- Exact fallback time (starting proposal: 12 seconds) and revive time (locked: 2 seconds).
- Distance at which the quick-warp prompt appears.
- Ping wheel key/button and cooldown.
- How remote room codes are resolved over the internet (Section 3.3).
