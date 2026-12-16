# EMB-17 renderer and pose scripts (design only)

Not meant to be merged. These drew the review sheets in `../review/`.

- `emb17_renderer.patch`: adds `cmd/emb17render` (reads a JSON list of posed frames on stdin and writes PNGs) and two helpers in `cmd/internal/figure` (drawing from caller matrices; stand-in Sproutling and Brambleback). Made against main at 28b74cb. Apply in a worktree of that commit with `git apply`.
- `anim.py`: key sampling with the clip-file easings.
- `keys2.py`, `keys_sp.py`, `keys_bb.py`: the pose keys for the three creatures (`keys.py` and `poses_hound.py` are earlier helpers).
- `sheet.py`: lays out the labelled review sheets.
- `dumpkeys2.py`: writes the key tables used in the spec.

Build: `go build -o render ./cmd/emb17render`. The scripts call `/workspace/ek-emb17-bin/render`; change that path if needed.
