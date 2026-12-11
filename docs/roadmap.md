# Roadmap

Milestones in build order. Each one ends with something you can run.

| # | Milestone | Status |
|---|---|---|
| 1 | One textured chunk and a fly camera | Done |
| 2 | Generated valley terrain across many chunks | Not started |
| 3 | Walking with collision; placing and breaking blocks | Not started |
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
