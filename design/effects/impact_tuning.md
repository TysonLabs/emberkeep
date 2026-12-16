# Hit effects tuning (#131)

Tuned file: [`tool-data/effects/impact.json`](tool-data/effects/impact.json). It is a copy of the game's `data/effects/impact.json`, tuned in the playground tool. Engineering can drop it into `data/effects/` as is. No animation or viewmodel files were touched.

Pictures: [`review/`](review/). Each before/after sheet shows, in third person on Ironbound, the hit frame on the left and 150 ms after on the right, with "before" on top and "after" below.

## What changed

| Setting | Old | New | Why |
|---|---|---|---|
| `kinds.light.puffs` | 1 | 2 | A Slash (light hit) threw one small puff, which barely read on the hit frame. With two puffs a small cloud of dust shows on the hit frame and spreads by 150 ms after, on stone and on dirt. |
| `dust.size_blocks[0]` (puff size at birth) | 0.6 | 0.8 | The puff grows from this size to 1.2 over its life. Starting a little bigger makes the dust visible at the moment of the hit instead of only later. The end size is unchanged. |
| `kinds.ground.pieces` (Slam debris count) | 10 | 12 | Two more pieces make the Slam read heavier than the Slash without crowding the dummy. |
| `debris.sizes_blocks` | [0.125, 0.1875, 0.25] | [0.15625, 0.21875, 0.28125] | Each piece is 1/32 of a block bigger, so the debris reads at a glance on stone and dirt. |

None of the changes cluttered the view or covered the dummy, so none were reverted. The Slash still reads lighter than the Slam: the Slash throws only dust, the Slam throws dust, debris, the ground flash and cracks.

## What was kept, and why

- **Debris launch speed** (`out_blocks_s` 2–4, `up_blocks_s` 2–3), gravity, spread, spin and bounce: kept as decided. We did not tune around the outline bug below.
- **Debris life** 700 ms, whole for 450 ms: kept.
- **Hit-stop** 40 / 80 / 60 ms (light / heavy / ground), and **shake** 2 px 90 ms / 5 px 160 ms / 6 px 200 ms: they already read well, and the Slam feels heavier than the Slash.
- **Ground flash** 150 ms at 35% `#FFF4DC`: kept. It is one short flash, inside the no-strobe rule.
- **Cracks** stay 20 s, then fade over 800 ms: kept.
- Heavy hit puffs (2), ground puffs (4), dust life, target flash and rock, and the ground shape colours and fills: kept.

## Reduced motion

Checked once with `-reduced` on the tuned file (Slash and Slam on stone, hit frame and 150 ms after): [`review/reduced-check.png`](review/reduced-check.png). Dust, debris, flash and cracks still show as before. Reduced motion only removes hit-stop and shake, which a still picture cannot show anyway.

## First person

[`review/slam-first-person-hit-tuned.png`](review/slam-first-person-hit-tuned.png): Ironbound, Slam at the hit frame (362 ms), tuned file, taken in the window with Ctrl P. The dust and debris sit low behind the dummy and are partly hidden by it and by the arms. Nothing covers the centre of the view.

## Tests

`go test ./...` with the tuned file swapped in for `data/effects/impact.json` (via `-overlay`, so the source checkout was not changed): every package passes except `cmd/internal/impact`, where three tests fail because they pin the old numbers in the shipped file:

- `TestTheSettingsAreTheEffectsAsTheyWere`: expects the old puffs, pieces, debris sizes and dust sizes.
- `TestHowPiecesAndPuffsLookOverTime`: expects a puff to start at 0.6.
- `TestWrongSettingsAreRefused`, case "no sizes": it finds the old `sizes_blocks` text in the file to replace it, and with the new sizes the replacement does not apply.

The tuned file loads and plays in the playground, so the loader accepts it. When engineering adopts the file, these tests need their expected values updated to the tuned numbers.

## Tool gaps for engineering

1. **Debris in the air draws as outlines without faces.** While pieces are in the air they show as hollow outlines; once they land they draw as solid cubes. This is in the shared drawing code, `Effects.Draw` in `cmd/internal/impact/effects.go`, which draws each piece with `rl.DrawCube` and then `rl.DrawCubeWires`. The game calls the same `Effects.Draw` (`cmd/emberkeep/scene.go`), and so does the playground (`cmd/playground/preview.go`), so it affects the game too, not only the playground. (Read from the code; the game itself was not run.)
2. **No headless first-person sheet, and `-snap` can't pick the moment.** Sheets made with `-out` are third person only. `-snap` always lands about 350 ms in. First-person pictures had to be taken by driving the window with xdotool and Ctrl P.
3. **Default character (checked, not a gap as described).** The window does not open on Ironbound: `-model` defaults to `1`, which is the Wayfarer with starter gear and a plain sword, and no shield. Ironbound with its sword and shield opens with `-model 2` (or `-model Ironbound`), and `-hold` changes what is held. The status line can say "holding Plain sword" even on Ironbound, because it names the main-hand item.
