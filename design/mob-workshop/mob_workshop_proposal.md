# Creature Workshop: design proposal (draft for Tyson)

Design exploration only. Nothing is filed, committed or built. Content and player-experience input from HearthKeeper is credited where it is used.

## 1. What the game has today (checked in /workspace/ek-vfx-design, branch design/ui-pass-1; creature files are the same on origin/main)

**How creatures are made**
- A creature is a folder: `models/creatures/<name>/creature.json` plus one MagicaVoxel `.vox` file per part. Built-in creatures: `models/creatures/cinderhound/` (9 parts) and `models/creatures/sproutling/` (3 parts, a stand-in). Format: `docs/models.md`, section "Creatures".
- The rig is rigid voxel parts on bones. Each bone has a `parent`, a position `at` in its parent (voxels), the `part` it carries, the `joint` it turns about, and `turns` (which of pitch, yaw, roll it may use, with limits). Left-side bones are made with `mirror_of`, which mirrors the right part.
- Some bones are found by name for automatic motion: `body` (the trunk the walk rocks; a gait needs it), `head` (looks about), `jaw` (pants), and `tail` with the bones hanging from it (sways). The optional `gait` lists legs (upper and lower bone, timing, knee or hock fold, rest pose). A gait with no legs bobs along, as the Sproutling's does.
- Limits the reader enforces: at most 64 bones; a part at most 128 voxels a side; `voxels_per_block` 8 to 64 (Cinderhound 32, about 1.5 cm a voxel; Sproutling 16); at most 32 creatures in a folder.
- Looks: `looks` can swap a bone's part, hide parts or show hidden ones (for boss phases). Read and checked, but nothing in the game changes a creature's look yet.
- Colours live in each part's `.vox` palette. There is no separate skin or texture system. `vary_shades` varies each voxel's shade a little so a colour looks painted. Measured: the Cinderhound is about 28,700 voxels in 5 colours (dark greys, cream, and ember orange `#FF8A24`); the Sproutling is about 2,400 voxels.
- No stretch or scale per bone or part exists in the format. The only scale is `root.squash` (0.25 to 2, whole creature, up and down), used by the Sproutling's hop (`internal/rig/rig.go` has `Scaled`).
- Clips: `data/animation/<creature>/<clip>.json`, joints named `<bone>.<axis>` (`docs/animation.md`, "A creature's clips"). Shipped: `cinderhound/lunge.json`, `sproutling/hop.json`. Stand, walk, run and turn come from code and the gait. A creature's attack timing, hit shape and travel come from its clip; which clip is the attack, and its range, harm and cooldown, are in code (`internal/creature/attack.go`).

**Loading: data-driven format, but built in**
- The loader (`internal/creature/builtin.go` `Load`, `file.go` `ReadKind`) reads any folder of creature folders, and the format is fully data-driven.
- But `docs/models.md` says: "The game reads only the built-in creatures for now." Characters can be loaded from a `models` folder; creatures cannot. `docs/playground.md` (Limits): the playground "does not load creatures from `-models` or reload their skeletons and parts while it is running; rebuild it to see a change."
- So a saved custom mob is close to a creature folder in format, but nothing loads one at run time, nothing places creatures on the land, and nothing moves a creature around the open world yet.

**Playground tool**
- It shows the skeleton (B), poses a creature joint by joint within the limits in its `creature.json` (P), and keys, moves and eases keys in creature clips. It edits poses and clips only. It cannot add, move or remove bones, attach parts, stretch parts or paint. The rig is fixed by the creature's files.

**Hex land (`docs/design.md`, "The land: one hexagon for each player")**
- "When a player joins the server for the first time, the next hexagon of land that has no owner becomes theirs. It is that player's own, for good."
- "Each family or group of friends hosts its own server." "A hexagon is 5 acres, for now" (306 blocks across, about a 27-second run).
- "The owner builds and landscapes as they like... Nobody else can change it. Another player can walk through and look."
- "A road runs to the middle of every hexagon... The owner cannot block it." The first hexagon is the heart, "shared ground with the keep and the ways down to dungeons."
- Building: "A player's land is for creative expression and freedom." Decorations are unlocked by challenges and "for show. It gives no power in a fight."
- Open in design.md: a second hexagon, friends building on your land, monsters damaging land, what lives in the fogged land, land of a player who stops playing. Also: "Tyson's lean, 15 December 2026: no fighting is needed outside dungeons for now."
- The world is saved by the server every minute (`docs/server.md`).
- No existing design notes on player-created creatures, pets or a workshop were found in `docs/` or `design/`.

**Colour rule**
- `docs/ui.md` (Defeat): "Nothing gory, and no orange or red: those are the creatures' attacks' alone." Warning shapes on the ground are ember orange `#FF8A24`, turning hot red-orange `#FF5A1F` (`design/telegraphs/telegraphs_v1.md`). But the Cinderhound's own body uses `#FF8A24` ember markings, and UI tokens use `ember #FF8A24` for the logo and `danger #EB7365`.

