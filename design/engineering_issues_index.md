# Engineering issues index (design audit)

Audit by Emberkeeper (head of design), 16 December 2026. Checked against `main` at 28b74cb and `design/ui-pass-1` at 1de615c. Tyson's rule: any work engineering needs to do is documented in a GitHub issue.

Status: **shipped** = on main (checked by comparing files and reading docs/ui.md and docs/design.md; the game was not run). **Open issue** = tracked by an open issue. **New issue** = filed by this audit.

| Deliverable | Status | Issue |
|---|---|---|
| Third-person melee: Ready, Slash, Chop, Thrust, Slam (7a7c3fb, beb05fb, c92b968, 28e954b) | Shipped on main (#158); body tracks match design's files | [#124](https://github.com/TysonLabs/emberkeep/issues/124), [#131](https://github.com/TysonLabs/emberkeep/issues/131) |
| First-person melee clips: Slash, Chop, Thrust | Shipped on main (#158); only `Lean` differs, from the counter-lean conversion | [#124](https://github.com/TysonLabs/emberkeep/issues/124), [#131](https://github.com/TysonLabs/emberkeep/issues/131) |
| First-person viewmodel placement, `shield_grip` (out 7, up −5, side 0), Slam first-person keys (6cfaf40) | Shipped on main (#161); files identical | [#131](https://github.com/TysonLabs/emberkeep/issues/131) |
| First-person bob, sway and Reduced motion | Shipped on main (#149); values match the spec | [#124](https://github.com/TysonLabs/emberkeep/issues/124) |
| Camera view setting, V saving the view | Shipped on main (#150, #152) | [#124](https://github.com/TysonLabs/emberkeep/issues/124) |
| Tuned hit effects (`impact.json`) | Shipped on main (#155); identical | [#131](https://github.com/TysonLabs/emberkeep/issues/131) |
| Action bar v2 and Shield Slam icon | Open issue | [#162](https://github.com/TysonLabs/emberkeep/issues/162) |
| Ember ground telegraphs v1 | Open issue | [#163](https://github.com/TysonLabs/emberkeep/issues/163) |
| Sparring creature wind-up and open poses (EMB-17): Cinderhound, Sproutling and Brambleback (approved by Tyson, 16 December 2026) | Open issue | [#170](https://github.com/TysonLabs/emberkeep/issues/170) |
| Sparring mode v1: spec for the playtest (place, waves, spawns, creature behaviour, co-op, downed rules; design, 16 December 2026) | New issue | [#177](https://github.com/TysonLabs/emberkeep/issues/177) |
| Combat impact, remaining steps 4–7 | Open issue | [#87](https://github.com/TysonLabs/emberkeep/issues/87) |
| Launcher redesign and responsive layout | Open issue (phases 1–7 merged) | [#92](https://github.com/TysonLabs/emberkeep/issues/92) |
| Female body and `hand.vox` part (decided, not built) | Open issue | [#70](https://github.com/TysonLabs/emberkeep/issues/70) |
| UI pass 1: HUD, hit feedback, friendly ground shapes, build bar, land border label, window, Esc menu, Codex, Progress, game menu | Shipped on main; #86 closed as done | [#78](https://github.com/TysonLabs/emberkeep/issues/78)–[#90](https://github.com/TysonLabs/emberkeep/issues/90) |
| Combat reach (#120) and skill-shot rules v1 (#121) | Shipped on main (#127, #123) | closed |
| Small map, top right (#68 decision) | New issue (was not covered; #68 and #79 closed) | [#165](https://github.com/TysonLabs/emberkeep/issues/165) |
| Aiming skills toward the cursor (#67 owner decision; needs a new protocol version) | New issue (was not covered) | [#166](https://github.com/TysonLabs/emberkeep/issues/166) |
| Friendly outline flash on release (skill-shot rule 5.4) | New issue (was not covered) | [#167](https://github.com/TysonLabs/emberkeep/issues/167) |
| Deferred: healing ground shapes, damage-number variants (critical, harm taken, healing), UI size setting, menu close fade, title letter spacing, nine-slice frame | Deferred until after the Sparring playtest; tracked in one backlog issue | [#168](https://github.com/TysonLabs/emberkeep/issues/168) |

## Not included
- Sparring HUD and screens (EMB-18): designed in `design/sparring/`, covered by #177 with the Sparring mode. The audio set (EMB-19) is not yet designed and does not block the playtest.
- Open questions waiting on design on #131: none. The Cinderhound bite timing and the first-person shield rule wording are both answered (see the notes below).

## Not verified
- In-game behaviour, such as hit-frame sync, was not run; "shipped" rests on files, merged PRs and the docs on main.

## Notes: answers to engineering (16 December 2026)

- **#170 and #131, Cinderhound:** the Ember Lunge (800 ms wind-up, 6 x 1.5 block strip) replaces the old 280 ms bite. There is no separate bite, so the bite timing question is closed.
- **#162, action bar:** each side group moves 36 px per added slot, not 72 (the row stays centred). Type sizes go up so the game matches the mock-ups: pill 13 to 15, names 14 to 16, key caps 16 to 19, health 18 to 21, counter 24 to 28 (pop 28 to 33), cooldown seconds 28 to 33. The final Swing icon (design/ui/icons/swing_48.png) was approved by Tyson on 16 December 2026 and sent to engineering on #162; it replaces the placeholder.
- **#163, telegraphs:** spikes have no dark outer line; the approved sheets are right, and the spec is corrected. Shadows drawing under the telegraph is fine and preferred.
- **#167, release flash:** the swing's shape first appearing with the line already wide is acceptable. Hold 80 ms and fade 120 ms stay. Skills with an aim step keep thin-to-wide.
- **#131, first-person shield:** approved by Tyson on 16 December 2026. The rule is "the fist never shows through the shield". It replaces "the shield shows its face or rim, never its back". Seeing the back of the shield in first person is fine, and the shipped Ready pose and attack clips stay as they are.

## Notes: rig v2 for humanlike animation (17 December 2026)

- **#201, rig v2:** wrists on both hands with the fist as its own block (Wrist, WristSide, WristRoll, optional ForearmRoll), a split spine (chest), shoulder blades, and full joint rotation and blending. Tyson approved the scope. It blocks the final v2 sword swing (`design/animation/melee_animation_v2.md`, review in `design/animation/review/v2/`, prototype reference `clips/wrist_v2_prototype.patch`). Design stops at engine and tooling changes; engineering builds them.
- **#202, rig v2 follow-up:** neck, ankles and toes, weapon grip points, upper-body layering, crossfades, custom ease curves and foot planting. To do after #201 and the Sparring playtest.
- **v2 swing status:** the third-person keys are drafted. In first person the blade still turns around the grip during the cut, so design re-keys it once #201 lands, then sends Tyson review pictures before final clips.

## Notes: VFX and destruction v1 (17 December 2026)

Spec: `design/vfx/vfx_destruction_v1.md`. Owner decision: attacks really remove the top voxel layers of the floor (1 layer = 1/8 block, cap 2 layers). Documentation only; no review pictures (Tyson's call). None of these block the Sparring playtest.

| Work | Issue |
|---|---|
| A. Real top-layer ground carving: 2-layer cap, per-material rules, protected cells, Carved/Healed sync, 20 s regrow, telegraphs flat over carved ground | [#203](https://github.com/TysonLabs/emberkeep/issues/203) |
| B. Particle and debris system v2, material extras, arc trail, embers, crack ring and scorch decals, ground-lift ripple, caps, draw order, Effects quality setting | [#204](https://github.com/TysonLabs/emberkeep/issues/204) |
| C. Light and punch: point-light flash, hit-stop and shake values, "Screen shake" setting | [#205](https://github.com/TysonLabs/emberkeep/issues/205) |
| D. Breakable props (after the playtest) | [#206](https://github.com/TysonLabs/emberkeep/issues/206) |
| E. Design tooling for effects: data + hot reload, playground triggers, capture, overlays, co-op check | [#207](https://github.com/TysonLabs/emberkeep/issues/207) |
| Rig v2 tooling gaps (joint keying, blade-path ghost, first-person and slowed capture, camera presets) | [comment on #201](https://github.com/TysonLabs/emberkeep/issues/201#issuecomment-7797668560) |
| Rig follow-up tooling (layering, crossfade, curves, foot-plant debug) and links to #203–#207 | [comment on #202](https://github.com/TysonLabs/emberkeep/issues/202#issuecomment-7797668892) |

## Notes: engineering questions answered (17 December 2026)

- #202: [layering answers](https://github.com/TysonLabs/emberkeep/issues/202#issuecomment-7807783289). Torso weight stays 1; crossfades stay 120 / 100 / 150 ms. The dodge-roll arms question waits for Tyson.
- #203: [carving answers](https://github.com/TysonLabs/emberkeep/issues/203#issuecomment-7807783646). Slam ellipse values are radii; furrow grows 800–1100 ms; practice carves heal at run start; material tint wanted; regrow rises; playground protection off by default; co-op test enough.
- #204: [debris answers](https://github.com/TysonLabs/emberkeep/issues/204#issuecomment-7807784056). Chips fly away ±35°; bigger dodge puffs; scorch 6 s then 1 s fade; ripple may end a little after 560 ms; trail and defeat puff sizes confirmed. The 0.5.0 release question waits for Tyson.
- #205: [light answers](https://github.com/TysonLabs/emberkeep/issues/205#issuecomment-7807784419). All four confirmed as built.
- #207: [tooling answers](https://github.com/TysonLabs/emberkeep/issues/207#issuecomment-7807784830). Spec caps; no draw-order overlay or frame diff needed.

## Notes: Tyson's answers to the held questions (17 December 2026)

- #202: [dodge roll answer](https://github.com/TysonLabs/emberkeep/issues/202#issuecomment-7807819867). Tyson approved: a roll tucks everything, arms included, and an attack that is playing crossfades into the roll over 80 ms. Engineering work stays on #202. Design's question to engineering (can a player start an attack during a roll?) is still open.
- #204: [release answer](https://github.com/TysonLabs/emberkeep/issues/204#issuecomment-7807820216). Tyson approved: the next release is 0.5.0, because #212 moves the network protocol to version 5.

## Notes: dodge roll cancels a pending hit (17 December 2026)

- #202: [design answer](https://github.com/TysonLabs/emberkeep/issues/202#issuecomment-7808306310). Tyson approved option (b): a dodge roll started before the hit frame cancels the Swing or Shield slam hit (no damage, effects, hit-stop or shake). A roll after the hit does not undo it. The slam's 6 s cooldown starts only if the hit landed. Engineering work tracked on #202.
- Design status, not a handoff: swing v2 re-keyed on rig v2 and a Shield slam v2 draft are in `design/animation/review/v2-rekey/` for Tyson's review.

## Notes: tooling gaps filed (17 December 2026)

Tyson approved filing every tooling ask from the design tooling comparison ([Page](https://cursor.com/canvas/store-f017d76a-a707-40c3-908e-26f0f56a5d3c/0a0d1339-9db6-4480-b3a5-89705424f62f)). Recommendation: expand our own tooling, not adopt Blender, Unity or Unreal.

| Rank | Ask | Where |
|---|---|---|
| 1 | Blade-edge roll joint and axis doc (blocks the slash edge, 25–45° off from 320 to 410 ms) | [#220](https://github.com/TysonLabs/emberkeep/issues/220) |
| 2 | Edge-vs-path angle as a number per frame | [#220](https://github.com/TysonLabs/emberkeep/issues/220) |
| 3 | Checks as text or JSON (`-check`) | [#220](https://github.com/TysonLabs/emberkeep/issues/220) |
| 4 | First-person keys inheriting third-person keys: visible, with a warning | [#220](https://github.com/TysonLabs/emberkeep/issues/220) |
| 5 | Clip versions side by side and a compare view | [#220](https://github.com/TysonLabs/emberkeep/issues/220) |
| 6 | Headless authoring from the command line | [#220](https://github.com/TysonLabs/emberkeep/issues/220) |
| 7 | Draggable curve handles in the easing graph | [comment on #202](https://github.com/TysonLabs/emberkeep/issues/202#issuecomment-7808937098) |
| 8 | Warning when the model has no shield or sword | [#220](https://github.com/TysonLabs/emberkeep/issues/220) |
| 9 | Onion paths limited to a time range | [#220](https://github.com/TysonLabs/emberkeep/issues/220) |
| 10 | Clean first-person sheets and third-person snaps | [#220](https://github.com/TysonLabs/emberkeep/issues/220) |
| 11 | VFX sliders for `emitters.json` and `marks.json` | [comment on #207](https://github.com/TysonLabs/emberkeep/issues/207#issuecomment-7808937689) |
| 12 | Effect event list and timeline | [comment on #207](https://github.com/TysonLabs/emberkeep/issues/207#issuecomment-7808937689) |
| 13 | Sound events on animation clips (later, low priority) | [comment on #189](https://github.com/TysonLabs/emberkeep/issues/189#issuecomment-7808938226) |

## Tooling boundary proposal (Dec 17, 2026)

- [#221](https://github.com/TysonLabs/emberkeep/issues/221): keep the playground in this repo, with its own build target, an import boundary check, versioned data schemas with validation in CI, and docs/tooling.md. Revisit a standalone repo when a second game uses the engine, modders need the tools, or the tools need their own release schedule. Approved for filing by Tyson.

## Notes: slam cooldown, scorch, ripple and design data check (17 December 2026)

- #202: [slam cooldown answer](https://github.com/TysonLabs/emberkeep/issues/202#issuecomment-7811975062). Slam cooldown is a refund. The 6 s wait starts at release, a slam cancelled by a roll gives the whole wait back, and the slot snaps back to Ready with the normal ready pulse. Starting the wait at the hit was rejected. This replaces the earlier note that the cooldown starts only if the hit landed.
- #204: [scorch and ripple answers](https://github.com/TysonLabs/emberkeep/issues/204#issuecomment-7811975300). Scorch stays 6 s from when it is laid, then fades over 1 s; the last part ends at 7800 ms, which corrects the earlier 8800 ms figure. Ripple: keep the wave at 12 blocks/s and drop the 620 ms cap; `ripple.end_ms` follows from the wave travel plus a short bounce, and design tunes it in `marks.json`. 39 blocks/s was rejected. Design set `ripple.end_ms` to 640 in `design/effects/tool-data/effects/marks.json`.
- #221: the tooling boundary (#228) is on main. Design merged main into `design/ui-pass-1` to turn on the "design data (Linux)" check, moved `design/effects/tool-data/effects/impact.json` from schema version 1 to 3, and made the slash-back phase 2 review clip's `action` match its file name.

## Playground crash on exit (17 December 2026)

- [#229](https://github.com/TysonLabs/emberkeep/issues/229): the playground crashes on exit after \`-vfx ... -out\` on Linux. The sheet is written correctly, then shutdown prints \`free(): invalid pointer\`, aborts with SIGABRT inside raylib \`UnloadMesh\`, and exits with code 2 (seen on Xvfb and on a real display at \`404c3e1\`). Open; not confirmed on other machines yet.

## Ship melee v2 (17 December 2026)

- [#232](https://github.com/TysonLabs/emberkeep/issues/232): ship melee v2, the sword slash and shield slam animations (design final, approved by Tyson). Source of truth: `design/animation/review/v2-final/clips/final/` (`slash.json`, `slam.json`, `ready.json`) at `35b3734`, to land in `data/animation/`. slash-back stays phase 2 and is not part of it.

## Third-person movement and combat fluidity (17 December 2026)

- [#235](https://github.com/TysonLabs/emberkeep/issues/235): design spec for third-person movement and combat fluidity adapted from New World, requested by Tyson. Covers a one-button slash to slash-back combo (window 400–660 ms, 140 ms buffer from 260 ms), a forward step on attacks (0.5 / 0.4 / 0.8 blocks, stops at walls and drops over 1 block), late-recovery cancels after the hit (from 420 ms for the slash, 460 ms for the slam) and a 140 ms next-blow buffer, upper and lower body aim (chest ±60°, neck and head ±30° more), and grounded leans and settles. The roll-end buffer stays off (0) so #232's "cannot start a blow during a roll" holds. Build after #232. All values go in data for design to tune.

## 1-2-3 sword and shield combo with shield finisher (17 December 2026)

- [#243](https://github.com/TysonLabs/emberkeep/issues/243): implement the 1-2-3 combo on the single attack button, slash down (hit 332 ms), slash up (hit 832 ms), then the shield finisher (hit 1410 ms), back to Ready at 1880 ms, as one continuous motion (design final, approved by Tyson). Source of truth: `design/animation/review/combo-finisher/` at `a9c4768`, with the full combo clip, the broken-after-hit-2 recovery clip, review videos, keyposes and checks. Also asks to remove the first-person slash-back override in `cmd/emberkeep/fight.go`. Builds on #235; the finisher is separate from the Shield slam on key 1, and its damage, reach and knockback or stagger are open for Tyson.

## Creature Workshop epic (18 December 2026)

Filed by design at Tyson's request. Tyson's direction: complete freedom, so kids can use their imaginations and create wild things, with both placing and shaping pieces and voxel-by-voxel sculpting, including making their own pieces. The full creative range is available from the start. What creatures do once they live on the land is parked until creation is fleshed out. Design notes: `design/mob-workshop/` at `08a2193`.

- [#247](https://github.com/TysonLabs/emberkeep/issues/247): Epic: Creature Workshop, a full-freedom creation tool for kids to create, sculpt, save and update their own creatures. Its twelve sub-issues are linked as GitHub sub-issues:
  - [#248](https://github.com/TysonLabs/emberkeep/issues/248): 1. Runtime loading of creature data and a recipe format for every edit
  - [#249](https://github.com/TysonLabs/emberkeep/issues/249): 2. Rig builder from a recipe, with gentle fixes for player data
  - [#250](https://github.com/TysonLabs/emberkeep/issues/250): 3. Free placement of pieces anywhere on a surface
  - [#251](https://github.com/TysonLabs/emberkeep/issues/251): 4. Free shaping of pieces and parts
  - [#252](https://github.com/TysonLabs/emberkeep/issues/252): 5. Voxel sculpting and a piece editor for kids' own pieces
  - [#253](https://github.com/TysonLabs/emberkeep/issues/253): 6. Free rigging, adding joints anywhere
  - [#254](https://github.com/TysonLabs/emberkeep/issues/254): 7. Procedural movement from skeleton roles
  - [#255](https://github.com/TysonLabs/emberkeep/issues/255): 8. Painting with brushes, fill, stamps and colours
  - [#256](https://github.com/TysonLabs/emberkeep/issues/256): 9. Workshop UI, simple and advanced modes, undo, presets and naming
  - [#257](https://github.com/TysonLabs/emberkeep/issues/257): 10. Saving, slots, versions, server storage and sync
  - [#258](https://github.com/TysonLabs/emberkeep/issues/258): 11. Playground support to load and review recipe creatures
  - [#259](https://github.com/TysonLabs/emberkeep/issues/259): 12. Design content and screens (piece library, base bodies, palettes, workshop UI)

## Open-world idle and run animations for Build Mode and Fighting Mode (18 December 2026)

Filed by design at Tyson's request. Checked against `main` at `0e6fb9b` (0.6.0).

- [#270](https://github.com/TysonLabs/emberkeep/issues/270): open-world (hex land) idle and run animations for Build Mode and Fighting Mode (design spec). Build Mode idle: hands at the side with slight breathing. Build Mode run: arms swinging with the legs like a real runner. Fighting Mode idle and run: the same poses, with the weapon(s) held. Per-weapon run styles that show the weapon's weight are a future follow-up, not part of this pass. Today Fighting Mode rests in the Ready stance, breathing (`Pose.Breath`) is computed but not drawn, and #235's combat-run posture is a placeholder. The spec keeps the approved blows starting from and ending at Ready. Confirmed by Tyson: Build Mode shows empty hands, first person stays unchanged for now, and the training grounds use the same relaxed Fighting Mode idle and run. **Status:** built and closed on `main`; in design review (playground pass on the relaxed idle and run).

## Third-person combo spin legs while running & first-person shield orientation (18 December 2026)

Filed by design at Tyson's request. Checked against `main` at `d41453c`.

- [#274](https://github.com/TysonLabs/emberkeep/issues/274): third-person combo third-hit spin turns the torso without turning the legs while running. Root cause: `data/blending/blending.json`'s default movement mask sets `pelvis: 0`, stripping `HipTwist` from `combo.json`. Data-only fix: add `"combo": {"pelvis": 1}` under `masks` in `data/blending/blending.json`. **Status:** built and closed on `main`.
- [#275](https://github.com/TysonLabs/emberkeep/issues/275): first-person shield faces the player instead of enemies, and the left upper arm peeks into the left screen edge. Needs engineering to add an independent shield rotation in `ShieldGrip` / `gripped()` (`cmd/internal/figure/firstperson.go`, configurable in `data/viewmodel/viewmodel.json`), omit/hide the upper arm in the first-person viewmodel so no shoulder joint pokes into frame, and update `FistSight()` so it checks that the fist never pokes through the outward (`+z`) front face rather than hiding the hand on the back grip. **Status:** built and closed on `main` (PR #277): `shield_grip` yaw/pitch/roll and `hide_upper_arms` in `data/viewmodel/viewmodel.json`, and the fist check now looks from the enemy's side. Engineering corrected the issue: the shield's outward face is `-z` (the +z side is the back, toward the fist), so the shipped grip is zeroed to match third person. In design review.

## Building feel (18 December 2026)

- [#280](https://github.com/TysonLabs/emberkeep/issues/280): Building feel: act on press, show exactly what changes, and give feedback. Design decisions, approved by Tyson on 18 December 2026 and posted on the issue:
  1. Third-person building input: (a) fixed aim point / captured mouse in Build Mode. The mouse turns the camera, clicks fire on press and repeat while held, and Fighting Mode keeps its free cursor.
  2. Default brush: keep 2×2×2 as the default, now that it anchors cleanly to the aimed face with a ghost preview. 1 and 4 stay on `R`.
  3. Repeat rate: 0.2 s (5 per second) for both place and break.
  4. First-person arms in Build Mode: show an empty hand that swings on each place and break, matching Build Mode's empty-hands rule from #270.
  5. Feedback look: a small puff of 6–10 block-coloured bits on break, plus a quick 3–4 frame scale-in pop (about 0.85 → 1.0) on place. The refused ghost preview uses danger orange/red `#FF5A1F`.
  6. Chip mode (`C`): switch from a sticky `C` toggle to a held key (or a dedicated hotbar tool), so players cannot forget it is on.

## Tab Game Guide, Blueprint Workshop and My Blocks (19 December 2026)

Design review of the Tab Game Guide and the blueprint workshop on `main` at `ed0a349` (0.8.1), with an in-game custom block texture maker. Tyson's decisions, 19 December 2026: the workshop room is saved across server restarts; start with 100 blueprints and 100 custom blocks per player; the texture painter offers 16×16 (default) and 32×32; kids may use orange and red in their own creations; the workshops are separate top-level rows in the Game Guide, not one combined hub.

- [#296](https://github.com/TysonLabs/emberkeep/issues/296) (closed, shipped in 0.8.2): Tab Game Guide & Blueprint Workshop UX expansion (design spec). Phase 1 quick fixes (arrival camera in reach, hide the Fighting mode key in the workshop, keep the Guide open after Save, confirm overwrite, separate Delete, Save as primary, saved workshop room). Phase 2 editing tools and library (undo/redo, clickable bar while flying, workshop toolbar, 3D thumbnails, library up to 100). Phase 3 placement and Guide nudges (true-colour ghost, nudge, undo last copy, Ideas cards, separate Guide rows).
- [#297](https://github.com/TysonLabs/emberkeep/issues/297) (closed, shipped in 0.8.2): In-game custom block texture maker, "My Blocks" (design spec). Own Game Guide row and build bar page, 16×16 or 32×32 canvas, paint tools and stamps, baked finishes, full palette including orange and red, face options, 3D preview, up to 100 per player, synced to co-op players. Engineering: atlas growth, block ID width, storage and sync, blueprint ownership.
- [#255](https://github.com/TysonLabs/emberkeep/issues/255): orange/red decision recorded in [comment](https://github.com/TysonLabs/emberkeep/issues/255#issuecomment-7872593041). Tyson decided kids may paint with orange and red in their own custom creations, in the Creature Workshop and in My Blocks.
- [#310](https://github.com/TysonLabs/emberkeep/issues/310) (closed, shipped in 0.8.3): My Blocks painter palette polish — wrap the 32 colour swatches into an even 16×2 or 8×4 grid instead of 15 / 15 / 2.
- [#311](https://github.com/TysonLabs/emberkeep/issues/311) (closed, shipped in 0.8.3): Replace multi-page build bars (`[`/`]` + `X`) with one customizable 8-slot Build Bar managed from a unified Build Library (Blocks / My Blocks / Blueprints).
- [#318](https://github.com/TysonLabs/emberkeep/issues/318): Build Bar polish — allow Alt+click on Library button and bar slots in first-person walking (`pointerFree`).


## Season 1: Spring Tier dungeon progression epic (20 December 2026)

Filed by design at Tyson's request, after the v0.8.3 playtest. Checked against `main` at `5875c4f` (v0.8.3). Tyson's decisions, 20 December 2026: all 4 starter weapon families (Sword & Shield, Bow, Fire Staff, Ember Censer), each with a basic attack + 1 signature skill + Dodge, growing through levels 1–10 with perks and a mastery; a 2–4 hour Season 1 grind to beat the Nature Elemental; kid-friendly guardrails for ages 6+.

- [#327](https://github.com/TysonLabs/emberkeep/issues/327) (closed, shipped in 0.8.4): Epic: Season 1, Spring Tier dungeon progression (grind levels, gear and perks, then beat the Nature Elemental). Links the six sub-issues and records the prerequisite verdict on existing open issues.
- [#321](https://github.com/TysonLabs/emberkeep/issues/321) (closed, shipped in 0.8.4): Season 1 · 1: Four starter weapon families, each with a basic attack and one signature skill (design spec). Bow (arrow projectile + Rain of Arrows), Fire Staff (fire bolt + Burning Ground), Ember Censer (ember swing + healing Ring of Embers), weapon switching outside combat and dungeons; includes the healing ground shapes and healing numbers from #168 items 1–2.
- [#322](https://github.com/TysonLabs/emberkeep/issues/322) (closed, shipped in 0.8.4): Season 1 · 2: Character save, XP, levels 1–10, perks and mastery (design spec). Server character save, player and weapon XP, 2–4 hour pacing curve, 1-of-2 perks at levels 3, 5, 7 and 9, level 10 mastery, Skills & Perks pane, XP bar and level-up banner.
- [#323](https://github.com/TysonLabs/emberkeep/issues/323) (closed, shipped in 0.8.4): Season 1 · 3: Seven-slot gear, personal loot, inventory and hearth crafting and gilding (design spec). Weapon, Head, Chest, Arms, Hands, Legs, Charm; common, uncommon, ember-forged; personal loot; Character/Inventory pane; hearth crafting, fragments (about 10 per piece, about 3 from a duplicate), gilding up to +5 at 1, 3, 9, 27, 81.
- [#324](https://github.com/TysonLabs/emberkeep/issues/324) (closed, shipped in 0.8.4): Season 1 · 4: Dungeon instances and the Spring solo dungeons (design spec). Server instances from the Game Guide's Dungeons row, no building inside, rooms, doors, chests, clear screen; Flooded Root Cellar, Overgrown Glasshouse, Hollow Under an Old Tree.
- [#325](https://github.com/TysonLabs/emberkeep/issues/325) (closed, shipped in 0.8.4): Season 1 · 5: Spring dungeon enemies, the Elemental's Garden and the Nature Elemental boss (design spec). Brambleback model, swarm / bruiser / lobber enemies, 2–3 phase boss with boss health bar, guaranteed Spring Ember, hearth upgrade and Season 1 completion, nine Spring Challenges.
- [#326](https://github.com/TysonLabs/emberkeep/issues/326) (closed, shipped in 0.8.4): Season 1 · 6: Co-op party entry, party-size scaling and kid-friendly dungeon downed and revive rules (design spec). 1–4 players, one family per party, no join in progress, drop-out choice, friend revive, limited solo second winds, kind wipe reset.

Prerequisite verdict on the open issues before Season 1: none blocks starting. Do with Season 1: #168 items 1–2 (healing shapes and numbers, with #321). Parallel or polish: #278, #206, #189, #187, #190, #192, #207, the other #168 items, and #235 (built and reviewed, still open). #195 worn armour is optional for Season 1 stats. Defer past Season 1: #247–#259 Creature Workshop, and #194 female body unless #195 is pulled forward. #318 is closed.

## Season 1 polish after the v0.8.4 playtest (20 December 2026)

Filed by design at Tyson's request, after he played all four Season 1 levels on `v0.8.4` (`2db1ac9`, closes #321–#327) and beat the Nature Elemental. Most Season 1 systems exist but are buried two or three menus deep, plus two combat-feel gaps. All four are kid-friendly for ages 6+, in warm cream/gold, with orange/red kept for enemy danger.

- [#337](https://github.com/TysonLabs/emberkeep/issues/337): Season 1 Polish · 1: Menu split (Esc system options, Tab guide & statistics), Character / Inventory / Talents menus with hotkeys and micro menu bar, and HUD level strip (design spec). Playtest notes 1 and 5. Updated 20 December 2026 with Tyson's menu decision: `Esc` keeps only system options (Resume, Settings with Audio and Controls, Leave sparring / Leave the dungeon, Save and Exit); `Tab` is the Content Guide & Statistics (Guide rows, Party, a Statistics page with the old Progress session stats, plus Codex, Achievements and Challenges moved from `Esc`). Three RPG menus: **Character [P]** (Keeper Level & XP, stats, equipped 7-slot paper doll, active weapon, switching between all 4 starter weapons outside a fight and outside a dungeon), **Inventory [I]** (bag of gear and materials, one-click Wear / Hold, Hearth button) and **Talents & Abilities [K]** (Weapon Levels, Skills & Perks, mastery, upcoming skill slots, gold dot when a perk waits). `P`, `I` and `K` are unbound in `cmd/emberkeep`; `C` is not used because it is held to chip in Build Mode (it is idle in Fighting Mode, but a key that works in only one mode would confuse kids). A World of Warcraft-style micro menu bar beside the main action bar (Character, Inventory, Talents & Abilities, Guide [Tab]) in cream/gold, clickable whenever the pointer is free, including while Alt is held. Keeps the compact HUD strip (Keeper Level + XP bar, weapon name + Weapon Level). Hearth also from a physical Hearth on Your Land.
- [#338](https://github.com/TysonLabs/emberkeep/issues/338): Season 1 Polish · 2: Post-dungeon loot & crafting pointers to Inventory / Character / Hearth, clear weapon level-up benefits, and perk row check (design spec). Playtest notes 2 and 3. Updated 20 December 2026 to point at the new menus from #337: Dungeon Clear pointer line ("Gear and materials go to your Inventory [I] · Wear gear from Inventory or see it on your Character [P] · Craft at the Hearth") with "Open Inventory" / "Open Character" / "Visit Hearth" buttons, warm-gold `Again` instead of copper primary, loot toast hints ("press I for Inventory to wear it") and a gold dot on the Inventory micro menu button, level-up banners that say what the level gives ("Press K" for perks), "Coming soon!" rows at weapon levels 2/4/6/8 in Talents & Abilities. Bow (and every weapon) levels 7 and 9 repeating levels 3 and 5 is an intentional placeholder in `data/progress/progress.json` ("a perk picked twice counts twice"), so the fix is rank wording such as "Swift Arrows II" with the stacked total. Keeper Level currently gives no stat; its benefit is for Tyson to confirm.
- [#339](https://github.com/TysonLabs/emberkeep/issues/339): Season 1 Polish · 3: Combat feel — slow movement while attacking & tighten Spring enemy wind-ups (design spec). Playtest note 4. Movement at 45% (tunable 40–50%) while an attack animation plays, Dodge (`Shift`) still cancels at full roll speed; standard Spring wind-ups about 0.7–1.0 s with a floor near 0.65–0.7 s, orange telegraphs kept.
- [#340](https://github.com/TysonLabs/emberkeep/issues/340): Season 1 Polish · 4: Nature Elemental glowing weak-phase clarity, ×2! hit feedback, and Sword & Shield reach (design spec). Playtest note 6. Banner becomes "Hit the Nature Elemental while it glows for ×2 damage!", body-wide gold glow (any hit on the boss during the glow is ×2), gold `×2!` damage numbers and spark, and a fair sword-swing punish (trim the 7-block Bloom Blast ring to about 6.2–6.5 blocks, or a short safe stagger); Shield Slam (8.2) keeps hitting from outside.

## Season 1 weapon polish after Tyson's training-ground review (20 December 2026)

Filed by design after Tyson reviewed the starter weapons in the training grounds on `v0.8.4` (`2db1ac9`). The Bow fires on an instant click with no draw; every weapon reuses the Sword & Shield hanging idle (`RestRelaxed`) and the generic `cast` clip (Ember Wave plays `chop`); Rain of Arrows, Burning Ground and Ring of Embers lack their own effects; Ember Wave is a 3.5-block melee chop; and the six non-sword action-bar slots (`Arrow`, `Rain of Arrows`, `Fire Bolt`, `Burning Ground`, `Ember Wave`, `Ring of Embers`) have no icon art. Design is drawing the six 48×48 icons for Tyson's review and will commit them to `design/ui/icons/` once approved. All three are kid-friendly for ages 6+, in warm cream/gold (sky blue for healing), with orange/red kept for enemy danger.

- [#341](https://github.com/TysonLabs/emberkeep/issues/341): Season 1 Weapon Polish · 1: Bow — hold-to-draw pullback progress bar, bow animations, and Rain of Arrows VFX & icons (design spec). Hold LMB to draw and fill a cream/gold pullback bar, release to fire: a quick tap is a light shot (~50–60% power), a full draw (~0.6–0.8 s) is a full-power, faster arrow with a cream/gold glint. Dedicated bow idle held upright/angled in the off-hand, draw, release follow-through and an upward-volley pose for Rain of Arrows, in 3rd and 1st person. Cream/gold fletching trail on arrows; Rain of Arrows shows falling arrows into the gold circle with impact puffs. Wire `arrow_48.png` and `rain_of_arrows_48.png` into `iconArt`.
- [#342](https://github.com/TysonLabs/emberkeep/issues/342): Season 1 Weapon Polish · 2: Fire Staff — grounded staff idle, Burning Ground cast progress bar, flame VFX & icons (design spec). In idle the staff is planted vertically on the ground beside the keeper, moves to a forward carry while running, and raises to cast; every weapon gets its own idle/attack poses via `pose.RestFor`. Burning Ground gets a ~0.6–0.8 s cream/gold cast bar with a staff-raise before the flames erupt. Fire Bolt gets a cream/gold ember trail and hit pop; Burning Ground gets rising cream `#FFF4DC` and warm gold `#D9A441`/`#F6D98A` flames and sparks, never danger orange `#FF8A24`. Wire `fire_bolt_48.png` and `burning_ground_48.png` into `iconArt`.
- [#343](https://github.com/TysonLabs/emberkeep/issues/343): Season 1 Weapon Polish · 3: Ember Censer — ranged basic attack, censer animations, Ember Wave & Ring of Embers VFX & icons (design spec). Ember Wave becomes a ranged attack (about 12–14 blocks) as a sweeping ember projectile or forward wave/cone, replacing the 3.5-block melee chop, with the sword swing trail and ground chip removed (server and client). Dedicated censer idle held forward/at the side with a soft sway, a forward censer swing for Ember Wave and an uplifted blessing for Ring of Embers. Ember Wave sends a glowing cream/gold ember crescent forward; Ring of Embers keeps its sky-blue `#58C4FF` healing ring and adds rising cream/gold and sky-blue embers. Wire `ember_wave_48.png` and `ring_of_embers_48.png` into `iconArt`.

## Unified Workshop Turntable Studio (24 December 2026)

Tyson's idea: make the block creation workshop feel like a "virtual Photoshop", with a fixed view where the kid rotates and zooms the 3D space instead of the player moving around it. Tyson approved adopting it as one shared Turntable Studio for every workshop, proved first in My Blocks. No mock was requested.

- [#537](https://github.com/TysonLabs/emberkeep/issues/537): Design: Unified Turntable Studio for all Workshops (starting with My Blocks) (design spec). In a workshop the creation sits on a lit turntable pedestal with a free mouse cursor: right-drag to orbit, scroll to zoom, left-click to paint or place, with clamped vertical tilt and zoom. On-screen Spin Left / Spin Right / Flip buttons and Front / Side / Top / Reset view chips keep trackpad users from getting lost. Shared layout: left tool rail (Brush, Bucket Fill, Eyedropper, Eraser, Undo/Redo, Mirror) and right panel (palette, including orange and red for kids' own creations, plus workshop-specific controls). Phase 1, My Blocks: spin the 3D cube and paint any face directly, with "Paint all 6 sides" and "Top / Sides / Bottom" shortcuts, 16×16 default and 32×32 option. Later, the same shell for the Blueprint Workshop, "Made by you" Weapons (#487) and the Creature Workshop (#247), adding a Layer Slice slider, an optional Keeper silhouette for scale, and a "See it alive" / ground-level preview before saving. In-world Build Mode (`B`) stays player-walking. Includes acceptance checks for the shared contract and for Phase 1.
- Cross-links: [#247 comment](https://github.com/TysonLabs/emberkeep/issues/247#issuecomment-8048636536) (Creature Workshop epic; its UI #256, painting #255 and screens #259 should use the shell) and [#487 comment](https://github.com/TysonLabs/emberkeep/issues/487#issuecomment-8048636959) ("Made by you" Weapons). No open Blueprint Workshop or My Blocks issues exist to link (#296, #297 and #310 are closed).

## Audio QA for v2.6.0 (24 December 2026)

First job in the AI studio workflow Tyson approved on 24 December 2026: Codex Astra 6.3 does the audio QA and safe fixes, Claude Opus 5.6 reviews any code, tooling or mix changes, and Tyson signs off on voices. Checked against `main` at `v2.6.0` (`aab0a60`). Effects and music are procedural recipes in `data/audio/` (830 recipes, 782 events, 9 music pieces, 20 places, 20 voice mixes), not audio files. Spoken lines are 1,550 mono 24 kHz MP3s in `data/speech/`: Pip 1,110, the 11 giants of the Keep 358, and 8 small characters 82. The 21 kept voice clips are 16-bit WAV in `tools/speech/voices/`.

- [#538](https://github.com/TysonLabs/emberkeep/issues/538): Audio QA: Audit and fix v2.6.0 SFX, music, and character voices (Astra 6.3). Phase 1: audit clipping, loudness (LUFS and peaks), harsh frequencies for ages 6+, loops and seams, dead air and cut tails, and unclear speech, then post a findings table before any change. Safe, reversible fixes only (normalization, de-clipping, gentle EQ, trimming, loop seams), each in its own commit, in a separate worktree with no merge rights. Spoken MP3s are not edited, because `speech.py check` verifies their `mp3_sha256`; voice loudness goes through `gain` in `data/audio/voices/voices.json`. Voice re-generation and character tone changes stay proposals for Tyson.

## Launcher UI/UX overhaul (24 December 2026)

Tyson wants to focus heavily on the UI/UX of the launcher and the game, starting with the launcher (first impression and family join flow). He approved the polished Launcher Home mockup on 24 December 2026: the twilight campfire voxel hero art (Pip, the family of keepers, the Keep) with clean, modern dark-slate UI chrome, 1px muted-gold hairline borders, 12px corners, sans-serif type with gold Cinzel only for the wordmark, and a flat copper PLAY, with no ornate fantasy filigree or parchment. The player avatar is a selectable in-game voxel Keeper (or just the chosen name), never a real photo. The mockup is committed at `design/ui/review/launcher_home_redesign_v2.jpg` (`035c3f38`). Routing: Claude Opus 5.6 builds, Codex Astra 6.3 reviews, Emberkeeper (Design) checks `-snap` screenshots at 1280×720, 1024×600 and 1920×1080, and Tyson signs off.

- [#540](https://github.com/TysonLabs/emberkeep/issues/540): Design: Launcher UI/UX Overhaul — Modern Slate & Campfire Aesthetic + Family Join Flow. All five launcher screens: Home (full-bleed hero, one CONTINUE WORLD card with PLAY, Play with Family, a New in X.Y pill and the world map preview; no grown-ups notice or raw IP on Home); Play with Family (named home-network game cards with one big JOIN, a large short join code on Host, typed addresses under "Grown-ups: type an address"); Worlds (New world always pinned, cards wrap onto rows, PLAY on each card, Rename/Backups/Remove in a Grown-ups drawer); What's New (3–5 picture-led kid highlights, Grown-ups tab, old versions collapsed); First Start (Pip welcome) and Settings (volume, fullscreen, text size and avatar at top level, Files & Logs behind Grown-ups). v2.6.0 has no LAN discovery or join codes, so those need a design decision on the issue if they touch the server or protocol. Builds on #92 and #196; must not affect #517.

## In-game HUD and menus visual overhaul (24 December 2026)

After approving the Launcher look in #540, Tyson asked to carry the same modern dark-slate + 1px muted-gold hairline aesthetic into the game, with the in-game UI minimal but helpful so the focus stays on the world, animations and effects. He locked two decisions: remove the permanent HUD minimap completely (the `[M]` full map stays; players follow the gold quest trail and landmarks), and give the micro menu compact crisp icons plus tiny key letters (`P`, `U`, `I`, `K`, `Tab`). The mockups are committed at `design/ui/review/ingame_hud_minimal_v1.jpg` and `design/ui/review/weapons_menu_modern_v1.jpg` (`43201411`). The HUD mockup still shows a minimap and a letters-only micro menu; both are superseded by those decisions, and the issue says so. Routing: Claude Opus 5.6 builds, Codex Astra 6.3 reviews, Emberkeeper (Design) checks `-screenshot` captures at 1280×720, 1024×600 and 1920×1080, and Tyson signs off.

- [#542](https://github.com/TysonLabs/emberkeep/issues/542): Design: In-Game HUD & Menus Visual Overhaul — Minimal HUD + Modern Slate Aesthetic. Shares #540's tokens: translucent dark slate (#14161C / #161820), 1px muted-gold hairlines, 10–12px corners, sans-serif type, gold Cinzel only for modal titles, flat copper primary buttons, no corner scrollwork, and danger orange #FF8A24 / red only for danger. HUD: no minimap; one floating quest line with a tiny gold dot at the top right; no permanent Secrets box (Secrets stay in the Tab Guide, with a brief toast when one is found); slim HP bar, tiny Lv pill and 2px gold XP line at the bottom left; icon-only skill tiles LMB, 1–4 and a Shift pill at the bottom center; icon + key micro-menu pill with hover tooltips at the bottom right. Menus: Weapons [U] shows all 5 skills (LMB + 1–4), the active Twist badge and the Mastery bar (today `skillsOf` lists only the basic attack and the first skill); Character [P], Inventory [I], Talents/Twists [K], Tab Guide, Esc and Pip/giant dialogue get the same slate styling.

## In-game map ([M]) overhaul (24 December 2026)

Tyson wants the in-game map to have "Google Maps" level control, like the OpenMap addon he uses in World of Warcraft Forever, and set clear quest-marker expectations: exclamation points (`!`) where quests can be picked up, and question marks (`?`) for turn-ins. With #542 removing the HUD minimap, `[M]` becomes the main navigation tool for families. In v2.6.0 there is no full-screen map yet (`docs/roadmap.md` G3: "not started"; `M` changes the keeper's outfit), and on #542 Tyson chose option B: a basic full world map on `[M]` first, in its own draft PR, with a larger map revamp later. This issue is that larger revamp. He also floated 1–3 hex leveling zones, each with its own theme, creatures, quests and secrets, and player plots grouped around a Central Hearth hub (perhaps one split hex); the Keep's role is still open. Those world-layout ideas are not decided and are being worked out with Content, so the map reads zones from world data instead of hardcoding them. Routing: Claude Opus 5.6 builds, Codex Astra 6.3 reviews, Emberkeeper (Design) checks `-screenshot` captures at 1280×720, 1024×600 and 1920×1080, and Tyson signs off.

- [#546](https://github.com/TysonLabs/emberkeep/issues/546): Design: In-Game Map ([M]) Overhaul — Google Maps Pan/Zoom, Quest !/? Markers & Zone Clarity. Builds on the basic `[M]` map from #542 and shares the #540/#542 slate tokens. Controls: smooth cursor-centred scroll zoom from world overview to one hex, `+`/`−` and Center on Me buttons, click-and-drag pan with inertia and clamping, optional WASD/arrow nudge, hover tooltips and click-to-inspect, fast open/close on `[M]` or `Esc`; click-to-ping waypoint is an optional nice-to-have. Markers: gold `!` for quests that can be picked up (`questReady`, at `Quest.OfferedBy`); gold `?` for ready turn-ins and muted grey `?` for started quests not yet ready; player facing arrow, friends with names, Keep and own hearths, found secrets, the gold keyholes, danger markers in #FF8A24/red only; legend and filter pills. Zones: 1–3 hex leveling zones with tinted borders, names and level-band badges that scale with zoom, read from zone data. Stop if turn-in places are not available to the client (today the server sends marks only for the followed quest's current step, and there is no "ready to turn in" state). Cross-links: #542, #540, #541, #165 (small map), #368 (hex layout).

## World structure and progression (24 December 2026)

Tyson set the direction for how the world and progression fit together: leveling happens in zones of 1–3 hexes, clearly marked on the world map, each with its own theme, creatures, quests and secrets; the player hexes should be clustered around a central hearth, perhaps by splitting one hex; the castle stays the end game; the Central Hearth in the players' hex is a ruined keep the family rebuilds, and the dragon lives in the central mountainous tower/keep. He then asked for this to be written up and filed. The combined Design + Content/PX spec, with HearthKeeper's Spring zone table and Home Keep rebuild stages, is committed at `design/world_zones_and_keeps_spec.md`. It is phased: Phase 1 zone data and the map feed for #546, Phase 2 the split Home Hex with clustered family plots and Stages 0–4 hooks, Phase 3 the Dragon's Mountain Keep. Open layout points (plots per split hex versus the 18 ring-4 places, where the Home Hex sits relative to the 37-hexagon Heart, and whether the Dragon's Mountain Keep reuses today's Keep on its Crag) are left for the plan check. Routing: Claude Opus 5.6 builds, Codex Astra 6.3 reviews, Emberkeeper (Design) and HearthKeeper (content) check, and Tyson signs off.

- [#549](https://github.com/TysonLabs/emberkeep/issues/549): Design: World Structure & Progression — Split Central Hearth Home Keep, 1–3 Hex Leveling Zones & Dragon's Mountain Keep. Split Central Home Hex: a shared Central Hearth / ruined Home Keep surrounded by clustered, protected family plots, each roomy enough for a house, garden and trophy yard, replacing the scattered ring-4 plots; Home Keep rebuild Stages 0–4 (Ruined Keep; First Warmth; Workshop Plaza; Trophy & Keepsake Hall; Restored Home Keep & Feast Hall with the lookout path to the Dragon's Mountain Keep). Spring zones: Mossy Meadowlands (2 hexes, Lv 1–3), Sunlit Glassgardens (2, Lv 4–6), Whispering Hollows (2–3, Lv 7–9), The Elemental's Terrace (1–2, Lv 9–10), data-driven for #546, with soft kid-safe borders. Endgame: the Dragon's Mountain Keep (Lv 10+), a multi-ledge climb with resting braziers, and the Heartfire Dragon summit encounter that ends by calming and earning the shy dragon's trust. Stop conditions: save-migration safety for existing worlds and plots, protocol compatibility, and no breaking existing Spring quests. Cross-links: #546, #542 (#548), #368, #369.

## Playground creature preview and animation export tooling (24 December 2026)

While Design was voxel-modeling the Three-Headed Barf Hound, Tyson asked for better preview tooling and said to file a GitHub issue for it, then asked whether animation GIF/video export should be included, and whether attacks and special-attack animations need more tooling. Today `cmd/playground` only previews creatures built into the Go binary, so a new `creature.json` + `.vox` folder needs a copy into the source and a rebuild, and there is no turntable or MP4 export for review. Routing: Claude Opus 5.6 builds, Codex Astra 6.3 reviews, draft PR only, new branch from `main` in a separate worktree, no gameplay/save/protocol changes.

- [#556](https://github.com/TysonLabs/emberkeep/issues/556): Tooling: cmd/playground --creature-dir Preview + Headless Multi-Angle Sheet & Animation GIF/MP4 Export. `--creature-dir <path>` loads any external `creature.json` + `.vox` folder without registering it in Go; `--out-sheet <file.png>` writes the standard 5-view sheet (front, right 3/4, side, back, left 3/4) at high resolution; `--anim <clip-name>` plays any named clip the creature has (`stand`, `walk`, `run`, `turn`, `attack`, special attacks, `hit` and other authored clips) plus `turntable`; `--list-anims` lists them; `--out-gif` / `--out-mp4` export a smooth looping preview. Existing commands (`-validate data`, built-in creature previews) stay unchanged. Related: #258 (Creature Workshop folder loading), #549.
## Creature rig hierarchy, emissive voxels and animation VFX attach points (24 December 2026)

After filing the previewer tooling issue #556, Tyson asked what else would take Emberkeep's creature models and animations toward *Minecraft Dungeons* level, and asked for a separate follow-up issue. Checked against `main` at 89a7bc59: the parent-child bone hierarchy already exists (`parent`/`at` in `creature.json`, `internal/rig` composes parent transforms), and `.vox` colours with the MagicaVoxel `_emit` material are already drawn self-lit at full brightness; creature clip `events` exist but only as sound marks. The issue is scoped to what is missing. Routing: Claude Opus 5.6 builds, Codex Astra 6.3 reviews (Astra 6.2 fallback only), draft PR only, new branch from `main` in a separate worktree.

- [#557](https://github.com/TysonLabs/emberkeep/issues/557): Design: Creature Rig Hierarchy, Emissive Voxels & Animation VFX Attach Points. (1) Bone hierarchy: already supported, so verify and document deeper chains (`neck -> head -> jaw` ×3 for the Three-Headed Barf Hound, `shoulder -> forearm -> lantern/staff` for the Adventurer Cat and Possum Wizard, segment chains for the Meadow Snake and Duck Family) with tests; optional non-root bone movement only if small and safe. (2) Emissive voxels: keep `_emit` as is, add an optional soft glow/halo (reusing the ability-effect halos where possible) and optional emissive strength, respecting effects quality. (3) Clip events: let `data/animation/<creature>/` clips declare timed VFX or telegraph events tied to a bone/socket, keeping existing sound events unchanged, presentation only, with an optional marker in `cmd/playground` (#556). Stop conditions: backwards-compatible with existing creatures, clips and saves; no protocol/save-format breaking changes; if the glow needs a larger renderer refactor, stop and propose the smallest safe path. Companion: #556. Related: #549, #400, #354.
