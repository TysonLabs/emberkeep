# Emberkeep Loot & Gear System (Borderlands Drops × RuneScape 10-Slot Progression)

**Status:** Locked design decisions, confirmed with Tyson on **December 25, 2026**.
**Audience:** Engineering, Design and Content workers building gear, drops, crafting and the character pane.
**Tracked by:** the GitHub Epic "Epic: Loot & Gear System (Borderlands Drops × RuneScape 10-Slot Progression)" on `TysonLabs/emberkeep`.

> **Relationship to earlier gear design.** `docs/design.md` ("Gear") records an earlier seven-slot model (weapon, head, chest, arms, hands, legs, charm) with three qualities (common, uncommon, ember-forged). **This document replaces those slot and quality rules** with the 10-slot paperdoll and five rarity tiers below. Where the two disagree, this document wins. Rules from the earlier design that this document does not mention (for example, ember essence as the currency, gear never wearing out, and looks kept apart from numbers) are not changed here.

---

## 1. Design Pillars

1. **Borderlands loot drop joy.** Drops are physical, loud and instantly readable: loot fountains, tall colour-coded light beams and distinct chimes, so a 6-year-old knows in one second that something good dropped and how good it is.
2. **RuneScape gear identity & crafting.** Unmistakable material tiers tied to each zone, so you can tell someone's gear tier across the room. You are what you equip: no class lock.
3. **Tuned for co-op families (ages 6+).** Simple stats, no level gates, zero gear loss, and personal drops so family members never fight over loot.

---

## 2. Stats (Simple & Kid-Friendly)

- Gear shows three numbers only: **Attack**, **Defense** and **Health**.
- **Rare, Epic and Legendary** pieces also carry **1 fun signature perk** (for example *Bog-Walker: ignores muck slow*, or *Dragon Scale Shield: blocks Heartfire breath*).
- No spreadsheet bloat: no hidden secondary stats, no rolled ranges a child has to compare. The ground comparison card (Section 4) turns the three numbers into green up / red down arrows.

---

## 3. Ten Equipment Slots (Full RuneScape Paperdoll)

| # | Slot | Holds |
|---|---|---|
| 1 | **Helm** | Hoods, caps, helms |
| 2 | **Chest** | Tunics, coats, breastplates |
| 3 | **Legs** | Trousers, greaves |
| 4 | **Boots** | Boots, shoes |
| 5 | **Gloves** | Gloves, gauntlets |
| 6 | **Cape** | Capes, cloaks |
| 7 | **Amulet** | Necklaces, pendants |
| 8 | **Ring** | Rings |
| 9 | **Main Hand** | Sword, maul, bow, staff, etc. |
| 10 | **Off-Hand / Shield** | Shields and off-hand items |

- **No class lock — you are what you equip.** A player can swap between sword-and-shield, two-handed maul, bow or staff at any time just by changing gear.
- A two-handed weapon occupies the Main Hand and leaves the Off-Hand empty.

---

## 4. Borderlands Drop Feel

### 4.1 Physical loot fountains
- **Boss and pack-leader kills** pop loot physically into the air (a loot fountain) that lands on the ground nearby, with particles and a rarity chime.

### 4.2 Five rarity tiers
Each drop shows a tall, colour-coded light beam and plays its own distinct chime.

| Rarity | Colour | Hex | Notes |
|---|---|---|---|
| **Common** | White | `#E6EAF2` | |
| **Uncommon** | Emerald | `#3CD070` | |
| **Rare** | Sky Blue | `#4BA3FF` | May carry 1 fun perk |
| **Epic** | Royal Purple | `#A56BFF` | May carry 1 fun perk |
| **Legendary / Boss** | **Hearth-Gold** | `#F5C451` | Signature boss uniques |

- **Orange `#FF8A24` and red `#FF5A1F` stay strictly reserved for danger** (telegraphs, damage). No rarity beam, chime cue or loot UI may use them.
- Colour is never the only signal: each rarity also has its own chime, and the beam/card shows the rarity name or icon (consistent with `docs/ui.md`).

### 4.3 One-second ground comparison card
- Walking near a drop pops a clean floating card with **green up / red down arrows** for Attack, Defense and Health against the item currently in that slot, plus the perk if any. Readable in about one second, no math needed.

### 4.4 Personal instanced drops only
- Every player sees and picks up **their own drops**. Nobody rolls against or races a family member. **Zero family loot drama.** (This keeps the earlier rule "each player gets their own loot".)

---

## 5. RuneScape Progression & Crafting Loop