## 2. What made Spore's Creature Creator work for kids (short)
- Build on a bendable spine: parts snap onto the body, and the body and parts can be reshaped with simple handles.
- Parts in picture categories (feet, mouths, weapons and so on), unlocked over time; about 400 parts with variations in the full game.
- Separate Build, Paint and Test Drive modes. Paint applies colours and patterns for you in layers (base, coat, detail).
- Symmetry by default, so it is hard to make something lopsided by accident.
- A test area to watch the creature move, and sharing through the Sporepedia.

## 3. Proposal

**Timing (HearthKeeper):** later on the roadmap, a Phase 5 "living world" feature on the player's own land. It should not compete with Sparring or the spring combat work. Designing it now is fine.

### 3.1 A kid's loop
1. Open the Workshop (from the land, or a workbench by the hearth).
2. Pick a **base body**: Four legs, Hopper, or Two legs (later: Flyer, Crawler).
3. Drag **pieces** from picture tiles onto glowing **sockets**: heads, legs, arms, tails, wings, horns, ears, eyes, sprouts.
4. Pick a piece and **shape** it with big sliders or handles: length, thickness, width, in steps.
5. **Add a joint** to make a tail, neck or leg one segment longer.
6. **Paint**: a colour per part or for the whole creature, plus a few skins (spots, stripes, leaves).
7. Press the motion buttons (Stand, Walk, Run, Wave, Nap) to watch it move, like Spore's Test Drive.
8. **Name it** (default "Little Ember"), **Save**, then **Let it live on my land**.

Icon-first throughout, with piece pictures, colour swatches and sound feedback (HearthKeeper). A 9-year-old should make something cute in a few minutes; a 6-year-old can work from the pictures.

### 3.2 How pieces plug into the rig
- A **base body** is a normal `creature.json` rig with named bones and gait, plus a list of **sockets**: named points on bones, each with allowed piece kinds and a default facing.
- A **piece** is a small rig of its own: one or more rigid `.vox` parts with bones, a **role** tag (head, jaw, leg upper, leg lower, foot, tail segment, wing, ear, horn, eye, decoration), an attach point, and optional sockets of its own (a head can take ears, horns and eyes; a tail segment takes the next tail segment).
- Attaching a piece adds its bones under the socket's bone. The result is an ordinary creature rig, so the existing reader, limits and checks apply (64 bones, 128 voxels a side).
- **Roles, not names,** drive motion. Today the gait finds `body`, `head`, `jaw` and `tail` by name. Custom mobs would carry a role per bone so any head looks about and any tail sways.
- **Mirror** is on by default: legs, arms, wings, ears and side sockets are copied to the other side, using the existing `mirror_of` idea.
- **Limits for readability and animation:**
  - one head on a base body, at most 2 pairs of legs per side on four-legged bases, at most 1 pair of wings, 1 to 4 tail segments;
  - at most about 4 extra joints in total, and well under 64 bones;
  - overall size kept within a band, about Sproutling size up to a bit bigger than the Cinderhound, so it reads next to players and never blocks a road;
  - eyes always present or a face cue, so it reads as friendly.

### 3.3 Stretching and adding joints
- Parts are rigid voxels. Scaling a part by any amount makes voxel sizes uneven and soft edges. Safer: **stretch in whole-voxel steps** by repeating or removing slices in the middle of a part, keeping the ends (joints) intact. Offer 3 or 5 steps per axis (for example short, normal, long), not a free slider. The mockup shows sliders; they would snap to steps.
- Lengthening a limb moves its child joint out by the added length, so feet still meet the ground. Leg length changes also change stride, so the gait stride scales with leg length.
- **Adding a joint** means inserting a segment: for a tail, add a tail-segment bone with a copy (or a chosen piece) before the tip; for a neck, a segment between body and head; for a leg, only if the leg model supports a third segment (later).
- **Motion carries over by motion family:** each base body has a family (four-legged trot/gallop like the Cinderhound, hop like the Sproutling, two-legged walk). The family drives stand, walk, run and turn through roles. Extra tail or neck segments get follow-through: each copies the segment before it a little later, with smaller turns. Wings get a flap loop on a `wings` layer. Friendly actions (wave, nap, look, happy hop) are authored once per family by design.
- Attack clips are not needed while custom mobs are friendly.

### 3.4 Skinning and colour
- Paint recolours a part or the whole creature from a kid-safe palette taken from the game's own creature colours (greys, cream, browns, greens, plus soft blues, purples, pinks).
- **Skins** are patterns stamped on voxel faces: spots, stripes, leaves, embers. Because parts are recoloured copies, each skin is a palette or face mapping, not a texture.
- **Flag, orange and red:** warning shapes are ember orange and hot red-orange, and "orange or red" are kept for creatures' attacks (`docs/ui.md`). But the Cinderhound itself has `#FF8A24` markings. Proposal: keep pure warning orange and red out of the custom palette and skins at first, and allow muted ember and warm browns. Tyson to decide whether friendly ember orange is fine on residents, since they never attack.

