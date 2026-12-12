# Roadmap

Milestones in build order. Each one ends with something you can run.

| # | Milestone | Status |
|---|---|---|
| 1 | One textured chunk and a fly camera | Done |
| 2 | Generated valley terrain across many chunks | Done |
| 3 | Walking with collision; placing and breaking blocks | In progress |
| 4 | Server split: the world lives in the server, the client loads chunks over a socket | Not started |
| 5 | Saving, and a second player | Not started |
| 6 | Entities: a simple monster that chases and can be hit | Not started |
| 7 | Characters: health, stats, inventory, and gear, stored in a database | Not started |
| 8 | A generated dungeon instance with a boss and a loot chest | Not started |
| 9 | Seasons and weather | Not started |
| 10 | Roles, abilities, and quests | Not started |
| 11 | Ray traced lighting | Not started |
| 12 | The dragon | Not started |

## Milestone 1 in detail

- A window opens and shows one 32×32×32 chunk of generated terrain.
- Every block face has a 32×32 texture from a generated atlas.
- Only faces next to air are drawn.
- A fly camera moves with the keyboard and looks with the mouse.

Not in this milestone: more than one chunk, collision, editing blocks, saving,
and the server.

## Milestone 2 in detail

- A fixed-size world of 16 × 4 × 16 chunks (256 m × 64 m × 256 m).
- Valley terrain: a lake basin, a ring of mountains, and a peak at the far end.
- Water, sand at the water line, bare stone on high ground, and trees.
- A mesher that hides faces across chunk borders and puts water in its own
  see-through mesh.
- Meshing on background workers, nearest chunks first.
- The client draws every chunk and loads them without freezing the camera.
- Mipmaps on the texture atlas, so distant textures do not shimmer.

Not in this milestone: collision, editing blocks, saving, and the server. The
world is 256 m across, half the 500 m target; see the
[architecture notes](architecture.md) for why.

## Milestone 3 in detail

Done (3a, walking):

- You start on foot, in first person, on the south shore.
- Gravity, jumping, and collision with blocks.
- Half-metre steps are walked up without a jump.
- Swimming, and climbing out of the water onto a bank.
- Sprinting.
- The F key switches between walking and the fly camera.
- The V key switches between first person and third person. A placeholder
  character with a walking animation is shown in third person, with an aiming
  reticule. The right mouse button turns the character, the left looks round
  it, and both together run forward.
- Distance fog, and an underwater view.
- Taller trees with headroom under every canopy.

Still to do (3b, building):

- Aim at a block and see it highlighted.
- Break a block, and place one next to it.
- A 2 × 2 × 2 brush, so building with half-metre blocks is not slow.
- Re-mesh only the chunks that changed.
- A hotbar to pick the block type.

Not in this milestone: saving, the server, health, and fall damage.
