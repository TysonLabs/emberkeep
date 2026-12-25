# World Structure & Progression: Split Central Hearth Home Keep, 1–3 Hex Leveling Zones & Dragon's Mountain Keep

Design + Content/PX specification by Emberkeeper (Design), with zone themes, level bands and rebuild milestones from HearthKeeper (content). 24 December 2026.

Direction from Tyson, 24 December 2026:
- Leveling happens in **zones of 1–3 hexes**, and each zone is clearly marked on the world map. Each leveling zone has its own theme, features, creatures, quests and secrets.
- The player hexes should be **clustered together around a central hearth** as the central hub, perhaps by splitting one hex for the players and the centre so everything is close and easy to reach.
- **The castle stays the end game.**
- The **Central Hearth in the players' hex is a ruined keep that the family works to rebuild**, and **the dragon lives in the central mountainous tower/keep**.

This spec turns that direction into one world loop for ages 6+:

> **Home Hex** (ruined Home Keep + clustered family plots) → **1–3 hex leveling zones**, outward by level band → **the Dragon's Mountain Keep** (endgame).

Engineering issue: [#549](https://github.com/TysonLabs/emberkeep/issues/549). Map consumer: [#546 In-Game Map ([M]) Overhaul](https://github.com/TysonLabs/emberkeep/issues/546).

Checked against `main` at `e0f5b373` (v2.6.0 plus docs).

---

## 0. What exists today (so the change is clear)

- **Hexes** (`internal/hexgrid`, `internal/worldgen/land.go`, #368): flat-top hexes of 1.25 acres, about **153 blocks across** (76 m, a run of about 13 seconds).
- **The Heart**: the middle hexagon plus rings 1 to 3, **37 hexagons**, about 1070 blocks across, owned by the server. Nobody can build there, the host included. The **Keep** stands on its Crag (a 60 m cliff) in the middle, with the Heartfire burning on the Spire, seen from every plot (`docs/keep.md`, K1–K11 built).
- **Player plots**: on **ring 4**, up to 18 of its 24 places, each a whole hex with its own hearth, placed in order round the Heart. Ring 5 is fogged land.
- **No zones exist in the data.** Nothing groups hexes into leveling zones or gives them names or level bands. The Keep's wards have enemy level bands (`data/keep/wards.json`), but the open world has none.
- **Spring dungeons** (`data/dungeons/spring.json`): Flooded Root Cellar (Lv 1–3), Overgrown Glasshouse (Lv 3–6), Hollow Under the Old Tree (Lv 6–9), and The Elemental's Garden (Lv 9–10), which opens when each solo dungeon is cleared once and ends with the Nature Elemental and a guaranteed Spring Ember.
- **The dragon** (`docs/dragon.md`, quests 21–25, set piece `warm_way`): big, shy and soft, curled round the Heartfire with its egg. It has no attack, no roar and no chase. Its colours are cream, gold and warm brown; **no orange is used, because orange is danger.**
- **The `[M]` map**: the basic full world map on `M` is in draft PR [#548](https://github.com/TysonLabs/emberkeep/pull/548) (#542, option B). #546 is the larger map revamp and already asks for zone borders, names and level bands **read from zone data**.

---

## 1. Split Central Home Hex: Ruined Home Keep + Clustered Family Plots

**Idea.** Take **one central hex** (about 153 blocks across) and split it into a shared **Central Hearth / Ruined Home Keep** in the middle, surrounded by **clustered, protected family player plots**. This replaces the scattered ring-4 plots, so kids step outside, immediately see their sibling's newest builds, and meet at the Hearth in seconds. The world becomes a cozy neighbourhood instead of long walks between plots on the outer ring.

- **Shared centre: the Central Hearth and the Ruined Home Keep.** The everyday family loop lives here: the Central Hearth, crafting and gilding, Pip's welcome, the Sparring ring, and later the Bounty & "What Next, Keeper?" Board. The shared centre is server-kept, like the Heart today; the family changes it by progressing, not by building on it.
- **Clustered family plots around it.** Each plot belongs to one keeper and stays **protected**: only the owner builds, breaks or chips there, and others may walk through and look (today's rule). Each plot must stay **roomy enough for a house, a garden and a trophy yard**, so builds never feel cramped.
- **Close paths.** Short paths or lantern-lit roads run from the Central Hearth to every family plot, and from there out to the first leveling zone.
- **Home rhythm.** Hearth = home, building and meeting up. The zones = quests, creatures and dungeons. The Dragon's Mountain Keep = the endgame.

**Open points for the plan check (do not decide these in code):**
- **How many plots fit in one hex.** One hex is 1.25 acres in total. A family of four fits comfortably with a shared centre; the current server allows up to 18 places on ring 4. The plan must say how many family plots the split hex holds, and where any further places go (for example, neighbouring hexes kept next to the Home Hex), without shrinking a plot below "house, garden and trophy yard".
- **Where the Home Hex sits** relative to today's 37-hexagon Heart and the Keep on its Crag, and what happens to the rest of the Heart.
- **Existing worlds.** Saved worlds already have ring-4 plots with players' builds. See Stop Conditions.

### Home Keep Rebuild Stages (Stages 0–4 at the Central Hearth)

The Home Keep visibly rebuilds as the family clears each leveling zone and brings back its rewards. Each stage is a visible change plus one new shared place to use.

| Stage | Name | Unlocked by | What changes | What opens |
|---|---|---|---|---|
| **0** | **The Ruined Keep** (start) | New world | Crumbled stone walls, open sky, and a dim, flickering Central Hearth, surrounded by the clustered family plots. | Pip greets players here. Basic crafting and the **Sparring ring** are open. |
| **1** | **First Warmth** | Clear **Mossy Meadowlands** / **Flooded Root Cellar** | Broken courtyard walls mend. Warm lanterns light the paths to every family plot. | The **Bounty & "What Next, Keeper?" Board** opens beside the Hearth. |
| **2** | **The Workshop Plaza** | Clear **Sunlit Glassgardens** / **Overgrown Glasshouse** | The outer keep courtyard is restored with stone paving and awnings. | The **Workshop Plaza** opens: home for **My Blocks** show-and-tell and the future full-freedom **Creature Workshop**. |
| **3** | **The Trophy & Keepsake Hall** | Clear **Whispering Hollows** / **Hollow Under the Old Tree** | The Keep's main roof and stone arches go up. | The shared **Trophy & Keepsake Hall** opens inside, where the family displays Echoes, keepsakes, adventure trophies (bell, star map) and challenge decorations. |
| **4** | **The Restored Home Keep & Feast Hall** | Bring home the **Spring Ember** from **The Elemental's Garden** | The Central Hearth blazes bright, and banners fly from the Keep towers. | The **Feast Hall** opens, with chairs keepers can actually sit in, for the Spring celebration, plus the **lookout path pointing toward the Dragon's Mountain Keep**. |

Rules for the stages:
- Stages only move forward. A stage never removes something an earlier stage opened.
- The stage belongs to the world (the family), not to one keeper, so siblings see the same Home Keep.
- Stage changes are a celebration moment (a short Pip line or banner), never a chore or a penalty.
- Until a stage's art exists, the stage can be tracked in data without changing the world; missing art is reported, not invented.

---

## 2. 1–3 Hex Leveling Zones (Spring, Lv 1–10)

**Idea.** Group the land into **leveling zones of 1–3 hexes**. Each zone has its own theme, features, creatures, quests and secrets, and is clearly marked on the world map, so a 6–9 year old can read "where do I go next?" at a glance and pick their own adventure.

- **Data-driven.** Zones are world data: a stable id, the list of hexes, name, level band, a colour/tint and an icon cue, and links to its quests, dungeon entrance and secrets. The `[M]` map (#546) reads this data and never hardcodes zones.
- **Map readability.** Each zone gets a bold name, a level-band pill (for example `Lv 1–3`, `Lv 4–6`), and a distinct colour/icon cue on `[M]`.
- **Soft, kid-safe borders.** Zone edges are gentle transitions. If a kid wanders into a higher-level zone, Pip gives a playful heads-up. There is never a harsh penalty, and parents or older siblings can happily go into lower zones to help.
- **Pacing.** Each zone holds 1–2 signature creatures, a tight 2–3 quest mini-arc (shown with `!` / `?` on `[M]`), a couple of secrets or chests, and a local dungeon entrance. Clearing a zone's quests and dungeon naturally carries the keeper into the next zone's level band, which closes awkward gaps such as the old level-8 wait.
- **Future seasons.** Spring gets 4 compact zones. Later seasons (Summer, Autumn, Winter) open as new labelled zone clusters further outward on the map, using the same data format.

### Spring zones

| Zone | Hexes | Level band | Theme & mood | Signature creatures | Quest mini-arc (`!` / `?`) | Secrets & dungeon hook |
|---|---|---|---|---|---|---|
| **1. Mossy Meadowlands** | 2 hexes | **Lv 1–3** | Sunny, welcoming clover fields, mossy stone ruins and shallow streams, right beside the Home Hex. | **Locked roster (25 December 2026):** **Sproutling** (upgraded swarm), **Acorn Slinger** (new ranged), **Brambleback** (upgraded elite bruiser), **Mossy Ruin Golem** (new open-world mini-boss); **Meadow Snake** hit-and-run critter; **Duck Family** friendly ambient critters. **Added the same day:** **Glasswing Moth** and **Vine Lash**, moved here from Zone 2 with the **stained-glass conservatory landmark**. See *Zone 1: Mossy Meadowlands* below. | 2–3 starter quests from Pip: *"Wake the Hearth"*, *"Sprouts in the Cellar"* and *"First Spar"*. | 2–3 tucked-away chests and a mossy well; entrance to **Flooded Root Cellar** (mini-boss: Drowned Gardener). |
| **2. Goblin & Troll zone** (working name; formerly *Sunlit Glassgardens*) | 3 hexes | **Lv 4–6** | A goblin-and-troll frontier in three hexes: **Goblin Quarry / Crystal Ravine**, **Goblin Timbercamp** (crooked pines) and **Scrap-Crag Foothills**. Direction from Tyson, 25 December 2026; the stained-glass conservatory, Glasswing Moth and Vine Lash moved to Zone 1. | **Goblins & Trolls** (locked roster: scrappy packs of 6–8 mischievous Goblins led by a chunky Troll elite); full roster still to be designed | 2–3 quests: *"The Tangled Dome"*, *"Moth Lanterns"*, plus a family Odd Job to smooth the XP curve. | Hidden greenhouse alcove and petal mosaic secret; entrance to **Overgrown Glasshouse** (mini-boss: Bloomwarden). |
| **3. Whispering Hollows** | 2–3 hexes | **Lv 7–9** | Cozy, dim ancient-tree groves lit by warm glowing mushrooms and fireflies (never pitch-black or scary for ages 6+). | **Glowcap Sprite**, **Burrow Grub**; **Skeletons & Ghosts** (locked roster: rattling Skeleton packs by day, glowing pale-blue Ghosts around the ruins at night); **Purple Snapcap** (Chompcap) mushroom creature | 2–3 quests: *"Follow the Glowcaps"*, *"Roots Below"*, and an Odd Job that bridges cleanly into Lv 8–9. | Hollow-log hideout and glowing mushroom ring; entrance to **Hollow Under the Old Tree** (mini-boss: Old Rootmother). |
| **4. The Elemental's Terrace** | 1–2 hexes | **Lv 9–10** | A dramatic, blossoming terraced sanctuary woven from giant roots, thorns and pink-gold flowers: the Spring climax. | **Thornling Swarm**, **Bloom Spitter** | Final Spring quest arc: *"The Lost Spring Ember"* (`!` at the Home Keep, `?` back at the Hearth after the boss). | Ancient keeper shrine and echo stone; entrance to **The Elemental's Garden** (mid-boss: Garden Heart; end boss: **Nature Elemental** → guaranteed **Spring Ember**). |

**Purple Snapcap (Chompcap), Whispering Hollows.** Tyson asked (24 December 2026) to add a creature like the [Purple Carnivorous Mushroom Creature](https://www.meshy.ai/posts/purple-carnivorous-mushroom-creature-01a20d1e-4dbd-75d1-b868-0983b61f1560) to one of the leveling zones. In **Whispering Hollows (Zone 3, Lv 7–9)**, the **Purple Snapcap**, or **Chompcap**, is a goofy, kid-friendly mushroom creature that hides among the glowing mushrooms, pretending to be an ordinary toadstool, then gives a clearly telegraphed chomp that players can see coming and dodge. It is playful for ages 6+ and never gory: the reference's sharp teeth and thorny base are softened into chunky, rounded, cartoon shapes. Shape reference details are in §2.2.

**Possum Wizard, Whispering Hollows NPC quest giver.** Tyson asked (24 December 2026) to make a character like the [Chibi Necromancer Possum](https://www.meshy.ai/posts/chibi-necromancer-possum-019ffe30-dc7f-72c7-9871-a18e63ddc70e) an NPC quest giver in one of the zones. In **Whispering Hollows (Zone 3, Lv 7–9)**, the **Possum Wizard** is a tiny, cozy-spooky NPC quest giver who hands out the Skeleton & Ghost quests. It is playful and kid-friendly for ages 6+, never grim or scary. Shape reference details are in §2.2.


### Zone 1: Mossy Meadowlands (Lv 1–3)

Locked by Tyson on 25 December 2026, after reviewing the six approved Zone 1 creatures, and extended the same day with **Glasswing Moth**, **Vine Lash** and the **stained-glass conservatory landmark** (moved from Zone 2), for eight creatures including the ambient critters. Zone 1 stays the sunny, welcoming clover meadow right beside the Home Hex; the Home Hex is what changes so the two read differently (see the contrast below).

**Locked Zone 1 roster**

| Role | Creature | Id | Model | Clips | Attacks |
|---|---|---|---|---|---|
| **Swarm** (upgraded) | **Sproutling** | `sproutling` | `models/creatures/sproutling/` | `data/animation/sproutling/attack.json`, `special.json` (the existing `hop.json` stays) | **Headbutt Hop-Lunge** (`attack`: circle, radius 1.5, hit at 800 ms) and **Pollen Pop** (`special`: circle, radius 2, `flare` cues, golden-green `pollen_pop` ring at 1000 ms). Bouncy leafy packs. |
| **Ranged** (new) | **Acorn Slinger** | `acorn_slinger` | `models/creatures/acorn_slinger/` | `data/animation/acorn_slinger/attack.json`, `special.json` | **Acorn Lob** (`attack`: strip 6 × 1.5, `flare` on `arm_r` at 480 ms, chestnut `acorn_shot` from `sling_tip` at 700 ms) and **Triple-Acorn Scatter** (`special`: circle, radius 2.5, `flare` on `arm_r` at 620 ms, `acorn_scatter` from `sling_tip` at 1000 ms). Cheeky squirrel-sprite with a leafy hood and a wooden Y-slingshot. |
| **Elite Bruiser** (upgraded) | **Brambleback** | `brambleback` | `models/creatures/brambleback/` | `data/animation/brambleback/attack.json`, `special.json` | **Horn Charge** (`attack`: strip 7 × 2, hit at 1200 ms) and **Bramble Roll / Thorn-Shake** (`special`: circle, radius 2.5, `flare` cues on `body`, `bramble_burst` ring at 1100 ms). Chunky mossy-bark shell, leafy bramble spines and blunt charge horns. |
| **Open-world mini-boss** (new) | **Mossy Ruin Golem** | `mossy_ruin_golem` | `models/creatures/mossy_ruin_golem/` | `data/animation/mossy_ruin_golem/attack.json`, `special.json` | **Heavy Stone-Fist Sweep** (`attack`: strip 4 × 2.5, horizontal right-to-left sweep, hit at 850 ms) and **Ruin Ground-Stomp** (`special`: circle, radius 3.5, `flare` on both arms at 950 ms, `ruin_stomp` from both forearms at 1300 ms). About 2.5 blocks tall, stacked mossy stone, clover moss, ivy, and pale-gold glowing rune eyes and chest sigil. Sits in the mossy stone circle. |
| **Hit-and-run critter** | **Meadow Snake** | `meadow_snake` | `models/creatures/meadow_snake/` | `data/animation/meadow_snake/attack.json` | Coils back, springs forward for a quick telegraphed strike (strip 3 × 1.2, hit at 700 ms), then recoils into its S-curve and slithers away. `jaw.pitch` on the strike is tightened (12 at 620 ms, 15 at 700 ms) so the forked tongue stays flush with the snout from side angles. |
| **Friendly ambient** | **Duck Family** | `duck_family` | `models/creatures/duck_family/` | `data/animation/duck_family/walk.json`, `idle.json` | No combat. Mama mallard with three tiny ducklings that waddle and swim in a line. |
| **Stained-glass conservatory** (moved from Zone 2) | **Glasswing Moth** | `glasswing_moth` | `models/creatures/glasswing_moth/` | `data/animation/glasswing_moth/attack.json`, `special.json` | **Prism Swoop** (`attack`: strip 5 × 1.5, pastel `prism_dart` from `head` at 720 ms) and **Dazzling Dust** (`special`: circle, radius 2.5, `flare` cues on `wing_l` and `wing_r` at 520 and 760 ms, pastel `prism_dust` ring from `body` at 1000 ms). Upright Butterfree-style floating moth with big vertical stained-glass wings (about 1.9 blocks wide) in aqua, lavender, pale gold and sky blue inside dark lead frames. It hovers with its lowest wing tips about 0.35 blocks above the ground (`size.stand` 0.85), and neither clip dips a wing into the ground. |
| **Stained-glass conservatory** (moved from Zone 2) | **Vine Lash** | `vine_lash` | `models/creatures/vine_lash/` | `data/animation/vine_lash/attack.json`, `special.json` | **Vine Whip** (`attack`: strip 4.5 × 1.5, `flare` on `vine_r` at 460 ms, `vine_snap` from `vine_r` at 760 ms) and **Blossom Spin-Lash** (`special`: circle, radius 2.5, `flare` cues on both tendrils at 760 and 950 ms, `petal_whirl` from `body` at 1220 ms). Rooted garden vine in a mossy terracotta planter, coiled leafy stalk, lavender/pink blossom-bud head, glowing pale-gold eyes and two curling tendrils. |

Design sheets: `design/renders/sproutling_v2_sheet.png`, `design/renders/acorn_slinger_sheet.png`, `design/renders/brambleback_v2_sheet.png`, `design/renders/mossy_ruin_golem_sheet.png`, `design/renders/meadow_snake_sheet.png`, `design/renders/duck_family_sheet.png`, `design/renders/glasswing_moth_sheet.png`, `design/renders/vine_lash_sheet.png`.

**Cinderhound.** The earlier table listed Cinderhound in Mossy Meadowlands. It is **not** one of the locked Zone 1 creatures. Its model stays in the repo; whether it remains a rare stray here or moves to a hotter zone is still a Design decision, so do not add it to Zone 1 packs and do not delete it.

**Home Hex vs. Zone 1 visual contrast.** Keep Zone 1 as the wild meadow and make the **Home Hex** look different, so the moment a kid steps off the home paths they feel the shift from safe home to adventure.

- **Home Hex (safe neighborhood):** warm, tended and cozy. Lighter manicured grass, warm flagstone plazas around the Central Hearth, lantern-lit paths connecting the family plots, and neat timber fences and hedges.
- **Zone 1, Mossy Meadowlands (wild adventure):** deeper emerald clover, taller wildflower patches, winding shallow streams, and crumbling mossy stone ruins.

**Stained-glass conservatory landmark (Zone 1).** Tyson liked the stained-glass touch with the moth and vine lashes (25 December 2026) and asked to build it into Zone 1, so all the sunlit botanical magic stays together. Zone 1 gets a **stained-glass conservatory landmark**: shimmering stained-glass conservatory domes with golden pollen sunbeams, overgrown flowerbeds and reflecting pools, home to the **Glasswing Moth** and **Vine Lash**. It sits inside the wild meadow look above and does not change the Home Hex contrast.

**Zone 2 (Lv 4–6) is now the 3-hex Goblin & Troll zone.** With the stained-glass conservatory moved to Zone 1, Zone 2 becomes a distinct goblin adventure across three hexes: **Goblin Quarry / Crystal Ravine** (slate-and-ochre canyon walls with glowing crystal veins, rickety wooden bridges, mine carts, patchwork goblin watchtowers and a chunky Troll bridge guard), **Goblin Timbercamp** (crooked pine woods with ramshackle goblin tree-forts, rope walkways, shiny loot piles and a mossy Troll cave) and **Scrap-Crag Foothills** (terraced rocky cliffs with crooked wooden scaffolding, hanging rope lanterns, bubbling camp cauldrons and a Troll Chief's stone arena). Its name and creature roster are still to be designed.

### Side zone: The Bubbling Bog (Lv 5–7)

Direction from Tyson, 24 December 2026: the **Three-Headed Barf Hound**, invented by a friend's son ("three headed dog monster, no no a barf monster!"), becomes the mini-boss of its own zone, **The Bubbling Bog**.

| Zone | Hexes | Level band | Theme & mood | Enemies (1:5–1:10 ARPG packs) | Zone mini-boss |
|---|---|---|---|---|---|
| **The Bubbling Bog** | 2 hexes | **Lv 5–7** (mid-tier) | Bright, goofy cartoon swamp: glowing green lily pads, bubbling mud geysers and bouncy stepping logs. Colorful and hilarious for ages 6+, never gloomy or gross. | Bouncy **Barf Blobs** (Slime Blobs) that burp glowing green puddles players hop over; **Bog Goblin Mage** (Swamp Shaman) caster enemies; **Mossback Swamp Bear** elite bruiser; **Meadow Snake** critter. | **Three-Headed Barf Hound**: a goofy three-headed dog monster, each head with its own silly expression, that lobs bouncy glowing slime puddles. |

- **Placement.** The Bubbling Bog is a **side zone alongside the four Spring leveling zones**, not a step in the main 1 → 4 progression. It sits at mid-tier **Lv 5–7**, between Sunlit Glassgardens (Lv 4–6) and Whispering Hollows (Lv 7–9), and is marked on `[M]` like any other zone with its name, a `Lv 5–7` pill and its own colour/icon cue.
- **No change to the main loop.** It does not replace, reorder or retune Zones 1–4, their dungeons or the Home Keep rebuild stages. Its hexes, quest hook and any dungeon entrance are still to be decided; its hex list follows the same layout decision as the other zones.
- **Spawning.** Barf Blob packs follow §2.1: 5–10 per encounter pocket, the rolling respawn once players move out of range, and the dawn refresh.
- **Bog Goblin Mage (Swamp Shaman).** Tyson suggested adding a goblin mage to the Bog (24 December 2026). The **Bog Goblin Mage**, or **Swamp Shaman**, is a caster enemy alongside the Barf Blobs and the Three-Headed Barf Hound: a small green goblin in a tall, patched orange pointed hood and cloak, with a wrapped scarf over its face, glowing yellow eyes, and a twisted wooden staff topped with a glowing amber crystal and a little hanging bell. Its spells should be clearly telegraphed and kid-friendly for ages 6+. Shape reference: [Goblin Mage LowPoly](https://www.meshy.ai/posts/01a1d7df-2969-76f2-9c59-7959b2f9ab15) (§2.2). How many appear per pack is a tuning value.
- **Mossback Swamp Bear (Elite Bruiser).** Tyson approved adding the mossy swamp bear from the Bubbling Bog concept mockup (24 December 2026). The **Mossback Swamp Bear** is the Bog's **elite bruiser**, a tougher enemy that sits between the regular minions (Barf Blobs and Bog Goblin Mage) and the **Three-Headed Barf Hound** mini-boss. It is a massive hunched bear about 2.25 blocks tall, with an arched mossy shoulder hump, hanging bog-vines, heavy mud-caked clawed limbs, and glowing toxic-lime eyes and dripping jaw, in the same mossy swamp-slate, peat-brown and toxic-lime palette as the rest of the Bog. Its attacks are a telegraphed **Heavy Claw Swipe** (`attack`: rears slightly back, raises the right paw wide and roars, then sweeps the claw forward and across at about 750 ms) and a **Bog Ground-Slam** (`special`: rears up tall on its hind legs with both paws lifted high and `flare` cues on both arms, then slams both paws into the bog for a toxic-lime and mud shockwave). Model: `models/creatures/swamp_bear/`; clips: `data/animation/swamp_bear/`; sheet: `design/renders/swamp_bear_sheet.png`. How many appear per encounter is a tuning value.

### Critter: Meadow Snake (Mossy Meadowlands & The Bubbling Bog)

Idea from Tyson's daughter, 24 December 2026: little snake critters that strike when you get close, then slither away to a safe distance.

- **Meadow Snake.** A bright emerald-and-gold little snake critter found in **Mossy Meadowlands** and **The Bubbling Bog**.
- **Behaviour.** When a player gets close, it coils up, gives a quick, clearly telegraphed strike, and then slithers away to a safe distance.
- **Feel.** A cheeky hit-and-run ambient/starter critter: cute, and easy to spot in the grass for ages 6+.

### Critter: Duck Family (Mossy Meadowlands & near the Home Keep)

Idea from Tyson's daughter, 24 December 2026: make sure the world has duck family critters.

- **Duck Family.** A peaceful mama duck with a little line of tiny ducklings, found in **Mossy Meadowlands** and near the **Home Keep**.
- **Behaviour.** They waddle along the banks and swim in the shallow streams, the ducklings following mama in a line.
- **Feel.** Purely friendly, non-combat ambient critters.

Content notes:
- The zone quest names above are **proposed content** from HearthKeeper. They do not replace or rename the existing Spring quests (for example *A Very Small Fire*, *The Warm Thing Under the Mountain*, quests 21–25 with the dragon). How the proposed mini-arcs map onto existing quests is a Content decision; engineering must not rewrite existing quests to match these names.
- Existing dungeon level bands differ slightly from the zone bands (Overgrown Glasshouse Lv 3–6, Hollow Under the Old Tree Lv 6–9). Do not retune dungeons for this spec.
- Some signature creatures (Glasswing Moth, Vine Lash, Glowcap Sprite, Burrow Grub, Thornling Swarm, Garden Heart) are not in `data/dungeons/spring.json` today. New creature art or behaviour is Content/Design work, not something to invent in code.

---

## 2.1 Combat Zone Spawning, Respawn & Day/Night Rotation

Direction from Tyson, 24 December 2026: every combat zone needs enough enemies to stay lively, a respawn mechanism, and possibly different enemy sets for day and night. Combat should feel like Diablo 4, Path of Exile and Minecraft Dungeons rather than one-on-one duels.

- **ARPG pack density (1:5 to 1:10).** Combat is tuned around pack encounters: **5–10 fast-clearing pack creatures per encounter pocket**, optionally led by **1 chunkier elite**. Pockets are spaced with breathing room so a family of 1–4 always finds action without being swarmed. This makes wide sword cleaves, spin finishers, Shield Slam and AoE skills feel heroic and satisfying.
- **Respawn mechanism.** Each cleared pocket has a **3–5 minute rolling respawn timer** that only starts once players have moved out of range, so enemies never pop in on top of a player. A clean **dawn refresh** also resets every combat zone each in-game morning.
- **Day vs. night enemy sets.** Each leveling zone rotates between bright daytime packs (for example Sproutlings, Bramblebacks and Vine Lashes) and glowing nocturnal packs at dusk (for example Glasswing Moths around lanterns, Glowcap Sprites and Cinderhounds). Night stays exciting and readable, never pitch-black or punishing for ages 6+.
- **Locked zone rosters (Tyson, 24 December 2026).**
  - **Zone 2, Sunlit Glassgardens (Lv 4–6): Goblins & Trolls.** Scrappy packs of 6–8 mischievous Goblins led by a chunky Troll elite, alongside the zone's daytime and nighttime packs.
  - **Zone 3, Whispering Hollows (Lv 7–9): Skeletons & Ghosts.** Rattling Skeleton packs by day and glowing pale-blue Ghosts around the ruins at night. Cozy-spooky and kid-friendly for ages 6+, never gory.
- **Scope notes.** Exact pack sizes, timers and day/night rosters per zone are tuning values to confirm in playtests. This does not retune existing Spring dungeons, quests or the dragon scenes (see Stop conditions).

---

## 2.2 Zone Creature Visual References

Meshy.ai community references Tyson approved on 24 December 2026 for the zone creatures. These are **shape references only**: each one is recreated as an **original Emberkeep voxel model** in our own voxel modeler, never copied or imported directly.

**Goblins (Zone 2, Sunlit Glassgardens, Lv 4–6)**
- [Stylized Green Goblin Character](https://www.meshy.ai/posts/stylized-green-goblin-character-01a1fa3a-f1a3-7669-8f4b-6906bf9b5e9d): oversized pointed ears, big amber eyes and a ragged hood, with a mischievous vibe.
- [Chibi-Style Goblin](https://www.meshy.ai/posts/019a6e66-bb0d-7bff-9834-5e9e3e113d64): chunky, toy-like silhouette that stays readable in 1:5–1:10 fights.
- [Armored Goblin Boblin](https://www.meshy.ai/posts/armored-goblin-boblin-01a259c2-49ea-72c5-946b-fbe9fd15d3cf): goggles, a dented chestplate and a small crossbow, for a scrappy tinkerer variant.

**Trolls (Zone 2 elites)**
- [Stylized Hulking Forest Troll](https://www.meshy.ai/posts/019bc659-245b-7537-9130-cdcf1800e5ed): massive shoulders, long arms and small tusks, recolored mossy green-brown for the chunky pack leader.
- [Two-Headed Fantasy Troll Brute](https://www.meshy.ai/posts/019f813a-ee43-7464-93b3-964a6067e11b): bold two-headed club-wielder silhouette, softened into a dopey, confused pair of heads.

**Skeletons & Ghosts (Zone 3, Whispering Hollows, Lv 7–9)**
- [Tinny Bone Buddy](https://www.meshy.ai/3d-models/tinny-bone-buddy-01a0087e-622c-7863-83f1-ada7317fa67f): oversized round skull and stubby limbs for cozy-spooky rattling skeleton packs.
- [Voxel Skeleton Block Bench](https://www.meshy.ai/posts/voxel-skeleton-block-bench-01a23d72-3568-7751-89c9-bb853a943932): already blocky, with big gloves and boots; recolored slate, cream and gold, with no red.
- [Cute Friendly Ghost](https://www.meshy.ai/posts/019ee07f-227b-7d84-a3ed-7fa656ecffce): soft rounded floating body and big gentle eyes, for the glowing pale-blue night ghosts.
- [Tongue-Out Playful Ghost](https://www.meshy.ai/posts/tongue-out-playful-ghost-01a24a48-141c-75be-a235-7a3025572d00): classic sheet-ghost with fluttering edges and a cheeky tongue-out face.
- [Purple Carnivorous Mushroom Creature](https://www.meshy.ai/posts/purple-carnivorous-mushroom-creature-01a20d1e-4dbd-75d1-b868-0983b61f1560): a deep magenta cap with white polka dots over a pale, textured stem, a wide tooth-filled maw and a long curling pink tongue, with smaller matching toadstools among leaves at the base. For the **Purple Snapcap** (Chompcap) in Whispering Hollows, soften the teeth, tongue and thorny base into chunky, rounded, goofy cartoon shapes, playful and never gory for ages 6+.

**The Bubbling Bog (Barf Blobs & mini-boss)**
- [Bubbling Toxic Chibi Slime](https://www.meshy.ai/posts/bubbling-toxic-chibi-slime-01a259fd-cbcd-73c5-93dd-53cf2e664544): glossy round blob with bubbles, drips and vapor puffs, for the bouncy Barf Blobs.
- [Cerber-Ash](https://www.meshy.ai/3d-models/cerber-ash-01a01c4f-40eb-715c-befd-a40edb1bc2b9): three fluffy dog heads, each with a different silly expression (grinning, tongue out, sleepy), plus green slime drool, for the **Three-Headed Barf Hound** mini-boss.
- [Goblin Mage LowPoly](https://www.meshy.ai/posts/01a1d7df-2969-76f2-9c59-7959b2f9ab15): a small green goblin in a tall, patched orange pointed hood and cloak, a wrapped scarf over its face, glowing yellow eyes, and a twisted wooden staff topped with a glowing amber crystal and a little hanging bell, for the **Bog Goblin Mage** (Swamp Shaman) caster enemy.

**NPC quest givers**
- [Adventurer Cat with Lantern](https://www.meshy.ai/posts/adventurer-cat-with-lantern-figurine-01a1f108-ab14-7174-bf16-b13a8c3d9a1b): a little gray tabby kitten scout with a brown leather vest, a backpack, a brass lantern and a flowing scarf. The scarf is recolored from red to warm gold or teal, so red stays for danger cues. Used for an **NPC quest giver**: a traveling or zone scout who hands out quests, for example at the edge of Whispering Hollows or The Bubbling Bog. The exact spot is still to be decided.
- [Chibi Necromancer Possum](https://www.meshy.ai/posts/chibi-necromancer-possum-019ffe30-dc7f-72c7-9871-a18e63ddc70e): a tiny chibi possum with big glossy dark eyes, a pink nose, soft white-and-gray fur and a pink tail, wearing a dark purple ragged robe with a small skull pendant, holding a wooden staff topped with a little skull and a purple crystal, with a potion bottle, candles and small skulls at its feet. For the **Possum Wizard**, a tiny, cozy-spooky **NPC quest giver** in **Whispering Hollows (Zone 3, Lv 7–9)** who hands out the Skeleton & Ghost quests: keep the cute chibi proportions and soften the skull props into friendly, rounded shapes, playful and kid-friendly for ages 6+, never grim or scary.

---

## 3. Endgame: The Dragon's Mountain Keep (Lv 10+)

**Idea.** The castle stays the **endgame**. The dragon lives in the **central mountainous tower/keep**: a towering, scorched mountainous tower/keep rising above the outer hexes, with the unmistakable silhouette of a castle on a crag, glowing with ember cracks and warm updrafts. It is the big destination the family builds up toward across the leveling zones, and the lookout path opened at Home Keep Stage 4 points toward it.

- **Level band:** **Lv 10+** (endgame / post-Spring). Soloable but tuned hard, so 2–4 family members playing together feels heroic and fun.
- **Silhouette:** a castle-on-a-crag outline, readable from the Home Hex and from the top of the `[M]` map. Today's Keep on its Crag in the middle of the Heart, with the Heartfire on the Spire, is the natural candidate; whether the Dragon's Mountain Keep reuses it or is a new place is a plan-check question, and the existing Keep must not be changed before that is decided.
- **Approach and climb:** dramatic glowing cracks and warm updrafts, exciting rather than gruesome. The climb is a **multi-ledge gauntlet** with **safe resting braziers** between stretches. **No loot is lost on a wipe.** Young kids always have a clear co-op role, such as carrying embers or lighting braziers, while others fight.
- **Summit roost: the Heartfire Dragon** guarding the fire. True to EmberKeep's warm story (quest 24), the climax is a big, clearly telegraphed fire-and-ember showdown in which players **calm and earn the trust of the shy parent dragon warming its egg**. It is not a killing blow.
- **Ambient flyovers:** every now and then, the Heartfire Dragon leaves its summit roost to circle the Dragon's Mountain Keep and glide high across the sky over the world, then banks back to its peak. Flyovers are purely ambient and kid-safe: the dragon never attacks low-level players and never damages builds. Each flyover is signaled by distant wingbeats, a warm low rumble, and a huge moving shadow gliding across the ground, so players building at the Home Keep or questing in the leveling zones look up and spot it.
- **Payoff:** a spark of the **Heartfire** is restored to the Home Keep; a showpiece **Dragon's Keep Trophy & Keepsake** unlocks; and repeatable, harder challenge rematches, **"The Dragon's Playful Test"**, open for families who want to keep chasing gilded gear and mastery.
- **Colour:** the dragon stays cream, gold and warm brown (`docs/dragon.md`). Danger orange `#FF8A24` and red are only for danger telegraphs and hostile cues.

---

## 3.1 Endgame Gear & Character Visual References

Silhouette inspiration Tyson approved on 24 December 2026, found while browsing Meshy.ai community listings. These are **shape references only**: each one is recreated as an **original Emberkeep voxel model** in our own voxel modeler, never copied or imported directly.

### Dragon Scale Shield (Endgame Shield Reward)

- **Reference:** [Dragon Scale Fantasy Shield](https://www.meshy.ai/posts/dragon-scale-fantasy-shield-01a1ed16-5cb5-753b-bc5e-fb837eb62105) (Meshy.ai).
- **Silhouette to keep:** a chunky kite-shield outline, a jagged metal rim, layered scale relief across the face, and a horned dragon-head crest at the top centre. Simplify these into bold voxel steps so the shield reads cleanly in both first- and third-person.
- **Palette:** dark slate, burnished gold/bronze, and cream-gold fire, matching the Heartfire Dragon (cream, gold and warm brown). The reference's red scales and flame are **not** carried over: danger orange `#FF8A24` and red stay strictly for danger and hostile cues.
- **Back grip:** a clean recessed leather grip/strap on the player's side, so the player's fist never shows through the front face.
- **Role:** the showpiece endgame shield reward from the Dragon's Mountain Keep.

### Shadowbound Sentinel Silhouette (Dual Use: Keeper Outfit + Mountain Keep Guardian Enemy)

- **Reference:** [Shadowbound Sentinel](https://www.meshy.ai/posts/01a2341b-6df6-7669-b77a-25a457c717a3) (Meshy.ai).
- **Silhouette to keep:** a hooded cloak, a single armored shoulder pauldron, a cross-body leather belt, and a sword-and-shield stance.
- **Translation:** chunky, kid-friendly Emberkeep voxel proportions for ages 6+, adventurous rather than grimdark.
- **Use 1: Unlockable Keeper armor / outfit set.** A hooded Hearthguard/Ranger cloak in dark slate cloth with burnished gold/copper pauldron trim.
- **Use 2: Dragon's Mountain Keep guardian enemy.** An **Ashen Sentinel** guarding the climb ledges of the Dragon's Mountain Keep. As a hostile, its danger cues may use danger orange `#FF8A24` or red; its body stays slate, ash and warm metal.

### Feathered Crystal Staff (Weapon Reference)

- **Reference:** [Feathered crystal staff](https://www.meshy.ai/posts/refforge-gjob-01m68h0sxmqt7d42qjs44vz8p8-01a193b8-6972-75c3-a5a1-18d2ab5c3f0d) (Meshy.ai), approved by Tyson on 24 December 2026 as a reference for one of our weapons.
- **Silhouette to keep:** double-ended cool white/silver feathered wing crests, glowing sky-blue crystal gems, and warm bronze wraps.
- **Fit:** a natural fit for a Healer, Wind or Frost staff.
- **Voxel translation:** thicken the shaft and chunk up the feather crests so the staff reads cleanly in both first- and third-person.

---

## 4. Visual & Map Integration (#546)

The `[M]` map is the main navigation tool once #542 removes the HUD minimap, so this world structure must read clearly there. #546 already draws zones from data; this spec supplies that data.

| Map element | Source | Look |
|---|---|---|
| Zone borders | Zone data (hex lists) | Subtle tinted borders around each 1–3 hex zone |
| Zone names | Zone data | Bold sans-serif labels, scaling with zoom |
| Level-band pills | Zone data | Small pills such as `Lv 1–3`, `Lv 4–6`, `Lv 7–9`, `Lv 9–10`, `Lv 10+` |
| Zone colour/icon cue | Zone data | Distinct per zone, never danger orange or red |
| Quest pickups | Quest state (#546) | Gold `!` where a quest can be picked up |
| Quest turn-ins | Quest state (#546) | Gold `?` when ready to turn in; muted grey `?` when started but not ready |
| Home Keep | Home Hex data + rebuild stage | Home Keep icon that reflects its stage (0–4), with the Central Hearth |
| Family plots | Plot ownership | Labelled as whose land is whose, clustered round the Home Keep |
| Dragon's Mountain Keep | Landmark data | Endgame landmark icon with `Lv 10+`, at the top of the world overview |

- Zoom behaviour stays as #546: the world overview shows zones and level bands; zooming in shows hexes, landmarks, `!` / `?` pins and plots.
- With no zone data, the map still shows the Keep and player plots clearly (#546).
- Map styling stays on the #540/#542 tokens: translucent dark slate, 1px muted-gold hairlines, 12px corners, sans-serif labels, gold Cinzel only for `MAP`.
- **Danger orange `#FF8A24` and red are reserved strictly for danger and hostile cues**, never for zones, the Home Keep, the dragon or decoration.

---

## 5. Phased implementation

1. **Phase 1: Zone data.** A data-driven 1–3 hex zone model, the four Spring zones, and the map data feed for #546. No change to world generation, hex ownership, plots, quests or the Keep.
2. **Phase 2: Home Hex.** The split Central Home Hex with the ruined Home Keep, clustered protected family plots, and hooks for Home Keep rebuild Stages 0–4. Only for new worlds unless a safe migration is approved.
3. **Phase 3: Dragon's Mountain Keep.** The endgame spire, the multi-ledge climb with resting braziers, and the summit encounter and payoff.

## 6. Stop conditions

- **Save migration safety:** never move, resize, overwrite or delete an existing world's plots, builds, hearths or caverns. Existing worlds keep their ring-4 plots unless Tyson approves a migration plan posted on the issue.
- **Protocol compatibility:** no protocol change without reporting it first; older clients and servers must not break silently.
- **Existing Spring quests and dungeons:** no breaking, renaming, reordering or retuning of existing Spring quests, quest 21–25 dragon scenes, dungeons or the Spring Ember reward.
- **Undecided layout:** stop and ask on the issue if the Home Hex position, plots per hex, or the Dragon's Mountain Keep's relation to the existing Keep must be chosen to continue.
