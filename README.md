# Emberkeep

A co-op voxel dungeon RPG, written in Go.

A dragon stole the fire that kept the valley warm. You and your friends are the
last keepers of a ruined keep by the lake. Run dungeons to bring back embers
and rare materials, rebuild the keep, survive each longer winter, and one day
cross the ice to take the Heartfire back.

## Status

Early development. Nothing is playable yet. See the [roadmap](docs/roadmap.md)
for what exists and what comes next.

## What makes it different

- **Half-metre blocks.** Blocks are 0.5 m, each with a 32×32 texture, so the
  world is clearly made of blocks but hills roll and roofs slope.
- **One small world.** A single hand-sized valley with seasons and weather,
  not an endless map of biomes.
- **Dungeons feed the base.** Rare building materials only come from dungeon
  runs, so fighting and building depend on each other.
- **Light matters.** Lanterns keep dark things away. Lighting is planned to be
  ray traced through the block grid.
- **Client and server.** The server owns the world; clients connect to it.
  Single player runs the same server inside the client.

## Documentation

Start at the [documentation index](docs/README.md).

- [Game design](docs/design.md): the world, the story, and how the game plays.
- [Architecture](docs/architecture.md): technical decisions and the reasons for them.
- [Roadmap](docs/roadmap.md): milestones in build order.

## Licence

MIT. See [LICENSE](LICENSE).

Emberkeep is an original game. It borrows genre ideas from voxel sandbox games
and dungeon RPGs, and uses none of their names, characters, art, or text.
