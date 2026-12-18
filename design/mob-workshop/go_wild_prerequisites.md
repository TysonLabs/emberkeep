# Creature Workshop: what it takes to let the kids go wild

Answer to Tyson's "it seems pretty limiting. What would we need to do before we could really open it up and let the kids go wild?" Design exploration only; nothing filed, committed or sent.

## Where the limits come from today (repo: design/ui-pass-1)
- Creature rigs are rigid voxel parts on bones (`models/creatures/<name>/creature.json`, docs/models.md "Creatures"). Limits: 64 bones, 128 voxels per side per part, 32 creatures per folder.
- Placement is fixed in the file (`at` on the parent). There are no sockets, and no free attach points.
- No per-part scale. Only the whole creature scales: `Scale` all ways and `Squash` up and down, about the ground (`cmd/internal/figure/models.go`), plus `root.squash` in clips (0.25 to 2).
- Motion finds bones by name: `findNamed()` looks up `body`, `head`, `jaw`, `tail` (internal/creature/file.go). The gait lists legs as upper and lower bones turning about pitch. So a rig that doesn't use those names, or has legs with a different shape, doesn't walk on its own.
- The game reads only built-in creatures (docs/models.md). The playground doesn't load creature folders from disk and needs a rebuild to show model or rig changes (docs/playground.md, Limits).
- Characters already have a two-bone solve that keeps planted feet in place (docs/animation.md, "Planted feet"). That is a starting point for foot placement on custom legs.
- Parts are meshed with hidden faces removed (docs/architecture.md), so rebuilt voxel parts can be drawn the same way.

## The big idea
Keep the rigid voxel parts, but stop relying on hand-authored rigs. Store what the kid did (a recipe of edits), build the rig and the voxel parts from that recipe when the creature loads, and let code work out how it moves from the shape of the skeleton. Freedom comes from generating, not from loosening the checks.

## What "go wild" means, piece by piece

### 1. Free placement
- Drop onto any surface of any part, not only preset spots. The game finds the face under the pointer and snaps the piece there; the kid can then slide it along the surface, turn it, and tilt it.
- Several copies of a piece allowed, up to a budget.
- Each placed piece records: which part it sits on, where on that part, its turn, and its size. That is still a bone with `parent` and `at`, plus a turn; the format would need a rest turn on a bone (today bones have no rest rotation, only turns in clips).
- Sockets stay as helpful snap points for younger kids ("easy spots"), but they are suggestions, not the only places.

### 2. Free shaping
- Continuous stretch on each axis, squash, taper (thinner at one end), bend, and twist.
- Don't scale the drawn voxels unevenly. Instead rebuild the part's voxels from its shape: keep the source voxels, apply the shape (scale, taper, bend) to where each voxel goes, and fill the result on the same voxel grid so every voxel stays a cube. Stretching adds voxels; squashing merges them. The colours come along.
- Very thin results get a minimum thickness so parts don't break into floating bits.
- Voxel-by-voxel sculpting (add, remove, push) is possible later in an advanced mode. It costs more to store and to check, so it comes after the shape handles.

### 3. Free rigging
- Add a joint anywhere along a part: split the part's voxels at that point into two bones. Chains of any length (tails, necks, tentacles), extra limbs, and custom spines made of several body segments.
- Motion from the skeleton, not from names:
  - Detect roles: body or spine (the chain from the root along the trunk), legs (chains going down to the ground), arms, wings (flat parts on the sides or back, above the ground), tails and tentacles (chains going back or hanging), head (front end of the spine).
  - Pick a gait from the legs: 0 legs hops or slithers, 2 legs walks, 4 legs trots, 6 or more walks in waves. Leg length sets stride and speed.
  - Feet stay on the ground with a leg solve (inverse kinematics), building on the planted-feet solve characters already have; feet step when they fall behind.
  - Chains get follow-through: each segment copies the one before a little later. Wings flap on their own layer.
  - Friendly actions (wave, nap, look, happy hop) are made from roles, so they work on any body.
- The kid can fix wrong guesses with simple role icons ("this is a leg", "this is a wing"), so detection never traps them.

### 4. Asymmetry
- Mirror becomes a toggle, on by default. Turning it off lets the left and right sides differ, and lets a piece sit off-centre.
- Motion copes: gaits handle uneven legs by timing each leg on its own; a missing leg on one side makes it limp or hop, which can be charming.

