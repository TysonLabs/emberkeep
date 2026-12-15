# Emberkeep design: combat impact assets (#73)

Original assets for the combat-impact spec on issue #73 (debris, chips that mend, impact feel). Drawn for Emberkeep with Python and Pillow; no third-party art. Licence: CC0 / MIT, compatible with the project licence.

All files are RGBA PNG with transparency. Crack and mend overlays are 128x128, one block face at 2x (64x64 in the game at 1280x720). The game may draw them as flat quads just above the block's top face, or project them; either way they sit under the ground-shape overlays.

| File | Size | Use |
|---|---|---|
| `crack_stage1.png` | 128x128 | Crack stage 1, hairline: up to 1/4 of the block's small cubes gone |
| `crack_stage2.png` | 128x128 | Crack stage 2, cracks: 1/4 to 1/2 gone |
| `crack_stage3.png` | 128x128 | Crack stage 3, deep cracks: more than 1/2 gone |
| `mend_shimmer_0.png` ... `mend_shimmer_3.png` | 128x128 | Mend cue, 4 frames over 800 ms: a sky #58C4FF ring closes inward, cracks fade, a plus mark appears |
| `dust_puff_0.png` ... `dust_puff_3.png` | 64x64 | Dust puff billboard, 4 frames over 500 ms (low setting: frames 0 and 2 only) |
| `debris_cubes.png` | 48x16 | Size and look reference for the three debris cube sizes (1/8, 1.5/8, 2/8 block). In game the pieces are 3D cubes in the block's colour |
| `combat_impact_sheet.png` | 1320x800 | All of the above on sand, stone and grass, labelled |

Colours: crack dark #14110F with a pale lip #FFF4DC so it reads on dark stone; mend ring sky #58C4FF with dark #14110F edge; dust #D6C8B0 with a #5A4E40 edge.
