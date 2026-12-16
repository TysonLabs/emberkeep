# EMB-17 progress notes (working file, removed before review)

- 2026-12-16: survey done. Only the Cinderhound has a model and rig (main 28b74cb: internal/creature/hound.go, cmd/internal/figure/creatures.go). No Sproutling or Brambleback model or rig exists on main or design/ui-pass-1.
- Clip files (data/animation/*.json) use humanoid joints only; creatures have no clip format. Creature motion is code (internal/creature/creature.go: stand, walk, run, turn, bite). The playground cannot pose a creature by hand (docs/playground.md).
- Plan: design renderer in a local worktree of main (/workspace/ek-emb17-main, not pushed) draws the real Cinderhound parts and stand-in voxel Sproutling and Brambleback from JSON pose lists.