**Loop:** Players **gather zone materials and craft the core tier** for that zone. **Bosses and pack leaders drop signature uniques** with fun perks.

### 5.1 Six material tiers

| # | Zone | Level | Material Tier |
|---|---|---|---|
| 1 | Zone 1: **Mossy Meadowlands** | Lv 1–3 | **Meadow Copper** |
| 2 | Zone 2: **Goblin Crags** | Lv 4–6 | **Crag Iron / Crystal-Forged**, "Crag Crystal" on screen |
| 3 | Zone 3: **The Bubbling Bog** | Lv 5–7 | **Bog-Hide / Moss-Iron** |
| 4 | Zone 4: **Whispering Amberwood** | Lv 7–9 | **Amber-Gilt / Lantern-Wood** |
| 5 | Zone 5: **Dragon's Mountain Keep** | Lv 9–10 | **Ashen Obsidian** |
| 6 | Endgame Raid: **Heartfire Dragon** | Endgame | **Heartfire Dragonscale** |

Each tier must be unmistakable at a distance by silhouette, material colour and trim.

### 5.2 Signature boss uniques (examples)
- **Mossy Ruin Golem's Meadowthorn Buckler** (Mossy Meadowlands, from its open-world mini-boss): an off-hand shield with **Thorn Bounce**, "Enemies that hit you get poked back by thorns."
- **Crystal Troll's Heavy Maul** (Goblin Crags)
- **Bog-Walker Boots** (The Bubbling Bog) — ignores muck slow
- **Amber Lantern Staff** (Whispering Amberwood)
- **Dread Knight's Ashen Blade** (Dragon's Mountain Keep): a greatsword for both hands
- **Heartfire Dragon Scale Shield** (Heartfire Dragon raid; see Epic #579 victory reward hook) and **Heartfire Greatsword**

These names are design examples; final names and perks are set with Design when each unique is built.

---

## 6. Zero-Friction Family Rules

1. **No level gates.** If you beat the boss or craft the tier, you can wear it right away.
2. **Zero gear loss on knockout.** A knocked-out player keeps everything.
3. **Outgrown or extra gear** can be either:
   - **Salvaged** directly into zone crafting materials, **or**
   - **Displayed** on **Home Keep Armor Stands**, tying into the Home Keep **Workshop Plaza** (rebuild Stage 2) and **Trophy Hall** (rebuild Stage 3).

---

## 7. Design Asset Checklist

What Design still needs to make for this system:

- [ ] **Voxel gear tiers (6):** visible armour, cape, and core weapons/shields for **Meadow Copper**, **Crag Iron / Crystal-Forged**, **Bog-Hide / Moss-Iron**, **Amber-Gilt / Lantern-Wood**, **Ashen Obsidian** and **Heartfire Dragonscale**, across the 10 slots.
- [ ] **Signature boss uniques:** Mossy Ruin Golem's Meadowthorn Buckler, Crystal Troll's Heavy Maul, Bog-Walker Boots, Amber Lantern Staff, Dread Knight's Ashen Blade, Heartfire Dragon Scale Shield, Heartfire Greatsword (and one per zone/raid as rosters lock).
- [ ] **Accessory & material icons:** Amulets, Rings, zone crafting materials (copper ore, crag iron/crystal, bog-hide, amber sap/lantern-wood, ashen steel/obsidian, dragon scales) and salvage icons.
- [ ] **Drop VFX & audio:** 5 rarity light beams (White / Emerald / Sky Blue / Royal Purple / Hearth-Gold), loot-fountain pop particles, and 5 distinct rarity chimes.
- [ ] **UI:** the 1-second ground comparison card and the **10-slot paperdoll** character pane.
- [ ] **Prop:** the **Home Keep Armor Stand**.

What is in play (#604):

- A keeper has the ten slots, and old gear is converted with nothing lost ([Architecture](architecture.md), "Season 1
  gear"). Gear from before the tiers is Spring gear: it has no tier, and no look of its own on the body.
- The server crafts and salvages the tiers' pieces, and a win in a zone with a tier gives that tier's pieces. The
  Character menu shows the ten slots and the pack, makes the tiers' pieces, and takes off worn gear when the pack has room.
  Salvage accepts packed pieces except keepsakes. The
  Hearth crafts, forges and gilds Spring pieces ([UI](ui.md#the-keepers-ten-slots-making-and-salvage)).
- A worn piece of a tier shows on the keeper, in first person and to friends.
- Leaders and bosses of the zones, and the bosses of the dungeons, drop each keeper's own pieces on the ground. F picks one
  up, and what is left lying comes to the backpack ([Architecture](architecture.md#loot-on-the-ground-604)).
- Every perk a piece can be got with works ([below](#perks)).
- A keeper shows spare gear on an Armour Stand on their own land, for all to see. It is a Small Thing of the Build
  Library (Furniture, Home). F beside it opens its screen ([UI](ui.md), "Armour stands"). Only the owner changes it. One piece goes
  in each slot. A piece on a stand gives no strength, takes no room in the pack and can not be salvaged or worn until it
  is taken off. When the stand goes, all of it is back in the pack, over its size if need be. A keeper may have gear on
  20 stands (placeholder: `gear.MaxStands`).

The models and pictures there are:

- Each tier's helm, chest, cape, sword and shield, the six boss pieces and the armour stand, from `models/gear` and
  `models/props` (see [Making a character](models.md), "The loot pieces"). Look at them with `-wear`
  ([The playground](playground.md)).
- A worn off-hand shield takes the place of the shield a character came with, so nobody has two.
- The Meadowthorn Buckler has no model yet. The catalogue knows it, and it does not drop: the Meadowlands give an Epic
  piece in its place until its model is named there ([Tooling](tooling.md#gearcataloguejson)).
- The legs, boots and gloves of each tier are the built-in shapes in the tier's colours: placeholders Design agreed to
  until they draw them.
- The icons are in `cmd/internal/ui/art`, by slot, tier, material and rarity (`cmd/internal/ui/looticons.go`). A piece
  that has no icon of its tier has its slot's Ashen Obsidian one in the tier's colours: a placeholder until Design draws it.

---

### Perks

A perk works for the keeper who wears its piece, from when it is worn until it is taken off, in every fight and in
co-op. **One rule for all of them: a perk works once, however many worn pieces have it** (`gear.Kit.HasPerk`). A main-hand
piece counts only with its weapon type in hand, as its numbers do. The numbers are `perk_numbers` in
`data/gear/catalogue.json`, all placeholders until a playtest.

| Perk | What it does | Placeholder |
|---|---|---|
| Big Shove | A hit that takes a big share of a creature's full health pushes it away, never through a wall, another body or out of its place, and the same creature only after a rest. Bosses, leaders, large creatures and rooted ones stay where they are. It is the push every hit has ([Pushes and poise](architecture.md#pushes-and-poise-639)) | 35% of its health, 1.5 blocks, 2 s |
| Lantern Light | The keeper carries a light. It shows at night, in caves and in dungeons, to friends too. One keeper has one light, whatever they wear | 9 blocks |
| Second Wind | An enemy that falls in the keeper's fight gives some of their most health back | 5% |
| Warm Spark | A hit throws a cream and gold spark at the nearest other enemy in the fight that no wall hides. It does a share of the hit's harm. Harm of a spark, a thorn or a burn throws none | 20% of the harm, 5 blocks, one each 0.5 s |
| Lucky Finder | A drop has more of the zone's material. A part of one is found by chance | 25% more |
| Good Friend | Friends in the same fight who are near take less harm of each hit. Not the wearer, and two such friends help no more than one | 15% less, 8 blocks |
| Thorn Bounce | A creature that hits the keeper from near by takes a share of the hit, counted before armour. A thrown attack gives none back | 20%, 3 blocks |
| Muck Walker | Shallow water is no slower to walk in | whole |
| Breath Blocker | Nothing yet: no attack in the game is Heartfire breath. It is only on the Heartfire Dragon Scale Shield, and no place gives a piece of that tier | none |

What a spark, a thorn or a shove does counts as the keeper's own: harm of it earns what other harm earns.
`TestEveryPerkYouCanGetWorks` rolls what every place gives and fails when a perk found there has no effect. It also fails
when Breath Blocker can be got: whoever builds the Heartfire Dragon gives the perk its effect first.

## 8. Open Details (not yet decided; do not block the core loop)

Until they are decided, `data/gear/catalogue.json` holds placeholder values for the drop rates, the salvage yields, the
costs and the numbers ([Tooling](tooling.md#gearcataloguejson)); [Balance](balance.md) counts what they give.

- Exact drop rates per rarity, and whether Common/Uncommon pieces ever carry a perk (locked: perks are on Rare/Epic/Legendary).
- Salvage yields per rarity and tier.
- How much each perk does ([Perks](#perks)).
- Whether gear can be traded or gifted between family members (earlier design allowed gifting with limits on ember-forged gear).
- How the earlier ember-essence, fragment and gilding rules map onto the six material tiers.