### 3.5 Saving, updating, living on the land
- A saved creature is a small recipe: base body, pieces and sockets, stretch steps, added joints, colours, skin, name, version. The game builds the rig from the recipe, so saves stay small and piece fixes reach old creatures.
- Several slots per player (HearthKeeper suggests several; propose 8 saved, up to 3 living on the land at once, for readability and performance).
- Updating never deletes the old version without asking; offer "Save as new" and "Replace" (HearthKeeper).
- The owner picks which saved creatures live on the land. They spawn near the hearth, wander the owner's hex, stay off roads, never go into builds' way, and are never harmed and never damage builds (HearthKeeper).
- Behaviour, from HearthKeeper: friendly residents first (wander, nap by the hearth, look, wave, follow briefly). Next, one pet that follows its owner on their land and visits family land; not in dungeons at first. Not fightable at first. No helpers that gather, craft or give power.
- Lore, from HearthKeeper: creatures are drawn to ember warmth, so a kid's creature is an ember-touched friend living by their hearth. Starter pieces echo the spring cast (Cinderhound, Sproutling, Brambleback, Mire Newt, Root Creeper, Glasswing Moth, Glowcap Sprite). Cute or fantastical, never gruesome; chunky, readable shapes.
- Progression, from HearthKeeper: free starter kit on day one; more pieces and skins as show-only unlocks from challenges, meeting or first beating dungeon creatures, and tier embers; a themed set per tier; never luck, never power.

### 3.6 Family, sync, safety
- Each player owns their creations. Siblings can visit residents, since others may walk through and look. Show and tell at the heart or keep; copying a sibling's creature if the owner allows (HearthKeeper).
- Sync: the server stores each player's recipes and which ones live on the land, and tells clients the recipe (small) rather than voxel data. Clients build the model locally. Resident movement can be decided by the server, or by each client from a shared seed if it is only decoration.
- Names: short limit (propose 16 characters), default "Little Ember", and a name filter for anything shown to others (HearthKeeper raised this; the UI side is design's call).
- No free text beyond names, no uploaded images, no sharing outside the family's server in early versions.

### 3.7 Performance
- The Cinderhound is about 28,700 voxels, the Sproutling about 2,400. Propose a budget per custom creature (for example at most about 30,000 voxels and 40 bones), and a cap on living creatures per hex and per server. Engineering to confirm real costs.

### 3.8 Who does what
**Design can author:** base bodies and their sockets; the piece library (voxel parts, roles, attach points); palettes and skins; motion families' friendly actions; limits and budgets as numbers; workshop screens and icons; review sheets in the playground once it can load creatures from a folder.
**Engineering must build:** run-time loading of creature data (today built in only); the recipe format and building a rig from it; sockets and roles; stepped voxel stretching; joint insertion; role-based retargeting and follow-through; recolouring and skins; workshop UI, save slots and versions; saving on the server and sync; residents on the land with wandering, hearth behaviour and road avoidance; unlocks; name filter; the playground loading creature folders for review.

### 3.9 Phases
- **Version 1 (small):** one or two base bodies (Four legs, Hopper); starter kit of pieces; sockets with mirror; stepped stretch on length and thickness; add tail segments only; palette recolour and 2 or 3 skins; name, save, a few slots; residents wander and nap on the owner's land; family can visit.
- **Version 2:** more base bodies (Two legs), wings, neck joints, more unlocks per tier, pet that follows on the land, copying a sibling's creature with permission, show and tell.
- **Later:** biome reactions, friendly spar in the training grounds if Tyson wants it, pets in dungeons if ever, sharing beyond the server.

### 3.10 Conflicts and flags
- HearthKeeper's unlocks depend on challenges and dungeon creatures; fine, but loot and crafting are on hold, so keep unlocks as show-only rewards with no economy.
- "Friends building on your land" is open in design.md; letting friends place or edit creatures depends on it.
- Friendly ember orange on residents vs the reserved-colour rule (3.4).
- Stretch sliders in the mockup vs stepped stretching (3.3).

## 4. Open questions for Tyson
1. Should custom mobs ever be fightable, even as a friendly spar in the training grounds? (HearthKeeper)
2. Should pets follow their owner into dungeons later, or stay on the land? (HearthKeeper)
3. May residents use ember orange, or keep orange and red only for danger?
4. How many creatures saved per player, and how many living on a hex at once?
5. Where does the workshop open: a workbench on the land, the menu, or both?
6. Can friends (not just the owner) place or edit creatures on someone's land?
7. Is Spore-style free asymmetry wanted later, or keep mirror always on?
