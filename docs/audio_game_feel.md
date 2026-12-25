# Emberkeep Audio & Game Feel Spec

**Status:** Design proposal with prototype sounds, **December 25, 2026**. Tyson asked for Audio & Game Feel to be worked on; the sounds still need his approval by ear.
**Audience:** Engineering (Opus 5.6 builder, Astra 6.3 reviewer), Design and Content.
**Tracked by:** the GitHub Epic "Epic: Audio & Game Feel Pass (Loot Chimes, Boss Cues & Zone Ambience)" on `TysonLabs/emberkeep`.
**Builds on:** [Sound](https://github.com/TysonLabs/emberkeep/blob/main/docs/audio.md) (the audio contract on `main`: recipes, events, places, mixer, director), [The sounds of places](https://github.com/TysonLabs/emberkeep/blob/main/docs/audio-places.md), and [Loot & Gear](loot_and_gear.md) (five rarity tiers and their colours).

---

## 0. What the engine already does (read this first)

The design branch `design/ui-pass-1` does not contain the sound code, but **`main` already has a full sound system**. This spec adds to it; it does not replace it.

- **Every sound is made by code from recipe files** in `data/audio/recipes/`, and `data/audio/events/` says which recipe each game event plays. There are no recordings and no AI-made effects (`docs/audio.md`).
- **Engine rate:** `internal/synth.Rate = 48000`. `cmd/soundtool` reads WAV files only at **48,000 Hz, 1 or 2 channels, 16-bit PCM or 32-bit float**. Spoken-line MP3s are 24 kHz mono and go through their own path.
- **Names** are `family.thing` in small letters, and the family is the file name (`hits.heal` lives in `hits.json`).
- **Existing sounds to reuse, not duplicate:** `hits.*` (including `hits.heal`, `hits.revive`, `hits.downed`), `bosses.*` (fight start/won, wind-ups and attacks), `places.*` beds and calls (meadow wind, birds, frogs, owls, torch), and `keep.*`.
- **Rules for every sound** (`docs/audio.md`): ages 6 and up; nothing scary, sudden or harsh; creatures pop, they do not scream; danger has its own low, rough wind-up sound and players are bright and warm; nothing depends on sound alone; nothing is copied from another game or a recording.

### Prototype WAVs

`audio/prototypes/` holds **original, synthesized reference sounds** (made with numpy from oscillators and seeded noise; the generator is `audio/prototypes_src/make_prototypes.py`). They are **listening targets**, not shipped assets: engineering rebuilds each one as a recipe in `data/audio/recipes/` that sounds like the prototype, then Tyson approves it by ear.

| File | Format | Length | Peak | What it is |
|---|---|---|---|---|
| `loot_chime_common.wav` | 48 kHz, mono, 16-bit PCM | 0.55 s | 0.80 | Common (White): one soft bell |
| `loot_chime_uncommon.wav` | 48 kHz, mono, 16-bit PCM | 0.85 s | 0.80 | Uncommon (Emerald): two rising notes |
| `loot_chime_rare.wav` | 48 kHz, mono, 16-bit PCM | 1.85 s | 0.80 | Rare (Sky Blue): three-note rising arpeggio + sparkle |
| `loot_chime_epic.wav` | 48 kHz, mono, 16-bit PCM | 2.60 s | 0.80 | Epic (Royal Purple): four-note run landing on a held fifth, shimmer |
| `loot_chime_legendary.wav` | 48 kHz, mono, 16-bit PCM | 4.20 s | 0.80 | Legendary (**Hearth-Gold**): warm resonant D major chord that blooms and rings |
| `dragon_roar.wav` | 48 kHz, mono, 16-bit PCM | 4.60 s | 0.85 | Colossal roar: sub-bass body + brassy harmonics + rasp, room tail |
| `dragon_wing_beat.wav` | 48 kHz, mono, 16-bit PCM | 1.10 s | 0.80 | Heavy leathery downstroke: air whoosh, leather snap, body thump |
| `dragon_claw_slam.wav` | 48 kHz, mono, 16-bit PCM | 2.70 s | 0.85 | Basalt claw slam: stone crack, low thud, rubble tail |
| `heal_staff_chime.wav` | 48 kHz, mono, 16-bit PCM | 2.60 s | 0.70 | Warm sky-blue healing chime |

All nine are checked: no clipped samples, and they start and end at silence (no clicks). Lengths include the reverb tail. **Why 48 kHz and not 44.1 kHz:** 48 kHz is what the engine and `soundtool` use, so a 44.1 kHz file would be refused.

The prototypes are **mono** because a sound with a place in the world is heard as one point (`docs/audio.md`). Zone beds are the exception and should be wide **stereo** loops (two wind layers panned −1 and +1).

---

## 1. Borderlands-style Loot Audio

Goal: a 6-year-old hears in one second that something dropped and how good it is, even without looking. Each rarity has its **own chime**, so colour is never the only signal (`loot_and_gear.md` §4.2).

### 1.1 Five escalating rarity chimes

All five are in **D major**, the key of the land's tune (`docs/audio-places.md`), so they sit inside the music. They escalate by **number of notes, length, brightness and tail**, not just by loudness.

| Rarity | Colour | Chime | Notes (MIDI) | Length feel | Proposed event |
|---|---|---|---|---|---|
| Common | White `#E6EAF2` | One soft, short bell | D6 | ~0.5 s | `loot.drop_common` |
| Uncommon | Emerald `#3CD070` | Two rising notes a fourth apart | D6 → F6 | ~0.8 s | `loot.drop_uncommon` |
| Rare | Sky Blue `#4BA3FF` | Three-note rising arpeggio + light sparkle | D5 → F#5 → A5 (+ A6 sparkle) | ~1.2 s + tail | `loot.drop_rare` |
| Epic | Royal Purple `#A56BFF` | Four-note run landing on a bright held fifth, shimmer, small room | D5 → F#5 → A5 → D6 (+ A6) | ~1.8 s + tail | `loot.drop_epic` |
| Legendary / Boss | **Hearth-Gold** `#F5C451` | Warm, resonant D major chord that blooms over a soft low root, slow shimmer, long ring | D3/D4 root + D5 F#5 A5 D6 + D7 crown | ~3 s + tail | `loot.drop_legendary` |

- The chime plays **when the drop lands or the beam appears**, once per drop, at the drop's position.
- **Personal drops:** each player hears the chime for **their own** drops (`loot_and_gear.md` §4.4). A family member's Legendary does not play loudly for everyone; optionally play it very quietly for others as a shared "ooh" moment (open detail).
- Several drops at once: play the **highest rarity's** chime in full and the others quieter or not at all, so the fountain does not become a pile of bells.
- Legendary may duck music and beds slightly (the bosses' events already use `duck`), never silence them.
- **No orange or red cue.** Rarity sound never borrows the danger wind-up character (low and rough).

### 1.2 Loot fountain pop

- `loot.fountain_pop`: a short, happy **pop + whoosh up** as items launch (about 0.25 s), then soft **landing ticks** as each item hits the ground (about 0.08 s each, varied pitch).
- The rarity chime follows the pop by about 150–250 ms, so the ear hears "something flew out" and then "and it's this good".

### 1.3 Pickup, equip, salvage, display

| Moment | Sound | Feel |
|---|---|---|
| Pick up | `loot.pickup` | Short bright pluck/zip into the bag, ~0.15 s; pitch rises slightly with rarity |
| Equip | `loot.equip` | Soft, satisfying clasp/buckle with a tiny warm tone, ~0.2 s |
| Unequip | `loot.unequip` | Same clasp, lower and softer |
| Compare card appears | `loot.compare_show` | Very quiet tick, quieter than hover; never repeats while walking past |
| Salvage | `loot.salvage` | Hammer tap + material crumble into a pouch, ~0.5 s; ends on a small bright note |
| Place on Armor Stand | `loot.stand_place` | Wooden stand knock + soft cloth/metal settle, ~0.4 s |

UI sounds stay **subtle and consistent** (`docs/ui.md`, "Sound"): nothing loud or cartoonish.

---

## 2. Heartfire Dragon Raid Audio (#579)

The Heartfire Dragon is the 10× colossal endgame raid boss with a 61-bone rig. Its sounds should feel **huge but not frightening**: big, warm and brassy, never a horror scream (ages 6+).

Timings come from the dragon's clips in `data/animation/heartfire_dragon/`.

| Cue | Clip timing | Sound | Proposed event |
|---|---|---|---|
| **Roar** | Fight start, phase changes, after `hurt` | Layered **sub-bass** body (~35–45 Hz) + **brassy** harmonic resonance (formants ~250–1400 Hz) + breathy rasp, growl wobble ~23 Hz, big caldera reverb tail. Swells in, holds, falls away. Prototype: `dragon_roar.wav` | `bosses.heartfire_roar` |
| **Wing-beat** | `fly` loop is 1.5 s; `wing_gust` hit at 1150 ms | Heavy **leathery** downstroke: low air whoosh sweeping up then down, leather snap at the catch (~0.36 s), soft body thump. Prototype: `dragon_wing_beat.wav` | `bosses.heartfire_wing_beat`, `bosses.heartfire_wing_gust` |
| **Flame breath** | `flame_breath`: flares at 1100, 1500, 1900, 2300 ms; hit at 1600 ms | **Inhale** (rising, airy pull, 0–1100 ms, the audio telegraph), **ignition** whoomp at ~1500 ms, then a **sweeping fire rush** that follows the breath across the terrace, crackle and low roar underneath, fading by ~3400 ms | `bosses.heartfire_breath_inhale`, `bosses.heartfire_breath_fire` |
| **Claw slam** | `claw_slam` hit at 1250 ms | Sharp **basalt crack**, heavy low thud with pitch drop, rubble scatter tail, short caldera reverb. Prototype: `dragon_claw_slam.wav` | `bosses.heartfire_claw_slam` |
| Defeat | `death` hit at 2400 ms | Roar falls into a long low sigh, embers settle; then the victory sting and loot fountain | `bosses.heartfire_defeat` |

- **Telegraphs are heard and seen.** The inhale and the slam wind-up are the audio side of the ground telegraphs; the visual telegraph stays the main signal.
- Raid cues use the bosses' distance (`near` 12, `far` 120) and high priority, and may duck music a little.
- Wing-beats in `fly` line up with the downstroke of the wing animation; use clip `events` marks once clips support them (`docs/audio.md`, "Sounds in a clip").

---

## 3. Five Zone Ambient Beds

Beds are **quiet**: the birds and nearby things are what a player notices (`docs/audio-places.md`). Each zone gets a stereo bed plus occasional calls placed around the player. Reuse existing `places.*` and `wildlife.*` recipes where they fit.

| Zone | Bed | Now and then | Proposed place |
|---|---|---|---|
| **Mossy Meadowlands** (Lv 1–3) | Soft breeze through grass | Songbirds by the hour, leaves, bees near flowers | `zones.meadowlands` |
| **Goblin Crags** (Lv 4–6) | Canyon wind, a little hollow and whistling | Distant **crystal chimes**, falling pebbles, goblin clatter far off | `zones.goblin_crags` |
| **The Bubbling Bog** (Lv 5–7) | Slow, thick **muck bubbles**, wet air | Frogs at dusk and night, crickets, drips, boardwalk creaks | `zones.bubbling_bog` |
| **Whispering Amberwood** (Lv 7–9) | Autumn wind through dry leaves, soft "whisper" of leaves | **Lantern chimes**, falling leaves, owl at night, wisp shimmer near shrines | `zones.amberwood` |
| **Dragon's Mountain Keep** (Lv 9–10) | Low **caldera rumble**, thin high wind | **Ember crackle**, falling stones, distant dragon breath/rumble near the summit | `zones.dragons_mountain` |

- Day/night follows the existing hours in `docs/audio-places.md` (dawn birds, night beds from 19:45). No separate twilight mode.
- Beds crossfade over about 2–4 s when the player crosses a hex edge, with no gap or jump.
- Beds loop with no seam (`synth.Sound.Loop`).
- Nothing in a bed should sound like a danger telegraph.

---

## 4. Combat Tactile Feel

### 4.1 Hit-stop (already built)
Keep the existing values in `data/effects/impact.json`: **light 50 ms**, **heavy 80 ms**, **ground 80 ms**; creature, stone and crystal hits have no hit-stop. "Reduced motion" turns hit-stop off. Sound does not pause during hit-stop; the impact transient lands on the first held frame.

### 4.2 Impact layers
Every hit is **three layers** landing together:

1. **Transient:** the crisp contact (blade bite, string snap, staff knock).
2. **Body:** the weight (low thump; heavier for mauls and slams).
3. **Material:** what was hit, from the existing `hits.*` family (`hits.soft`, `hits.stone`, `hits.crystal`, `hits.wood`, `hits.metal`, `hits.shell`, `hits.ward`...).

| Weapon | Swing / release | Hit character |
|---|---|---|
| Sword | Quick bright whoosh | Sharp slice + light body |
| Shield | Short shove | Solid wooden/metal knock, block "clonk" on a successful block |
| Two-handed maul | Slow heavy whoosh | Deep thud, long body |
| Bow | String creak + snap, arrow flight whistle | Thock into the target |
| Staff (magic) | Rising hum + cast shimmer | Elemental burst on hit (fire crackle, frost chime, arcane pop) |
| Healing staff | Soft cast breath | **Warm sky-blue healing chime** (prototype `heal_staff_chime.wav`): gentle rising D5 → F#5 → A5 with a soft low warmth, never loud |

- Player sounds are **bright and warm**; enemy wind-ups are **low and rough** (`docs/audio.md`).
- Healing uses the friendly sky-blue look (`#4BA3FF` family / mend shimmer `#58C4FF`), and its sound is soft and kind.
- Ranged, magic and support parity is designed alongside this pass; share the same three-layer impact model.

### 4.3 Mix priorities
1. Danger telegraphs and player hurt.
2. Raid boss cues.
3. Legendary / Epic loot chimes.
4. Hits and weapon sounds.
5. Other loot and UI.
6. Beds and music.

---

## 5. Delivery checklist

- [ ] Recipes and events for the 5 rarity chimes, fountain pop, landing ticks, pickup, equip, unequip, salvage, armor-stand place.
- [ ] Heartfire Dragon roar, wing-beat, wing gust, breath inhale, breath fire, claw slam, defeat.
- [ ] Five zone places with stereo beds and calls, with hex-edge crossfades.
- [ ] Three-layer impacts for sword, shield, maul, bow, staff; healing staff chime.
- [ ] `go run ./cmd/soundtool check` finds no clipping, clicks or silence.
- [ ] Tyson approves the sounds by ear against the prototypes.

## 6. Open details (do not block)

- Whether other family members hear a quiet version of someone's Legendary chime.
- Final loudness targets per group once heard in the full mix.
- Music for the zones and the raid (out of scope for this pass).
