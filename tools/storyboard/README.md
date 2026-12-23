# The storyboard kit

Draws the combat storyboards in [docs/storyboards](../../docs/storyboards/README.md) with the game's own keepers, held things and creatures.
Poses are written with the game's joint names (`internal/pose/joints.go`), so a pose on a board can start a clip.

## Set up, once

```
cd tools/storyboard && npm install
cd ../.. && STORYBOARD_OUT=$PWD/tools/storyboard/assets.json go test -tags storyboard -run TestStoryboardExport ./cmd/internal/figure
```

It needs Google Chrome and `cwebp`. `assets.json` is made from the game and is not committed.

## Draw

```
node tools/storyboard/render.mjs <file> [board] [--row N | --panel R.P] [--out DIR]
```

`<file>` is a file of `boards/` without `.js`. A whole board goes to `docs/storyboards/art/<board>.webp` and its solved poses to
`docs/storyboards/poses/<board>.json`. `--row` and `--panel` draw a part to `tools/storyboard/tmp` as PNG, to look at while working.

## A board

`boards/great-axe.js` is the pattern. A file exports `boards`, each `{id, title, sub, palette, cam, time, rows}`. A row has
`{title, line, facts, panels, cols?, height?, cam?, time?}`; a panel has `{beat, ms, cap, cam?, time?, silhouette?, sky?, draw(k)}`.
`time` is `day`, `dusk`, `night` or `cave`. `cam` is `{look, yaw, pitch, dist, fov}`: for a keeper facing +X, yaw 0 is
from ahead, 90 from its right, 180 from behind and 270 from its left. 50 to 75 shows the face and reads left to right; 215 to 240 looks over its
left shoulder from behind.

`kit.js` holds everything `k` can draw, with a comment on each: keepers (`k.keeper`), held things (`sculpt`, `k.item`), creatures,
ground, blocks, the game's ground shapes, cubes, motes, flames, ribbons, bolts and the notes (`k.arrow`, `k.label`).
Set `reachR`, `reachL`, `gripL`, `aim` and `aimOff` on a keeper and the arms are worked out; a fist reaches about 1 block from its shoulder
(the shoulders are 2.25 up).