### 5. Painting freedom
- Per-voxel paint with brushes (small, big, fill a part, fill all), an eraser back to the piece's own colours, and pattern stamps.
- Free colour choice within a safe set, or a full colour picker with limits on brightness so creatures stay visible on every biome.
- Orange and red: warning shapes use ember orange and hot red-orange, and docs/ui.md keeps orange and red for creatures' attacks; but the Cinderhound has ember orange markings. With free paint this matters more. Options: allow all colours because residents never attack and never show warning shapes; or keep warning colours but give residents a friendly marker (a name tag, a heart, a soft glow) so colour isn't the only signal. Tyson's call.
- Paint safety: no images or uploads; only colours and stamps from the game.

### 6. Kids making their own pieces
- A small voxel editor inside the workshop: start from a blank block or an existing piece, add and remove voxels, paint, and mark where it attaches and whether it bends.
- The kid says what the piece is (a head, a leg, a tail, a decoration), or the game guesses, so motion knows what to do with it.
- A big library still helps: own pieces add to it, they don't replace it.

### 7. Keeping it usable for a 6-year-old
- Simple mode by default: base bodies, piece tiles, easy spots, mirror on, shape handles, a small palette, big buttons.
- Advanced mode behind one button: free placement, free shaping, adding joints, asymmetry, brushes, own pieces.
- Undo and redo always, many steps back. "Start again" asks first.
- Presets and "surprise me" random creatures to start from.
- The creature always moves and always stands on the ground, whatever the kid does, so nothing they make looks broken.

## Technical prerequisites, in order
1. **Load creatures at run time** from saved data, in the game, the server and the playground. Today creatures are built in only. Without this nothing the kid saves can appear.
2. **A recipe format** that stores free edits: base body, every placed piece (part, position, turn, size), shape changes, added joints, paint, roles, name, version. The game builds the rig and parts from it. Small to save and send.
3. **Rig builder**: turn a recipe into a valid creature rig, with checks moved from "refuse" to "fix kindly" for player data (clamp sizes, drop a piece over budget) so a kid's creature never fails to load.
4. **Voxel rebuilding** for shapes, splits for new joints, and per-part rest turns for rotated pieces.
5. **Procedural motion from roles**: role detection, gait choice, foot placement, chain follow-through, wing flap, friendly actions.
6. **Workshop tools**: free placement, shaping handles, joint adding, mirror toggle, paint brushes, simple and advanced modes, undo.
7. **Saving, slots and sync** on the family's server, with budgets.
8. **Playground support** to load recipe creatures from a folder, rebuild on change, and show roles, legs and feet, so design can review motion.
9. **Piece editor** for kids' own pieces.
10. **Land life**: residents placed and moving on the hex, as in the first proposal.

## Performance budgets (to confirm with engineering)
- Per creature: voxel count (for example about 30,000, near the Cinderhound's 28,700), bone count (64 today; may need raising for long chains), part count.
- Rebuild cost: reshaping rebuilds a part's mesh; do it when the kid lets go of a handle, not every frame.
- Per hex and per server: number of living creatures.

## Safety and moderation
- Family servers only in early versions; no sharing outside the server.
- Names filtered; no free text elsewhere.
- Own pieces and paint are voxels and colours only, no uploads.
- If sharing goes wider later: report and hide, and a parent view of creations.
- Paint or shapes that look rude are possible even with voxels; family servers and a parent view are the realistic guard.

## Staged path
| Stage | What kids can do | What engineering must build |
|---|---|---|
| 1. Limited v1 | Base bodies, preset spots, mirror on, stepped stretch, extra tail segments, small palette, residents | Run-time loading, recipe v1, sockets, stepped stretch, saving and sync, residents |
| 2. Free placement and asymmetry | Drop pieces anywhere on a surface, move and turn them, several copies, mirror toggle | Rest turns on bones, surface picking, recipe stores placement and turns, motion handles uneven sides |
| 3. Free shaping | Continuous stretch, squash, taper, bend; joints added along tails, necks, tentacles | Voxel rebuilding from shapes, splitting parts at new joints, budgets |
| 4. Free rigging and motion | Custom spines, extra limbs, any leg count; motion still works | Role detection and role icons, gait choice from legs, foot placement for creatures, chain follow-through, role-based friendly actions |
| 5. Free paint and own pieces | Brushes, per-voxel paint, patterns, a small voxel editor for pieces | Paint storage in the recipe, piece editor, piece roles, advanced mode |
| 6. Sharing wider (optional) | Show and tell beyond the family server | Moderation, reporting, parent view |

Each stage can ship on its own, and simple mode keeps every stage easy for a 6-year-old.

## Questions for Tyson
1. Should advanced mode be there from the start, or unlock as kids play?
2. Are orange and red fine on residents if they carry a friendly marker?
3. Is voxel-by-voxel sculpting and making own pieces something your daughter asked for, or is free placement and shaping enough?
4. Should kids be able to share creations outside the family server later?
