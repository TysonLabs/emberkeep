# VFX and destruction v1: hit effects, real ground carving, debris, light and punch

Status: **draft for engineering** (17 December 2026). Decisions by Tyson George (owner) and the design lead.
Builds on, and partly supersedes, the combat impact decision (#73, #87) and "Combat impact" in docs/ui.md.
Engine reading done on main at v0.4.0 (d3f003a). Design does not change engine or tooling code; every
capability below is specified for engineering in the issues listed in section 13.

## 0. Decisions log

| Date | Decision | By |
|---|---|---|
| 2026-12-17 | Attacks really remove the top voxel layers of the floor (real digging, not a decal). | Tyson |
| 2026-12-17 | Depth cap: 2 layers (2/8 block) per spot. A hit removes 1 layer; a heavy hit (Shield slam) up to 2. Supersedes #87's "massive takes up to 4/8". | Tyson + design |
| 2026-12-17 | One layer = one world part = **1/8 block** (the engine's world.Parts = 8), not 1/9. Tyson's "9×9" was an estimate; we use the engine's real grid. | design |
| 2026-12-17 | Server decides carving and sends compact carve events; debris is client-only, seeded. | Tyson + design |
| 2026-12-17 | Telegraphs stay flat at the block-top plane over carved ground (section 4). | design |
| 2026-12-17 | Orange/red is reserved for danger; player effects use cream, gold, cool white, pale blue. | design (standing rule) |
| 2026-12-17 | New Settings toggle "Screen shake" (default On). | Tyson |
| 2026-12-17 | Everything here must be authorable, tunable and reviewable by design without code (section 12). | Tyson |
| 2026-12-17 | Engineering questions answered: slam ellipse sizes are radii (along × across); Cinderhound furrow grows 800–1100 ms; practice carves heal when a new run starts; exposed-material tint wanted as in §3.3; regrow rises in height; swing chips fly away from the striker ±35°; scorch stays 6 s then fades 1 s; ripple outer squares may end a little after 560 ms (by about 620 ms); trail inner edge min(0.18 block, 60% of blade); defeat puffs 0.25–0.5; one slam light; creature/crystal lights ease-out quad (#203, #204, #205). | design |
| 2026-12-17 | Dodge puffs larger and more visible: grow 0.8 → 1.3 blocks, opacity 0.85, ground-tile colour; other players not seeing them is fine for now (#204). | design |
| 2026-12-17 | The next release is 0.5.0, because #212 moves the network protocol to version 5 (#204). | Tyson |
| 2026-12-17 | Scorch stays 6 s from when it is laid, then fades over 1 s. The last part ends at 7800 ms, which corrects the earlier 8800 ms figure ([#204](https://github.com/TysonLabs/emberkeep/issues/204#issuecomment-7811975300)). | design |
| 2026-12-17 | Ripple: keep the wave at 12 blocks/s and drop the 620 ms cap. `ripple.end_ms` follows from the wave travel plus a short bounce, and design tunes it in `marks.json`. 39 blocks/s was rejected. Design set `ripple.end_ms` to 640 (about 500 ms travel + about 140 ms bounce) in `design/effects/tool-data/effects/marks.json`; the bounce values stay as shipped (`bounce_ms` 60, `bounce_blocks` 0.01) until tuned with `-vfx slam` (#204). | design |
| 2026-12-17 | `design/effects/tool-data/effects/impact.json` moved from schema version 1 to 3 for the "design data (Linux)" check (#221): each kind's `pieces` and `puffs` and the `debris`, `dust` and `cracks` sections removed; the version-3 fields the migration note does not list (`kinds.stone`, `kinds.creature`, `kinds.crystal`, `ground_shape.release_*`, `lights`) copied unchanged from main's `data/effects/impact.json`. Design's own values kept. | design |

## 1. What exists today (main, v0.4.0)

| Area | Exists | Where |
|---|---|---|
| World storage | Blocks (uint8 ID) in 32³ chunks; 1 block = 0.5 m. **Sub-block parts exist**: a "parted" block is an 8×8×8 bit grid (world.Parts = 8, one part ≈ 6 cm), stored only for damaged blocks. Movement and aiming treat a parted block as whole. | internal/world/part.go, block.go, chunk.go |
| Voxel sizes | World parts 1/8 block. Character models 32 voxels per block. Props use their own propVoxel. Block textures are 32×32 tiles. | internal/world, cmd/internal/figure, cmd/emberkeep/props.go, internal/atlas |
| Block types | Air, Grass, Dirt, Stone, Sand, Water, Log, Leaves, Planks, Brick. **No snow, metal or crystal block.** | internal/world/block.go |
| Chipping | Build-mode Chip request (ray + ball radius) knocks parts off, server-side, gated by land rights. No combat chipping (#87 step 4 never built). | internal/build/build.go ChipIf, internal/server/server.go |
| Sync of edits | Server sends every changed chunk **whole** (proto.Chunk with AppendChunk), and only to players on the Land. Nothing is sent for the training grounds, which "nothing can be built on or broken". | internal/server/server.go ~l.350, grounds.go |
| Meshing and light | Chunk meshes with lighting baked into vertex colours at mesh time: sun, shadows (ray march up to 72 blocks), sky light, corner darkening, hollowDark 0.7 inside parted blocks. Parted blocks are meshed per small cube. Async meshing exists. **No point lights, no emissive, no bloom.** Block shader is raylib default + fog + shadow. | internal/mesh/light.go, mesh.go, part.go, async.go, cmd/emberkeep/scene.go |
| Particles | A small effects system in cmd/internal/impact: ground debris cubes, dust puff billboards, ground flash over a shape, crack decals, dummy flash/rock. Max 64 pieces, 32 puffs, 96 cracks. Client-only, made from the hits each game sees. No sparks, trails, embers, grass, splinters. | cmd/internal/impact/effects.go, cracks.go |
| Hit feel | Hit-stop and camera shake per kind (light 40 ms / 2 px 90 ms, heavy 80 / 5 px 160, ground 60 / 6 px 200). Reduced motion turns both off. **No separate "Screen shake" setting.** | cmd/internal/impact/feel.go, data/effects/impact.json, cmd/emberkeep/settings.go |
| Effect data | Every impact number in data/effects/impact.json (strict JSON, units in names). Playground -tune panel edits and saves it. | cmd/internal/impact/settings.go, docs/animation.md "Effect settings" |
| Release flash (#167) | Friendly gold shape line flash: 0.06 block, hold 80 ms, fade 120 ms. | impact.json ground_shape |
| Telegraphs (#163) | Flat quads at the floor height, fill lifted 0.045 block and edge 0.055 block, drawn over cracks and the ground flash. | cmd/internal/telegraph/draw.go |
| Training grounds | Round arena radius 20: stone floor, **sand disc radius 13** (top layer only, floor top at y = 8), brick wall 2 thick × 4 high, dummy in the middle, arrival at (96.5, 8, 88.5). Rebuilt each server start, never saved. Sparring ring centre (96.5, 96.5); creatures kept within 12.5 blocks, on the sand. | internal/server/grounds.go, spar.go, proto.go |
| Creature movement | Server "brain": nearest-player targeting, flat XZ movement with spacing; **y is fixed at the floor (8)**; no pathfinding grid, no height sampling. | internal/server/brain.go, spar.go |
| Dungeons | **Do not exist yet.** | — |
| Breakable props | **None.** Props are decorative only. | cmd/emberkeep/props.go |
| Playground | -effects (-ground), -tune, -reduced, -motion/-at, -frames-out with -fps (PNGs + GIF), -view first/third, -onion keys/paths, -telegraph(s), -data folder (re-read within a second), S = slow motion ×0.25. | cmd/playground, docs/playground.md |

## 2. Units and voxel size

- 1 block = 0.5 m. 1 layer = 1 world part = 1/8 block = 0.0625 m.
- Depth cap per spot: 2 layers = 0.25 block.
- A "carve footprint" is a set of top-surface part columns (x,z within the block's 8×8 grid).
- All speeds below are in blocks/s, gravity in blocks/s², times in ms from the move's start (hit frames: Swing 332 ms, Shield slam 362 ms, Sproutling hit 1000 ms, Cinderhound hit 800 ms, Brambleback hit 1000 ms).

## 3. Real carving

### 3.1 Rules
1. The server decides every carve. A carve removes whole part layers from the **top** of a block whose top face is open to air.
2. Light hit: up to 1 layer. Heavy hit (Shield slam, Brambleback roll): up to 2 layers.
3. Each part column (one of the 64 per block top) is never deeper than 2 layers below the original block top. Further hits on a capped column remove nothing (debris and dust still play, taking colour from the exposed surface).
4. Carving never removes a whole block, never touches the block below, and never changes walking, collision, creature movement or aiming (the engine already treats parted blocks as whole; creatures stay at the floor y).
5. Carving never creates drops or items.
6. Carving happens only in combat places: the training grounds and (later) dungeons. **Never** on the Land (any player's hexagons, the heart, roads, fogged land).

### 3.2 Footprints per move

| Move | Where | Footprint | Layers |
|---|---|---|---|
| Swing tip chip | the cell under the blade tip at the hit frame: 1.6 blocks ahead of the player's feet, 0.4 left of the facing line | disc radius 0.25 block (2 parts) | 1 |
| Shield slam | centre of the 6 × 3 strip (3 blocks ahead) | ellipse 1.0 × 0.75 block: 2 layers; ring out to 1.75 × 1.25 block (clipped to the strip): 1 layer | 2 / 1 |
| Sproutling landing | centre of its 1.5-block circle | disc radius 0.5 block | 1 |
| Cinderhound skid | last 1.5 blocks of its slide, after the hit | furrow 0.5 block wide | 1 |
| Brambleback roll (wave 4, appendix A) | along its 8-block strip | track 1.0 block wide | 1 |
| Dodge | — | no carve | — |

A swing carves whether or not it meets a creature (it is the blade meeting the ground). A creature's carve happens whether or not it hits a player.

### 3.3 Per material

| Material (block) | Light hit | Heavy hit | Exposed look | Extra |
|---|---|---|---|---|
| Sand | carves 1 | carves 2 | sand tile, darkened 12% (damp underlayer) | dust |
| Dirt | carves 1 | carves 2 | dirt tile, darkened 10% | dust (darker) |
| Grass | carves 1 | carves 2 | **dirt** tile (the grass skin is gone) | grass blades + dust |
| Stone | **no carve**, sparks only | carves 1 (2 at the slam centre) | stone tile, lightened 8% (fresh face) | sparks + grit |
| Snow (block does not exist yet) | carves 1 | carves 2 | snow, 6% bluer | snow puffs |
| Brick, Planks, Log, Leaves, Water | never | never | — | sparks (brick), splinters (wood), leaves (leaves), splash later |

### 3.4 Never carve (protected)
- The hearth and the area within HearthReach (12 blocks) of any hearth; the heart; the whole Land.
- Paths, roads, doorways, stairs, thresholds and any block flagged "important" (dungeon generator must flag these).
- Training grounds: the brick wall; the arrival pad (disc radius 3 around (96.5, 88.5)); the dummy's footprint (radius 1.0); the outer stone ring (radius > 13, outside the sand) only takes heavy hits.
- The **hub**: defined as every non-combat place, i.e. the Land (all hexagons, heart, roads) plus the training-grounds arrival pad. Only the training grounds' arena floor and dungeon floors are carvable.

### 3.5 Healing
- **Training grounds:** a carved column regrows **20 s after the last carve on its block**. Regrow plays over **800 ms**: the missing parts grow back from scale 0 to 1, lower layer first (layer 2 at 0–400 ms, layer 1 at 400–800 ms), with the sky #58C4FF mend shimmer from #87 at 40% on the block top. A block under an **active enemy telegraph** waits until the telegraph has faded (the ground never changes under a warning). All carves in the grounds heal at once (same animation) when a sparring run ends or the grounds empty.
- **Dungeons:** carves stay for the visit. They are cleared when the dungeon is re-entered or regenerated. Never saved.

### 3.6 Caps
- Training grounds: at most **256 carved blocks** at once; past that, the oldest carved block heals early (normal regrow animation).
- Dungeons: 1024 carved blocks per dungeon; past that, the oldest heals early.
- Per chunk: 64 carved blocks.

### 3.7 Sync
- New server event **Carved**: world id, a 32-bit seed, and a list of cells, each the block (x, y, z) plus a 64-bit-per-layer mask (layer 1 mask, layer 2 mask; 8 bytes each). About 22 bytes a cell; a Shield slam (≤ 10 blocks) is about 230 bytes.
- New server event **Healed**: list of blocks; clients play the regrow animation. Batched at most every 250 ms.
- A player who arrives mid-run receives current carved state with the chunk data (parted blocks already travel in the chunk codec).
- Sent to every player in that world (today edit chunks only go to Land players).
- Clients spawn debris from the Carved event with the seed, so all players see the same pieces. The attacking player's own client may predict debris at the hit frame and must use the same seed rule (seed = hash(world, attacker id, move, server tick)) so its prediction matches.
- Network budget: ≤ 20 Carved events/s per world (4 players), ≤ 4 KB/s worst case.

## 4. Telegraphs over carved ground

**Decision: telegraphs stay flat at the block-top plane (floor y + FillLift 0.045 / EdgeLift 0.055), exactly as cmd/internal/telegraph draws them today.** They do not follow the carved surface.

Why: the telegraph code draws flat quads at one height; creature areas are judged on the flat floor; carving is at most 0.25 block, so from the game camera a flat telegraph reads as lying on the ground over a shallow dent. Projecting onto per-part heights would mean splitting quads per part column and re-meshing telegraphs as the ground changes, for no readability gain. Flat also means a telegraph never flickers when a carve or regrow happens under it.

To keep it readable:
1. Draw order (back to front): opaque world → figures and creatures → ground decals (scorch, crack ring, cracks) → friendly gold shapes and ground flash → player debris, dust, grass, splinters, sparks, arc trail (**no depth write**) → **enemy telegraphs (fill, then edges)** → creature embers → HUD.
2. Player effects never write depth, so the telegraph is depth-tested only against the world and figures and always draws over player effects.
3. Inside an active telegraph's area (wind-up to end of fade): new player dust puffs are capped at 30% opacity, new debris pieces at 60% count, sparks are not spawned, and the ground flash is skipped there.
4. Regrow waits under active telegraphs (3.5).
5. Carved cells under a telegraph get no extra tint; the telegraph's dark #14110F outer line and pale #FFF4DC inner line already separate it from any sand shade.

## 5. Debris

Debris is a cube of **0.125 block** (one world part), coloured from the carved parts: the atlas texel average of the face that was removed, ±8% brightness jitter per piece, edge shade 0.55 (existing). Breakable chunks (section 7) use 0.25 block.

| | Swing chip | Shield slam | Sproutling land | Cinderhound skid | Brambleback roll | Breakable |
|---|---|---|---|---|---|---|
| Pieces | 8 | 30 (18 centre, 12 ring) | 10 | 12 | 4 per block rolled, max 30 | 6–10 chunks |
| Out speed | 1.5–3.0 | centre 2–4, ring 1–2.5 | 1–2 | 2–3.5 | 1–2 | 1.5–3 |
| Up speed | 2.5–3.5 | centre 3–5, ring 1.5–2.5 | 1.5–2.5 | 1–2 | 1.5–2.5 | 2–3.5 |
| Spread | swing direction ±35° | 360°, 70% within ±70° of facing | 360° | opposite lunge ±25° | sideways ±40° each side | 360° |
| Gravity | 20 | 20 | 20 | 20 | 20 | 20 |
| Bounces | 1 (keep 30%) | 2 (35%, then 20%) | 1 (30%) | 1 (30%) | 1 (30%) | 2 (35%, 20%) |
| Spin | ≤ 1.5 turns/s | ≤ 1.5 | ≤ 1.5 | ≤ 1.5 | ≤ 1.5 | ≤ 1.0 |
| Life (whole + shrink) | 900 (600 + 300) | 1500 (1000 + 500) | 1000 (700 + 300) | 1000 (700 + 300) | 1200 (800 + 400) | 3400 (3000 lying + 400) |

- Pieces spawn from the carved part positions (a random sample, seeded), not from the block centre.
- Shrink is scale 1 → 0 with ease-in quad; no alpha fade (solid cubes read better for kids).
- Caps: **30 per hit, 300 on screen**. Past the cap, the oldest start their shrink at once (300 ms) instead of popping.
- Debris never collides with players or creatures; it bounces on the block-top plane (or carved floor if engineering can sample it cheaply; plane is fine).

## 6. Material extras

| Material | Extra | Count per hit (swing / slam) | Look | Motion |
|---|---|---|---|---|
| Sand | dust puffs (existing pictures) | 2 / 10 (dust wave) | tinted with the sand tile average, 70% opacity | rise 0.3, grow 0.8→1.4, life 600 ms |
| Dirt | dust puffs | 2 / 8 | dirt tile average, 75% | as sand, life 550 |
| Grass | grass blades + dust | 5 / 14 blades, 1 / 6 puffs | thin quads 0.05 × 0.25 block, grass top average, ±10% | up 2–3, drift fall 6, flutter ±30°/s, life 1200 |
| Stone, brick | sparks + grit | 6 / 14 | streak 0.02 × 0.15 block, core #FFF4DC, tail gold #F2C14E, additive | 5–8 out, gravity 8, life 180–260 |
| Metal (future) | sparks | 9 / 20 | core #EAF6FF, tail #A9D8FF | 6–10 out, life 200–300 |
| Wood | splinters | 4 / 10 | 0.04 × 0.04 × 0.2 block, planks average | as debris, spin 3 turns/s, life 900 |
| Snow (future) | puffs | 3 / 12 | #F4FAFF at 80% | rise 0.4, grow 1.0→1.6, life 700 |

Player sparks are cream and gold, never orange. Creature effects alone use orange/red.

## 7. Real breakables (after the playtest; no breakables exist today)

Server-owned objects with a hit count; the server sends Broken (id, seed). Pieces are client-side chunks (0.25 block cubes in the object's own colours), seeded, no collision, lie for 3 s, shrink over 400 ms. No drops in v1.

| Object | Swing hits | Shield slam | Chunks | Extra | Ground |
|---|---|---|---|---|---|
| Crate | 2 | 1 | 8 | splinters 10 | — |
| Barrel | 2 | 1 | 8 | splinters 8, hoops (2 flat rings) | — |
| Fence segment | 1 | 1 | 6 | splinters 6 | — |
| Crystal cluster | 3 | 1 | 10 (pale blue #A9D8FF, cream core) | cool-white sparkle 8, light flash §8 | — |
| Cracked wall (1 × 2 blocks) | never (sparks only) | 2 | 10 per block | grit + dust 6 | becomes air; must be flagged by the dungeon generator |

Between hits a breakable wobbles ±6° over 200 ms and shows a crack decal stage per remaining hit (1/2/3 using the existing crack pictures). It never blocks a telegraph read: breakables are never placed inside a creature's attack area at spawn.

## 8. Light and punch

### 8.1 Point-light flash (needs engine work: no dynamic lights today)

| Event | Colour | Radius | Peak intensity | Curve |
|---|---|---|---|---|
| Swing hits a creature | #FFF4DC | 3 blocks | 0.6 | 0 → peak in 16 ms, ease-out quad to 0 at 100 ms |
| Swing tip on stone (sparks) | #F2C14E | 2 blocks | 0.35 | peak at 0, ease-out to 0 at 80 ms |
| Shield slam | #FFF4DC core, tinted to #EAF6FF at falloff | 5 blocks | 1.0 | peak in 16 ms, hold 24 ms, ease-out cubic to 0 at 120 ms |
| Crystal breaks | #A9D8FF | 4 blocks | 0.8 | ease-out to 0 at 150 ms |
| Creature attack lands (any) | #FF8A24 | 2.5 blocks | 0.5 | ease-out to 0 at 100 ms |

Intensity is added to the baked vertex light: final = baked + colour × peak × curve(t) × falloff, falloff = (1 − d/radius)², clamped at 1.4× the baked value. At most **4 lights** at once (oldest drops), **2 on Low**, 0 with Effects Off (the ground flash still shows). No bloom: keep it crisp for kids.

### 8.2 Hit-stop (body hold) — change in data/effects/impact.json
- Swing hits a creature (light): **50 ms** (was 40).
- Shield slam on a creature (heavy): **80 ms** (unchanged).
- Shield slam in the ground: **80 ms** (was 60), so every slam feels the same.
- Holds the attacker's own body only, as today.

### 8.3 Camera shake
- Swing on a creature: 2 px, 90 ms (unchanged). Swing tip on stone: 1 px, 60 ms.
- Shield slam: **6 px, 200 ms**; on a creature 5 px, 160 ms.
- Getting hit by a creature: 3 px, 120 ms.
- Curve: amplitude × (1 − t)², 30 Hz noise turn (existing Sway).
- **Settings → MOTION → "Screen shake": On / Off, default On.** Description: "Shakes the view a little when big hits land." Off removes all shake but keeps hit-stop. Reduced motion On still removes both (and greys out Screen shake as Off).

### 8.4 Colour rule
Orange/red (#FF8A24, #FF5A1F family) only for creature telegraphs and creature attack effects (lunge scorch embers, creature-hit flash). Player effects: cream #FFF4DC, gold #D9A441 / #F2C14E, cool white #EAF6FF, pale blue #A9D8FF, mend sky #58C4FF.

## 9. Per-move effects

### 9.1 Swing (hit at 332 ms)
- 250–400 ms: arc trail ribbon from the blade's last 60% to the tip; each segment lives 120 ms. Colour: inner edge #FFF4DC at 85%, outer edge gold #D9A441 at 50%, tail fades to 0. Width at the tip 0.18 block.
- 332: tip chip (§3.2), 8 debris, material extra, sparks + 1 px shake on stone.
- On a creature: hit-stop 50, shake 2 px 90 ms, light flash §8.1, creature white flash (existing target flash 80 ms), 2 dust puffs.

### 9.2 Shield slam (25 damage, 6 × 3 strip, hit at 362 ms)
- 362: carve (§3.2), hit-stop 80, shake 6 px 200 ms, light flash 120 ms, ground flash #FFF4DC 35% over the strip fading 150 ms (existing).
- 362–422: **crack ring** decal grows from radius 0 to 1.75 block at the centre (existing crack pictures arranged radially, stage 2 inside 1.0, stage 1 outside).
- 362–560: **ground lift**: the strip's top layer lifts 0.08 block and drops back, as a ripple moving outward from the centre at 12 blocks/s; each cell up over 40 ms (ease-out), down over 80 ms (ease-in with a 0.01 bounce). Visual only (vertex offset), not a carve.
- 362: 30 debris (centre 18, ring 12).
- 380–520: **dust wave**: 10 puffs spawned along a ring that moves outward at 6 blocks/s to the strip edge, life 600 ms.
- 1200: dust gone, crater (2 layers at the centre, 1 around) and crack ring remain; last debris gone at 1862.
- Crack ring stays with the crater and fades during regrow (20 s).

### 9.3 Dodge
- Start (0 ms): 3 puffs behind the feet, opposite the dodge direction, life 450 ms. Puffs grow 0.8 → 1.3 blocks, opacity 0.85, ground-tile colour (updated 17 Dec so they read on sand).
- End (dodge's last frame): 2 puffs at the feet. No carve, no shake, no light.

### 9.4 Sproutling landing (hit at 1000 ms)
- 1000: dust ring of 8 puffs on the circle edge (r 1.5), 1-layer chip (r 0.5), 10 debris, creature-attack light #FF8A24.

### 9.5 Cinderhound Ember Lunge (hit at 800 ms)
- 550–800: scorch streak decal laid along the strip behind the hound as it travels: #3A2A22 at 45%, with #FF8A24 ember speckles that cool over 1 s. Each part stays 6 s at full strength from the moment it is laid, then fades over 1 s more. (A decal, not a carve.)
- 800: creature-attack light.
- 800–1100: skid furrow carve (§3.2) and 12 debris sprayed back.
- 800–2200: embers from the paws during the skid: 2 per 100 ms, #FF8A24 → #FF5A1F, rise 1 block/s, drift ±0.3, life 600 ms. Drawn after telegraphs (creature effect).

### 9.6 Creature defeat
- 0–200 ms: creature shrinks to 0 with ease-in; 8 soft puffs #FFF4DC at 80% and 6 pale-blue #A9D8FF sparkles rise 0.6 block over 500 ms. Nothing gory, no body debris.

### Appendix A: Brambleback roll (wave 4, off for the playtest)
- 600–1000: carved track 1 block wide along the roll (1 layer), 4 debris per block rolled (max 30), dust puffs every block, creature-attack light at 1000.

## 10. Performance and network budget

| | High (default) | Low | Off |
|---|---|---|---|
| Debris per hit / on screen | 30 / 300 | 12 / 96 | 0 / 0 |
| Dust puffs on screen | 64 | 24 | 8 |
| Sparks / blades / splinters on screen | 120 | 40 | 0 |
| Arc trail | full | half the segments | off |
| Point lights | 4 | 2 | 0 |
| Ground lift ripple | on | on | off |
| Carving | always (server truth) | always | always |

- Remesh: at most 2 carved chunks per frame (1 on Low), as #87. Carves in the same frame coalesce per chunk. The light bake for a carved chunk may reuse the old shadows; only the parted blocks' faces need new light (engineering to measure).
- Settings → GRAPHICS → "Effects": High / Low / Off (new), default High. Engineering may pick Low automatically after a slow-frame profile (#77).
- Network: Carved ≈ 22 B/block, Healed ≈ 6 B/block; ≤ 4 KB/s per world worst case.

## 11. Data files (no hard-coded numbers)
All values in this spec live in data files design edits: extend data/effects/impact.json (or split into data/effects/*.json) with per-move emitters, per-material extras and carve rules, lights, shake, settings defaults, caps per quality level, heal times. See section 12.

## 12. Design tooling needed (design authors, tunes and reviews without code)
1. **Data-driven effects with hot reload:** every number above (debris counts, speeds, gravity, lifetimes, colours, light radius/intensity/curve, hit-stop ms, shake px/ms, carve depth per move and material, footprints, heal time, caps) in JSON with the existing strict reader; the game (dev flag) and playground re-read on save within a second.
2. **Playground triggers and freeze without a server:** -vfx NAME (swing, slam, dodge, sproutling-land, lunge, roll, defeat, break-crate …), -move swing|slam|dodge|lunge, -material sand|grass|stone|dirt|snow|brick|planks, -at MS (freeze any moment), -seed N (repeatable debris), -carved N (start with N prior hits on the spot), -telegraph on/off over it, -quality high|low|off, camera presets -cam first|third|top|low|side plus -cam yaw,pitch,dist.
3. **Capture:** -frames-out with -fps at real speed and slowed (-slow 4), PNG + GIF (+ MP4 when ffmpeg exists), with and without labels; side-by-side compare of two data folders.
4. **Debug overlays:** carve depth per part column (0/1/2 colour), particle counts against each cap, light count, telegraph draw order over carved ground (layer colouring), protected cells.
5. **Co-op check:** run two clients against one local server side by side, or record and replay Carved/Healed events into a second view, and a frame-diff to confirm both look the same.

## 13. Engineering needs (filed as GitHub issues)
See design/engineering_issues_index.md for numbers.
- #203 A. Real top-layer ground carving: server rules, caps, protected cells, Carved/Healed events, regrow, remesh budget, telegraphs over carved ground.
- #204 B. Particle and debris system v2 and decals: per-move emitters, material extras, arc trail, embers, defeat puff, crack ring, scorch, ground-lift ripple, caps, draw order, seeding, Effects quality setting.
- #205 C. Light and punch: dynamic point-light flash in block and figure shaders, hit-stop and shake changes, "Screen shake" setting.
- #206 D. Breakable props (after the playtest).
- #207 E. VFX design tooling (section 12).
Rig-related animation tooling was added as comments on #201 and #202.

## 14. Not known / not verified
- Remesh and light-bake cost of a carved chunk in the grounds (#87 asked to measure; not measured).
- Whether the block shader can take a small uniform array of lights on all target GPUs (raylib GL 3.3 likely fine; untested).
- Whether the playground's -data reload also re-reads data/effects/impact.json (documented for clip files and models; effects are tuned through -tune).
- The exact blade-tip ground point for the v2 swing until #201 lands; 1.6 / 0.4 blocks is an estimate from the current slash.
- Dodge duration (end puff timing is tied to the dodge's last frame, not a fixed ms).
- No snow, metal or crystal block exists; their rows are for later.
- Dungeon generator does not exist; "important block" flags are a requirement on it.
- Nothing here was run in game; no review pictures were made (Tyson asked for documentation only).
